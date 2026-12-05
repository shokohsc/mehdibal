package station

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"gasmeup-fr/internal/geo"
)

// ErrNotFound is returned when a station does not exist.
var ErrNotFound = errors.New("station not found")

// Store is the PostgreSQL-backed station repository.
type Store struct {
	pool *pgxpool.Pool
}

// NewStore creates a station store.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// Search returns stations within the requested radius that sell the requested fuel.
func (s *Store) Search(ctx context.Context, in SearchInput) ([]Station, error) {
	minLat, minLon, maxLat, maxLon := geo.BoundingBox(in.Lat, in.Lon, in.RadiusKM)

	const query = `
WITH candidates AS (
	SELECT
		s.id,
		s.address,
		s.city,
		s.postal_code,
		s.department,
		s.region,
		s.road_type,
		s.latitude,
		s.longitude,
		s.automated_24_7,
		s.services,
		p.price::float8 AS price,
		p.updated_at AS price_updated_at,
		(6371.0088 * acos(least(1.0, greatest(-1.0,
			sin(radians($1)) * sin(radians(s.latitude)) +
			cos(radians($1)) * cos(radians(s.latitude)) *
			cos(radians(s.longitude - $2))
		)))) AS distance_km
	FROM stations s
	JOIN prices p ON p.station_id = s.id AND p.fuel = $3
	WHERE s.latitude BETWEEN $4 AND $5
	  AND s.longitude BETWEEN $6 AND $7
)
SELECT id, address, city, postal_code, department, region, road_type,
       latitude, longitude, automated_24_7, services,
       price, price_updated_at, distance_km
FROM candidates
WHERE distance_km <= $8
ORDER BY distance_km, price
LIMIT $9`

	rows, err := s.pool.Query(ctx, query,
		in.Lat, in.Lon, in.Fuel,
		minLat, maxLat, minLon, maxLon,
		in.RadiusKM, in.Limit,
	)
	if err != nil {
		return nil, fmt.Errorf("query nearby stations: %w", err)
	}
	defer rows.Close()

	stations := make([]Station, 0, in.Limit)
	for rows.Next() {
		st, err := scanStation(rows)
		if err != nil {
			return nil, err
		}
		st.Price.Fuel = in.Fuel
		stations = append(stations, st)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate nearby stations: %w", err)
	}

	return stations, nil
}

// Get returns one station with all of its fuel prices.
func (s *Store) Get(ctx context.Context, id int64) (*StationDetail, error) {
	const query = `
SELECT id, address, city, postal_code, department, region, road_type,
       latitude, longitude, automated_24_7, services,
       COALESCE(opening_hours, 'null'::jsonb)
FROM stations
WHERE id = $1`

	row := s.pool.QueryRow(ctx, query, id)

	var detail StationDetail
	var openingHours []byte
	if err := row.Scan(
		&detail.ID,
		&detail.Address,
		&detail.City,
		&detail.PostalCode,
		&detail.Department,
		&detail.Region,
		&detail.RoadType,
		&detail.Latitude,
		&detail.Longitude,
		&detail.Automated24x7,
		&detail.Services,
		&openingHours,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get station: %w", err)
	}

	if detail.Services == nil {
		detail.Services = []string{}
	}
	if string(openingHours) != "null" {
		detail.OpeningHours = openingHours
	}

	prices, err := s.prices(ctx, id)
	if err != nil {
		return nil, err
	}
	detail.Prices = prices

	return &detail, nil
}

func (s *Store) prices(ctx context.Context, stationID int64) ([]Price, error) {
	const query = `
SELECT fuel, price::float8, updated_at
FROM prices
WHERE station_id = $1
ORDER BY fuel`

	rows, err := s.pool.Query(ctx, query, stationID)
	if err != nil {
		return nil, fmt.Errorf("query prices: %w", err)
	}
	defer rows.Close()

	prices := make([]Price, 0, 6)
	for rows.Next() {
		var p Price
		var updatedAt pgtype.Timestamptz
		if err := rows.Scan(&p.Fuel, &p.Price, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan price: %w", err)
		}
		if updatedAt.Valid {
			t := updatedAt.Time
			p.UpdatedAt = &t
		}
		prices = append(prices, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate prices: %w", err)
	}
	return prices, nil
}

func scanStation(row pgx.Row) (Station, error) {
	var st Station
	var updatedAt pgtype.Timestamptz

	if err := row.Scan(
		&st.ID,
		&st.Address,
		&st.City,
		&st.PostalCode,
		&st.Department,
		&st.Region,
		&st.RoadType,
		&st.Latitude,
		&st.Longitude,
		&st.Automated24x7,
		&st.Services,
		&st.Price.Price,
		&updatedAt,
		&st.DistanceKM,
	); err != nil {
		return Station{}, fmt.Errorf("scan station: %w", err)
	}

	if st.Services == nil {
		st.Services = []string{}
	}
	if updatedAt.Valid {
		t := updatedAt.Time
		st.Price.UpdatedAt = &t
	}

	return st, nil
}

// StationCount returns the number of stations currently stored.
func (s *Store) StationCount(ctx context.Context) (int64, error) {
	var count int64
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM stations").Scan(&count); err != nil {
		return 0, fmt.Errorf("count stations: %w", err)
	}
	return count, nil
}

// Stats returns catalog metadata for the API.
func (s *Store) Stats(ctx context.Context) (Stats, error) {
	var stats Stats

	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM stations").Scan(&stats.StationCount); err != nil {
		return Stats{}, fmt.Errorf("count stations: %w", err)
	}

	var priceUpdatedAt pgtype.Timestamptz
	if err := s.pool.QueryRow(ctx, "SELECT max(updated_at) FROM prices").Scan(&priceUpdatedAt); err != nil {
		return Stats{}, fmt.Errorf("latest price date: %w", err)
	}
	if priceUpdatedAt.Valid {
		t := priceUpdatedAt.Time
		stats.PriceUpdatedAt = &t
	}

	const syncQuery = `
SELECT id, started_at, finished_at, status, station_count, error
FROM sync_runs
ORDER BY id DESC
LIMIT 1`

	var run SyncRun
	var finishedAt pgtype.Timestamptz
	var runErr pgtype.Text
	err := s.pool.QueryRow(ctx, syncQuery).Scan(
		&run.ID, &run.StartedAt, &finishedAt, &run.Status, &run.StationCount, &runErr,
	)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		// No synchronization has run yet.
	case err != nil:
		return Stats{}, fmt.Errorf("latest sync run: %w", err)
	default:
		if finishedAt.Valid {
			t := finishedAt.Time
			run.FinishedAt = &t
		}
		if runErr.Valid {
			msg := runErr.String
			run.Error = &msg
		}
		stats.LastSync = &run
	}

	return stats, nil
}

// BeginSync creates a synchronization run.
func (s *Store) BeginSync(ctx context.Context) (int64, error) {
	var id int64
	if err := s.pool.QueryRow(ctx,
		"INSERT INTO sync_runs DEFAULT VALUES RETURNING id",
	).Scan(&id); err != nil {
		return 0, fmt.Errorf("begin sync run: %w", err)
	}
	return id, nil
}

// SaveBatch upserts a batch of stations and their prices in one transaction.
func (s *Store) SaveBatch(ctx context.Context, runID int64, stations []SourceStation) error {
	if len(stations) == 0 {
		return nil
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin batch: %w", err)
	}

	batch := &pgx.Batch{}
	for _, st := range stations {
		services := st.Services
		if services == nil {
			services = []string{}
		}

		var openingHours any
		if len(st.OpeningHours) > 0 && json.Valid(st.OpeningHours) && string(st.OpeningHours) != "null" {
			openingHours = st.OpeningHours
		}

		batch.Queue(`
INSERT INTO stations (
	id, address, city, postal_code, department, region, road_type,
	latitude, longitude, automated_24_7, services, opening_hours,
	last_seen_run, updated_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, now())
ON CONFLICT (id) DO UPDATE SET
	address = excluded.address,
	city = excluded.city,
	postal_code = excluded.postal_code,
	department = excluded.department,
	region = excluded.region,
	road_type = excluded.road_type,
	latitude = excluded.latitude,
	longitude = excluded.longitude,
	automated_24_7 = excluded.automated_24_7,
	services = excluded.services,
	opening_hours = excluded.opening_hours,
	last_seen_run = excluded.last_seen_run,
	updated_at = now()`,
			st.ID, st.Address, st.City, st.PostalCode, st.Department, st.Region, st.RoadType,
			st.Latitude, st.Longitude, st.Automated24x7, services, openingHours, runID,
		)

		fuels := make([]string, 0, len(st.Prices))
		for _, p := range st.Prices {
			fuels = append(fuels, p.Fuel)
		}

		batch.Queue(
			"DELETE FROM prices WHERE station_id = $1 AND NOT (fuel = ANY($2))",
			st.ID, fuels,
		)

		for _, p := range st.Prices {
			var updatedAt any
			if p.UpdatedAt != nil {
				updatedAt = *p.UpdatedAt
			}
			batch.Queue(`
INSERT INTO prices (station_id, fuel, price, updated_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (station_id, fuel) DO UPDATE SET
	price = excluded.price,
	updated_at = excluded.updated_at`,
				st.ID, p.Fuel, p.Price, updatedAt,
			)
		}
	}

	results := tx.SendBatch(ctx, batch)
	var execErr error
	for i := 0; i < batch.Len(); i++ {
		if _, err := results.Exec(); err != nil {
			execErr = fmt.Errorf("execute batch statement %d: %w", i, err)
			break
		}
	}
	if closeErr := results.Close(); execErr == nil && closeErr != nil {
		execErr = fmt.Errorf("close batch: %w", closeErr)
	}
	if execErr != nil {
		_ = tx.Rollback(ctx)
		return execErr
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit batch: %w", err)
	}
	return nil
}

// PruneStations removes stations that were not present in the given run.
func (s *Store) PruneStations(ctx context.Context, runID int64) (int64, error) {
	tag, err := s.pool.Exec(ctx, "DELETE FROM stations WHERE last_seen_run <> $1", runID)
	if err != nil {
		return 0, fmt.Errorf("prune stations: %w", err)
	}
	return tag.RowsAffected(), nil
}

// FinishSync marks a synchronization run as finished.
func (s *Store) FinishSync(ctx context.Context, runID int64, status string, stationCount int, syncErr error) error {
	var message any
	if syncErr != nil {
		message = syncErr.Error()
	}

	if _, err := s.pool.Exec(ctx, `
UPDATE sync_runs
SET finished_at = now(), status = $2, station_count = $3, error = $4
WHERE id = $1`,
		runID, status, stationCount, message,
	); err != nil {
		return fmt.Errorf("finish sync run: %w", err)
	}
	return nil
}

// Ping checks the database connection.
func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

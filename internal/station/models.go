// Package station owns the fuel-station domain and its PostgreSQL store.
package station

import (
	"context"
	"encoding/json"
	"time"
)

// Price is the price of one fuel at one station.
type Price struct {
	Fuel      string     `json:"fuel"`
	Price     float64    `json:"price"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// StationBase contains the descriptive fields shared by search results and
// station details.
type StationBase struct {
	ID            int64           `json:"id"`
	Address       string          `json:"address"`
	City          string          `json:"city"`
	PostalCode    string          `json:"postal_code"`
	Department    string          `json:"department"`
	Region        string          `json:"region"`
	RoadType      string          `json:"road_type"`
	Latitude      float64         `json:"latitude"`
	Longitude     float64         `json:"longitude"`
	Automated24x7 bool            `json:"automated_24_7"`
	Services      []string        `json:"services"`
	OpeningHours  json.RawMessage `json:"opening_hours,omitempty"`
}

// Station is a station returned for a nearby search, with its distance and the
// requested fuel price.
type Station struct {
	StationBase
	DistanceKM float64 `json:"distance_km"`
	Price      Price   `json:"price"`
}

// StationDetail is a station with every available fuel price.
type StationDetail struct {
	StationBase
	Prices []Price `json:"prices"`
}

// SearchInput describes a nearby-station query.
type SearchInput struct {
	Lat      float64
	Lon      float64
	RadiusKM float64
	Fuel     string
	Limit    int
}

// SourcePrice is a price coming from the open-data source.
type SourcePrice struct {
	Fuel      string
	Price     float64
	UpdatedAt *time.Time
}

// SourceStation is a station coming from the open-data source.
type SourceStation struct {
	ID            int64
	Address       string
	City          string
	PostalCode    string
	Department    string
	Region        string
	RoadType      string
	Latitude      float64
	Longitude     float64
	Automated24x7 bool
	Services      []string
	OpeningHours  json.RawMessage
	Prices        []SourcePrice
}

// Source fetches the complete station catalog.
type Source interface {
	Fetch(ctx context.Context) ([]SourceStation, error)
}

// Writer persists a synchronization run.
type Writer interface {
	BeginSync(ctx context.Context) (int64, error)
	SaveBatch(ctx context.Context, runID int64, stations []SourceStation) error
	PruneStations(ctx context.Context, runID int64) (int64, error)
	FinishSync(ctx context.Context, runID int64, status string, stationCount int, syncErr error) error
	StationCount(ctx context.Context) (int64, error)
}

// SyncRun is one ingestion run.
type SyncRun struct {
	ID           int64      `json:"id"`
	StartedAt    time.Time  `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at,omitempty"`
	Status       string     `json:"status"`
	StationCount int        `json:"station_count"`
	Error        *string    `json:"error,omitempty"`
}

// Stats summarizes the local catalog.
type Stats struct {
	StationCount   int64      `json:"station_count"`
	PriceUpdatedAt *time.Time `json:"price_updated_at,omitempty"`
	LastSync       *SyncRun   `json:"last_sync,omitempty"`
}

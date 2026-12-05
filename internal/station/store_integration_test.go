package station_test

import (
	"context"
	"os"
	"testing"
	"time"

	"gasmeup-fr/internal/db"
	"gasmeup-fr/internal/station"
)

// TestStoreIntegration exercises migrations, ingestion and queries against a
// real PostgreSQL instance. Set TEST_DATABASE_URL to run it.
func TestStoreIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := pool.Exec(ctx, "TRUNCATE prices, stations, sync_runs RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	store := station.NewStore(pool)
	runID, err := store.BeginSync(ctx)
	if err != nil {
		t.Fatalf("begin sync: %v", err)
	}

	now := time.Now().UTC()
	stations := []station.SourceStation{
		{
			ID:            1,
			Address:       "1 rue de Rivoli",
			City:          "Paris",
			PostalCode:    "75001",
			Department:    "Paris",
			Region:        "Île-de-France",
			RoadType:      "R",
			Latitude:      48.8566,
			Longitude:     2.3522,
			Automated24x7: true,
			Services:      []string{"Boutique alimentaire"},
			Prices: []station.SourcePrice{
				{Fuel: "gazole", Price: 1.8, UpdatedAt: &now},
				{Fuel: "sp95", Price: 1.9, UpdatedAt: &now},
			},
		},
		{
			ID:         2,
			Address:    "2 avenue de la République",
			City:       "Montreuil",
			PostalCode: "93100",
			Department: "Seine-Saint-Denis",
			Region:     "Île-de-France",
			RoadType:   "R",
			Latitude:   48.863,
			Longitude:  2.443,
			Prices: []station.SourcePrice{
				{Fuel: "gazole", Price: 1.75, UpdatedAt: &now},
			},
		},
	}

	if err := store.SaveBatch(ctx, runID, stations); err != nil {
		t.Fatalf("save batch: %v", err)
	}
	if pruned, err := store.PruneStations(ctx, runID); err != nil || pruned != 0 {
		t.Fatalf("prune: pruned=%d err=%v", pruned, err)
	}
	if err := store.FinishSync(ctx, runID, "success", len(stations), nil); err != nil {
		t.Fatalf("finish sync: %v", err)
	}

	found, err := store.Search(ctx, station.SearchInput{
		Lat:      48.8566,
		Lon:      2.3522,
		RadiusKM: 10,
		Fuel:     "gazole",
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(found) != 2 {
		t.Fatalf("search returned %d stations, want 2", len(found))
	}
	if found[0].ID != 1 {
		t.Fatalf("nearest station = %d, want 1", found[0].ID)
	}
	if found[0].Price.Fuel != "gazole" || found[0].Price.Price != 1.8 {
		t.Fatalf("unexpected price: %#v", found[0].Price)
	}
	if !found[0].Automated24x7 {
		t.Fatal("expected automated 24/7 station")
	}

	detail, err := store.Get(ctx, 1)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(detail.Prices) != 2 {
		t.Fatalf("detail prices = %#v", detail.Prices)
	}

	stats, err := store.Stats(ctx)
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if stats.StationCount != 2 {
		t.Fatalf("station count = %d", stats.StationCount)
	}
	if stats.LastSync == nil || stats.LastSync.Status != "success" {
		t.Fatalf("last sync = %#v", stats.LastSync)
	}
	if stats.PriceUpdatedAt == nil {
		t.Fatal("missing latest price date")
	}

	// A second run that only sees station 1 must prune station 2.
	runID, err = store.BeginSync(ctx)
	if err != nil {
		t.Fatalf("begin second sync: %v", err)
	}
	if err := store.SaveBatch(ctx, runID, stations[:1]); err != nil {
		t.Fatalf("save second batch: %v", err)
	}
	if pruned, err := store.PruneStations(ctx, runID); err != nil || pruned != 1 {
		t.Fatalf("second prune: pruned=%d err=%v", pruned, err)
	}
}

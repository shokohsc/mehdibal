package opendata

import (
	"encoding/json"
	"testing"
)

func TestRecordStation(t *testing.T) {
	price := 1.857
	maj := "2026-12-05T08:30:00+00:00"
	rec := record{
		ID:         34150003,
		Address:    " Route de Pézenas ",
		City:       " Gignac ",
		PostalCode: "34150",
		Department: "Hérault",
		Region:     "Occitanie",
		RoadType:   "R",
		Geom: &struct {
			Lat float64 `json:"lat"`
			Lon float64 `json:"lon"`
		}{Lat: 43.651, Lon: 3.547},
		Services:  `{"service":["Bar","Bar","Station de gonflage"]}`,
		Automated: "Oui",
		Hours:     `{"@automate-24-24":"1","jour":[]}`,
		E10Price:  &price,
		E10Maj:    &maj,
	}

	st, ok := rec.station()
	if !ok {
		t.Fatal("expected station to be valid")
	}

	if st.ID != 34150003 {
		t.Fatalf("id = %d", st.ID)
	}
	if st.Address != "Route de Pézenas" || st.City != "Gignac" {
		t.Fatalf("unexpected strings: %#v", st)
	}
	if st.Latitude != 43.651 || st.Longitude != 3.547 {
		t.Fatalf("unexpected coordinates: %f, %f", st.Latitude, st.Longitude)
	}
	if !st.Automated24x7 {
		t.Fatal("expected automated 24/7")
	}
	if len(st.Services) != 2 {
		t.Fatalf("services = %#v", st.Services)
	}
	if len(st.Prices) != 1 || st.Prices[0].Fuel != "e10" || st.Prices[0].Price != 1.857 {
		t.Fatalf("prices = %#v", st.Prices)
	}
	if st.Prices[0].UpdatedAt == nil {
		t.Fatal("expected price update time")
	}
	if !json.Valid(st.OpeningHours) {
		t.Fatalf("opening hours = %q", st.OpeningHours)
	}
}

func TestRecordStationFallsBackToScaledCoordinates(t *testing.T) {
	rec := record{
		ID:        1,
		Latitude:  "4365100",
		Longitude: "354700",
	}

	st, ok := rec.station()
	if !ok {
		t.Fatal("expected station to be valid")
	}
	if st.Latitude != 43.651 || st.Longitude != 3.547 {
		t.Fatalf("coordinates = %f, %f", st.Latitude, st.Longitude)
	}
}

func TestRecordStationRejectsMissingCoordinates(t *testing.T) {
	if _, ok := (record{ID: 1}).station(); ok {
		t.Fatal("expected station without coordinates to be rejected")
	}
}

func TestParseServicesSingleValue(t *testing.T) {
	services := parseServices(`{"service":"Boutique"}`)
	if len(services) != 1 || services[0] != "Boutique" {
		t.Fatalf("services = %#v", services)
	}
}

func TestParseAutomatedFromHours(t *testing.T) {
	if !parseAutomated("", `{"@automate-24-24":"1"}`) {
		t.Fatal("expected automated to be true")
	}
	if parseAutomated("Non", `{}`) {
		t.Fatal("expected automated to be false")
	}
}

// Package opendata reads the French government fuel-price feed.
package opendata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gasmeup-fr/internal/station"
)

const maxResponseBytes = 256 << 20

// Source fetches the Opendatasoft JSON export of the DGCCRF instant feed.
type Source struct {
	url    string
	client *http.Client
}

// New creates an Opendatasoft source.
func New(datasetURL string) *Source {
	return &Source{
		url:    datasetURL,
		client: &http.Client{Timeout: 5 * time.Minute},
	}
}

// Fetch downloads and maps the complete station catalog.
func (s *Source) Fetch(ctx context.Context) ([]station.SourceStation, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url, nil)
	if err != nil {
		return nil, fmt.Errorf("build open data request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "PleinMalin/0.1 (fuel price comparison)")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download open data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, fmt.Errorf("open data returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(snippet)))
	}

	var records []record
	decoder := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes))
	if err := decoder.Decode(&records); err != nil {
		return nil, fmt.Errorf("decode open data: %w", err)
	}
	if len(records) == 0 {
		return nil, errors.New("open data returned no records")
	}

	stations := make([]station.SourceStation, 0, len(records))
	index := make(map[int64]int, len(records))
	for _, rec := range records {
		st, ok := rec.station()
		if !ok {
			continue
		}
		if i, exists := index[st.ID]; exists {
			stations[i] = st
			continue
		}
		index[st.ID] = len(stations)
		stations = append(stations, st)
	}

	if len(stations) == 0 {
		return nil, errors.New("open data contained no valid stations")
	}
	return stations, nil
}

type record struct {
	ID         int64  `json:"id"`
	Address    string `json:"adresse"`
	City       string `json:"ville"`
	PostalCode string `json:"cp"`
	Department string `json:"departement"`
	Region     string `json:"region"`
	RoadType   string `json:"pop"`
	Latitude   string `json:"latitude"`
	Longitude  string `json:"longitude"`
	Hours      string `json:"horaires"`
	Services   string `json:"services"`
	Automated  string `json:"horaires_automate_24_24"`
	Geom       *struct {
		Lat float64 `json:"lat"`
		Lon float64 `json:"lon"`
	} `json:"geom"`

	GazolePrice *float64 `json:"gazole_prix"`
	GazoleMaj   *string  `json:"gazole_maj"`
	SP95Price   *float64 `json:"sp95_prix"`
	SP95Maj     *string  `json:"sp95_maj"`
	SP98Price   *float64 `json:"sp98_prix"`
	SP98Maj     *string  `json:"sp98_maj"`
	E10Price    *float64 `json:"e10_prix"`
	E10Maj      *string  `json:"e10_maj"`
	E85Price    *float64 `json:"e85_prix"`
	E85Maj      *string  `json:"e85_maj"`
	GPLcPrice   *float64 `json:"gplc_prix"`
	GPLcMaj     *string  `json:"gplc_maj"`
}

func (r record) station() (station.SourceStation, bool) {
	if r.ID <= 0 {
		return station.SourceStation{}, false
	}

	lat, lon := r.coordinates()
	if !validCoordinates(lat, lon) {
		return station.SourceStation{}, false
	}

	prices := make([]station.SourcePrice, 0, 6)
	for _, candidate := range []struct {
		fuel  string
		price *float64
		maj   *string
	}{
		{"gazole", r.GazolePrice, r.GazoleMaj},
		{"sp95", r.SP95Price, r.SP95Maj},
		{"sp98", r.SP98Price, r.SP98Maj},
		{"e10", r.E10Price, r.E10Maj},
		{"e85", r.E85Price, r.E85Maj},
		{"gplc", r.GPLcPrice, r.GPLcMaj},
	} {
		if candidate.price == nil || *candidate.price <= 0 || *candidate.price >= 20 {
			continue
		}
		prices = append(prices, station.SourcePrice{
			Fuel:      candidate.fuel,
			Price:     *candidate.price,
			UpdatedAt: parseTime(candidate.maj),
		})
	}

	st := station.SourceStation{
		ID:            r.ID,
		Address:       strings.TrimSpace(r.Address),
		City:          strings.TrimSpace(r.City),
		PostalCode:    strings.TrimSpace(r.PostalCode),
		Department:    strings.TrimSpace(r.Department),
		Region:        strings.TrimSpace(r.Region),
		RoadType:      strings.TrimSpace(r.RoadType),
		Latitude:      lat,
		Longitude:     lon,
		Automated24x7: parseAutomated(r.Automated, r.Hours),
		Services:      parseServices(r.Services),
		Prices:        prices,
	}
	if json.Valid([]byte(r.Hours)) {
		st.OpeningHours = json.RawMessage(r.Hours)
	}

	return st, true
}

func (r record) coordinates() (lat, lon float64) {
	if r.Geom != nil && validCoordinates(r.Geom.Lat, r.Geom.Lon) {
		return r.Geom.Lat, r.Geom.Lon
	}

	scaledLat, latErr := strconv.ParseFloat(strings.TrimSpace(r.Latitude), 64)
	scaledLon, lonErr := strconv.ParseFloat(strings.TrimSpace(r.Longitude), 64)
	if latErr != nil || lonErr != nil {
		return 0, 0
	}
	return scaledLat / 100000, scaledLon / 100000
}

func validCoordinates(lat, lon float64) bool {
	return lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180 && !(lat == 0 && lon == 0)
}

func parseTime(raw *string) *time.Time {
	if raw == nil {
		return nil
	}
	value := strings.TrimSpace(*raw)
	if value == "" {
		return nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, value); err == nil {
			return &t
		}
	}
	return nil
}

func parseAutomated(automated, hours string) bool {
	if strings.EqualFold(strings.TrimSpace(automated), "oui") {
		return true
	}
	var parsed struct {
		Automate string `json:"@automate-24-24"`
	}
	if err := json.Unmarshal([]byte(hours), &parsed); err == nil && parsed.Automate == "1" {
		return true
	}
	return false
}

func parseServices(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}

	var wrapper struct {
		Service json.RawMessage `json:"service"`
	}
	if err := json.Unmarshal([]byte(raw), &wrapper); err != nil || len(wrapper.Service) == 0 {
		return []string{}
	}

	var list []string
	if err := json.Unmarshal(wrapper.Service, &list); err == nil {
		return dedupe(list)
	}

	var single string
	if err := json.Unmarshal(wrapper.Service, &single); err == nil && single != "" {
		return []string{single}
	}

	return []string{}
}

func dedupe(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

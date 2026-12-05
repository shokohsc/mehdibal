package geo

import (
	"math"
	"testing"
)

func TestHaversineParisLyon(t *testing.T) {
	got := Haversine(48.8566, 2.3522, 45.7640, 4.8357)
	want := 391.0
	if math.Abs(got-want) > 5 {
		t.Fatalf("distance = %.1f km, want about %.1f", got, want)
	}
}

func TestBoundingBoxContainsRadius(t *testing.T) {
	lat, lon, radius := 48.8566, 2.3522, 20.0
	minLat, minLon, maxLat, maxLon := BoundingBox(lat, lon, radius)

	if minLat >= lat || maxLat <= lat || minLon >= lon || maxLon <= lon {
		t.Fatalf("invalid box: %f %f %f %f", minLat, minLon, maxLat, maxLon)
	}

	// A point due north at the edge of the radius must fit in the box.
	edge := Haversine(lat, lon, maxLat, lon)
	if edge < radius {
		t.Fatalf("north edge distance = %.2f km, want >= %.2f", edge, radius)
	}
}

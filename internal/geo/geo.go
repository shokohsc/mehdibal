// Package geo contains small spherical-geometry helpers.
package geo

import "math"

const earthRadiusKM = 6371.0088

// Haversine returns the great-circle distance in kilometres.
func Haversine(lat1, lon1, lat2, lon2 float64) float64 {
	rlat1 := radians(lat1)
	rlat2 := radians(lat2)
	dlat := radians(lat2 - lat1)
	dlon := radians(lon2 - lon1)

	a := math.Sin(dlat/2)*math.Sin(dlat/2) +
		math.Cos(rlat1)*math.Cos(rlat2)*math.Sin(dlon/2)*math.Sin(dlon/2)
	return 2 * earthRadiusKM * math.Asin(math.Min(1, math.Sqrt(a)))
}

// BoundingBox returns the latitude/longitude bounds that contain every point
// within radiusKM of (lat, lon). It is deliberately conservative.
func BoundingBox(lat, lon, radiusKM float64) (minLat, minLon, maxLat, maxLon float64) {
	latDelta := radiusKM / 111.0
	cosLat := math.Cos(radians(lat))
	if math.Abs(cosLat) < 1e-6 {
		return -90, -180, 90, 180
	}
	lonDelta := radiusKM / (111.0 * math.Abs(cosLat))
	return lat - latDelta, lon - lonDelta, lat + latDelta, lon + lonDelta
}

func radians(deg float64) float64 { return deg * math.Pi / 180 }

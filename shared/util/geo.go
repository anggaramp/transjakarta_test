package util

import (
	"math"
	"math/rand"
	"time"
)

func CalculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000 // Earth radius in meters

	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180

	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Sin(dLon/2)*math.Sin(dLon/2)*math.Cos(lat1Rad)*math.Cos(lat2Rad)

	return R * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

const (
	minLat = -6.3700
	maxLat = -6.0900
	minLng = 106.6900
	maxLng = 106.9900
)

func RandomJakartaLatLng() (float64, float64) {
	rand.Seed(time.Now().UnixNano())

	lat := minLat + rand.Float64()*(maxLat-minLat)
	lng := minLng + rand.Float64()*(maxLng-minLng)

	return lat, lng
}

func RandomPointWithinRadius(lat, lng, radiusMeters float64) (float64, float64) {
	const earthRadius = 6378137.0 // Earth radius in meters

	// random distance & angle
	r := radiusMeters * math.Sqrt(rand.Float64())
	theta := rand.Float64() * 2 * math.Pi

	// offset coordinates
	dLat := r * math.Cos(theta) / earthRadius
	dLng := r * math.Sin(theta) / (earthRadius * math.Cos(lat*math.Pi/180))

	// new coordinates
	newLat := lat + (dLat * 180 / math.Pi)
	newLng := lng + (dLng * 180 / math.Pi)

	return newLat, newLng
}

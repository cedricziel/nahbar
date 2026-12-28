package addressbook

import (
	"math"

	"matthias/api/internal/travel"
)

// fromUTM32 converts ETRS89 / UTM zone 32N (EPSG:25832) to latitude and
// longitude with the Krüger series, exact to well below a metre in Germany.
func fromUTM32(east, north float64) travel.Point {
	const (
		semiMajor   = 6378137.0
		flattening  = 1 / 298.257222101
		scale       = 0.9996
		falseEast   = 500000.0
		centralLng  = 9.0
		n           = flattening / (2 - flattening)
		rectifying  = semiMajor / (1 + n) * (1 + n*n/4 + n*n*n*n/64)
		radToDegree = 180 / math.Pi
	)
	beta := [3]float64{n/2 - 2*n*n/3 + 37*n*n*n/96, n*n/48 + n*n*n/15, 17 * n * n * n / 480}
	delta := [3]float64{2*n - 2*n*n/3 - 2*n*n*n, 7*n*n/3 - 8*n*n*n/5, 56 * n * n * n / 15}

	xi, eta := north/(scale*rectifying), (east-falseEast)/(scale*rectifying)
	xiP, etaP := xi, eta
	for i, b := range beta {
		k := 2 * float64(i+1)
		xiP -= b * math.Sin(k*xi) * math.Cosh(k*eta)
		etaP -= b * math.Cos(k*xi) * math.Sinh(k*eta)
	}
	chi := math.Asin(math.Sin(xiP) / math.Cosh(etaP))
	lat := chi
	for i, d := range delta {
		lat += d * math.Sin(2*float64(i+1)*chi)
	}
	return travel.Point{Lat: lat * radToDegree, Lng: centralLng + math.Atan2(math.Sinh(etaP), math.Cos(xiP))*radToDegree}
}

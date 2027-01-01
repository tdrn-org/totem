/*
 * Copyright (c) 2026-2027 Holger de Carne
 * SPDX-License-Identifier: Apache-2.0
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package coords

import (
	"fmt"
	"math"
)

type BoundingBox struct {
	LatMin float64
	LatMax float64
	LonMin float64
	LonMax float64
}

func (bb *BoundingBox) String() string {
	return fmt.Sprintf("%.06f:%.06f, %.06f:%.06f", bb.LatMin, bb.LatMax, bb.LonMin, bb.LonMax)
}

func (bb *BoundingBox) Normalize() {
	bb.LatMax = math.Max(bb.LatMin, bb.LatMax)
	bb.LatMin = normalizeLat(bb.LatMin)
	bb.LatMax = normalizeLat(bb.LatMax)
	if bb.LonMin <= bb.LonMax {
		bb.LonMin, bb.LonMax = normalizeLon(bb.LonMin, bb.LonMax)
	} else {
		bb.LonMax, bb.LonMin = normalizeLon(bb.LonMax, bb.LonMin)
	}
}

func GetBoundingBox(lat, lon, radius float64) *BoundingBox {
	const kmPerDegreeLat float64 = 111.32
	deltaLat := radius / kmPerDegreeLat
	normalizedLat := normalizeLat(lat)
	latMin := math.Max(-90.0, normalizedLat-deltaLat)
	latMax := math.Min(normalizedLat+deltaLat, 90.0)
	deltaLon := 360.0
	if -90.0 < latMin && latMax < 90.0 {
		maxAbsLat := math.Max(math.Abs(normalizeLat(latMin)), math.Abs(normalizeLat(latMax)))
		radLat := maxAbsLat * (math.Pi / 180.0)
		deltaLon = radius / (kmPerDegreeLat * math.Cos(radLat))
	}
	lonMin, lonMax := normalizeLon(lon-deltaLon, lon+deltaLon)
	return &BoundingBox{
		LatMin: latMin,
		LatMax: latMax,
		LonMin: lonMin,
		LonMax: lonMax,
	}
}

func normalizeLat(lat float64) float64 {
	return math.Max(-90.0, math.Min(lat, 90.0))
}

func normalizeLon(minLon, maxLon float64) (float64, float64) {
	normalizedMin := minLon
	normalizedMax := maxLon
	for normalizedMax-normalizedMin > 360.0 {
		normalizedMin += 360.0
	}
	for normalizedMin < -180.0 {
		normalizedMin += 360.0
		normalizedMax += 360.0
	}
	for normalizedMax > 180.0 {
		normalizedMin -= 360.0
		normalizedMax -= 360.0
	}
	return normalizedMin, normalizedMax
}

func DistanceKM(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusKm = 6371.0
	dLat := (lat2 - lat1) * (math.Pi / 180.0)
	dLon := (lon2 - lon1) * (math.Pi / 180.0)
	lat1Rad := lat1 * (math.Pi / 180.0)
	lat2Rad := lat2 * (math.Pi / 180.0)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Sin(dLon/2)*math.Sin(dLon/2)*math.Cos(lat1Rad)*math.Cos(lat2Rad)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusKm * c
}

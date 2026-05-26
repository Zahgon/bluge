//  Copyright (c) 2020 Couchbase, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// 		http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package geo

import (
	"math"
)

// GeoBits is the number of bits used for a single geo point
// Currently this is 32bits for lon and 32bits for lat
var GeoBits uint = 32

var minLon = -180.0
var minLat = -90.0
var maxLon = 180.0
var maxLat = 90.0
var minLonRad = minLon * degreesToRadian
var minLatRad = minLat * degreesToRadian
var maxLonRad = maxLon * degreesToRadian
var maxLatRad = maxLat * degreesToRadian
var geoTolerance = 1e-6

const uint64One uint64 = 0x1

var lonScale = float64((uint64One<<GeoBits)-1) / 360.0
var latScale = float64((uint64One<<GeoBits)-1) / 180.0

var geoHashMaxLength = 12

// Point represents a geo point.
type Point struct {
	Lon float64 `json:"lon"`
	Lat float64 `json:"lat"`
}

// MortonHash computes the morton hash value for the provided geo point
// This point is ordered as lon, lat.
func MortonHash(lon, lat float64) uint64 { _ = "STUB: not implemented"; return 0 }

func scaleLon(lon float64) uint64 { _ = "STUB: not implemented"; return 0 }

func scaleLat(lat float64) uint64 { _ = "STUB: not implemented"; return 0 }

// MortonUnhashLon extracts the longitude value from the provided morton hash.
func MortonUnhashLon(hash uint64) float64 { _ = "STUB: not implemented"; return 0 }

// MortonUnhashLat extracts the latitude value from the provided morton hash.
func MortonUnhashLat(hash uint64) float64 { _ = "STUB: not implemented"; return 0 }

func unscaleLon(lon uint64) float64 { _ = "STUB: not implemented"; return 0 }

func unscaleLat(lat uint64) float64 { _ = "STUB: not implemented"; return 0 }

// compareGeo will compare two float values and see if they are the same
// taking into consideration a known geo tolerance.
func compareGeo(a, b float64) float64 { _ = "STUB: not implemented"; return 0 }

// RectIntersects checks whether rectangles a and b intersect
func RectIntersects(aMinX, aMinY, aMaxX, aMaxY, bMinX, bMinY, bMaxX, bMaxY float64) bool {
	_ = "STUB: not implemented"
	return false
}

// RectWithin checks whether box a is within box b
func RectWithin(aMinX, aMinY, aMaxX, aMaxY, bMinX, bMinY, bMaxX, bMaxY float64) bool {
	_ = "STUB: not implemented"
	return false
}

// BoundingBoxContains checks whether the lon/lat point is within the box
func BoundingBoxContains(lon, lat, minLon, minLat, maxLon, maxLat float64) bool {
	_ = "STUB: not implemented"
	return false
}

const degreesToRadian = math.Pi / 180
const radiansToDegrees = 180 / math.Pi

// DegreesToRadians converts an angle in degrees to radians
func DegreesToRadians(d float64) float64 { _ = "STUB: not implemented"; return 0 }

// RadiansToDegrees converts an angle in radians to degress
func RadiansToDegrees(r float64) float64 { _ = "STUB: not implemented"; return 0 }

var earthMeanRadiusMeters = 6371008.7714

func RectFromPointDistance(lon, lat, dist float64) (topLeftLon, topLeftLat, bottomRightLon, bottomRightLat float64, err error) {
	_ = "STUB: not implemented"
	return 0, 0, 0, 0, nil
}

// pole is inside distance

func checkLatitude(latitude float64) error { _ = "STUB: not implemented"; return nil }

func checkLongitude(longitude float64) error { _ = "STUB: not implemented"; return nil }

func BoundingRectangleForPolygon(polygon []Point) (
	topLeftLon, topLeftLat, bottomRightLon, bottomRightLat float64, err error) {
	_ = "STUB: not implemented"
	return 0, 0, 0, 0, nil
}

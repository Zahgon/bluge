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
	"reflect"
)

const lonLatSliceLen = 2

// ExtractGeoPoint takes an arbitrary interface{} and tries it's best to
// interpret it is as geo point.  Supported formats:
// Container:
// slice length 2 (GeoJSON)
//
//	first element lon, second element lat
//
// string (coordinates separated by comma, or a geohash)
//
//	first element lat, second element lon
//
// map[string]interface{}
//
//	exact keys lat and lon or lng
//
// struct
//
//	w/exported fields case-insensitive match on lat and lon or lng
//
// struct
//
//	satisfying Later and Loner or Lnger interfaces
//
// in all cases values must be some sort of numeric-like thing: int/uint/float
func ExtractGeoPoint(thing interface{}) (lon, lat float64, success bool) {
	_ = "STUB: not implemented"
	return 0, 0, false
}

// is it a slice

// is it a string

// is it a map

// now try reflection on struct fields

// last hope, some interfaces
// lon

// lat

func extractStruct(thingVal reflect.Value, thingTyp reflect.Type) (lon float64, foundLon bool, lat float64, foundLat bool) {
	_ = "STUB: not implemented"
	return 0, false, 0, false
}

func extractMap(l map[string]interface{}) (lon float64, foundLon bool, lat float64, foundLat bool) {
	_ = "STUB: not implemented"
	return 0, false, 0, false
}

func extractString(thingVal reflect.Value) (lon float64, foundLon bool, lat float64, foundLat bool) {
	_ = "STUB: not implemented"
	return 0, false, 0, false
}

// geo point with coordinates split by comma

// trim any leading or trailing white spaces

func extractSlice(thingVal reflect.Value) (lon float64, foundLon bool, lat float64, foundLat bool) {
	_ = "STUB: not implemented"
	// must be length 2
	return 0, false, 0, false
}

// extract numeric value (if possible) and returns a float64
func extractNumericVal(v interface{}) (float64, bool) { _ = "STUB: not implemented"; return 0, false }

// various support interfaces which can be used to find lat/lon
type loner interface {
	Lon() float64
}

type later interface {
	Lat() float64
}

type lnger interface {
	Lng() float64
}

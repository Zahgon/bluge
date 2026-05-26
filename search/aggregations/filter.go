//  Copyright (c) 2020 The Bluge Authors.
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

package aggregations

import (
	"time"

	"github.com/blugelabs/bluge/numeric/geo"

	"github.com/blugelabs/bluge/search"
)

type FilteringTextSource struct {
	source search.TextValuesSource
	filter func([]byte) bool
}

func FilterText(source search.TextValuesSource, filter func([]byte) bool) *FilteringTextSource {
	_ = "STUB: not implemented"
	return nil
}

func (f *FilteringTextSource) Fields() []string { _ = "STUB: not implemented"; return nil }

func (f *FilteringTextSource) Values(match *search.DocumentMatch) [][]byte {
	_ = "STUB: not implemented"
	return nil
}

type FilteringNumericSource struct {
	source search.NumericValuesSource
	filter func(float64) bool
}

func FilterNumeric(source search.NumericValuesSource, filter func(float64) bool) *FilteringNumericSource {
	_ = "STUB: not implemented"
	return nil
}

func (f *FilteringNumericSource) Fields() []string { _ = "STUB: not implemented"; return nil }

func (f *FilteringNumericSource) Numbers(match *search.DocumentMatch) []float64 {
	_ = "STUB: not implemented"
	return nil
}

type FilteringDateSource struct {
	source search.DateValuesSource
	filter func(time.Time) bool
}

func FilterDate(source search.DateValuesSource, filter func(time.Time) bool) *FilteringDateSource {
	_ = "STUB: not implemented"
	return nil
}

func (f *FilteringDateSource) Fields() []string { _ = "STUB: not implemented"; return nil }

func (f *FilteringDateSource) Dates(match *search.DocumentMatch) []time.Time {
	_ = "STUB: not implemented"
	return nil
}

type FilteringGeoPointSource struct {
	source search.GeoPointValuesSource
	filter func(*geo.Point) bool
}

func FilterGeoPoint(source search.GeoPointValuesSource, filter func(*geo.Point) bool) *FilteringGeoPointSource {
	_ = "STUB: not implemented"
	return nil
}

func (f *FilteringGeoPointSource) Fields() []string { _ = "STUB: not implemented"; return nil }

func (f *FilteringGeoPointSource) GeoPoints(match *search.DocumentMatch) []*geo.Point {
	_ = "STUB: not implemented"
	return nil
}

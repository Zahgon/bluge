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

package searcher

import (
	"github.com/blugelabs/bluge/numeric"
	"github.com/blugelabs/bluge/numeric/geo"
	"github.com/blugelabs/bluge/search"
	segment "github.com/blugelabs/bluge_segment_api"
)

type filterFunc func(key []byte) bool

var GeoBitsShift1 = geo.GeoBits << 1
var GeoBitsShift1Minus1 = GeoBitsShift1 - 1

func NewGeoBoundingBoxSearcher(indexReader search.Reader, minLon, minLat,
	maxLon, maxLat float64, field string, boost float64, scorer search.Scorer,
	compScorer search.CompositeScorer, options search.SearcherOptions,
	checkBoundaries bool, precisionStep uint) (
	search.Searcher, error) {
	_ = "STUB: not implemented"
	// track list of opened searchers, for cleanup on early exit
	return *new(search.Searcher), nil
}

// do math to produce list of terms needed for this search

// add filter to check points near the boundary

func ComputeGeoRange(term uint64, shift uint,
	sminLon, sminLat, smaxLon, smaxLat float64, checkBoundaries bool,
	indexReader search.Reader, field string, precisionStep uint) (
	onBoundary, notOnBoundary [][]byte, err error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func buildRectFilter(dvReader segment.DocumentValueReader, minLon, minLat, maxLon, maxLat float64) FilterFunc {
	_ = "STUB: not implemented"
	return *new(FilterFunc)
}

// check geo matches against all numeric type terms indexed

// only consider the values which are shifted 0

type closeFunc func() error

func buildIsIndexedFunc(indexReader search.Reader, field string) (isIndexed filterFunc, closeF closeFunc, err error) {
	_ = "STUB: not implemented"
	return *new(filterFunc), *new(closeFunc), nil
}

const maxValidShift = 63

type geoRangeCompute struct {
	preAllocBytesLen                   int
	preAllocBytes                      []byte
	sminLon, sminLat, smaxLon, smaxLat float64
	checkBoundaries                    bool
	onBoundary, notOnBoundary          [][]byte
	isIndexed                          func(term []byte) bool
	geoDetailLevel                     uint
	precisionStep                      uint
}

func (grc *geoRangeCompute) makePrefixCoded(in int64, shift uint) (rv numeric.PrefixCoded) {
	_ = "STUB: not implemented"
	return *new(numeric.PrefixCoded)
}

func (grc *geoRangeCompute) computeGeoRange(term uint64, shift uint) {
	_ = "STUB: not implemented"
	return
}

func (grc *geoRangeCompute) relateAndRecurse(start, end uint64, res uint) {
	_ = "STUB: not implemented"
	return
}

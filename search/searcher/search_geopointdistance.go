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
	"github.com/blugelabs/bluge/search"
	segment "github.com/blugelabs/bluge_segment_api"
)

func NewGeoPointDistanceSearcher(indexReader search.Reader, centerLon,
	centerLat, dist float64, field string, boost float64, scorer search.Scorer,
	compScorer search.CompositeScorer, options search.SearcherOptions,
	precisionStep uint) (search.Searcher, error) {
	_ = "STUB: not implemented"
	// compute bounding box containing the circle
	return *new(search.Searcher), nil
}

// build a searcher for the box

// wrap it in a filtering searcher which checks the actual distance

// boxSearcher builds a searcher for the described bounding box
// if the desired box crosses the dateline, it is automatically split into
// two boxes joined through a disjunction searcher
func boxSearcher(indexReader search.Reader,
	topLeftLon, topLeftLat, bottomRightLon, bottomRightLat float64,
	field string, boost float64, scorer search.Scorer, compScorer search.CompositeScorer,
	options search.SearcherOptions, checkBoundaries bool, precisionStep uint) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

// cross date line, rewrite as two parts

// build geoboundingbox searcher for that bounding box

func buildDistFilter(dvReader segment.DocumentValueReader, centerLon, centerLat, maxDist float64) FilterFunc {
	_ = "STUB: not implemented"
	return *new(FilterFunc)
}

// check geo matches against all numeric type terms indexed

// only consider the values which are shifted 0

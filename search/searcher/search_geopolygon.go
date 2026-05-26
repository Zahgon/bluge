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
	segment "github.com/blugelabs/bluge_segment_api"

	"github.com/blugelabs/bluge/numeric/geo"
	"github.com/blugelabs/bluge/search"
)

const minPointsInPolygon = 3

func NewGeoBoundedPolygonSearcher(indexReader search.Reader,
	polygon []geo.Point, field string, boost float64, scorer search.Scorer,
	compScorer search.CompositeScorer, options search.SearcherOptions,
	precisionStep uint) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

// compute the bounding box enclosing the polygon

// build a searcher for the bounding box on the polygon

// wrap it in a filtering searcher that checks for the polygon inclusivity

const float64EqualityThreshold = 1e-6

func almostEqual(a, b float64) bool { _ = "STUB: not implemented"; return false }

// buildPolygonFilter returns true if the point lies inside the
// polygon. It is based on the ray-casting technique as referred
// here: https://wrf.ecse.rpi.edu/nikola/pubdetails/pnpoly.html
func buildPolygonFilter(dvReader segment.DocumentValueReader, polygon []geo.Point) FilterFunc {
	_ = "STUB: not implemented"
	return *new(FilterFunc)
}

// check geo matches against all numeric type terms indexed

// only consider the values which are shifted 0

// Note: this approach works for points which are strictly inside
// the polygon. ie it might fail for certain points on the polygon boundaries.

// check for a direct vertex match

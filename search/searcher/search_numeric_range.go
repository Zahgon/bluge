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
)

func NewNumericRangeSearcher(indexReader search.Reader,
	min, max float64, inclusiveMin, inclusiveMax bool, field string,
	boost float64, scorer search.Scorer, compScorer search.CompositeScorer,
	options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

// find all the ranges

// FIXME hard-coded precision, should match field declaration

// cannot return MatchNoneSearcher because of interaction with
// commit f391b991c20f02681bacd197afc6d8aed444e132

type termRange struct {
	startTerm []byte
	endTerm   []byte
}

func (t *termRange) Enumerate(filter filterFunc) [][]byte { _ = "STUB: not implemented"; return nil }

func incrementBytes(in []byte) []byte { _ = "STUB: not implemented"; return nil }

// didn't overflow, so stop

type termRanges []*termRange

func (tr termRanges) Enumerate(filter filterFunc) [][]byte { _ = "STUB: not implemented"; return nil }

func splitInt64Range(minBound, maxBound int64, precisionStep uint) termRanges {
	_ = "STUB: not implemented"
	return *new(termRanges)
}

// We are in the lowest precision or the next precision is not available.

// exit the split recursion loop

// recurse to next precision

func newRange(minBound, maxBound int64, shift uint) *termRange {
	_ = "STUB: not implemented"
	return nil
}

func newRangeBytes(minBytes, maxBytes []byte) *termRange { _ = "STUB: not implemented"; return nil }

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

	"github.com/blugelabs/bluge/search"
)

type DisjunctionSliceSearcher struct {
	searchers    OrderedSearcherList
	numSearchers int
	currs        []*search.DocumentMatch
	scorer       search.CompositeScorer
	min          int
	matching     []*search.DocumentMatch
	matchingIdxs []int
	initialized  bool
	options      search.SearcherOptions
}

func newDisjunctionSliceSearcher(qsearchers []search.Searcher, min int, scorer search.CompositeScorer, options search.SearcherOptions,
	limit bool) (
	*DisjunctionSliceSearcher, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// build the downstream searchers

// sort the searchers

// build our searcher

func (s *DisjunctionSliceSearcher) Size() int { _ = "STUB: not implemented"; return 0 }

func (s *DisjunctionSliceSearcher) initSearchers(ctx *search.Context) error {
	_ = "STUB: not implemented"

	// get all searchers pointing at their first match
	return nil
}

func (s *DisjunctionSliceSearcher) updateMatches() error { _ = "STUB: not implemented"; return nil }

func (s *DisjunctionSliceSearcher) Next(ctx *search.Context) (
	*search.DocumentMatch, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// score this match

// invoke next on all the matching searchers

func (s *DisjunctionSliceSearcher) Advance(ctx *search.Context,
	number uint64) (*search.DocumentMatch, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// get all searchers pointing at their first match

func (s *DisjunctionSliceSearcher) Count() uint64 {
	_ = "STUB: not implemented"
	// for now return a worst case
	return 0
}

func (s *DisjunctionSliceSearcher) Close() (rv error) { _ = "STUB: not implemented"; return nil }

func (s *DisjunctionSliceSearcher) Min() int { _ = "STUB: not implemented"; return 0 }

func (s *DisjunctionSliceSearcher) DocumentMatchPoolSize() int { _ = "STUB: not implemented"; return 0 }

// a disjunction searcher implements the index.Optimizable interface
// but only activates on an edge case where the disjunction is a
// wrapper around a single Optimizable child searcher
func (s *DisjunctionSliceSearcher) Optimize(kind string, octx segment.OptimizableContext) (
	segment.OptimizableContext, error) {
	_ = "STUB: not implemented"
	return *new(segment.OptimizableContext), nil
}

func docNumberCompare(a, b uint64) int { _ = "STUB: not implemented"; return 0 }

func (s *DisjunctionSliceSearcher) buildDocumentMatch(constituents []*search.DocumentMatch) *search.DocumentMatch {
	_ = "STUB: not implemented"
	return nil
}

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

type searcherCurr struct {
	searcher search.Searcher
	curr     *search.DocumentMatch
}

type DisjunctionHeapSearcher struct {
	numSearchers int
	scorer       search.CompositeScorer
	min          int
	initialized  bool
	searchers    []search.Searcher
	heap         []*searcherCurr

	matching      []*search.DocumentMatch
	matchingCurrs []*searcherCurr
	options       search.SearcherOptions
}

func newDisjunctionHeapSearcher(searchers []search.Searcher, min int, scorer search.CompositeScorer, options search.SearcherOptions,
	limit bool) (
	*DisjunctionHeapSearcher, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// build our searcher

func (s *DisjunctionHeapSearcher) Size() int { _ = "STUB: not implemented"; return 0 }

// for matchingCurrs and heap, just use static size * len
// since searchers and document matches already counted above

func (s *DisjunctionHeapSearcher) initSearchers(ctx *search.Context) error {
	_ = "STUB: not implemented"
	// alloc a single block of SearcherCurrs
	return nil
}

// get all searchers pointing at their first match

func (s *DisjunctionHeapSearcher) updateMatches() error { _ = "STUB: not implemented"; return nil }

// top of the heap is our next hit

// now as long as top of heap matches, keep popping

func (s *DisjunctionHeapSearcher) Next(ctx *search.Context) (
	*search.DocumentMatch, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// score this match

// invoke next on all the matching searchers

func (s *DisjunctionHeapSearcher) Advance(ctx *search.Context,
	number uint64) (*search.DocumentMatch, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// if there is anything in matching, toss it back onto the heap

// find all searchers that actually need to be advanced
// advance them, using s.matchingCurrs as temp storage

// now all of the searchers that we advanced have to be pushed back

// reset our temp space

func (s *DisjunctionHeapSearcher) Count() uint64 {
	_ = "STUB: not implemented"
	// for now return a worst case
	return 0
}

func (s *DisjunctionHeapSearcher) Close() (rv error) { _ = "STUB: not implemented"; return nil }

func (s *DisjunctionHeapSearcher) Min() int { _ = "STUB: not implemented"; return 0 }

func (s *DisjunctionHeapSearcher) DocumentMatchPoolSize() int { _ = "STUB: not implemented"; return 0 }

// a disjunction searcher implements the index.Optimizable interface
// but only activates on an edge case where the disjunction is a
// wrapper around a single Optimizable child searcher
func (s *DisjunctionHeapSearcher) Optimize(kind string, octx segment.OptimizableContext) (
	segment.OptimizableContext, error) {
	_ = "STUB: not implemented"
	return *new(segment.OptimizableContext), nil
}

// heap impl

func (s *DisjunctionHeapSearcher) Len() int { _ = "STUB: not implemented"; return 0 }

func (s *DisjunctionHeapSearcher) Less(i, j int) bool { _ = "STUB: not implemented"; return false }

func (s *DisjunctionHeapSearcher) Swap(i, j int) { _ = "STUB: not implemented"; return }

func (s *DisjunctionHeapSearcher) Push(x interface{}) { _ = "STUB: not implemented"; return }

func (s *DisjunctionHeapSearcher) Pop() interface{} { _ = "STUB: not implemented"; return nil }

func (s *DisjunctionHeapSearcher) buildDocumentMatch(constituents []*search.DocumentMatch) *search.DocumentMatch {
	_ = "STUB: not implemented"
	return nil
}

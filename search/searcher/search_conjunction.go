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

type ConjunctionSearcher struct {
	searchers   OrderedSearcherList
	currs       []*search.DocumentMatch
	maxIDIdx    int
	initialized bool
	options     search.SearcherOptions
	scorer      search.CompositeScorer
}

func NewConjunctionSearcher(indexReader search.Reader,
	qsearchers []search.Searcher, scorer search.CompositeScorer, options search.SearcherOptions) (
	search.Searcher, error) {
	_ = "STUB: not implemented"
	// build the sorted downstream searchers
	return *new(search.Searcher), nil
}

// attempt the "unadorned" conjunction optimization only when we
// do not need extra information like freq-norm's or term vectors

// build our searcher

// attempt push-down conjunction optimization when there's >1 searchers

func (s *ConjunctionSearcher) Size() int { _ = "STUB: not implemented"; return 0 }

func (s *ConjunctionSearcher) initSearchers(ctx *search.Context) error {
	_ = "STUB: not implemented"

	// get all searchers pointing at their first match
	return nil
}

func (s *ConjunctionSearcher) Next(ctx *search.Context) (*search.DocumentMatch, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// maxID < currs[i], so we found a new maxIDIdx

// advance the positions where [0 <= x < i], since we
// know they were equal to the former max entry

// maxID > currs[i], so need to advance searchers[i]

// don't bump i, so that we'll examine the just-advanced
// currs[i] again

// if we get here, a doc matched all readers, so score and add it

// we know all the searchers are pointing at the same thing
// so they all need to be bumped

// don't continue now, wait for the next call to Next()

func (s *ConjunctionSearcher) Advance(ctx *search.Context, number uint64) (*search.DocumentMatch, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *ConjunctionSearcher) advanceChild(ctx *search.Context, i int, number uint64) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func (s *ConjunctionSearcher) Count() uint64 {
	_ = "STUB: not implemented"
	// for now return a worst case
	return 0
}

func (s *ConjunctionSearcher) Close() (rv error) { _ = "STUB: not implemented"; return nil }

func (s *ConjunctionSearcher) Min() int { _ = "STUB: not implemented"; return 0 }

func (s *ConjunctionSearcher) DocumentMatchPoolSize() int { _ = "STUB: not implemented"; return 0 }

func (s *ConjunctionSearcher) buildDocumentMatch(constituents []*search.DocumentMatch) *search.DocumentMatch {
	_ = "STUB: not implemented"
	return nil
}

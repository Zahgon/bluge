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

type BooleanSearcher struct {
	mustSearcher    search.Searcher
	shouldSearcher  search.Searcher
	mustNotSearcher search.Searcher
	currMust        *search.DocumentMatch
	currShould      *search.DocumentMatch
	currMustNot     *search.DocumentMatch
	currentMatch    *search.DocumentMatch
	scorer          search.CompositeScorer
	matches         []*search.DocumentMatch
	initialized     bool
	done            bool
	options         search.SearcherOptions
}

func NewBooleanSearcher(mustSearcher, shouldSearcher, mustNotSearcher search.Searcher,
	scorer search.CompositeScorer, options search.SearcherOptions) (*BooleanSearcher, error) {
	_ = "STUB: not implemented"
	// build our searcher
	return nil, nil
}

func (s *BooleanSearcher) Size() int { _ = "STUB: not implemented"; return 0 }

func (s *BooleanSearcher) initSearchers(ctx *search.Context) error {
	_ = "STUB: not implemented"

	// get all searchers pointing at their first match
	return nil
}

func (s *BooleanSearcher) advanceNextMust(ctx *search.Context, skipReturn *search.DocumentMatch) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *BooleanSearcher) Next(ctx *search.Context) (*search.DocumentMatch, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *BooleanSearcher) nextInternal(ctx *search.Context) (rv *search.DocumentMatch, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// NOTE: shouldCmp will also be 1 when currShould == nil.

// advance should searcher to our candidate entry

// score bonus matches should

// match is OK anyway

// score bonus matches should

// match is OK anyway

func (s *BooleanSearcher) doesMustNotExcludeCandidate(ctx *search.Context) (excluded bool, err error) {
	_ = "STUB: not implemented"
	return false, nil
}

// advance must not searcher to our candidate entry

// the candidate is excluded

// the candidate is excluded

func (s *BooleanSearcher) buildConstituents() []*search.DocumentMatch {
	_ = "STUB: not implemented"
	return nil
}

func (s *BooleanSearcher) Advance(ctx *search.Context, number uint64) (*search.DocumentMatch, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Advance the searcher only if the cursor is trailing the lookup ID

func (s *BooleanSearcher) advanceIfTrailing(ctx *search.Context, number uint64) error {
	_ = "STUB: not implemented"
	return nil
}

// Additional check for mustNotSearcher, whose cursor isn't tracked by
// currentID to prevent it from moving when the searcher's tracked
// position is already ahead of or at the requested ID.

func (s *BooleanSearcher) Count() uint64 {
	_ = "STUB: not implemented"
	// for now return a worst case
	return 0
}

func (s *BooleanSearcher) Close() error { _ = "STUB: not implemented"; return nil }

func (s *BooleanSearcher) Min() int { _ = "STUB: not implemented"; return 0 }

func (s *BooleanSearcher) DocumentMatchPoolSize() int { _ = "STUB: not implemented"; return 0 }

func (s *BooleanSearcher) buildDocumentMatch(constituents []*search.DocumentMatch) *search.DocumentMatch {
	_ = "STUB: not implemented"
	return nil
}

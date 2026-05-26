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

type PhraseSearcher struct {
	mustSearcher search.Searcher
	currMust     *search.DocumentMatch
	terms        [][]string
	path         phrasePath
	paths        []phrasePath
	locations    []search.Location
	initialized  bool
	slop         int
}

func (s *PhraseSearcher) Size() int { _ = "STUB: not implemented"; return 0 }

func NewMultiPhraseSearcher(indexReader search.Reader, terms [][]string, field string, scorer search.Scorer,
	options search.SearcherOptions) (*PhraseSearcher, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// NewSloppyMultiPhraseSearcher create a multi-phrase searcher which tolerates a specified "sloppyness"
// the value of the slop parameter restricts the distance between the terms
func NewSloppyMultiPhraseSearcher(indexReader search.Reader, terms [][]string, field string, slop int,
	scorer search.Scorer, options search.SearcherOptions) (*PhraseSearcher, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// single term

// close any searchers already opened

// multiple terms

// close any searchers already opened

// close any searchers already opened

// close any searchers already opened

// build our searcher

func (s *PhraseSearcher) initSearchers(ctx *search.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *PhraseSearcher) advanceNextMust(ctx *search.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *PhraseSearcher) Next(ctx *search.Context) (*search.DocumentMatch, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// check this match against phrase constraints

// prepare for next iteration (either loop or subsequent call to Next())

// if match satisfied phrase constraints return it as a hit

// checkCurrMustMatch is solely concerned with determining if the DocumentMatch
// pointed to by s.currMust (which satisifies the pre-condition searcher)
// also satisfies the phase constraints.  if so, it returns a DocumentMatch
// for this document, otherwise nil
func (s *PhraseSearcher) checkCurrMustMatch() *search.DocumentMatch {
	_ = "STUB: not implemented"
	return nil
}

// typically we would expect there to only actually be results in
// one field, but we allow for this to not be the case
// but, we note that phrase constraints can only be satisfied within
// a single field, so we can check them each independently

// return match

// checkCurrMustMatchField is solely concerned with determining if one
// particular field within the currMust DocumentMatch Locations
// satisfies the phase constraints (possibly more than once).  if so,
// the matching field term locations are appended to the provided
// slice
func (s *PhraseSearcher) checkCurrMustMatchField(field string, tlm search.TermLocationMap,
	ftls []search.FieldTermLocation) []search.FieldTermLocation {
	_ = "STUB: not implemented"
	return nil
}

type phrasePart struct {
	term string
	loc  *search.Location
}

func (p *phrasePart) String() string { _ = "STUB: not implemented"; return "" }

type phrasePath []phrasePart

func (p phrasePath) MergeInto(in search.TermLocationMap) { _ = "STUB: not implemented"; return }

func (p phrasePath) String() string { _ = "STUB: not implemented"; return "" }

// findPhrasePaths is a function to identify phase matches from a set
// of known term locations.  it recursive so care must be taken with
// arguments and return values.
//
// prevPos - the previous location, 0 on first invocation
// phraseTerms - slice containing the phrase terms,
//
//	may contain empty string as placeholder (don't care)
//
// tlm - the Term Location Map containing all relevant term locations
// p - the current path being explored (appended to in recursive calls)
//
//	this is the primary state being built during the traversal
//
// remainingSlop - amount of sloppiness that's allowed, which is the
//
//	sum of the editDistances from each matching phrase part,
//	where 0 means no sloppiness allowed (all editDistances must be 0),
//	decremented during recursion
//
// rv - the final result being appended to by all the recursive calls
//
// returns slice of paths, or nil if invocation did not find any successul paths
func findPhrasePaths(prevPos int, phraseTerms [][]string,
	tlm search.TermLocationMap, p phrasePath, remainingSlop int, rv []phrasePath) []phrasePath {
	_ = "STUB: not implemented"
	// no more terms
	return nil
}

// snapshot or copy the recursively built phrasePath p and
// append it to the rv, also optimizing by checking if next
// phrasePath item in the rv (which we're about to overwrite)
// is available for reuse

// empty term is treated as match (continue)

// if prevPos was 0, don't set it to 1 (as thats not a real abs pos)
// don't advance nextPos if prevPos was 0

// locations for this term

// compute distance from previous phrase term

// if enough slop remaining, continue recursively

// skip if we've already used this term+loc already

// this location works, add it to the path (but not for empty term)

func editDistance(p1, p2 int) int { _ = "STUB: not implemented"; return 0 }

func (s *PhraseSearcher) Advance(ctx *search.Context, number uint64) (*search.DocumentMatch, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *PhraseSearcher) Count() uint64 {
	_ = "STUB: not implemented"
	// for now return a worst case
	return 0
}

func (s *PhraseSearcher) Close() error { _ = "STUB: not implemented"; return nil }

func (s *PhraseSearcher) Min() int { _ = "STUB: not implemented"; return 0 }

func (s *PhraseSearcher) DocumentMatchPoolSize() int { _ = "STUB: not implemented"; return 0 }

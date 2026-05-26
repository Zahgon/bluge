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
	"fmt"

	segment "github.com/blugelabs/bluge_segment_api"

	"github.com/blevesearch/vellum/levenshtein"
	"github.com/blugelabs/bluge/search"
)

// reusable, thread-safe levenshtein builders
var levAutomatonBuilders map[int]*levenshtein.LevenshteinAutomatonBuilder

func init() {
	levAutomatonBuilders = map[int]*levenshtein.LevenshteinAutomatonBuilder{}
	supportedFuzziness := []int{1, 2}
	for _, fuzziness := range supportedFuzziness {
		lb, err := levenshtein.NewLevenshteinAutomatonBuilder(uint8(fuzziness), true)
		if err != nil {
			panic(fmt.Errorf("levenshtein automaton ed1 builder err: %v", err))
		}
		levAutomatonBuilders[fuzziness] = lb
	}
}

var MaxFuzziness = 2

func NewFuzzySearcher(indexReader search.Reader, term string,
	prefix, fuzziness int, field string, boost float64, scorer search.Scorer,
	compScorer search.CompositeScorer, options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

// Note: we don't byte slice the term for a prefix because of runes.

func findFuzzyCandidateTerms(indexReader search.Reader, term string,
	fuzziness int, field, prefixTerm string) (terms []string, boosts []float64, err error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// compute actual edit distance for this term

func boostFromDistance(fuzziness int, automatons []segment.Automaton, dictTerm string, searchTermLen int) float64 {
	_ = "STUB: not implemented"
	return 0
}

// start assuming it is fuzziness of automaton that found it

func getLevAutomaton(term string, fuzziness int) (segment.Automaton, error) {
	_ = "STUB: not implemented"
	return *new(segment.Automaton), nil
}

func getLevAutomatons(term string, maxFuzziness int) (rv []segment.Automaton, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

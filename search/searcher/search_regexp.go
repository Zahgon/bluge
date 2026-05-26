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
	"regexp/syntax"

	"github.com/blevesearch/vellum/regexp"
	"github.com/blugelabs/bluge/search"
)

// NewRegexpStringSearcher is similar to NewRegexpSearcher, but
// additionally optimizes for index readers that handle regexp's.
func NewRegexpStringSearcher(indexReader search.Reader, pattern, field string,
	boost float64, scorer search.Scorer, compScorer search.CompositeScorer,
	options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

func parseRegexp(pattern string) (a *regexp.Regexp, prefixBeg, prefixEnd []byte, err error) {
	_ = "STUB: not implemented"
	// TODO: potential optimization where syntax.Regexp supports a Simplify() API?
	return nil, nil, nil, nil
}

// Returns the literal prefix given the parse tree for a regexp
func literalPrefix(s *syntax.Regexp) string {
	_ = "STUB: not implemented"
	// traverse the left-most branch in the parse tree as long as the
	// node represents a concatenation
	return ""
}

// no literal prefix

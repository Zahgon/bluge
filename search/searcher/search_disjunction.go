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

// DisjunctionMaxClauseCount is a compile time setting that applications can
// adjust to non-zero value to cause the DisjunctionSearcher to return an
// error instead of exeucting searches when the size exceeds this value.
var DisjunctionMaxClauseCount = 0

// DisjunctionHeapTakeover is a compile time setting that applications can
// adjust to control when the DisjunctionSearcher will switch from a simple
// slice implementation to a heap implementation.
var DisjunctionHeapTakeover = 10

func NewDisjunctionSearcher(indexReader search.Reader,
	qsearchers []search.Searcher, min int, scorer search.CompositeScorer, options search.SearcherOptions) (
	search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

func optionsDisjunctionOptimizable(options search.SearcherOptions) bool {
	_ = "STUB: not implemented"
	return false
}

func newDisjunctionSearcher(indexReader search.Reader,
	qsearchers []search.Searcher, min int, scorer search.CompositeScorer, options search.SearcherOptions,
	limit bool) (search.Searcher, error) {
	_ = "STUB: not implemented"
	// attempt the "unadorned" disjunction optimization only when we
	// do not need extra information like freq-norm's or term vectors
	// and the requested min is simple
	return *new(search.Searcher), nil
}

const optionScoringNone = "none"

func optimizeCompositeSearcher(optimizationKind string,
	indexReader search.Reader, qsearchers []search.Searcher,
	options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

func tooManyClauses(count int) bool { _ = "STUB: not implemented"; return false }

func tooManyClausesErr(field string, count int) error { _ = "STUB: not implemented"; return nil }

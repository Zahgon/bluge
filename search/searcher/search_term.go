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
	segment "github.com/blugelabs/bluge_segment_api"
)

type TermSearcher struct {
	indexReader search.Reader
	reader      segment.PostingsIterator
	options     search.SearcherOptions
	scorer      search.Scorer
	queryTerm   string
}

func NewTermSearcher(indexReader search.Reader, term, field string, boost float64, scorer search.Scorer,
	options search.SearcherOptions) (*TermSearcher, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func NewTermSearcherBytes(indexReader search.Reader, term []byte, field string, boost float64, scorer search.Scorer,
	options search.SearcherOptions) (*TermSearcher, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type termStatsWrapper struct {
	docFreq uint64
}

func (t *termStatsWrapper) DocumentFrequency() uint64 { _ = "STUB: not implemented"; return 0 }

func newTermSearcherFromReader(indexReader search.Reader, reader segment.PostingsIterator,
	term []byte, field string, boost float64, scorer search.Scorer, options search.SearcherOptions) (*TermSearcher, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *TermSearcher) Size() int { _ = "STUB: not implemented"; return 0 }

func (s *TermSearcher) Count() uint64 { _ = "STUB: not implemented"; return 0 }

func (s *TermSearcher) Next(ctx *search.Context) (*search.DocumentMatch, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// score match

// return doc match

func (s *TermSearcher) Advance(ctx *search.Context, number uint64) (*search.DocumentMatch, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// score match

// return doc match

func (s *TermSearcher) Close() error { _ = "STUB: not implemented"; return nil }

func (s *TermSearcher) Min() int { _ = "STUB: not implemented"; return 0 }

func (s *TermSearcher) DocumentMatchPoolSize() int { _ = "STUB: not implemented"; return 0 }

func (s *TermSearcher) Optimize(kind string, octx segment.OptimizableContext) (
	segment.OptimizableContext, error) {
	_ = "STUB: not implemented"
	return *new(segment.OptimizableContext), nil
}

func (s *TermSearcher) buildDocumentMatch(ctx *search.Context, termMatch segment.Posting) *search.DocumentMatch {
	_ = "STUB: not implemented"
	return nil
}

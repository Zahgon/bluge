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

type MatchAllSearcher struct {
	reader      segment.PostingsIterator
	scorer      search.Scorer
	indexReader search.Reader
	options     search.SearcherOptions
}

func NewMatchAllSearcher(indexReader search.Reader, boost float64, scorer search.Scorer,
	options search.SearcherOptions) (*MatchAllSearcher, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *MatchAllSearcher) Size() int { _ = "STUB: not implemented"; return 0 }

func (s *MatchAllSearcher) Count() uint64 { _ = "STUB: not implemented"; return 0 }

func (s *MatchAllSearcher) Next(ctx *search.Context) (*search.DocumentMatch, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// score match

// return doc match

func (s *MatchAllSearcher) Advance(ctx *search.Context, number uint64) (*search.DocumentMatch, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// score match

// return doc match

func (s *MatchAllSearcher) Close() error { _ = "STUB: not implemented"; return nil }

func (s *MatchAllSearcher) Min() int { _ = "STUB: not implemented"; return 0 }

func (s *MatchAllSearcher) DocumentMatchPoolSize() int { _ = "STUB: not implemented"; return 0 }

func (s *MatchAllSearcher) buildDocumentMatch(ctx *search.Context, termMatch segment.Posting) *search.DocumentMatch {
	_ = "STUB: not implemented"
	return nil
}

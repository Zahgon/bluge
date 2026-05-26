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

// FilterFunc defines a function which can filter documents
// returning true means keep the document
// returning false means do not keep the document
type FilterFunc func(d *search.DocumentMatch) bool

// FilteringSearcher wraps any other searcher, but checks any Next/Advance
// call against the supplied FilterFunc
type FilteringSearcher struct {
	child  search.Searcher
	accept FilterFunc
}

func NewFilteringSearcher(s search.Searcher, filter FilterFunc) *FilteringSearcher {
	_ = "STUB: not implemented"
	return nil
}

func (f *FilteringSearcher) Size() int { _ = "STUB: not implemented"; return 0 }

func (f *FilteringSearcher) Next(ctx *search.Context) (*search.DocumentMatch, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (f *FilteringSearcher) Advance(ctx *search.Context, number uint64) (*search.DocumentMatch, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (f *FilteringSearcher) Close() error { _ = "STUB: not implemented"; return nil }

func (f *FilteringSearcher) Count() uint64 { _ = "STUB: not implemented"; return 0 }

func (f *FilteringSearcher) Min() int { _ = "STUB: not implemented"; return 0 }

func (f *FilteringSearcher) DocumentMatchPoolSize() int { _ = "STUB: not implemented"; return 0 }

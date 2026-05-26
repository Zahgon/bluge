//  Copyright (c) 2020 The Bluge Authors.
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

package bluge

import (
	"context"

	"github.com/blugelabs/bluge/search"
)

type MultiSearcherList struct {
	searchers []search.Searcher
	index     int
	err       error
}

func NewMultiSearcherList(searchers []search.Searcher) *MultiSearcherList {
	_ = "STUB: not implemented"
	return nil
}

func (m *MultiSearcherList) Next(ctx *search.Context) (*search.DocumentMatch, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *MultiSearcherList) DocumentMatchPoolSize() int {
	_ = "STUB: not implemented"
	// we search sequentially, so just use largest
	return 0
}

func (m *MultiSearcherList) Close() (err error) { _ = "STUB: not implemented"; return nil }

func MultiSearch(ctx context.Context, req SearchRequest, readers ...*Reader) (search.DocumentMatchIterator, error) {
	_ = "STUB: not implemented"
	return *new(search.DocumentMatchIterator), nil
}

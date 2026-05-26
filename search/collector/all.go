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

package collector

import (
	"context"

	"github.com/blugelabs/bluge/search"
)

type AllCollector struct {
}

func NewAllCollector() *AllCollector { _ = "STUB: not implemented"; return nil }

func (a *AllCollector) Collect(ctx context.Context, aggs search.Aggregations,
	searcher search.Collectible) (search.DocumentMatchIterator, error) {
	_ = "STUB: not implemented"
	return *new(search.DocumentMatchIterator), nil
}

func (a *AllCollector) Size() int { _ = "STUB: not implemented"; return 0 }

func (a *AllCollector) BackingSize() int { _ = "STUB: not implemented"; return 0 }

type AllIterator struct {
	ctx           context.Context
	neededFields  []string
	bucket        *search.Bucket
	hitNumber     int
	searcher      search.Collectible
	searchContext *search.Context
	done          bool
}

func (a *AllIterator) doneCleanup() { _ = "STUB: not implemented"; return }

func (a *AllIterator) Next() (next *search.DocumentMatch, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// calculate aggregations

func (a *AllIterator) Aggregations() *search.Bucket { _ = "STUB: not implemented"; return nil }

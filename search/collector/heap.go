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

package collector

import (
	"github.com/blugelabs/bluge/search"
)

type collectStoreHeap struct {
	heap    search.DocumentMatchCollection
	compare collectorCompare
}

func newStoreHeap(capacity int, compare collectorCompare) *collectStoreHeap {
	_ = "STUB: not implemented"
	return nil
}

func (c *collectStoreHeap) AddNotExceedingSize(doc *search.DocumentMatch,
	size int) *search.DocumentMatch {
	_ = "STUB: not implemented"
	return nil
}

func (c *collectStoreHeap) add(doc *search.DocumentMatch) { _ = "STUB: not implemented"; return }

func (c *collectStoreHeap) removeLast() *search.DocumentMatch {
	_ = "STUB: not implemented"
	return nil
}

func (c *collectStoreHeap) Final(skip int, fixup collectorFixup) (search.DocumentMatchCollection, error) {
	_ = "STUB: not implemented"
	return *new(search.DocumentMatchCollection), nil
}

// heap interface implementation

func (c *collectStoreHeap) Len() int { _ = "STUB: not implemented"; return 0 }

func (c *collectStoreHeap) Less(i, j int) bool { _ = "STUB: not implemented"; return false }

func (c *collectStoreHeap) Swap(i, j int) { _ = "STUB: not implemented"; return }

func (c *collectStoreHeap) Push(x interface{}) { _ = "STUB: not implemented"; return }

func (c *collectStoreHeap) Pop() interface{} { _ = "STUB: not implemented"; return nil }

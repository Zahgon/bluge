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

import "github.com/blugelabs/bluge/search"

type collectStoreSlice struct {
	slice   search.DocumentMatchCollection
	compare collectorCompare
}

func newStoreSlice(capacity int, compare collectorCompare) *collectStoreSlice {
	_ = "STUB: not implemented"
	return nil
}

func (c *collectStoreSlice) AddNotExceedingSize(doc *search.DocumentMatch,
	size int) *search.DocumentMatch {
	_ = "STUB: not implemented"
	return nil
}

func (c *collectStoreSlice) add(doc *search.DocumentMatch) {
	_ = "STUB: not implemented"
	// find where to insert, starting at end (lowest)
	return
}

// insert at i

func (c *collectStoreSlice) removeLast() *search.DocumentMatch {
	_ = "STUB: not implemented"
	return nil
}

func (c *collectStoreSlice) Final(skip int, fixup collectorFixup) (search.DocumentMatchCollection, error) {
	_ = "STUB: not implemented"
	return *new(search.DocumentMatchCollection), nil
}

func (c *collectStoreSlice) len() int { _ = "STUB: not implemented"; return 0 }

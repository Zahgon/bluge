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
	"context"

	"github.com/blugelabs/bluge/search"
)

type collectorStore interface {
	// Add the document, and if the new store size exceeds the provided size
	// the last element is removed and returned.  If the size has not been
	// exceeded, nil is returned.
	AddNotExceedingSize(doc *search.DocumentMatch, size int) *search.DocumentMatch

	Final(skip int, fixup collectorFixup) (search.DocumentMatchCollection, error)
}

// PreAllocSizeSkipCap will cap preallocation to this amount when
// size+skip exceeds this value
var PreAllocSizeSkipCap = 1000

type collectorCompare func(i, j *search.DocumentMatch) int

type collectorFixup func(d *search.DocumentMatch) error

// TopNCollector collects the top N hits, optionally skipping some results
type TopNCollector struct {
	size        int
	skip        int
	sort        search.SortOrder
	results     search.DocumentMatchCollection
	reverse     bool
	backingSize int

	store collectorStore

	neededFields []string

	lowestMatchOutsideResults *search.DocumentMatch
	searchAfter               *search.DocumentMatch
}

// CheckDoneEvery controls how frequently we check the context deadline
const CheckDoneEvery = 1024

// NewTopNCollector builds a collector to find the top 'size' hits
// skipping over the first 'skip' hits
// ordering hits by the provided sort order
func NewTopNCollector(size, skip int, sort search.SortOrder) *TopNCollector {
	_ = "STUB: not implemented"
	return nil
}

// NewTopNCollector builds a collector to find the top 'size' hits
// skipping over the first 'skip' hits
// ordering hits by the provided sort order
func NewTopNCollectorAfter(size int, sort search.SortOrder, after [][]byte, reverse bool) *TopNCollector {
	_ = "STUB: not implemented"
	return nil
}

const switchFromSliceToHeap = 10

func newTopNCollector(size, skip int, sort search.SortOrder, reverse bool) *TopNCollector {
	_ = "STUB: not implemented"
	return nil
}

// pre-allocate space on the store to avoid reslicing
// unless the size + skip is too large, then cap it
// everything should still work, just reslices as necessary

// these lookups traverse an interface, so do once up-front

func (hc *TopNCollector) Size() int { _ = "STUB: not implemented"; return 0 }

func (hc *TopNCollector) BackingSize() int { _ = "STUB: not implemented"; return 0 }

// Collect goes to the index to find the matching documents
func (hc *TopNCollector) Collect(ctx context.Context, aggs search.Aggregations,
	searcher search.Collectible) (search.DocumentMatchIterator, error) {
	_ = "STUB: not implemented"
	return *new(search.DocumentMatchIterator), nil
}

// ensure that we always close the searcher

// add fields needed by aggregations

// finalize actual results

func (hc *TopNCollector) collectSingle(ctx *search.Context, d *search.DocumentMatch, bucket *search.Bucket) error {
	_ = "STUB: not implemented"
	return nil
}

// compute this hits sort value

// calculate aggregations

// support search after based pagination,
// if this hit is <= the search after sort key
// we should skip it

// exact sort order matches use hit number to break tie
// but we want to allow for exact match, so we pretend

// optimization, we track lowest sorting hit already removed from heap
// with this one comparison, we can avoid all heap operations if
// this hit would have been added and then immediately removed

// this hit can't possibly be in the result set, so avoid heap ops

// finalizeResults starts with the heap containing the final top size+skip
// it now throws away the results to be skipped
// and does final doc id lookup (if necessary)
func (hc *TopNCollector) finalizeResults() error { _ = "STUB: not implemented"; return nil }

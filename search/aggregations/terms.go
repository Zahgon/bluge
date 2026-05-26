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

package aggregations

import (
	"sort"

	"github.com/blugelabs/bluge/search"
)

type TermsAggregation struct {
	src  search.TextValuesSource
	size int

	aggregations map[string]search.Aggregation

	lessFunc func(a, b *search.Bucket) bool
	desc     bool
	sortFunc func(p sort.Interface)
}

func NewTermsAggregation(src search.TextValuesSource, size int) *TermsAggregation {
	_ = "STUB: not implemented"
	return nil
}

func (t *TermsAggregation) Fields() []string { _ = "STUB: not implemented"; return nil }

func (t *TermsAggregation) AddAggregation(name string, aggregation search.Aggregation) {
	_ = "STUB: not implemented"
	return
}

func (t *TermsAggregation) Calculator() search.Calculator {
	_ = "STUB: not implemented"
	return *new(search.Calculator)
}

type TermsCalculator struct {
	src  search.TextValuesSource
	size int

	aggregations map[string]search.Aggregation

	bucketsList []*search.Bucket
	bucketsMap  map[string]*search.Bucket
	total       int
	other       int

	desc     bool
	lessFunc func(a, b *search.Bucket) bool
	sortFunc func(p sort.Interface)
}

func (a *TermsCalculator) Consume(d *search.DocumentMatch) { _ = "STUB: not implemented"; return }

func (a *TermsCalculator) Merge(other search.Calculator) { _ = "STUB: not implemented"; return }

// first sum to the totals and others

// now, walk all of the other buckets
// if we have a local match, merge otherwise append

// now re-invoke finish, this should trim to correct size again
// and recalculate other

func (a *TermsCalculator) Finish() {
	_ = "STUB: not implemented"
	// sort the buckets
	return
}

func (a *TermsCalculator) Buckets() []*search.Bucket { _ = "STUB: not implemented"; return nil }

func (a *TermsCalculator) Other() int { _ = "STUB: not implemented"; return 0 }

func (a *TermsCalculator) Len() int { _ = "STUB: not implemented"; return 0 }

func (a *TermsCalculator) Less(i, j int) bool { _ = "STUB: not implemented"; return false }

func (a *TermsCalculator) Swap(i, j int) { _ = "STUB: not implemented"; return }

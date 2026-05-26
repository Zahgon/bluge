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
	"time"

	"github.com/blugelabs/bluge/search"
)

type DateRangeAggregation struct {
	src          search.DateValuesSource
	ranges       []*DateRange
	aggregations map[string]search.Aggregation
}

func DateRanges(src search.DateValuesSource) *DateRangeAggregation {
	_ = "STUB: not implemented"
	return nil
}

func (a *DateRangeAggregation) Fields() []string { _ = "STUB: not implemented"; return nil }

func (a *DateRangeAggregation) AddRange(rang *DateRange) *DateRangeAggregation {
	_ = "STUB: not implemented"
	return nil
}

func (a *DateRangeAggregation) AddAggregation(name string, agg search.Aggregation) *DateRangeAggregation {
	_ = "STUB: not implemented"
	return nil
}

func (a *DateRangeAggregation) Calculator() search.Calculator {
	_ = "STUB: not implemented"
	return *new(search.Calculator)
}

type DateRangeCalculator struct {
	src               search.DateValuesSource
	ranges            []*DateRange
	bucketCalculators []*search.Bucket
}

func (b *DateRangeCalculator) Consume(d *search.DocumentMatch) { _ = "STUB: not implemented"; return }

func (b *DateRangeCalculator) Merge(other search.Calculator) { _ = "STUB: not implemented"; return }

func (b *DateRangeCalculator) Finish() { _ = "STUB: not implemented"; return }

func (b *DateRangeCalculator) Buckets() []*search.Bucket { _ = "STUB: not implemented"; return nil }

type DateRange struct {
	name  string
	start time.Time
	end   time.Time
}

func NewDateRange(start, end time.Time) *DateRange { _ = "STUB: not implemented"; return nil }

func NewNamedDateRange(name string, start, end time.Time) *DateRange {
	_ = "STUB: not implemented"
	return nil
}

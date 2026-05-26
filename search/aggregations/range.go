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
	"github.com/blugelabs/bluge/search"
)

type RangeAggregation struct {
	src          search.NumericValuesSource
	ranges       []*NumericRange
	aggregations map[string]search.Aggregation
}

func Ranges(src search.NumericValuesSource) *RangeAggregation {
	_ = "STUB: not implemented"
	return nil
}

func (a *RangeAggregation) Fields() []string { _ = "STUB: not implemented"; return nil }

func (a *RangeAggregation) AddRange(rang *NumericRange) *RangeAggregation {
	_ = "STUB: not implemented"
	return nil
}

func (a *RangeAggregation) AddAggregation(name string, agg search.Aggregation) *RangeAggregation {
	_ = "STUB: not implemented"
	return nil
}

func (a *RangeAggregation) Calculator() search.Calculator {
	_ = "STUB: not implemented"
	return *new(search.Calculator)
}

type RangeCalculator struct {
	src               search.NumericValuesSource
	ranges            []*NumericRange
	bucketCalculators []*search.Bucket
}

func (b *RangeCalculator) Consume(d *search.DocumentMatch) { _ = "STUB: not implemented"; return }

func (b *RangeCalculator) Merge(other search.Calculator) { _ = "STUB: not implemented"; return }

func (b *RangeCalculator) Finish() { _ = "STUB: not implemented"; return }

func (b *RangeCalculator) Buckets() []*search.Bucket { _ = "STUB: not implemented"; return nil }

type NumericRange struct {
	name string
	low  float64
	high float64
}

func Range(low, high float64) *NumericRange { _ = "STUB: not implemented"; return nil }

func NamedRange(name string, low, high float64) *NumericRange {
	_ = "STUB: not implemented"
	return nil
}

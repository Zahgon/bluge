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

type SingleValueMetric struct {
	src     search.NumericValuesSource
	init    float64
	compute SingleValueCalculatorFunc
}

func Sum(src search.NumericValuesSource) *SingleValueMetric { _ = "STUB: not implemented"; return nil }

func Min(src search.NumericValuesSource) *SingleValueMetric { _ = "STUB: not implemented"; return nil }

func Max(src search.NumericValuesSource) *SingleValueMetric { _ = "STUB: not implemented"; return nil }

func MaxStartingAt(src search.NumericValuesSource, initial float64) *SingleValueMetric {
	_ = "STUB: not implemented"
	return nil
}

func (s *SingleValueMetric) Fields() []string { _ = "STUB: not implemented"; return nil }

func (s *SingleValueMetric) Calculator() search.Calculator {
	_ = "STUB: not implemented"
	return *new(search.Calculator)
}

type SingleValueCalculatorFunc func(*SingleValueCalculator, float64)

type SingleValueCalculator struct {
	src     search.NumericValuesSource
	val     float64
	compute SingleValueCalculatorFunc
}

func (s *SingleValueCalculator) Consume(d *search.DocumentMatch) { _ = "STUB: not implemented"; return }

func (s *SingleValueCalculator) Merge(other search.Calculator) { _ = "STUB: not implemented"; return }

func (s *SingleValueCalculator) Finish() { _ = "STUB: not implemented"; return }

func (s *SingleValueCalculator) Value() float64 { _ = "STUB: not implemented"; return 0 }

type WeightedAvgMetric struct {
	src    search.NumericValuesSource
	weight search.NumericValuesSource
}

func Avg(src search.NumericValuesSource) *WeightedAvgMetric { _ = "STUB: not implemented"; return nil }

func WeightedAvg(src, weight search.NumericValuesSource) *WeightedAvgMetric {
	_ = "STUB: not implemented"
	return nil
}

func (a *WeightedAvgMetric) Fields() []string { _ = "STUB: not implemented"; return nil }

func (a *WeightedAvgMetric) Calculator() search.Calculator {
	_ = "STUB: not implemented"
	return *new(search.Calculator)
}

type WeightedAvgCalculator struct {
	src     search.NumericValuesSource
	weight  search.NumericValuesSource
	val     float64
	weights float64
}

func (a *WeightedAvgCalculator) Value() float64 { _ = "STUB: not implemented"; return 0 }

func (a *WeightedAvgCalculator) Consume(d *search.DocumentMatch) { _ = "STUB: not implemented"; return }

func (a *WeightedAvgCalculator) Merge(other search.Calculator) { _ = "STUB: not implemented"; return }

func (a *WeightedAvgCalculator) Finish() { _ = "STUB: not implemented"; return }

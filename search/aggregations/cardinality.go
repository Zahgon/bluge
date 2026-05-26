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
	"github.com/axiomhq/hyperloglog"
	"github.com/blugelabs/bluge/search"
)

type CardinalityMetric struct {
	src search.TextValuesSource
}

func Cardinality(src search.TextValuesSource) *CardinalityMetric {
	_ = "STUB: not implemented"
	return nil
}

func (c *CardinalityMetric) Fields() []string { _ = "STUB: not implemented"; return nil }

func (c *CardinalityMetric) Calculator() search.Calculator {
	_ = "STUB: not implemented"
	return *new(search.Calculator)
}

type CardinalityCalculator struct {
	src    search.TextValuesSource
	sketch *hyperloglog.Sketch
}

func (c *CardinalityCalculator) Value() float64 { _ = "STUB: not implemented"; return 0 }

func (c *CardinalityCalculator) Consume(d *search.DocumentMatch) { _ = "STUB: not implemented"; return }

func (c *CardinalityCalculator) Merge(other search.Calculator) { _ = "STUB: not implemented"; return }

func (c *CardinalityCalculator) Finish() { _ = "STUB: not implemented"; return }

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
	"github.com/caio/go-tdigest"
)

type QuantilesMetric struct {
	src         search.NumericValuesSource
	compression float64
}

func Quantiles(src search.NumericValuesSource) *QuantilesMetric {
	_ = "STUB: not implemented"
	return nil
}

func (c *QuantilesMetric) SetCompression(compression float64) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *QuantilesMetric) Fields() []string { _ = "STUB: not implemented"; return nil }

func (c *QuantilesMetric) Calculator() search.Calculator {
	_ = "STUB: not implemented"
	return *new(search.Calculator)
}

type QuantilesCalculator struct {
	src     search.NumericValuesSource
	tdigest *tdigest.TDigest
}

func (c *QuantilesCalculator) Quantile(percent float64) (float64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *QuantilesCalculator) Consume(d *search.DocumentMatch) { _ = "STUB: not implemented"; return }

func (c *QuantilesCalculator) Merge(other search.Calculator) { _ = "STUB: not implemented"; return }

func (c *QuantilesCalculator) Finish() { _ = "STUB: not implemented"; return }

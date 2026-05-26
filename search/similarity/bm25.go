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

package similarity

import (
	segment "github.com/blugelabs/bluge_segment_api"

	"github.com/blugelabs/bluge/search"
)

const defaultB = 0.75
const defaultK1 = 1.2

type BM25Similarity struct {
	b  float64
	k1 float64
}

func NewBM25Similarity() *BM25Similarity { _ = "STUB: not implemented"; return nil }

func NewBM25SimilarityBK1(b, k1 float64) *BM25Similarity { _ = "STUB: not implemented"; return nil }

// fixme chec normbits1hit in zap

func (b *BM25Similarity) ComputeNorm(numTerms int) float32 { _ = "STUB: not implemented"; return 0 }

func (b *BM25Similarity) Idf(docFreq, docCount uint64) float64 { _ = "STUB: not implemented"; return 0 }

func (b *BM25Similarity) IdfExplainTerm(collectionStats segment.CollectionStats, termStats segment.TermStats) *search.Explanation {
	_ = "STUB: not implemented"
	return nil
}

func (b *BM25Similarity) AverageFieldLength(stats segment.CollectionStats) float64 {
	_ = "STUB: not implemented"
	return 0
}

func (b *BM25Similarity) Scorer(boost float64, collectionStats segment.CollectionStats, termStats segment.TermStats) search.Scorer {
	_ = "STUB: not implemented"
	return *new(search.Scorer)
}

type BM25Scorer struct {
	boost     float64
	k1        float64
	b         float64
	avgDocLen float64
	weight    float64
	idf       *search.Explanation
}

func NewBM25Scorer(boost, k1, b, avgDocLen float64, idf *search.Explanation) *BM25Scorer {
	_ = "STUB: not implemented"
	return nil
}

func (b *BM25Scorer) Score(freq int, norm float64) float64 { _ = "STUB: not implemented"; return 0 }

func (b *BM25Scorer) explainTf(freq int, norm float64) *search.Explanation {
	_ = "STUB: not implemented"
	return nil
}

const noBoost = 1.0

func (b *BM25Scorer) Explain(freq int, norm float64) *search.Explanation {
	_ = "STUB: not implemented"
	return nil
}

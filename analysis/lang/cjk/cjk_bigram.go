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

package cjk

import (
	"container/ring"

	"github.com/blugelabs/bluge/analysis"
)

type BigramFilter struct {
	outputUnigram bool
}

func NewBigramFilter(outputUnigram bool) *BigramFilter { _ = "STUB: not implemented"; return nil }

func (s *BigramFilter) Filter(input analysis.TokenStream) analysis.TokenStream {
	_ = "STUB: not implemented"
	return *new(analysis.TokenStream)
}

// if items already buffered
// check to see if this is aligned

// not aligned flush

// now we can add this token to the buffer

// flush anything already buffered

// output this token as is

// deal with possible trailing unigram

func (s *BigramFilter) flush(r *ring.Ring, itemsInRing *int) *analysis.Token {
	_ = "STUB: not implemented"
	return nil
}

func (s *BigramFilter) outputBigram(r *ring.Ring, itemsInRing *int) *analysis.Token {
	_ = "STUB: not implemented"
	return nil
}

// do first token

// do second token

func (s *BigramFilter) buildUnigram(r *ring.Ring, itemsInRing *int) *analysis.Token {
	_ = "STUB: not implemented"
	return nil
}

// do first token

// do first token

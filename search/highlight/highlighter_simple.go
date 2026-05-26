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

package highlight

import (
	"github.com/blugelabs/bluge/search"
)

const Name = "simple"
const DefaultSeparator = "…"

type SimpleHighlighter struct {
	fragmenter Fragmenter
	formatter  FragmentFormatter
	sep        string
}

func NewSimpleHighlighter(fragmenter Fragmenter, formatter FragmentFormatter, separator string) *SimpleHighlighter {
	_ = "STUB: not implemented"
	return nil
}

func (s *SimpleHighlighter) BestFragment(tlm search.TermLocationMap, orig []byte) string {
	_ = "STUB: not implemented"
	return ""
}

func (s *SimpleHighlighter) BestFragments(tlm search.TermLocationMap, orig []byte, num int) []string {
	_ = "STUB: not implemented"
	return nil
}

// score the fragments and put them into a priority queue ordered by score

// now find the N best non-overlapping fragments

// see if this overlaps with any of the best already identified

// now that we have the best fragments, we can format them

// FragmentQueue implements heap.Interface and holds Items.
type FragmentQueue []*Fragment

func (fq FragmentQueue) Len() int { _ = "STUB: not implemented"; return 0 }

func (fq FragmentQueue) Less(i, j int) bool {
	_ = "STUB: not implemented"
	// We want Pop to give us the highest, not lowest, priority so we use greater-than here.
	return false
}

func (fq FragmentQueue) Swap(i, j int) { _ = "STUB: not implemented"; return }

func (fq *FragmentQueue) Push(x interface{}) { _ = "STUB: not implemented"; return }

func (fq *FragmentQueue) Pop() interface{} { _ = "STUB: not implemented"; return nil }

// for safety

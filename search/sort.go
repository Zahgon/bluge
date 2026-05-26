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

package search

import (
	"bytes"
)

type SortOrder []*Sort

func (o SortOrder) Fields() (fields []string) { _ = "STUB: not implemented"; return nil }

func (o SortOrder) Copy() SortOrder { _ = "STUB: not implemented"; return *new(SortOrder) }

func (o SortOrder) Reverse() { _ = "STUB: not implemented"; return }

func (o SortOrder) Compute(match *DocumentMatch) { _ = "STUB: not implemented"; return }

func (o SortOrder) Compare(i, j *DocumentMatch) int {
	_ = "STUB: not implemented"
	// compare the documents on all search sorts until a differences is found
	return 0
}

// if they are the same at this point, impose order based on index natural sort order

type SortValue [][]byte

type Sort struct {
	source       TextValueSource
	desc         bool
	missingFirst bool
}

func SortBy(source TextValueSource) *Sort { _ = "STUB: not implemented"; return nil }

func (s *Sort) Desc() *Sort { _ = "STUB: not implemented"; return nil }

func (s *Sort) MissingFirst() *Sort { _ = "STUB: not implemented"; return nil }

func (s *Sort) Fields() []string { _ = "STUB: not implemented"; return nil }

func (s *Sort) Value(match *DocumentMatch) []byte { _ = "STUB: not implemented"; return nil }

func ParseSearchSortString(input string) *Sort { _ = "STUB: not implemented"; return nil }

func ParseSortOrderStrings(in []string) SortOrder {
	_ = "STUB: not implemented"
	return *new(SortOrder)
}

var highTerm = bytes.Repeat([]byte{0xff}, 10)
var lowTerm []byte = []byte{0x00}

type sortFirstLast struct {
	desc  *bool
	first *bool
}

func (c *sortFirstLast) Fields() []string { _ = "STUB: not implemented"; return nil }

func (c *sortFirstLast) Value(_ *DocumentMatch) []byte { _ = "STUB: not implemented"; return nil }

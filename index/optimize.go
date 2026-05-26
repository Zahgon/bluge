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

package index

import (
	segment "github.com/blugelabs/bluge_segment_api"
)

func (i *postingsIterator) Optimize(kind string,
	octx segment.OptimizableContext) (segment.OptimizableContext, error) {
	_ = "STUB: not implemented"
	return *new(segment.OptimizableContext), nil
}

// ----------------------------------------------------------------

func (i *postingsIterator) optimizeConjunction(
	octx segment.OptimizableContext) (segment.OptimizableContext, error) {
	_ = "STUB: not implemented"
	return *new(segment.OptimizableContext), nil
}

type optimizeConjunction struct {
	snapshot *Snapshot

	tfrs []*postingsIterator
}

func (o *optimizeConjunction) Finish() (segment.PostingsIterator, error) {
	_ = "STUB: not implemented"
	return *new(segment.PostingsIterator), nil
}

// in this conjunction optimization, the postings iterators
// will all share the same AND'ed together actual bitmap.  The
// regular conjunction searcher machinery will still be used,
// but the underlying bitmap will be smaller.

// ----------------------------------------------------------------

// An "unadorned" conjunction optimization is appropriate when
// additional or subsidiary information like freq-norm's and
// term-vectors are not required, and instead only the internal-id's
// are needed.
func (i *postingsIterator) optimizeConjunctionUnadorned(
	octx segment.OptimizableContext) (segment.OptimizableContext, error) {
	_ = "STUB: not implemented"
	return *new(segment.OptimizableContext), nil
}

type optimizeConjunctionUnadorned struct {
	snapshot *Snapshot

	tfrs []*postingsIterator
}

var optimizeConjunctionUnadornedTerm = []byte("<conjunction:unadorned>")

const optimizeConjunctionUnadornedField = "*"

// Finish of an unadorned conjunction optimization will compute a
// termFieldReader with an "actual" bitmap that represents the
// constituent bitmaps AND'ed together.  This termFieldReader cannot
// provide any freq-norm or termVector associated information.
func (o *optimizeConjunctionUnadorned) Finish() (rv segment.PostingsIterator, err error) {
	_ = "STUB: not implemented"
	return *new(segment.PostingsIterator), nil
}

// We use an artificial term and field because the optimized
// termFieldReader can represent multiple terms and fields.

// Collected from regular posting lists.

// An empty postings iterator means the entire AND is empty.

// We only optimize postings iterators that support this operation.

// If the postings iterator is "1-hit" optimized, then we
// can perform several optimizations up-front here.

// The docNum1Hit doesn't match the previous
// docNum1HitLast, so the entire AND is empty.

// An empty actual bitmap means the entire AND is empty.

// Collect the actual bitmap for more processing later.

// We reach here if all the 1-hit optimized posting
// iterators had the same 1-hit docNum, so we can check if
// our collected actual bitmaps also have that docNum.

// The docNum1Hit isn't in one of our actual
// bitmaps, so the entire AND is empty.

// The actual bitmaps and docNum1Hits all contain or have
// the same 1-hit docNum, so that's our AND'ed result.

// If we've collected no actual bitmaps at this point,
// then the entire AND is empty.

// If we've only 1 actual bitmap, then that's our result.

// Else, AND together our collected bitmaps as our result.

// ----------------------------------------------------------------

// An "unadorned" disjunction optimization is appropriate when
// additional or subsidiary information like freq-norm's and
// term-vectors are not required, and instead only the internal-id's
// are needed.
func (i *postingsIterator) optimizeDisjunctionUnadorned(
	octx segment.OptimizableContext) (segment.OptimizableContext, error) {
	_ = "STUB: not implemented"
	return *new(segment.OptimizableContext), nil
}

type optimizeDisjunctionUnadorned struct {
	snapshot *Snapshot

	tfrs []*postingsIterator
}

var optimizeDisjunctionUnadornedTerm = []byte("<disjunction:unadorned>")

const optimizeDisjunctionUnadornedField = "*"

const preferHeapOr = 2

// Finish of an unadorned disjunction optimization will compute a
// termFieldReader with an "actual" bitmap that represents the
// constituent bitmaps OR'ed together.  This termFieldReader cannot
// provide any freq-norm or termVector associated information.
func (o *optimizeDisjunctionUnadorned) Finish() (rv segment.PostingsIterator, err error) {
	_ = "STUB: not implemented"
	return *new(segment.PostingsIterator), nil
}

// We use an artificial term and field because the optimized
// termFieldReader can represent multiple terms and fields.

// Collected docNum's from 1-hit posting lists.
// Collected from regular posting lists.

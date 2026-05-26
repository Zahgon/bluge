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

	"github.com/RoaringBitmap/roaring"
)

type postingsIteratorAll struct {
	snapshot      *Snapshot
	iterators     []roaring.IntPeekable
	segmentOffset int

	preAlloc virtualPosting
}

func (i *postingsIteratorAll) Size() int { _ = "STUB: not implemented"; return 0 }

func (i *postingsIteratorAll) Next() (segment.Posting, error) {
	_ = "STUB: not implemented"
	return *new(segment.Posting), nil
}

// make segment number into global number by adding offset

func (i *postingsIteratorAll) Advance(number uint64) (segment.Posting, error) {
	_ = "STUB: not implemented"
	return *new(segment.Posting), nil
}

// skip directly to the target segment

// now advance within this segment

// let next do the rest of the work for us

func (i *postingsIteratorAll) Count() uint64 { _ = "STUB: not implemented"; return 0 }

func (i *postingsIteratorAll) Close() error { _ = "STUB: not implemented"; return nil }

func (i *postingsIteratorAll) Empty() bool { _ = "STUB: not implemented"; return false }

type virtualPosting struct {
	term   string
	number uint64
}

func (v *virtualPosting) Term() string { _ = "STUB: not implemented"; return "" }

func (v *virtualPosting) Number() uint64 { _ = "STUB: not implemented"; return 0 }

func (v *virtualPosting) SetNumber(n uint64) { _ = "STUB: not implemented"; return }

func (v *virtualPosting) Frequency() int { _ = "STUB: not implemented"; return 0 }

func (v *virtualPosting) Norm() float64 { _ = "STUB: not implemented"; return 0 }

func (v *virtualPosting) Locations() []segment.Location { _ = "STUB: not implemented"; return nil }

func (v *virtualPosting) Size() int { _ = "STUB: not implemented"; return 0 }

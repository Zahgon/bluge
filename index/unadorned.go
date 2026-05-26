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
	"math"

	"github.com/RoaringBitmap/roaring"
	segment "github.com/blugelabs/bluge_segment_api"
)

type unadornedPostingsIteratorBitmap struct {
	actual   roaring.IntPeekable
	actualBM *roaring.Bitmap
}

func (i *unadornedPostingsIteratorBitmap) Next() (segment.Posting, error) {
	_ = "STUB: not implemented"
	return *new(segment.Posting), nil
}

func (i *unadornedPostingsIteratorBitmap) Advance(docNum uint64) (segment.Posting, error) {
	_ = "STUB: not implemented"
	return *new(segment.Posting), nil
}

func (i *unadornedPostingsIteratorBitmap) nextAtOrAfter(atOrAfter uint64) (segment.Posting, error) {
	_ = "STUB: not implemented"
	return *new(segment.Posting), nil
}

func (i *unadornedPostingsIteratorBitmap) nextDocNumAtOrAfter(atOrAfter uint64) (int, bool) {
	_ = "STUB: not implemented"
	return 0, false
}

// couldn't find anything

func (i *unadornedPostingsIteratorBitmap) Size() int { _ = "STUB: not implemented"; return 0 }

func (i *unadornedPostingsIteratorBitmap) Empty() bool { _ = "STUB: not implemented"; return false }

func (i *unadornedPostingsIteratorBitmap) Count() uint64 { _ = "STUB: not implemented"; return 0 }

func (i *unadornedPostingsIteratorBitmap) Close() error { _ = "STUB: not implemented"; return nil }

func (i *unadornedPostingsIteratorBitmap) ActualBitmap() *roaring.Bitmap {
	_ = "STUB: not implemented"
	return nil
}

func (i *unadornedPostingsIteratorBitmap) DocNum1Hit() (uint64, bool) {
	_ = "STUB: not implemented"
	return 0, false
}

func (i *unadornedPostingsIteratorBitmap) ReplaceActual(actual *roaring.Bitmap) {
	_ = "STUB: not implemented"
	return
}

func newUnadornedPostingsIteratorFromBitmap(bm *roaring.Bitmap) segment.PostingsIterator {
	_ = "STUB: not implemented"
	return *new(segment.PostingsIterator)
}

const docNum1HitFinished = math.MaxUint64

type unadornedPostingsIterator1Hit struct {
	docNum uint64
}

func (i *unadornedPostingsIterator1Hit) Next() (segment.Posting, error) {
	_ = "STUB: not implemented"
	return *new(segment.Posting), nil
}

func (i *unadornedPostingsIterator1Hit) Advance(docNum uint64) (segment.Posting, error) {
	_ = "STUB: not implemented"
	return *new(segment.Posting), nil
}

func (i *unadornedPostingsIterator1Hit) nextAtOrAfter(atOrAfter uint64) (segment.Posting, error) {
	_ = "STUB: not implemented"
	return *new(segment.Posting), nil
}

func (i *unadornedPostingsIterator1Hit) nextDocNumAtOrAfter(atOrAfter uint64) (uint64, bool) {
	_ = "STUB: not implemented"
	return 0, false
}

// advanced past our 1-hit
// consume our 1-hit docNum

// consume our 1-hit docNum

func (i *unadornedPostingsIterator1Hit) Size() int { _ = "STUB: not implemented"; return 0 }

func (i *unadornedPostingsIterator1Hit) Empty() bool { _ = "STUB: not implemented"; return false }

func (i *unadornedPostingsIterator1Hit) Count() uint64 { _ = "STUB: not implemented"; return 0 }

func (i *unadornedPostingsIterator1Hit) Close() error { _ = "STUB: not implemented"; return nil }

func newUnadornedPostingsIteratorFrom1Hit(docNum1Hit uint64) segment.PostingsIterator {
	_ = "STUB: not implemented"
	return *new(segment.PostingsIterator)
}

type unadornedPosting uint64

func (p *unadornedPosting) Number() uint64 { _ = "STUB: not implemented"; return 0 }

func (p *unadornedPosting) SetNumber(n uint64) { _ = "STUB: not implemented"; return }

func (p *unadornedPosting) Frequency() int { _ = "STUB: not implemented"; return 0 }

func (p *unadornedPosting) Norm() float64 { _ = "STUB: not implemented"; return 0 }

func (p *unadornedPosting) Locations() []segment.Location { _ = "STUB: not implemented"; return nil }

func (p *unadornedPosting) Size() int { _ = "STUB: not implemented"; return 0 }

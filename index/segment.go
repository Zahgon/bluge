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
	"github.com/RoaringBitmap/roaring"
	segment "github.com/blugelabs/bluge_segment_api"
)

type SegmentSnapshot interface {
	ID() uint64
	Deleted() *roaring.Bitmap
}

type segmentSnapshot struct {
	id             uint64
	segment        *segmentWrapper
	deleted        *roaring.Bitmap
	creator        string
	segmentType    string
	segmentVersion uint32
}

func (s *segmentSnapshot) Segment() segment.Segment {
	_ = "STUB: not implemented"
	return *new(segment.Segment)
}

func (s *segmentSnapshot) Deleted() *roaring.Bitmap { _ = "STUB: not implemented"; return nil }

func (s *segmentSnapshot) ID() uint64 { _ = "STUB: not implemented"; return 0 }

func (s *segmentSnapshot) FullSize() int64 { _ = "STUB: not implemented"; return 0 }

func (s segmentSnapshot) LiveSize() int64 { _ = "STUB: not implemented"; return 0 }

func (s *segmentSnapshot) Close() error { _ = "STUB: not implemented"; return nil }

func (s *segmentSnapshot) VisitDocument(num uint64, visitor segment.StoredFieldVisitor) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *segmentSnapshot) Count() uint64 { _ = "STUB: not implemented"; return 0 }

// DocNumbersLive returns a bitmap containing doc numbers for all live docs
func (s *segmentSnapshot) DocNumbersLive() *roaring.Bitmap { _ = "STUB: not implemented"; return nil }

func (s *segmentSnapshot) Fields() []string { _ = "STUB: not implemented"; return nil }

func (s *segmentSnapshot) Size() (rv int) { _ = "STUB: not implemented"; return 0 }

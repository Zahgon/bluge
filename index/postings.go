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

type postingsIterator struct {
	term               []byte
	field              string
	snapshot           *Snapshot
	dicts              []segment.Dictionary
	postings           []segment.PostingsList
	iterators          []segment.PostingsIterator
	segmentOffset      int
	includeFreq        bool
	includeNorm        bool
	includeTermVectors bool
	currPosting        segment.Posting
	currID             uint64
	recycle            bool
}

func (i *postingsIterator) Size() int { _ = "STUB: not implemented"; return 0 }

func (i *postingsIterator) Next() (segment.Posting, error) {
	_ = "STUB: not implemented"
	// find the next hit
	return *new(segment.Posting), nil
}

func (i *postingsIterator) Advance(number uint64) (segment.Posting, error) {
	_ = "STUB: not implemented"
	// FIXME do something better
	// for now, if we need to seek backwards, then restart from the beginning
	return *new(segment.Posting), nil
}

// close the current term field reader before replacing it with a new one

// skip directly to the target segment

// we jumped directly to the segment that should have contained it
// but it wasn't there, so reuse Next() which should correctly
// get the next hit after it (we moved i.segmentOffset)

func (i *postingsIterator) Count() uint64 { _ = "STUB: not implemented"; return 0 }

func (i *postingsIterator) Empty() bool { _ = "STUB: not implemented"; return false }

func (i *postingsIterator) Close() error { _ = "STUB: not implemented"; return nil }

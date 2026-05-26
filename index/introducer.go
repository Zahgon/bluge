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

type segmentIntroduction struct {
	id        uint64
	data      *segmentWrapper
	obsoletes map[uint64]*roaring.Bitmap
	idTerms   []segment.Term
	internal  map[string][]byte

	applied           chan error
	persisted         chan error
	persistedCallback func(error)
}

type persistIntroduction struct {
	persisted map[uint64]*segmentWrapper
	applied   notificationChan
}

func (s *Writer) introducerLoop(introductions chan *segmentIntroduction,
	persists chan *persistIntroduction, merges chan *segmentMerge,
	introducerNotifier watcherChan, nextSnapshotEpoch uint64) {
	_ = "STUB: not implemented"
	return
}

func (s *Writer) introduceSegment(next *segmentIntroduction, introduceSnapshotEpoch uint64) error {
	_ = "STUB: not implemented"
	return nil
}

// prepare new index snapshot

// iterate through current segments

// see if optimistic work included this segment

// apply new obsoletions

// check for live size before copying

// append new segment, if any, to end of the new index snapshot

// take ownership of next.data's ref-count

// increment numItemsIntroduced which tracks the number of items
// queued for persistence.

func (s *Writer) introducePersist(persist *persistIntroduction, introduceSnapshotEpoch uint64) {
	_ = "STUB: not implemented"
	return
}

// see if this segment has been replaced

// update items persisted incase of a new segment snapshot

// The introducer should definitely handle the segmentMerge.notify
// channel before exiting the introduceMerge.
func (s *Writer) introduceMerge(nextMerge *segmentMerge, introduceSnapshotEpoch uint64) {
	_ = "STUB: not implemented"
	return
}

// iterate through current segments

// this segment is staying

// before the newMerge introduction, need to clean the newly
// merged segment wrt the current root segments, hence
// applying the obsolete segment contents to newly merged segment

// In case where all the docs in the newly merged segment getting
// deleted by the time we reach here, can skip the introduction.

// put new segment at end

// take ownership for nextMerge.new's ref-count

// 1 ref for the nextMerge.notify response

// notify requester that we incorporated this

func (s *Writer) replaceRoot(newSnapshot *Snapshot, persistedCh chan error, persistedCallback func(error)) {
	_ = "STUB: not implemented"
	return
}

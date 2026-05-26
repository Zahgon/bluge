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
	"github.com/blugelabs/bluge/index/mergeplan"
	segment "github.com/blugelabs/bluge_segment_api"
)

func (s *Writer) mergerLoop(merges chan *segmentMerge, persisterNotifier watcherChan) {
	_ = "STUB: not implemented"
	return
}

// tell the persister we're waiting for anything after the initialEpoch

// check to see if there is a new snapshot to persist

// lets get started

// index has been closed

// update the persister, that we're now waiting for something
// after lastEpochMergePlanned

func (s *Writer) planMergeAtSnapshot(merges chan *segmentMerge, ourSnapshot *Snapshot,
	options mergeplan.Options) error {
	_ = "STUB: not implemented"
	// build list of persisted segments in this snapshot
	return nil
}

// give this list to the planner

// nothing to do

// process tasks in serial for now

func (s *Writer) executeMergeTask(merges chan *segmentMerge, task *mergeplan.MergeTask) error {
	_ = "STUB: not implemented"
	return nil
}

// give it to the introducer

// it is safe to blockingly wait for the merge introduction
// here as the introducer is bound to handle the notify channel.

// decrement the ref counts on skipping introduction.
// FIXME stale file that won't get cleaned up

func (s *Writer) planSegmentsToMerge(task *mergeplan.MergeTask) (oldMap map[uint64]*segmentSnapshot,
	segmentsToMerge []segment.Segment, docsToDrop []*roaring.Bitmap) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

type mergeTaskIntroStatus struct {
	snapshot *Snapshot
	skipped  bool
}

type segmentMerge struct {
	id            uint64
	old           map[uint64]*segmentSnapshot
	oldNewDocNums map[uint64][]uint64
	new           *segmentWrapper
	notifyCh      chan *mergeTaskIntroStatus
}

// ProcessSegmentNow takes in a segmentID, the current version of that segment snapshot
// which could have more deleted items since we examined it for the merge, and a
// roaringBitmap to track these new deletions.
// If this segment isn't going away, we do nothing, returning false.
// If this segment is going away, we check for any deletions since we examined it
// during the merge, for each of these, we find the new document number of the item,
// and flip the bit in the newSegmentDeleted bitmap, then returning true.
func (s *segmentMerge) ProcessSegmentNow(segmentID uint64, segSnapNow *segmentSnapshot,
	newSegmentDeleted *roaring.Bitmap) bool {
	_ = "STUB: not implemented"
	return false
}

// assume all these deletes are new

// if we already knew about some of them, remove

// clean up the old segment map to figure out the
// obsolete segments wrt root in meantime, whatever
// segments left behind in old map after processing
// the root segments would be the obsolete segment set

// perform a merging of the given SegmentBase instances into a new,
// persisted segment, and synchronously introduce that new segment
// into the root
func (s *Writer) mergeSegmentBases(merges chan *segmentMerge, snapshot *Snapshot,
	sbs []segment.Segment, sbsDrops []*roaring.Bitmap,
	sbsIndexes []int) (*Snapshot, uint64, error) {
	_ = "STUB: not implemented"
	return nil, 0, nil
}

// update persisted stats

// send to introducer

// blockingly wait for the introduction to complete

// decrement the ref counts on skipping introduction.

func (s *Writer) merge(segments []segment.Segment, drops []*roaring.Bitmap, id uint64) (
	[][]uint64, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

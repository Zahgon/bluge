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

package index

type DeletionPolicy interface {
	Commit(snapshot *Snapshot)
	Cleanup(Directory) error
}

type KeepNLatestDeletionPolicy struct {
	n                 int
	liveEpochs        []uint64
	deletableEpochs   []uint64
	liveSegments      map[uint64]map[uint64]struct{}
	knownSegmentFiles map[uint64]struct{}
}

func NewKeepNLatestDeletionPolicy(n int) *KeepNLatestDeletionPolicy {
	_ = "STUB: not implemented"
	return nil
}

func (p *KeepNLatestDeletionPolicy) Commit(snapshot *Snapshot) {
	_ = "STUB: not implemented"
	// build map of segments in this snapshot
	return
}

// add new epoch to the end

// trim off epochs no longer needed and track separately

func (p *KeepNLatestDeletionPolicy) Cleanup(dir Directory) error {
	_ = "STUB: not implemented"
	return nil
}

func (p *KeepNLatestDeletionPolicy) cleanupSnapshots(dir Directory) {
	_ = "STUB: not implemented"
	return
}

func (p *KeepNLatestDeletionPolicy) cleanupSegments(dir Directory) {
	_ = "STUB: not implemented"
	return
}

// check all of the live snapshots and see if this file is needed

// segment is still in use

// file is no longer needed by anyone

// unable to remove, we'll try again next time

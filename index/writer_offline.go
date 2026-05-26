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

import (
	"sync"
)

type WriterOffline struct {
	m         sync.Mutex
	config    Config
	directory Directory
	segPlugin *SegmentPlugin
	segCount  uint64
	segIDs    []uint64

	mergeMax int
}

func OpenOfflineWriter(config Config) (writer *WriterOffline, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *WriterOffline) Batch(batch *Batch) (err error) { _ = "STUB: not implemented"; return nil }

func (s *WriterOffline) doMerge() error { _ = "STUB: not implemented"; return nil }

// merge the next <mergeMax> number of segments into one new one
// or, if there are fewer than <mergeMax> remaining, merge them all

// open each of the segments to be merged

// closeOpenedSegs attempts to close all opened
// segments even if an error occurs, in which case
// the first error is returned

// do the merge

// close segments opened for merge

// remove merged segments

func (s *WriterOffline) Close() error { _ = "STUB: not implemented"; return nil }

// perform all the merging into one segment

// open the merged segment

// fake snapshot referencing this segment

// persist the snapshot

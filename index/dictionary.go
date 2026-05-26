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

type segmentDictCursor struct {
	dict segment.Dictionary
	itr  segment.DictionaryIterator
	curr segment.DictionaryEntry
}

type dictionaryEntry struct {
	term  string
	count uint64
}

func (d *dictionaryEntry) Term() string { _ = "STUB: not implemented"; return "" }

func (d *dictionaryEntry) Count() uint64 { _ = "STUB: not implemented"; return 0 }

type dictionary struct {
	snapshot *Snapshot
	cursors  []*segmentDictCursor
	entry    dictionaryEntry
}

func (i *dictionary) Len() int           { _ = "STUB: not implemented"; return 0 }
func (i *dictionary) Less(a, b int) bool { _ = "STUB: not implemented"; return false }

func (i *dictionary) Swap(a, b int) { _ = "STUB: not implemented"; return }

func (i *dictionary) Push(x interface{}) { _ = "STUB: not implemented"; return }

func (i *dictionary) Pop() interface{} { _ = "STUB: not implemented"; return nil }

func (i *dictionary) Next() (segment.DictionaryEntry, error) {
	_ = "STUB: not implemented"
	return *new(segment.DictionaryEntry), nil
}

// at end of this cursor, remove it

// modified heap, fix it

// look for any other entries with the exact same term

// at end of this cursor, remove it

// modified heap, fix it

func (i *dictionary) Close() error { _ = "STUB: not implemented"; return nil }

func (i *dictionary) Contains(key []byte) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

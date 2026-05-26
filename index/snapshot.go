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
	"bufio"
	"io"
	"sync"

	"github.com/RoaringBitmap/roaring"
	segment "github.com/blugelabs/bluge_segment_api"
)

type asyncSegmentResult struct {
	dict    segment.Dictionary
	dictItr segment.DictionaryIterator

	index int
	docs  *roaring.Bitmap

	err error
}

type Snapshot struct {
	parent  *Writer
	segment []*segmentSnapshot
	offsets []uint64
	epoch   uint64
	size    uint64
	creator string

	m    sync.Mutex // Protects the fields that follow.
	refs int64

	m2        sync.Mutex                     // Protects the fields that follow.
	fieldTFRs map[string][]*postingsIterator // keyed by field, recycled TFR's
}

func (i *Snapshot) Segments() []SegmentSnapshot { _ = "STUB: not implemented"; return nil }

func (i *Snapshot) addRef() { _ = "STUB: not implemented"; return }

func (i *Snapshot) decRef() (err error) { _ = "STUB: not implemented"; return nil }

func (i *Snapshot) Close() error { _ = "STUB: not implemented"; return nil }

func (i *Snapshot) Size() int { _ = "STUB: not implemented"; return 0 }

func (i *Snapshot) updateSize() { _ = "STUB: not implemented"; return }

func (i *Snapshot) newDictionary(field string,
	makeItr func(i segment.Dictionary) segment.DictionaryIterator,
	randomLookup bool) (*dictionary, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// after ensuring we've read all items on channel

// prepare heap

func (i *Snapshot) DictionaryLookup(field string) (segment.DictionaryLookup, error) {
	_ = "STUB: not implemented"
	return *new(segment.DictionaryLookup), nil
}

func (i *Snapshot) DictionaryIterator(field string, automaton segment.Automaton, start, end []byte) (
	segment.DictionaryIterator, error) {
	_ = "STUB: not implemented"
	return *new(segment.DictionaryIterator), nil
}

func (i *Snapshot) Fields() ([]string, error) { _ = "STUB: not implemented"; return nil, nil }

type collectionStats struct {
	totalDocCount    uint64
	docCount         uint64
	sumTotalTermFreq uint64
}

func (c *collectionStats) TotalDocumentCount() uint64 { _ = "STUB: not implemented"; return 0 }

func (c *collectionStats) DocumentCount() uint64 { _ = "STUB: not implemented"; return 0 }

func (c *collectionStats) SumTotalTermFrequency() uint64 { _ = "STUB: not implemented"; return 0 }

func (c *collectionStats) Merge(other segment.CollectionStats) { _ = "STUB: not implemented"; return }

func (i *Snapshot) CollectionStats(field string) (segment.CollectionStats, error) {
	_ = "STUB: not implemented"
	// first handle case where this is a virtual field
	return *new(segment.CollectionStats), nil
}

// FIXME just making this work for now, possibly should be async

func (i *Snapshot) Count() (uint64, error) { _ = "STUB: not implemented"; return 0, nil }

func (i *Snapshot) postingsIteratorAll(term string) (segment.PostingsIterator, error) {
	_ = "STUB: not implemented"
	return *new(segment.PostingsIterator), nil
}

func (i *Snapshot) newPostingsIteratorAll(term string, results chan *asyncSegmentResult) (segment.PostingsIterator, error) {
	_ = "STUB: not implemented"
	return *new(segment.PostingsIterator), nil
}

// returns the first error encountered

func (i *Snapshot) VisitStoredFields(number uint64, visitor segment.StoredFieldVisitor) error {
	_ = "STUB: not implemented"
	return nil
}

func (i *Snapshot) segmentIndexAndLocalDocNumFromGlobal(docNum uint64) (segmentIndex int, localDocNum uint64) {
	_ = "STUB: not implemented"
	return 0, 0
}

func (i *Snapshot) PostingsIterator(term []byte, field string, includeFreq,
	includeNorm, includeTermVectors bool) (segment.PostingsIterator, error) {
	_ = "STUB: not implemented"
	return *new(segment.PostingsIterator), nil
}

func (i *Snapshot) allocPostingsIterator(field string) (tfr *postingsIterator) {
	_ = "STUB: not implemented"
	return nil
}

func (i *Snapshot) recyclePostingsIterator(tfr *postingsIterator) {
	_ = "STUB: not implemented"

	// Do not recycle an optimized unadorned term field reader (used for
	// ConjunctionUnadorned or DisjunctionUnadorned), during when a fresh
	// roaring.Bitmap is built by AND-ing or OR-ing individual bitmaps,
	// and we'll need to release them for GC. (See MB-40916)
	return
}

// if we're not the current root (mutations happened), don't bother recycling

func (i *Snapshot) unadornedPostingsIterator(
	term []byte, field string) *postingsIterator {
	_ = "STUB: not implemented"
	// This IndexSnapshotTermFieldReader will not be recycled, more
	// conversation here: https://github.com/blevesearch/bleve/pull/1438
	return nil
}

const blugeSnapshotFormatVersion1 = 1
const blugeSnapshotFormatVersion = blugeSnapshotFormatVersion1
const crcWidth = 4

func (i *Snapshot) WriteTo(w io.Writer, _ chan struct{}) (int64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// write the bluge snapshot format version number

// write number of segments

// write crc32 at end of file

func recordSegment(w io.Writer, snapshot *segmentSnapshot, id uint64, typ string, ver uint32) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// record type

// record version

// record segment id

// record deleted bits

// first length

// then data

func writeVarLenString(w io.Writer, intBuf []byte, str string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (i *Snapshot) ReadFrom(r io.Reader) (int64, error) { _ = "STUB: not implemented"; return 0, nil }

// read bluge snapshot format version

func (i *Snapshot) readFromVersion1(br *bufio.Reader) (int64, error) {
	_ = "STUB: not implemented"
	return 0,

		// read number of segments
		nil
}

func (i *Snapshot) readSegmentSnapshot(br *bufio.Reader) (bytesRead int64, ss *segmentSnapshot, err error) {
	_ = "STUB: not implemented"
	return 0, nil, nil

	// read type
}

// read ver

// read segment id

// read size of deleted bitmap

func readVarLenString(r *bufio.Reader) (n int, str string, err error) {
	_ = "STUB: not implemented"
	return 0, "", nil
}

func (i *Snapshot) DocumentValueReader(fields []string) (
	segment.DocumentValueReader, error) {
	_ = "STUB: not implemented"
	return *new(segment.DocumentValueReader), nil
}

func (i *Snapshot) Backup(remote Directory, cancel chan struct{}) error {
	_ = "STUB: not implemented"
	// first copy all the segments
	return nil
}

// now persist ourself (snapshot)

type documentValueReader struct {
	i      *Snapshot
	fields []string
	sdvr   segment.DocumentValueReader

	currSegmentIndex int
}

func (dvr *documentValueReader) VisitDocumentValues(number uint64,
	visitor segment.DocumentValueVisitor) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// handle virtual fields first

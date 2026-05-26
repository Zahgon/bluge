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
	"io"
	"sync"

	"github.com/RoaringBitmap/roaring"
	segment "github.com/blugelabs/bluge_segment_api"
)

type SegmentPlugin struct {
	Type    string
	Version uint32
	New     func(results []segment.Document, normCalc func(string, int) float32) (segment.Segment, uint64, error)
	Load    func(*segment.Data) (segment.Segment, error)
	Merge   func([]segment.Segment, []*roaring.Bitmap, int) segment.Merger
}

func supportedSegmentTypes(supportedSegmentPlugins map[string]map[uint32]*SegmentPlugin) (rv []string) {
	_ = "STUB: not implemented"
	return nil
}

func supportedSegmentTypeVersions(supportedSegmentPlugins map[string]map[uint32]*SegmentPlugin, typ string) (
	rv []uint32) {
	_ = "STUB: not implemented"
	return nil
}

func loadSegmentPlugin(supportedSegmentPlugins map[string]map[uint32]*SegmentPlugin,
	forcedSegmentType string, forcedSegmentVersion uint32) (*SegmentPlugin, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *Writer) newSegment(results []segment.Document) (*segmentWrapper, uint64, error) {
	_ = "STUB: not implemented"
	return nil, 0, nil
}

type segmentWrapper struct {
	segment.Segment
	refCounter
	persisted bool
}

func (s segmentWrapper) Persisted() bool { _ = "STUB: not implemented"; return false }

func (s segmentWrapper) Close() error { _ = "STUB: not implemented"; return nil }

type refCounter interface {
	AddRef()
	DecRef() error
}

type noOpRefCounter struct{}

func (noOpRefCounter) AddRef()       { _ = "STUB: not implemented"; return }
func (noOpRefCounter) DecRef() error { _ = "STUB: not implemented"; return nil }

type closeOnLastRefCounter struct {
	closer io.Closer
	m      sync.Mutex
	refs   int64
}

func (c *closeOnLastRefCounter) AddRef() { _ = "STUB: not implemented"; return }

func (c *closeOnLastRefCounter) DecRef() error { _ = "STUB: not implemented"; return nil }

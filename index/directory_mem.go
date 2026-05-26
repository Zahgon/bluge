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
	"bytes"
	"io"
	"sync"

	segment "github.com/blugelabs/bluge_segment_api"
)

type InMemoryDirectory struct {
	segLock  sync.RWMutex
	segments map[uint64]*bytes.Buffer
}

func NewInMemoryDirectory() *InMemoryDirectory { _ = "STUB: not implemented"; return nil }

func (d *InMemoryDirectory) Setup(readOnly bool) error { _ = "STUB: not implemented"; return nil }

func (d *InMemoryDirectory) List(kind string) ([]uint64, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *InMemoryDirectory) Load(kind string, id uint64) (*segment.Data, io.Closer, error) {
	_ = "STUB: not implemented"
	return nil, *new(io.Closer), nil
}

func (d *InMemoryDirectory) Persist(kind string, id uint64, w WriterTo, closeCh chan struct{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *InMemoryDirectory) Remove(kind string, id uint64) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *InMemoryDirectory) Stats() (numItems, numBytes uint64) {
	_ = "STUB: not implemented"
	return 0, 0
}

func (d *InMemoryDirectory) Sync() error { _ = "STUB: not implemented"; return nil }

func (d *InMemoryDirectory) Lock() error { _ = "STUB: not implemented"; return nil }

func (d *InMemoryDirectory) Unlock() error { _ = "STUB: not implemented"; return nil }

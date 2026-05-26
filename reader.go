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

package bluge

import (
	"context"

	"github.com/blugelabs/bluge/index"

	segment "github.com/blugelabs/bluge_segment_api"

	"github.com/blugelabs/bluge/search"
)

type Reader struct {
	config Config
	reader *index.Snapshot
}

func OpenReader(config Config) (*Reader, error) { _ = "STUB: not implemented"; return nil, nil }

func (r *Reader) Count() (count uint64, err error) { _ = "STUB: not implemented"; return 0, nil }

func (r *Reader) Fields() (fields []string, err error) { _ = "STUB: not implemented"; return nil, nil }

type StoredFieldVisitor func(field string, value []byte) bool

func (r *Reader) VisitStoredFields(number uint64, visitor StoredFieldVisitor) error {
	_ = "STUB: not implemented"
	return nil
}

func (r *Reader) Search(ctx context.Context, req SearchRequest) (search.DocumentMatchIterator, error) {
	_ = "STUB: not implemented"
	return *new(search.DocumentMatchIterator), nil
}

// FIXME search stats on reader?

func (r *Reader) DictionaryIterator(field string, automaton segment.Automaton, start, end []byte) (segment.DictionaryIterator, error) {
	_ = "STUB: not implemented"
	return *new(segment.DictionaryIterator), nil
}

func (r *Reader) Backup(path string, cancel chan struct{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (r *Reader) Close() error { _ = "STUB: not implemented"; return nil }

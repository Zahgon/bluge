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
	segment "github.com/blugelabs/bluge_segment_api"

	"github.com/blugelabs/bluge/index"
)

type Writer struct {
	config Config
	chill  *index.Writer
}

func OpenWriter(config Config) (*Writer, error) { _ = "STUB: not implemented"; return nil, nil }

func (w *Writer) Insert(doc segment.Document) error { _ = "STUB: not implemented"; return nil }

func (w *Writer) Update(id segment.Term, doc segment.Document) error {
	_ = "STUB: not implemented"
	return nil
}

func (w *Writer) Delete(id segment.Term) error { _ = "STUB: not implemented"; return nil }

func (w *Writer) Batch(batch *index.Batch) error { _ = "STUB: not implemented"; return nil }

func (w *Writer) Close() error { _ = "STUB: not implemented"; return nil }

func (w *Writer) Reader() (*Reader, error) { _ = "STUB: not implemented"; return nil, nil }

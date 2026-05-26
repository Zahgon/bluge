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

package bluge

import (
	segment "github.com/blugelabs/bluge_segment_api"
)

type Document []Field

func NewDocument(id string) *Document { _ = "STUB: not implemented"; return nil }

func NewDocumentWithIdentifier(id Identifier) *Document { _ = "STUB: not implemented"; return nil }

func (d Document) Size() int { _ = "STUB: not implemented"; return 0 }

// ID is an experimental helper method
// to simplify common use cases
func (d Document) ID() segment.Term { _ = "STUB: not implemented"; return *new(segment.Term) }

func (d *Document) AddField(f Field) *Document { _ = "STUB: not implemented"; return nil }

// FieldConsumer is anything which can consume a field
// Fields can implement this interface to consume the
// content of another field.
type FieldConsumer interface {
	Consume(Field)
}

func (d Document) Analyze() { _ = "STUB: not implemented"; return }

// see if any of the composite fields need this

// never include yourself

func (d Document) EachField(vf segment.VisitField) { _ = "STUB: not implemented"; return }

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

package analysis

import (
	"reflect"

	segment "github.com/blugelabs/bluge_segment_api"
)

var reflectStaticSizeTokenLocation int
var reflectStaticSizeTokenFreq int

func init() {
	var tl TokenLocation
	reflectStaticSizeTokenLocation = int(reflect.TypeOf(tl).Size())
	var tf TokenFreq
	reflectStaticSizeTokenFreq = int(reflect.TypeOf(tf).Size())
}

// TokenLocation represents one occurrence of a term at a particular location in
// a field. Start, End and Position have the same meaning as in analysis.Token.
// Field and ArrayPositions identify the field value in the source document.
// See document.Field for details.
type TokenLocation struct {
	FieldVal    string
	StartVal    int
	EndVal      int
	PositionVal int
}

func (tl *TokenLocation) Field() string { _ = "STUB: not implemented"; return "" }

func (tl *TokenLocation) Pos() int { _ = "STUB: not implemented"; return 0 }

func (tl *TokenLocation) Start() int { _ = "STUB: not implemented"; return 0 }

func (tl *TokenLocation) End() int { _ = "STUB: not implemented"; return 0 }

func (tl *TokenLocation) Size() int { _ = "STUB: not implemented"; return 0 }

// TokenFreq represents all the occurrences of a term in all fields of a
// document.
type TokenFreq struct {
	TermVal   []byte
	Locations []*TokenLocation
	frequency int
}

func (tf *TokenFreq) Size() int { _ = "STUB: not implemented"; return 0 }

func (tf *TokenFreq) Term() []byte { _ = "STUB: not implemented"; return nil }

func (tf *TokenFreq) Frequency() int { _ = "STUB: not implemented"; return 0 }

func (tf *TokenFreq) EachLocation(location segment.VisitLocation) {
	_ = "STUB: not implemented"
	return
}

// TokenFrequencies maps document terms to their combined frequencies from all
// fields.
type TokenFrequencies map[string]*TokenFreq

func (tfs TokenFrequencies) Size() int { _ = "STUB: not implemented"; return 0 }

func (tfs TokenFrequencies) MergeAll(remoteField string, other TokenFrequencies) {
	_ = "STUB: not implemented"
	// walk the new token frequencies
	return
}

func (tfs TokenFrequencies) mergeOne(remoteField, tfk string, tf *TokenFreq) {
	_ = "STUB: not implemented"
	// set the remoteField value in incoming token freqs
	return
}

func (tfs TokenFrequencies) MergeOneBytes(remoteField string, tfk []byte, tf *TokenFreq) {
	_ = "STUB: not implemented"
	// set the remoteField value in incoming token freqs
	return
}

func TokenFrequency(tokens TokenStream, includeTermVectors bool, startOffset int) (
	tokenFreqs TokenFrequencies, position int) {
	_ = "STUB: not implemented"
	return *new(TokenFrequencies), 0
}

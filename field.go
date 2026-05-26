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
	"time"

	segment "github.com/blugelabs/bluge_segment_api"

	"github.com/blugelabs/bluge/analysis/analyzer"

	"github.com/blugelabs/bluge/analysis"
)

type FieldOptions int

const (
	Index FieldOptions = 1 << iota
	Store
	SearchTermPositions
	HighlightMatches
	Sortable
	Aggregatable
)

func (o FieldOptions) Index() bool { _ = "STUB: not implemented"; return false }

func (o FieldOptions) Store() bool { _ = "STUB: not implemented"; return false }

func (o FieldOptions) IncludeLocations() bool { _ = "STUB: not implemented"; return false }

func (o FieldOptions) IndexDocValues() bool { _ = "STUB: not implemented"; return false }

type Field interface {
	segment.Field

	Analyze(int) int
	AnalyzedTokenFrequencies() analysis.TokenFrequencies

	PositionIncrementGap() int

	Size() int
}

type TermField struct {
	FieldOptions
	name                 string
	value                []byte
	numPlainTextBytes    int
	analyzedLength       int
	analyzedTokenFreqs   analysis.TokenFrequencies
	analyzer             Analyzer
	positionIncrementGap int
}

func (b *TermField) PositionIncrementGap() int { _ = "STUB: not implemented"; return 0 }

func (b *TermField) SetPositionIncrementGap(positionIncrementGap int) *TermField {
	_ = "STUB: not implemented"
	return nil
}

func (b *TermField) Name() string { _ = "STUB: not implemented"; return "" }

func (b *TermField) Size() int { _ = "STUB: not implemented"; return 0 }

func (b *TermField) AnalyzedLength() int { _ = "STUB: not implemented"; return 0 }

func (b *TermField) AnalyzedTokenFrequencies() analysis.TokenFrequencies {
	_ = "STUB: not implemented"
	return *new(analysis.TokenFrequencies)
}

func (b *TermField) Value() []byte { _ = "STUB: not implemented"; return nil }

func (b *TermField) NumPlainTextBytes() int { _ = "STUB: not implemented"; return 0 }

func (b *TermField) StoreValue() *TermField { _ = "STUB: not implemented"; return nil }

func (b *TermField) Sortable() *TermField { _ = "STUB: not implemented"; return nil }

func (b *TermField) Aggregatable() *TermField { _ = "STUB: not implemented"; return nil }

func (b *TermField) SearchTermPositions() *TermField { _ = "STUB: not implemented"; return nil }

func (b *TermField) HighlightMatches() *TermField { _ = "STUB: not implemented"; return nil }

func (b *TermField) EachTerm(vt segment.VisitTerm) { _ = "STUB: not implemented"; return }

func (b *TermField) Length() int { _ = "STUB: not implemented"; return 0 }

func (b *TermField) baseAnalayze(typ analysis.TokenType) analysis.TokenStream {
	_ = "STUB: not implemented"
	return *new(analysis.TokenStream)
}

func (b *TermField) WithAnalyzer(fieldAnalyzer Analyzer) *TermField {
	_ = "STUB: not implemented"
	return nil
}

func (b *TermField) Analyze(startOffset int) (lastPos int) { _ = "STUB: not implemented"; return 0 }

// need to copy

// number of tokens in this doc field

const defaultTextIndexingOptions = Index

type Analyzer interface {
	Analyze(input []byte) analysis.TokenStream
}

var standardAnalyzer = analyzer.NewStandardAnalyzer()

func NewKeywordField(name, value string) *TermField { _ = "STUB: not implemented"; return nil }

func NewKeywordFieldBytes(name string, value []byte) *TermField {
	_ = "STUB: not implemented"
	return nil
}

func NewTextField(name, value string) *TermField { _ = "STUB: not implemented"; return nil }

func NewTextFieldBytes(name string, value []byte) *TermField { _ = "STUB: not implemented"; return nil }

func newTextField(name string, value []byte, fieldAnalyzer Analyzer) *TermField {
	_ = "STUB: not implemented"
	return nil
}

const defaultNumericIndexingOptions = Index | Sortable | Aggregatable

const defaultNumericPrecisionStep uint = 4

func addShiftTokens(tokens analysis.TokenStream, original int64, shiftBy uint, typ analysis.TokenType) analysis.TokenStream {
	_ = "STUB: not implemented"
	return *new(analysis.TokenStream)
}

type numericAnalyzer struct {
	tokenType analysis.TokenType
	shiftBy   uint
}

func (n *numericAnalyzer) Analyze(input []byte) analysis.TokenStream {
	_ = "STUB: not implemented"
	return *new(analysis.TokenStream)
}

func NewNumericField(name string, number float64) *TermField { _ = "STUB: not implemented"; return nil }

func newNumericFieldWithIndexingOptions(name string, number float64, options FieldOptions) *TermField {
	_ = "STUB: not implemented"
	return nil
}

func DecodeNumericFloat64(value []byte) (float64, error) { _ = "STUB: not implemented"; return 0, nil }

const defaultDateTimeIndexingOptions = Index | Sortable | Aggregatable

const defaultDateTimePrecisionStep uint = 4

func NewDateTimeField(name string, dt time.Time) *TermField { _ = "STUB: not implemented"; return nil }

func DecodeDateTime(value []byte) (time.Time, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), nil
}

var geoPrecisionStep uint = 9

func NewGeoPointField(name string, lon, lat float64) *TermField {
	_ = "STUB: not implemented"
	return nil
}

func DecodeGeoLonLat(value []byte) (lon, lat float64, err error) {
	_ = "STUB: not implemented"
	return 0, 0, nil
}

const defaultCompositeIndexingOptions = Index

type CompositeField struct {
	*TermField
	includedFields map[string]bool
	excludedFields map[string]bool
	defaultInclude bool
}

func NewCompositeFieldIncluding(name string, including []string) *CompositeField {
	_ = "STUB: not implemented"
	return nil
}

func NewCompositeFieldExcluding(name string, excluding []string) *CompositeField {
	_ = "STUB: not implemented"
	return nil
}

func NewCompositeField(name string, defaultInclude bool, include, exclude []string) *CompositeField {
	_ = "STUB: not implemented"
	return nil
}

func newCompositeFieldWithIndexingOptions(name string, defaultInclude bool, include, exclude []string,
	options FieldOptions) *CompositeField {
	_ = "STUB: not implemented"
	return nil
}

func (c *CompositeField) Size() int { _ = "STUB: not implemented"; return 0 }

func (c *CompositeField) Analyze(int) int { _ = "STUB: not implemented"; return 0 }

func (c *CompositeField) PositionIncrementGap() int { _ = "STUB: not implemented"; return 0 }

func (c *CompositeField) includesField(field string) bool { _ = "STUB: not implemented"; return false }

func (c *CompositeField) Consume(field Field) { _ = "STUB: not implemented"; return }

func (c *CompositeField) EachTerm(vt segment.VisitTerm) { _ = "STUB: not implemented"; return }

func (c *CompositeField) Length() int { _ = "STUB: not implemented"; return 0 }

func NewStoredOnlyField(name string, value []byte) *TermField {
	_ = "STUB: not implemented"
	return nil
}

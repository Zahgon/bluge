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

package search

import (
	segment "github.com/blugelabs/bluge_segment_api"

	"github.com/blugelabs/bluge/analysis"
)

type Location struct {
	Pos   int
	Start int
	End   int
}

func (l *Location) Size() int { _ = "STUB: not implemented"; return 0 }

type Locations []*Location

func (p Locations) Len() int      { _ = "STUB: not implemented"; return 0 }
func (p Locations) Swap(i, j int) { _ = "STUB: not implemented"; return }

func (p Locations) Less(i, j int) bool { _ = "STUB: not implemented"; return false }

func (p Locations) Dedupe() Locations {
	_ = "STUB: not implemented" // destructive!
	return *new(Locations)
}

// duplicate, so only move fast ahead

type TermLocationMap map[string]Locations

func (t TermLocationMap) AddLocation(term string, location *Location) {
	_ = "STUB: not implemented"
	return
}

type FieldTermLocationMap map[string]TermLocationMap

type FieldTermLocation struct {
	Field    string
	Term     string
	Location Location
}

type FieldFragmentMap map[string][]string

type DocumentMatch struct {
	reader      MatchReader
	Number      uint64
	Score       float64
	Explanation *Explanation
	Locations   FieldTermLocationMap
	SortValue   [][]byte

	docValues map[string][][]byte

	// used to maintain natural index order
	HitNumber int

	// used to temporarily hold field term location information during
	// search processing in an efficient, recycle-friendly manner, to
	// be later incorporated into the Locations map when search
	// results are completed
	FieldTermLocations []FieldTermLocation
}

func (dm *DocumentMatch) SetReader(r MatchReader) { _ = "STUB: not implemented"; return }

func (dm *DocumentMatch) addDocValue(name string, value []byte) { _ = "STUB: not implemented"; return }

func (dm *DocumentMatch) LoadDocumentValues(ctx *Context, fields []string) error {
	_ = "STUB: not implemented"
	return nil
}

func (dm *DocumentMatch) DocValues(field string) [][]byte { _ = "STUB: not implemented"; return nil }

func (dm *DocumentMatch) VisitStoredFields(visitor segment.StoredFieldVisitor) error {
	_ = "STUB: not implemented"
	return nil
}

// Reset allows an already allocated DocumentMatch to be reused
func (dm *DocumentMatch) Reset() *DocumentMatch {
	_ = "STUB: not implemented"
	// remember the [][]byte used for sort
	return nil
}

// remember the FieldTermLocations backing array

// idiom to copy over from empty DocumentMatch (0 allocations)

// reuse the [][]byte already allocated (and reset len to 0)

// reuse the FieldTermLocations already allocated (and reset len to 0)

func (dm *DocumentMatch) Size() int { _ = "STUB: not implemented"; return 0 }

// Complete performs final preparation & transformation of the
// DocumentMatch at the end of search processing, also allowing the
// caller to provide an optional preallocated locations slice
func (dm *DocumentMatch) Complete(prealloc []Location) []Location {
	_ = "STUB: not implemented"
	// transform the FieldTermLocations slice into the Locations map
	return nil
}

// if the loc is before or at the last location, then there
// might be duplicates that need to be deduplicated

// recycle

// recycle

func (dm *DocumentMatch) String() string { _ = "STUB: not implemented"; return "" }

type DocumentMatchCollection []*DocumentMatch

func (c DocumentMatchCollection) Len() int           { _ = "STUB: not implemented"; return 0 }
func (c DocumentMatchCollection) Swap(i, j int)      { _ = "STUB: not implemented"; return }
func (c DocumentMatchCollection) Less(i, j int) bool { _ = "STUB: not implemented"; return false }

type Searcher interface {
	Next(ctx *Context) (*DocumentMatch, error)
	Advance(ctx *Context, number uint64) (*DocumentMatch, error)
	Close() error
	Count() uint64
	Min() int
	Size() int

	DocumentMatchPoolSize() int
}

type SearcherOptions struct {
	SimilarityForField func(field string) Similarity
	DefaultSearchField string
	DefaultAnalyzer    *analysis.Analyzer
	Explain            bool
	IncludeTermVectors bool
	Score              string
}

// Context represents the context around a single search
type Context struct {
	DocumentMatchPool *DocumentMatchPool
	dvReaders         map[DocumentValueReadable]segment.DocumentValueReader
}

func NewSearchContext(size, sortSize int) *Context { _ = "STUB: not implemented"; return nil }

func (sc *Context) DocValueReaderForReader(r DocumentValueReadable, fields []string) (segment.DocumentValueReader, error) {
	_ = "STUB: not implemented"
	return *new(segment.DocumentValueReader), nil
}

func (sc *Context) Size() int { _ = "STUB: not implemented"; return 0 }

type DocumentValueReadable interface {
	// DocumentValueReader provides a way to find all of the document
	// values stored in the specified fields.  The returned
	// DocumentValueReader provides a means to visit specific document
	// numbers.
	DocumentValueReader(fields []string) (segment.DocumentValueReader, error)
}

type StoredFieldVisitable interface {
	// VisitStoredFields will call the visitor for each stored field
	// of the specified document number.
	VisitStoredFields(number uint64, visitor segment.StoredFieldVisitor) error
}

type MatchReader interface {
	DocumentValueReadable
	StoredFieldVisitable
}

type Reader interface {
	DocumentValueReadable

	StoredFieldVisitable

	CollectionStats(field string) (segment.CollectionStats, error)

	// DictionaryLookup provides a way to quickly determine if a term is
	// in the dictionary for the specified field.
	DictionaryLookup(field string) (segment.DictionaryLookup, error)

	// DictionaryIterator provides a way to explore the terms used in the
	// specified field.  You can optionally filter these terms
	// by the provided Automaton, or start/end terms.
	DictionaryIterator(field string, automaton segment.Automaton, start,
		end []byte) (segment.DictionaryIterator, error)

	// PostingsIterator provides a way to find information about all documents
	// that use the specified term in the specified field.
	PostingsIterator(term []byte, field string, includeFreq, includeNorm,
		includeTermVectors bool) (segment.PostingsIterator, error)

	// Close releases all resources associated with this Reader
	Close() error
}

type Similarity interface {
	ComputeNorm(numTerms int) float32
	Scorer(boost float64, collectionStats segment.CollectionStats, termStats segment.TermStats) Scorer
}

type Scorer interface {
	Score(freq int, norm float64) float64
	Explain(freq int, norm float64) *Explanation
}

type CompositeScorer interface {
	ScoreComposite(constituents []*DocumentMatch) float64
	ExplainComposite(constituents []*DocumentMatch) *Explanation
}

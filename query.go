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
	"math"
	"strings"
	"time"

	"github.com/blugelabs/bluge/analysis"
	"github.com/blugelabs/bluge/numeric/geo"
	"github.com/blugelabs/bluge/search"
)

// A Query represents a description of the type
// and parameters for a query into the index.
type Query interface {
	Searcher(i search.Reader,
		options search.SearcherOptions) (search.Searcher, error)
}

type querySlice []Query

func (s querySlice) searchers(i search.Reader, options search.SearcherOptions) (rv []search.Searcher, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// close all the already opened searchers

func (s querySlice) disjunction(i search.Reader, options search.SearcherOptions, min int) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

func (s querySlice) conjunction(i search.Reader, options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

type validatableQuery interface {
	Query
	Validate() error
}

type boost float64

func (b *boost) Value() float64 { _ = "STUB: not implemented"; return 0 }

type BooleanQuery struct {
	musts     querySlice
	shoulds   querySlice
	mustNots  querySlice
	boost     *boost
	scorer    search.CompositeScorer
	minShould int
}

// NewBooleanQuery creates a compound Query composed
// of several other Query objects.
// These other query objects are added using the
// AddMust() AddShould() and AddMustNot() methods.
// Result documents must satisfy ALL of the
// must Queries.
// Result documents must satisfy NONE of the must not
// Queries.
// Result documents that ALSO satisfy any of the should
// Queries will score higher.
func NewBooleanQuery() *BooleanQuery { _ = "STUB: not implemented"; return nil }

// SetMinShould requires that at least minShould of the
// should Queries must be satisfied.
func (q *BooleanQuery) SetMinShould(minShould int) *BooleanQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *BooleanQuery) AddMust(m ...Query) *BooleanQuery { _ = "STUB: not implemented"; return nil }

// Musts returns the queries that the documents must match
func (q *BooleanQuery) Musts() []Query { _ = "STUB: not implemented"; return nil }

func (q *BooleanQuery) AddShould(m ...Query) *BooleanQuery { _ = "STUB: not implemented"; return nil }

// Shoulds returns queries that the documents may match
func (q *BooleanQuery) Shoulds() []Query { _ = "STUB: not implemented"; return nil }

func (q *BooleanQuery) AddMustNot(m ...Query) *BooleanQuery { _ = "STUB: not implemented"; return nil }

// MustNots returns queries that the documents must not match
func (q *BooleanQuery) MustNots() []Query {
	_ = "STUB: not implemented"

	// MinShould returns the minimum number of should queries that need to match
	return nil
}

func (q *BooleanQuery) MinShould() int { _ = "STUB: not implemented"; return 0 }

func (q *BooleanQuery) SetBoost(b float64) *BooleanQuery { _ = "STUB: not implemented"; return nil }

func (q *BooleanQuery) Boost() float64 { _ = "STUB: not implemented"; return 0 }

func (q *BooleanQuery) initPrimarySearchers(i search.Reader, options search.SearcherOptions) (
	mustSearcher, shouldSearcher, mustNotSearcher search.Searcher, err error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), *new(search.Searcher), *new(search.Searcher), nil
}

func (q *BooleanQuery) Searcher(i search.Reader, options search.SearcherOptions) (rv search.Searcher, err error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

// if all 3 are nil, return MatchNone

// } else if mustSearcher == nil && shouldSearcher != nil && mustNotSearcher == nil {
//	DISABLED optimization, if only should searcher, just return it instead
//  While logically correct, returning the shouldSearcher looses the desired boost.
//	return shouldSearcher, nil

// if only mustNotSearcher, start with MatchAll

func replaceMatchNoneWithNil(s search.Searcher) search.Searcher {
	_ = "STUB: not implemented"
	return *new(search.Searcher)
}

func (q *BooleanQuery) Validate() error { _ = "STUB: not implemented"; return nil }

type DateRangeQuery struct {
	start          time.Time
	end            time.Time
	inclusiveStart bool
	inclusiveEnd   bool
	field          string
	boost          *boost
	scorer         search.Scorer
}

// NewDateRangeQuery creates a new Query for ranges
// of date values.
// Date strings are parsed using the DateTimeParser configured in the
//
//	top-level config.QueryDateTimeParser
//
// Either, but not both endpoints can be nil.
func NewDateRangeQuery(start, end time.Time) *DateRangeQuery { _ = "STUB: not implemented"; return nil }

// NewDateRangeInclusiveQuery creates a new Query for ranges
// of date values.
// Date strings are parsed using the DateTimeParser configured in the
//
//	top-level config.QueryDateTimeParser
//
// Either, but not both endpoints can be nil.
// startInclusive and endInclusive control inclusion of the endpoints.
func NewDateRangeInclusiveQuery(start, end time.Time, startInclusive, endInclusive bool) *DateRangeQuery {
	_ = "STUB: not implemented"
	return nil
}

// Start returns the date range start and if the start is included in the query
func (q *DateRangeQuery) Start() (time.Time, bool) {
	_ = "STUB: not implemented"
	return *new(time.Time), false
}

// End returns the date range end and if the end is included in the query
func (q *DateRangeQuery) End() (time.Time, bool) {
	_ = "STUB: not implemented"
	return *new(time.Time), false
}

func (q *DateRangeQuery) SetBoost(b float64) *DateRangeQuery { _ = "STUB: not implemented"; return nil }

func (q *DateRangeQuery) Boost() float64 { _ = "STUB: not implemented"; return 0 }

func (q *DateRangeQuery) SetField(f string) *DateRangeQuery { _ = "STUB: not implemented"; return nil }

func (q *DateRangeQuery) Field() string { _ = "STUB: not implemented"; return "" }

func (q *DateRangeQuery) Searcher(i search.Reader, options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

func (q *DateRangeQuery) parseEndpoints() (min, max float64, err error) {
	_ = "STUB: not implemented"
	return 0, 0, nil
}

// overflow

// overflow

func (q *DateRangeQuery) Validate() error { _ = "STUB: not implemented"; return nil }

func isDatetimeCompatible(t time.Time) bool { _ = "STUB: not implemented"; return false }

type FuzzyQuery struct {
	term      string
	prefix    int
	fuzziness int
	field     string
	boost     *boost
	scorer    search.Scorer
}

// NewFuzzyQuery creates a new Query which finds
// documents containing terms within a specific
// fuzziness of the specified term.
// The default fuzziness is 1.
//
// The current implementation uses Levenshtein edit
// distance as the fuzziness metric.
func NewFuzzyQuery(term string) *FuzzyQuery { _ = "STUB: not implemented"; return nil }

// Term returns the term being queried
func (q *FuzzyQuery) Term() string {
	_ = "STUB: not implemented"

	// PrefixLen returns the prefix match value
	return ""
}

func (q *FuzzyQuery) Prefix() int {
	_ = "STUB: not implemented"

	// Fuzziness returns the fuzziness of the query
	return 0
}

func (q *FuzzyQuery) Fuzziness() int { _ = "STUB: not implemented"; return 0 }

func (q *FuzzyQuery) SetBoost(b float64) *FuzzyQuery { _ = "STUB: not implemented"; return nil }

func (q *FuzzyQuery) Boost() float64 { _ = "STUB: not implemented"; return 0 }

func (q *FuzzyQuery) SetField(f string) *FuzzyQuery { _ = "STUB: not implemented"; return nil }

func (q *FuzzyQuery) Field() string { _ = "STUB: not implemented"; return "" }

func (q *FuzzyQuery) SetFuzziness(f int) *FuzzyQuery { _ = "STUB: not implemented"; return nil }

func (q *FuzzyQuery) SetPrefix(p int) *FuzzyQuery { _ = "STUB: not implemented"; return nil }

func (q *FuzzyQuery) Searcher(i search.Reader, options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

type GeoBoundingBoxQuery struct {
	topLeft     []float64
	bottomRight []float64
	field       string
	boost       *boost
	scorer      search.Scorer
}

// NewGeoBoundingBoxQuery creates a new Query for performing geo bounding
// box searches. The arguments describe the position of the box and documents
// which have an indexed geo point inside the box will be returned.
func NewGeoBoundingBoxQuery(topLeftLon, topLeftLat, bottomRightLon, bottomRightLat float64) *GeoBoundingBoxQuery {
	_ = "STUB: not implemented"
	return nil
}

// TopLeft returns the start corner of the bounding box
func (q *GeoBoundingBoxQuery) TopLeft() []float64 {
	_ = "STUB: not implemented"

	// BottomRight returns the end cornder of the bounding box
	return nil
}

func (q *GeoBoundingBoxQuery) BottomRight() []float64 { _ = "STUB: not implemented"; return nil }

func (q *GeoBoundingBoxQuery) SetBoost(b float64) *GeoBoundingBoxQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *GeoBoundingBoxQuery) Boost() float64 { _ = "STUB: not implemented"; return 0 }

func (q *GeoBoundingBoxQuery) SetField(f string) *GeoBoundingBoxQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *GeoBoundingBoxQuery) Field() string { _ = "STUB: not implemented"; return "" }

const (
	minLon = -180
	maxLon = 180
)

func (q *GeoBoundingBoxQuery) Searcher(i search.Reader, options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

// cross date line, rewrite as two parts

func (q *GeoBoundingBoxQuery) Validate() error { _ = "STUB: not implemented"; return nil }

type GeoDistanceQuery struct {
	location []float64
	distance string
	field    string
	boost    *boost
	scorer   search.Scorer
}

// NewGeoDistanceQuery creates a new Query for performing geo distance
// searches. The arguments describe a position and a distance. Documents
// which have an indexed geo point which is less than or equal to the provided
// distance from the given position will be returned.
func NewGeoDistanceQuery(lon, lat float64, distance string) *GeoDistanceQuery {
	_ = "STUB: not implemented"
	return nil
}

// Location returns the location being queried
func (q *GeoDistanceQuery) Location() []float64 {
	_ = "STUB: not implemented"

	// Distance returns the distance being queried
	return nil
}

func (q *GeoDistanceQuery) Distance() string { _ = "STUB: not implemented"; return "" }

func (q *GeoDistanceQuery) SetBoost(b float64) *GeoDistanceQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *GeoDistanceQuery) Boost() float64 { _ = "STUB: not implemented"; return 0 }

func (q *GeoDistanceQuery) SetField(f string) *GeoDistanceQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *GeoDistanceQuery) Field() string { _ = "STUB: not implemented"; return "" }

func (q *GeoDistanceQuery) Searcher(i search.Reader,
	options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

func (q *GeoDistanceQuery) Validate() error { _ = "STUB: not implemented"; return nil }

type GeoBoundingPolygonQuery struct {
	points []geo.Point
	field  string
	boost  *boost
	scorer search.Scorer
}

// FIXME document like the others
func NewGeoBoundingPolygonQuery(points []geo.Point) *GeoBoundingPolygonQuery {
	_ = "STUB: not implemented"
	return nil
}

// Points returns all the points being queried inside the bounding box
func (q *GeoBoundingPolygonQuery) Points() []geo.Point { _ = "STUB: not implemented"; return nil }

func (q *GeoBoundingPolygonQuery) SetBoost(b float64) *GeoBoundingPolygonQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *GeoBoundingPolygonQuery) Boost() float64 { _ = "STUB: not implemented"; return 0 }

func (q *GeoBoundingPolygonQuery) SetField(f string) *GeoBoundingPolygonQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *GeoBoundingPolygonQuery) Field() string { _ = "STUB: not implemented"; return "" }

func (q *GeoBoundingPolygonQuery) Searcher(i search.Reader,
	options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

func (q *GeoBoundingPolygonQuery) Validate() error { _ = "STUB: not implemented"; return nil }

type MatchAllQuery struct {
	boost *boost
}

// NewMatchAllQuery creates a Query which will
// match all documents in the index.
func NewMatchAllQuery() *MatchAllQuery { _ = "STUB: not implemented"; return nil }

func (q *MatchAllQuery) SetBoost(b float64) *MatchAllQuery { _ = "STUB: not implemented"; return nil }

func (q *MatchAllQuery) Boost() float64 { _ = "STUB: not implemented"; return 0 }

func (q *MatchAllQuery) Searcher(i search.Reader, options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

type MatchNoneQuery struct {
	boost *boost
}

// NewMatchNoneQuery creates a Query which will not
// match any documents in the index.
func NewMatchNoneQuery() *MatchNoneQuery { _ = "STUB: not implemented"; return nil }

func (q *MatchNoneQuery) SetBoost(b float64) *MatchNoneQuery { _ = "STUB: not implemented"; return nil }

func (q *MatchNoneQuery) Boost() float64 { _ = "STUB: not implemented"; return 0 }

func (q *MatchNoneQuery) Searcher(i search.Reader, options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

type MatchPhraseQuery struct {
	matchPhrase string
	field       string
	analyzer    *analysis.Analyzer
	boost       *boost
	slop        int
}

// NewMatchPhraseQuery creates a new Query object
// for matching phrases in the index.
// An Analyzer is chosen based on the field.
// Input text is analyzed using this analyzer.
// Token terms resulting from this analysis are
// used to build a search phrase.  Result documents
// must match this phrase. Queried field must have been indexed with
// IncludeTermVectors set to true.
func NewMatchPhraseQuery(matchPhrase string) *MatchPhraseQuery {
	_ = "STUB: not implemented"
	return nil
}

// Phrase returns the phrase being queried
func (q *MatchPhraseQuery) Phrase() string { _ = "STUB: not implemented"; return "" }

func (q *MatchPhraseQuery) SetBoost(b float64) *MatchPhraseQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *MatchPhraseQuery) Boost() float64 { _ = "STUB: not implemented"; return 0 }

func (q *MatchPhraseQuery) SetField(f string) *MatchPhraseQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *MatchPhraseQuery) Field() string {
	_ = "STUB: not implemented"

	// Slop returns the acceptable distance between tokens
	return ""
}

func (q *MatchPhraseQuery) Slop() int {
	_ = "STUB: not implemented"

	// SetSlop updates the sloppyness of the query
	// the phrase terms can be as "dist" terms away from each other
	return 0
}

func (q *MatchPhraseQuery) SetSlop(dist int) *MatchPhraseQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *MatchPhraseQuery) SetAnalyzer(a *analysis.Analyzer) *MatchPhraseQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *MatchPhraseQuery) Analyzer() *analysis.Analyzer { _ = "STUB: not implemented"; return nil }

func (q *MatchPhraseQuery) Searcher(i search.Reader, options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

func tokenStreamToPhrase(tokens analysis.TokenStream) [][]string {
	_ = "STUB: not implemented"
	return nil
}

type MatchQueryOperator int

const (
	// Document must satisfy AT LEAST ONE of term searches.
	MatchQueryOperatorOr = 0
	// Document must satisfy ALL of term searches.
	MatchQueryOperatorAnd = 1
)

type MatchQuery struct {
	match     string
	field     string
	analyzer  *analysis.Analyzer
	boost     *boost
	prefix    int
	fuzziness int
	operator  MatchQueryOperator
}

// NewMatchQuery creates a Query for matching text.
// An Analyzer is chosen based on the field.
// Input text is analyzed using this analyzer.
// Token terms resulting from this analysis are
// used to perform term searches.  Result documents
// must satisfy at least one of these term searches.
func NewMatchQuery(match string) *MatchQuery { _ = "STUB: not implemented"; return nil }

// Match returns the term being queried
func (q *MatchQuery) Match() string { _ = "STUB: not implemented"; return "" }

func (q *MatchQuery) SetBoost(b float64) *MatchQuery { _ = "STUB: not implemented"; return nil }

func (q *MatchQuery) Boost() float64 { _ = "STUB: not implemented"; return 0 }

func (q *MatchQuery) SetField(f string) *MatchQuery { _ = "STUB: not implemented"; return nil }

func (q *MatchQuery) Field() string { _ = "STUB: not implemented"; return "" }

func (q *MatchQuery) SetFuzziness(f int) *MatchQuery { _ = "STUB: not implemented"; return nil }

func (q *MatchQuery) Fuzziness() int { _ = "STUB: not implemented"; return 0 }

func (q *MatchQuery) SetPrefix(p int) *MatchQuery { _ = "STUB: not implemented"; return nil }

func (q *MatchQuery) Prefix() int { _ = "STUB: not implemented"; return 0 }

func (q *MatchQuery) Analyzer() *analysis.Analyzer { _ = "STUB: not implemented"; return nil }

func (q *MatchQuery) SetAnalyzer(a *analysis.Analyzer) *MatchQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *MatchQuery) SetOperator(operator MatchQueryOperator) *MatchQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *MatchQuery) Operator() MatchQueryOperator {
	_ = "STUB: not implemented"
	return *new(MatchQueryOperator)
}

func (q *MatchQuery) Searcher(i search.Reader, options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

type MultiPhraseQuery struct {
	terms  [][]string
	field  string
	boost  *boost
	scorer search.Scorer
	slop   int
}

// NewMultiPhraseQuery creates a new Query for finding
// term phrases in the index.
// It is like PhraseQuery, but each position in the
// phrase may be satisfied by a list of terms
// as opposed to just one.
// At least one of the terms must exist in the correct
// order, at the correct index offsets, in the
// specified field. Queried field must have been indexed with
// IncludeTermVectors set to true.
func NewMultiPhraseQuery(terms [][]string) *MultiPhraseQuery { _ = "STUB: not implemented"; return nil }

// Terms returns the term phrases being queried
func (q *MultiPhraseQuery) Terms() [][]string { _ = "STUB: not implemented"; return nil }

func (q *MultiPhraseQuery) SetBoost(b float64) *MultiPhraseQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *MultiPhraseQuery) Boost() float64 { _ = "STUB: not implemented"; return 0 }

func (q *MultiPhraseQuery) SetField(f string) *MultiPhraseQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *MultiPhraseQuery) Field() string {
	_ = "STUB: not implemented"

	// Slop returns the acceptable distance between terms
	return ""
}

func (q *MultiPhraseQuery) Slop() int {
	_ = "STUB: not implemented"

	// SetSlop updates the sloppyness of the query
	// the phrase terms can be as "dist" terms away from each other
	return 0
}

func (q *MultiPhraseQuery) SetSlop(dist int) *MultiPhraseQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *MultiPhraseQuery) Searcher(i search.Reader, options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

func (q *MultiPhraseQuery) Validate() error { _ = "STUB: not implemented"; return nil }

type NumericRangeQuery struct {
	min          float64
	max          float64
	inclusiveMin bool
	inclusiveMax bool
	field        string
	boost        *boost
	scorer       search.Scorer
}

var MinNumeric = math.Inf(-1)
var MaxNumeric = math.Inf(1)

// NewNumericRangeQuery creates a new Query for ranges
// of numeric values.
// Either, but not both endpoints can be nil.
// The minimum value is inclusive.
// The maximum value is exclusive.
func NewNumericRangeQuery(min, max float64) *NumericRangeQuery {
	_ = "STUB: not implemented"
	return nil
}

// NewNumericRangeInclusiveQuery creates a new Query for ranges
// of numeric values.
// Either, but not both endpoints can be nil.
// Control endpoint inclusion with inclusiveMin, inclusiveMax.
func NewNumericRangeInclusiveQuery(min, max float64, minInclusive, maxInclusive bool) *NumericRangeQuery {
	_ = "STUB: not implemented"
	return nil
}

// Min returns the numeric range lower bound and if the lowerbound is included
func (q *NumericRangeQuery) Min() (float64, bool) { _ = "STUB: not implemented"; return 0, false }

// Max returns the numeric range upperbound and if the upperbound is included
func (q *NumericRangeQuery) Max() (float64, bool) { _ = "STUB: not implemented"; return 0, false }

func (q *NumericRangeQuery) SetBoost(b float64) *NumericRangeQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *NumericRangeQuery) Boost() float64 { _ = "STUB: not implemented"; return 0 }

func (q *NumericRangeQuery) SetField(f string) *NumericRangeQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *NumericRangeQuery) Field() string { _ = "STUB: not implemented"; return "" }

func (q *NumericRangeQuery) Searcher(i search.Reader, options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

func (q *NumericRangeQuery) Validate() error { _ = "STUB: not implemented"; return nil }

type PrefixQuery struct {
	prefix string
	field  string
	boost  *boost
	scorer search.Scorer
}

// NewPrefixQuery creates a new Query which finds
// documents containing terms that start with the
// specified prefix.
func NewPrefixQuery(prefix string) *PrefixQuery { _ = "STUB: not implemented"; return nil }

// Prefix return the prefix being queried
func (q *PrefixQuery) Prefix() string { _ = "STUB: not implemented"; return "" }

func (q *PrefixQuery) SetBoost(b float64) *PrefixQuery { _ = "STUB: not implemented"; return nil }

func (q *PrefixQuery) Boost() float64 { _ = "STUB: not implemented"; return 0 }

func (q *PrefixQuery) SetField(f string) *PrefixQuery { _ = "STUB: not implemented"; return nil }

func (q *PrefixQuery) Field() string { _ = "STUB: not implemented"; return "" }

func (q *PrefixQuery) Searcher(i search.Reader, options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

type RegexpQuery struct {
	regexp string
	field  string
	boost  *boost
	scorer search.Scorer
}

// NewRegexpQuery creates a new Query which finds
// documents containing terms that match the
// specified regular expression.
func NewRegexpQuery(regexp string) *RegexpQuery { _ = "STUB: not implemented"; return nil }

// Regexp returns the regular expression being queried
func (q *RegexpQuery) Regexp() string { _ = "STUB: not implemented"; return "" }

func (q *RegexpQuery) SetBoost(b float64) *RegexpQuery { _ = "STUB: not implemented"; return nil }

func (q *RegexpQuery) Boost() float64 { _ = "STUB: not implemented"; return 0 }

func (q *RegexpQuery) SetField(f string) *RegexpQuery { _ = "STUB: not implemented"; return nil }

func (q *RegexpQuery) Field() string { _ = "STUB: not implemented"; return "" }

func (q *RegexpQuery) Searcher(i search.Reader, options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

// require that pattern NOT be anchored to start and end of term.
// do not attempt to remove trailing $, its presence is not
// known to interfere with LiteralPrefix() the way ^ does
// and removing $ introduces possible ambiguities with escaped \$, \\$, etc

func (q *RegexpQuery) Validate() error {
	_ = "STUB: not implemented"
	// real validation delayed until searcher constructor
	return nil
}

type TermQuery struct {
	term   string
	field  string
	boost  *boost
	scorer search.Scorer
}

// NewTermQuery creates a new Query for finding an
// exact term match in the index.
func NewTermQuery(term string) *TermQuery { _ = "STUB: not implemented"; return nil }

func (q *TermQuery) SetBoost(b float64) *TermQuery { _ = "STUB: not implemented"; return nil }

func (q *TermQuery) Boost() float64 { _ = "STUB: not implemented"; return 0 }

func (q *TermQuery) SetField(f string) *TermQuery { _ = "STUB: not implemented"; return nil }

func (q *TermQuery) Field() string {
	_ = "STUB: not implemented"

	// Term returns the exact term being queried
	return ""
}

func (q *TermQuery) Term() string { _ = "STUB: not implemented"; return "" }

func (q *TermQuery) Searcher(i search.Reader, options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

type TermRangeQuery struct {
	min          string
	max          string
	inclusiveMin bool
	inclusiveMax bool
	field        string
	boost        *boost
	scorer       search.Scorer
}

// NewTermRangeQuery creates a new Query for ranges
// of text terms.
// Either, but not both endpoints can be "".
// The minimum value is inclusive.
// The maximum value is exclusive.
func NewTermRangeQuery(min, max string) *TermRangeQuery { _ = "STUB: not implemented"; return nil }

// NewTermRangeInclusiveQuery creates a new Query for ranges
// of text terms.
// Either, but not both endpoints can be "".
// Control endpoint inclusion with inclusiveMin, inclusiveMax.
func NewTermRangeInclusiveQuery(min, max string, minInclusive, maxInclusive bool) *TermRangeQuery {
	_ = "STUB: not implemented"
	return nil
}

func (q *TermRangeQuery) SetBoost(b float64) *TermRangeQuery { _ = "STUB: not implemented"; return nil }

func (q *TermRangeQuery) Boost() float64 { _ = "STUB: not implemented"; return 0 }

func (q *TermRangeQuery) SetField(f string) *TermRangeQuery { _ = "STUB: not implemented"; return nil }

func (q *TermRangeQuery) Field() string { _ = "STUB: not implemented"; return "" }

func (q *TermRangeQuery) Searcher(i search.Reader, options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

func (q *TermRangeQuery) Validate() error { _ = "STUB: not implemented"; return nil }

// Min returns the query lower bound and if the lower bound is included in query
func (q *TermRangeQuery) Min() (string, bool) { _ = "STUB: not implemented"; return "", false }

// Max returns the query upperbound and if the upper bound is included in the query
func (q *TermRangeQuery) Max() (string, bool) { _ = "STUB: not implemented"; return "", false }

type WildcardQuery struct {
	wildcard string
	field    string
	boost    *boost
	scorer   search.Scorer
}

// NewWildcardQuery creates a new Query which finds
// documents containing terms that match the
// specified wildcard.  In the wildcard pattern '*'
// will match any sequence of 0 or more characters,
// and '?' will match any single character.
func NewWildcardQuery(wildcard string) *WildcardQuery { _ = "STUB: not implemented"; return nil }

// Wildcard returns the wildcard being queried
func (q *WildcardQuery) Wildcard() string { _ = "STUB: not implemented"; return "" }

func (q *WildcardQuery) SetBoost(b float64) *WildcardQuery { _ = "STUB: not implemented"; return nil }

func (q *WildcardQuery) Boost() float64 { _ = "STUB: not implemented"; return 0 }

func (q *WildcardQuery) SetField(f string) *WildcardQuery { _ = "STUB: not implemented"; return nil }

func (q *WildcardQuery) Field() string { _ = "STUB: not implemented"; return "" }

var wildcardRegexpReplacer = strings.NewReplacer(
	// characters in the wildcard that must
	// be escaped in the regexp
	"+", `\+`,
	"(", `\(`,
	")", `\)`,
	"^", `\^`,
	"$", `\$`,
	".", `\.`,
	"{", `\{`,
	"}", `\}`,
	"[", `\[`,
	"]", `\]`,
	`|`, `\|`,
	`\`, `\\`,
	// wildcard characters
	"*", ".*",
	"?", ".")

func (q *WildcardQuery) Searcher(i search.Reader, options search.SearcherOptions) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

func (q *WildcardQuery) Validate() error {
	_ = "STUB: not implemented"
	// real validation delayed until searcher constructor
	return nil
}

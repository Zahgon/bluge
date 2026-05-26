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
	"github.com/blugelabs/bluge/search"
	"github.com/blugelabs/bluge/search/aggregations"
)

type SearchRequest interface {
	Collector() search.Collector
	Searcher(i search.Reader, config Config) (search.Searcher, error)
	AddAggregation(name string, aggregation search.Aggregation)
	Aggregations() search.Aggregations
}

type SearchOptions struct {
	ExplainScores    bool
	IncludeLocations bool
	Score            string // FIXME go away
}

type BaseSearch struct {
	query        Query
	options      SearchOptions
	aggregations search.Aggregations
}

func (b BaseSearch) Query() Query { _ = "STUB: not implemented"; return *new(Query) }

func (b BaseSearch) Options() SearchOptions { _ = "STUB: not implemented"; return *new(SearchOptions) }

func (b BaseSearch) Aggregations() search.Aggregations {
	_ = "STUB: not implemented"
	return *new(search.Aggregations)
}

func (b BaseSearch) Searcher(i search.Reader, config Config) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

// TopNSearch is used to search for a fixed number of matches which can be sorted by a custom sort order.
// It also allows for skipping a specified number of matches which can be used to enable pagination.
type TopNSearch struct {
	BaseSearch
	n        int
	from     int
	sort     search.SortOrder
	after    [][]byte
	reversed bool
}

// NewTopNSearch creates a search which will find the matches and return the first N when ordered by the
// specified sort order (default: score descending)
func NewTopNSearch(n int, q Query) *TopNSearch { _ = "STUB: not implemented"; return nil }

var standardAggs = search.Aggregations{
	"count":     aggregations.CountMatches(),
	"max_score": aggregations.MaxStartingAt(search.DocumentScore(), 0),
	"duration":  aggregations.Duration(),
}

// WithStandardAggregations adds the standard aggregations in the search query
// The standard aggregations are:
//   - count (total number of documents that matched the query)
//   - max_score (the highest score of all the matched documents)
//   - duration (time taken performing the search)
func (s *TopNSearch) WithStandardAggregations() *TopNSearch { _ = "STUB: not implemented"; return nil }

// Size returns the number of matches this search request will return
func (s *TopNSearch) Size() int {
	_ = "STUB: not implemented"

	// SetFrom sets the number of results to skip
	return 0
}

func (s *TopNSearch) SetFrom(from int) *TopNSearch { _ = "STUB: not implemented"; return nil }

// From returns the number of matches that will be skipped
func (s *TopNSearch) From() int {
	_ = "STUB: not implemented"

	// After can be used to specify a sort key, any match with a sort key less than this will be skipped
	return 0
}

func (s *TopNSearch) After(after [][]byte) *TopNSearch { _ = "STUB: not implemented"; return nil }

// Before can be used to specify a sort key, any match with a sort key greather than this will be skipped
func (s *TopNSearch) Before(before [][]byte) *TopNSearch { _ = "STUB: not implemented"; return nil }

// SortBy is a convenience method to specify search result sort order using a simple string slice.
// Strings in the slice are interpreted as the name of a field to sort ascending.
// The following special cases are handled.
//   - the prefix '-' will sort in descending order
//   - the special field '_score' can be used sort by score
func (s *TopNSearch) SortBy(order []string) *TopNSearch { _ = "STUB: not implemented"; return nil }

// SortByCustom sets a custom sort order used to sort the matches of the search
func (s *TopNSearch) SortByCustom(order search.SortOrder) *TopNSearch {
	_ = "STUB: not implemented"
	return nil

	// SortOrder returns the sort order of the current search
}

func (s *TopNSearch) SortOrder() search.SortOrder {
	_ = "STUB: not implemented"

	// ExplainScores enables the addition of scoring explanation to each match
	return *new(search.SortOrder)
}

func (s *TopNSearch) ExplainScores() *TopNSearch { _ = "STUB: not implemented"; return nil }

// IncludeLocations enables the addition of match location in the original field
func (s *TopNSearch) IncludeLocations() *TopNSearch { _ = "STUB: not implemented"; return nil }

func (s *TopNSearch) SetScore(mode string) *TopNSearch { _ = "STUB: not implemented"; return nil }

func (s *TopNSearch) Collector() search.Collector {
	_ = "STUB: not implemented"
	return *new(search.Collector)
}

// preserve original sort order in the request

func searchOptionsFromConfig(config Config, options SearchOptions) search.SearcherOptions {
	_ = "STUB: not implemented"
	return *new(search.SearcherOptions)
}

func (s *TopNSearch) AddAggregation(name string, aggregation search.Aggregation) {
	_ = "STUB: not implemented"
	return
}

type AllMatches struct {
	BaseSearch
}

func NewAllMatches(q Query) *AllMatches { _ = "STUB: not implemented"; return nil }

func (s *AllMatches) WithStandardAggregations() *AllMatches { _ = "STUB: not implemented"; return nil }

func (s *AllMatches) AddAggregation(name string, aggregation search.Aggregation) {
	_ = "STUB: not implemented"
	return
}

func (s *AllMatches) ExplainScores() *AllMatches { _ = "STUB: not implemented"; return nil }

func (s *AllMatches) IncludeLocations() *AllMatches { _ = "STUB: not implemented"; return nil }

func (s *AllMatches) Collector() search.Collector {
	_ = "STUB: not implemented"
	return *new(search.Collector)
}

func (s *TopNSearch) AllMatches(i search.Reader, config Config) (search.Searcher, error) {
	_ = "STUB: not implemented"
	return *new(search.Searcher), nil
}

// memNeededForSearch is a helper function that returns an estimate of RAM
// needed to execute a search request.
func memNeededForSearch(
	searcher search.Searcher,
	coll search.Collector) uint64 {
	_ = "STUB: not implemented"
	return 0
}

// overhead, size in bytes from collector

// pre-allocing DocumentMatchPool

// searcher overhead

// overhead from results, lowestMatchOutsideResults

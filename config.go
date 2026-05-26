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
	"log"

	"github.com/blugelabs/bluge/index"

	"github.com/blugelabs/bluge/search"

	"github.com/blugelabs/bluge/analysis"
)

type Config struct {
	indexConfig index.Config
	Logger      *log.Logger

	DefaultSearchField    string
	DefaultSearchAnalyzer *analysis.Analyzer
	DefaultSimilarity     search.Similarity
	PerFieldSimilarity    map[string]search.Similarity

	SearchStartFunc func(size uint64) error
	SearchEndFunc   func(size uint64)
}

// WithVirtualField allows you to describe a field that
// the index will behave as if all documents in this index were
// indexed with these field/terms, even though nothing is
// physically persisted about them in the index.
func (config Config) WithVirtualField(field Field) Config {
	_ = "STUB: not implemented"
	return *new(Config)
}

func (config Config) WithSegmentType(typ string) Config {
	_ = "STUB: not implemented"
	return *new(Config)
}

func (config Config) WithSegmentVersion(ver uint32) Config {
	_ = "STUB: not implemented"
	return *new(Config)
}

func (config Config) DisableOptimizeConjunction() Config {
	_ = "STUB: not implemented"
	return *new(Config)
}

func (config Config) DisableOptimizeConjunctionUnadorned() Config {
	_ = "STUB: not implemented"
	return *new(Config)
}

func (config Config) DisableOptimizeDisjunctionUnadorned() Config {
	_ = "STUB: not implemented"
	return *new(Config)
}

func (config Config) WithSearchStartFunc(f func(size uint64) error) Config {
	_ = "STUB: not implemented"
	return *new(Config)
}

func DefaultConfig(path string) Config { _ = "STUB: not implemented"; return *new(Config) }

func InMemoryOnlyConfig() Config { _ = "STUB: not implemented"; return *new(Config) }

func DefaultConfigWithDirectory(df func() index.Directory) Config {
	_ = "STUB: not implemented"
	return *new(Config)
}

func defaultConfig(indexConfig index.Config) Config { _ = "STUB: not implemented"; return *new(Config) }

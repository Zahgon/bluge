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

package searcher

import (
	"github.com/blugelabs/bluge/search"
)

type OrderedSearcherList []search.Searcher

// sort.Interface

func (otrl OrderedSearcherList) Len() int { _ = "STUB: not implemented"; return 0 }

func (otrl OrderedSearcherList) Less(i, j int) bool { _ = "STUB: not implemented"; return false }

func (otrl OrderedSearcherList) Swap(i, j int) { _ = "STUB: not implemented"; return }

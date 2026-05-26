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

package highlight

import (
	"github.com/blugelabs/bluge/search"
)

type TermLocation struct {
	Term  string
	Pos   int
	Start int
	End   int
}

func (tl *TermLocation) Overlaps(other *TermLocation) bool { _ = "STUB: not implemented"; return false }

type TermLocations []*TermLocation

func (t TermLocations) Len() int           { _ = "STUB: not implemented"; return 0 }
func (t TermLocations) Swap(i, j int)      { _ = "STUB: not implemented"; return }
func (t TermLocations) Less(i, j int) bool { _ = "STUB: not implemented"; return false }

func (t TermLocations) MergeOverlapping() { _ = "STUB: not implemented"; return }

// ok merge this with previous

func OrderTermLocations(tlm search.TermLocationMap) TermLocations {
	_ = "STUB: not implemented"
	return *new(TermLocations)
}

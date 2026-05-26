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

package hi

import (
	"github.com/blugelabs/bluge/analysis"
)

type HindiNormalizeFilter struct {
}

func NormalizeFilter() *HindiNormalizeFilter { _ = "STUB: not implemented"; return nil }

func (s *HindiNormalizeFilter) Filter(input analysis.TokenStream) analysis.TokenStream {
	_ = "STUB: not implemented"
	return *new(analysis.TokenStream)
}

func normalize(input []byte) []byte { _ = "STUB: not implemented"; return nil }

// dead n -> bindu

// candrabindu -> bindu

// nukta deletions

// zwj/zwnj -> delete

// virama -> delete

// chandra/short -> replace

// long -> short ind. vowels

// long -> short dep. vowels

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

package fr

import (
	"github.com/blugelabs/bluge/analysis"
)

type FrenchLightStemmerFilter struct {
}

func LightStemmerFilter() *FrenchLightStemmerFilter { _ = "STUB: not implemented"; return nil }

func (s *FrenchLightStemmerFilter) Filter(input analysis.TokenStream) analysis.TokenStream {
	_ = "STUB: not implemented"
	return *new(analysis.TokenStream)
}

func stem(input []rune) []rune { _ = "STUB: not implemented"; return nil }

// element [inputLen-1] = 'r' <-- unnecessary, already 'r'.

func norm(input []rune) []rune { _ = "STUB: not implemented"; return nil }

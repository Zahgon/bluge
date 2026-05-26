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

package ckb

import (
	"github.com/blugelabs/bluge/analysis"
)

type SoraniStemmerFilter struct {
}

func StemmerFilter() *SoraniStemmerFilter { _ = "STUB: not implemented"; return nil }

func (s *SoraniStemmerFilter) Filter(input analysis.TokenStream) analysis.TokenStream {
	_ = "STUB: not implemented"
	return *new(analysis.TokenStream)
}

// if not protected keyword, stem it

func stem(input []byte) []byte { _ = "STUB: not implemented"; return nil }

// postposition

// possessive pronoun

// indefinite singular ezafe

// indefinite singular

// indefinite singular

// definite singular

// definite singular

// definite plural

// definite plural

// indefinite plural ezafe

// indefinite plural ezafe

// indefinite plural

// indefinite plural

// demonstrative plural

// demonstrative plural

// demonstrative singular

// demonstrative singular

// absolute singular ezafe

func truncateRunes(input []byte, num int) []byte { _ = "STUB: not implemented"; return nil }

func buildTermFromRunes(runes []rune) []byte { _ = "STUB: not implemented"; return nil }

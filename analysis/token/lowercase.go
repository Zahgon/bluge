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

// Package lowercase implements a TokenFilter which converts
// tokens to lower case according to unicode rules.
package token

import (
	"github.com/blugelabs/bluge/analysis"
)

type LowerCaseFilter struct{}

func NewLowerCaseFilter() *LowerCaseFilter { _ = "STUB: not implemented"; return nil }

func (f *LowerCaseFilter) Filter(input analysis.TokenStream) analysis.TokenStream {
	_ = "STUB: not implemented"
	return *new(analysis.TokenStream)
}

// toLowerDeferredCopy will function exactly like
// bytes.ToLower() only it will reuse (overwrite)
// the original byte array when possible
// NOTE: because its possible that the lower-case
// form of a rune has a different utf-8 encoded
// length, in these cases a new byte array is allocated
func toLowerDeferredCopy(s []byte) []byte { _ = "STUB: not implemented"; return nil }

// If the rune is already lowercased, just move to the
// next rune.

// Handles the Unicode edge-case where the last
// rune in a word on the greek Σ needs to be converted
// differently.

// utf-8 encoded replacement is wider
// for now, punt and defer
// to bytes.ToLower() for the remainder
// only known to happen with chars
//   Rune Ⱥ(570) width 2 - Lower ⱥ(11365) width 3
//   Rune Ⱦ(574) width 2 - Lower ⱦ(11366) width 3

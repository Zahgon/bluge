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

package ar

import (
	"github.com/blugelabs/bluge/analysis"
)

// These were obtained from org.apache.lucene.analysis.ar.ArabicStemmer
var prefixes = [][]rune{
	[]rune("ال"),
	[]rune("وال"),
	[]rune("بال"),
	[]rune("كال"),
	[]rune("فال"),
	[]rune("لل"),
	[]rune("و"),
}
var suffixes = [][]rune{
	[]rune("ها"),
	[]rune("ان"),
	[]rune("ات"),
	[]rune("ون"),
	[]rune("ين"),
	[]rune("يه"),
	[]rune("ية"),
	[]rune("ه"),
	[]rune("ة"),
	[]rune("ي"),
}

type ArabicStemmerFilter struct{}

func StemmerFilter() *ArabicStemmerFilter { _ = "STUB: not implemented"; return nil }

func (s *ArabicStemmerFilter) Filter(input analysis.TokenStream) analysis.TokenStream {
	_ = "STUB: not implemented"
	return *new(analysis.TokenStream)
}

func canStemPrefix(input, prefix []rune) bool {
	_ = "STUB: not implemented"
	// Wa- prefix requires at least 3 characters.
	return false
}

// Other prefixes require only 2.

func canStemSuffix(input, suffix []rune) bool {
	_ = "STUB: not implemented"
	// All suffixes require at least 2 characters after stemming.
	return false
}

func stem(input []byte) []byte { _ = "STUB: not implemented"; return nil }

// Strip a single prefix.

// Strip off multiple suffixes, in their order in the suffixes array.

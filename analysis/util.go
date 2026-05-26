//  Copyright (c) 2014 Couchbase, Inc.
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

package analysis

func DeleteRune(in []rune, pos int) []rune { _ = "STUB: not implemented"; return nil }

func InsertRune(in []rune, pos int, r rune) []rune {
	_ = "STUB: not implemented"
	// create a new slice 1 rune larger
	return nil
}

// copy the characters before the insert pos

// set the inserted rune

// copy the characters after the insert pos

// BuildTermFromRunesOptimistic will build a term from the provided runes
// AND optimistically attempt to encode into the provided buffer
// if at any point it appears the buffer is too small, a new buffer is
// allocated and that is used instead
// this should be used in cases where frequently the new term is the same
// length or shorter than the original term (in number of bytes)
func BuildTermFromRunesOptimistic(buf []byte, runes []rune) []byte {
	_ = "STUB: not implemented"
	return nil
}

// alloc new buf

// copy work we've already done

func BuildTermFromRunes(runes []rune) []byte { _ = "STUB: not implemented"; return nil }

func TruncateRunes(input []byte, num int) []byte { _ = "STUB: not implemented"; return nil }

func RunesEndsWith(input []rune, suffix string) bool { _ = "STUB: not implemented"; return false }

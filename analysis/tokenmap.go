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

package analysis

type TokenMap map[string]bool

func NewTokenMap() TokenMap {
	_ = "STUB: not implemented"
	return *

	// LoadFile reads in a list of tokens from a text file,
	// one per line.
	// Comments are supported using `#` or `|`
	new(TokenMap)
}

func (t TokenMap) LoadFile(filename string) error { _ = "STUB: not implemented"; return nil }

// LoadBytes reads in a list of tokens from memory,
// one per line.
// Comments are supported using `#` or `|`
func (t TokenMap) LoadBytes(data []byte) { _ = "STUB: not implemented"; return }

// if the err was EOF we still need to process the last value

func (t TokenMap) LoadLine(line string) {
	_ = "STUB: not implemented"
	// find the start of a comment, if any
	return
}

func (t TokenMap) AddToken(token string) { _ = "STUB: not implemented"; return }

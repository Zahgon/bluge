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

package token

import (
	"github.com/blugelabs/bluge/analysis"
)

func (p *Parser) buildTokenFromTerm(buffer []rune) *analysis.Token {
	_ = "STUB: not implemented"
	return nil
}

// Parser accepts a symbol and passes it to the current state (representing a class).
// The state can accept it (and accumulate it). Otherwise, the parser creates a new state that
// starts with the pushed symbol.
//
// Parser accumulates a new resulting token every time it switches state.
// Use FlushTokens() to get the results after the last symbol was pushed.
type Parser struct {
	bufferLen int
	buffer    []rune
	current   State
	tokens    []*analysis.Token
	index     int
}

func NewParser(length, index int) *Parser { _ = "STUB: not implemented"; return nil }

func (p *Parser) Push(sym rune, peek *rune) { _ = "STUB: not implemented"; return }

// the start of parsing

// same state, just accumulate

// the old state is no more, thus convert the buffer

// let the new state begin

// Note. States have to have different starting symbols.
func (p *Parser) NewState(sym rune) State { _ = "STUB: not implemented"; return *new(State) }

func (p *Parser) FlushTokens() []*analysis.Token { _ = "STUB: not implemented"; return nil }

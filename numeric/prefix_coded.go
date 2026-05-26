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

package numeric

const ShiftStartInt64 byte = 0x20

// PrefixCoded is a byte array encoding of
// 64-bit numeric values shifted by 0-63 bits
type PrefixCoded []byte

func NewPrefixCodedInt64(in int64, shift uint) (PrefixCoded, error) {
	_ = "STUB: not implemented"
	return *new(PrefixCoded), nil
}

func NewPrefixCodedInt64Prealloc(in int64, shift uint, prealloc []byte) (
	rv PrefixCoded, preallocRest []byte, err error) {
	_ = "STUB: not implemented"
	return *new(PrefixCoded), nil, nil
}

// Store 7 bits per byte for compatibility
// with UTF-8 encoding of terms

func MustNewPrefixCodedInt64(in int64, shift uint) PrefixCoded {
	_ = "STUB: not implemented"
	return *new(PrefixCoded)
}

// Shift returns the number of bits shifted
// returns 0 if in uninitialized state
func (p PrefixCoded) Shift() (uint, error) { _ = "STUB: not implemented"; return 0, nil }

func (p PrefixCoded) Int64() (int64, error) { _ = "STUB: not implemented"; return 0, nil }

func ValidPrefixCodedTerm(p string) (valid bool, shift int) {
	_ = "STUB: not implemented"
	return false, 0
}

func ValidPrefixCodedTermBytes(p []byte) (valid bool, shift int) {
	_ = "STUB: not implemented"
	return false, 0
}

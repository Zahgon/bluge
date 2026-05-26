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

const defaultFragmentSize = 200

type SimpleFragmenter struct {
	fragmentSize int
}

func NewSimpleFragmenter() *SimpleFragmenter { _ = "STUB: not implemented"; return nil }

func NewSimpleFragmenterSized(fragmentSize int) *SimpleFragmenter {
	_ = "STUB: not implemented"
	return nil
}

func (s *SimpleFragmenter) Fragment(orig []byte, ot TermLocations) []*Fragment {
	_ = "STUB: not implemented"
	return nil
}

// start with this
// it should be the highest scoring fragment with this term first

// bail

// if we still have more characters available to us
// push back towards beginning
// without cross maxbegin

// bail if out of bounds, possibly due to token replacement
// e.g with a regexp replacement

// bail

// however, we'd rather have the tokens centered more in the frag
// lets try to do that as best we can, without affecting the score
// find the end of the last term in this fragment

// find the smaller of the two rooms to move

// bail

// bail

// set maxbegin to the end of the current term location
// so that next one won't back up to include it

// if there were no terms to highlight
// produce a single fragment from the beginning

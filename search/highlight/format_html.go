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

const defaultHTMLHighlightBefore = "<mark>"
const defaultHTMLHighlightAfter = "</mark>"

type HTMLFragmentFormatter struct {
	before string
	after  string
}

func NewHTMLFragmentFormatter() *HTMLFragmentFormatter { _ = "STUB: not implemented"; return nil }

func NewHTMLFragmentFormatterTags(before, after string) *HTMLFragmentFormatter {
	_ = "STUB: not implemented"
	return nil
}

func (a *HTMLFragmentFormatter) Format(f *Fragment, orderedTermLocations TermLocations) string {
	_ = "STUB: not implemented"
	return ""
}

// add the stuff before this location

// start the <mark> tag

// add the term itself

// end the <mark> tag

// update current

// add any remaining text after the last token

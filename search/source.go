//  Copyright (c) 2020 The Bluge Authors.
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

package search

import (
	"time"

	"github.com/blugelabs/bluge/numeric/geo"
)

type TextValueSource interface {
	Fields() []string
	Value(match *DocumentMatch) []byte
}

type TextValuesSource interface {
	Fields() []string
	Values(match *DocumentMatch) [][]byte
}

type NumericValueSource interface {
	Fields() []string
	Number(match *DocumentMatch) float64
}

type NumericValuesSource interface {
	Fields() []string
	Numbers(match *DocumentMatch) []float64
}

type DateValueSource interface {
	Fields() []string
	Date(match *DocumentMatch) time.Time
}

type DateValuesSource interface {
	Fields() []string
	Dates(match *DocumentMatch) []time.Time
}

type GeoPointValueSource interface {
	Fields() []string
	GeoPoint(match *DocumentMatch) *geo.Point
}

type GeoPointValuesSource interface {
	Fields() []string
	GeoPoints(match *DocumentMatch) []*geo.Point
}

type FieldSource string

func Field(field string) FieldSource { _ = "STUB: not implemented"; return *new(FieldSource) }

func (f FieldSource) Fields() []string { _ = "STUB: not implemented"; return nil }

func (f FieldSource) Value(match *DocumentMatch) []byte { _ = "STUB: not implemented"; return nil }

func (f FieldSource) Values(match *DocumentMatch) [][]byte { _ = "STUB: not implemented"; return nil }

func (f FieldSource) Number(match *DocumentMatch) float64 { _ = "STUB: not implemented"; return 0 }

func (f FieldSource) Numbers(match *DocumentMatch) []float64 { _ = "STUB: not implemented"; return nil }

func (f FieldSource) Date(match *DocumentMatch) time.Time {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

func (f FieldSource) Dates(match *DocumentMatch) []time.Time { _ = "STUB: not implemented"; return nil }

func (f FieldSource) GeoPoint(match *DocumentMatch) *geo.Point {
	_ = "STUB: not implemented"
	return nil
}

func (f FieldSource) GeoPoints(match *DocumentMatch) []*geo.Point {
	_ = "STUB: not implemented"
	return nil
}

type ScoreSource struct{}

func DocumentScore() *ScoreSource { _ = "STUB: not implemented"; return nil }

func (n *ScoreSource) Fields() []string { _ = "STUB: not implemented"; return nil }

func (n *ScoreSource) Value(d *DocumentMatch) []byte { _ = "STUB: not implemented"; return nil }

func (n *ScoreSource) Values(d *DocumentMatch) [][]byte { _ = "STUB: not implemented"; return nil }

func (n *ScoreSource) Number(d *DocumentMatch) float64 { _ = "STUB: not implemented"; return 0 }

func (n *ScoreSource) Numbers(d *DocumentMatch) []float64 { _ = "STUB: not implemented"; return nil }

type MissingTextValueSource struct {
	primary, replacement TextValueSource
}

func MissingTextValue(primary, replacement TextValueSource) *MissingTextValueSource {
	_ = "STUB: not implemented"
	return nil
}

func (f *MissingTextValueSource) Fields() []string { _ = "STUB: not implemented"; return nil }

func (f *MissingTextValueSource) Value(match *DocumentMatch) []byte {
	_ = "STUB: not implemented"
	return nil
}

type MissingNumericSource struct {
	primary, replacement NumericValuesSource
}

func MissingNumeric(primary, replacement NumericValuesSource) *MissingNumericSource {
	_ = "STUB: not implemented"
	return nil
}

func (f *MissingNumericSource) Fields() []string { _ = "STUB: not implemented"; return nil }

func (f *MissingNumericSource) Numbers(match *DocumentMatch) []float64 {
	_ = "STUB: not implemented"
	return nil
}

type MissingDateSource struct {
	primary, replacement DateValuesSource
}

func MissingDate(primary, replacement DateValuesSource) *MissingDateSource {
	_ = "STUB: not implemented"
	return nil
}

func (f *MissingDateSource) Fields() []string { _ = "STUB: not implemented"; return nil }

func (f *MissingDateSource) Numbers(match *DocumentMatch) []time.Time {
	_ = "STUB: not implemented"
	return nil
}

type MissingGeoPointSource struct {
	primary, replacement GeoPointValuesSource
}

func MissingGeoPoints(primary, replacement GeoPointValuesSource) *MissingGeoPointSource {
	_ = "STUB: not implemented"
	return nil
}

func (f *MissingGeoPointSource) Fields() []string { _ = "STUB: not implemented"; return nil }

func (f *MissingGeoPointSource) GeoPoints(match *DocumentMatch) []*geo.Point {
	_ = "STUB: not implemented"
	return nil
}

type FilteringTextSource struct {
	source TextValuesSource
	filter func([]byte) bool
}

func FilterText(source TextValuesSource, filter func([]byte) bool) *FilteringTextSource {
	_ = "STUB: not implemented"
	return nil
}

func (f *FilteringTextSource) Fields() []string { _ = "STUB: not implemented"; return nil }

func (f *FilteringTextSource) Values(match *DocumentMatch) [][]byte {
	_ = "STUB: not implemented"
	return nil
}

func firstTerm(sourceValues [][]byte) []byte { _ = "STUB: not implemented"; return nil }

func firstNumber(sourceValues []float64) float64 { _ = "STUB: not implemented"; return 0 }

func firstDate(sourceValues []time.Time) time.Time {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

func firstGeoPoint(sourceValues []*geo.Point) *geo.Point { _ = "STUB: not implemented"; return nil }

func RemoveNumericPaddedTerms(sourceValues [][]byte) [][]byte {
	_ = "STUB: not implemented"
	return nil
}

// if all terms we saw looked like valid numeric encoded terms
// AND there was at least one zero padded numeric term
// return only the zero padded numeric terms

// otherwise return all the terms

type PointDistanceSource struct {
	a, b GeoPointValueSource
	unit geo.DistanceUnit
}

func NewGeoPointDistanceSource(a, b GeoPointValueSource, unit geo.DistanceUnit) *PointDistanceSource {
	_ = "STUB: not implemented"
	return nil
}

func (p PointDistanceSource) Fields() []string { _ = "STUB: not implemented"; return nil }

func (p PointDistanceSource) Value(match *DocumentMatch) []byte {
	_ = "STUB: not implemented"
	return nil
}

func (p PointDistanceSource) Values(match *DocumentMatch) [][]byte {
	_ = "STUB: not implemented"
	return nil
}

func (p PointDistanceSource) Number(match *DocumentMatch) float64 {
	_ = "STUB: not implemented"
	return 0
}

// dist is returned in km, convert to desired unit

func (p PointDistanceSource) Numbers(match *DocumentMatch) []float64 {
	_ = "STUB: not implemented"
	return nil
}

type ConstantGeoPointSource geo.Point

func NewConstantGeoPointSource(p geo.Point) *ConstantGeoPointSource {
	_ = "STUB: not implemented"
	return nil
}

func (p *ConstantGeoPointSource) Fields() []string { _ = "STUB: not implemented"; return nil }

func (p *ConstantGeoPointSource) GeoPoint(_ *DocumentMatch) *geo.Point {
	_ = "STUB: not implemented"
	return nil
}

type ConstantTextValueSource []byte

func (c ConstantTextValueSource) Fields() []string { _ = "STUB: not implemented"; return nil }

func (c ConstantTextValueSource) Value(_ *DocumentMatch) []byte {
	_ = "STUB: not implemented"
	return nil
}

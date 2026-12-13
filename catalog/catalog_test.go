// SPDX-License-Identifier: MIT

package catalog_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

func layout(fields ...catalog.Field) catalog.LayoutData {
	return catalog.LayoutData{RecordType: "0200", Part: "1", PartPos: 256, Fields: fields}
}

func TestNewRejectsInvalidData(t *testing.T) {
	t.Parallel()
	tests := map[string]catalog.LayoutData{
		"overlap":                       layout(catalog.Field{Name: "A", Pos: 44, Len: 8}, catalog.Field{Name: "B", Pos: 51, Len: 4}),
		"overlap, reverse":              layout(catalog.Field{Name: "B", Pos: 51, Len: 4}, catalog.Field{Name: "A", Pos: 44, Len: 8}),
		"past 256":                      layout(catalog.Field{Name: "A", Pos: 250, Len: 8}),
		"position 0":                    layout(catalog.Field{Name: "A", Pos: 0, Len: 8}),
		"length 0":                      layout(catalog.Field{Name: "A", Pos: 10, Len: 0}),
		"negative decimals":             layout(catalog.Field{Name: "A", Pos: 10, Len: 4, Kind: catalog.Numeric, Decimals: -1}),
		"decimals as long as the field": layout(catalog.Field{Name: "A", Pos: 10, Len: 4, Kind: catalog.Numeric, Decimals: 4}),
		"decimals on a date":            layout(catalog.Field{Name: "A", Pos: 10, Len: 8, Kind: catalog.Date, Decimals: 1}),
		"decimals over length":          layout(catalog.Field{Name: "A", Pos: 10, Len: 4, Kind: catalog.Numeric, Decimals: 5}),
		"decimals on text":              layout(catalog.Field{Name: "A", Pos: 10, Len: 4, Decimals: 1}),
		"date of 6 bytes":               layout(catalog.Field{Name: "A", Pos: 10, Len: 6, Kind: catalog.Date}),
		"always negative on text":       layout(catalog.Field{Name: "A", Pos: 10, Len: 4, AlwaysNegative: true}),
		"always negative on a date":     layout(catalog.Field{Name: "A", Pos: 10, Len: 8, Kind: catalog.Date, AlwaysNegative: true}),
		"unknown kind":                  layout(catalog.Field{Name: "A", Pos: 10, Len: 4, Kind: catalog.Kind(99)}),
		"end overflows the int":         layout(catalog.Field{Name: "A", Pos: math.MaxInt - 3, Len: 8}),
		"position at the largest int":   layout(catalog.Field{Name: "A", Pos: math.MaxInt, Len: 1}),
		"length at the largest int":     layout(catalog.Field{Name: "A", Pos: 10, Len: math.MaxInt}),
		"part position at the largest":  {RecordType: "0200", Part: "1", PartPos: math.MaxInt},
		"empty record type":             {Part: "1", PartPos: 256},
		"short record type":             {RecordType: "020", Part: "1", PartPos: 256},
		"line of business 2":            {RecordType: "0200", LineOfBusiness: "05", Part: "1", PartPos: 256},
		"empty part":                    {RecordType: "0200", PartPos: 256},
		"part position 257":             {RecordType: "0200", Part: "1", PartPos: 257},
		"negative part position":        {RecordType: "0200", Part: "1", PartPos: -1},
		"discriminator at 0": {
			RecordType: "0200", Part: "1", PartPos: 256,
			Discriminators: []catalog.Discriminator{{Pos: 0, Values: []string{"X"}}},
		},
		"discriminator past 256": {
			RecordType: "0200", Part: "1", PartPos: 256,
			Discriminators: []catalog.Discriminator{{Pos: 256, Values: []string{"XY"}}},
		},
		"discriminator empty": {
			RecordType: "0200", Part: "1", PartPos: 256,
			Discriminators: []catalog.Discriminator{{Pos: 10}},
		},
	}
	for name, l := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{l}}); err == nil {
				t.Error("New accepted invalid data")
			}
		})
	}
}

func TestNewRejectsAGroupMixingPartsWithAndWithoutNumber(t *testing.T) {
	t.Parallel()
	numbered := catalog.LayoutData{RecordType: "0220", LineOfBusiness: "020", Part: "1", PartPos: 256}
	unnumbered := catalog.LayoutData{RecordType: "0220", LineOfBusiness: "020", Part: "2", PartPos: catalog.NoPartNumber}
	if _, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{numbered, unnumbered}}); err == nil {
		t.Error("New accepted a group with and without part numbers")
	}
	otherLine := unnumbered
	otherLine.LineOfBusiness = "030"
	if _, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{numbered, otherLine}}); err != nil {
		t.Errorf("New = %v for two lines of business, want no error", err)
	}
}

func TestNewRejectsInvalidLinesOfBusiness(t *testing.T) {
	t.Parallel()
	tests := map[string][]catalog.LineOfBusinessData{
		"code of 2 bytes":       {{Code: "08", Group: "080"}},
		"group of 2 bytes":      {{Code: "081", Group: "08"}},
		"the fallback as group": {{Code: "296", Group: catalog.Fallback}},
		"code given twice":      {{Code: "081", Group: "080"}, {Code: "081", Group: "170"}},
		"group of a group":      {{Code: "081", Group: "080"}, {Code: "080", Group: "190"}},
	}
	for name, lines := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := catalog.New(catalog.Data{LinesOfBusiness: lines}); err == nil {
				t.Error("New accepted invalid lines of business")
			}
		})
	}
}

func TestNewAcceptsLinesOfBusinessInTheShapeOfAnlage1(t *testing.T) {
	t.Parallel()
	// A line names itself as its group; the order of the entries does not matter.
	lines := []catalog.LineOfBusinessData{{Code: "081", Group: "080"}, {Code: "080", Group: "080"}, {Code: "201", NoLineRecords: true}}
	if _, err := catalog.New(catalog.Data{LinesOfBusiness: lines}); err != nil {
		t.Errorf("New = %v, want no error", err)
	}
}

// Errors say where (layout, field, table by number), never what: the strings of a
// catalog file are not ours to repeat.
func TestNewErrorsNameThePlaceNotTheContent(t *testing.T) {
	t.Parallel()
	const marker = "MARKER"
	broken := func(mutate func(*catalog.LayoutData)) catalog.Data {
		l := catalog.LayoutData{RecordType: "0200", Part: "1", PartPos: 256, Fields: []catalog.Field{
			{Name: marker, Pos: 10, Len: 5}, {Name: marker, Pos: 20, Len: 5},
		}}
		mutate(&l)
		return catalog.Data{Layouts: []catalog.LayoutData{l}, Tables: []catalog.TableData{{Name: marker}}}
	}
	tests := map[string]struct {
		d    catalog.Data
		want string
	}{
		"overlap":           {broken(func(l *catalog.LayoutData) { l.Fields[1].Pos = 12 }), "layout 0, field 1"},
		"missing table":     {broken(func(l *catalog.LayoutData) { l.Fields[1].Table = marker + "x" }), "layout 0, field 1"},
		"table twice":       {catalog.Data{Tables: []catalog.TableData{{Name: marker}, {Name: marker}}}, "table 1"},
		"identical layouts": {catalog.Data{Layouts: []catalog.LayoutData{layout(), layout()}}, "layouts 0 and 1"},
		"mixed lines of business": {catalog.Data{Layouts: []catalog.LayoutData{
			{RecordType: marker[:4], Part: "1", PartPos: 256},
			{RecordType: marker[:4], LineOfBusiness: "050", Part: "1", PartPos: 256},
		}}, "layout 1 has a line of business"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := catalog.New(tt.d)
			if err == nil {
				t.Fatal("New accepted it")
			}
			if strings.Contains(err.Error(), marker[:4]) || len(err.Error()) > 120 || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %q, want it short, with %q and without anything from the data", err, tt.want)
			}
		})
	}
}

func TestLayoutIsImmutableCopy(t *testing.T) {
	t.Parallel()
	fields := []catalog.Field{{Name: "A", Pos: 44, Len: 8}}
	d := catalog.Data{Layouts: []catalog.LayoutData{layout(fields...)}}
	c, err := catalog.New(d)
	if err != nil {
		t.Fatal(err)
	}
	d.Layouts[0].Fields[0].Pos = 1 // caller changes its data afterwards
	for l := range c.Layouts() {
		if f, ok := l.FieldAt(44); !ok || f.Name != "A" {
			t.Errorf("FieldAt(44) = %v, %v; catalog changed with the caller's data", f, ok)
		}
	}
}

func TestLayoutLookup(t *testing.T) {
	t.Parallel()
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{
		RecordType: "0210", LineOfBusiness: "050", Part: "1", PartPos: 256,
		Fields: []catalog.Field{{Name: "Make", Pos: 50, Len: 15}, {Name: "Plate", Pos: 114, Len: 12}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	l := onlyLayout(t, c)
	if l.RecordType() != "0210" || l.LineOfBusiness() != "050" || l.Part() != "1" || l.PartPos() != 256 {
		t.Errorf("identity = %s %s %s %d", l.RecordType(), l.LineOfBusiness(), l.Part(), l.PartPos())
	}
	if f, err := l.Field("Plate"); err != nil || f.Pos != 114 || f.Len != 12 {
		t.Errorf("Field(Plate) = %v, %v", f, err)
	}
	if _, ok := l.FieldAt(115); ok {
		t.Error("FieldAt(115) found a field that does not start there")
	}
	n := 0
	for range l.Fields() {
		n++
	}
	if n != 2 {
		t.Errorf("Fields = %d, want 2", n)
	}
}

func onlyLayout(t *testing.T, c *catalog.Catalog) *catalog.Layout {
	t.Helper()
	var all []*catalog.Layout
	for l := range c.Layouts() {
		all = append(all, l)
	}
	if len(all) != 1 {
		t.Fatalf("layouts = %d, want 1", len(all))
	}
	return all[0]
}

func TestLayoutFieldByName(t *testing.T) {
	t.Parallel()
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{layout(
		catalog.Field{Name: "Once", Pos: 10, Len: 4},
		catalog.Field{Name: "Twice", Pos: 20, Len: 4},
		catalog.Field{Name: "Twice", Pos: 30, Len: 4}, // the GDV repeats technical names within a part
		catalog.Field{Pos: 40, Len: 4},
		catalog.Field{Pos: 50, Len: 4},
	)}})
	if err != nil {
		t.Fatalf("New rejected repeated and empty names: %v", err)
	}
	l := onlyLayout(t, c)
	for name, want := range map[string]error{"Once": nil, "Twice": catalog.ErrAmbiguous, "Nope": catalog.ErrNoField, "": catalog.ErrNoField} {
		if _, err := l.Field(name); !errors.Is(err, want) || (want == nil && err != nil) {
			t.Errorf("Field(%q) error = %v, want %v", name, err, want)
		}
	}
	if f, ok := l.FieldAt(30); !ok || f.Name != "Twice" {
		t.Errorf("FieldAt(30) = %v, %v; positions stay unambiguous", f, ok)
	}
}

func TestNewRejectsIdenticalLayouts(t *testing.T) {
	t.Parallel()
	ab := []catalog.Discriminator{{Pos: 60, Values: []string{"AB"}}}
	cd := []catalog.Discriminator{{Pos: 60, Values: []string{"CD"}}}
	build := func(a, b []catalog.Discriminator) error {
		first, second := layout(), layout()
		first.Discriminators, second.Discriminators = a, b
		_, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{first, second}})
		return err
	}
	if build(ab, ab) == nil || build(nil, nil) == nil {
		t.Error("New accepted two layouts that no record can tell apart")
	}
	if err := build(ab, cd); err != nil {
		t.Errorf("New rejected layouts told apart by discriminators: %v", err)
	}
}

func TestChooseDoesNotFollowChangesToTheCallersDiscriminators(t *testing.T) {
	t.Parallel()
	discs := []catalog.Discriminator{{Pos: 60, Values: []string{"AB"}}}
	l := layout(catalog.Field{Name: "A", Pos: 70, Len: 4})
	l.Discriminators = discs
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{l}})
	if err != nil {
		t.Fatal(err)
	}
	discs[0].Values[0] = "ZZ"
	if got := c.Choose(catalog.Header{}, record("0200", "", map[int]string{60: "AB", 256: "1"})); got.Kind != catalog.Certain {
		t.Errorf("kind = %v; the catalog changed with the caller's discriminators", got.Kind)
	}
}

func TestNewAcceptsFieldsAtTheEdgesOfTheRecord(t *testing.T) {
	t.Parallel()
	_, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{layout(
		catalog.Field{Name: "First", Pos: 1, Len: 1},
		catalog.Field{Name: "Number", Pos: 2, Len: 4, Kind: catalog.Numeric, Decimals: 3},
		catalog.Field{Name: "Whole", Pos: 10, Len: 4, Kind: catalog.Numeric},
		catalog.Field{Name: "Date", Pos: 20, Len: 8, Kind: catalog.Date},
		catalog.Field{Name: "Last", Pos: 249, Len: 8},
	)}})
	if err != nil {
		t.Errorf("New rejected fields that fill the record exactly: %v", err)
	}
}

func TestNewRejectsMixingNoLineOfBusinessWithLinesOfBusiness(t *testing.T) {
	t.Parallel()
	for _, lob := range []string{"050", catalog.Fallback} {
		_, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{
			{RecordType: "0200", Part: "1", PartPos: 256},
			{RecordType: "0200", LineOfBusiness: lob, Part: "2", PartPos: 256},
		}})
		if err == nil {
			t.Errorf("New accepted record type 0200 with and without lines of business (%s)", lob)
		}
	}
	_, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{
		{RecordType: "0200", Part: "1", PartPos: 256},
		{RecordType: "0210", LineOfBusiness: "050", Part: "1", PartPos: 256},
	}})
	if err != nil {
		t.Errorf("New rejected different record types with and without lines of business: %v", err)
	}
}

func TestNewTellsLayoutsApartByPartPositionAndIgnoresDiscriminatorOrder(t *testing.T) {
	t.Parallel()
	a, b := catalog.Discriminator{Pos: 60, Values: []string{"AB"}}, catalog.Discriminator{Pos: 70, Values: []string{"X"}}
	build := func(first, second catalog.LayoutData) error {
		_, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{first, second}})
		return err
	}
	same := catalog.LayoutData{RecordType: "0220", LineOfBusiness: "030", Part: "1", PartPos: 49}
	elsewhere := same
	elsewhere.PartPos = 256
	if err := build(same, elsewhere); err != nil {
		t.Errorf("New rejected parts with the same number at different positions: %v", err)
	}
	ab, ba := same, same
	ab.Discriminators = []catalog.Discriminator{a, b}
	ba.Discriminators = []catalog.Discriminator{b, a}
	if build(ab, ba) == nil {
		t.Error("New accepted layouts that differ only in the order of their discriminators")
	}
}

// The error says which of the two layouts has the line of business or the part
// number, whichever order they come in.
func TestNewMixingErrorsSayWhichLayoutHasWhat(t *testing.T) {
	t.Parallel()
	numbered := catalog.LayoutData{RecordType: "0220", LineOfBusiness: "020", Part: "1", PartPos: 256}
	unnumbered := catalog.LayoutData{RecordType: "0220", LineOfBusiness: "020", Part: "2", PartPos: catalog.NoPartNumber}
	withLine := catalog.LayoutData{RecordType: "0300", LineOfBusiness: "020", Part: "1", PartPos: 256}
	withoutLine := catalog.LayoutData{RecordType: "0300", Part: "1", PartPos: 256}
	tests := map[string]struct {
		a, b catalog.LayoutData
		want string
	}{
		"number first":    {numbered, unnumbered, "layout 0 has a part number, layout 1 has none"},
		"no number first": {unnumbered, numbered, "layout 1 has a part number, layout 0 has none"},
		"line first":      {withLine, withoutLine, "layout 0 has a line of business, layout 1 has none"},
		"no line first":   {withoutLine, withLine, "layout 1 has a line of business, layout 0 has none"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{tt.a, tt.b}})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to say %q", err, tt.want)
			}
		})
	}
}

// A group may have a part number in one version and none in another (0210.140
// has none in 1.4 and one from 1.5); within a version it may not.
func TestNewChecksTheMixOfNumberedAndUnnumberedPartsPerVersion(t *testing.T) {
	t.Parallel()
	part := func(version string, pos int) catalog.LayoutData {
		return catalog.LayoutData{RecordType: "0210", LineOfBusiness: "140", Part: "1", Version: version, PartPos: pos}
	}
	if _, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{part("1.4", catalog.NoPartNumber), part("1.5", 256)}}); err != nil {
		t.Errorf("versions that differ in the number: %v", err)
	}
	if _, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{part("1.5", catalog.NoPartNumber), part("1.5", 256)}}); err == nil {
		t.Error("one version with and without a number was accepted")
	}
}

func TestNewRejectsBadDiscriminatorValues(t *testing.T) {
	t.Parallel()
	with := func(d catalog.Discriminator) catalog.LayoutData {
		return catalog.LayoutData{RecordType: "0200", Part: "1", PartPos: 256, Discriminators: []catalog.Discriminator{d}}
	}
	tests := map[string]catalog.Discriminator{
		"no value":                      {Pos: 60},
		"empty value among others":      {Pos: 60, Values: []string{"1", ""}},
		"values of unequal length":      {Pos: 60, Values: []string{"1", "23"}},
		"unequal length, longer first":  {Pos: 60, Values: []string{"23", "1"}},
		"values past 256":               {Pos: 256, Values: []string{"12", "34"}},
		"weak with two values":          {Pos: 250, Values: []string{"1", "3"}, Weak: true},
		"weak with two equal values":    {Pos: 250, Values: []string{"1", "1"}, Weak: true},
		"weak with no value":            {Pos: 250, Weak: true},
		"second value of unequal bytes": {Pos: 60, Values: []string{"AB", "CD", "E"}},
		"end overflows the int":         {Pos: math.MaxInt - 1, Values: []string{"ABC"}},
		"weak, end overflows the int":   {Pos: math.MaxInt, Values: []string{"AB"}, Weak: true},
	}
	for name, d := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{with(d)}}); err == nil {
				t.Error("New accepted the discriminator")
			}
		})
	}
	for name, d := range map[string]catalog.Discriminator{
		"several values":      {Pos: 60, Values: []string{"1", "3"}},
		"values at the edge":  {Pos: 255, Values: []string{"12", "34"}},
		"weak with one value": {Pos: 250, Values: []string{"3"}, Weak: true},
	} {
		if _, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{with(d)}}); err != nil {
			t.Errorf("%s: New = %v", name, err)
		}
	}
}

// The identity of a layout holds its values as a set: the order, and a value
// written twice, change nothing, and the values do not merge into one text.
func TestNewTellsLayoutsApartByTheSetOfDiscriminatorValues(t *testing.T) {
	t.Parallel()
	at := func(pos int, values ...string) catalog.LayoutData {
		l := layout()
		l.Discriminators = []catalog.Discriminator{{Pos: pos, Values: values}}
		return l
	}
	twoAt60 := func(first, second string) catalog.LayoutData {
		l := layout()
		l.Discriminators = []catalog.Discriminator{{Pos: 60, Values: []string{first}}, {Pos: 60, Values: []string{second}}}
		return l
	}
	build := func(a, b catalog.LayoutData) error {
		_, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{a, b}})
		return err
	}
	for name, pair := range map[string][2]catalog.LayoutData{
		"other order":                       {at(60, "1", "3"), at(60, "3", "1")},
		"value written twice":               {at(60, "1", "1", "3"), at(60, "1", "3")},
		"one value, twice":                  {at(60, "1", "1"), at(60, "1")},
		"same values, same at":              {at(60, "AB", "CD"), at(60, "CD", "AB")},
		"two conditions on 60, other order": {twoAt60("a", "b"), twoAt60("b", "a")},
	} {
		if build(pair[0], pair[1]) == nil {
			t.Errorf("%s: New accepted layouts that no record can tell apart", name)
		}
	}
	for name, pair := range map[string][2]catalog.LayoutData{
		"subset of the values":  {at(60, "1", "3"), at(60, "1")},
		"other value":           {at(60, "1", "3"), at(60, "1", "2")},
		"other position":        {at(60, "1", "3"), at(61, "1", "3")},
		"one text with a comma": {at(60, "ab,cd"), at(60, "ab", "cd")},
		"one text with a blank": {at(60, "ab cd"), at(60, "ab", "cd")},
		"one text with quotes":  {at(60, `ab" "cd`), at(60, "ab", "cd")},
		"two conditions on 60":  {at(60, "a", "b"), {RecordType: "0200", Part: "1", PartPos: 256, Discriminators: []catalog.Discriminator{{Pos: 60, Values: []string{"a"}}, {Pos: 60, Values: []string{"b"}}}}},
	} {
		if err := build(pair[0], pair[1]); err != nil {
			t.Errorf("%s: New = %v, want two layouts that differ", name, err)
		}
	}
}

func TestChooseDoesNotFollowChangesToTheCallersDiscriminatorValues(t *testing.T) {
	t.Parallel()
	values := []string{"1", "3"}
	l := layout(catalog.Field{Name: "A", Pos: 70, Len: 4})
	l.Discriminators = []catalog.Discriminator{{Pos: 60, Values: values}}
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{l}})
	if err != nil {
		t.Fatal(err)
	}
	values[1] = "9"
	if got := c.Choose(catalog.Header{}, record("0200", "", map[int]string{60: "3", 256: "1"})); got.Kind != catalog.Certain {
		t.Errorf("kind = %v; the catalog changed with the caller's values", got.Kind)
	}
}

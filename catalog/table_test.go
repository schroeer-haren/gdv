// SPDX-License-Identifier: MIT

package catalog_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

func withTable(f catalog.Field, tables ...catalog.TableData) catalog.Data {
	return catalog.Data{Layouts: []catalog.LayoutData{layout(f)}, Tables: tables}
}

var colors = catalog.TableData{Name: "colors", Entries: []catalog.Entry{{Key: "R", Text: "red"}, {Key: "B", Text: "blue"}}}

func TestTableKeepsTheOrderOfTheDescription(t *testing.T) {
	t.Parallel()
	c, err := catalog.New(catalog.Data{Tables: []catalog.TableData{colors}})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for k, text := range c.Table("colors") {
		got = append(got, k+"="+text)
	}
	if want := []string{"R=red", "B=blue"}; !slices.Equal(got, want) {
		t.Errorf("Table = %v, want %v", got, want)
	}
	for range c.Table("nope") {
		t.Error("an unknown table yielded an entry")
	}
}

func TestNewRejectsBadTables(t *testing.T) {
	t.Parallel()
	tests := map[string]catalog.Data{
		"reference to a missing table": withTable(catalog.Field{Name: "A", Pos: 10, Len: 1, Table: "colors"}),
		"table without a name":         {Tables: []catalog.TableData{{Entries: colors.Entries}}},
		"table twice":                  {Tables: []catalog.TableData{colors, colors}},
	}
	for name, d := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := catalog.New(d); err == nil {
				t.Error("New accepted it")
			}
		})
	}
}

func TestCatalogDoesNotFollowChangesToTheCallersTables(t *testing.T) {
	t.Parallel()
	entries := []catalog.Entry{{Key: "R", Text: "red"}}
	c, err := catalog.New(catalog.Data{Tables: []catalog.TableData{{Name: "colors", Entries: entries}}})
	if err != nil {
		t.Fatal(err)
	}
	entries[0].Text = "changed"
	for _, text := range c.Table("colors") {
		if text != "red" {
			t.Errorf("text = %q; the catalog changed with the caller's data", text)
		}
	}
}

// The official description has tables with a key twice (a country table, for
// instance). Table shows every entry; Meaning answers only if they all agree.
func TestTableWithAKeyTwice(t *testing.T) {
	t.Parallel()
	f := catalog.Field{Name: "A", Pos: 10, Len: 2, Table: "t"}
	entries := []catalog.Entry{
		{Key: "01", Text: "same"},
		{Key: "01", Text: "same"},
		{Key: "02", Text: "one"},
		{Key: "02", Text: "other"},
		{Key: "03", Text: "alone"},
		{Key: "04", Text: "x"},
		{Key: "04", Text: "y"},
		{Key: "04", Text: "y"}, // a conflict stays one
	}
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{layout(f)}, Tables: []catalog.TableData{{Name: "t", Entries: entries}}})
	if err != nil {
		t.Fatalf("New rejected a table with a key twice: %v", err)
	}
	var got []catalog.Entry
	for k, v := range c.Table("t") {
		got = append(got, catalog.Entry{Key: k, Text: v})
	}
	if !slices.Equal(got, entries) {
		t.Errorf("Table = %v, want all entries in order", got)
	}
	l := onlyLayout(t, c)
	for key, want := range map[string]string{"01": "same", "02": "", "03": "alone", "04": "", "05": ""} {
		if text, ok := l.Meaning(f, key); text != want || ok != (want != "") {
			t.Errorf("Meaning(%q) = %q, %v; want %q (conflicting texts have no meaning)", key, text, ok, want)
		}
	}
}

func TestLayoutMeaningOfAFieldOfAnotherLayoutIsFalse(t *testing.T) {
	t.Parallel()
	mine := catalog.Field{Name: "A", Pos: 10, Len: 1, Table: "colors"}
	foreign := catalog.Field{Name: "A", Pos: 11, Len: 1, Table: "colors"} // same table, not a field of the layout
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{layout(mine)}, Tables: []catalog.TableData{colors}})
	if err != nil {
		t.Fatal(err)
	}
	l := onlyLayout(t, c)
	if _, ok := l.Meaning(foreign, "R"); ok {
		t.Error("Meaning answered for a field the layout does not have")
	}
	if _, ok := l.Meaning(mine, "R"); !ok {
		t.Error("Meaning does not answer for the layout's own field")
	}
}

func TestSourcesDoNotAliasTheCallersSlice(t *testing.T) {
	t.Parallel()
	d := miniData()
	c := mustNewData(t, d)
	d.Sources[0].Name = "changed"
	if got := c.Sources()[0].Name; got != "mini.xml" {
		t.Errorf("source name = %q; the catalog changed with the caller's data", got)
	}
	c.Sources()[0].Name = "changed too"
	if got := c.Sources()[0].Name; got != "mini.xml" {
		t.Errorf("source name = %q; Sources hands out the catalog's own slice", got)
	}
}

func TestLayoutMeaning(t *testing.T) {
	t.Parallel()
	with := catalog.Field{Name: "A", Pos: 10, Len: 1, Table: "colors"}
	without := catalog.Field{Name: "B", Pos: 20, Len: 1}
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{layout(with, without)}, Tables: []catalog.TableData{colors}})
	if err != nil {
		t.Fatal(err)
	}
	l := onlyLayout(t, c)
	tests := []struct {
		f    catalog.Field
		key  string
		text string
		ok   bool
	}{
		{with, "R", "red", true},
		{with, "r", "", false}, // keys are compared exactly
		{with, "", "", false},
		{without, "R", "", false},
	}
	for _, tt := range tests {
		if text, ok := l.Meaning(tt.f, tt.key); text != tt.text || ok != tt.ok {
			t.Errorf("Meaning(%s, %q) = %q, %v; want %q, %v", tt.f.Name, tt.key, text, ok, tt.text, tt.ok)
		}
	}
}

func ExampleLayout_Meaning() {
	field := catalog.Field{Name: "Color", Pos: 44, Len: 1, Table: "colors"}
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{{RecordType: "0200", Part: "1", PartPos: 256, Fields: []catalog.Field{field}}},
		Tables:  []catalog.TableData{colors},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	for l := range c.Layouts() {
		text, ok := l.Meaning(field, "B")
		fmt.Println(text, ok)
		_, ok = l.Meaning(field, "X")
		fmt.Println(ok)
	}
	// Output:
	// blue true
	// false
}

func ExampleLayout_HasKey() {
	field := catalog.Field{Name: "Color", Pos: 44, Len: 1, Table: "colors"}
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{{RecordType: "0200", Part: "1", PartPos: 256, Fields: []catalog.Field{field}}},
		Tables:  []catalog.TableData{colors},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	for l := range c.Layouts() {
		fmt.Println(l.HasKey(field, "B"), l.HasKey(field, "X"))
	}
	// Output:
	// true false
}

// A field of 10 bytes with keys of one byte holds up to ten keys: the key lengths tell it from a
// field that holds one.
func ExampleLayout_KeyLengths() {
	field := catalog.Field{Name: "Perils", Pos: 68, Len: 10, Table: "colors"}
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{{RecordType: "0210", Part: "1", PartPos: 256, Fields: []catalog.Field{field}}},
		Tables:  []catalog.TableData{colors},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	for l := range c.Layouts() {
		shortest, longest := l.KeyLengths(field)
		fmt.Println(shortest, longest, field.Len/longest)
	}
	// Output:
	// 1 1 10
}

// Fields of two layouts may sit at the same position with other tables: a field of
// the neighbor is not a field of this layout, whatever its position says.
func TestLayoutMeaningOfAFieldAtTheSamePositionOfAnotherLayoutIsFalse(t *testing.T) {
	t.Parallel()
	mine := catalog.Field{Name: "A", Pos: 10, Len: 1, Table: "colors"}
	neighbor := catalog.Field{Name: "A", Pos: 10, Len: 1, Table: "shapes"}
	other := layout(neighbor)
	other.Part = "2"
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{layout(mine), other},
		Tables:  []catalog.TableData{colors, {Name: "shapes", Entries: []catalog.Entry{{Key: "R", Text: "round"}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var first *catalog.Layout
	for l := range c.Layouts() {
		first = l
		break
	}
	if text, ok := first.Meaning(neighbor, "R"); ok {
		t.Errorf("Meaning = %q for the neighbor's field", text)
	}
}

// The identity of a layout must not be ambiguous: discriminators whose values
// look like the printing of two others are still different.
func TestNewTellsLayoutsApartWhoseDiscriminatorsPrintAlike(t *testing.T) {
	t.Parallel()
	a, b := layout(), layout()
	a.Discriminators = []catalog.Discriminator{{Pos: 60, Values: []string{"a false} {70 b"}}}
	b.Discriminators = []catalog.Discriminator{{Pos: 60, Values: []string{"a"}}, {Pos: 70, Values: []string{"b"}}}
	if _, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{a, b}}); err != nil {
		t.Errorf("New = %v, want two layouts that differ", err)
	}
}

func TestLayoutHasKey(t *testing.T) {
	t.Parallel()
	with := catalog.Field{Name: "A", Pos: 10, Len: 1, Table: "colors"}
	twice := catalog.Field{Name: "T", Pos: 20, Len: 1, Table: "twice"}
	without := catalog.Field{Name: "B", Pos: 30, Len: 1}
	foreign := catalog.Field{Name: "A", Pos: 40, Len: 1, Table: "colors"}
	data := catalog.Data{
		Layouts: []catalog.LayoutData{layout(with, twice, without)},
		// "X" is listed twice with different texts: Meaning refuses it, but it is in the table
		Tables: []catalog.TableData{colors, {Name: "twice", Entries: []catalog.Entry{{Key: "X", Text: "one"}, {Key: "X", Text: "two"}, {Key: "Y", Text: "same"}, {Key: "Y", Text: "same"}}}},
	}
	c, err := catalog.New(data)
	if err != nil {
		t.Fatal(err)
	}
	l := onlyLayout(t, c)
	tests := []struct {
		name string
		f    catalog.Field
		key  string
		want bool
	}{
		{"listed", with, "R", true},
		{"not listed", with, "G", false},
		{"compared exactly", with, "r", false},
		{"the empty key is no key of a table without it", with, "", false},
		{"two texts for one key: listed", twice, "X", true},
		{"two equal entries: listed", twice, "Y", true},
		{"field without a table", without, "R", false},
		{"field of no layout", foreign, "R", false},
		{"field of this layout with a changed table", catalog.Field{Name: "A", Pos: 10, Len: 1, Table: "twice"}, "X", false},
	}
	for _, tt := range tests {
		if got := l.HasKey(tt.f, tt.key); got != tt.want {
			t.Errorf("%s: HasKey(%s, %q) = %v, want %v", tt.name, tt.f.Name, tt.key, got, tt.want)
		}
	}
	if _, ok := l.Meaning(twice, "X"); ok {
		t.Error("Meaning of a key with two texts is true: the row would prove nothing")
	}
}

// A field that holds several keys of one width ("10 x 1 Stelle") and a field of another kind
// of table differ by the lengths of the keys: KeyLengths gives the shortest and the longest.
func TestLayoutKeyLengths(t *testing.T) {
	t.Parallel()
	entries := func(keys ...string) []catalog.Entry {
		var out []catalog.Entry
		for _, k := range keys {
			out = append(out, catalog.Entry{Key: k, Text: "x"})
		}
		return out
	}
	tables := []catalog.TableData{
		{Name: "ones", Entries: entries("B", "E", "F")},
		{Name: "mixed", Entries: entries("1", "10", "11", "2")},
		{Name: "empty key", Entries: entries("", "07", "08")},
		{Name: "only the empty key", Entries: entries("")},
		{Name: "none"},
	}
	var fields []catalog.Field
	for i, td := range tables {
		fields = append(fields, catalog.Field{Name: td.Name, Pos: 10 + i*10, Len: 4, Table: td.Name})
	}
	without := catalog.Field{Name: "plain", Pos: 100, Len: 4}
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{layout(append(fields, without)...)}, Tables: tables})
	if err != nil {
		t.Fatal(err)
	}
	l := onlyLayout(t, c)
	tests := []struct {
		name              string
		f                 catalog.Field
		shortest, longest int
	}{
		{"keys of one width", fields[0], 1, 1},
		{"keys of two widths", fields[1], 1, 2},
		{"the empty key is no key", fields[2], 2, 2},
		{"a table of the empty key only", fields[3], 0, 0},
		{"a table without entries", fields[4], 0, 0},
		{"a field without a table", without, 0, 0},
		{"a field of no layout", catalog.Field{Name: "ones", Pos: 11, Len: 4, Table: "ones"}, 0, 0},
	}
	for _, tt := range tests {
		if shortest, longest := l.KeyLengths(tt.f); shortest != tt.shortest || longest != tt.longest {
			t.Errorf("%s: KeyLengths = %d, %d; want %d, %d", tt.name, shortest, longest, tt.shortest, tt.longest)
		}
	}
	var nilLayout *catalog.Layout
	if shortest, longest := nilLayout.KeyLengths(fields[0]); shortest != 0 || longest != 0 {
		t.Errorf("a nil layout has key lengths %d, %d", shortest, longest)
	}
}

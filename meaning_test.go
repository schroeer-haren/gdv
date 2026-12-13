// SPDX-License-Identifier: MIT

package gdv_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

func meaningCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{{
			RecordType: "0100", Part: "1", PartPos: 256,
			Fields: []catalog.Field{
				{Name: "Kind", Pos: 44, Len: 2, Table: "kinds"},
				{Name: "Code", Pos: 50, Len: 2, Kind: catalog.Numeric, Table: "kinds"},
				{Name: "Free", Pos: 60, Len: 5},
				{Name: "Wide", Pos: 70, Len: 3, Kind: catalog.Numeric, Table: "kinds"},
				{Name: "Twice", Pos: 80, Len: 2, Table: "twice"},
			},
		}},
		Tables: []catalog.TableData{
			{Name: "kinds", Entries: []catalog.Entry{{Key: "01", Text: "house"}, {Key: "02", Text: "boat"}, {Key: "00", Text: "zero"}, {Key: "", Text: "none"}, {Key: "1", Text: "one"}}},
			{Name: "twice", Entries: []catalog.Entry{{Key: "AA", Text: "first"}, {Key: "AA", Text: "second"}}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestValueMeaning(t *testing.T) {
	t.Parallel()
	c := meaningCatalog(t)
	tests := []struct {
		name  string
		at    map[int]string
		field string
		text  string
		ok    bool
	}{
		{"key in the table", map[int]string{44: "02"}, "Kind", "boat", true},
		{"numeric field", map[int]string{50: "01"}, "Code", "house", true},
		{"key not in the table", map[int]string{44: "99"}, "Kind", "", false},
		{"empty field is a key when the table has it", map[int]string{}, "Kind", "none", true},
		{"zeros are a key when the table has it", map[int]string{44: "00"}, "Kind", "zero", true},
		{"numeric with a leading blank reads as zero", map[int]string{50: " 1"}, "Code", "house", true},
		{"numeric of blanks is empty, not zeros", map[int]string{}, "Code", "none", true},
		{"numeric with a trailing blank is no key", map[int]string{50: "1 "}, "Code", "", false},
		{"text field trims blanks: \" 1\" is the key 1, not 01", map[int]string{44: " 1"}, "Kind", "one", true},
		{"numeric with blanks on both sides is no key", map[int]string{70: " 1 "}, "Wide", "", false},
		{"field without a table", map[int]string{60: "01"}, "Free", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			v, err := readOne(t, c, put("0100", mergeAt(tt.at, map[int]string{256: "1"}))).Field(tt.field)
			if err != nil {
				t.Fatal(err)
			}
			if text, ok := v.Meaning(); text != tt.text || ok != tt.ok {
				t.Errorf("Meaning = %q, %v; want %q, %v", text, ok, tt.text, tt.ok)
			}
		})
	}
}

func TestValueKeyListed(t *testing.T) {
	t.Parallel()
	c := meaningCatalog(t)
	tests := []struct {
		name  string
		at    map[int]string
		field string
		want  bool
	}{
		{"key in the table", map[int]string{44: "02"}, "Kind", true},
		{"key not in the table", map[int]string{44: "99"}, "Kind", false},
		{"empty field when the table has the empty key", map[int]string{}, "Kind", true},
		{"numeric with a leading blank reads as zero", map[int]string{50: " 1"}, "Code", true},
		{"numeric of blanks is the empty key", map[int]string{}, "Code", true},
		{"numeric with a trailing blank is no key", map[int]string{50: "1 "}, "Code", false},
		{"numeric key that is not listed", map[int]string{50: "77"}, "Code", false},
		{"field without a table", map[int]string{60: "01"}, "Free", false},
		{"a key with two texts is in the table, though Meaning refuses it", map[int]string{80: "AA"}, "Twice", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			v, err := readOne(t, c, put("0100", mergeAt(tt.at, map[int]string{256: "1"}))).Field(tt.field)
			if err != nil {
				t.Fatal(err)
			}
			if got := v.KeyListed(); got != tt.want {
				t.Errorf("KeyListed = %v, want %v", got, tt.want)
			}
		})
	}
	if (gdv.Value{}).KeyListed() {
		t.Error("the zero Value lists a key")
	}
	v, err := readOne(t, c, put("0100", map[int]string{80: "AA", 256: "1"})).Field("Twice")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := v.Meaning(); ok {
		t.Error("Meaning of a key with two texts is true: the row proves nothing")
	}
}

func mergeAt(a, b map[int]string) map[int]string {
	out := map[int]string{}
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}

func TestZeroValueMeaningIsSafe(t *testing.T) {
	t.Parallel()
	if text, ok := (gdv.Value{}).Meaning(); text != "" || ok {
		t.Errorf("Meaning of the zero Value = %q, %v", text, ok)
	}
}

// The text of a key comes from the value table of the catalog, which describes
// one release (2023 for the official one). Files of older releases may use a key
// for something else, so the text is a hint for display, not a fact about the
// contract.
func ExampleValue_Meaning() {
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{{
			RecordType: "0100", Part: "1", PartPos: 256,
			Fields: []catalog.Field{{Name: "Kind", Pos: 44, Len: 2, Table: "kinds"}},
		}},
		Tables: []catalog.TableData{{Name: "kinds", Entries: []catalog.Entry{{Key: "01", Text: "house"}}}},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	line := []byte(strings.Repeat(" ", catalog.RecordLen))
	copy(line, "0100")
	copy(line[43:], "01")
	line[255] = '1'
	for rec, err := range gdv.NewReader(strings.NewReader(string(line)), gdv.WithCatalog(orZero(c))).Records() {
		if err != nil {
			fmt.Println(err)
			return
		}
		v, err := rec.FieldAt(44)
		if err != nil {
			fmt.Println(err)
			return
		}
		text, ok := v.Meaning()
		fmt.Println(text, ok)
	}
	// Output: house true
}

func ExampleValue_KeyListed() {
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{{RecordType: "0100", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Color", Pos: 44, Len: 1, Table: "colors"}}}},
		Tables:  []catalog.TableData{{Name: "colors", Entries: []catalog.Entry{{Key: "R", Text: "red"}, {Key: "B", Text: "blue"}}}},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, color := range []string{"B", "X"} {
		for rec, err := range gdv.NewReader(strings.NewReader(put("0100", map[int]string{44: color, 256: "1"})), gdv.WithCatalog(orZero(c))).Records() {
			if err != nil {
				fmt.Println(err)
				return
			}
			v, _ := rec.Field("Color")
			fmt.Println(v.KeyListed())
		}
	}
	// Output:
	// true
	// false
}

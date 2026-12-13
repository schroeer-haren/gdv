// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"errors"
	"slices"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

func yesNo() []catalog.Entry {
	return []catalog.Entry{{Key: "0", Text: "nein"}, {Key: "1", Text: "ja"}}
}

func withEntries(name string, n int, e []catalog.Entry) Field {
	return Field{Name: name, Len: 1, Number: n, Entries: e}
}

func tableNames(d catalog.Data) []string {
	var out []string
	for _, t := range d.Tables {
		out = append(out, t.Name)
	}
	return out
}

func fieldTable(d catalog.Data, layout int, name string) string {
	for _, fl := range d.Layouts[layout].Fields {
		if fl.Name == name {
			return fl.Table
		}
	}
	return "<no field>"
}

func TestBuildAppendixTableIsNamedAfterItsNumber(t *testing.T) {
	d := Description{
		Appendix: []AppendixTable{{Number: 5, Entries: yesNo()}},
		Parts:    []Part{simplePart(Field{Name: "Art", Len: 1, Appendix: 5}, filler())},
	}
	data, err := buildPlain(d)
	if err != nil {
		t.Fatal(err)
	}
	if got := fieldTable(data, 0, "Art"); got != "anlage-5" {
		t.Errorf("table = %q, want anlage-5", got)
	}
	if len(data.Tables) != 1 || !slices.Equal(data.Tables[0].Entries, yesNo()) {
		t.Errorf("entries = %+v", data.Tables[0].Entries)
	}
}

func TestBuildInlineTableIsNamedAfterPageSubtypePartAndFieldNumber(t *testing.T) {
	p := partAt("0220", "010", "1", "2",
		special{pos: 20, length: 1, name: "Flag"},
		special{pos: 60, length: 1, name: "Wagnisart", remark: "1 = Kapital"})
	for i := range p.Fields {
		if p.Fields[i].Name == "Flag" {
			p.Fields[i].Number, p.Fields[i].Entries = 15, yesNo()
		}
	}
	s := &supplements{subtypes: newSupplements().subtypes[:1]} // S1 for life only
	data, err := build(Description{Parts: []Part{p}}, s)
	if err != nil {
		t.Fatal(err)
	}
	if got := fieldTable(data, 0, "Flag"); got != "0220.010.1/2/15" {
		t.Errorf("table = %q", got)
	}
}

func TestBuildInlineTableNameFallsBackToTheOrdinalOfTheField(t *testing.T) {
	data := buildOne(t, simplePart(f("A", 4), withEntries("Flag", 0, yesNo()), filler()))
	if got := fieldTable(data, 0, "Flag"); got != "0900/1/2" {
		t.Errorf("table = %q, want 0900/1/2", got)
	}
}

func TestBuildEqualInlineEntriesShareTheTableOfTheFirstOccurrence(t *testing.T) {
	d := Description{Parts: []Part{
		simplePart(withEntries("A", 1, yesNo()), withEntries("B", 2, yesNo()), filler()),
		{RecordType: "0901", Number: "1", Fields: []Field{withEntries("C", 7, yesNo()), filler()}},
	}}
	data, err := buildPlain(d)
	if err != nil {
		t.Fatal(err)
	}
	if got := tableNames(data); !slices.Equal(got, []string{"0900/1/1"}) {
		t.Fatalf("tables = %v, want one table 0900/1/1", got)
	}
	for _, c := range []struct {
		layout int
		field  string
	}{{0, "A"}, {0, "B"}, {1, "C"}} {
		if got := fieldTable(data, c.layout, c.field); got != "0900/1/1" {
			t.Errorf("table of %s = %q", c.field, got)
		}
	}
}

func TestBuildInlineTablesThatDifferStayApart(t *testing.T) {
	type entries = []catalog.Entry
	// Each pair differs, but some encoding would make them equal: the comment
	// names it.
	tests := []struct {
		name string
		a, b entries
	}{
		{"order", yesNo(), entries{{Key: "1", Text: "ja"}, {Key: "0", Text: "nein"}}},
		{"text", yesNo(), entries{{Key: "0", Text: "nein"}, {Key: "1", Text: "doch"}}},
		{"space, as with %v", entries{{Key: "a", Text: "b c"}}, entries{{Key: "a b", Text: "c"}}},
		{"colon between key and text", entries{{Key: "1", Text: "a1:b"}}, entries{{Key: "1:a1", Text: "b"}}},
		{"semicolon between entries", entries{{Key: "a", Text: "b;c:d"}}, entries{{Key: "a", Text: "b"}, {Key: "c", Text: "d"}}},
		{"comma and quote, as with a quoted list", entries{{Key: "a", Text: `b","c`}}, entries{{Key: `a","b`, Text: "c"}}},
		{"length of the text left out", entries{{Key: "a", Text: "1:bc"}}, entries{{Key: "a", Text: ""}, {Key: "b", Text: "c"}}},
		{"length of the key left out", entries{{Key: "1:x", Text: ""}}, entries{{Key: "", Text: "x"}, {Key: "", Text: ""}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := buildOne(t, simplePart(withEntries("A", 1, tt.a), withEntries("B", 2, tt.b), filler()))
			if len(data.Tables) != 2 {
				t.Errorf("tables = %v, want 2 distinct", tableNames(data))
			}
		})
	}
}

func TestBuildTablesDoNotShareEntriesWithTheDescription(t *testing.T) {
	d := Description{
		Appendix: []AppendixTable{{Number: 5, Entries: yesNo()}},
		Parts:    []Part{simplePart(Field{Name: "A", Len: 1, Appendix: 5}, withEntries("B", 2, yesNo()), filler())},
	}
	data, err := buildPlain(d)
	if err != nil {
		t.Fatal(err)
	}
	d.Appendix[0].Entries[0].Text = "geändert"
	d.Parts[0].Fields[1].Entries[0].Text = "geändert"
	for _, table := range data.Tables {
		if !slices.Equal(table.Entries, yesNo()) {
			t.Errorf("table %s = %+v, want it unchanged", table.Name, table.Entries)
		}
	}
}

func TestBuildNoTableForEmptyEntriesOrEmptyAppendixTable(t *testing.T) {
	d := Description{
		Appendix: []AppendixTable{{Number: 9}},
		Parts:    []Part{simplePart(Field{Name: "A", Len: 1, Appendix: 9}, Field{Name: "B", Len: 1, Entries: []catalog.Entry{}}, filler())},
	}
	data, err := buildPlain(d)
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Tables) != 0 || fieldTable(data, 0, "A") != "" || fieldTable(data, 0, "B") != "" {
		t.Errorf("tables = %v, A = %q, B = %q; want none", tableNames(data), fieldTable(data, 0, "A"), fieldTable(data, 0, "B"))
	}
}

func TestBuildTablesAppendixByNumberThenInlineInOrderOfAppearance(t *testing.T) {
	d := Description{
		Appendix: []AppendixTable{{Number: 12, Entries: yesNo()}, {Number: 3, Entries: yesNo()}},
		Parts:    []Part{simplePart(withEntries("A", 1, []catalog.Entry{{Key: "x", Text: "y"}}), filler())},
	}
	data, err := buildPlain(d)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := tableNames(data), []string{"anlage-3", "anlage-12", "0900/1/1"}; !slices.Equal(got, want) {
		t.Errorf("tables = %v, want %v", got, want)
	}
}

func TestBuildAppendixTableNumber1IsValid(t *testing.T) {
	d := Description{
		Appendix: []AppendixTable{{Number: 1, Entries: yesNo()}},
		Parts:    []Part{simplePart(Field{Name: "A", Len: 1, Appendix: 1}, filler())},
	}
	data, err := buildPlain(d)
	if err != nil || fieldTable(data, 0, "A") != "anlage-1" {
		t.Errorf("err = %v, table = %q", err, fieldTable(data, 0, "A"))
	}
}

func TestBuildTableErrors(t *testing.T) {
	tests := []struct {
		name string
		d    Description
	}{
		{"reference to a missing appendix table", Description{Parts: []Part{simplePart(Field{Name: "A", Len: 1, Appendix: 4}, filler())}}},
		{"appendix number given twice", Description{Appendix: []AppendixTable{{Number: 2}, {Number: 2}}}},
		{"appendix number below 1", Description{Appendix: []AppendixTable{{Number: 0, Entries: yesNo()}}}},
		{"appendix reference and inline entries on one field", Description{
			Appendix: []AppendixTable{{Number: 2, Entries: yesNo()}},
			Parts:    []Part{simplePart(Field{Name: "A", Len: 1, Appendix: 2, Entries: yesNo()}, filler())},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := buildPlain(tt.d); !errors.Is(err, ErrDescription) {
				t.Errorf("err = %v, want ErrDescription", err)
			}
		})
	}
}

func TestBuildTablesPassCatalogNew(t *testing.T) {
	d := Description{
		Appendix: []AppendixTable{{Number: 5, Entries: yesNo()}},
		Parts:    []Part{simplePart(Field{Name: "A", Len: 1, Appendix: 5}, withEntries("B", 2, yesNo()), filler())},
	}
	data, err := buildPlain(d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := catalog.New(data); err != nil {
		t.Errorf("catalog.New: %v", err)
	}
}

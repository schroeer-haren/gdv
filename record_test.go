// SPDX-License-Identifier: MIT

package gdv_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// put returns an invented record: blanks, the record type, and the given text at the 1-based positions.
func put(recordType string, at map[int]string) string {
	b := []byte(rec(recordType))
	for pos, s := range at {
		copy(b[pos-1:], s)
	}
	return string(b)
}

func miniCatalog(tb testing.TB) *catalog.Catalog {
	tb.Helper()
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{
		RecordType: "0100", Part: "1", PartPos: 256,
		Fields: []catalog.Field{
			{Name: "Name", Pos: 44, Len: 10},
			{Name: "Amount", Pos: 60, Len: 6, Kind: catalog.Numeric, Decimals: 2},
			{Name: "Day", Pos: 70, Len: 8, Kind: catalog.Date},
		},
	}}})
	if err != nil {
		tb.Fatal(err)
	}
	return c
}

func readOne(t *testing.T, c *catalog.Catalog, record string) *gdv.Record {
	t.Helper()
	got := collect(gdv.NewReader(strings.NewReader(record), gdv.WithCatalog(orZero(c))).Records())
	if len(got) != 1 || got[0].err != nil {
		t.Fatalf("results = %v", got)
	}
	return got[0].rec
}

func TestRecordLayoutAndPart(t *testing.T) {
	t.Parallel()
	c := miniCatalog(t)
	known := readOne(t, c, put("0100", map[int]string{256: "1"}))
	if known.Layout() == nil || known.Part() != "1" {
		t.Errorf("layout %v, part %q; want a layout and part 1", known.Layout(), known.Part())
	}
	other := readOne(t, c, put("0100", map[int]string{256: "7"}))
	if other.Layout() != nil || other.Part() != "" {
		t.Errorf("layout %v, part %q; want none", other.Layout(), other.Part())
	}
	noCatalog := readOne(t, nil, put("0100", map[int]string{256: "1"}))
	if noCatalog.Layout() != nil {
		t.Error("record read without a catalog has a layout")
	}
}

func TestFieldAtAndFieldGiveTheSameValue(t *testing.T) {
	t.Parallel()
	r := readOne(t, miniCatalog(t), put("0100", map[int]string{256: "1", 44: "Muster"}))
	byPos, err := r.FieldAt(44)
	if err != nil {
		t.Fatal(err)
	}
	byName, err := r.Field("Name")
	if err != nil {
		t.Fatal(err)
	}
	if byPos.Text() != "Muster" || byName.Text() != "Muster" {
		t.Errorf("FieldAt %q, Field %q; want Muster", byPos.Text(), byName.Text())
	}
}

func TestFieldErrors(t *testing.T) {
	t.Parallel()
	c := miniCatalog(t)
	known := readOne(t, c, put("0100", map[int]string{256: "1", 44: "secret"}))
	unknown := readOne(t, c, put("0100", map[int]string{256: "7", 44: "secret"}))

	_, errNoLayoutAt := unknown.FieldAt(44)
	_, errNoLayoutName := unknown.Field("Name")
	_, errNoFieldAt := known.FieldAt(45) // inside a field, not at its start
	_, errNoFieldName := known.Field("Nme")
	_, errEmptyName := known.Field("")
	for name, tc := range map[string]struct {
		err  error
		want error
	}{
		"FieldAt without layout": {errNoLayoutAt, gdv.ErrNoLayout},
		"Field without layout":   {errNoLayoutName, gdv.ErrNoLayout},
		"FieldAt no such field":  {errNoFieldAt, gdv.ErrNoField},
		"Field no such field":    {errNoFieldName, gdv.ErrNoField},
		"Field with empty name":  {errEmptyName, gdv.ErrNoField},
	} {
		if !errors.Is(tc.err, tc.want) {
			t.Errorf("%s: error = %v, want %v", name, tc.err, tc.want)
		}
		if errors.Is(tc.err, gdv.ErrNoLayout) == errors.Is(tc.err, gdv.ErrNoField) {
			t.Errorf("%s: ErrNoLayout and ErrNoField must differ: %v", name, tc.err)
		}
		if tc.err != nil && strings.Contains(tc.err.Error(), "secret") {
			t.Errorf("%s: error reveals content: %v", name, tc.err)
		}
	}
	if !strings.Contains(errNoFieldAt.Error(), "line 1") || !strings.Contains(errNoFieldAt.Error(), "0100") {
		t.Errorf("error %q should name line and record type", errNoFieldAt)
	}
	if strings.Contains(errNoLayoutAt.Error(), "0100") {
		t.Errorf("error %q names the record type although no layout knows it", errNoLayoutAt)
	}
}

func TestValueText(t *testing.T) {
	t.Parallel()
	c := miniCatalog(t)
	tests := []struct {
		name string
		at   string
		want string
	}{
		{"trims blanks on both sides", "  Muster  ", "Muster"},
		{"keeps inner blanks", "Max Muster", "Max Muster"},
		{"ISO-8859-1 umlauts become UTF-8", "M\xfcller\xdf\xe4", "Müllerßä"},
		{"all blanks", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := readOne(t, c, put("0100", map[int]string{256: "1", 44: tt.at}))
			v, err := r.FieldAt(44)
			if err != nil {
				t.Fatal(err)
			}
			if v.Text() != tt.want {
				t.Errorf("Text = %q, want %q", v.Text(), tt.want)
			}
		})
	}
}

func TestValueRawAndIsEmpty(t *testing.T) {
	t.Parallel()
	c := miniCatalog(t)
	tests := []struct {
		name  string
		field int
		text  string
		empty bool
	}{
		{"blank text", 44, "", true},
		{"text", 44, "x", false},
		{"blank number", 60, "", true},
		{"zero number", 60, "000000", true},
		{"number", 60, "000100", false},
		{"zero date", 70, "00000000", true},
		{"blank date", 70, "", true},
		{"date", 70, "01022024", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := readOne(t, c, put("0100", map[int]string{256: "1", tt.field: tt.text}))
			v, err := r.FieldAt(tt.field)
			if err != nil {
				t.Fatal(err)
			}
			if v.IsEmpty() != tt.empty {
				t.Errorf("IsEmpty = %v, want %v", v.IsEmpty(), tt.empty)
			}
			raw := v.Raw()
			if len(raw) == 0 || string(raw[:len(tt.text)]) != tt.text {
				t.Errorf("Raw = %q, want it to start with %q", raw, tt.text)
			}
			raw[0] = 'Z'
			if v.Raw()[0] == 'Z' {
				t.Error("Raw returned the value's own bytes, not a copy")
			}
		})
	}
}

func TestFieldByRepeatedNameIsAmbiguousButFieldAtWorks(t *testing.T) {
	t.Parallel()
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{
		RecordType: "0100", Part: "1", PartPos: 256,
		Fields: []catalog.Field{{Name: "Dup", Pos: 44, Len: 4}, {Name: "Dup", Pos: 50, Len: 4}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	r := readOne(t, c, put("0100", map[int]string{256: "1", 44: "aaaa", 50: "bbbb"}))
	if _, err := r.Field("Dup"); !errors.Is(err, gdv.ErrAmbiguous) {
		t.Errorf("Field(Dup) error = %v, want ErrAmbiguous", err)
	}
	if v, err := r.FieldAt(50); err != nil || v.Text() != "bbbb" {
		t.Errorf("FieldAt(50) = %q, %v", v.Text(), err)
	}
}

func TestValueTextReplacesControlCharactersButRawStaysLossless(t *testing.T) {
	t.Parallel()
	c := miniCatalog(t)
	tests := map[string]string{
		"a\x01b":      "a b", // C0
		"\x00abc\x1f": "abc",
		"a\x85b":      "a b", // C1
		"\x7fx\x9f":   "x",
		"\x9f":        "",
		"a\xa0b":      "a\u00a0b", // no-break space is a character, not a control
	}
	for in, want := range tests {
		v, err := readOne(t, c, put("0100", map[int]string{256: "1", 44: in})).FieldAt(44)
		if err != nil {
			t.Fatal(err)
		}
		if v.Text() != want {
			t.Errorf("Text of %q = %q, want %q", in, v.Text(), want)
		}
		if string(v.Raw()[:len(in)]) != in {
			t.Errorf("Raw of %q lost bytes: %q", in, v.Raw())
		}
	}
}

func TestZeroAndBlankAreDifferentFromNoValueForText(t *testing.T) {
	t.Parallel()
	c := miniCatalog(t)
	for _, in := range []string{"0", "00", "0000000000"} {
		v, err := readOne(t, c, put("0100", map[int]string{256: "1", 44: in})).FieldAt(44)
		if err != nil {
			t.Fatal(err)
		}
		if v.IsEmpty() || v.Text() != in {
			t.Errorf("text %q: IsEmpty %v, Text %q; zeros are a value in a text field", in, v.IsEmpty(), v.Text())
		}
	}
}

func TestZeroRecordIsSafe(t *testing.T) {
	t.Parallel()
	var r gdv.Record
	if r.RecordType() != "" || r.Part() != "" || r.Line() != 0 || r.Layout() != nil || len(r.Raw()) != 0 {
		t.Error("zero Record is not empty")
	}
	if _, err := r.FieldAt(44); !errors.Is(err, gdv.ErrNoLayout) {
		t.Errorf("FieldAt error = %v, want ErrNoLayout", err)
	}
	if _, err := r.Field("Name"); !errors.Is(err, gdv.ErrNoLayout) {
		t.Errorf("Field error = %v, want ErrNoLayout", err)
	}
}

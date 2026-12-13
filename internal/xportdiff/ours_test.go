// SPDX-License-Identifier: MIT

package xportdiff

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

const recordLen = 256

// rawLine puts a record together byte by byte from the positions of the description, never with the code under test.
func rawLine(recordType string, at map[int]string, number byte) string {
	b := []byte(strings.Repeat(" ", recordLen))
	copy(b, recordType)
	for pos, s := range at {
		copy(b[pos-1:], s)
	}
	if number != 0 {
		b[recordLen-1] = number
	}
	return string(b)
}

func toyCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{
		{RecordType: "0001", Part: "1", PartPos: recordLen, Fields: []catalog.Field{{Name: "Satzart", Pos: 1, Len: 4, Kind: catalog.Numeric}}},
		{RecordType: "9999", Part: "1", PartPos: catalog.NoPartNumber, Fields: []catalog.Field{{Name: "Anzahl", Pos: 5, Len: 10, Kind: catalog.Numeric}}},
		{RecordType: "0200", Part: "1", PartPos: recordLen, Fields: []catalog.Field{
			{Name: "Name", Pos: 14, Len: 8},
			{Name: "Leerstellen", Pos: 22, Len: 235, Filler: true},
		}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func read(t *testing.T, c *catalog.Catalog, lines ...string) []Package {
	t.Helper()
	text := ""
	if len(lines) > 0 {
		text = strings.Join(lines, "\n") + "\n"
	}
	pkgs, err := Packages(gdv.NewReader(strings.NewReader(text), gdv.WithCatalog(c)))
	if err != nil {
		t.Fatal(err)
	}
	return pkgs
}

func TestPackagesCutsAtTheHeaderAndAfterTheTrailer(t *testing.T) {
	head, tail := rawLine("0001", nil, '1'), rawLine("9999", nil, 0)
	data := rawLine("0200", map[int]string{14: "Smith"}, '1')
	head2, head3 := rawLine("0001", nil, '2'), rawLine("0001", nil, '3')
	for name, tc := range map[string]struct {
		lines []string
		sizes []int
	}{
		"one package":              {[]string{head, data, tail}, []int{3}},
		"two packages":             {[]string{head, data, tail, head, data, data, tail}, []int{3, 4}},
		"no trailer between":       {[]string{head, data, head, data}, []int{2, 2}},
		"header with parts 2, 3":   {[]string{head, head2, head3, data, tail, head, head2, head3, data, tail}, []int{5, 5}},
		"header parts, no header":  {[]string{head2, head3, data, tail}, []int{4}},
		"records before the first": {[]string{data, data, head, data, tail}, []int{2, 3}},
		"records after a trailer":  {[]string{head, tail, data, head, tail}, []int{2, 1, 2}},
		"empty file":               {nil, nil},
	} {
		pkgs := read(t, toyCatalog(t), tc.lines...)
		var got []int
		for _, p := range pkgs {
			got = append(got, len(p.Records))
			if len(p.Lines) != len(p.Records) {
				t.Errorf("%s: %d lines for %d records", name, len(p.Lines), len(p.Records))
			}
		}
		if len(got) != len(tc.sizes) {
			t.Errorf("%s: package sizes %v, want %v", name, got, tc.sizes)
			continue
		}
		for i := range got {
			if got[i] != tc.sizes[i] {
				t.Errorf("%s: package sizes %v, want %v", name, got, tc.sizes)
			}
		}
	}
}

func TestPackagesHashesTheFieldsOfTheLayoutAndTheWholeLine(t *testing.T) {
	line := rawLine("0200", map[int]string{14: "Smith   "}, '1')
	p := read(t, toyCatalog(t), line)[0].Records[0]
	if p.Type != "0200" || p.Part != "1" || p.NoLayout || p.Line != Hash([]byte(line)) {
		t.Fatalf("record: %+v", p)
	}
	if len(p.Fields) != 2 || p.Fields[0] != (Field{Pos: 14, Len: 8, Hash: Hash([]byte("Smith   "))}) ||
		!p.Fields[1].Filler || p.Fields[1].Hash != Hash([]byte(line[21:256])) {
		t.Errorf("fields: %+v", p.Fields)
	}
}

func TestPackagesHashesTheBlanksOfAShortRecord(t *testing.T) {
	short := rawLine("0200", map[int]string{14: "Smith"}, 0)[:100]
	r := read(t, toyCatalog(t), short)[0].Records[0]
	if r.Fields[0].Hash != Hash([]byte("Smith   ")) || r.Fields[1].Hash != Hash([]byte(strings.Repeat(" ", 235))) {
		t.Errorf("a record cut short reads as if blanks followed: %+v", r.Fields)
	}
}

func TestPackagesGivesARecordWithoutLayoutNoFieldsAndNoForeignBytes(t *testing.T) {
	odd := "Müller" + strings.Repeat(" ", 250)
	pkgs := read(t, toyCatalog(t), odd, rawLine("0123", nil, 0))
	a, b := pkgs[0].Records[0], pkgs[0].Records[1]
	if a.Type != "????" || !a.NoLayout || len(a.Fields) != 0 || a.Sparte != "???" && a.Sparte != "   " {
		t.Errorf("text line: %+v", a)
	}
	if b.Type != "0123" || !b.NoLayout {
		t.Errorf("unknown type: %+v", b)
	}
	for _, r := range pkgs[0].Records {
		if strings.Contains(r.Type+r.Sparte+r.Part, "ü") {
			t.Error("a byte of the file got into the key")
		}
	}
}

func TestPackagesTakesTheSparteOnlyFromDigitsAndBlanks(t *testing.T) {
	for in, want := range map[string]string{"030": "030", "   ": "   ", "0x0": "???", "ä  ": "???"} {
		l := rawLine("0200", nil, '1')
		l = l[:10] + in + l[13:]
		if got := read(t, toyCatalog(t), l)[0].Records[0].Sparte; got != want {
			t.Errorf("sparte of %q = %q, want %q", in, got, want)
		}
	}
}

func TestPackagesReturnsWhatItReadBeforeAnIOError(t *testing.T) {
	r := io.MultiReader(strings.NewReader(rawLine("0200", nil, '1')+"\n"), iotest.ErrReader(errors.New("boom")))
	pkgs, err := Packages(gdv.NewReader(r, gdv.WithCatalog(toyCatalog(t))))
	if err == nil || len(pkgs) != 1 || len(pkgs[0].Records) != 1 {
		t.Errorf("packages %d, error %v: want the record read and the error", len(pkgs), err)
	}
}

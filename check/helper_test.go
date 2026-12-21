// SPDX-License-Identifier: MIT

package check_test

import (
	"io"
	"iter"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/check"
	"github.com/schroeer-haren/gdv/portfolio"
)

// The records of these tests are put together byte by byte from the positions of
// the description (record type 1-4, line of business 11-13, part number 256),
// never produced by the code under test.

const (
	recordLen = 256
	policyPos = 14
)

// line is one record of 256 bytes: the type, the given texts at their 1-based
// positions, and the part number at byte 256 unless it is 0.
func line(recordType string, number byte, at map[int]string) string {
	b := []byte(strings.Repeat(" ", recordLen))
	copy(b, recordType)
	if recordType != "0001" && recordType != "9999" {
		copy(b[policyPos-1:], "POLICY1") // a record of a contract has a policy number
	}
	if recordType == "0200" {
		for pos, s := range valid() { // the fields of the toy layout, filled with what the rules accept
			copy(b[pos-1:], s)
		}
	}
	for pos, s := range at {
		copy(b[pos-1:], s)
	}
	if number != 0 {
		b[recordLen-1] = number
	}
	return string(b)
}

// file joins records with LF.
func file(lines ...string) string { return strings.Join(lines, "\n") + "\n" }

// header and trailer of a package; the trailer's count is at 5 to 14.
func header() string { return line("0001", '1', nil) }

func trailer(count string) string {
	if len(count) < 10 && strings.Trim(count, "0123456789") == "" {
		count = strings.Repeat("0", 10-len(count)) + count
	}
	return line("9999", 0, map[int]string{5: count})
}

// valid is what the fields of the toy layout 0200 part 1 hold when nothing is wrong with them.
func valid() map[int]string {
	return map[int]string{50: "00001234", 58: "+", 60: "01012024", 70: "A ", 72: "07", 80: "000100", 86: "-", 90: "00000000000000000001"}
}

// toyCatalog describes just what the tests need: 0001 and 9999 with the count,
// and 0200 part 1 with a number, a date, a key and an amount with its sign.
func toyCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	signs := catalog.TableData{Name: "signs", Entries: []catalog.Entry{{Key: "+", Text: "plus"}, {Key: "-", Text: "minus"}}}
	keys := catalog.TableData{Name: "keys", Entries: []catalog.Entry{{Key: "A", Text: "a"}, {Key: "B", Text: "b"}, {Key: "C", Text: "c1"}, {Key: "C", Text: "c2"}, {Key: "07", Text: "seven"}}}
	table := func(name string, keys ...string) catalog.TableData {
		var entries []catalog.Entry
		for _, k := range keys {
			entries = append(entries, catalog.Entry{Key: k, Text: "text"})
		}
		return catalog.TableData{Name: name, Entries: entries}
	}
	c, err := catalog.New(catalog.Data{
		Tables: []catalog.TableData{signs, keys, table("perils", "B", "E", "F", "G", "H"), table("diseases", "01", "02", "03"), table("branches", "1234", "1235"), table("empty"), table("blank", ""), table("noyes", "0", "1")},
		Layouts: []catalog.LayoutData{
			{RecordType: "0001", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Satzart", Pos: 1, Len: 4, Kind: catalog.Numeric}}},
			{RecordType: "9999", Part: "1", PartPos: catalog.NoPartNumber, Fields: []catalog.Field{{Name: "Anzahl", Pos: 5, Len: 10, Kind: catalog.Numeric}}},
			{RecordType: "0200", Part: "1", PartPos: 256, Fields: []catalog.Field{
				{Name: "Betrag", Pos: 50, Len: 8, Kind: catalog.Numeric, Decimals: 2},
				{Name: "Vorzeichen", Pos: 58, Len: 1, Table: "signs"},
				{Name: "Beginn", Pos: 60, Len: 8, Kind: catalog.Date},
				{Name: "Schlüssel", Pos: 70, Len: 2, Table: "keys"},
				{Name: "Zahlschlüssel", Pos: 72, Len: 2, Kind: catalog.Numeric, Table: "keys"},
				{Name: "Rückstand", Pos: 80, Len: 6, Kind: catalog.Numeric, Decimals: 2, AlwaysNegative: true},
				{Name: "Vorzeichen2", Pos: 86, Len: 1, Table: "signs"},
				{Name: "Riesig", Pos: 90, Len: 20, Kind: catalog.Numeric},
				{Name: "Leerstellen", Pos: 115, Len: 4, Kind: catalog.Numeric, Filler: true},
				{Name: "Gefahren", Pos: 120, Len: 10, Table: "perils"},
				{Name: "Erkrankungen", Pos: 130, Len: 6, Table: "diseases"},
				{Name: "Branche", Pos: 140, Len: 3, Table: "branches"},
				{Name: "Wagnisart", Pos: 150, Len: 6, Table: "branches"},
				{Name: "Leer", Pos: 160, Len: 4, Table: "empty"},
				{Name: "Nurleer", Pos: 170, Len: 4, Table: "blank"},
				{Name: "Janein", Pos: 180, Len: 1, Table: "noyes"},
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// packagesOf reads content with c and returns its packages.
func packagesOf(t *testing.T, c *catalog.Catalog, content string) []*portfolio.Package {
	t.Helper()
	var out []*portfolio.Package
	for p, err := range portfolio.Packages(gdv.NewReader(strings.NewReader(content), gdv.WithCatalog(orZero(c))).Records()) {
		if err != nil {
			t.Fatalf("reading the test file: %v", err)
		}
		out = append(out, p)
	}
	return out
}

// onePackage is packagesOf for a file that is exactly one package.
func onePackage(t *testing.T, c *catalog.Catalog, content string) *portfolio.Package {
	t.Helper()
	ps := packagesOf(t, c, content)
	if len(ps) != 1 {
		t.Fatalf("%d packages, want 1", len(ps))
	}
	return ps[0]
}

// rules lists the rules of the findings, in order.
func rules(fs []check.Finding) []check.Rule {
	out := make([]check.Rule, len(fs))
	for i := range fs {
		out[i] = fs[i].Rule
	}
	return out
}

// packagesIter reads r with c and yields its packages; a read error fails the test.
func packagesIter(t *testing.T, c *catalog.Catalog, r io.Reader) iter.Seq[*portfolio.Package] {
	t.Helper()
	return func(yield func(*portfolio.Package) bool) {
		for p, err := range portfolio.Packages(gdv.NewReader(r, gdv.WithCatalog(orZero(c))).Records()) {
			if err != nil {
				t.Errorf("reading: %v", err)
				return
			}
			if !yield(p) {
				return
			}
		}
	}
}

// lineCatalog has 0210 of the line 030 (parts 1 only) and nothing for the line 041.
func lineCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{
			{RecordType: "0001", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Satzart", Pos: 1, Len: 4, Kind: catalog.Numeric}}},
			{RecordType: "9999", Part: "1", PartPos: catalog.NoPartNumber, Fields: []catalog.Field{{Name: "Anzahl", Pos: 5, Len: 10, Kind: catalog.Numeric}}},
			{RecordType: "0210", LineOfBusiness: "030", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Eins", Pos: 50, Len: 4}}},
			{RecordType: "0210", LineOfBusiness: "030", Part: "2", PartPos: 256, Fields: []catalog.Field{{Name: "Zwei", Pos: 50, Len: 4}}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

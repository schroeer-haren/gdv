// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// releaseDates are the seven releases of the catalog file, newest first.
var releaseDates = []string{"2023-12-01", "2018-07-01", "2015-06-01", "2013-07-01", "2009-11-01", "2007-05-15", "2005-02-16"}

// compare reads the file back and checks every record against what was set: the layout is the one
// it was built from, and every field reads back as text, amount (with its sign) or date as it was
// set. Headers and trailers are not in the list and are skipped. It returns the number of fields compared.
func compare(t *testing.T, c *catalog.Catalog, file []byte, written []Written) int {
	t.Helper()
	var records []*gdv.Record
	for r, err := range gdv.NewReader(bytes.NewReader(file), gdv.WithCatalog(c)).Records() {
		if err != nil {
			t.Fatal(err)
		}
		switch r.RecordType() {
		case "0001", typeTrailer, typeStatementTrailer:
		default:
			records = append(records, r)
		}
	}
	if len(records) != len(written) {
		t.Fatalf("%d records read, want %d written", len(records), len(written))
	}
	fields := 0
	for i, w := range written {
		r := records[i]
		if r.Layout() != w.Layout || r.Choice().Kind != catalog.Certain {
			t.Fatalf("record %d of %s %s part %s reads back with another layout (kind %v)", i, w.Layout.RecordType(), w.Layout.LineOfBusiness(), w.Layout.Part(), r.Choice().Kind)
		}
		for j := range w.Sets {
			s := &w.Sets[j]
			v, err := r.FieldAt(s.Field.Pos)
			if err != nil {
				t.Fatalf("%s %s part %s at %d: %v", w.Layout.RecordType(), w.Layout.LineOfBusiness(), w.Layout.Part(), s.Field.Pos, err)
			}
			fields++
			if !sameValue(w.Layout, s, v) {
				t.Errorf("%s %s part %s version %s at %d (%d bytes, kind %v) does not read back as set",
					w.Layout.RecordType(), w.Layout.LineOfBusiness(), w.Layout.Part(), w.Layout.Version(), s.Field.Pos, s.Field.Len, s.Field.Kind)
			}
		}
	}
	return fields
}

// sameValue says whether a field reads back as it was set.
func sameValue(l *catalog.Layout, s *Set, v gdv.Value) bool {
	switch s.Field.Kind {
	case catalog.Numeric:
		n, err := readNumber(l, s.Field, v)
		return err == nil && n == s.Number.Unscaled()
	case catalog.Date:
		d, err := v.Date()
		return err == nil && d == s.Date
	case catalog.Alphanumeric:
	}
	return v.Text() == s.Text
}

// A package made from every layout of a release, with every field set (share 100) from the class
// table, the kind and the value tables, reads back through the Reader: each record finds its layout
// and every field gives back the text, the amount with its sign and the date it was set from. This
// is the completeness test of the plan: all 657 layouts of the seven releases and the 20 of the
// broker statements, in memory, nothing committed. The counts are measured on the catalog of the
// seven releases; a change is a change of the catalog.
func TestRealEveryLayoutOfEveryReleaseReadsBackWithEveryFieldSet(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	seen := map[*catalog.Layout]bool{}
	total := 0
	for _, date := range releaseDates {
		rel, err := g.release(date)
		if err != nil {
			t.Fatal(err)
		}
		fb := g.newFile("complete/"+date, 100, gdv.CRLF)
		fb.fill.Negative = true
		fb.beginPortfolio(rel, "90001")
		for _, l := range pick(rel.layouts, func(l *catalog.Layout) bool { return l.RecordType() != "0001" && l.RecordType() != typeTrailer }) {
			fb.record(l, Common{Insurer: "90001", Line: "010", Policy: "P1", Sequence: 1})
			seen[l] = true
		}
		file, err := fb.end()
		if err != nil {
			t.Fatal(err)
		}
		total += compare(t, g.Cat, file, fb.Written)
	}
	fb := g.newFile("complete/statements", 100, gdv.CRLF)
	fb.fill.Negative = true
	fb.beginStatement("90001")
	for _, l := range pick(g.statementLayouts(), func(l *catalog.Layout) bool {
		return l.RecordType() != typeStatementStart && l.RecordType() != typeStatementTrailer
	}) {
		fb.record(l, Common{Insurer: "90001"})
		seen[l] = true
	}
	file, err := fb.end()
	if err != nil {
		t.Fatal(err)
	}
	total += compare(t, g.Cat, file, fb.Written)
	t.Logf("%d layouts built, %d fields compared", len(seen), total)
	// 639 layouts of the portfolio records and 18 of the statements between their start and end
	// (the headers and trailers are made by the package itself and tested with the builder).
	if len(seen) != 657 || total != 28791 {
		t.Errorf("%d layouts and %d fields, want 657 and 28791: the catalog changed, look at why", len(seen), total)
	}
}

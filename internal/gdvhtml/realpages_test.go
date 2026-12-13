// SPDX-License-Identifier: MIT

package gdvhtml

import (
	"cmp"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
)

// The tests in this file read the official pages that ./dev.sh catalog keeps in
// the cache: invented fragments only show that the reader does what we
// assumed, not that the pages are built so. Every number below was measured
// before the reader existed, with throwaway scripts of their own (Python, a
// loose scan of the rows, not this reader), on the pages of release 2023.
// Nothing of the pages is copied into the repository.

// realPages returns the directory of the pages of release 2023. Without them
// the test is skipped, unless GDV_REQUIRE=1 (set by ./dev.sh check when the
// catalog is there) makes that a failure.
func realPages(t *testing.T) fs.FS {
	t.Helper()
	data := os.Getenv("GDV_DATA")
	if data == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			t.Fatal(err)
		}
		data = filepath.Join(home, ".cache", "gdv")
	}
	dir := filepath.Join(data, "source", "rel2023")
	if _, err := os.Stat(filepath.Join(dir, "samenue.html")); err != nil {
		if os.Getenv("GDV_REQUIRE") == "1" {
			t.Fatalf("the official pages are missing (./dev.sh catalog): %v", err)
		}
		t.Skipf("the official pages are missing (./dev.sh catalog): %v", err)
	}
	return os.DirFS(dir)
}

// readOnce reads the real pages once for all tests of the run.
var readOnce = sync.OnceValues(func() (gdvdesc.Description, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return gdvdesc.Description{}, err
	}
	data := cmp.Or(os.Getenv("GDV_DATA"), filepath.Join(home, ".cache", "gdv"))
	return Read(os.DirFS(filepath.Join(data, "source", "rel2023")))
})

// realDescription is the description read from the real pages.
func realDescription(t *testing.T) gdvdesc.Description {
	t.Helper()
	realPages(t) // skips or fails if they are missing
	d, err := readOnce()
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestRealPagesHaveTheMeasuredNumbers(t *testing.T) {
	d := realDescription(t)
	pages := map[string]bool{}
	var fields, placeholders, partNumbers, dates, inline, linked, decimals int
	tables := map[string]bool{}
	for i := range d.Parts {
		pages[d.Parts[i].Page] = true
		for _, f := range d.Parts[i].Fields {
			fields++
			switch {
			case f.Placeholder:
				placeholders++
			case f.Name == "Satznummer":
				partNumbers++
			}
			if f.Kind == catalog.Date {
				dates++
			}
			if f.Appendix != 0 {
				linked++
			}
			if len(f.Entries) > 0 {
				inline++
				tables[entriesText(f.Entries)] = true
			}
			if f.Decimals > 0 {
				decimals++
			}
		}
	}
	nonEmpty, entries := 0, 0
	for _, a := range d.Appendix {
		entries += len(a.Entries)
		if len(a.Entries) > 0 {
			nonEmpty++
		}
	}
	for _, c := range []struct {
		what      string
		got, want int
	}{
		{"record pages (index)", len(pages), 161},
		{"parts", len(d.Parts), 232},
		{"rows of fields", fields, 5623},
		{"fillers", placeholders, 223},
		{"fields without the fillers", fields - placeholders, 5400},
		{"fields named Satznummer", partNumbers, 214},
		{"date fields", dates, 398},
		{"fields with an inline value table", inline, 590},
		{"different inline value tables", len(tables), 144},
		{"fields that link an appendix", linked, 784},
		{"appendix pages", len(d.Appendix), 70},
		{"appendix pages with entries", nonEmpty, 60},
		{"appendix entries (an empty row of Anlage 132 has none)", entries, 6890},
		{"lines of business", len(d.Lines), 90},
		{"version slots of the header", len(d.Slots), 115},
		// 829 fields state decimals above 0 ("(3,2 Stellen)"), 13 more refer to such a field
		{"fields with decimals", decimals, 842},
	} {
		if c.got != c.want {
			t.Errorf("%s = %d, want %d", c.what, c.got, c.want)
		}
	}
	if len(d.Sources) != 1 || d.Sources[0].Date != "01.12.2023" {
		t.Errorf("sources = %+v", d.Sources)
	}
}

// entriesText makes a comparable key of the entries of a table.
func entriesText(entries []catalog.Entry) string {
	var s string
	for _, e := range entries {
		s += e.Key + "\x00" + e.Text + "\x01"
	}
	return s
}

// The rows below were read off the page of 0210.130 by hand.
func TestRealPageOfTheHouseholdRecordHasWhatWasReadByHand(t *testing.T) {
	d := realDescription(t)
	var p gdvdesc.Part
	for i := range d.Parts {
		if q := &d.Parts[i]; q.Page == "ds0210.130.htm" && q.Number == "1" {
			p = *q
		}
	}
	if p.RecordType != "0210" || p.Line != "130" || p.Version != "1.8" || p.Title != "Verbundene Hausrat" {
		t.Fatalf("part = %+v", p)
	}
	for _, w := range []struct {
		number   int
		name     string
		kind     catalog.Kind
		pos, len int
		appendix int
	}{
		{1, "Satzart", catalog.Numeric, 1, 4, 0},
		{3, "Bündelungskennzeichen", catalog.Alphanumeric, 10, 1, 0},
		{4, "Sparte", catalog.Numeric, 11, 3, 1},
		{5, "Versicherungsschein-Nummer", catalog.Alphanumeric, 14, 17, 0},
		{6, "Folgenummer", catalog.Numeric, 31, 2, 2},
		{9, "Beginn", catalog.Date, 44, 8, 0},
		{10, "Ausschluss", catalog.Date, 52, 8, 0},
	} {
		f := p.Fields[w.number-1]
		if f.Number != w.number || f.Name != w.name || f.Kind != w.kind || f.Pos != w.pos || f.Len != w.len || f.Appendix != w.appendix {
			t.Errorf("field %d = %+v, want %+v", w.number, f, w)
		}
	}
}

func TestRealPagesBuildACatalogThatNewAccepts(t *testing.T) {
	data, err := gdvdesc.Build(realDescription(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := catalog.New(data); err != nil {
		t.Fatal(err)
	}
	var fields, decimals int
	for _, l := range data.Layouts {
		for _, f := range l.Fields {
			fields++
			if f.Decimals > 0 {
				decimals++
			}
		}
	}
	// 232 parts; 5623 rows, plus 4 for the two collective amounts that become
	// three numbers each (S7); 204 tables: 60 of appendices, 144 inline.
	if len(data.Layouts) != 232 || fields != 5628 || len(data.Tables) != 204 {
		t.Errorf("layouts, fields, tables = %d, %d, %d, want 232, 5628, 204", len(data.Layouts), fields, len(data.Tables))
	}
	// 842 fields state decimals or refer to one that does (counted on the pages);
	// S8 gives 20 more fields 2 decimals (the four of group U are left without:
	// no page states theirs); the collective amount of 0221.051 is one of them
	// and becomes three (S7), which adds two: 864.
	if decimals != 864 {
		t.Errorf("fields with decimals = %d, want 864", decimals)
	}
	if !slices.ContainsFunc(data.Layouts, func(l catalog.LayoutData) bool {
		return l.RecordType == "0220" && l.LineOfBusiness == "020" && l.Part == "1"
	}) {
		t.Error("no layout 0220.020 part 1")
	}
}

// partOnPage returns a part of a page of the real pages.
func partOnPage(t *testing.T, d gdvdesc.Description, page, number string) gdvdesc.Part {
	t.Helper()
	for i := range d.Parts {
		if p := &d.Parts[i]; p.Page == page && p.Number == number {
			return *p
		}
	}
	t.Fatalf("no part %s on %s", number, page)
	return gdvdesc.Part{}
}

// fieldNamed returns the n-th field of the part with that name.
func fieldNamed(t *testing.T, p gdvdesc.Part, name string, n int) gdvdesc.Field {
	t.Helper()
	seen := 0
	for _, f := range p.Fields {
		if f.Name == name {
			seen++
			if seen == n {
				return f
			}
		}
	}
	t.Fatalf("no field %d named %s on %s part %s", n, name, p.Page, p.Number)
	return gdvdesc.Field{}
}

// What was read off the pages by hand: a group with nested
// markers and a table of signs (0420), a statement of places (0052), the
// health tariff page with one place (0220.020.3).
func TestRealPagesHaveWhatWasReadByHand(t *testing.T) {
	d := realDescription(t)
	p := partOnPage(t, d, "ds0420.htm", "1")
	if f := fieldNamed(t, p, "Steuerart", 1); f.Pos != 57 || f.Appendix != 62 {
		t.Errorf("0420 Steuerart = %+v, want position 57 and appendix 62", f)
	}
	if f := fieldNamed(t, p, "Vorzeichen", 2); f.Pos != 100 || !slices.Equal(f.Entries, []catalog.Entry{{Key: "-", Text: "Negativ"}, {Key: "+", Text: "Positiv"}}) {
		t.Errorf("0420 second Vorzeichen = %+v, want position 100 and the table of signs", f)
	}
	if f := fieldNamed(t, partOnPage(t, d, "ds0052.htm", "1"), "Anzahlungsbetrag", 1); f.Decimals != 2 || f.Len != 12 {
		t.Errorf("0052 Anzahlungsbetrag = %+v, want 2 decimals in 12 bytes", f)
	}
	// The pages state "(2,1 Stellen)" for both fields.
	for _, w := range []struct {
		page string
		pos  int
	}{{"ds0210.020.htm", 160}, {"ds0220.020.3.htm", 198}} {
		f := fieldNamed(t, partOnPage(t, d, w.page, "1"), "Prozentsatz Vorsorgezuschlag", 1)
		if f.Pos != w.pos || f.Len != 3 || f.Decimals != 1 {
			t.Errorf("%s Prozentsatz Vorsorgezuschlag = %+v, want 1 decimal in 3 bytes at %d", w.page, f, w.pos)
		}
	}
}

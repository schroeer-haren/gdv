// SPDX-License-Identifier: MIT

package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
	"github.com/schroeer-haren/gdv/internal/gdvhtml"
	"github.com/schroeer-haren/gdv/portfolio"
)

// The broker statements (release 2005): the pages of vmabrech/rel2005
// (11 record pages and 16 appendices) and the PDFs of the release. Every count
// below was measured with scripts of their own (Python on the pages and the PDF
// text) and is checked here with the row parser of real_release2015_test.go, which shares
// no code with the builder; the tests check counts and structure, never values. No file of
// the statements exists anywhere (none was found in any source), so the layouts are unverified against real files.

const (
	statementDate  = "2005-02-01"
	statementPages = "vmabrech/rel2005/samenue.html"
)

var (
	statementOnce sync.Once
	statementVal  official
	statementErr  error
)

// realStatement reads the pages of the statements once.
func realStatement(t *testing.T) *official {
	t.Helper()
	pages := filepath.Dir(cached(t, statementPages))
	statementOnce.Do(func() {
		o := official{pages: pages}
		if o.desc, statementErr = gdvhtml.ReadStatement(os.DirFS(pages)); statementErr != nil {
			return
		}
		if o.data, statementErr = gdvdesc.Build(o.desc); statementErr != nil {
			return
		}
		if o.catalog, statementErr = catalog.New(o.data); statementErr != nil {
			return
		}
		statementVal = o
	})
	if statementErr != nil {
		t.Fatal(statementErr)
	}
	return &statementVal
}

// pdfText is the text of a PDF of the cache, read with pdftotext; the test is skipped without it,
// and fails with GDV_REQUIRE=1.
func pdfText(t *testing.T, rel string) string {
	t.Helper()
	path := cached(t, rel)
	if _, err := exec.LookPath("pdftotext"); err != nil {
		if os.Getenv("GDV_REQUIRE") == "1" {
			t.Fatalf("pdftotext is missing (poppler) and GDV_REQUIRE=1: %v", err)
		}
		t.Skipf("pdftotext is missing (poppler): %v", err)
	}
	var out bytes.Buffer
	cmd := exec.Command("pdftotext", "-layout", path, "-")
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// statementHandbook is the text of the interface description of the package of the handbook.
func statementHandbook(t *testing.T) string {
	t.Helper()
	zr, err := zip.OpenReader(cached(t, "vmabrech/satzbeschreib2005.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = zr.Close() }()
	for _, f := range zr.File {
		if f.Name == "schnittstellenbeschreibungvuvmabrechnung2005.pdf" {
			if _, err := exec.LookPath("pdftotext"); err != nil {
				if os.Getenv("GDV_REQUIRE") == "1" {
					t.Fatalf("pdftotext is missing (poppler) and GDV_REQUIRE=1: %v", err)
				}
				t.Skipf("pdftotext is missing (poppler): %v", err)
			}
			return pdfToText(t, f)
		}
	}
	t.Fatal("the package holds no interface description")
	return ""
}

func TestRealStatementPagesHaveWhatWasMeasured(t *testing.T) {
	o := realStatement(t)
	rows := ownRows(t, o.pages)
	type part struct{ page, number string }
	parts := map[part][]ownRow{}
	pages := map[string]bool{}
	fillers := 0
	for _, r := range rows {
		parts[part{r.page, r.part}] = append(parts[part{r.page, r.part}], r)
		pages[r.page] = true
		if r.name == "Leerstellen" {
			fillers++
		}
	}
	// 11 record types in 20 parts and 501 rows, 21 of them named "Leerstellen"
	if len(rows) != 501 || len(parts) != 20 || len(pages) != 11 || fillers != 21 {
		t.Errorf("rows %d, parts %d, pages %d, fillers %d; want 501, 20, 11, 21", len(rows), len(parts), len(pages), fillers)
	}
	files, err := os.ReadDir(o.pages)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, f := range files {
		switch name := f.Name(); {
		case strings.HasPrefix(name, "ds3") && strings.HasSuffix(name, ".htm"):
			counts["record pages"]++
		case regexp.MustCompile(`^anl\d+\.htm$`).MatchString(name):
			counts["appendices"]++
		default:
			counts["menus"]++
		}
	}
	if want := map[string]int{"record pages": 11, "appendices": 16, "menus": 2}; !equalCounts(counts, want) {
		t.Errorf("files by kind = %v, want %v", counts, want)
	}
	// the rows named Satznummer: 14 parts have one at 256, 3500 and 3550 part 1 have two (66 and 256, both "konstant 1"),
	// and 3410, 3420, 3430 and 3999 have none
	byPositions := map[string]int{}
	for p, rs := range parts {
		var pos []string
		for _, r := range rs {
			if r.name != "Satznummer" {
				continue
			}
			pos = append(pos, strconv.Itoa(r.pos))
			if want := "konstant " + p.number; !strings.Contains(r.remark, want) {
				t.Errorf("%s part %s: the number at %d says %q, want it to contain %q", p.page, p.number, r.pos, r.remark, want)
			}
		}
		slices.Sort(pos)
		key := strings.Join(pos, "+")
		if key == "" {
			key = "none"
			if !slices.Contains([]string{"ds3410.htm", "ds3420.htm", "ds3430.htm", "ds3999.htm"}, p.page) {
				t.Errorf("%s part %s has no part number", p.page, p.number)
			}
		}
		byPositions[key]++
	}
	if want := map[string]int{"256": 14, "256+66": 2, "none": 4}; !equalCounts(byPositions, want) {
		t.Errorf("parts by the places of their part number = %v, want %v", byPositions, want)
	}
	// every statement page says version 1.0
	for page := range pages {
		if v := ownVersion(t, o.pages, page); v != "1.0" {
			t.Errorf("%s is version %s, want 1.0", page, v)
		}
	}
	// 3001 holds 12 version slots of three bytes at 144 to 179; the handbook and Anlage 64 name 3450
	slots := 0
	for _, r := range rows {
		if r.page == "ds3001.htm" && r.length == wire.VersionSlotLen && strings.Contains(r.remark, "Nummer der gelieferten Version") {
			if r.pos < 144 || r.pos > 177 || (r.pos-144)%3 != 0 {
				t.Errorf("the slot at %d is not on the grid 144 + 3k", r.pos)
			}
			slots++
		}
	}
	if slots != 12 {
		t.Errorf("%d version slots in 3001, want 12", slots)
	}
	if len(o.data.Layouts) != 20 {
		t.Errorf("%d layouts, want 20, none of 3450", len(o.data.Layouts))
	}
}

// Every row of the pages, parsed again by the row parser of the tests, is a field of the
// catalog: position, length, kind, name, filler and decimals (the 13 rows that the pages leave
// without decimals and that T2 sets are given), and the part numbers are where T1 puts them.
func TestRealStatementEveryRowIsAFieldOfTheCatalog(t *testing.T) {
	o := realStatement(t)
	rows := ownRows(t, o.pages)
	t2 := map[string]int{
		"ds3400.htm/1/20": 2, "ds3400.htm/1/26": 2, "ds3400.htm/2/17": 3,
		"ds3410.htm/1/21": 2, "ds3410.htm/1/24": 2, "ds3410.htm/1/27": 2, "ds3410.htm/1/30": 2,
		"ds3500.htm/1/15": 3, "ds3500.htm/1/27": 2, "ds3550.htm/1/27": 3,
		"ds3999.htm/1/4": 2, "ds3999.htm/1/6": 2, "ds3999.htm/1/10": 2,
	}
	seen := 0
	for i, r := range rows {
		l, ok := pageLayout(o.data.Layouts, r.page, r.part)
		if !ok {
			t.Fatalf("no layout for %s part %s", r.page, r.part)
		}
		fi := slices.IndexFunc(l.Fields, func(f catalog.Field) bool { return f.Pos == r.pos })
		if fi < 0 {
			t.Errorf("%s part %s row %d: no field at %d", r.page, r.part, r.nr, r.pos)
			continue
		}
		f := l.Fields[fi]
		filler := r.name == "Leerstellen" && strings.Contains(r.remark, "Leerstellen")
		date := r.kind == "N" && r.length == 8 && strings.Contains(r.remark, "TTMMJJJJ")
		wantKind := map[string]catalog.Kind{"AN": catalog.Alphanumeric, "N": catalog.Numeric}[r.kind]
		if date {
			wantKind = catalog.Date
		}
		if f.Len != r.length || f.Filler != filler || f.Kind != wantKind || (!filler && squashName(f.Name) != r.name) {
			t.Errorf("%s part %s row %d: length %d, filler %t, kind %v, name-equal %t; the catalog has %d, %t, %v", r.page, r.part, r.nr,
				r.length, filler, wantKind, squashName(f.Name) == r.name, f.Len, f.Filler, f.Kind)
			continue
		}
		if r.kind != "N" || date {
			continue
		}
		key := r.page + "/" + r.part + "/" + strconv.Itoa(r.nr)
		want := expectedDecimals(rows, i, nil)
		if n, ok := t2[key]; ok {
			want = n
			seen++
			if expectedDecimals(rows, i, nil) != 0 {
				t.Errorf("%s: the page states decimals, so T2 is no gap there", key)
			}
		}
		if want < 0 {
			t.Errorf("%s: a reference the row parser cannot follow", key)
		} else if f.Decimals != want {
			t.Errorf("%s: decimals %d, the page says %d", key, f.Decimals, want)
		}
	}
	if seen != len(t2) {
		t.Errorf("the row parser saw %d of the 13 T2 rows", seen)
	}
	// the part numbers: 256 in 16 parts (T1: the row at 66 of 3500/1 and 3550/1 is a weak copy), none in four
	for _, l := range o.data.Layouts {
		want := 256
		if slices.Contains([]string{"3410", "3420", "3430", "3999"}, l.RecordType) {
			want = catalog.NoPartNumber
		}
		if l.PartPos != want {
			t.Errorf("%s/%s: part number at %d, want %d", l.RecordType, l.Part, l.PartPos, want)
		}
		weak := l.Part == "1" && (l.RecordType == "3500" || l.RecordType == "3550")
		if got := len(l.Discriminators) == 1 && l.Discriminators[0].Weak && l.Discriminators[0].Pos == 66 && l.Discriminators[0].Values[0] == "1"; got != weak {
			t.Errorf("%s/%s: weak copy at 66 is %t, want %t (%+v)", l.RecordType, l.Part, got, weak, l.Discriminators)
		}
	}
}

// layoutOfType returns the first layout of a record type.
func layoutOfType(layouts []catalog.LayoutData, recordType string) catalog.LayoutData {
	for i := range layouts {
		if layouts[i].RecordType == recordType {
			return layouts[i]
		}
	}
	return catalog.LayoutData{}
}

// The appendices of the statements share their numbers with those of the portfolio, not always their
// contents: of the 16, 12 have a page in the portfolio of 2005 (the other two, 44 and 78, none),
// 8 of them state the same entries and 4 (3, 7, 60 and 68) others; against the tables of
// 2023, which a merge would keep, 8 of the 14 differ. Anlage 1 is a table like the others and
// equals the directory of the lines of 2005.
func TestRealStatementAppendicesSharetheirNumbersNotAlwaysTheirContents(t *testing.T) {
	o, o05, o23 := realStatement(t), realRelease2005(t), realOfficial(t)
	same, differ, none := map[string]int{}, map[string]int{}, map[string]int{}
	for _, a := range o.desc.Appendix {
		for name, d := range map[string]gdvdesc.Description{"2005": o05.desc, "2023": o23.desc} {
			i := slices.IndexFunc(d.Appendix, func(b gdvdesc.AppendixTable) bool { return b.Number == a.Number })
			switch {
			case i < 0:
				none[name]++
			case slices.Equal(d.Appendix[i].Entries, a.Entries):
				same[name]++
			default:
				differ[name]++
			}
		}
	}
	if len(o.desc.Appendix) != 16 || same["2005"] != 10 || differ["2005"] != 4 || none["2005"] != 2 {
		t.Errorf("of %d appendices, against 2005: %d same, %d differ, %d none; want 16: 10, 4, 2", len(o.desc.Appendix), same["2005"], differ["2005"], none["2005"])
	}
	if same["2023"] != 6 || differ["2023"] != 8 || none["2023"] != 2 {
		t.Errorf("against 2023: %d same, %d differ, %d none; want 6, 8, 2", same["2023"], differ["2023"], none["2023"])
	}
	if len(o.desc.Lines) != 0 {
		t.Errorf("%d lines: Anlage 1 of the statements must be a table, not the directory", len(o.desc.Lines))
	}
	var table []catalog.TableData
	for _, tb := range o.data.Tables {
		if tb.Name == "abrechnung-anlage-1" {
			table = append(table, tb)
		}
	}
	i := slices.IndexFunc(o05.desc.Appendix, func(b gdvdesc.AppendixTable) bool { return b.Number == 1 })
	if len(table) != 1 || len(table[0].Entries) != 41 || !slices.Equal(table[0].Entries, o05.desc.Appendix[i].Entries) {
		t.Errorf("abrechnung-anlage-1: %d tables, want the one with the 41 entries of Anlage 1 of 2005", len(table))
	}
	for _, tb := range o.data.Tables {
		if !strings.HasPrefix(tb.Name, "abrechnung-anlage-") && !regexp.MustCompile(`^3\d{3}/\d/\d+$`).MatchString(tb.Name) {
			t.Errorf("table %q is neither an appendix of the statements nor an inline table of one", tb.Name)
		}
	}
}

// T2: the pages of the statements state no decimals for 13 amounts; the pages of the portfolio of
// release 2005 state them for the same fields (or for the fields the page of the statement repeats),
// so each row has its evidence on a page: the same name, length and position in 0400, 0500 and 0550,
// the same names and length in 9999 of 2005 and of 2007, the same kind of field "Anteil in %" in 0200
// and 0500, and the amounts 1 of 3410 whose definition the amounts 2 and 3 repeat.
func TestRealStatementAmountsHaveTheDecimalsOfTheSameFieldsOfThePortfolioPages(t *testing.T) {
	squash := func(s string) string { return strings.NewReplacer(" ", "", "\u00a0", "").Replace(s) }
	rowAt := func(rows []ownRow, page, part string, pos int) (ownRow, bool) {
		i := slices.IndexFunc(rows, func(r ownRow) bool { return r.page == page && r.part == part && r.pos == pos })
		if i < 0 {
			return ownRow{}, false
		}
		return rows[i], true
	}
	st, p05, p07 := ownRows(t, realStatement(t).pages), ownRows(t, realRelease2005(t).pages), ownRows(t, realRelease2007(t).pages)
	type evidence struct {
		page, part string
		pos        int
		name       string // "" = the name is not compared
		length     int
		states     string // the statement of the decimals in the remark, spaces removed
	}
	check := func(what string, rows []ownRow, e evidence) {
		t.Helper()
		r, ok := rowAt(rows, e.page, e.part, e.pos)
		switch {
		case !ok:
			t.Errorf("%s: no row at %d of %s part %s", what, e.pos, e.page, e.part)
		case r.length != e.length || (e.name != "" && squash(r.name) != squash(e.name)):
			t.Errorf("%s: the row at %d of %s part %s has another name or length", what, e.pos, e.page, e.part)
		case !strings.Contains(squash(r.remark), e.states):
			t.Errorf("%s: the remark of the row at %d of %s part %s does not state %s", what, e.pos, e.page, e.part, e.states)
		}
	}
	for _, c := range []struct {
		page, part string
		pos        int
		rows       evidence
	}{
		{"ds3400.htm", "1", 110, evidence{"ds0400.htm", "1", 110, "Gesamtbeitrag Netto in Währungseinheiten", 11, "(9,2Stellen)"}},
		{"ds3400.htm", "1", 139, evidence{"ds0400.htm", "1", 139, "Gesamtbeitrag brutto in Währungseinheiten", 11, "(9,2Stellen)"}},
		{"ds3500.htm", "1", 154, evidence{"ds0500.htm", "1", 154, "Schadenbearbeitungskosten in Währungseinheiten", 13, "(11,2Stellen)"}},
		{"ds3400.htm", "2", 170, evidence{"ds0200.htm", "1", 99, "Anteil in %", 5, "(2,3Stellen)"}},
		{"ds3500.htm", "1", 97, evidence{"ds0500.htm", "1", 97, "Anteil in %", 5, "(2,3Stellen)"}},
		{"ds3550.htm", "1", 182, evidence{"ds0550.htm", "1", 182, "", 6, "(3,3Stellen)"}},
		{"ds3410.htm", "1", 117, evidence{"ds3410.htm", "1", 87, "Prov-Pflicht-Betrag 1 in Währungseinheiten", 11, "(9,2Stellen)"}},
		{"ds3410.htm", "1", 134, evidence{"ds3410.htm", "1", 104, "Teilsparten-Prov-Betrag 1 in Währungseinheiten", 11, "(9,2Stellen)"}},
		{"ds3410.htm", "1", 147, evidence{"ds3410.htm", "1", 87, "Prov-Pflicht-Betrag 1 in Währungseinheiten", 11, "(9,2Stellen)"}},
		{"ds3410.htm", "1", 164, evidence{"ds3410.htm", "1", 104, "Teilsparten-Prov-Betrag 1 in Währungseinheiten", 11, "(9,2Stellen)"}},
	} {
		// the row of the statement states nothing itself
		r, ok := rowAt(st, c.page, c.part, c.pos)
		if !ok || ownDecimals.MatchString(r.remark) {
			t.Errorf("%s part %s at %d: no row, or the row states decimals itself", c.page, c.part, c.pos)
			continue
		}
		rows := p05
		if c.page == "ds3410.htm" {
			rows = st
		}
		check(fmt.Sprintf("%s part %s at %d", c.page, c.part, c.pos), rows, c.rows)
	}
	// the three totals of 3999 (14 bytes): 9999 of 2005 and of 2007 has the same names with 14 bytes and (12,2 Stellen)
	for _, total := range []struct {
		pos  int
		name string
	}{{25, "Gesamtbeitrag-Brutto(Inkasso)"}, {40, "Gesamtprovisions-Betrag"}, {70, "Schadenbearbeitungskosten"}} {
		if r, ok := rowAt(st, "ds3999.htm", "1", total.pos); !ok || r.length != 14 || r.kind != "N" || ownDecimals.MatchString(r.remark) {
			t.Errorf("3999 at %d: no number of 14 bytes without a statement of decimals", total.pos)
		}
		for year, rows := range map[string][]ownRow{"2005": p05, "2007": p07} {
			i := slices.IndexFunc(rows, func(r ownRow) bool { return r.page == "ds9999.htm" && squash(r.name) == squash(total.name) })
			if i < 0 || rows[i].length != 14 || !strings.Contains(squash(rows[i].remark), "(12,2Stellen)") {
				t.Errorf("9999 of %s has no %q of 14 bytes that states (12,2 Stellen)", year, total.name)
			}
		}
	}
}

// T3: the handbook lists 3450 as a draft ("Entwurf") on six pages and no page of the HTML
// describes it; and the logical structure names the frame (3001 and 3999 once) and 3450 as an alternative to 3410.
func TestRealStatementHandbookNamesTheDraftOf3450(t *testing.T) {
	h := statementHandbook(t)
	if n := len(regexp.MustCompile(`Satzart:\s+3450\s*\n\s*Entwurf`).FindAllString(h, -1)); n != 6 {
		t.Errorf("%d pages of 3450 marked as a draft in the handbook, want 6", n)
	}
	o := realStatement(t)
	for _, f := range []string{"ds3450.htm"} {
		if _, err := os.Stat(filepath.Join(o.pages, f)); err == nil {
			t.Errorf("%s exists: the supplement T3 is no longer true", f)
		}
	}
	index, err := os.ReadFile(filepath.Join(o.pages, "samenue.html"))
	if err != nil || strings.Contains(string(index), "3450") {
		t.Errorf("the index lists 3450 (%v): the supplement T3 is no longer true", err)
	}
	structure := strings.Join(strings.Fields(pdfText(t, "vmabrech/logischestruktur2005.pdf")), " ")
	for _, want := range []string{"3001 Vorsatz 3001 1", "3999 Nachsatz 3999 1", "3450 Abrechnung Transport 3450 1", "3410 Teilsparte 3410 1"} {
		if !strings.Contains(structure, want) {
			t.Errorf("the logical structure does not say %q", want)
		}
	}
	if strings.Contains(structure, "3355") {
		t.Error("the logical structure names 3355 (it has a page, but is no part of the structure)")
	}
}

// The command writes the catalog with the statements.
func TestRealRunWritesTheCatalogWithTheStatements(t *testing.T) {
	st, o := realStatement(t), realOfficial(t)
	to := filepath.Join(t.TempDir(), "catalog.gdv")
	code, _, errOut := invoke(t, nil, "-to", to, "-html", o.pages, "-statement", st.pages)
	if code != 0 {
		t.Fatalf("exit status %d; stderr %s", code, errOut)
	}
	f, err := os.Open(to)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	c, err := catalog.Load(f)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(slices.Collect(c.Layouts())); n != 232+20 {
		t.Errorf("%d layouts, want 232 of 2023 and the 20 of the statements", n)
	}
	for _, ld := range st.data.Layouts {
		if ch := c.Choose(catalog.Header{}, generated(ld, true, true)); ch.Kind != catalog.Certain || ch.Layout.RecordType() != ld.RecordType || ch.Layout.Part() != ld.Part {
			t.Errorf("a record of %s/%s is %v with layout %v after the file was written and read", ld.RecordType, ld.Part, ch.Kind, ch.Layout)
		}
	}
}

// What the statements are not: each wrong input fails with exit status 1, names what is wrong, and
// leaves no file.
func TestRealRunRefusesStatementInputThatIsNoStatement(t *testing.T) {
	st, o := realStatement(t), realOfficial(t)
	dir := t.TempDir()
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"pages of the portfolio", []string{"-statement", o.pages}, "ds"},
		{"pages that are not there", []string{"-statement", filepath.Join(dir, "missing")}, "missing"},
	} {
		t.Run(c.name, func(t *testing.T) {
			to := filepath.Join(dir, "catalog.gdv")
			code, _, errOut := invoke(t, nil, append([]string{"-to", to, "-html", o.pages}, c.args...)...)
			if code != 1 || !strings.Contains(errOut, c.want) {
				t.Errorf("exit status %d, stderr %q; want 1 and %q", code, errOut, c.want)
			}
			if _, err := os.Stat(to); err == nil {
				t.Error("a catalog was written")
			}
		})
	}
	// the statement pages read as the portfolio's are refused in the other direction too
	to := filepath.Join(dir, "catalog.gdv")
	if code, _, errOut := invoke(t, nil, "-to", to, "-html", st.pages); code != 1 {
		t.Errorf("statement pages as -html: exit status %d (%s), want 1", code, errOut)
	}
}

// The portfolio is exactly as it was: adding the statements to the data of the seven releases
// changes nothing of it (layouts, tables, lines, releases, header slots and sources keep their
// order and content), the catalog chooses the same for a record made from every layout and for
// every record of the two sample files, and each of the 20 statement layouts is found by a
// record made from it.
func TestRealStatementsLeaveTheSevenReleaseCatalogAsItIs(t *testing.T) {
	st := realStatement(t)
	var ds []gdvdesc.Description
	var data []catalog.Data
	for _, o := range []*official{realRelease2005(t), realRelease2007(t), realRelease2009(t), realRelease2013(t), realRelease2015(t), realRelease2018(t), realOfficial(t)} {
		ds, data = append(ds, o.desc), append(data, o.data)
	}
	merged, err := gdvdesc.Merge(data...)
	if err != nil {
		t.Fatal(err)
	}
	before, err := catalog.New(merged)
	if err != nil {
		t.Fatal(err)
	}
	withData, err := gdvdesc.AddStatement(merged, st.data)
	if err != nil {
		t.Fatal(err)
	}
	after, err := catalog.New(withData)
	if err != nil {
		t.Fatal(err)
	}
	n := len(merged.Layouts)
	if !reflect.DeepEqual(withData.Layouts[:n], merged.Layouts) || !reflect.DeepEqual(withData.Tables[:len(merged.Tables)], merged.Tables) ||
		!reflect.DeepEqual(withData.Sources[:len(merged.Sources)], merged.Sources) || !reflect.DeepEqual(withData.Releases, merged.Releases) ||
		!reflect.DeepEqual(withData.HeaderSlots, merged.HeaderSlots) || !reflect.DeepEqual(withData.LinesOfBusiness, merged.LinesOfBusiness) {
		t.Fatal("the data of the portfolio changed")
	}
	if len(withData.Layouts) != n+20 || len(withData.Tables) != len(merged.Tables)+len(st.data.Tables) || len(withData.Sources) != len(merged.Sources)+1 {
		t.Errorf("%d layouts, %d tables, %d sources; want %d, %d, %d", len(withData.Layouts), len(withData.Tables), len(withData.Sources), n+20, len(merged.Tables)+len(st.data.Tables), len(merged.Sources)+1)
	}
	if a, b := len(slices.Collect(before.Layouts())), len(slices.Collect(after.Layouts())); a != 657 || b != 677 {
		t.Errorf("%d layouts before and %d after, want 657 and 677", a, b)
	}
	if len(ds) != 7 {
		t.Fatalf("%d releases", len(ds))
	}
	// a record made from every layout of the portfolio (blank, filled, weak blank): the same choice, with the same version
	for _, m := range []struct{ fill, weak bool }{{false, true}, {true, true}, {true, false}} {
		for _, ld := range merged.Layouts {
			rec := generated(ld, m.fill, m.weak)
			a, b := before.Choose(catalog.Header{}, rec), after.Choose(catalog.Header{}, rec)
			if a.Kind != b.Kind || a.Version != b.Version || a.VersionGuessed != b.VersionGuessed || a.NoNumber != b.NoNumber || a.WeakMismatch != b.WeakMismatch ||
				(a.Layout == nil) != (b.Layout == nil) || (a.Layout != nil && (a.Layout.RecordType() != b.Layout.RecordType() || a.Layout.LineOfBusiness() != b.Layout.LineOfBusiness() || a.Layout.Part() != b.Layout.Part())) {
				t.Fatalf("a record of %s.%s/%s v%s is chosen differently with the statements: %+v and %+v", ld.RecordType, ld.LineOfBusiness, ld.Part, ld.Version, a, b)
			}
		}
	}
	// the two sample files, record by record
	for _, file := range []string{"musterdatei_041222.txt", "musterdatei_kfzantrag.txt"} {
		a, b := sampleRecords(t, before, file), sampleRecords(t, after, file)
		if len(a) == 0 || !slices.Equal(a, b) {
			t.Errorf("%s: %d and %d records, or one differs", file, len(a), len(b))
		}
	}
	// every layout of the statements is found, with the header slots of any portfolio release: a statement has no version to choose
	layouts := slices.Collect(after.Layouts())
	for _, ld := range st.data.Layouts {
		for _, m := range []struct{ fill, weak bool }{{false, true}, {true, true}, {true, false}} {
			ch := after.Choose(catalog.Header{}, generated(ld, m.fill, m.weak))
			if ch.Kind != catalog.Certain || ch.VersionGuessed || ch.VersionUnknown || ch.Layout.RecordType() != ld.RecordType || ch.Layout.Part() != ld.Part || ch.NoNumber || ch.WeakMismatch || !slices.Contains(layouts, ch.Layout) {
				t.Errorf("a record of %s/%s (fill %t, weak %t) is %+v", ld.RecordType, ld.Part, m.fill, m.weak, ch)
			}
		}
	}
}

// A file with a portfolio package and two statement packages (3001 to 3999 twice, as the
// procedure allows) and a 3450 record, made of records generated from the real layouts with
// invented fillings: read with the catalog of the 2023 portfolio and the statements, it is
// framed into three packages, every statement record gets its layout with its version, the
// 3450 record has none (the type is no layout of any description), and the writer gives the
// bytes back.
func TestRealStatementFileIsReadFramedAndWrittenBackIdentically(t *testing.T) {
	st, o23 := realStatement(t), realOfficial(t)
	withData, err := gdvdesc.AddStatement(o23.data, st.data)
	if err != nil {
		t.Fatal(err)
	}
	c, err := catalog.New(withData)
	if err != nil {
		t.Fatal(err)
	}
	record := func(recordType, part string) []byte {
		for _, ld := range withData.Layouts {
			if ld.RecordType == recordType && ld.Part == part && ld.LineOfBusiness == "" && len(ld.Discriminators) <= 1 {
				return generated(ld, true, true)
			}
		}
		t.Fatalf("no layout %s/%s", recordType, part)
		return nil
	}
	unknown := blankRecord("3450", "", "1", 256)
	records := [][]byte{
		record("0001", "1"), record("9999", "1"),
		record("3001", "1"), record("3010", "1"), record("3100", "1"), record("3400", "1"), record("3410", "1"), record("3420", "1"), record("3430", "1"), unknown, record("3999", "1"),
		record("3001", "1"), record("3100", "2"), record("3500", "1"), record("3500", "2"), record("3550", "1"), record("3550", "2"), record("3999", "1"),
	}
	records[14][65] = '1' // byte 66 of 3500 part 2 is data that looks like the copy of part 1
	in := string(bytes.Join(records, []byte("\n"))) + "\n"
	var got []*gdv.Record
	for r, err := range gdv.NewReader(strings.NewReader(in), gdv.WithCatalog(c)).Records() {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, r)
	}
	if len(got) != len(records) {
		t.Fatalf("%d records, want %d", len(got), len(records))
	}
	var out bytes.Buffer
	w := gdv.NewWriter(&out)
	for _, r := range got {
		if err := w.Write(r); err != nil {
			t.Fatal(err)
		}
	}
	if out.String() != in {
		t.Error("the writer did not give the file back byte for byte")
	}
	for i, r := range got[2:] {
		ch := r.Choice()
		if r.RecordType() == "3450" {
			if ch.Kind != catalog.Unknown || ch.KnownType || r.Layout() != nil || len(r.Issues()) != 0 {
				t.Errorf("the 3450 record: kind %v, known type %t, layout %v, issues %v; want Unknown, not known, none, no issue (the type is unknown to the catalog)", ch.Kind, ch.KnownType, r.Layout(), r.Issues())
			}
			continue
		}
		if ch.Kind != catalog.Certain || ch.VersionGuessed || ch.VersionUnknown || r.Layout() == nil || len(r.Issues()) != 0 {
			t.Errorf("record %d (%s): kind %v, version guessed %t, unknown %t, layout %v, issues %v", i+3, r.RecordType(), ch.Kind, ch.VersionGuessed, ch.VersionUnknown, r.Layout(), r.Issues())
			continue
		}
		if ch.Version != "1.0" {
			t.Errorf("record %d (%s): version %s, want 1.0", i+3, r.RecordType(), ch.Version)
		}
	}
	// 3500 part 2 whose byte 66 is the digit the copy of part 1 holds stays part 2
	if r := got[14]; r.RecordType() != "3500" || r.Part() != "2" {
		t.Errorf("record 15 is %s part %s, want 3500 part 2", r.RecordType(), r.Part())
	}
	// the packages: the portfolio's, then the two statements, no contract, no issue
	var ps []*portfolio.Package
	for p, err := range portfolio.Packages(gdv.NewReader(strings.NewReader(in), gdv.WithCatalog(c)).Records()) {
		if err != nil {
			t.Fatal(err)
		}
		ps = append(ps, p)
	}
	if len(ps) != 3 {
		t.Fatalf("%d packages, want 3", len(ps))
	}
	want := []struct {
		kind    portfolio.Kind
		records int
	}{{portfolio.Portfolio, 2}, {portfolio.Statement, 9}, {portfolio.Statement, 7}}
	for i, p := range ps {
		if p.Kind() != want[i].kind || len(p.Records()) != want[i].records || len(p.Contracts()) != 0 || len(p.Transactions()) != 0 || len(p.Issues()) != 0 {
			t.Errorf("package %d: %v with %d records, %d contracts, %d transactions, issues %v; want %v with %d records, none", i+1,
				p.Kind(), len(p.Records()), len(p.Contracts()), len(p.Transactions()), p.Issues(), want[i].kind, want[i].records)
		}
	}
}

// The counter-case of T1: a 3500 or 3550 part 1 written like 0500 (the number at 66, byte 256 blank) has no
// number where the layout has it, so it fits no layout with certainty: it is Unknown with both parts as
// candidates and the issue RecordUnknown. Choosing part 1 for it would be a guess, and a record of
// part 2 whose byte 256 is lost looks the same.
func TestRealStatementPartOneWithTheNumberAt66OnlyIsUnknown(t *testing.T) {
	st := realStatement(t)
	for _, rt := range []string{"3500", "3550"} {
		var rec []byte
		for _, ld := range st.data.Layouts {
			if ld.RecordType == rt && ld.Part == "1" {
				rec = generated(ld, true, true)
			}
		}
		if len(rec) != catalog.RecordLen || rec[65] != '1' || rec[255] != '1' {
			t.Fatalf("%s: no generated record of part 1 with the copy at 66 and the number at 256", rt)
		}
		rec[255] = ' '
		in := string(rec) + "\n"
		for r, err := range gdv.NewReader(strings.NewReader(in), gdv.WithCatalog(st.catalog)).Records() {
			if err != nil {
				t.Fatal(err)
			}
			ch := r.Choice()
			var unknown bool
			for _, is := range r.Issues() {
				unknown = unknown || is.Kind == gdv.RecordUnknown
			}
			if ch.Kind != catalog.Unknown || len(r.Candidates()) != 2 || !unknown {
				t.Errorf("%s: kind %v with %d candidates, RecordUnknown %t; want Unknown, 2 and true", rt, ch.Kind, len(r.Candidates()), unknown)
			}
		}
	}
}

// A 3001 that names another version of a record type changes nothing: the statements have one version
// per record type and no header slots, so a delivery of a newer layout is read with the one there is
// (docs/edge-cases.md), certain and without a guess.
func TestRealStatementVersionSlotOf3001ChangesNothingInTheChoice(t *testing.T) {
	st := realStatement(t)
	first, second := generated(layoutOfType(st.data.Layouts, "3001"), true, true), generated(layoutOfType(st.data.Layouts, "3100"), true, true)
	copy(first[149:152], "9.9") // the slot of 3100 at 150
	in := string(first) + "\n" + string(second) + "\n"
	n := 0
	for r, err := range gdv.NewReader(strings.NewReader(in), gdv.WithCatalog(st.catalog)).Records() {
		if err != nil {
			t.Fatal(err)
		}
		n++
		if ch := r.Choice(); r.RecordType() == "3100" && (ch.Kind != catalog.Certain || ch.Version != "1.0" || ch.VersionGuessed || ch.VersionUnknown) {
			t.Errorf("3100: kind %v, version %q, guessed %t, unknown %t; want Certain, 1.0, no guess", ch.Kind, ch.Version, ch.VersionGuessed, ch.VersionUnknown)
		}
	}
	if n != 2 {
		t.Errorf("%d records, want 2", n)
	}
}

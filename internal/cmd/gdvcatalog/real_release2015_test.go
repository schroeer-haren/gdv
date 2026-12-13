// SPDX-License-Identifier: MIT

package main

import (
	"html"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
	"github.com/schroeer-haren/gdv/internal/gdvhtml"
)

// Release 2015: the pages of rel2015 are the input and the version
// directory the counter-check. The counts below were measured with scripts that
// share no code with the builder (Python on the pages, and the row parser of
// this file); the tests check counts and structure, never values.

const release2015 = "2015-06-01"

var (
	release2015Once sync.Once
	release2015Val  official
	release2015Err  error
)

// realRelease2015 reads the pages of release 2015 once.
func realRelease2015(t *testing.T) *official {
	t.Helper()
	pages := filepath.Dir(cached(t, "rel2015/samenue.html"))
	release2015Once.Do(func() {
		o := official{pages: pages}
		if o.desc, release2015Err = gdvhtml.Read(os.DirFS(pages)); release2015Err != nil {
			return
		}
		if o.data, release2015Err = gdvdesc.Build(o.desc); release2015Err != nil {
			return
		}
		if o.catalog, release2015Err = catalog.New(o.data); release2015Err != nil {
			return
		}
		release2015Val = o
	})
	if release2015Err != nil {
		t.Fatal(release2015Err)
	}
	return &release2015Val
}

// mergedAll is the catalog data of the six releases.
func mergedAll(t *testing.T) (catalog.Data, *catalog.Catalog) {
	t.Helper()
	merged, err := gdvdesc.Merge(realOfficial(t).data, realRelease2018(t).data, realRelease2015(t).data, realRelease2013(t).data, realRelease2009(t).data, realRelease2007(t).data)
	if err != nil {
		t.Fatal(err)
	}
	c, err := catalog.New(merged)
	if err != nil {
		t.Fatal(err)
	}
	return merged, c
}

func TestRealRelease2015PagesHaveWhatWasMeasured(t *testing.T) {
	o := realRelease2015(t)
	rows, parts, skipped, fillers := pageNumbers(t, o.pages)
	// 5,578 numbered rows in 232 parts (2018: 5,621, 2023: 5,623); seven rows
	// follow a skipped number, the same seven as in 2018; 223 fillers
	if rows != 5578 || parts != 232 || skipped != 7 || fillers != 223 {
		t.Errorf("rows %d, parts %d, skipped numbers %d, fillers %d; want 5578, 232, 7, 223", rows, parts, skipped, fillers)
	}
	if len(o.data.Layouts) != parts {
		t.Errorf("%d layouts for %d parts", len(o.data.Layouts), parts)
	}
	n := 0
	for _, l := range o.data.Layouts {
		n += len(l.Fields)
	}
	if want := rows - fillersWithoutBytes(o.desc) + 5; n != want {
		t.Errorf("%d fields, want %d", n, want)
	}
	if o.data.Releases[0].Date != release2015 || len(o.data.Releases) != 1 {
		t.Errorf("releases = %+v, want the one of %s", o.data.Releases, release2015)
	}
	// the header 0001 of release 2015 is 2.4 like the one of 2018, with the same
	// 48 + 50 + 17 slots as 2018 and 2023
	if len(o.data.HeaderSlots) != 115 || o.data.HeaderSlots[0].HeaderVersion != "2.4" {
		t.Errorf("%d header slots of %q, want 115 of 2.4", len(o.data.HeaderSlots), o.data.HeaderSlots[0].HeaderVersion)
	}
}

// partHeadings counts the parts of the pages of a directory by how they are
// headed: in one cell ("Teildatensatz 1" alone in a row of 6 columns, release
// 2015) or in the first cell of a row whose second cell links to the other parts
// (2018, 2023).
func partHeadings(t *testing.T, dir string) (oneCell, withBox int) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "ds*.htm"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no record pages in %s: %v", dir, err)
	}
	one, all := regexp.MustCompile(`<td colspan="6"><b>Teildatensatz \d</b></td>`), regexp.MustCompile(`<b>Teildatensatz \d</b>`)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		oneCell += len(one.FindAll(b, -1))
		withBox += len(all.FindAll(b, -1))
	}
	return oneCell, withBox - oneCell
}

// Every relaxation of the builder that releases 2007, 2009, 2013 and 2015 need is
// counted against all six releases the builder knows: what they do differently,
// and what they share with 2018 (the skipped field numbers, the short addresses
// of life) and not with 2023. The columns after the short addresses are the
// relaxations of 2013, 2009 and 2007: rows whose remark states two different
// decimals, the rows of three bytes of the header page that are no group member (no
// "- " in front of the name), which are slots all the same, the rows that a page of 2009
// hides in HTML comments (two in the footer of every page but 9999, none in the pages of
// the later releases), the rows that a page lists after a row of a higher number (one page of
// 2007) and the menu entries whose title is not that of their page (one of 2007).
func TestRealRelaxationsAreCountedAgainstAllSixReleases(t *testing.T) {
	dirs := map[string]string{
		"2007": realRelease2007(t).pages, "2009": realRelease2009(t).pages, "2013": realRelease2013(t).pages, "2015": realRelease2015(t).pages, "2018": realRelease2018(t).pages, "2023": realOfficial(t).pages,
	}
	type counts struct{ oneCell, withBox, skipped, short, disputed, unmarked, commented, outOfOrder, menuTitles int }
	want := map[string]counts{
		"2007": {207, 0, 8, 44, 0, 2, 288, 1, 1},
		"2009": {229, 0, 7, 44, 0, 8, 314, 0, 0}, "2013": {231, 0, 7, 44, 1, 10, 0, 0, 0}, "2015": {232, 0, 7, 44, 0, 0, 0, 0, 0}, "2018": {0, 232, 7, 44, 0, 0, 0, 0, 0}, "2023": {0, 232, 0, 0, 0, 0, 0, 0, 0},
	}
	for rel, w := range want {
		oneCell, withBox := partHeadings(t, dirs[rel])
		_, _, skipped, _ := pageNumbers(t, dirs[rel])
		slots, marked := headerSlotRows(t, dirs[rel])
		got := counts{oneCell, withBox, skipped, shortAddresses(t, dirs[rel]), disputedRows(ownRows(t, dirs[rel])), slots - marked, commentedRows(t, dirs[rel]), outOfOrderRows(ownRows(t, dirs[rel])), menuTitlesDiffering(t, dirs[rel])}
		if got != w {
			t.Errorf("release %s: parts headed by one cell, by a box, skipped numbers, short addresses, disputed decimals, slots without the marker, commented rows, rows out of order, menu titles that differ = %+v; want %+v", rel, got, w)
		}
	}
}

// commentedRows counts the HTML comments of the record pages that hold a table
// row or a cell.
func commentedRows(t *testing.T, dir string) int {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "ds*.htm"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no record pages in %s: %v", dir, err)
	}
	comment, cells := regexp.MustCompile(`(?s)<!--.*?-->`), regexp.MustCompile(`(?i)<t[dr]\b`)
	n := 0
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range comment.FindAll(b, -1) {
			if cells.Match(c) {
				n++
			}
		}
	}
	return n
}

// disputedRows counts the rows whose remark states two different numbers of
// decimals.
func disputedRows(rows []ownRow) int {
	n := 0
	for _, r := range rows {
		seen := map[string]bool{}
		for _, m := range ownDecimals.FindAllStringSubmatch(r.remark, -1) {
			seen[m[2]] = true
		}
		if len(seen) > 1 {
			n++
		}
	}
	return n
}

// headerSlotRows counts the rows of three bytes of the header page and, of
// them, those whose name starts with the marker of a group, with patterns of its
// own.
func headerSlotRows(t *testing.T, dir string) (rows3, marked int) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "ds0001.htm"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range ownTR.Split(latin1String(b), -1) {
		cells := ownTD.Split(row, -1)[1:]
		if len(cells) != 6 || ownText(cells[3]) != "3" {
			continue
		}
		rows3++
		if strings.HasPrefix(ownText(cells[1]), "- ") {
			marked++
		}
	}
	return rows3, marked
}

// ownRow is a row of a record page as the parser of this file reads it: it
// shares no code with internal/gdvhtml.
type ownRow struct {
	page, part         string
	nr                 int
	name, kind, remark string
	length, pos        int
}

var (
	ownTR, ownTD, ownTag = regexp.MustCompile(`(?i)<tr\b`), regexp.MustCompile(`(?i)<td\b[^>]*>`), regexp.MustCompile(`<[^>]*>`)
	ownPart              = regexp.MustCompile(`<b>Teildatensatz (\d)</b>`)
	ownDecimals          = regexp.MustCompile(`(\d+)\s*,\s*(\d+)\s*(?:Stellen|Byte)`)
	ownReference         = regexp.MustCompile(`(?i)(?:s\.|siehe)\s+Erläuterung(?:en)?\s+(?:für\s+)?(.+)$`)
)

func ownText(s string) string {
	s = html.UnescapeString(ownTag.ReplaceAllString(cut(s), " "))
	return strings.Join(strings.Fields(strings.ReplaceAll(s, " ", " ")), " ")
}

// latin1String decodes the pages, which are ISO-8859-1: every byte is a rune.
func latin1String(b []byte) string {
	r := make([]rune, len(b))
	for i, c := range b {
		r[i] = rune(c)
	}
	return string(r)
}

var (
	ownRowsMu    sync.Mutex
	ownRowsCache = map[string][]ownRow{}
)

// ownRows parses every record page of a directory, in file name order, once for
// all tests of the run; the tests do not change the rows.
func ownRows(t *testing.T, dir string) []ownRow {
	t.Helper()
	ownRowsMu.Lock()
	defer ownRowsMu.Unlock()
	if rows, ok := ownRowsCache[dir]; ok {
		return rows
	}
	rows := parseOwnRows(t, dir)
	ownRowsCache[dir] = rows
	return rows
}

func parseOwnRows(t *testing.T, dir string) []ownRow {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "ds*.htm"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no record pages in %s: %v", dir, err)
	}
	slices.Sort(files)
	var out []ownRow
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		part := ""
		for _, row := range ownTR.Split(latin1String(b), -1) {
			if m := ownPart.FindStringSubmatch(row); m != nil && len(ownTD.Split(row, -1)) <= 4 {
				part = m[1]
				continue
			}
			cells := ownTD.Split(row, -1)[1:]
			if len(cells) != 6 || part == "" {
				continue
			}
			nr, err := strconv.Atoi(ownText(cells[0]))
			if err != nil {
				continue
			}
			length, err1 := strconv.Atoi(ownText(cells[3]))
			pos, err2 := strconv.Atoi(ownText(cells[4]))
			if err1 != nil || err2 != nil {
				t.Fatalf("%s part %s row %d: length or address is no number", filepath.Base(f), part, nr)
			}
			out = append(out, ownRow{
				page: filepath.Base(f), part: part, nr: nr, name: strings.TrimLeft(ownText(cells[1]), "- "),
				kind: ownText(cells[2]), remark: ownText(cells[5]), length: length, pos: pos,
			})
		}
	}
	return out
}

// pageAddress returns record type, line and subtype of the page file name
// ("ds0220.010.13.1.htm": 0220, 010, 13).
func pageAddress(page string) (recordType, line, subtype string) {
	a := strings.Split(strings.TrimSuffix(strings.TrimPrefix(page, "ds"), ".htm"), ".")
	for len(a) < 3 {
		a = append(a, "")
	}
	return a[0], a[1], a[2]
}

// pageLayout finds the layout of a page's part among the layouts: the same record
// type, line, part number and, for a page with a subtype, a strong
// discriminator with exactly the digits of the subtype.
func pageLayout(layouts []catalog.LayoutData, page, part string) (catalog.LayoutData, bool) {
	rt, line, subtype := pageAddress(page)
	for i := range layouts {
		l := layouts[i]
		if l.RecordType != rt || l.LineOfBusiness != line || l.Part != part {
			continue
		}
		var strong []string
		for _, d := range l.Discriminators {
			if !d.Weak {
				strong = append(strong, d.Values...)
			}
		}
		var digits []string
		for _, r := range subtype {
			digits = append(digits, string(r))
		}
		slices.Sort(strong)
		if slices.Equal(strong, digits) || (subtype == "" && len(strong) == 0) {
			return l, true
		}
	}
	return catalog.LayoutData{}, false
}

// The rows of the pages of 2013 and 2015 that state no decimals and that S8
// reads as 2: page, part and row number; the pages of 2018 have more, and those of 2009 the nine that are not
// fields of life (gapRows2009: the fields of life came in 2013, 2009 has fillers
// at their places).
var gapRows = map[string]bool{
	"ds0220.010.2.1.htm/3/20": true, "ds0220.010.2.1.htm/3/21": true, "ds0220.010.2.1.htm/3/23": true,
	"ds0220.010.9.1.htm/4/15": true, "ds0220.010.9.1.htm/4/16": true, "ds0220.010.9.1.htm/4/18": true,
	"ds0220.010.48.1.htm/1/43": true, "ds0220.010.48.1.htm/1/44": true,
	"ds0410.htm/1/15": true, "ds0410.htm/1/21": true, "ds0410.htm/1/27": true,
	"ds0221.010.7.8.htm/8/15": true, "ds0221.010.7.8.htm/8/16": true, "ds0221.010.7.8.htm/8/17": true,
	"ds0211.000.htm/1/10": true, "ds0211.000.htm/1/11": true, "ds0211.000.htm/1/12": true,
}

// gapRows2009 are the gap rows of release 2009.
var gapRows2009 = map[string]bool{
	"ds0410.htm/1/15": true, "ds0410.htm/1/21": true, "ds0410.htm/1/27": true,
	"ds0221.010.7.8.htm/8/15": true, "ds0221.010.7.8.htm/8/16": true, "ds0221.010.7.8.htm/8/17": true,
	"ds0211.000.htm/1/10": true, "ds0211.000.htm/1/11": true, "ds0211.000.htm/1/12": true,
}

// expectedDecimals is what the page says about the places of a numeric row, from
// its statement, a reference to an earlier row, or (a gap) the 2 of S8; 0 if
// it says nothing.
func expectedDecimals(rows []ownRow, i int, gaps map[string]bool) int {
	r := rows[i]
	if m := ownDecimals.FindStringSubmatch(r.remark); m != nil {
		n, _ := strconv.Atoi(m[2])
		return n
	}
	if gaps[r.page+"/"+r.part+"/"+strconv.Itoa(r.nr)] {
		return 2
	}
	if m := ownReference.FindStringSubmatch(r.remark); m != nil {
		words := strings.Fields(m[1])
		for j := i - 1; j >= 0 && rows[j].page == r.page && rows[j].part == r.part; j-- {
			if rows[j].kind != "N" {
				continue
			}
			// the nearest earlier row whose name starts with the reference's
			// first two words, or whose name is the whole reference
			name := strings.Fields(rows[j].name)
			// (release 2007 refers to "Abschlussprovision" alone, the name of "Abschlussprovision in %")
			if len(name) >= 2 && len(words) >= 2 && name[0] == words[0] && name[1] == words[1] || len(words) == 1 && len(name) >= 1 && name[0] == words[0] || slices.Equal(name, words) {
				return expectedDecimals(rows, j, gaps)
			}
		}
		return -1 // not found: the reference of the typo "Abschlusprovision" is read by a rule of the builder
	}
	return 0
}

// Every row of the pages of 2015, parsed again by the parser of this file, is a
// field of the catalog built by the builder: position, length, kind, decimals and
// name, and a filler where the page has one. Only the two collective amounts
// that S7 splits differ, by design.
func TestRealRelease2015EveryRowIsAFieldOfTheCatalog(t *testing.T) {
	checkEveryRowIsAFieldOfTheCatalog(t, realRelease2015(t), 5578, gapRows)
}

// checkEveryRowIsAFieldOfTheCatalog is the test above for one release: the
// number of rows the independent parser must find and the rows that state no
// decimals that S8 reads as 2 (the row of a dispute is not
// among them: its first statement is what the independent parser takes). Of
// the gap rows of 2013 and 2015 (gapRows) the independent parser must see 17.
func checkEveryRowIsAFieldOfTheCatalog(t *testing.T, o *official, wantRows int, gaps map[string]bool, readAs ...map[string]int) {
	t.Helper()
	rows := ownRows(t, o.pages)
	if len(rows) != wantRows {
		t.Fatalf("the independent parser found %d rows, want %d", len(rows), wantRows)
	}
	var bad, splits, periods, seenGaps int
	var unresolved []string
	for i, r := range rows {
		l, ok := pageLayout(o.data.Layouts, r.page, r.part)
		if !ok {
			t.Fatalf("no layout for %s part %s", r.page, r.part)
		}
		fi := slices.IndexFunc(l.Fields, func(f catalog.Field) bool { return f.Pos == r.pos })
		if fi < 0 {
			t.Errorf("%s part %s row %d: no field at %d", r.page, r.part, r.nr, r.pos)
			bad++
			continue
		}
		f := l.Fields[fi]
		if f.Len != r.length {
			if (r.page == "ds0220.051.htm" && r.pos == 73 && r.length == 27) || (r.page == "ds0221.051.htm" && r.pos == 43 && r.length == 42) {
				splits++ // S7: three numbers in the place of one
				continue
			}
			if r.page == "ds0001.htm" && r.part == "1" && r.pos == 70 && r.length == 16 && f.Len == 8 && f.Kind == catalog.Date {
				second := slices.IndexFunc(l.Fields, func(g catalog.Field) bool { return g.Pos == 78 })
				if second < 0 || l.Fields[second].Len != 8 || l.Fields[second].Kind != catalog.Date {
					t.Errorf("%s part %s row %d: no second date at 78", r.page, r.part, r.nr)
					bad++
				}
				periods++ // S12: two dates in the place of one
				continue
			}
			t.Errorf("%s part %s row %d: length %d, the catalog has %d", r.page, r.part, r.nr, r.length, f.Len)
			bad++
			continue
		}
		filler := r.name == "Leerstellen" && strings.Contains(r.remark, "Leerstellen")
		date := r.kind == "N" && r.length == 8 && strings.Contains(r.remark, "TTMMJJJJ")
		wantKind := map[string]catalog.Kind{"AN": catalog.Alphanumeric, "N": catalog.Numeric}[r.kind]
		if date {
			wantKind = catalog.Date
		}
		if f.Filler != filler || f.Kind != wantKind || (!filler && squashName(f.Name) != r.name) {
			t.Errorf("%s part %s row %d: filler %t kind %v name-equal %t; the catalog has filler %t kind %v", r.page, r.part, r.nr,
				filler, wantKind, squashName(f.Name) == r.name, f.Filler, f.Kind)
			bad++
			continue
		}
		if r.kind != "N" || date {
			continue
		}
		if f.DecimalsUnstated && statesDecimals(r.remark) {
			t.Errorf("%s part %s row %d: DecimalsUnstated, but the page states decimals", r.page, r.part, r.nr)
			bad++
			continue
		}
		want := expectedDecimals(rows, i, gaps)
		for _, m := range readAs { // rows the catalog reads with other places than the page states (S8, row X of 2005)
			if n, ok := m[r.page+"/"+r.part+"/"+strconv.Itoa(r.nr)]; ok {
				want = n
			}
		}
		switch {
		case want < 0:
			unresolved = append(unresolved, r.page+"/"+r.part+"/"+strconv.Itoa(r.nr))
		case f.Decimals != want:
			t.Errorf("%s part %s row %d: decimals %d, the page says %d", r.page, r.part, r.nr, f.Decimals, want)
			bad++
		case gaps[r.page+"/"+r.part+"/"+strconv.Itoa(r.nr)]:
			seenGaps++
		}
	}
	if splits != 2 || periods != 1 || seenGaps != len(gaps) {
		t.Errorf("%d split amounts, %d split periods and %d gap rows seen, want 2, 1 and %d", splits, periods, seenGaps, len(gaps))
	}
	// the one reference the loose rule here cannot follow: the field "Abschlussprovision"
	// that 0210.550 names with a slip, which the builder resolves by its rule of
	// words one letter apart (docs/edge-cases.md, release 2018); it states the
	// decimals of the field it refers to (settled by its rule)
	if !slices.Equal(unresolved, []string{"ds0210.550.htm/1/26"}) {
		t.Errorf("references the independent parser could not follow: %v, want ds0210.550.htm/1/26 only", unresolved)
	}
	if bad != 0 {
		t.Errorf("%d of %d rows differ", bad, len(rows))
	}
}

func squashName(s string) string { return strings.Join(strings.Fields(s), " ") }

// The independent parser also sees what is specific to 2015: the repetition of
// the part number in 0220.030 part 4 at 250 (2018 and 2023: 249), the field
// "Vertragsverbindungsnummer" of 0200 part 2 with 35 bytes (version 2.5) and no
// field "Anteil an den Bewertungsreserven" (2018 and 2023 have three).
func TestRealRelease2015HasWhatDiffersFrom2018And2023(t *testing.T) {
	type observed struct {
		repetition int // position of "Satznummernwiederholung" in 0220.030 part 4
		verbindung int // bytes of "Vertragsverbindungsnummer" in 0200 part 2
		reserves   int // rows named "Anteil an den Bewertungsreserven"
	}
	want := map[string]observed{"2015": {250, 35, 0}, "2018": {249, 35, 3}, "2023": {249, 35, 3}}
	dirs := map[string]string{"2015": realRelease2015(t).pages, "2018": realRelease2018(t).pages, "2023": realOfficial(t).pages}
	for rel, dir := range dirs {
		var got observed
		for _, r := range ownRows(t, dir) {
			switch {
			case r.page == "ds0220.030.htm" && r.part == "4" && r.name == "Satznummernwiederholung":
				got.repetition = r.pos
			case r.page == "ds0200.htm" && r.part == "2" && r.name == "Vertragsverbindungsnummer":
				got.verbindung = r.length
			case r.name == "Anteil an den Bewertungsreserven":
				got.reserves++
			}
		}
		if got != want[rel] {
			t.Errorf("release %s: %+v, want %+v", rel, got, want[rel])
		}
	}
}

// The GDV's correction note of 15 July 2015 (best_2015.htm) says the number of the
// insured person in 0225.010 was published with 6 digits by mistake and has 17, as
// in the other life records. The pages of 2015, 2018 and 2023 say 17 in the same
// field and no 6-byte field of that name is left.
func TestRealRelease2015To2023KeepTheCorrectedInsuredPersonNumberOf0225(t *testing.T) {
	dirs := map[string]string{"2015": realRelease2015(t).pages, "2018": realRelease2018(t).pages, "2023": realOfficial(t).pages}
	for rel, dir := range dirs {
		var lengths []int
		for _, r := range ownRows(t, dir) {
			if r.page == "ds0225.010.htm" && strings.HasPrefix(r.name, "Lfd. Nummer der versicherten Person") {
				lengths = append(lengths, r.length)
				if r.pos != 43 {
					t.Errorf("release %s: the number of the insured person is at %d, want 43", rel, r.pos)
				}
			}
		}
		if len(lengths) == 0 {
			t.Errorf("release %s: no row for the number of the insured person in 0225.010", rel)
		}
		for _, n := range lengths {
			if n != 17 {
				t.Errorf("release %s: the number of the insured person has %d bytes, the correction says 17", rel, n)
			}
		}
	}
}

// The 115 slots of the header 2.4 of 2015 sit exactly on the rows of 3 bytes of
// its header page (measured with the row parser of this file, which knows
// nothing of slots) and name the same record types and lines as the slots of
// 2018, which has the same header version.
func TestRealRelease2015HeaderSlotsAreTheRowsOfThreeBytesAndThoseOf2018(t *testing.T) {
	o15, o18 := realRelease2015(t), realRelease2018(t)
	want := map[string]bool{}
	for _, r := range ownRows(t, o15.pages) {
		if r.page == "ds0001.htm" && r.length == wire.VersionSlotLen {
			want[r.part+"@"+strconv.Itoa(r.pos)] = true
		}
	}
	got := map[string]bool{}
	for _, s := range o15.data.HeaderSlots {
		got[s.Part+"@"+strconv.Itoa(s.Pos)] = true
	}
	if len(want) != 115 || len(got) != 115 || !maps.Equal(want, got) {
		t.Errorf("the page has %d rows of 3 bytes and the data %d slots; they must be the same 115 places", len(want), len(got))
	}
	byPlace := func(slots []catalog.HeaderSlotData) map[string]string {
		m := map[string]string{}
		for _, s := range slots {
			m[s.Part+"@"+strconv.Itoa(s.Pos)] = s.RecordType + "." + s.Line + " " + s.HeaderVersion
		}
		return m
	}
	if !maps.Equal(byPlace(o15.data.HeaderSlots), byPlace(o18.data.HeaderSlots)) {
		t.Error("the slots of 2015 and 2018 name other record types, lines or header versions")
	}
}

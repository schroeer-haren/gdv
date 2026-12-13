// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"fmt"
	"html"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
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
)

// Release 2007: the pages of rel2007 are the input and the
// version directory the counter-check. The counts below were measured with
// scripts that share no code with the builder (Python on the pages, and
// the row parser of real_release2015_test.go); the tests check counts and
// structure, never values.

const release2007 = "2007-05-15"

var (
	release2007Once sync.Once
	release2007Val  official
	release2007Err  error
)

// realRelease2007 reads the pages of release 2007 once.
func realRelease2007(t *testing.T) *official {
	t.Helper()
	pages := filepath.Dir(cached(t, "rel2007/samenue.html"))
	release2007Once.Do(func() {
		o := official{pages: pages}
		if o.desc, release2007Err = gdvhtml.Read(os.DirFS(pages)); release2007Err != nil {
			return
		}
		if o.data, release2007Err = gdvdesc.Build(o.desc); release2007Err != nil {
			return
		}
		if o.catalog, release2007Err = catalog.New(o.data); release2007Err != nil {
			return
		}
		release2007Val = o
	})
	if release2007Err != nil {
		t.Fatal(release2007Err)
	}
	return &release2007Val
}

func TestRealRelease2007PagesHaveWhatWasMeasured(t *testing.T) {
	o := realRelease2007(t)
	rows, parts, skipped, fillers := pageNumbers(t, o.pages)
	// 4,949 numbered rows in 207 parts (2009: 5,462 in 229); eight rows follow a number
	// that is not the last plus one: the six skipped numbers of 2009 to 2018 (9951 has
	// no page yet) and the two rows of 0220.030 part 1 that the page lists in the wrong
	// order (33 before 32); 199 fillers: 206 rows are named "Leerstellen", and seven of them
	// (0210.580, 0220.030 part 1, 0300, 0352, 0362, 0382 and 0420) are in the middle of a
	// part with an empty remark, which makes them fields (2009: nine)
	if rows != 4949 || parts != 207 || skipped != 8 || fillers != 199 {
		t.Errorf("rows %d, parts %d, skipped numbers %d, fillers %d; want 4949, 207, 8, 199", rows, parts, skipped, fillers)
	}
	// counted on the cells of the rows, name exactly "Leerstellen": 206, and 7 of them with no remark
	named, middle := 0, 0
	files, err := filepath.Glob(filepath.Join(o.pages, "ds*.htm"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no record pages: %v", err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range ownTR.Split(latin1String(b), -1) {
			cells := ownTD.Split(row, -1)[1:]
			if _, err := strconv.Atoi(ownText(cells0(cells))); err != nil || len(cells) != 6 || ownText(cells[1]) != "Leerstellen" {
				continue
			}
			named++
			if !strings.Contains(ownText(cells[5]), "Leerstellen") {
				middle++
			}
		}
	}
	if named != 206 || middle != 7 {
		t.Errorf("%d rows named Leerstellen, %d of them without the remark of a filler; want 206 and 7", named, middle)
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
	if len(o.data.Releases) != 1 || o.data.Releases[0].Date != release2007 {
		t.Errorf("releases = %+v, want the one of %s", o.data.Releases, release2007)
	}
	// 146 record pages and 68 appendices (measured on the file names): 12 record
	// pages of 2009 are not there yet (0202, 0210 and 0220 of 560, 570 and 684, 0222.030,
	// 0230.030, 0342, 0390, 9951), and two appendices of 2009 are not (80 and 90) where
	// two that 2009 lacks are (29 and 34)
	for pattern, want := range map[string]int{"ds*.htm": 146, "anl*.htm": 68} {
		files, err := filepath.Glob(filepath.Join(o.pages, pattern))
		if err != nil || len(files) != want {
			t.Errorf("%d pages %s (%v), want %d", len(files), pattern, err, want)
		}
	}
	for _, name := range []string{"anl29.htm", "anl34.htm"} {
		if _, err := os.Stat(filepath.Join(realRelease2009(t).pages, name)); err == nil {
			t.Errorf("%s is a page of 2009 too", name)
		}
		if _, err := os.Stat(filepath.Join(o.pages, name)); err != nil {
			t.Errorf("%s is not a page of 2007: %v", name, err)
		}
	}
}

// Anlage 29 (Risikogruppe, 19 keys)
// is a page of 2007 that no record page links, so the pages build a table that no field
// uses: the unused tables of the whole description of
// 2007 (with Anlage 34, see S13), and none in any later release. Measured with patterns of their own.
func TestRealRelease2007HasOneAppendixNoFieldUses(t *testing.T) {
	o := realRelease2007(t)
	// and Anlage 34 (24 keys), which the two quantities of 0220.070/1 link and S13 takes from them
	var unused []string
	used := usedTables(o.data.Layouts)
	for _, tab := range o.data.Tables {
		if used[tab.Name] == 0 {
			unused = append(unused, fmt.Sprintf("table of %d keys, no field uses it", len(tab.Entries)))
		}
	}
	slices.Sort(unused)
	if want := []string{"table of 19 keys, no field uses it", "table of 24 keys, no field uses it"}; !slices.Equal(unused, want) {
		t.Errorf("unused tables = %q, want %q", unused, want)
	}
	link := regexp.MustCompile(`(?i)anl29\.htm`)
	pages, err := filepath.Glob(filepath.Join(o.pages, "ds*.htm"))
	if err != nil || len(pages) != 146 {
		t.Fatalf("%d record pages (%v), want 146", len(pages), err)
	}
	for _, f := range pages {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if link.Match(b) {
			t.Errorf("%s links Anlage 29", filepath.Base(f))
		}
	}
	rows := 0
	b, err := os.ReadFile(filepath.Join(o.pages, "anl29.htm"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range ownTR.Split(latin1String(b), -1) {
		cells := ownTD.Split(row, -1)[1:]
		if len(cells) != 3 {
			continue
		}
		if regexp.MustCompile(`^\d\d$`).MatchString(ownText(cells[0])) && ownText(cells[1]) != "" {
			rows++
		}
	}
	if rows != 19 {
		t.Errorf("Anlage 29 has %d rows, want 19", rows)
	}
	// no later release has an unused table
	for rel, l := range map[string]*official{"2009": realRelease2009(t), "2013": realRelease2013(t), "2015": realRelease2015(t), "2018": realRelease2018(t), "2023": realOfficial(t)} {
		used := usedTables(l.data.Layouts)
		for _, tab := range l.data.Tables {
			if used[tab.Name] == 0 {
				t.Errorf("release %s: the table %s of %d entries is used by no field", rel, tab.Name, len(tab.Entries))
			}
		}
	}
}

// The rows of the pages of 2007 that state no decimals where S8 reads 2: the
// eight of 0100/5, 0210.510/1, 0220.020.2/1 and the life records 0220.010.13/8 and
// 0220.010.9/8, besides the nine of 2009 (0211.000, 0221.010.7/8, 0410;
// 0220.684 has no page yet). The pages of 2009 state "(3,2 Stellen)" for six of the
// eight; "Bestandspflegeprovision" (0220.020.2/1 at 231) says only "s. Erläuterung"
// in every release and "Folgeprovision" (0210.510/1 at 98) states it from 2009 on.
var gapRows2007 = map[string]bool{
	"ds0410.htm/1/15": true, "ds0410.htm/1/21": true, "ds0410.htm/1/27": true,
	"ds0221.010.7.8.htm/8/15": true, "ds0221.010.7.8.htm/8/16": true, "ds0221.010.7.8.htm/8/17": true,
	"ds0211.000.htm/1/10": true, "ds0211.000.htm/1/11": true, "ds0211.000.htm/1/12": true,
	"ds0100.htm/5/14":          true,
	"ds0210.510.htm/1/16":      true,
	"ds0210.510.htm/1/18":      true,
	"ds0220.020.2.htm/1/36":    true,
	"ds0220.020.2.htm/1/38":    true,
	"ds0220.010.13.8.htm/8/15": true,
	"ds0220.010.13.8.htm/8/22": true,
	"ds0220.010.9.8.htm/8/15":  true,
}

// The second source of group V of S8: for each of the eight rows the page of 2009
// states "(3,2 Stellen)" in the same field, or the field refers ("s. Erläuterung für
// X") to a field of the same part whose page of 2009 does; the pages of 2007 state
// nothing for any of them.
func TestRealRelease2009StatesTheDecimalsOfTheGroupVRows(t *testing.T) {
	rows07, rows09 := ownRows(t, realRelease2007(t).pages), ownRows(t, realRelease2009(t).pages)
	find := func(rows []ownRow, page, part, name string) (ownRow, bool) {
		for _, r := range rows {
			if r.page == page && r.part == part && r.name == name {
				return r, true
			}
		}
		return ownRow{}, false
	}
	states := func(r ownRow) bool { return strings.Contains(r.remark, "(3,2 Stellen)") }
	for _, key := range []string{"ds0100.htm/5/14", "ds0210.510.htm/1/16", "ds0210.510.htm/1/18", "ds0220.020.2.htm/1/36", "ds0220.020.2.htm/1/38", "ds0220.010.13.8.htm/8/15", "ds0220.010.13.8.htm/8/22", "ds0220.010.9.8.htm/8/15"} {
		f := strings.Split(key, "/")
		nr, _ := strconv.Atoi(f[2])
		var r07 ownRow
		for _, r := range rows07 {
			if r.page == f[0] && r.part == f[1] && r.nr == nr {
				r07 = r
			}
		}
		if r07.name == "" || ownDecimals.MatchString(r07.remark) {
			t.Errorf("%s of 2007 = %+v, want a row that states no decimals", key, r07)
			continue
		}
		r09, ok := find(rows09, f[0], f[1], r07.name)
		if !ok {
			t.Errorf("%s: 2009 has no row %q", key, r07.name)
			continue
		}
		if states(r09) {
			continue
		}
		m := ownReference.FindStringSubmatch(r09.remark)
		if m == nil {
			t.Errorf("%s %q of 2009 states neither (3,2 Stellen) nor a reference: %q", key, r09.name, r09.remark)
			continue
		}
		if ref, ok := find(rows09, f[0], f[1], m[1]); !ok || !states(ref) {
			t.Errorf("%s %q of 2009 refers to %q, which does not state (3,2 Stellen): %+v", key, r09.name, m[1], ref)
		}
	}
}

// The evidence of the three rates of life in part 8 (0220.010.13/8 at 77 and 121, 0220.010.9/8 at 80), for which
// S8 reads two decimals although the pages of 2005 and 2007 state none: the same fields (the same name,
// position and length of 5 bytes) state "(3,2 Stellen)" in the pages of 2009, 2013 and 2023, and the page
// of 2007 states it for the sibling "Jahresrentenänderungs-Prozentsatz" at 133 of 0220.010.9/8.
func TestRealRelease2007StatesTheDecimalsOfTheLifeRatesInTheLaterPagesAndBySibling(t *testing.T) {
	later := map[string]*official{"2009": realRelease2009(t), "2013": realRelease2013(t), "2023": realOfficial(t)}
	for _, w := range []struct {
		page, name string
		pos        int
	}{
		{"ds0220.010.13.8.htm", "Todesfalländerungs-Prozentsatz", 77},
		{"ds0220.010.13.8.htm", "Erlebensfall VS-Änderungs-Prozentsatz", 121},
		{"ds0220.010.9.8.htm", "Todesfalländerungs-Prozentsatz", 80},
	} {
		for year, o := range later {
			rows := ownRows(t, o.pages)
			i := slices.IndexFunc(rows, func(r ownRow) bool { return r.page == w.page && r.part == "8" && r.pos == w.pos })
			if i < 0 || rows[i].name != w.name || rows[i].length != 5 || !strings.Contains(rows[i].remark, "(3,2 Stellen)") {
				t.Errorf("%s of %s at %d: no %q of 5 bytes stating (3,2 Stellen)", w.page, year, w.pos, w.name)
			}
		}
	}
	rows := ownRows(t, realRelease2007(t).pages)
	i := slices.IndexFunc(rows, func(r ownRow) bool { return r.page == "ds0220.010.9.8.htm" && r.part == "8" && r.pos == 133 })
	if i < 0 || rows[i].name != "Jahresrentenänderungs-Prozentsatz" || rows[i].length != 5 || !strings.Contains(rows[i].remark, "(3,2 Stellen)") {
		t.Errorf("no sibling \"Jahresrentenänderungs-Prozentsatz\" of 5 bytes at 133 of 0220.010.9/8 in 2007 that states (3,2 Stellen)")
	}
}

// Every row of the pages of 2007, parsed again by the parser of the tests, is a
// field of the catalog built by the reader (see checkEveryRowIsAFieldOfTheCatalog),
// the two rows listed in the wrong order included: the catalog has them at their
// addresses.
func TestRealRelease2007EveryRowIsAFieldOfTheCatalog(t *testing.T) {
	checkEveryRowIsAFieldOfTheCatalog(t, realRelease2007(t), 4949, gapRows2007)
}

// 0220.030 part 1 of 2007 lists its filler (number 33, 6 bytes at 251) before the
// repetition of the part number (number 32, one byte at 250). In the order of the
// rows the page covers no byte at 250, in the order of the numbers it covers all.
// Measured with the parser of the tests: the rows, the numbers and the addresses.
func TestRealRelease2007ListsTwoRowsOfTheAccidentRecordInTheWrongOrder(t *testing.T) {
	o := realRelease2007(t)
	var rows []ownRow
	for _, r := range ownRows(t, o.pages) {
		if r.page == "ds0220.030.htm" && r.part == "1" && r.nr >= 31 {
			rows = append(rows, r)
		}
	}
	if len(rows) != 3 || rows[0].nr != 31 || rows[1].nr != 33 || rows[2].nr != 32 {
		t.Fatalf("the last rows of 0220.030 part 1 are numbered %v, want 31, 33, 32", []int{rows[0].nr, rows[1].nr, rows[2].nr})
	}
	if rows[1].name != "Leerstellen" || rows[1].pos != 251 || rows[1].length != 6 || rows[2].name != "Satznummernwiederholung" || rows[2].pos != 250 || rows[2].length != 1 {
		t.Errorf("rows 33 and 32 = %+v, %+v; want the filler of 6 bytes at 251 and the repetition at 250", rows[1], rows[2])
	}
	// no other page of any release is out of order, so the reader's rule is measured on this page only
	for rel, dir := range map[string]string{"2009": realRelease2009(t).pages, "2013": realRelease2013(t).pages, "2015": realRelease2015(t).pages, "2018": realRelease2018(t).pages, "2023": realOfficial(t).pages} {
		if n := outOfOrderRows(ownRows(t, dir)); n != 0 {
			t.Errorf("release %s: %d rows are listed after a row with a higher number, want none", rel, n)
		}
	}
	if n := outOfOrderRows(ownRows(t, o.pages)); n != 1 {
		t.Errorf("release 2007: %d rows are listed after a row with a higher number, want 1", n)
	}
	// the catalog has the repetition at 250 as a weak discriminator and the filler behind it
	l, ok := pageLayout(o.data.Layouts, "ds0220.030.htm", "1")
	if !ok {
		t.Fatal("no layout of 0220.030 part 1")
	}
	if f, ok := fieldAt(l, 250); !ok || f.Name != "Satznummernwiederholung" || f.Len != 1 {
		t.Errorf("field at 250 = %+v, want the repetition", f)
	}
	if f, ok := fieldAt(l, 251); !ok || !f.Filler || f.Len != 6 {
		t.Errorf("field at 251 = %+v, want the filler of 6 bytes", f)
	}
}

// outOfOrderRows counts the rows that a page lists after a row of a higher number
// in the same part.
func outOfOrderRows(rows []ownRow) int {
	n := 0
	for i := 1; i < len(rows); i++ {
		if rows[i].page == rows[i-1].page && rows[i].part == rows[i-1].part && rows[i].nr < rows[i-1].nr {
			n++
		}
	}
	return n
}

// The menu of the appendices of 2007 calls Anlage 30 "Risikoart" and its page is
// titled "Risikogruppe_Risikoart" (the page and the menu of 2009 say the longer
// title). No other of the 413 appendices of the six releases differs.
func TestRealOnlyOneMenuTitleOf2007DiffersFromItsPage(t *testing.T) {
	dirs := map[string]string{
		"2007": realRelease2007(t).pages, "2009": realRelease2009(t).pages, "2013": realRelease2013(t).pages,
		"2015": realRelease2015(t).pages, "2018": realRelease2018(t).pages, "2023": realOfficial(t).pages,
	}
	checked := 0
	for rel, dir := range dirs {
		n, differing := menuTitles(t, dir)
		checked += n
		want := []string(nil)
		if rel == "2007" {
			want = []string{"anl30.htm: menu \"Risikoart\", page \"Risikogruppe_Risikoart\""}
		}
		if !slices.Equal(differing, want) {
			t.Errorf("release %s: menu titles that differ from their page: %q, want %q", rel, differing, want)
		}
	}
	if checked != 68+68+68+69+70+70 {
		t.Errorf("%d appendices checked, want 413", checked)
	}
}

// menuTitles compares the title of every appendix in the menu of a directory
// with the title of its page, with patterns of their own: it returns the number of
// appendices and the differences.
func menuTitles(t *testing.T, dir string) (checked int, differing []string) {
	t.Helper()
	menu, err := os.ReadFile(filepath.Join(dir, "anlmenue.html"))
	if err != nil {
		t.Fatal(err)
	}
	title, link := regexp.MustCompile(`Bezeichnung:\s*(?:<[^>]*>\s*)*([^<]+)`), regexp.MustCompile(`href="(anl\d+\.htm)"`)
	for _, row := range ownTR.Split(latin1String(menu), -1) {
		m := link.FindStringSubmatch(row)
		if m == nil {
			continue
		}
		cells := ownTD.Split(row, -1)[1:]
		page, err := os.ReadFile(filepath.Join(dir, m[1]))
		if err != nil || len(cells) < 2 {
			t.Fatalf("%s: %d cells in the menu row, page error %v", m[1], len(cells), err)
		}
		tm := title.FindSubmatch([]byte(latin1String(page)))
		if tm == nil {
			t.Fatalf("%s has no title", m[1])
		}
		checked++
		if menuTitle, pageTitle := ownText(cells[1]), ownText(string(tm[1])); menuTitle != pageTitle {
			differing = append(differing, m[1]+": menu \""+menuTitle+"\", page \""+pageTitle+"\"")
		}
	}
	return checked, differing
}

// menuTitlesDiffering is the number of menu titles of a directory that differ from their page.
func menuTitlesDiffering(t *testing.T, dir string) int {
	t.Helper()
	_, differing := menuTitles(t, dir)
	return len(differing)
}

// The pages of 2007 have the fillers of 2009 where 2013 and later have fields: the
// "Vertragsverbindungsnummer" of 0200 part 2, the copies of the part number at 256 of 0500
// part 1 and 0220.140 part 2, the four fields of life and the "Prozentsatz Vorsorgezuschlag"
// of 0220.020 part 3; and no part 4 of 0220.030, no record type 0220.684. The repetition in
// 0220.030 is at 250 in the four parts it has.
func TestRealRelease2007HasFillersWhereTheLaterReleasesHaveFields(t *testing.T) {
	o := realRelease2007(t)
	rows := ownRows(t, o.pages)
	has := func(page, part string, pos int) (ownRow, bool) {
		i := slices.IndexFunc(rows, func(r ownRow) bool { return r.page == page && r.part == part && r.pos == pos })
		if i < 0 {
			return ownRow{}, false
		}
		return rows[i], true
	}
	for _, c := range []struct {
		page, part string
		pos        int
		length     int
	}{
		{"ds0200.htm", "2", 170, 86}, // 2009 has "Internes Ordnungsmerkmal des VM" there and a filler of 36 at 220
		{"ds0220.020.3.htm", "1", 198, 59},
		{"ds0220.010.2.1.htm", "3", 158, 98},
		{"ds0220.010.9.1.htm", "4", 95, 161},
		{"ds0220.010.48.1.htm", "1", 229, 27},
	} {
		r, ok := has(c.page, c.part, c.pos)
		if !ok || r.name != "Leerstellen" || r.length != c.length {
			t.Errorf("%s part %s at %d: %+v, want a filler of %d bytes", c.page, c.part, c.pos, r, c.length)
		}
	}
	for _, c := range []struct{ page, part string }{{"ds0500.htm", "1"}, {"ds0220.140.htm", "2"}} {
		var last ownRow
		for _, r := range rows {
			if r.page == c.page && r.part == c.part {
				last = r
			}
		}
		if last.name != "Leerstellen" || last.pos+last.length-1 != 256 {
			t.Errorf("%s part %s ends with %+v, want a filler to byte 256", c.page, c.part, last)
		}
	}
	var parts []string
	for _, r := range rows {
		if r.page == "ds0220.030.htm" && r.name == "Satznummernwiederholung" {
			parts = append(parts, r.part+"@"+strconv.Itoa(r.pos))
		}
	}
	if !slices.Equal(parts, []string{"1@250", "3@250", "9@250"}) {
		t.Errorf("repetitions of the part number in 0220.030: %v, want parts 1, 3 and 9 at 250 (no part 4)", parts)
	}
	for _, page := range []string{"ds0220.684.htm", "ds0210.684.htm", "ds0222.030.htm", "ds0230.030.htm"} {
		if _, err := os.Stat(filepath.Join(o.pages, page)); err == nil {
			t.Errorf("%s is a page of 2007", page)
		}
	}
}

// The 100 slots of the header 2.1 of 2007 sit exactly on the rows of 3 bytes of its
// header page (measured with the row parser of the tests), and are those of 2009
// (header 2.2) without the 12 for the record types whose pages 2007 lacks: 0202, the
// three record types of the lines 560, 570 and 684 in 0210 and 0220 each, 0222.030, 0230.030,
// 0342, 0390 and 9951. The places of the others are the same. Two of the rows are plain
// rows without the group marker (the eVB number and the fund record), and no
// slot is named by its title.
func TestRealRelease2007HeaderSlotsAreTheRowsOfThreeBytesAndThoseOf2009ButTwelve(t *testing.T) {
	o07, o09 := realRelease2007(t), realRelease2009(t)
	want := map[string]bool{}
	for _, r := range ownRows(t, o07.pages) {
		if r.page == "ds0001.htm" && r.length == wire.VersionSlotLen {
			want[r.part+"@"+strconv.Itoa(r.pos)] = true
		}
	}
	got := map[string]bool{}
	for _, s := range o07.data.HeaderSlots {
		got[s.Part+"@"+strconv.Itoa(s.Pos)] = true
		if s.HeaderVersion != "2.1" {
			t.Errorf("a slot of header %s, want 2.1", s.HeaderVersion)
		}
	}
	if len(want) != 100 || len(got) != 100 || !maps.Equal(want, got) {
		t.Errorf("the page has %d rows of 3 bytes and the data %d slots; they must be the same 100 places", len(want), len(got))
	}
	if slots, marked := headerSlotRows(t, o07.pages); slots != 100 || slots-marked != 2 {
		t.Errorf("%d rows of 3 bytes of which %d without the marker, want 100 and 2", slots, slots-marked)
	}
	byPlace := func(slots []catalog.HeaderSlotData) map[string]string {
		m := map[string]string{}
		for _, s := range slots {
			m[s.Part+"@"+strconv.Itoa(s.Pos)] = s.RecordType + "." + s.Line
		}
		return m
	}
	m07, m09 := byPlace(o07.data.HeaderSlots), byPlace(o09.data.HeaderSlots)
	var missing []string
	for place, name := range m09 {
		if m07[place] == "" {
			missing = append(missing, name)
		} else if m07[place] != name {
			t.Errorf("place %s: %s in 2007, %s in 2009", place, m07[place], name)
		}
	}
	slices.Sort(missing)
	if wantMissing := []string{"0202.", "0210.560", "0210.570", "0210.684", "0220.560", "0220.570", "0220.684", "0222.030", "0230.030", "0342.", "0390.", "9951."}; !slices.Equal(missing, wantMissing) {
		t.Errorf("slots of 2009 that 2007 lacks: %v, want %v", missing, wantMissing)
	}
	// each of them is a page that 2007 does not have
	for _, name := range missing {
		page := "ds" + strings.TrimSuffix(name, ".")
		if _, err := os.Stat(filepath.Join(o07.pages, page+".htm")); err == nil {
			t.Errorf("2007 has the page %s.htm of a record type that its header has no slot for", page)
		}
	}
}

// The version directory has a column for 2007 (15.05.2007): 136 of the 146 pages
// have a row, and the pages agree with it in every one. 10 pages have no row (the
// 9 pages of the investment fund 550 and 0392) and 9 rows have no page (the same 9 record
// types as in 2009: their lines have no page of that record type); the header is 2.1 in the
// directory too.
func TestRealRelease2007VersionsAgreeWithTheDirectory(t *testing.T) {
	pdf := cached(t, "Versionsverzeichnis.pdf")
	if _, err := exec.LookPath("pdftotext"); err != nil {
		if os.Getenv("GDV_REQUIRE") == "1" {
			t.Fatalf("pdftotext is missing (poppler) and GDV_REQUIRE=1: %v", err)
		}
		t.Skipf("pdftotext is missing (poppler): %v", err)
	}
	tab, err := readDirectory(pdf)
	if err != nil {
		t.Fatal(err)
	}
	rep := compareWithDirectory(releasesOf(t), tab)
	if len(rep.releasesWithoutColumn) != 0 || rep.compared[release2007] != 136 {
		t.Errorf("compared %v, without a column %v; want 136 pages of 2007", rep.compared, rep.releasesWithoutColumn)
	}
	only := map[string]int{}
	for _, d := range rep.differences {
		date, rest, _ := strings.Cut(d, " ")
		if date != release2007 {
			continue
		}
		_, what, _ := strings.Cut(rest, ": ")
		if !strings.HasSuffix(what, "only here") && !strings.HasSuffix(what, "only in the directory") {
			t.Errorf("2007 differs from the directory: %s", d)
		}
		only[what]++
	}
	if only["only here"] != 10 || only["only in the directory"] != 9 {
		t.Errorf("2007: %d pages only here, %d rows only in the directory; want 10 and 9", only["only here"], only["only in the directory"])
	}
}

// releasesOf are the descriptions of the six releases, newest first.
func releasesOf(t *testing.T) []gdvdesc.Description {
	t.Helper()
	return []gdvdesc.Description{realOfficial(t).desc, realRelease2018(t).desc, realRelease2015(t).desc, realRelease2013(t).desc, realRelease2009(t).desc, realRelease2007(t).desc}
}

// Anlage 1 of 2007 lists 126 lines and the column "Gruppe" is empty for every
// one of them (2009: 129 lines, 92 empty, 37 with a text). The handbook of 2007,
// which prints the same database, has no text of any group at all, where the
// handbook of 2009 has the 37 of its pages. 21 lines have a page of their own in
// 0210, 0211, 0220 or 0221 (the 22 of 2009 without 560, 570 and 684, which are new
// there, and 080 and 170, which 2009 words by a group); every other line has no
// records, and never the general ones. All 126 lines
// are lines of the directory of 2009, so the merged catalog has no line that only 2007
// lists.
func TestRealRelease2007DirectoryHasNoGroupAtAll(t *testing.T) {
	o, o09 := realRelease2007(t), realRelease2009(t)
	if len(o.desc.Lines) != 126 || len(o.data.LinesOfBusiness) != 126 {
		t.Errorf("%d lines (%d in the data), want 126", len(o.desc.Lines), len(o.data.LinesOfBusiness))
	}
	for _, e := range o.desc.Lines {
		if strings.TrimSpace(e.Group) != "" {
			t.Errorf("line %s names a group", e.Code)
		}
	}
	withPages := map[string]bool{}
	for _, l := range o.data.Layouts {
		if slices.Contains([]string{"0210", "0211", "0220", "0221"}, l.RecordType) && l.LineOfBusiness != catalog.Fallback {
			withPages[l.LineOfBusiness] = true
		}
	}
	var plain, none []string
	for _, l := range o.data.LinesOfBusiness {
		switch {
		case l.NoLineRecords:
			none = append(none, l.Code)
		case l.Group != "":
			t.Errorf("line %s has the group %s", l.Code, l.Group)
		default:
			plain = append(plain, l.Code)
		}
	}
	slices.Sort(plain)
	wantPlain := []string{"010", "020", "030", "040", "050", "051", "052", "053", "054", "055", "059", "070", "080", "110", "130", "140", "170", "190", "510", "550", "580"}
	if !slices.Equal(plain, wantPlain) || len(none) != 126-len(wantPlain) {
		t.Errorf("lines with records: %v, want %v; without records: %d, want %d", plain, wantPlain, len(none), 126-len(wantPlain))
	}
	for _, code := range plain {
		if !withPages[code] {
			t.Errorf("line %s has records without a page of 0210, 0211, 0220 or 0221", code)
		}
	}
	for _, code := range none {
		if withPages[code] {
			t.Errorf("line %s has pages and yet no records", code)
		}
	}
	for _, code := range []string{"029", "041"} {
		if !slices.Contains(none, code) {
			t.Errorf("line %s of 2007 is not a line without records", code)
		}
	}
	// the lines are those of 2009 that the pages of 2007 list: 126 of 129 (560, 570 and 684 are new in 2009)
	in09 := map[string]bool{}
	for _, e := range o09.desc.Lines {
		in09[e.Code] = true
	}
	for _, e := range o.desc.Lines {
		if !in09[e.Code] {
			t.Errorf("line %s of 2007 is not in the directory of 2009", e.Code)
		}
	}
	var new09 []string
	have := map[string]bool{}
	for _, e := range o.desc.Lines {
		have[e.Code] = true
	}
	for _, e := range o09.desc.Lines {
		if !have[e.Code] {
			new09 = append(new09, e.Code)
		}
	}
	if !slices.Equal(new09, []string{"560", "570", "684"}) {
		t.Errorf("lines that only 2009 lists: %v, want 560, 570 and 684", new09)
	}
	// the handbooks print Anlage 1 with the same database
	for rel, want := range map[string]int{"rel2007_Handbuch_Anl.zip": 0, "rel2009_Handbuch_Anl.zip": 37} {
		text := appendicesText(t, rel)
		if n := strings.Count(html.UnescapeString(text), "Nutzung dieser Sparte"); n != want {
			t.Errorf("the handbook %s has %d group texts, want %d", rel, n, want)
		}
	}
}

// cells0 is the first cell of a row, "" for a row without cells.
func cells0(cells []string) string {
	if len(cells) == 0 {
		return ""
	}
	return cells[0]
}

// The two GDV sample files, read with the catalogs of five and of six releases,
// record by record: adding 2007 moves nothing. Both carry the headers of release
// 2002, whose slots name the versions of 2002 to 2007: of the 25 filled slots in the
// one file and the 12 in the other, 5 and 1 name the version of all six releases and
// 20 and 9 of none; one (0220.054, 2.2) names the version of 2007 and 2009 (it was
// 2009 alone with five releases, and no record of the file has it), one (9952, 1.0)
// that of 2007, 2009, 2013 and 2015 (2009 to 2015 before). No slot names a version
// of 2007 alone, which is why no record moves; in third-party files such slots
// exist and move records (docs/edge-cases.md).
func TestRealSampleFilesDoNotMoveWhen2007IsAdded(t *testing.T) {
	o07, o09, o13, o15, o18, o23 := realRelease2007(t), realRelease2009(t), realRelease2013(t), realRelease2015(t), realRelease2018(t), realOfficial(t)
	catalogOf := func(ds ...catalog.Data) *catalog.Catalog {
		m, err := gdvdesc.Merge(ds...)
		if err != nil {
			t.Fatal(err)
		}
		c, err := catalog.New(m)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	five, six := catalogOf(o09.data, o13.data, o15.data, o18.data, o23.data), catalogOf(o07.data, o09.data, o13.data, o15.data, o18.data, o23.data)
	for file, wantRecords := range map[string]int{"musterdatei_041222.txt": 165, "musterdatei_kfzantrag.txt": 38} {
		a, b := sampleRecords(t, five, file), sampleRecords(t, six, file)
		if len(a) != wantRecords || len(b) != wantRecords {
			t.Fatalf("%s: %d and %d records, want %d", file, len(a), len(b), wantRecords)
		}
		for i := range a {
			if a[i] != b[i] {
				t.Errorf("%s line %d (%s): %+v became %+v", file, a[i].line, a[i].recordType, a[i], b[i])
			}
		}
	}
	dirs := map[string]string{"2007": o07.pages, "2009": o09.pages, "2013": o13.pages, "2015": o15.pages, "2018": o18.pages, "2023": o23.pages}
	for file, want := range map[string]map[string]int{
		"musterdatei_041222.txt":    {"filled": 25, "all": 5, "none": 20},
		"musterdatei_kfzantrag.txt": {"filled": 12, "all": 1, "none": 9, "only 2007+2009": 1, "only 2007+2009+2013+2015": 1},
	} {
		if got := slotCensus(t, file, dirs); !equalCounts(got, want) {
			t.Errorf("%s: filled slots by the releases that have their version = %v, want %v", file, got, want)
		}
	}
}

// Adding 2007 changes the reading of no line: its directory lists 126 lines, all of them
// lines of 2009 too, with no group (so a line that has no page gets no records and not
// the general ones, as with 2009). Records made from the eight general layouts of 0210,
// 0211, 0220 and 0221 with the line set to each of the 129 lines of the directory are read
// alike with five releases and with six: kind, candidates and the issue FallbackUsed.
func TestRealAddingRelease2007ChangesTheReadingOfNoLine(t *testing.T) {
	o07, o09, o13, o15, o18, o23 := realRelease2007(t), realRelease2009(t), realRelease2013(t), realRelease2015(t), realRelease2018(t), realOfficial(t)
	catalogOf := func(ds ...catalog.Data) (*catalog.Catalog, catalog.Data) {
		m, err := gdvdesc.Merge(ds...)
		if err != nil {
			t.Fatal(err)
		}
		c, err := catalog.New(m)
		if err != nil {
			t.Fatal(err)
		}
		return c, m
	}
	five, fiveData := catalogOf(o09.data, o13.data, o15.data, o18.data, o23.data)
	six, _ := catalogOf(o07.data, o09.data, o13.data, o15.data, o18.data, o23.data)
	var general []catalog.LayoutData
	for _, l := range fiveData.Layouts {
		if l.LineOfBusiness == catalog.Fallback && slices.Contains([]string{"0210", "0211", "0220", "0221"}, l.RecordType) {
			general = append(general, l)
		}
	}
	if len(general) != 8 {
		t.Fatalf("%d general layouts, want 8", len(general))
	}
	type outcome struct {
		kind       catalog.ChoiceKind
		candidates int
		fallback   bool
	}
	read := func(c *catalog.Catalog, line string) []outcome {
		var buf bytes.Buffer
		for _, l := range general {
			rec := generated(l, true, true)
			copy(rec[wire.LineOfBusinessPos-1:], line)
			buf.Write(rec)
			buf.WriteString("\n")
		}
		var got []outcome
		for r, err := range gdv.NewReader(&buf, gdv.WithCatalog(c)).Records() {
			if err != nil {
				t.Fatal(err)
			}
			ch := r.Choice()
			got = append(got, outcome{ch.Kind, len(ch.Candidates), slices.ContainsFunc(r.Issues(), func(i gdv.Issue) bool { return i.Kind == gdv.FallbackUsed })})
		}
		return got
	}
	for _, e := range o09.desc.Lines {
		if a, b := read(five, e.Code), read(six, e.Code); !slices.Equal(a, b) {
			t.Errorf("line %s is read differently with 2007: %v, %v", e.Code, a, b)
		}
	}
}

// SPDX-License-Identifier: MIT

package main

import (
	"archive/zip"
	"bytes"
	"fmt"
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

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
	"github.com/schroeer-haren/gdv/internal/gdvhtml"
)

// Release 2005: the pages of rel2005 are the input (they exist on
// gdv-online.de, 144 record pages and 65 appendices) and the version directory the
// counter-check. The counts below were measured with scripts that share no code with
// the builder (Python on the pages, and the row parser of
// real_release2015_test.go); the tests check counts and structure, never values.

const release2005 = "2005-02-16"

var (
	release2005Once sync.Once
	release2005Val  official
	release2005Err  error
)

// realRelease2005 reads the pages of release 2005 once.
func realRelease2005(t *testing.T) *official {
	t.Helper()
	pages := filepath.Dir(cached(t, "rel2005/samenue.html"))
	release2005Once.Do(func() {
		o := official{pages: pages}
		if o.desc, release2005Err = gdvhtml.Read(os.DirFS(pages)); release2005Err != nil {
			return
		}
		if o.data, release2005Err = gdvdesc.Build(o.desc); release2005Err != nil {
			return
		}
		if o.catalog, release2005Err = catalog.New(o.data); release2005Err != nil {
			return
		}
		release2005Val = o
	})
	if release2005Err != nil {
		t.Fatal(release2005Err)
	}
	return &release2005Val
}

func TestRealRelease2005PagesHaveWhatWasMeasured(t *testing.T) {
	o := realRelease2005(t)
	rows, parts, skipped, fillers := pageNumbers(t, o.pages)
	// 4,764 numbered rows in 198 parts (2007: 4,949 in 207); eight rows follow a number that is not the
	// last plus one: the six skipped numbers of 2009 to 2018 (9951 has no page yet) and the two rows of
	// 0220.030 part 1 that the page lists in the wrong order (33 before 32); 190 fillers: 197 rows are named
	// "Leerstellen", and seven of them are in the middle of a part with an empty remark, which makes
	// them fields (2007 and 2009: seven and nine)
	if rows != 4764 || parts != 198 || skipped != 8 || fillers != 190 {
		t.Errorf("rows %d, parts %d, skipped numbers %d, fillers %d; want 4764, 198, 8, 190", rows, parts, skipped, fillers)
	}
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
			if len(cells) != 6 || ownText(cells[1]) != "Leerstellen" || cells0(cells) == "" {
				continue
			}
			named++
			if !strings.Contains(ownText(cells[5]), "Leerstellen") {
				middle++
			}
		}
	}
	if named != 197 || middle != 7 {
		t.Errorf("%d rows named Leerstellen, %d of them without the remark of a filler; want 197 and 7", named, middle)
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
	if len(o.data.Releases) != 1 || o.data.Releases[0].Date != release2005 {
		t.Errorf("releases = %+v, want the one of %s", o.data.Releases, release2005)
	}
	// 144 record pages and 65 appendices (measured on the file names): the two record pages of 2007 that are
	// not there yet are 0230.010 and 0392, and the appendices of 2007 that it lacks are 48, 131 and 132; no
	// page of 2005 is missing in 2007
	for pattern, want := range map[string]int{"ds*.htm": 144, "anl*.htm": 65} {
		files, err := filepath.Glob(filepath.Join(o.pages, pattern))
		if err != nil || len(files) != want {
			t.Errorf("%d pages %s (%v), want %d", len(files), pattern, err, want)
		}
	}
	for _, name := range []string{"ds0230.010.htm", "ds0392.htm", "anl48.htm", "anl131.htm", "anl132.htm"} {
		if _, err := os.Stat(filepath.Join(o.pages, name)); err == nil {
			t.Errorf("%s is a page of 2005", name)
		}
		if _, err := os.Stat(filepath.Join(realRelease2007(t).pages, name)); err != nil {
			t.Errorf("%s is not a page of 2007: %v", name, err)
		}
	}
}

// sevenDirs are the page directories of the seven releases by year.
func sevenDirs(t *testing.T) map[string]string {
	t.Helper()
	return map[string]string{
		"2005": realRelease2005(t).pages, "2007": realRelease2007(t).pages, "2009": realRelease2009(t).pages, "2013": realRelease2013(t).pages,
		"2015": realRelease2015(t).pages, "2018": realRelease2018(t).pages, "2023": realOfficial(t).pages,
	}
}

// The builder accepts four forms of release 2005 that no other release has; each is counted
// against all seven releases with patterns of their own, so that "only 2005" is measured and
// not assumed: the label "Abschnitt:" for the title of a record page (all 144 pages of
// 2005, none of 2007 to 2023, which write "Bezeichnung:"), the label "Anlage:" on the 65
// appendix pages, the title of the two indexes as a paragraph, and 78 group rows of six cells
// (the others have rows of three).
func TestRealOnlyRelease2005HasTheFormsTheBuilderAcceptsFor2005(t *testing.T) {
	sixCells := func(dir string) (n int) {
		files, _ := filepath.Glob(filepath.Join(dir, "ds*.htm"))
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			for _, row := range ownTR.Split(latin1String(b), -1) {
				cells := ownTD.Split(row, -1)[1:]
				if len(cells) == 6 && ownText(cells[0]) == "" && ownText(cells[2]) == "" && ownText(cells[3]) == "" && ownText(cells[4]) == "" {
					n++
				}
			}
		}
		return n
	}
	labeled := func(dir, pattern, label string) (n int) {
		files, _ := filepath.Glob(filepath.Join(dir, pattern))
		for _, f := range files {
			if strings.HasSuffix(f, "anlmenue.html") {
				continue
			}
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			head := latin1String(b)
			if i := strings.Index(head, "Teildatensatz"); i >= 0 {
				head = head[:i]
			}
			if i := strings.Index(head, "Auspr"); i >= 0 {
				head = head[:i]
			}
			for _, cell := range ownTD.Split(head, -1)[1:] {
				if ownText(cell) == label {
					n++
					break
				}
			}
		}
		return n
	}
	paragraphs := func(dir string) (n int) {
		for _, page := range []string{"samenue.html", "anlmenue.html"} {
			b, err := os.ReadFile(filepath.Join(dir, page))
			if err != nil {
				t.Fatal(err)
			}
			n += strings.Count(string(b), `<p class="titelweiss">`)
		}
		return n
	}
	for rel, dir := range sevenDirs(t) {
		pages, appendices := 144, 65
		switch rel {
		case "2007":
			pages, appendices = 146, 68
		case "2009":
			pages, appendices = 158, 68
		case "2013":
			pages, appendices = 160, 68
		case "2015":
			pages, appendices = 161, 69
		case "2018", "2023":
			pages, appendices = 161, 70
		}
		got := map[string]int{
			"Abschnitt": labeled(dir, "ds*.htm", "Abschnitt:"), "Bezeichnung": labeled(dir, "ds*.htm", "Bezeichnung:"),
			"Anlage": labeled(dir, "anl*.htm", "Anlage:"), "Bezeichnung (appendix)": labeled(dir, "anl*.htm", "Bezeichnung:"),
			"paragraph titles": paragraphs(dir), "six cells": sixCells(dir),
		}
		want := map[string]int{"Abschnitt": 0, "Bezeichnung": pages, "Anlage": 0, "Bezeichnung (appendix)": appendices, "paragraph titles": 0, "six cells": 0}
		if rel == "2005" {
			want = map[string]int{"Abschnitt": 144, "Bezeichnung": 0, "Anlage": 65, "Bezeichnung (appendix)": 0, "paragraph titles": 2, "six cells": 78}
		}
		if !equalCounts(got, want) {
			t.Errorf("release %s: %v, want %v", rel, got, want)
		}
	}
}

// The rows of 0220.030 part 1 at the end come in the order 31, 33, 32 in the pages of
// 2007 and 2005, and in no other page of any release: the page
// of 2005 is the second one of the seven.
func TestRealRelease2005ListsTwoRowsOfTheAccidentRecordInTheWrongOrderInThePagesOf2005And2007(t *testing.T) {
	for rel, dir := range sevenDirs(t) {
		want := 0
		if rel == "2005" || rel == "2007" {
			want = 1
		}
		if n := outOfOrderRows(ownRows(t, dir)); n != want {
			t.Errorf("release %s: %d rows listed after a row with a higher number, want %d", rel, n, want)
		}
	}
	o := realRelease2005(t)
	l, ok := pageLayout(o.data.Layouts, "ds0220.030.htm", "1")
	if f, found := fieldAt(l, 250); !ok || !found || f.Name != "Satznummernwiederholung" {
		t.Errorf("field at 250 = %+v, want the repetition", f)
	}
}

// Every row of the pages of 2005, parsed again by the parser of the tests, is a field of the
// catalog built by the builder. The rows that state no decimals (the 16 gap
// rows of 2005: nine of 0211.000, 0221.010.7/8 and 0410 as in 2009, and the seven of 0210.510,
// 0220.020.2 and the life records of group V) are read with 2, and the 15 rows whose
// statement "(10,2 Stellen)" 2007 changed into "(12,0 Stellen)" in the same version of the
// page are read with none (S8, row X): independent of the builder, they are the rows of 2005 that
// state (10,2) for 12 bytes where the page of 2007 of the same part and address and the same
// version states (12,0).
func TestRealRelease2005EveryRowIsAFieldOfTheCatalog(t *testing.T) {
	o := realRelease2005(t)
	o07 := realRelease2007(t)
	rows05, rows07 := ownRows(t, o.pages), ownRows(t, o07.pages)
	readAs := map[string]int{}
	for _, r := range rows05 {
		if r.length != 12 || !strings.Contains(r.remark, "(10,2 Stellen)") {
			continue
		}
		i := slices.IndexFunc(rows07, func(q ownRow) bool { return q.page == r.page && q.part == r.part && q.pos == r.pos && q.length == 12 })
		if i < 0 || !strings.Contains(rows07[i].remark, "(12,0 Stellen)") || ownVersion(t, o.pages, r.page) != ownVersion(t, o07.pages, r.page) {
			continue
		}
		readAs[r.page+"/"+r.part+"/"+strconv.Itoa(r.nr)] = 0
	}
	if len(readAs) != 15 {
		t.Fatalf("%d rows state (10,2 Stellen) in 2005 and (12,0 Stellen) in 2007 in the same version of the page, want 15", len(readAs))
	}
	gaps := map[string]bool{
		"ds0410.htm/1/15": true, "ds0410.htm/1/21": true, "ds0410.htm/1/27": true,
		"ds0221.010.7.8.htm/8/15": true, "ds0221.010.7.8.htm/8/16": true, "ds0221.010.7.8.htm/8/17": true,
		"ds0211.000.htm/1/10": true, "ds0211.000.htm/1/11": true, "ds0211.000.htm/1/12": true,
		"ds0210.510.htm/1/16": true, "ds0210.510.htm/1/18": true, "ds0220.020.2.htm/1/36": true, "ds0220.020.2.htm/1/38": true,
		"ds0220.010.13.8.htm/8/15": true, "ds0220.010.13.8.htm/8/22": true, "ds0220.010.9.8.htm/8/15": true,
	}
	checkEveryRowIsAFieldOfTheCatalog(t, o, 4764, gaps, readAs)
}

// The two sample files of the GDV carry the headers of release 2002 (versions 1.9, 2.0 and
// so on). With 2005 in the catalog they move, for the first time since 2018: 5 of the 165
// records of the bestand file and 21 of the 38 of the motor application. Every one of them
// keeps its part and its kind (all are Certain), and changes its version only: the header
// of the file names a version that only 2005 has among the seven releases (the slot
// of 0211.130 says 1.0, of 0220.130 1.4, of 0221.130 1.0; of 0052 1.0, of 0100 2.0, of 0220.051,
// .052 and .053 2.2, and the header itself 2.0), where the six releases from 2007 on had only
// a guess (the newest). Each moved record is checked against the slot it names, which is
// read from the file and from the header page of 2005 with patterns of their own.
func TestRealSampleFilesMoveOnlyWhere2005HasTheVersionTheirHeaderNames(t *testing.T) {
	o05, o07, o09, o13, o15, o18, o23 := realRelease2005(t), realRelease2007(t), realRelease2009(t), realRelease2013(t), realRelease2015(t), realRelease2018(t), realOfficial(t)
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
	six := catalogOf(o07.data, o09.data, o13.data, o15.data, o18.data, o23.data)
	seven := catalogOf(o05.data, o07.data, o09.data, o13.data, o15.data, o18.data, o23.data)
	dirs := sevenDirs(t)
	headerRows := ownRows(t, o05.pages)
	want := map[string]map[string]int{
		"musterdatei_041222.txt": {"0211.130/1 1.1>1.0": 1, "0220.130/1 1.6>1.4": 2, "0221.130/1 1.1>1.0": 2},
		"musterdatei_kfzantrag.txt": {
			"0001./1 2.5>2.0": 1, "0001./2 2.5>2.0": 1, "0052./1 1.2>1.0": 4, "0100./1 2.3>2.0": 8,
			"0220.051/1 2.5>2.2": 4, "0220.052/1 2.4>2.2": 1, "0220.053/1 2.3>2.2": 2,
		},
	}
	for file, wantMoved := range want {
		a, b := sampleRecords(t, six, file), sampleRecords(t, seven, file)
		if len(a) != len(b) {
			t.Fatalf("%s: %d and %d records", file, len(a), len(b))
		}
		raw, err := os.ReadFile(cached(t, file))
		if err != nil {
			t.Fatal(err)
		}
		headers := map[string]string{}
		for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
			if strings.HasPrefix(line, "0001") && len(line) == catalog.RecordLen {
				headers[line[255:]] = line
			}
		}
		got := map[string]int{}
		for i := range a {
			if a[i] == b[i] {
				continue
			}
			if a[i].kind != catalog.Certain || b[i].kind != catalog.Certain || a[i].layout != b[i].layout || b[i].guessed || !a[i].guessed {
				t.Errorf("%s line %d: %+v became %+v; want the same part and kind, a guess made certain", file, a[i].line, a[i], b[i])
			}
			got[b[i].layout+" "+a[i].version+">"+b[i].version]++
			// the version is the one the header names, and only 2005 has it
			recordType, line := b[i].layout[:4], strings.TrimSuffix(strings.SplitN(b[i].layout[5:], "/", 2)[0], "")
			name := regexp.MustCompile(`\b` + recordType + `\b(?: ` + line + `\b)?`)
			named := false
			for _, r := range headerRows {
				h, ok := headers[r.part]
				if r.page != "ds0001.htm" || r.length != wire.VersionSlotLen || !ok || !name.MatchString(r.name) || (line != "" && !strings.Contains(r.name, line)) {
					continue
				}
				if val := h[r.pos-1 : r.pos-1+wire.VersionSlotLen]; val == b[i].version {
					named = true
					for rel, dir := range dirs {
						if has := newestVersion(t, dir, recordType, line) == val; has != (rel == "2005") {
							t.Errorf("%s line %d: the slot names %s, which release %s has: %t", file, a[i].line, val, rel, has)
						}
					}
				}
			}
			if !named {
				t.Errorf("%s line %d (%s): no slot of the header names %s", file, a[i].line, b[i].layout, b[i].version)
			}
		}
		if !equalCounts(got, wantMoved) {
			t.Errorf("%s: moved records %v, want %v", file, got, wantMoved)
		}
	}
	// counted with the census of the slots: of the 25 filled slots of the one file and the 12 of the
	// other, so many name a version of all seven releases, of none, or of 2005 alone
	for file, wantCensus := range map[string]map[string]int{
		"musterdatei_041222.txt":    {"filled": 25, "all": 5, "none": 17, "only 2005": 3},
		"musterdatei_kfzantrag.txt": {"filled": 12, "all": 1, "none": 3, "only 2005": 6, "only 2005+2007+2009": 1, "only 2005+2007+2009+2013+2015": 1},
	} {
		if got := slotCensus(t, file, dirs); !equalCounts(got, wantCensus) {
			t.Errorf("%s: filled slots by the releases that have their version = %v, want %v", file, got, wantCensus)
		}
	}
}

// Anlage 22 is linked from "Sturmzone" of 0220.140 part 1 ("siehe Anlage 22") and is not
// published in release 2005: the menu does not list it, the pages have no file anl22.htm
// (the server answers 404, checked once by hand), no other release has such a page or such a
// link.
func TestRealRelease2005LinksAnAppendixThatNoReleasePublishes(t *testing.T) {
	linking := map[string]int{}
	for rel, dir := range sevenDirs(t) {
		if _, err := os.Stat(filepath.Join(dir, "anl22.htm")); err == nil {
			t.Errorf("release %s has a page anl22.htm", rel)
		}
		menu, err := os.ReadFile(filepath.Join(dir, "anlmenue.html"))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(menu, []byte("anl22.htm")) {
			t.Errorf("the menu of %s lists Anlage 22", rel)
		}
		files, _ := filepath.Glob(filepath.Join(dir, "ds*.htm"))
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if n := bytes.Count(b, []byte(`href="anl22.htm"`)); n != 0 {
				linking[rel+" "+filepath.Base(f)] += n
			}
		}
	}
	if !equalCounts(linking, map[string]int{"2005 ds0220.140.htm": 1}) {
		t.Errorf("pages that link anl22.htm: %v, want ds0220.140.htm of 2005 once", linking)
	}
	rows := ownRows(t, realRelease2005(t).pages)
	i := slices.IndexFunc(rows, func(r ownRow) bool { return r.page == "ds0220.140.htm" && r.part == "1" && r.name == "Sturmzone" })
	if i < 0 || !strings.Contains(rows[i].remark, "siehe Anlage 22") || rows[i].pos != 140 {
		t.Fatalf("the row of Sturmzone = %+v, want one at 140 that refers to Anlage 22", rows[i])
	}
	l, _ := pageLayout(realRelease2005(t).data.Layouts, "ds0220.140.htm", "1")
	if f, ok := fieldAt(l, 140); !ok || f.Table != "" {
		t.Errorf("the field at 140 = %+v, want none of the table", f)
	}
}

// The 98 slots of the header 2.0 of 2005 sit exactly on the rows of 3 bytes of its header page
// (measured with the row parser of the tests), all of them rows below a group heading (no plain
// row), and are those of 2007 (header 2.1) at the same places without the two whose record types
// 2005 has no page of: the eVB number 0392 and the fund record 0230.010, which 2007 writes as plain rows.
func TestRealRelease2005HeaderSlotsAreTheRowsOfThreeBytesAndThoseOf2007ButTwo(t *testing.T) {
	o05, o07 := realRelease2005(t), realRelease2007(t)
	want := map[string]bool{}
	for _, r := range ownRows(t, o05.pages) {
		if r.page == "ds0001.htm" && r.length == wire.VersionSlotLen {
			want[r.part+"@"+strconv.Itoa(r.pos)] = true
		}
	}
	got := map[string]bool{}
	for _, s := range o05.data.HeaderSlots {
		got[s.Part+"@"+strconv.Itoa(s.Pos)] = true
		if s.HeaderVersion != "2.0" {
			t.Errorf("a slot of header %s, want 2.0", s.HeaderVersion)
		}
	}
	if len(want) != 98 || len(got) != 98 || !maps.Equal(want, got) {
		t.Errorf("the page has %d rows of 3 bytes and the data %d slots; they must be the same 98 places", len(want), len(got))
	}
	if slots, marked := headerSlotRows(t, o05.pages); slots != 98 || slots != marked {
		t.Errorf("%d rows of 3 bytes of which %d with the marker, want 98 of 98", slots, marked)
	}
	byPlace := func(slots []catalog.HeaderSlotData) map[string]string {
		m := map[string]string{}
		for _, s := range slots {
			m[s.Part+"@"+strconv.Itoa(s.Pos)] = s.RecordType + "." + s.Line
		}
		return m
	}
	m05, m07 := byPlace(o05.data.HeaderSlots), byPlace(o07.data.HeaderSlots)
	var missing []string
	for place, name := range m07 {
		if m05[place] == "" {
			missing = append(missing, name)
		} else if m05[place] != name {
			t.Errorf("place %s: %s in 2005, %s in 2007", place, m05[place], name)
		}
	}
	slices.Sort(missing)
	if want := []string{"0230.010", "0392."}; !slices.Equal(missing, want) {
		t.Errorf("slots of 2007 that 2005 lacks: %v, want %v", missing, want)
	}
	for _, name := range missing {
		page := "ds" + strings.TrimSuffix(name, ".")
		if _, err := os.Stat(filepath.Join(o05.pages, page+".htm")); err == nil {
			t.Errorf("2005 has the page %s.htm of a record type that its header has no slot for", page)
		}
	}
}

// The version directory has a column for 2005 (16.02.2005): the pages agree with it in all
// but one of them. 0500 is version 1.1 on the page, in the index and in the
// handbook of 2005, and ".13" in the directory (1.3 in the columns of 2000 to 2002, 1.4 in
// that of 2007); the 9 pages of the investment fund have no row, and 9 rows have no page (the
// same record types as in 2009 and 2007: their lines have no page of them).
func TestRealRelease2005VersionsAgreeWithTheDirectoryExceptOneDamagedRow(t *testing.T) {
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
	rep := compareWithDirectory(releasesOf7(t), tab)
	if len(rep.releasesWithoutColumn) != 0 || rep.compared[release2005] != 135 {
		t.Errorf("compared %v, without a column %v; want 135 pages of 2005", rep.compared, rep.releasesWithoutColumn)
	}
	var mismatch []string
	only := map[string]int{}
	for _, d := range rep.differences {
		date, rest, _ := strings.Cut(d, " ")
		if date != release2005 {
			continue
		}
		name, what, _ := strings.Cut(rest, ": ")
		switch {
		case strings.HasSuffix(what, "only here"), strings.HasSuffix(what, "only in the directory"):
			only[what]++
		default:
			mismatch = append(mismatch, name+": "+what)
		}
	}
	if !slices.Equal(mismatch, []string{"ds0500.htm: 1.1 here, .13 in the directory"}) {
		t.Errorf("2005 differs from the directory at %q, want 0500 alone", mismatch)
	}
	if only["only here"] != 9 || only["only in the directory"] != 9 {
		t.Errorf("2005: %d pages only here, %d rows only in the directory; want 9 and 9", only["only here"], only["only in the directory"])
	}
	// the page, the index and the handbook of 2005 say 1.1 for 0500
	if v := ownVersion(t, realRelease2005(t).pages, "ds0500.htm"); v != "1.1" {
		t.Errorf("0500 of 2005 is version %s, want 1.1", v)
	}
	if hb := handbook2005(t, "Schnittstellenbeschreibung_16_02_05.pdf"); !regexp.MustCompile(`Satzart:\s+0500\s+Abschnitt:\s+Schaden - Informationssatz\s+Version:\s+1\.1`).MatchString(hb) {
		t.Error("the handbook of 2005 does not say 0500 version 1.1")
	}
}

// handbook2005 is the text of a PDF of the package of the handbook and the appendices of 2005.
func handbook2005(t *testing.T, member string) string {
	t.Helper()
	path := cached(t, "official/bestand_rel2005_satzbeschreib.zip")
	if _, err := exec.LookPath("pdftotext"); err != nil {
		if os.Getenv("GDV_REQUIRE") == "1" {
			t.Fatalf("pdftotext is missing (poppler) and GDV_REQUIRE=1: %v", err)
		}
		t.Skipf("pdftotext is missing (poppler): %v", err)
	}
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = zr.Close() }()
	for _, f := range zr.File {
		if f.Name == member {
			return pdfToText(t, f)
		}
	}
	t.Fatalf("the package holds no %s", member)
	return ""
}

// releasesOf7 are the descriptions of the seven releases, newest first.
func releasesOf7(t *testing.T) []gdvdesc.Description {
	t.Helper()
	return append(releasesOf(t), realRelease2005(t).desc)
}

// Anlage 1 of 2005 lists 41 lines, not the 126 of 2007: the lines 010 to 050, 059, 070, 130, 140
// and 190 have pages (0210, 0211, 0220 and 0221) and no row in the directory (the
// handbook of 2005 and the pages agree: the table starts at 051). Every line has a group text, of
// six different kinds ("Kfz" 5, "Feuer-Industrie/Gewerb. Sachversicherung" 16, "Technische
// Versicherung" 7, "nicht einzeln def. Sparten" 11, "Investmentfonds" 1, "Bausparkassen" 1); the
// texts name a family of records and no line. 10 lines have pages of their own and get the records
// of them (051 to 055, 080, 110, 510, 550, 580), the other 31 get none and never the general ones, as
// with 2007. All 41 are lines of 2007, so the merged catalog has no line that only 2005 lists.
func TestRealRelease2005DirectoryHasSixGroupTexts(t *testing.T) {
	o, o07 := realRelease2005(t), realRelease2007(t)
	if len(o.desc.Lines) != 41 || len(o.data.LinesOfBusiness) != 41 {
		t.Errorf("%d lines (%d in the data), want 41", len(o.desc.Lines), len(o.data.LinesOfBusiness))
	}
	texts := map[string]int{}
	for _, e := range o.desc.Lines {
		texts[strings.Join(strings.Fields(e.Group), " ")]++
	}
	wantTexts := map[string]int{
		"Kfz": 5, "Feuer-Industrie/Gewerb. Sachversicherung": 16, "Technische Versicherung": 7, "nicht einzeln def. Sparten": 11, "Investmentfonds": 1, "Bausparkassen": 1,
	}
	if !equalCounts(texts, wantTexts) {
		t.Errorf("group texts = %v, want %v", texts, wantTexts)
	}
	withPages, inDirectory := map[string]bool{}, map[string]bool{}
	for _, l := range o.data.Layouts {
		if slices.Contains([]string{"0210", "0211", "0220", "0221"}, l.RecordType) && l.LineOfBusiness != catalog.Fallback {
			withPages[l.LineOfBusiness] = true
		}
	}
	var plain, none []string
	for _, l := range o.data.LinesOfBusiness {
		inDirectory[l.Code] = true
		switch {
		case l.Group != "":
			t.Errorf("line %s has the group %s", l.Code, l.Group)
		case l.NoLineRecords:
			none = append(none, l.Code)
		default:
			plain = append(plain, l.Code)
		}
	}
	slices.Sort(plain)
	if want := []string{"051", "052", "053", "054", "055", "080", "110", "510", "550", "580"}; !slices.Equal(plain, want) || len(none) != 31 {
		t.Errorf("lines with records: %v, want %v; without records: %d, want 31", plain, want, len(none))
	}
	for _, code := range plain {
		if !withPages[code] {
			t.Errorf("line %s has records without a page", code)
		}
	}
	for _, code := range none {
		if withPages[code] {
			t.Errorf("line %s has pages and yet no records", code)
		}
	}
	var unlisted []string
	for code := range withPages {
		if !inDirectory[code] {
			unlisted = append(unlisted, code)
		}
	}
	slices.Sort(unlisted)
	if want := []string{"010", "020", "030", "040", "050", "059", "070", "130", "140", "170", "190"}; !slices.Equal(unlisted, want) {
		t.Errorf("lines with pages and no row in the directory: %v, want %v", unlisted, want)
	}
	in07 := map[string]bool{}
	for _, e := range o07.desc.Lines {
		in07[e.Code] = true
	}
	for _, e := range o.desc.Lines {
		if !in07[e.Code] {
			t.Errorf("line %s of 2005 is not in the directory of 2007", e.Code)
		}
	}
	// the same directory in the handbook
	hb := handbook2005(t, "anlagen_16_02_05.pdf")
	i := strings.Index(hb, "Schlüssel   Beschreibung")
	if i < 0 || !regexp.MustCompile(`(?m)^051\s+Kfz-Haftpflicht`).MatchString(hb[i:i+3000]) {
		t.Error("Anlage 1 of the handbook of 2005 does not start at 051")
	}
}

// The second source of group V of S8 for 2005: for each of the seven rows of 0210.510, 0220.020.2 and
// the life records the pages of 2005 state no decimals, and the page of 2009 states "(3,2 Stellen)" in the same
// field or the field refers to one of the part that does (the same check as for 2007).
func TestRealRelease2009StatesTheDecimalsOfTheGroupVRowsOf2005(t *testing.T) {
	rows05, rows09 := ownRows(t, realRelease2005(t).pages), ownRows(t, realRelease2009(t).pages)
	find := func(rows []ownRow, page, part, name string) (ownRow, bool) {
		for _, r := range rows {
			if r.page == page && r.part == part && r.name == name {
				return r, true
			}
		}
		return ownRow{}, false
	}
	keys := []string{"ds0210.510.htm/1/16", "ds0210.510.htm/1/18", "ds0220.020.2.htm/1/36", "ds0220.020.2.htm/1/38", "ds0220.010.13.8.htm/8/15", "ds0220.010.13.8.htm/8/22", "ds0220.010.9.8.htm/8/15"}
	for _, key := range keys {
		f := strings.Split(key, "/")
		nr, _ := strconv.Atoi(f[2])
		var r05 ownRow
		for _, r := range rows05 {
			if r.page == f[0] && r.part == f[1] && r.nr == nr {
				r05 = r
			}
		}
		if r05.name == "" || ownDecimals.MatchString(r05.remark) {
			t.Errorf("%s of 2005 = %+v, want a row that states no decimals", key, r05)
			continue
		}
		r09, ok := find(rows09, f[0], f[1], r05.name)
		if !ok {
			t.Errorf("%s: 2009 has no row %q", key, r05.name)
			continue
		}
		if strings.Contains(r09.remark, "(3,2 Stellen)") {
			continue
		}
		m := ownReference.FindStringSubmatch(r09.remark)
		if m == nil {
			t.Errorf("%s %q of 2009 states neither (3,2 Stellen) nor a reference: %q", key, r09.name, r09.remark)
			continue
		}
		if ref, ok := find(rows09, f[0], f[1], m[1]); !ok || !strings.Contains(ref.remark, "(3,2 Stellen)") {
			t.Errorf("%s %q of 2009 refers to %q, which does not state (3,2 Stellen): %+v", key, r09.name, m[1], ref)
		}
	}
}

// The seven releases in one catalog: 657 layouts (the 578 of six releases and the 79 that only
// 2005 has: independent count of record type, line, subtype, part and version over the pages
// of the seven releases), the same 129 lines of business, 654 header slots (556 + 98), 7 releases, and the layout of 0220.140 part 2 in 1.5 as before.
func TestRealMergedCatalogHasSevenReleases(t *testing.T) {
	o05, o07, o09, o13, o15, o18, o23 := realRelease2005(t), realRelease2007(t), realRelease2009(t), realRelease2013(t), realRelease2015(t), realRelease2018(t), realOfficial(t)
	merged, err := gdvdesc.Merge(o05.data, o07.data, o09.data, o13.data, o15.data, o18.data, o23.data)
	if err != nil {
		t.Fatal(err)
	}
	c, err := catalog.New(merged)
	if err != nil {
		t.Fatal(err)
	}
	if len(merged.Layouts) != 659 || len(slices.Collect(c.Layouts())) != 657 {
		t.Errorf("%d layouts in the data, %d in the catalog, want 659 and 657 (578 + 79; 9952 part 1 in 1.0 and 0220.140 part 2 in 1.5 come with two descriptions that differ by filler and field)", len(merged.Layouts), len(slices.Collect(c.Layouts())))
	}
	twice := map[string]int{}
	for _, l := range merged.Layouts {
		twice[layoutIdentityOf(l)]++
	}
	var doubled []string
	for k, n := range twice {
		if n > 1 {
			doubled = append(doubled, k)
		}
	}
	slices.Sort(doubled)
	if !slices.Equal(doubled, []string{"0220|140|2|1.5|2", "9952||1|1.0|"}) {
		t.Errorf("layouts described twice: %q, want 0220.140 part 2 in 1.5 and 9952 part 1 in 1.0", doubled)
	}
	identities := func(ds ...catalog.Data) map[string]bool {
		have := map[string]bool{}
		for _, d := range ds {
			for _, l := range d.Layouts {
				have[layoutIdentityOf(l)] = true
			}
		}
		return have
	}
	have, n := identities(o07.data, o09.data, o13.data, o15.data, o18.data, o23.data), 0
	for _, l := range o05.data.Layouts {
		if !have[layoutIdentityOf(l)] {
			n++
		}
	}
	if n != 79 {
		t.Errorf("%d layouts only of 2005, want 79", n)
	}
	if len(merged.LinesOfBusiness) != 129 {
		t.Errorf("%d lines of business, want 129 (no line only 2005 lists)", len(merged.LinesOfBusiness))
	}
	if len(merged.HeaderSlots) != 654 {
		t.Errorf("%d header slots, want 654 (556 + 98)", len(merged.HeaderSlots))
	}
	var dates []string
	for _, r := range merged.Releases {
		dates = append(dates, r.Date)
	}
	if !slices.Equal(dates, []string{"2023-12-01", "2018-07-01", "2015-06-01", "2013-07-01", "2009-11-01", "2007-05-15", "2005-02-16"}) {
		t.Errorf("releases = %v, newest first", dates)
	}
	// every layout is found by a record made from it
	for _, ld := range merged.Layouts {
		ch := c.Choose(catalog.Header{}, generated(ld, true, true))
		if ch.Kind != catalog.Certain || ch.Layout.RecordType() != ld.RecordType || ch.Layout.LineOfBusiness() != ld.LineOfBusiness || ch.Layout.Part() != ld.Part {
			t.Errorf("a record of %s.%s/%s v%s is %v with part %v", ld.RecordType, ld.LineOfBusiness, ld.Part, ld.Version, ch.Kind, ch.Layout)
		}
	}
}

// The command writes the catalog of the seven releases in
// the date order of the releases, whatever the order of its arguments.
func TestRealRunWritesTheCatalogOfSevenReleases(t *testing.T) {
	var args []string
	for _, o := range []*official{realRelease2005(t), realRelease2007(t), realRelease2009(t), realRelease2013(t), realRelease2015(t), realRelease2018(t), realOfficial(t)} {
		args = append(args, "-html", o.pages)
	}
	to := filepath.Join(t.TempDir(), "catalog.gdv")
	code, out, errOut := invoke(t, nil, append([]string{"-to", to}, args...)...)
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
	fields := 0
	for l := range c.Layouts() {
		fields += len(slices.Collect(l.Fields()))
	}
	want := fmt.Sprintf("gdvcatalog: wrote %s: 657 layouts, %d fields, 228 tables, 129 lines of business, 7 releases, 654 header slots", to, fields)
	if !slices.Contains(strings.Split(out, "\n"), want) {
		t.Errorf("stdout has no line %q", want)
	}
}

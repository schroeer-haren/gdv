// SPDX-License-Identifier: MIT

package main

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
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

// Release 2013: the pages of rel2013 are the input and the version
// directory the counter-check. The counts below were measured with scripts that
// share no code with the builder (Python on the pages, and the row parser of
// real_release2015_test.go); the tests check counts and structure, never values.

const release2013 = "2013-07-01"

var (
	release2013Once sync.Once
	release2013Val  official
	release2013Err  error
)

// realRelease2013 reads the pages of release 2013 once.
func realRelease2013(t *testing.T) *official {
	t.Helper()
	pages := filepath.Dir(cached(t, "rel2013/samenue.html"))
	release2013Once.Do(func() {
		o := official{pages: pages}
		if o.desc, release2013Err = gdvhtml.Read(os.DirFS(pages)); release2013Err != nil {
			return
		}
		if o.data, release2013Err = gdvdesc.Build(o.desc); release2013Err != nil {
			return
		}
		if o.catalog, release2013Err = catalog.New(o.data); release2013Err != nil {
			return
		}
		release2013Val = o
	})
	if release2013Err != nil {
		t.Fatal(release2013Err)
	}
	return &release2013Val
}

func TestRealRelease2013PagesHaveWhatWasMeasured(t *testing.T) {
	o := realRelease2013(t)
	rows, parts, skipped, fillers := pageNumbers(t, o.pages)
	// 5,537 numbered rows in 231 parts (2015: 5,578 in 232, 2023: 5,623 in 232): the page
	// of 0225.010 is not there yet; seven rows follow a skipped number, the same
	// seven as in 2015 and 2018; 222 fillers
	if rows != 5537 || parts != 231 || skipped != 7 || fillers != 222 {
		t.Errorf("rows %d, parts %d, skipped numbers %d, fillers %d; want 5537, 231, 7, 222", rows, parts, skipped, fillers)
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
	if len(o.data.Releases) != 1 || o.data.Releases[0].Date != release2013 {
		t.Errorf("releases = %+v, want the one of %s", o.data.Releases, release2013)
	}
	// 160 record pages (no ds0225.010.htm) and 68 appendices (no anl100.htm and anl133.htm)
	for pattern, want := range map[string]int{"ds*.htm": 160, "anl*.htm": 68} {
		files, err := filepath.Glob(filepath.Join(o.pages, pattern))
		if err != nil || len(files) != want {
			t.Errorf("%d pages %s (%v), want %d", len(files), pattern, err, want)
		}
	}
}

// Every row of the pages of 2013, parsed again by the parser of the tests, is a
// field of the catalog built by the builder (see checkEveryRowIsAFieldOfTheCatalog).
func TestRealRelease2013EveryRowIsAFieldOfTheCatalog(t *testing.T) {
	o := realRelease2013(t)
	checkEveryRowIsAFieldOfTheCatalog(t, o, 5537, gapRows)
	// the one row whose remark states two decimals: the catalog has the first
	// statement's (10,2 Stellen), which the page of 2015 has
	rows := ownRows(t, o.pages)
	i := slices.IndexFunc(rows, func(r ownRow) bool { return r.page == "ds0230.140.htm" && r.part == "1" && r.nr == 13 })
	if i < 0 || disputedRows(rows) != 1 || !strings.Contains(rows[i].remark, "(10,2 Stellen)") || !strings.Contains(rows[i].remark, "(12,0 Stellen)") {
		t.Fatalf("the disputed row is not 0230.140 part 1 row 13 or not the only one")
	}
	l, _ := pageLayout(o.data.Layouts, "ds0230.140.htm", "1")
	if f, ok := fieldAt(l, rows[i].pos); !ok || f.Decimals != 2 || f.Len != 12 {
		t.Errorf("the field of the disputed row = %+v, want 12 bytes with 2 decimals", f)
	}
}

// What releases 2009 and 2013 do differently, seen by the independent parser:
// the repetition of the part number in 0220.030 part 4 at 250 as in 2015 (2018 and
// 2023: 249); the field "Vertragsverbindungsnummer" of 0200 part 2 with 17 bytes
// (35 from 2015 on, none in 2009); "Bauartklasse" of 0220.140 part 1 a number (AN
// from 2018); no field "Anteil an den Bewertungsreserven"; and the copy of the part
// number at 256 of 0500 part 1 and 0220.140 part 2, which 2013 names "Satznummer"
// like the number itself (the later releases "Satznummer40" and "Satznummer38";
// 2009 has none).
func TestRealRelease2013HasWhatDiffersFromTheLaterReleases(t *testing.T) {
	type observed struct {
		repetition int    // position of "Satznummernwiederholung" in 0220.030 part 4
		verbindung int    // bytes of "Vertragsverbindungsnummer" in 0200 part 2
		bauart     string // kind of "Bauartklasse" in 0220.140 part 1
		reserves   int    // rows named "Anteil an den Bewertungsreserven"
		copy500    string // name of the field at 256 of 0500 part 1
		copy140    string // name of the field at 256 of 0220.140 part 2
	}
	want := map[string]observed{
		"2007": {0, 0, "N", 0, "", ""}, // no part 4 of 0220.030 yet
		"2009": {250, 0, "N", 0, "", ""},
		"2013": {250, 17, "N", 0, "Satznummer", "Satznummer"},
		"2015": {250, 35, "N", 0, "Satznummer40", "Satznummer38"},
		"2018": {249, 35, "AN", 3, "Satznummer40", "Satznummer38"},
		"2023": {249, 35, "AN", 3, "Satznummer40", "Satznummer38"},
	}
	dirs := map[string]string{"2007": realRelease2007(t).pages, "2009": realRelease2009(t).pages, "2013": realRelease2013(t).pages, "2015": realRelease2015(t).pages, "2018": realRelease2018(t).pages, "2023": realOfficial(t).pages}
	for rel, dir := range dirs {
		var got observed
		for _, r := range ownRows(t, dir) {
			switch {
			case r.page == "ds0220.030.htm" && r.part == "4" && r.name == "Satznummernwiederholung":
				got.repetition = r.pos
			case r.page == "ds0200.htm" && r.part == "2" && r.name == "Vertragsverbindungsnummer":
				got.verbindung = r.length
			case r.page == "ds0220.140.htm" && r.part == "1" && r.name == "Bauartklasse":
				got.bauart = r.kind
			case r.name == "Anteil an den Bewertungsreserven":
				got.reserves++
			case r.page == "ds0500.htm" && r.part == "1" && r.pos == 256:
				got.copy500 = r.name
			case r.page == "ds0220.140.htm" && r.part == "2" && r.pos == 256:
				got.copy140 = r.name
			}
		}
		if got != want[rel] {
			t.Errorf("release %s: %+v, want %+v", rel, got, want[rel])
		}
	}
}

// Every part with a "Satznummernwiederholung" or a copy of the part number at
// 256 has its weak discriminator in the catalog of every release: a supplement
// that is not read in a release would lose it without a word (the rows of S2 for
// 2015 once did for 2013, and part 4 of 0220.030 for 2009). Seven parts in every
// release but 2009, which has no copy at 256 and five parts, and 2007, which has no part 4
// of 0220.030 and four.
func TestRealEveryRepetitionOfThePartNumberIsAWeakDiscriminatorInEveryRelease(t *testing.T) {
	releases := map[string]*official{"2007": realRelease2007(t), "2009": realRelease2009(t), "2013": realRelease2013(t), "2015": realRelease2015(t), "2018": realRelease2018(t), "2023": realOfficial(t)}
	for rel, o := range releases {
		want := map[string]int{} // part -> position of the repetition or copy
		for _, r := range ownRows(t, o.pages) {
			isCopy := r.pos == 256 && strings.HasPrefix(r.name, "Satznummer") && (r.page == "ds0500.htm" && r.part == "1" || r.page == "ds0220.140.htm" && r.part == "2")
			if r.name == "Satznummernwiederholung" || isCopy {
				rt, line, _ := pageAddress(r.page)
				want[rt+"."+line+"/"+r.part] = r.pos
			}
		}
		got := map[string]int{}
		for _, l := range o.data.Layouts {
			for _, d := range l.Discriminators {
				if d.Weak && d.Values[0] == l.Part { // the "X" of S4 is no repetition
					got[l.RecordType+"."+l.LineOfBusiness+"/"+l.Part] = d.Pos
				}
			}
		}
		parts := map[string]int{"2007": 4, "2009": 5}[rel]
		if parts == 0 {
			parts = 7
		}
		if !maps.Equal(got, want) || len(want) != parts {
			t.Errorf("release %s: weak discriminators of repetitions and copies %v, want those of the rows %v (%d parts)", rel, got, want, parts)
		}
	}
}

// The 114 slots of the header 2.3 of 2013 sit exactly on the rows of 3 bytes of
// its header page (measured with the row parser of the tests, which knows nothing
// of slots or markers), and name the same record types and lines as the slots of
// 2015 and 2018 (header 2.4), except the slot of 0225.010, which 2013 does not
// have: ten of them are plain rows, three of those without the line that the
// slot of 2015 has from its heading ("Fondsdatensatz - Leben 0230" is 0230.010).
func TestRealRelease2013HeaderSlotsAreTheRowsOfThreeBytesAndThoseOf2015ButOne(t *testing.T) {
	o13, o15 := realRelease2013(t), realRelease2015(t)
	want := map[string]bool{}
	for _, r := range ownRows(t, o13.pages) {
		if r.page == "ds0001.htm" && r.length == wire.VersionSlotLen {
			want[r.part+"@"+strconv.Itoa(r.pos)] = true
		}
	}
	got := map[string]bool{}
	for _, s := range o13.data.HeaderSlots {
		got[s.Part+"@"+strconv.Itoa(s.Pos)] = true
		if s.HeaderVersion != "2.3" {
			t.Errorf("a slot of header %s, want 2.3", s.HeaderVersion)
		}
	}
	if len(want) != 114 || len(got) != 114 || !maps.Equal(want, got) {
		t.Errorf("the page has %d rows of 3 bytes and the data %d slots; they must be the same 114 places", len(want), len(got))
	}
	byPlace := func(slots []catalog.HeaderSlotData) map[string]string {
		m := map[string]string{}
		for _, s := range slots {
			m[s.Part+"@"+strconv.Itoa(s.Pos)] = s.RecordType + "." + s.Line
		}
		return m
	}
	m13, m15 := byPlace(o13.data.HeaderSlots), byPlace(o15.data.HeaderSlots)
	delete(m15, "3@144") // Leben/Rente-Leistungsarten, 0225.010
	if !maps.Equal(m13, m15) {
		t.Errorf("the slots of 2013 name other record types or lines than those of 2015: %v, %v", m13, m15)
	}
}

// The version directory has a column for 2013: 149 of the 160 pages have a row,
// and the pages agree with it in every one: 2013 has no difference at all, unlike
// 2015 (0220.190 and 0250.190 differ there). 11 pages have no row (the 9 pages of
// investment funds, whose rows have no line code in the text layer, and 0220.570
// and 0220.684), and 9 rows have no page. The page 0230.010, which the directory
// ends in 2015, is in the column of 2013 and agrees; 0225.010 has no page.
func TestRealRelease2013VersionsAgreeWithTheDirectory(t *testing.T) {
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
	rep := compareWithDirectory([]gdvdesc.Description{realOfficial(t).desc, realRelease2018(t).desc, realRelease2015(t).desc, realRelease2013(t).desc}, tab)
	if len(rep.releasesWithoutColumn) != 0 || rep.compared[release2013] != 149 {
		t.Errorf("compared %v, without a column %v; want 149 pages of 2013", rep.compared, rep.releasesWithoutColumn)
	}
	only := map[string]int{}
	for _, d := range rep.differences {
		date, rest, _ := strings.Cut(d, " ")
		if date != release2013 {
			continue
		}
		_, what, _ := strings.Cut(rest, ": ")
		if !strings.HasSuffix(what, "only here") && !strings.HasSuffix(what, "only in the directory") {
			t.Errorf("2013 differs from the directory: %s", d)
		}
		only[what]++
	}
	if only["only here"] != 11 || only["only in the directory"] != 9 {
		t.Errorf("2013: %d pages only here, %d rows only in the directory; want 11 and 9", only["only here"], only["only in the directory"])
	}
}

// The two GDV sample files, read with the catalogs of three and of four
// releases, record by record: adding 2013 moves nothing. Both carry the headers
// of release 2002 (the header names itself 1.9 or 2.0), whose slots name the
// versions of 2002 to 2007: of the 25 filled slots in the one file and the 12 in
// the other, 5 and 1 name the version of all four releases, 20 and 10 of none
// (older than 2013), and one (9952, 1.0) of 2013 and 2015, which the catalog of
// three releases already read as 1.0; no slot names a version that only 2013 has.
func TestRealSampleFilesDoNotMoveWhen2013IsAdded(t *testing.T) {
	o13, o15, o18, o23 := realRelease2013(t), realRelease2015(t), realRelease2018(t), realOfficial(t)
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
	three, four := catalogOf(o15.data, o18.data, o23.data), catalogOf(o13.data, o15.data, o18.data, o23.data)
	for file, wantRecords := range map[string]int{"musterdatei_041222.txt": 165, "musterdatei_kfzantrag.txt": 38} {
		a, b := sampleRecords(t, three, file), sampleRecords(t, four, file)
		if len(a) != wantRecords || len(b) != wantRecords {
			t.Fatalf("%s: %d and %d records, want %d", file, len(a), len(b), wantRecords)
		}
		for i := range a {
			if a[i] != b[i] {
				t.Errorf("%s line %d (%s): %+v became %+v", file, a[i].line, a[i].recordType, a[i], b[i])
			}
		}
	}
	dirs := map[string]string{"2013": o13.pages, "2015": o15.pages, "2018": o18.pages, "2023": o23.pages}
	for file, want := range map[string]map[string]int{
		"musterdatei_041222.txt":    {"filled": 25, "all": 5, "none": 20},
		"musterdatei_kfzantrag.txt": {"filled": 12, "all": 1, "none": 10, "only 2013+2015": 1},
	} {
		if got := slotCensus(t, file, dirs); !equalCounts(got, want) {
			t.Errorf("%s: filled slots by the releases that have their version = %v, want %v", file, got, want)
		}
	}
}

// Every layout of 2013 knows the version of the page it was read from, which is never newer than the version of its record type.
func TestRealRelease2013LayoutsCarryTheVersionOfTheirPage(t *testing.T) {
	o := realRelease2013(t)
	checkPageVersions(t, o.desc)
}

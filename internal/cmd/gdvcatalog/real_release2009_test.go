// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"html"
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

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
	"github.com/schroeer-haren/gdv/internal/gdvhtml"
)

// Release 2009: the pages of rel2009 are the input and the version
// directory the counter-check. The counts below were measured with scripts that
// share no code with the builder (Python on the pages, and the row parser of
// real_release2015_test.go); the tests check counts and structure, never values.

const release2009 = "2009-11-01"

var (
	release2009Once sync.Once
	release2009Val  official
	release2009Err  error
)

// realRelease2009 reads the pages of release 2009 once.
func realRelease2009(t *testing.T) *official {
	t.Helper()
	pages := filepath.Dir(cached(t, "rel2009/samenue.html"))
	release2009Once.Do(func() {
		o := official{pages: pages}
		if o.desc, release2009Err = gdvhtml.Read(os.DirFS(pages)); release2009Err != nil {
			return
		}
		if o.data, release2009Err = gdvdesc.Build(o.desc); release2009Err != nil {
			return
		}
		if o.catalog, release2009Err = catalog.New(o.data); release2009Err != nil {
			return
		}
		release2009Val = o
	})
	if release2009Err != nil {
		t.Fatal(release2009Err)
	}
	return &release2009Val
}

func TestRealRelease2009PagesHaveWhatWasMeasured(t *testing.T) {
	o := realRelease2009(t)
	rows, parts, skipped, fillers := pageNumbers(t, o.pages)
	// 5,462 numbered rows in 229 parts (2013: 5,537 in 231): seven rows follow a
	// skipped number, the same seven as in 2013 to 2018; 220 fillers
	if rows != 5462 || parts != 229 || skipped != 7 || fillers != 220 {
		t.Errorf("rows %d, parts %d, skipped numbers %d, fillers %d; want 5462, 229, 7, 220", rows, parts, skipped, fillers)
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
	if len(o.data.Releases) != 1 || o.data.Releases[0].Date != release2009 {
		t.Errorf("releases = %+v, want the one of %s", o.data.Releases, release2009)
	}
	// 158 record pages and 68 appendices (measured on the file names)
	for pattern, want := range map[string]int{"ds*.htm": 158, "anl*.htm": 68} {
		files, err := filepath.Glob(filepath.Join(o.pages, pattern))
		if err != nil || len(files) != want {
			t.Errorf("%d pages %s (%v), want %d", len(files), pattern, err, want)
		}
	}
}

// Every row of the pages of 2009, parsed again by the parser of the tests, is a
// field of the catalog built by the builder (see checkEveryRowIsAFieldOfTheCatalog).
// The rows that state no decimals (S8 reads them as 2) are nine here: the
// fields of 0410, 0221.010.7/8 and 0211.000; the one of 0220.684/2 has no decimals stated (unstatedRows).
func TestRealRelease2009EveryRowIsAFieldOfTheCatalog(t *testing.T) {
	checkEveryRowIsAFieldOfTheCatalog(t, realRelease2009(t), 5462, gapRows2009)
}

// The 2009 pages have fillers where 2013 has "Vertragsverbindungsnummer" (0200
// part 2: 36 bytes of filler at 220), the copies of the part number at 256 of 0500
// part 1 and 0220.140 part 2, the four fields of life that came in 2013 and the
// "Prozentsatz Vorsorgezuschlag" of 0220.020 part 3; the repetition of the part
// number in 0220.030 part 4 is at 250 like in 2013 and 2015.
func TestRealRelease2009HasFillersWhereTheLaterReleasesHaveFields(t *testing.T) {
	o := realRelease2009(t)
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
		{"ds0200.htm", "2", 220, 36},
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
	for _, c := range []struct {
		page, part string
	}{{"ds0500.htm", "1"}, {"ds0220.140.htm", "2"}} {
		if r, ok := has(c.page, c.part, 256); ok && r.name != "Leerstellen" {
			t.Errorf("%s part %s has the field %q at 256, want none (the copy is there since 2013)", c.page, c.part, r.name)
		}
	}
	// 0500 part 1 ends in a filler, 0220.140 part 2 too: nothing sits at 256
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
}

// The 112 slots of the header 2.2 of 2009 sit exactly on the rows of 3 bytes of
// its header page (measured with the row parser of the tests), and name the same
// record types and lines as the slots of 2013 (header 2.3) except two: 2009 has
// no slot for W-AKZ (0230.050, at 138) and none for the linked buildings
// (0230.140, at 141): both come with the two record pages in 2013. Eight of them
// are plain rows, three of those without a line.
func TestRealRelease2009HeaderSlotsAreTheRowsOfThreeBytesAndThoseOf2013ButTwo(t *testing.T) {
	o09, o13 := realRelease2009(t), realRelease2013(t)
	want := map[string]bool{}
	for _, r := range ownRows(t, o09.pages) {
		if r.page == "ds0001.htm" && r.length == wire.VersionSlotLen {
			want[r.part+"@"+strconv.Itoa(r.pos)] = true
		}
	}
	got := map[string]bool{}
	for _, s := range o09.data.HeaderSlots {
		got[s.Part+"@"+strconv.Itoa(s.Pos)] = true
		if s.HeaderVersion != "2.2" {
			t.Errorf("a slot of header %s, want 2.2", s.HeaderVersion)
		}
	}
	if len(want) != 112 || len(got) != 112 || !maps.Equal(want, got) {
		t.Errorf("the page has %d rows of 3 bytes and the data %d slots; they must be the same 112 places", len(want), len(got))
	}
	byPlace := func(slots []catalog.HeaderSlotData) map[string]string {
		m := map[string]string{}
		for _, s := range slots {
			m[s.Part+"@"+strconv.Itoa(s.Pos)] = s.RecordType + "." + s.Line
		}
		return m
	}
	m09, m13 := byPlace(o09.data.HeaderSlots), byPlace(o13.data.HeaderSlots)
	delete(m13, "3@138")
	delete(m13, "3@141")
	if !maps.Equal(m09, m13) {
		t.Errorf("the slots of 2009 name other record types or lines than those of 2013: %v, %v", m09, m13)
	}
}

// The version directory has a column for 2009: 146 of the 158 pages have a row,
// and the pages agree with it in every one. 12 pages have no row (the 9 pages of
// investment funds, 0220.570, 0220.684 and 0392), and 9 rows have no page (the
// same 9 record types as in 2013).
func TestRealRelease2009VersionsAgreeWithTheDirectory(t *testing.T) {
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
	rep := compareWithDirectory([]gdvdesc.Description{realOfficial(t).desc, realRelease2018(t).desc, realRelease2015(t).desc, realRelease2013(t).desc, realRelease2009(t).desc}, tab)
	if len(rep.releasesWithoutColumn) != 0 || rep.compared[release2009] != 146 {
		t.Errorf("compared %v, without a column %v; want 146 pages of 2009", rep.compared, rep.releasesWithoutColumn)
	}
	only := map[string]int{}
	for _, d := range rep.differences {
		date, rest, _ := strings.Cut(d, " ")
		if date != release2009 {
			continue
		}
		_, what, _ := strings.Cut(rest, ": ")
		if !strings.HasSuffix(what, "only here") && !strings.HasSuffix(what, "only in the directory") {
			t.Errorf("2009 differs from the directory: %s", d)
		}
		only[what]++
	}
	if only["only here"] != 12 || only["only in the directory"] != 9 {
		t.Errorf("2009: %d pages only here, %d rows only in the directory; want 12 and 9", only["only here"], only["only in the directory"])
	}
}

// The two GDV sample files, read with the catalogs of four and of five
// releases, record by record: adding 2009 moves nothing. Both carry the headers
// of release 2002, whose slots name the versions of 2002 to 2007: of the 25
// filled slots in the one file and the 12 in the other, 5 and 1 name the version of
// all five releases, 20 and 9 of none, one (9952, 1.0) of 2009, 2013 and 2015, and
// one (0220.054, 2.2) of 2009 alone: the file has no record of 0220.054, so the
// version is not used.
func TestRealSampleFilesDoNotMoveWhen2009IsAdded(t *testing.T) {
	o09, o13, o15, o18, o23 := realRelease2009(t), realRelease2013(t), realRelease2015(t), realRelease2018(t), realOfficial(t)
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
	four, five := catalogOf(o13.data, o15.data, o18.data, o23.data), catalogOf(o09.data, o13.data, o15.data, o18.data, o23.data)
	for file, wantRecords := range map[string]int{"musterdatei_041222.txt": 165, "musterdatei_kfzantrag.txt": 38} {
		a, b := sampleRecords(t, four, file), sampleRecords(t, five, file)
		if len(a) != wantRecords || len(b) != wantRecords {
			t.Fatalf("%s: %d and %d records, want %d", file, len(a), len(b), wantRecords)
		}
		for i := range a {
			if a[i] != b[i] {
				t.Errorf("%s line %d (%s): %+v became %+v", file, a[i].line, a[i].recordType, a[i], b[i])
			}
		}
	}
	dirs := map[string]string{"2009": o09.pages, "2013": o13.pages, "2015": o15.pages, "2018": o18.pages, "2023": o23.pages}
	for file, want := range map[string]map[string]int{
		"musterdatei_041222.txt":    {"filled": 25, "all": 5, "none": 20},
		"musterdatei_kfzantrag.txt": {"filled": 12, "all": 1, "none": 9, "only 2009": 1, "only 2009+2013+2015": 1},
	} {
		if got := slotCensus(t, file, dirs); !equalCounts(got, want) {
			t.Errorf("%s: filled slots by the releases that have their version = %v, want %v", file, got, want)
		}
	}
}

// Every layout of 2009 knows the version of the page it was read from, which is never newer than the version of its record type.
func TestRealRelease2009LayoutsCarryTheVersionOfTheirPage(t *testing.T) {
	o := realRelease2009(t)
	checkPageVersions(t, o.desc)
}

// The line-of-business directory of 2009 (Anlage 1) lists 129 lines. 37 carry a
// group text, only three kinds of them (the general records 14 times,
// Feuer-Industrie 15, Technische Versicherung 8); the column is empty for the
// other 92: 22 of them are the lines with pages of their own (010, 020, 030, 040,
// 050 to 055 and 059, 070, 110, 130, 140, 190, 510, 550, 560, 570, 580, 684), 70
// have no page and no text. 39 lines are listed by no later release (the sublines
// 011 to 015, 021 to 029, 031 to 039, 041 to 049, 071 to 079, 131 and 132, 141
// and 142, and 300), among them 029 and 041, which real deliveries use. The note
// of Anlage 1 on the sublines is the same in 2009 and 2013 and shorter in 2023.
func TestRealRelease2009DirectoryLists041And029WithoutAGroup(t *testing.T) {
	o := realRelease2009(t)
	groups := map[string]int{}
	for _, e := range o.desc.Lines {
		groups[strings.Join(strings.Fields(strings.TrimPrefix(e.Group, groupPrefixOf2009)), " ")]++
	}
	want := map[string]int{
		"": 92, "nach der Satzdefinition vom allgemeinen Satz": 14, "nach der Satzdefinition von Feuer-Industrie/Gewerbl. Sachvers": 15, "nach der Satzdefinition von Technische Versicherung": 8,
	}
	if !equalCounts(groups, want) || len(o.desc.Lines) != 129 || len(o.data.LinesOfBusiness) != 129 {
		t.Errorf("%d lines (%d in the data), group texts %v; want 129 and %v", len(o.desc.Lines), len(o.data.LinesOfBusiness), groups, want)
	}
	// the lines of the data: those with a group text are as they are worded (no group
	// or a group), the empty ones have records only if they have pages of their own
	withPages := map[string]bool{}
	for _, l := range o.data.Layouts {
		if slices.Contains([]string{"0210", "0211", "0220", "0221"}, l.RecordType) {
			withPages[l.LineOfBusiness] = true
		}
	}
	var plain, none, grouped []string
	empty := map[string]bool{}
	for _, e := range o.desc.Lines {
		empty[e.Code] = strings.TrimSpace(e.Group) == ""
	}
	for _, l := range o.data.LinesOfBusiness {
		switch {
		case empty[l.Code] && l.NoLineRecords:
			none = append(none, l.Code)
		case empty[l.Code]:
			plain = append(plain, l.Code)
		case l.Group != "":
			grouped = append(grouped, l.Code)
		}
	}
	wantPlain := []string{"010", "020", "030", "040", "050", "051", "052", "053", "054", "055", "059", "070", "110", "130", "140", "190", "510", "550", "560", "570", "580", "684"}
	slices.Sort(plain)
	if !slices.Equal(plain, wantPlain) || len(none) != 70 || len(grouped) == 0 {
		t.Errorf("lines of the empty column with records: %v (want %v), without: %d (want 70)", plain, wantPlain, len(none))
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
			t.Errorf("line %s of 2009 is not a line without records", code)
		}
	}
	// no other release leaves the column empty for a line: the empty text is a relaxation of 2009 alone
	for rel, d := range map[string]gdvdesc.Description{"2013": realRelease2013(t).desc, "2015": realRelease2015(t).desc, "2018": realRelease2018(t).desc, "2023": realOfficial(t).desc} {
		n := 0
		for _, e := range d.Lines {
			if strings.TrimSpace(e.Group) == "" {
				n++
			}
		}
		if n != 0 {
			t.Errorf("release %s: %d lines without a group text, want none", rel, n)
		}
	}
	// the sublines that no later release lists
	later := map[string]bool{}
	for _, d := range []catalog.Data{realRelease2013(t).data, realRelease2015(t).data, realRelease2018(t).data, realOfficial(t).data} {
		for _, l := range d.LinesOfBusiness {
			later[l.Code] = true
		}
	}
	var only []string
	for _, e := range o.desc.Lines {
		if !later[e.Code] {
			only = append(only, e.Code)
		}
	}
	if len(only) != 39 || !slices.Contains(only, "041") || !slices.Contains(only, "029") {
		t.Errorf("%d lines only of 2009 (%v), want 39 with 041 and 029", len(only), only)
	}
	// Anmerkung 1 of Anlage 1: the same words in 2009 and 2013; 2023 has cut the part on the sublines
	phrases := []string{"nur die jeweilige Hauptspartennummer mit einer", "Nur in Kraftfahrt müssen", "können die \"Allgemeinen Sätze\" 0210.000 und 0220.000 dann mit dem jeweiligen Unterspartenschlüssel verwendet werden"}
	for rel, wantPhrases := range map[string][]bool{"rel2009": {true, true, true}, "rel2013": {true, true, true}, "rel2023": {false, false, true}} {
		b, err := os.ReadFile(filepath.Join(filepath.Dir(cached(t, "rel2009/samenue.html")), "..", rel, "anl1.htm"))
		if err != nil {
			t.Fatal(err)
		}
		text := strings.Join(strings.Fields(html.UnescapeString(ownTag.ReplaceAllString(latin1String(b), " "))), " ")
		for i, p := range phrases {
			if strings.Contains(text, p) != wantPhrases[i] {
				t.Errorf("Anlage 1 of %s: phrase %d present is %t, want %t", rel, i+1, !wantPhrases[i], wantPhrases[i])
			}
		}
	}
}

// groupPrefixOf2009 is how every text of the column starts, if there is one.
const groupPrefixOf2009 = "Nutzung dieser Sparte "

// The effect of 2009 on a record with the line 041 (or 029): with the catalog of
// 2013 to 2023 the line is not listed, so the general records are only the
// candidates (Unknown, FallbackUsed); with 2009 in the catalog it is a line
// without records: still Unknown, never the general layout as the choice, and now
// without the candidates and without the issue FallbackUsed. Records made from the
// general layouts (0210, 0211, 0220 and 0221, every version of the five releases)
// with the line set to 041 or 029 show it; the line 040 and a listed line without
// records of its own (180: Transport) are read as before.
func TestRealLines041And029AreStillNeverReadWithTheGeneralRecordsWith2009(t *testing.T) {
	o09, o13, o15, o18, o23 := realRelease2009(t), realRelease2013(t), realRelease2015(t), realRelease2018(t), realOfficial(t)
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
	four, fourData := catalogOf(o13.data, o15.data, o18.data, o23.data)
	five, _ := catalogOf(o09.data, o13.data, o15.data, o18.data, o23.data)
	var general []catalog.LayoutData
	for _, l := range fourData.Layouts {
		if l.LineOfBusiness == catalog.Fallback && slices.Contains([]string{"0210", "0211", "0220", "0221"}, l.RecordType) {
			general = append(general, l)
		}
	}
	if len(general) != 8 {
		t.Fatalf("%d general layouts, want 8", len(general))
	}
	type outcome struct {
		kind       catalog.ChoiceKind
		candidates bool
		fallback   bool
	}
	read := func(c *catalog.Catalog, line string) map[outcome]int {
		var buf bytes.Buffer
		for _, l := range general {
			rec := generated(l, true, true)
			copy(rec[wire.LineOfBusinessPos-1:], line)
			buf.Write(rec)
			buf.WriteString("\n")
		}
		got := map[outcome]int{}
		for r, err := range gdv.NewReader(&buf, gdv.WithCatalog(c)).Records() {
			if err != nil {
				t.Fatal(err)
			}
			ch := r.Choice()
			got[outcome{ch.Kind, len(ch.Candidates) > 0, slices.ContainsFunc(r.Issues(), func(i gdv.Issue) bool { return i.Kind == gdv.FallbackUsed })}]++
		}
		return got
	}
	for _, line := range []string{"041", "029"} {
		if got, want := read(four, line), map[outcome]int{{catalog.Unknown, true, true}: 8}; !maps.Equal(got, want) {
			t.Errorf("line %s, 2013 to 2023: %v, want %v", line, got, want)
		}
		if got, want := read(five, line), map[outcome]int{{catalog.Unknown, false, false}: 8}; !maps.Equal(got, want) {
			t.Errorf("line %s, 2009 to 2023: %v, want %v", line, got, want)
		}
	}
	// what 2009 must not change: line 040 (own records) and line 180 (listed, uses Transport's)
	for _, line := range []string{"040", "180"} {
		if a, b := read(four, line), read(five, line); !maps.Equal(a, b) {
			t.Errorf("line %s read differently with 2009: %v, %v", line, a, b)
		}
	}
}

// 0220.140 part 2 in version 1.5 has its copy of the part number at 256 since
// 2013 and a filler there in 2009 (the same version, described twice). The five
// releases make one layout of it: a record of the version, with the copy or
// without, is that part, Certain, never Ambiguous between two descriptions (20
// records of one third-party file were, before the merge gave both the copy as a
// weak discriminator).
func TestRealRecordsOfVersion15Of0220140Part2AreCertainWithAndWithoutTheCopy(t *testing.T) {
	merged, c := mergedAll(t)
	var self, slot catalog.HeaderSlotData
	for _, s := range realRelease2009(t).data.HeaderSlots {
		switch {
		case s.RecordType == "0001":
			self = s
		case s.RecordType == "0220" && s.Line == "140":
			slot = s
		}
	}
	if self.Part == "" || slot.Part != self.Part {
		t.Fatalf("slots of the header and of 0220.140 are in parts %q and %q, want one part", self.Part, slot.Part)
	}
	hdr := blankRecord("0001", "", self.Part, catalog.RecordLen)
	copy(hdr[self.Pos-1:], "2.2")
	copy(hdr[slot.Pos-1:], "1.5")
	h := c.Header([][]byte{hdr})
	var ld catalog.LayoutData
	for _, l := range merged.Layouts {
		if l.RecordType == "0220" && l.LineOfBusiness == "140" && l.Part == "2" && l.Version == "1.5" && len(l.Discriminators) > 0 {
			ld = l
		}
	}
	if ld.Part == "" {
		t.Fatal("no layout of 0220.140 part 2 in version 1.5 with a discriminator")
	}
	for _, withCopy := range []bool{true, false} {
		ch := c.Choose(h, generated(ld, true, withCopy))
		if ch.Kind != catalog.Certain || ch.Version != "1.5" || ch.VersionGuessed || ch.Layout.Part() != "2" {
			t.Errorf("record of 0220.140 part 2 in 1.5 (copy %t): %v, version %s (guessed %t), want Certain 1.5", withCopy, ch.Kind, ch.Version, ch.VersionGuessed)
		}
	}
}

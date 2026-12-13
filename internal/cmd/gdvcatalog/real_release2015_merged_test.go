// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
)

// The three releases 2015, 2018 and 2023 in one catalog.

// 232 layouts of 2023, 38 more that only 2018 has (parts whose record type
// has another version there, and the second numbering of 0221.140), 78 that
// only 2015 has, 67 that only 2013 has, 84 that only 2009 has and 79 that only
// 2007 has: the independent count of distinct record type, line, subtype, part
// and version over the pages of the six releases is 578, with the version of a
// record type being that of its newest page (499 of the five releases from 2009
// on, 415 of the four from 2013 on). The data has one layout more: 0220.140 part 2
// in version 1.5 has its copy of the part number at 256 since 2013 and a filler
// there in 2009, so the merge hands over two descriptions of one part, with the
// same weak discriminator, and catalog.New makes one layout of them.
func TestRealMergedCatalogHasSixReleases(t *testing.T) {
	merged, c := mergedAll(t)
	if len(merged.Layouts) != 579 || len(slices.Collect(c.Layouts())) != 578 {
		t.Errorf("%d layouts in the data, %d in the catalog, want 579 and 578 (232 + 38 + 78 + 67 + 84 + 79)", len(merged.Layouts), len(slices.Collect(c.Layouts())))
	}
	same, copies := 0, 0
	for _, l := range merged.Layouts {
		if l.RecordType == "0220" && l.LineOfBusiness == "140" && l.Part == "2" && l.Version == "1.5" {
			same++
			for _, d := range l.Discriminators {
				if d.Weak && d.Pos == 256 && slices.Equal(d.Values, []string{"2"}) {
					copies++
				}
			}
		}
	}
	if same != 2 || copies != 2 {
		t.Errorf("0220.140 part 2 has %d layouts of version 1.5 in the data, %d with the copy at 256 as a weak discriminator, want 2 and 2", same, copies)
	}
	n := 0
	for l := range c.Layouts() {
		if l.RecordType() == "0220" && l.LineOfBusiness() == "140" && l.Part() == "2" && l.Version() == "1.5" {
			n++
			if f, ok := l.FieldAt(256); !ok || f.Filler {
				t.Errorf("the merged layout of 0220.140 part 2 in 1.5 has no field at 256: %+v", f)
			}
		}
	}
	if n != 1 {
		t.Errorf("%d layouts of 0220.140 part 2 in version 1.5 in the catalog, want 1", n)
	}
	var dates []string
	for _, r := range merged.Releases {
		dates = append(dates, r.Date)
	}
	if !slices.Equal(dates, []string{"2023-12-01", "2018-07-01", "2015-06-01", "2013-07-01", "2009-11-01", "2007-05-15"}) {
		t.Errorf("releases = %v, newest first", dates)
	}
	// header 2.4 of 2015 and 2018 are one and the same list of slots; 2.3 of 2013 has one
	// less, 2.2 of 2009 two less than that and 2.1 of 2007 twelve less than 2.2
	if len(merged.HeaderSlots) != 556 {
		t.Errorf("%d header slots, want 100 of header 2.1, 112 of 2.2, 114 of 2.3, 115 of 2.4 and 115 of 2.5", len(merged.HeaderSlots))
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
	only := func(d catalog.Data, others ...catalog.Data) int {
		have, n := identities(others...), 0
		for _, l := range d.Layouts {
			if !have[layoutIdentityOf(l)] {
				n++
			}
		}
		return n
	}
	o07, o09, o13, o15, o18, o23 := realRelease2007(t).data, realRelease2009(t).data, realRelease2013(t).data, realRelease2015(t).data, realRelease2018(t).data, realOfficial(t).data
	if n := only(o15, o18, o23); n != 78 {
		t.Errorf("%d layouts only of 2015 (against 2018 and 2023), want 78", n)
	}
	if n := only(o13, o15, o18, o23); n != 67 {
		t.Errorf("%d layouts only of 2013 (against the later releases), want 67", n)
	}
	// the 84 of the independent count and the 0220.140 part 2 without the copy
	if n := only(o09, o13, o15, o18, o23); n != 85 {
		t.Errorf("%d layouts only of 2009, want 85", n)
	}
	// the 79 of the independent count; 0220.140 part 2 in 1.5 is the same description in 2007 and
	// 2009 (a filler at 256)
	if n := only(o07, o09, o13, o15, o18, o23); n != 79 {
		t.Errorf("%d layouts only of 2007, want 79", n)
	}
	// 0211.000 has no table on field 9 in 2013 and 2015 and Anlage 100 in 2018 and 2023,
	// all one version: one layout, with the table of the newest release
	tables, n := map[string]bool{}, 0
	for _, l := range merged.Layouts {
		if l.RecordType == "0211" && l.LineOfBusiness == "000" {
			n++
			for _, f := range l.Fields {
				if strings.HasPrefix(f.Name, "Erweiterter BerVersV") {
					tables[f.Table] = true
				}
			}
		}
	}
	if n != 1 || len(tables) != 1 || !tables["anlage-100"] {
		t.Errorf("0211.000: %d layouts with the tables %v of the extended key, want one with anlage-100", n, tables)
	}
	// 0221.140 has part 2 in 2013, 2015 and 2018 and part 1 in 2023, all one version:
	// two layouts, as with 2018 and 2023 alone
	parts := 0
	for _, l := range merged.Layouts {
		if l.RecordType == "0221" && l.LineOfBusiness == "140" {
			parts++
		}
	}
	if parts != 2 {
		t.Errorf("0221.140 has %d layouts, want 2", parts)
	}
}

// Every layout of the catalog of six releases is found by a record made from
// it, as part of the same record type and line; a record of a version only one
// release has fits that release's layout.
func TestRealMergedCatalogOfAllReleasesFindsThePartOfEveryGeneratedRecord(t *testing.T) {
	merged, c := mergedAll(t)
	for _, ld := range merged.Layouts {
		ch := c.Choose(catalog.Header{}, generated(ld, true, true))
		if ch.Kind != catalog.Certain || ch.Layout.RecordType() != ld.RecordType || ch.Layout.LineOfBusiness() != ld.LineOfBusiness || ch.Layout.Part() != ld.Part {
			t.Errorf("a record of %s.%s/%s v%s is %v with part %v", ld.RecordType, ld.LineOfBusiness, ld.Part, ld.Version, ch.Kind, ch.Layout)
		}
	}
}

// The command writes the catalog of the six releases; the next test shows the bytes do not depend on the order.
func TestRealRunWritesTheCatalogOfSixReleases(t *testing.T) {
	o07, o09, o13, o15, o18, o23 := realRelease2007(t), realRelease2009(t), realRelease2013(t), realRelease2015(t), realRelease2018(t), realOfficial(t)
	args := []string{"-html", o07.pages, "-html", o09.pages, "-html", o13.pages, "-html", o15.pages, "-html", o18.pages, "-html", o23.pages}
	to := filepath.Join(t.TempDir(), "catalog.gdv")
	code, out, errOut := invoke(t, nil, append([]string{"-to", to}, args...)...)
	if code != 0 {
		t.Fatalf("exit status %d; stderr %s", code, errOut)
	}
	// the fields are counted in the file that was written, apart from the command's own count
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
	// the whole line: "-499 layouts" or "1499 layouts" must not pass for 499
	want := fmt.Sprintf("gdvcatalog: wrote %s: 578 layouts, %d fields, 213 tables, 129 lines of business, 6 releases, 556 header slots", to, fields)
	if !slices.Contains(strings.Split(out, "\n"), want) {
		t.Errorf("stdout has no line %q", want)
	}
}

// The order of the arguments is not the order of the releases: the same catalog
// comes out when the pages are given oldest first (two releases are enough: the
// merge sorts by date, whatever the number).
func TestRealRunWritesTheSameCatalogWhateverTheOrderOfTheReleases(t *testing.T) {
	o13, o23 := realRelease2013(t), realOfficial(t)
	write := func(args ...string) string {
		to := filepath.Join(t.TempDir(), "catalog.gdv")
		if code, _, errOut := invoke(t, nil, append([]string{"-to", to}, args...)...); code != 0 {
			t.Fatalf("exit status %d; stderr %s", code, errOut)
		}
		return to
	}
	a := write("-html", o23.pages, "-html", o13.pages)
	b := write("-html", o13.pages, "-html", o23.pages)
	if !bytes.Equal(unpacked(t, a), unpacked(t, b)) {
		t.Error("the catalog depends on the order of the releases")
	}
}

// The version directory has a column for 2015 (it lists ten releases since
// 2000): 150 of the 161 pages have a row there. 2015 differs from the
// directory in 0220.190 and 0250.190 (pages 1.3, directory 1.4: the same as in
// 2018 and 2023); 11 pages have no row (the 9 pages of investment funds, whose
// rows have no line code in the text layer, and 0220.570 and 0220.684, whose
// rows lost their record type), and 9 rows have no page. The pages 0225.010 and
// 0230.010, which the directory ends in 2015, are in the directory's column of
// 2015: they agree.
func TestRealRelease2015VersionsAgreeWithTheDirectoryExceptTheKnownOnes(t *testing.T) {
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
	rep := compareWithDirectory([]gdvdesc.Description{realOfficial(t).desc, realRelease2018(t).desc, realRelease2015(t).desc}, tab)
	if len(rep.releasesWithoutColumn) != 0 || rep.compared[release2015] != 150 || rep.compared["2018-07-01"] != 148 || rep.compared["2023-12-01"] != 148 {
		t.Errorf("compared %v, without a column %v; want 150, 148 and 148 pages", rep.compared, rep.releasesWithoutColumn)
	}
	var mismatch []string
	only := map[string]int{}
	for _, d := range rep.differences {
		date, rest, _ := strings.Cut(d, " ")
		if date != release2015 {
			continue
		}
		name, what, _ := strings.Cut(rest, ": ")
		switch {
		case strings.HasSuffix(what, "only here"), strings.HasSuffix(what, "only in the directory"):
			only[what]++
		default:
			mismatch = append(mismatch, name)
		}
	}
	slices.Sort(mismatch)
	if !slices.Equal(mismatch, []string{"ds0220.190.htm", "ds0250.190.htm"}) {
		t.Errorf("2015 differs from the directory at %v, want 0220.190 and 0250.190", mismatch)
	}
	if only["only here"] != 11 || only["only in the directory"] != 9 {
		t.Errorf("2015: %d pages only here, %d rows only in the directory; want 11 and 9", only["only here"], only["only in the directory"])
	}
}

// ownVersion reads the version a page names in its header, with a pattern of
// its own.
func ownVersion(t *testing.T, dir, page string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, page))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`Version:\s*(?:<[^>]*>\s*)*(\d+\.\d+)`).FindSubmatch(b)
	if m == nil {
		t.Fatalf("%s names no version", page)
	}
	return string(m[1])
}

// newestVersion is the version of a record type and line in a release by the
// pages alone: that of its newest page, "" if the release has none.
func newestVersion(t *testing.T, dir, recordType, line string) string {
	t.Helper()
	pattern := "ds" + recordType + ".htm"
	if line != "" {
		pattern = "ds" + recordType + "." + line + "*.htm"
	}
	files, err := filepath.Glob(filepath.Join(dir, pattern))
	if err != nil {
		t.Fatal(err)
	}
	best := ""
	for _, f := range files {
		if v := ownVersion(t, dir, filepath.Base(f)); best == "" || catalog.CompareVersions(v, best) > 0 {
			best = v
		}
	}
	return best
}

// slotCensus counts the filled version slots of the header records of a sample
// file that name a record type (and line), by which of the releases have that
// version: all, none, or only 2015. The slots and their places come from the
// rows of the header page, the headers and versions from the file and the
// pages, each read with patterns of their own.
func slotCensus(t *testing.T, file string, dirs map[string]string) map[string]int {
	t.Helper()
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
	name := regexp.MustCompile(`\b(\d{4})(?: (\d{3}))?\b`)
	census := map[string]int{}
	for _, r := range ownRows(t, dirs["2015"]) {
		m := name.FindStringSubmatch(r.name)
		h, ok := headers[r.part]
		if r.page != "ds0001.htm" || r.length != wire.VersionSlotLen || m == nil || !ok {
			continue
		}
		val := h[r.pos-1 : r.pos-1+wire.VersionSlotLen]
		if strings.TrimSpace(val) == "" {
			continue
		}
		census["filled"]++
		var in []string
		for _, rel := range slices.Sorted(maps.Keys(dirs)) {
			if newestVersion(t, dirs[rel], m[1], m[2]) == val {
				in = append(in, rel)
			}
		}
		switch len(in) {
		case len(dirs):
			census["all"]++
		case 0:
			census["none"]++
		default:
			census["only "+strings.Join(in, "+")]++
		}
	}
	return census
}

type sampleRecord struct {
	line         int
	recordType   string
	kind         catalog.ChoiceKind
	version      string
	guessed      bool
	unknown      bool
	layout       string
	noNumber     bool
	usedFallback bool
}

func sampleRecords(t *testing.T, c *catalog.Catalog, file string) []sampleRecord {
	t.Helper()
	in, err := os.Open(cached(t, file))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = in.Close() }()
	var out []sampleRecord
	for rec, err := range gdv.NewReader(in, gdv.WithCatalog(c)).Records() {
		if err != nil {
			t.Fatal(err)
		}
		ch := rec.Choice()
		r := sampleRecord{
			line: rec.Line(), recordType: rec.RecordType(), kind: ch.Kind, version: ch.Version, guessed: ch.VersionGuessed,
			unknown: ch.VersionUnknown, noNumber: ch.NoNumber, usedFallback: (ch.Origin == catalog.OriginFallback),
		}
		if ch.Layout != nil {
			r.layout = ch.Layout.RecordType() + "." + ch.Layout.LineOfBusiness() + "/" + ch.Layout.Part()
		}
		out = append(out, r)
	}
	return out
}

// The two GDV sample files, read with the catalog of 2023, of 2018 and 2023,
// and of all three releases, record by record. Adding 2018 moved nothing
// (their headers are those of 2002). Adding 2015 moves four records of the
// motor application: its four 9952 records, whose slot in the header says
// "1.0", a version that only 2015 has (2018 and 2023 have 1.1); they were read
// with 1.1 as a guess and are read with 1.0 now. Everything else is as it was:
// of the 25 filled slots in the one file and the 12 in the other, 5 and 1 name
// the version of all three releases, 20 and 10 of none (older than 2015),
// and one (9952) of 2015 alone.
func TestRealSampleFilesMoveOnlyWhere2015HasTheVersionTheirHeaderNames(t *testing.T) {
	o15, o18, o23 := realRelease2015(t), realRelease2018(t), realOfficial(t)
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
	cats := []*catalog.Catalog{o23.catalog, catalogOf(o18.data, o23.data), catalogOf(o15.data, o18.data, o23.data)}
	// records, certain, guessed and records with a version the catalog lacks
	// (the two header records) per file and catalog
	want := map[string][3][4]int{
		"musterdatei_041222.txt":    {{165, 165, 154, 2}, {165, 165, 154, 2}, {165, 165, 154, 2}},
		"musterdatei_kfzantrag.txt": {{38, 38, 37, 2}, {38, 38, 37, 2}, {38, 38, 33, 2}},
	}
	for file, w := range want {
		var all [3][]sampleRecord
		for i, c := range cats {
			all[i] = sampleRecords(t, c, file)
			var got [4]int
			for _, r := range all[i] {
				got[0]++
				if r.kind == catalog.Certain {
					got[1]++
				}
				if r.guessed {
					got[2]++
				}
				if r.unknown {
					got[3]++
				}
			}
			if got != w[i] {
				t.Errorf("%s with %d releases: records, certain, guessed, unknown version = %v, want %v", file, i+1, got, w[i])
			}
		}
		moved := map[string]int{}
		for i := 1; i < 3; i++ {
			for j := range all[0] {
				if a, b := all[i-1][j], all[i][j]; a != b {
					moved[a.recordType+" "+a.version+" -> "+b.version]++
					if a.recordType != "9952" || a.layout != b.layout || b.guessed || !a.guessed || i != 2 {
						t.Errorf("%s line %d (%s): %+v became %+v", file, a.line, a.recordType, a, b)
					}
				}
			}
		}
		wantMoved := map[string]int{}
		if file == "musterdatei_kfzantrag.txt" {
			wantMoved["9952 1.1 -> 1.0"] = 4
		}
		if len(moved) != len(wantMoved) || moved["9952 1.1 -> 1.0"] != wantMoved["9952 1.1 -> 1.0"] {
			t.Errorf("%s: moved records %v, want %v", file, moved, wantMoved)
		}
	}
	dirs := map[string]string{"2015": o15.pages, "2018": o18.pages, "2023": o23.pages}
	for file, want := range map[string]map[string]int{
		"musterdatei_041222.txt":    {"filled": 25, "all": 5, "none": 20},
		"musterdatei_kfzantrag.txt": {"filled": 12, "all": 1, "none": 10, "only 2015": 1},
	} {
		if got := slotCensus(t, file, dirs); !equalCounts(got, want) {
			t.Errorf("%s: filled slots by the releases that have their version = %v, want %v", file, got, want)
		}
	}
	// independent of the reader: 9952 is the version of 1.0 in 2015 and 1.1
	// in 2018 and 2023, by the headers of the pages
	for dir, want := range map[string]string{o15.pages: "1.0", o18.pages: "1.1", o23.pages: "1.1"} {
		if got := ownVersion(t, dir, "ds9952.htm"); got != want {
			t.Errorf("9952 in %s is %s, want %s", filepath.Base(dir), got, want)
		}
	}
}

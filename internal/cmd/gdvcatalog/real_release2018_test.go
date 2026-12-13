// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
	"github.com/schroeer-haren/gdv/internal/gdvhtml"
)

// Release 2018: the pages of rel2018 are the input and the version
// directory the counter-check. The counts below were measured with a script that
// shares no code with the builder (Python, on the pages); the tests check counts
// and structure, never values.

var (
	release2018Once sync.Once
	release2018Val  official
	release2018Err  error
)

// realRelease2018 reads the pages of release 2018 once.
func realRelease2018(t *testing.T) *official {
	t.Helper()
	pages := filepath.Dir(cached(t, "rel2018/samenue.html"))
	release2018Once.Do(func() {
		o := official{pages: pages}
		if o.desc, release2018Err = gdvhtml.Read(os.DirFS(pages)); release2018Err != nil {
			return
		}
		if o.data, release2018Err = gdvdesc.Build(o.desc); release2018Err != nil {
			return
		}
		if o.catalog, release2018Err = catalog.New(o.data); release2018Err != nil {
			return
		}
		release2018Val = o
	})
	if release2018Err != nil {
		t.Fatal(release2018Err)
	}
	return &release2018Val
}

// pageNumbers counts, with patterns of its own, what the record pages of a
// directory hold: rows with a number and six cells, parts, rows whose number
// does not follow the one before, and fillers.
func pageNumbers(t *testing.T, dir string) (rows, parts, skipped, fillers int) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "ds*.htm"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no record pages in %s: %v", dir, err)
	}
	tr, td := regexp.MustCompile(`(?i)<tr\b`), regexp.MustCompile(`(?i)<td\b[^>]*>`)
	tag, part := regexp.MustCompile(`<[^>]*>`), regexp.MustCompile(`<b>Teildatensatz (\d)</b>`)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		last := 0
		for _, row := range tr.Split(string(b), -1) {
			if part.MatchString(row) {
				parts++
				last = 0
				continue
			}
			cells := td.Split(row, -1)[1:]
			if len(cells) != 6 {
				continue
			}
			n, err := strconv.Atoi(strings.TrimSpace(tag.ReplaceAllString(cut(cells[0]), "")))
			if err != nil {
				continue
			}
			rows++
			if n != last+1 {
				skipped++
			}
			last = n
			if strings.TrimSpace(tag.ReplaceAllString(cut(cells[1]), "")) == "Leerstellen" && strings.Contains(cells[5], "Leerstellen") {
				fillers++
			}
		}
	}
	return rows, parts, skipped, fillers
}

var cellEnds = regexp.MustCompile(`(?i)</t`)

func cut(cell string) string {
	if loc := cellEnds.FindStringIndex(cell); loc != nil {
		return cell[:loc[0]]
	}
	return cell
}

func TestRealRelease2018PagesHaveWhatWasMeasured(t *testing.T) {
	o := realRelease2018(t)
	rows, parts, skipped, fillers := pageNumbers(t, o.pages)
	// 5,621 numbered rows in 232 parts; seven rows follow a skipped number
	// (0100, 0210.050, 0220.010.13.1, 0600 twice, 9950, 9951); 223 fillers
	if rows != 5621 || parts != 232 || skipped != 7 || fillers != 223 {
		t.Errorf("rows %d, parts %d, skipped numbers %d, fillers %d; want 5621, 232, 7, 223", rows, parts, skipped, fillers)
	}
	if len(o.data.Layouts) != parts {
		t.Errorf("%d layouts for %d parts", len(o.data.Layouts), parts)
	}
	n := 0
	for _, l := range o.data.Layouts {
		n += len(l.Fields)
	}
	// every row is a field, the filler rows that take no byte excepted, and the
	// two collective amounts become four more numbers (S7) and the period of the header one more date (S12)
	if want := rows - fillersWithoutBytes(o.desc) + 5; n != want {
		t.Errorf("%d fields, want %d", n, want)
	}
	if o.data.Releases[0].Date != "2018-07-01" || len(o.data.Releases) != 1 {
		t.Errorf("releases = %+v, want the one of 2018-07-01", o.data.Releases)
	}
	// the header 0001 of release 2018 is 2.4 and has the same 115 slots as 2023
	if len(o.data.HeaderSlots) != 115 || o.data.HeaderSlots[0].HeaderVersion != "2.4" {
		t.Errorf("%d header slots of %q, want 115 of 2.4", len(o.data.HeaderSlots), o.data.HeaderSlots[0].HeaderVersion)
	}
}

func fillersWithoutBytes(d gdvdesc.Description) int {
	n := 0
	for i := range d.Parts {
		p := d.Parts[i]
		for _, f := range p.Fields {
			if f.Placeholder && f.Len == 0 {
				// a placeholder of length 0 takes the bytes left, or none
				if sum := lengthOf(p); sum == catalog.RecordLen {
					n++
				}
			}
		}
	}
	return n
}

func lengthOf(p gdvdesc.Part) int {
	sum := 0
	for _, f := range p.Fields {
		sum += f.Len
	}
	return sum
}

// 44 life pages head themselves with the address of the subtype
// ("0220.010.13") where the index and the file name add the group of parts
// ("0220.010.13.1"); measured from the files, not from the builder.
func TestRealRelease2018LeavesTheGroupOfPartsOutOfThePageAddressOfLife(t *testing.T) {
	o := realRelease2018(t)
	if short := shortAddresses(t, o.pages); short != 44 {
		t.Errorf("%d pages with a short address, want 44", short)
	}
}

// shortAddresses counts the pages of a directory whose address in the header
// is the file name without a trailing number ("0220.010.13" on
// ds0220.010.13.1.htm), with patterns of its own; any other difference between
// the two fails the test.
func shortAddresses(t *testing.T, dir string) int {
	t.Helper()
	short := 0
	satzart := regexp.MustCompile(`Satzart:\s*(?:<[^>]*>\s*)*(\d{4}(?:\.\d+)*)`)
	files, _ := filepath.Glob(filepath.Join(dir, "ds*.htm"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		m := satzart.FindSubmatch(b)
		if m == nil {
			t.Fatalf("%s has no address", f)
		}
		name := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(f), "ds"), ".htm")
		if string(m[1]) != name {
			short++
			if !strings.HasPrefix(name, string(m[1])+".") {
				t.Errorf("page %s heads itself with %s", filepath.Base(f), m[1])
			}
		}
	}
	return short
}

// The release of 2018 and the one of 2023 in one catalog: 232 layouts of 2023,
// 37 more of the parts whose record type has another version in 2018, and
// 0221.140, whose only part is number 2 in 2018 and number 1 in 2023 in the
// same version.
func TestRealMergedCatalogHasBothReleases(t *testing.T) {
	o18, o23 := realRelease2018(t), realOfficial(t)
	merged, err := gdvdesc.Merge(o23.data, o18.data)
	if err != nil {
		t.Fatal(err)
	}
	c, err := catalog.New(merged)
	if err != nil {
		t.Fatal(err)
	}
	if len(merged.Layouts) != 270 || len(slices.Collect(c.Layouts())) != 270 {
		t.Errorf("%d layouts in the data, %d in the catalog, want 270 (232 + 37 + 1)", len(merged.Layouts), len(slices.Collect(c.Layouts())))
	}
	if len(merged.Releases) != 2 || merged.Releases[0].Date != "2023-12-01" || merged.Releases[1].Date != "2018-07-01" {
		t.Errorf("releases = %+v", merged.Releases)
	}
	if len(merged.HeaderSlots) != 230 {
		t.Errorf("%d header slots, want 115 of header 2.4 and 115 of 2.5", len(merged.HeaderSlots))
	}
	// the number of layouts that only 2018 has
	only18 := 0
	have := map[string]bool{}
	for _, l := range o23.data.Layouts {
		have[layoutIdentityOf(l)] = true
	}
	for _, l := range o18.data.Layouts {
		if !have[layoutIdentityOf(l)] {
			only18++
		}
	}
	if only18 != 38 {
		t.Errorf("%d layouts only of 2018, want 38", only18)
	}
	// the parts of 0221.140 of both releases
	var parts []string
	for _, l := range merged.Layouts {
		if l.RecordType == "0221" && l.LineOfBusiness == "140" {
			parts = append(parts, l.Part+"/"+l.Version)
		}
	}
	slices.Sort(parts)
	if len(parts) != 2 || strings.Split(parts[0], "/")[1] != strings.Split(parts[1], "/")[1] || strings.Split(parts[0], "/")[0] != "1" || strings.Split(parts[1], "/")[0] != "2" {
		t.Errorf("0221.140 parts = %v, want part 1 and part 2 of one version", parts)
	}
}

func layoutIdentityOf(l catalog.LayoutData) string {
	return strings.Join([]string{l.RecordType, l.LineOfBusiness, l.Part, l.Version, strings.Join(discriminatorsOf(l), ",")}, "|")
}

func discriminatorsOf(l catalog.LayoutData) []string {
	var out []string
	for _, d := range l.Discriminators {
		out = append(out, strings.Join(d.Values, "/"))
	}
	return out
}

// Every layout of the merged catalog is found by a record made from it: a
// record of an older version is chosen with a layout of the same part, and a
// record of a version that only one release has fits that release's layout.
func TestRealMergedCatalogFindsThePartOfEveryGeneratedRecord(t *testing.T) {
	o18, o23 := realRelease2018(t), realOfficial(t)
	merged, err := gdvdesc.Merge(o23.data, o18.data)
	if err != nil {
		t.Fatal(err)
	}
	c, err := catalog.New(merged)
	if err != nil {
		t.Fatal(err)
	}
	wrong := 0
	for _, ld := range merged.Layouts {
		ch := c.Choose(catalog.Header{}, generated(ld, true, true))
		if ch.Kind != catalog.Certain || ch.Layout.RecordType() != ld.RecordType || ch.Layout.LineOfBusiness() != ld.LineOfBusiness || ch.Layout.Part() != ld.Part {
			wrong++
			t.Errorf("a record of %s.%s/%s v%s is %v with part %v", ld.RecordType, ld.LineOfBusiness, ld.Part, ld.Version, ch.Kind, ch.Layout)
		}
	}
	t.Logf("%d of %d layouts not found", wrong, len(merged.Layouts))
}

// The version directory is the counter-check of the versions per release. It
// has columns for both releases, 102 record types and lines are in both
// descriptions, and these are the ones whose version differs: the directory
// is a table of the same database (no second source), its text layer has no
// line code for some rows. The known differences are in docs/edge-cases.md.
func TestRealVersionsAgreeWithTheDirectoryExceptTheKnownOnes(t *testing.T) {
	pdf := cached(t, "Versionsverzeichnis.pdf")
	if _, err := exec.LookPath("pdftotext"); err != nil {
		if os.Getenv("GDV_REQUIRE") == "1" {
			t.Fatalf("pdftotext is missing (poppler) and GDV_REQUIRE=1: %v", err)
		}
		t.Skipf("pdftotext is missing (poppler): %v", err)
	}
	o18, o23 := realRelease2018(t), realOfficial(t)
	tab, err := readDirectory(pdf)
	if err != nil {
		t.Fatal(err)
	}
	rep := compareWithDirectory([]gdvdesc.Description{o23.desc, o18.desc}, tab)
	if len(rep.releasesWithoutColumn) != 0 || rep.compared["2018-07-01"] != 148 || rep.compared["2023-12-01"] != 148 {
		t.Errorf("compared %v, without a column %v; want 148 of 161 pages in both", rep.compared, rep.releasesWithoutColumn)
	}
	mismatch := map[string][]string{} // release -> pages
	only := map[string]int{}
	for _, d := range rep.differences {
		date, rest, _ := strings.Cut(d, " ")
		name, what, _ := strings.Cut(rest, ": ")
		switch {
		case strings.HasSuffix(what, "only here"), strings.HasSuffix(what, "only in the directory"):
			only[date+" "+what]++
		default:
			mismatch[date] = append(mismatch[date], name)
		}
	}
	// 2018: 19 pages of life say 2.1 under the header version 2.2, where the
	// directory says 2.2 for them (and 2.1 for subtypes 5 and 6); the pages
	// 0211.000, 0220.190 and 0250.190 are one minor lower than the directory
	life := 0
	var others []string
	for _, n := range mismatch["2018-07-01"] {
		if strings.HasPrefix(n, "ds0220.010.") || strings.HasPrefix(n, "ds0221.010.") {
			life++
		} else {
			others = append(others, n)
		}
	}
	slices.Sort(others)
	if life != 19 || !slices.Equal(others, []string{"ds0211.000.htm", "ds0220.190.htm", "ds0250.190.htm"}) {
		t.Errorf("2018: %d pages of life, others %v; want 19 and 0211.000, 0220.190, 0250.190", life, others)
	}
	// 2023: the same three, and the two pages of building savings that the
	// directory gives the other way round (01 is 1.2 there, 2 is 1.1), and 0210.580
	got := slices.Clone(mismatch["2023-12-01"])
	slices.Sort(got)
	want := []string{"ds0210.580.htm", "ds0211.000.htm", "ds0220.190.htm", "ds0220.580.01.htm", "ds0220.580.2.htm", "ds0250.190.htm"}
	if !slices.Equal(got, want) {
		t.Errorf("2023 differs at %v, want %v", got, want)
	}
	// the text layer: the investment funds rows (0210, 0220, 0270, 0280, 0291 to
	// 0295) carry no line code, so their 9 rows are "only in the directory" and the
	// 7 pages of 550 with them "only here"; two rows lost their record type
	// (0220.570 and 0220.684); 0225.010 and 0230.010 end in 2015 in the directory
	// but have pages in 2018 and 2023
	for _, date := range []string{"2018-07-01", "2023-12-01"} {
		if only[date+" only here"] != 13 || only[date+" only in the directory"] != 9 {
			t.Errorf("%s: %d only here, %d only in the directory; want 13 and 9", date, only[date+" only here"], only[date+" only in the directory"])
		}
	}
	if len(rep.notes) != 2 {
		t.Errorf("notes = %q, want the two rows without a record type", rep.notes)
	}
}

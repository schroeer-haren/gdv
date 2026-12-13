// SPDX-License-Identifier: MIT

package gdv_test

import (
	"bytes"
	"iter"
	"os"
	"slices"
	"sync"
	"testing"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/portfolio"
)

// The tests of this file need the catalog file that ./dev.sh catalog-build writes into the cache
// (never committed). Without it they are skipped visibly; with GDV_REQUIRE=1, which ./dev.sh check
// sets when the cache is there, a missing file fails them. They check structure and counts of
// what the builder makes from the catalog, never a value of the description or of a file.

// realCatalog is the built-in description, made once per test run.
var realCatalog = sync.OnceValues(catalog.Default)

func needRealCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := realCatalog()
	if err != nil {
		if os.Getenv("GDV_REQUIRE") == "1" {
			t.Fatalf("catalog.gdv is missing (./dev.sh catalog-build) and GDV_REQUIRE=1: %v", err)
		}
		t.Skipf("catalog.gdv is missing (./dev.sh catalog-build): %v", err)
	}
	return c
}

// What NewHeader makes for every release of the catalog file, as counts: the parts of its header,
// every slot filled with the version the release has for the record type and line, and every layout
// of the release read back with exactly that version (the layouts of other releases and the
// statements are not part of a release). The counts are measured on the catalog of the seven
// releases; a change of a count is a change of the catalog and is looked at, not adjusted.
func TestRealHeaderOfEveryReleaseIsFilledAndReadBack(t *testing.T) {
	c := needRealCatalog(t)
	tests := []struct {
		date                     string
		parts, slots, layoutsSet int
	}{
		{"2023-12-01", 3, 115, 233},
		{"2018-07-01", 3, 115, 233},
		{"2015-06-01", 3, 115, 233},
		{"2013-07-01", 3, 114, 232},
		{"2009-11-01", 3, 112, 230},
		{"2007-05-15", 3, 100, 208},
		{"2005-02-16", 2, 98, 199},
	}
	for _, tt := range tests {
		t.Run(tt.date, func(t *testing.T) {
			rel, ok := c.Release(tt.date)
			if !ok {
				t.Fatalf("the catalog has no release %s", tt.date)
			}
			versions := map[[2]string]string{}
			for _, v := range rel.Versions {
				versions[[2]string{v.RecordType, v.Line}] = v.Version
			}
			header, err := gdv.NewHeader(tt.date, gdv.WithCatalog(orZero(c)))
			if err != nil {
				t.Fatal(err)
			}
			slots := c.HeaderSlots(versions[[2]string{"0001", ""}])
			byPart := map[string][]byte{}
			var records [][]byte
			for _, b := range header {
				byPart[b.Layout().Part()] = b.Bytes()
				records = append(records, b.Bytes())
			}
			if len(header) != tt.parts || len(slots) != tt.slots {
				t.Errorf("%d header records and %d slots, want %d and %d", len(header), len(slots), tt.parts, tt.slots)
			}
			for _, s := range slots {
				want := versions[[2]string{s.RecordType, s.Line}]
				if got := string(byPart[s.Part][s.Pos-1 : s.Pos-1+wire.VersionSlotLen]); got != want || want == "" {
					t.Errorf("slot of part %s at %d (%s %s) holds %q, want %q", s.Part, s.Pos, s.RecordType, s.Line, got, want)
				}
			}
			h, set := c.Header(records), 0
			for l := range c.Layouts() {
				want, ok := versions[[2]string{l.RecordType(), l.LineOfBusiness()}]
				if !ok || l.Version() != want {
					continue
				}
				set++
				if got := c.Choose(h, gdv.NewRecordBuilder(l).Bytes()); got.Kind != catalog.Certain || got.Layout != l || got.Version != want || got.VersionGuessed {
					t.Errorf("layout %s %s %s of version %s reads back as %v, version %q, guessed %v", l.RecordType(), l.LineOfBusiness(), l.Part(), want, got.Kind, got.Version, got.VersionGuessed)
				}
			}
			if set != tt.layoutsSet {
				t.Errorf("%d layouts of the release read back, want %d", set, tt.layoutsSet)
			}
		})
	}
}

// releaseDates are the seven releases of the catalog file, newest first, with the number of layouts
// of record types other than 0001 and 9999 that each release describes in the version it names.
var releaseDates = []struct {
	date    string
	layouts int
}{
	{"2023-12-01", 229},
	{"2018-07-01", 229},
	{"2015-06-01", 229},
	{"2013-07-01", 228},
	{"2009-11-01", 226},
	{"2007-05-15", 204},
	{"2005-02-16", 196},
}

// fileOfRelease writes one package that holds a record of every layout of the release (but the
// header and the trailer) and returns the file and the layouts in file order.
func fileOfRelease(t *testing.T, c *catalog.Catalog, date string, end gdv.LineEnding) ([]byte, []*catalog.Layout) {
	t.Helper()
	rel, _ := c.Release(date)
	versions := map[[2]string]string{}
	for _, v := range rel.Versions {
		versions[[2]string{v.RecordType, v.Line}] = v.Version
	}
	var out bytes.Buffer
	w := gdv.NewFileWriter(&out, gdv.WithCatalog(orZero(c)), gdv.WithLineEnding(end))
	header, err := gdv.NewHeader(date, gdv.WithCatalog(orZero(c)))
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Begin(header); err != nil {
		t.Fatal(err)
	}
	var layouts []*catalog.Layout
	var trailer *gdv.RecordBuilder
	for l := range c.Layouts() {
		if want, ok := versions[[2]string{l.RecordType(), l.LineOfBusiness()}]; !ok || l.Version() != want || l.RecordType() == "0001" {
			continue
		}
		if l.RecordType() == "9999" {
			trailer = gdv.NewRecordBuilder(l)
			continue
		}
		if err := w.Write(gdv.NewRecordBuilder(l)); err != nil {
			t.Fatalf("%s %s part %s: %v", l.RecordType(), l.LineOfBusiness(), l.Part(), err)
		}
		layouts = append(layouts, l)
	}
	if err := w.End(trailer); err != nil {
		t.Fatal(err)
	}
	return out.Bytes(), layouts
}

// A file made of a record of every layout of a release reads back through Reader, Writer and
// portfolio as what it is: every record has the layout it was built from, the Writer gives the
// bytes back, and the package has its header and its trailer, in every line ending.
func TestRealFileOfEveryLayoutOfAReleaseRoundTrips(t *testing.T) {
	c := needRealCatalog(t)
	for _, tt := range releaseDates {
		for _, end := range []gdv.LineEnding{gdv.CRLF, gdv.LF, gdv.NoLineEnding} {
			t.Run(tt.date+"/"+end.String(), func(t *testing.T) {
				file, layouts := fileOfRelease(t, c, tt.date, end)
				if len(layouts) != tt.layouts {
					t.Fatalf("%d layouts written, want %d", len(layouts), tt.layouts)
				}
				header, _ := gdv.NewHeader(tt.date, gdv.WithCatalog(orZero(c)))
				var records []*gdv.Record
				for r, err := range gdv.NewReader(bytes.NewReader(file), gdv.WithCatalog(orZero(c))).Records() {
					if err != nil {
						t.Fatal(err)
					}
					records = append(records, r)
				}
				if want := len(header) + len(layouts) + 1; len(records) != want {
					t.Fatalf("%d records read, want %d", len(records), want)
				}
				for i, l := range layouts {
					r := records[len(header)+i]
					if r.Layout() != l || r.Choice().Kind != catalog.Certain || r.Choice().VersionGuessed || len(r.Issues()) != 0 {
						t.Fatalf("record %d of %s %s part %s: layout chosen %v, kind %v, guessed %v, issues %v",
							i, l.RecordType(), l.LineOfBusiness(), l.Part(), r.Layout() == l, r.Choice().Kind, r.Choice().VersionGuessed, r.Issues())
					}
				}
				var again bytes.Buffer
				w := gdv.NewWriter(&again)
				for _, r := range records {
					if err := w.Write(r); err != nil {
						t.Fatal(err)
					}
				}
				if !bytes.Equal(again.Bytes(), file) {
					t.Error("the Writer does not give the file back")
				}
				var packages []*portfolio.Package
				for p, err := range portfolio.Packages(bldSeq(records)) {
					if err != nil {
						t.Fatal(err)
					}
					packages = append(packages, p)
				}
				if len(packages) != 1 || packages[0].Kind() != portfolio.Portfolio || len(packages[0].Header()) != len(header) || packages[0].Trailer() == nil {
					t.Errorf("%d packages; want one portfolio with a header of %d records and a trailer", len(packages), len(header))
				}
			})
		}
	}
}

// The broker statements (3001 to 3999) have 20 layouts: a package of every record between its start
// and its end reads back with the layouts it was made from, and the file is one statement.
func TestRealStatementPackageRoundTrips(t *testing.T) {
	c := needRealCatalog(t)
	var first, last *catalog.Layout
	var middle []*catalog.Layout
	for l := range c.Layouts() {
		switch {
		case l.RecordType() == "3001":
			first = l
		case l.RecordType() == "3999":
			last = l
		case l.RecordType()[0] == '3':
			middle = append(middle, l)
		}
	}
	var out bytes.Buffer
	w := gdv.NewFileWriter(&out, gdv.WithCatalog(orZero(c)))
	if err := w.Begin([]*gdv.RecordBuilder{gdv.NewRecordBuilder(first)}); err != nil {
		t.Fatal(err)
	}
	for _, l := range middle {
		if err := w.Write(gdv.NewRecordBuilder(l)); err != nil {
			t.Fatalf("%s part %s: %v", l.RecordType(), l.Part(), err)
		}
	}
	if err := w.End(gdv.NewRecordBuilder(last)); err != nil {
		t.Fatal(err)
	}
	if len(middle) != 18 {
		t.Errorf("%d statement layouts between the first and the last record, want 18", len(middle))
	}
	var records []*gdv.Record
	for r, err := range gdv.NewReader(&out, gdv.WithCatalog(orZero(c))).Records() {
		if err != nil {
			t.Fatal(err)
		}
		records = append(records, r)
	}
	if len(records) != len(middle)+2 {
		t.Fatalf("%d records read, want %d", len(records), len(middle)+2)
	}
	for i, l := range middle {
		if records[i+1].Layout() != l {
			t.Errorf("record %d of %s part %s has another layout", i+1, l.RecordType(), l.Part())
		}
	}
	var packages []*portfolio.Package
	for p, err := range portfolio.Packages(bldSeq(records)) {
		if err != nil {
			t.Fatal(err)
		}
		packages = append(packages, p)
	}
	if len(packages) != 1 || packages[0].Kind() != portfolio.Statement {
		t.Errorf("%d packages, want one statement", len(packages))
	}
}

// bldSeq is a sequence of records without errors, for portfolio.Packages.
func bldSeq(records []*gdv.Record) iter.Seq2[*gdv.Record, error] {
	return func(yield func(*gdv.Record, error) bool) {
		for _, r := range records {
			if !yield(r, nil) {
				return
			}
		}
	}
}

// Every value of every hard discriminator of every release can be built, and the record reads back
// with its layout under the header of that release: no lock of the builder makes a record of the
// description unbuildable. The counts are measured on the catalog of seven releases (a layout that
// several releases share is counted once for each).
func TestRealEveryValueOfEveryHardDiscriminatorIsBuildable(t *testing.T) {
	c := needRealCatalog(t)
	discriminators, values, notAField, refused, notCertain := 0, 0, 0, 0, 0
	for _, tt := range releaseDates {
		rel, _ := c.Release(tt.date)
		versions := map[[2]string]string{}
		for _, v := range rel.Versions {
			versions[[2]string{v.RecordType, v.Line}] = v.Version
		}
		header, err := gdv.NewHeader(tt.date, gdv.WithCatalog(orZero(c)))
		if err != nil {
			t.Fatal(err)
		}
		var records [][]byte
		for _, b := range header {
			records = append(records, b.Bytes())
		}
		h := c.Header(records)
		for l := range c.Layouts() {
			if want, ok := versions[[2]string{l.RecordType(), l.LineOfBusiness()}]; !ok || l.Version() != want {
				continue
			}
			for _, d := range l.Discriminators() {
				if d.Weak {
					continue
				}
				discriminators++
				for _, v := range d.Values {
					values++
					b := gdv.NewRecordBuilder(l)
					f, ok := l.FieldAt(d.Pos)
					if !ok || f.Len != len(v) {
						notAField++
						continue
					}
					if err := b.SetRaw(f, []byte(v)); err != nil {
						refused++
						continue
					}
					if got := c.Choose(h, b.Bytes()); got.Kind != catalog.Certain || got.Layout != l {
						notCertain++
					}
				}
			}
		}
	}
	t.Logf("%d hard discriminators, %d values, %d at no field of their length, %d refused, %d not read back", discriminators, values, notAField, refused, notCertain)
	if notAField != 0 || refused != 0 || notCertain != 0 {
		t.Errorf("of %d values: %d at no field of their length, %d refused, %d not read back Certain with their layout; want none", values, notAField, refused, notCertain)
	}
	if discriminators == 0 || values <= discriminators {
		t.Errorf("%d hard discriminators with %d values: the catalog has some with several values", discriminators, values)
	}
}

// A package read after another one must get its own header version, whichever
// release the one before was and whether or not its trailer 9999 is there: for
// every ordered pair of the seven releases, the part 1 of the second header is read
// in the header version its own bytes name.
func TestRealHeaderOfEveryReleaseIsReadAfterEveryOtherRelease(t *testing.T) {
	c := needRealCatalog(t)
	headerOf := func(date string) (version string, records [][]byte) {
		rel, ok := c.Release(date)
		if !ok {
			t.Fatalf("the catalog has no release %s", date)
		}
		for _, v := range rel.Versions {
			if v.RecordType == "0001" && v.Line == "" {
				version = v.Version
			}
		}
		parts, err := gdv.NewHeader(date, gdv.WithCatalog(orZero(c)))
		if err != nil {
			t.Fatal(err)
		}
		for _, b := range parts {
			records = append(records, b.Bytes())
		}
		return version, records
	}
	trailer := bytes.Repeat([]byte(" "), catalog.RecordLen)
	copy(trailer, "9999")
	trailer[catalog.RecordLen-1] = '1'
	for _, first := range releaseDates {
		for _, second := range releaseDates {
			for _, withTrailer := range []bool{false, true} {
				name := first.date + " then " + second.date
				if withTrailer {
					name += " with trailer"
				}
				t.Run(name, func(t *testing.T) {
					_, one := headerOf(first.date)
					want, two := headerOf(second.date)
					var between [][]byte
					if withTrailer {
						between = [][]byte{trailer}
					}
					lines := slices.Concat(one, between, two)
					var file bytes.Buffer
					for _, l := range lines {
						file.Write(append(slices.Clone(l), '\n'))
					}
					var got []string
					for r, err := range gdv.NewReader(&file, gdv.WithCatalog(orZero(c))).Records() {
						if err != nil {
							t.Fatal(err)
						}
						got = append(got, r.Choice().Version)
					}
					if len(got) != len(lines) {
						t.Fatalf("read %d records, want %d", len(got), len(lines))
					}
					for i, v := range got[len(lines)-len(two):] {
						if v != want {
							t.Errorf("header record %d of the second package is read in version %s, want %s", i+1, v, want)
						}
					}
				})
			}
		}
	}
}

// The header names the period of the delivery in one field of 16 bytes that holds two dates; every
// header version of every release has them as two fields, both readable as dates (one layout of part 1
// per header version of the seven releases).
func TestRealHeaderPeriodIsTwoDatesInEveryHeaderVersion(t *testing.T) {
	c := needRealCatalog(t)
	layouts := 0
	for l := range c.Layouts() {
		if l.RecordType() != "0001" || l.Part() != "1" {
			continue
		}
		layouts++
		from, okFrom := l.FieldAt(70)
		until, okUntil := l.FieldAt(78)
		if !okFrom || !okUntil || from.Pos != 70 || until.Pos != 78 || from.Len != 8 || until.Len != 8 ||
			from.Kind != catalog.Date || until.Kind != catalog.Date || from.Name != "Zeitraum vom" || until.Name != "Zeitraum bis" {
			t.Errorf("header version %s: period fields %+v and %+v, want two dates of 8 bytes at 70 and 78", l.Version(), from, until)
		}
	}
	if layouts != 6 {
		t.Errorf("%d layouts of 0001 part 1, want 6 (header versions 2.0 to 2.5)", layouts)
	}
}

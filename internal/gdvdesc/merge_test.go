// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

// release makes the data of one release of invented content: one record type
// 0100 whose part has the version and fields given, and the release date.
func releaseData(date, version string, fields ...catalog.Field) catalog.Data {
	return catalog.Data{
		Sources:  []catalog.Source{{Name: "release " + date, Date: date, SHA256: strings.Repeat("0", 64)}},
		Layouts:  []catalog.LayoutData{{RecordType: "0100", Part: "1", PartPos: 256, Version: version, Fields: fields}},
		Releases: []catalog.ReleaseData{{Date: date, Versions: []catalog.VersionData{{RecordType: "0100", Version: version}}}},
	}
}

// rest is the field the other fields leave, so that a part covers 256 bytes.
func fieldsOf(extra ...catalog.Field) []catalog.Field {
	out := slices.Clone(extra)
	pos := 1
	for _, f := range extra {
		pos = max(pos, f.End()+1)
	}
	if pos <= 255 {
		out = append(out, catalog.Field{Name: "Daten", Pos: pos, Len: 256 - pos})
	}
	return append(out, catalog.Field{Name: "Satznummer", Pos: 256, Len: 1, Kind: catalog.Numeric})
}

func TestMergeListsEveryReleaseNewestFirstAndEveryVersionOnce(t *testing.T) {
	old := releaseData("2018-07-01", "1.0", fieldsOf(catalog.Field{Name: "A", Pos: 1, Len: 4})...)
	cur := releaseData("2023-12-01", "1.1", fieldsOf(catalog.Field{Name: "A", Pos: 1, Len: 4})...)
	got, err := Merge(old, cur)
	if err != nil {
		t.Fatal(err)
	}
	var dates []string
	for _, r := range got.Releases {
		dates = append(dates, r.Date)
	}
	if !slices.Equal(dates, []string{"2023-12-01", "2018-07-01"}) {
		t.Errorf("releases = %v, want newest first", dates)
	}
	if len(got.Layouts) != 2 || len(got.Sources) != 2 || got.Sources[0].Date != "2023-12-01" {
		t.Errorf("layouts = %d, sources = %+v, want both versions and both sources, newest first", len(got.Layouts), got.Sources)
	}
	if _, err := catalog.New(got); err != nil {
		t.Errorf("catalog.New: %v", err)
	}
}

func TestMergeKeepsAPartOfTheSameVersionOnce(t *testing.T) {
	f := fieldsOf(catalog.Field{Name: "A", Pos: 1, Len: 4})
	got, err := Merge(releaseData("2018-07-01", "1.0", f...), releaseData("2023-12-01", "1.0", f...))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Layouts) != 1 {
		t.Errorf("layouts = %d, want the one both releases describe", len(got.Layouts))
	}
}

// A page of the same version that differs only in the value table of a field
// (release 2018 has none where 2023 has one): the newest release gives the table.
func TestMergeTakesTheTableOfTheNewestReleaseForTheSameVersion(t *testing.T) {
	older := releaseData("2018-07-01", "1.0", fieldsOf(catalog.Field{Name: "A", Pos: 1, Len: 1})...)
	newer := releaseData("2023-12-01", "1.0", fieldsOf(catalog.Field{Name: "A", Pos: 1, Len: 1, Table: "t"})...)
	newer.Tables = []catalog.TableData{{Name: "t", Entries: []catalog.Entry{{Key: "1", Text: "eins"}}}}
	got, err := Merge(older, newer)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Layouts) != 1 || got.Layouts[0].Fields[0].Table != "t" || len(got.Tables) != 1 {
		t.Errorf("layouts = %+v, tables = %+v, want the newest layout and its table", got.Layouts, got.Tables)
	}
	if _, err := catalog.New(got); err != nil {
		t.Errorf("catalog.New: %v", err)
	}
}

// Release 2018 has typos in names that 2023 corrected within the same version
// ("Ürsprüngliches", "Todesfalleistung"): the position, length and kind are the
// same, so the part is the same, and the name is that of the newest release.
func TestMergeTakesTheNameOfTheNewestReleaseForTheSameVersion(t *testing.T) {
	older := releaseData("2018-07-01", "1.0", fieldsOf(catalog.Field{Name: "Todesfalleistung", Pos: 1, Len: 4})...)
	newer := releaseData("2023-12-01", "1.0", fieldsOf(catalog.Field{Name: "Todesfallleistung", Pos: 1, Len: 4})...)
	got, err := Merge(older, newer)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Layouts) != 1 || got.Layouts[0].Fields[0].Name != "Todesfallleistung" {
		t.Errorf("layouts = %+v, want the newest name once", got.Layouts)
	}
}

// A field that differs in more than its table or name is a real difference: both
// descriptions stay, and catalog.New decides (fillers give way, fields conflict).
func TestMergeLeavesRealDifferencesToTheCatalog(t *testing.T) {
	a := catalog.Field{Name: "A", Pos: 1, Len: 4}
	filler := catalog.Field{Name: "Leerstellen", Pos: 1, Len: 4, Filler: true}
	other := catalog.Field{Name: "B", Pos: 3, Len: 4}
	tests := []struct {
		name         string
		older, newer catalog.Field
		wantErr      bool
	}{
		{"filler in the older release", filler, a, false},
		{"filler in the newer release", a, filler, false},
		{"two different fields", other, a, true},
		{"the same name with another length", catalog.Field{Name: "A", Pos: 1, Len: 3}, a, true},
		{"the same name with another kind", catalog.Field{Name: "A", Pos: 1, Len: 4, Kind: catalog.Numeric}, a, true},
		{"the same name with other decimals", catalog.Field{Name: "A", Pos: 1, Len: 4, Kind: catalog.Numeric, Decimals: 2}, catalog.Field{Name: "A", Pos: 1, Len: 4, Kind: catalog.Numeric}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Merge(releaseData("2018-07-01", "1.0", fieldsOf(tt.older)...), releaseData("2023-12-01", "1.0", fieldsOf(tt.newer)...))
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Layouts) != 2 {
				t.Fatalf("layouts = %d, want both kept for the catalog to merge", len(got.Layouts))
			}
			_, err = catalog.New(got)
			if (err != nil) != tt.wantErr {
				t.Errorf("catalog.New err = %v, want an error: %t", err, tt.wantErr)
			}
		})
	}
}

func TestMergeTakesLinesOfTheNewestReleaseAndTablesOfAll(t *testing.T) {
	older := releaseData("2018-07-01", "1.0", fieldsOf(catalog.Field{Name: "A", Pos: 1, Len: 1, Table: "old"}, catalog.Field{Name: "B", Pos: 2, Len: 1, Table: "same"})...)
	older.LinesOfBusiness = []catalog.LineOfBusinessData{{Code: "241", Group: "510"}, {Code: "510"}}
	older.Tables = []catalog.TableData{
		{Name: "old", Entries: []catalog.Entry{{Key: "1", Text: "a"}}},
		{Name: "same", Entries: []catalog.Entry{{Key: "1", Text: "alt"}}},
	}
	newer := releaseData("2023-12-01", "1.1", fieldsOf(catalog.Field{Name: "B", Pos: 2, Len: 1, Table: "same"})...)
	newer.LinesOfBusiness = []catalog.LineOfBusinessData{{Code: "241"}, {Code: "510"}}
	newer.Tables = []catalog.TableData{{Name: "same", Entries: []catalog.Entry{{Key: "1", Text: "neu"}}}}
	got, err := Merge(older, newer)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.LinesOfBusiness, newer.LinesOfBusiness) {
		t.Errorf("lines = %+v, want those of the newest release", got.LinesOfBusiness)
	}
	text := map[string]string{}
	for _, tb := range got.Tables {
		text[tb.Name] = tb.Entries[0].Text
	}
	if len(text) != 2 || text["old"] != "a" || text["same"] != "neu" {
		t.Errorf("tables = %v, want old's own table and the newest content of the shared name", text)
	}
	if _, err := catalog.New(got); err != nil {
		t.Errorf("catalog.New: %v", err)
	}
}

func TestMergeHeaderSlotsPerHeaderVersion(t *testing.T) {
	slot := func(header string, pos int) catalog.HeaderSlotData {
		return catalog.HeaderSlotData{HeaderVersion: header, Part: "1", Pos: pos, RecordType: "0100"}
	}
	mk := func(date string, slots ...catalog.HeaderSlotData) catalog.Data {
		d := releaseData(date, "1.0", fieldsOf()...)
		d.HeaderSlots = slots
		return d
	}
	t.Run("two header versions", func(t *testing.T) {
		got, err := Merge(mk("2018-07-01", slot("2.4", 10)), mk("2023-12-01", slot("2.5", 10), slot("2.5", 20)))
		if err != nil || len(got.HeaderSlots) != 3 {
			t.Errorf("slots = %+v, err = %v, want 3", got.HeaderSlots, err)
		}
	})
	t.Run("the same header version, the same slots", func(t *testing.T) {
		got, err := Merge(mk("2018-07-01", slot("2.5", 20), slot("2.5", 10)), mk("2023-12-01", slot("2.5", 10), slot("2.5", 20)))
		if err != nil || len(got.HeaderSlots) != 2 {
			t.Errorf("slots = %+v, err = %v, want the 2 of one header version once", got.HeaderSlots, err)
		}
	})
	t.Run("the same header version, other slots", func(t *testing.T) {
		_, err := Merge(mk("2018-07-01", slot("2.5", 10)), mk("2023-12-01", slot("2.5", 12)))
		if !errors.Is(err, ErrDescription) {
			t.Errorf("err = %v, want ErrDescription", err)
		}
	})
}

func TestMergeRefusesWhatCannotBeOrdered(t *testing.T) {
	f := fieldsOf()
	noRelease := releaseData("2018-07-01", "1.0", f...)
	noRelease.Releases = nil
	two := releaseData("2018-07-01", "1.0", f...)
	two.Releases = append(two.Releases, catalog.ReleaseData{Date: "2015-06-01"})
	for name, in := range map[string][]catalog.Data{
		"nothing":                  nil,
		"a release without a date": {noRelease},
		"two dates in one release": {two},
		"the same date twice":      {releaseData("2018-07-01", "1.0", f...), releaseData("2018-07-01", "1.1", f...)},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Merge(in...); !errors.Is(err, ErrDescription) {
				t.Errorf("err = %v, want ErrDescription", err)
			}
		})
	}
}

func TestMergeOfOneReleaseIsThatRelease(t *testing.T) {
	d := releaseData("2023-12-01", "1.0", fieldsOf(catalog.Field{Name: "A", Pos: 1, Len: 4})...)
	got, err := Merge(d)
	if err != nil || len(got.Layouts) != 1 || len(got.Releases) != 1 {
		t.Errorf("got %+v, err = %v", got, err)
	}
}

// A line of business that an older directory lists and the newest does not
// (041 and 029 of 2007 and 2009, listed without a group) is kept, and a record
// of it never gets the fallback layouts: nothing says which records it uses,
// and the fallback would read its fields wrongly without a sign. A line that an
// older directory sends to a group keeps the group, if the group is still a line
// of the directory.
func TestMergeKeepsLinesOnlyAnOlderDirectoryKnowsWithoutAFallback(t *testing.T) {
	older := releaseData("2009-11-01", "1.0", fieldsOf()...)
	older.LinesOfBusiness = []catalog.LineOfBusinessData{
		{Code: "040"},
		{Code: "041"},
		{Code: "029"},
		{Code: "042", Group: "040"}, // an older group that the newest directory has
		{Code: "043", Group: "046"}, // a group that is gone
		{Code: "045", NoLineRecords: true},
	}
	newer := releaseData("2023-12-01", "1.1", fieldsOf()...)
	newer.LinesOfBusiness = []catalog.LineOfBusinessData{{Code: "040"}, {Code: "044"}}
	got, err := Merge(older, newer)
	if err != nil {
		t.Fatal(err)
	}
	want := []catalog.LineOfBusinessData{
		{Code: "040"},
		{Code: "044"},
		{Code: "029", NoLineRecords: true},
		{Code: "041", NoLineRecords: true},
		{Code: "042", Group: "040"},
		{Code: "043", NoLineRecords: true},
		{Code: "045", NoLineRecords: true},
	}
	slices.SortFunc(got.LinesOfBusiness, func(a, b catalog.LineOfBusinessData) int { return strings.Compare(a.Code, b.Code) })
	slices.SortFunc(want, func(a, b catalog.LineOfBusinessData) int { return strings.Compare(a.Code, b.Code) })
	if !slices.Equal(got.LinesOfBusiness, want) {
		t.Errorf("lines = %+v\nwant    %+v", got.LinesOfBusiness, want)
	}
	if _, err := catalog.New(got); err != nil {
		t.Errorf("catalog.New: %v", err)
	}
}

// The page versions of a part can differ under one header version (2018 has
// pages of 2.1 under 2.2, with the same fields as the pages of 2.2): the layouts
// are the same part and the newer one is kept. Pages of different versions that
// differ in their fields are refused, because what a filler leaves empty on a
// page of 2.1 is not known to be empty on a page of 2.2.
func TestMergeReleasesHandlesPagesOfDifferentVersions(t *testing.T) {
	field := catalog.Field{Name: "A", Pos: 1, Len: 4}
	other := catalog.Field{Name: "C", Pos: 1, Len: 4, Kind: catalog.Numeric}
	filler := catalog.Field{Name: "Leerstellen", Pos: 1, Len: 4, Filler: true}
	for name, tt := range map[string]struct {
		older, newer       catalog.Field
		olderPage, newPage string
		wantErr            bool
		wantLayouts        int
	}{
		"the same fields on other page versions":   {field, field, "2.1", "2.2", false, 1},
		"a filler against a field, other pages":    {filler, field, "2.1", "2.2", true, 0},
		"other fields, other pages":                {other, field, "2.1", "2.2", true, 0},
		"a filler against a field, same pages":     {filler, field, "2.2", "2.2", false, 2},
		"a filler against a field, page not known": {filler, field, "", "2.2", false, 2},
	} {
		t.Run(name, func(t *testing.T) {
			older := Release{Data: releaseData("2018-07-01", "2.2", fieldsOf(tt.older)...), PageVersions: []string{tt.olderPage}}
			newer := Release{Data: releaseData("2023-12-01", "2.2", fieldsOf(tt.newer)...), PageVersions: []string{tt.newPage}}
			got, err := MergeReleases(older, newer)
			if tt.wantErr {
				if !errors.Is(err, ErrDescription) {
					t.Fatalf("err = %v, want ErrDescription", err)
				}
				return
			}
			if err != nil || len(got.Layouts) != tt.wantLayouts {
				t.Errorf("layouts = %d, err = %v, want %d layouts", len(got.Layouts), err, tt.wantLayouts)
			}
		})
	}
	if _, err := MergeReleases(Release{Data: releaseData("2018-07-01", "2.2", field), PageVersions: []string{"2.1", "2.2"}}); err == nil {
		t.Error("MergeReleases accepted two page versions for one layout")
	}
}

// copyData is a release of one part whose byte 10 is the copy of the part number
// (a field and a weak discriminator, as in the pages since 2013) or the filler
// that an earlier release has there.
func copyData(date string, copyAt10 bool) catalog.Data {
	d := releaseData(date, "1.5", fieldsOf(catalog.Field{Name: "A", Pos: 1, Len: 4})...)
	filler := catalog.Field{Name: "Leerstellen", Pos: 10, Len: 1, Filler: true}
	if copyAt10 {
		d.Layouts[0].Discriminators = []catalog.Discriminator{{Pos: 10, Values: []string{"1"}, Weak: true}}
		filler = catalog.Field{Name: "Satznummer", Pos: 10, Len: 1, Kind: catalog.Numeric}
	}
	d.Layouts[0].Fields = slices.DeleteFunc(slices.Clone(d.Layouts[0].Fields), func(f catalog.Field) bool { return f.Name == "Daten" })
	d.Layouts[0].Fields = append(d.Layouts[0].Fields,
		catalog.Field{Name: "Daten", Pos: 5, Len: 5}, filler, catalog.Field{Name: "Daten", Pos: 11, Len: 245})
	slices.SortFunc(d.Layouts[0].Fields, func(a, b catalog.Field) int { return a.Pos - b.Pos })
	return d
}

// A release adds the copy of the part number to a version in what an earlier
// release has as filler (0220.140 part 2 in 1.5, since 2013): the part is one,
// whichever release is older, and the copy is a weak discriminator of it.
func TestMergeGivesTheCopyOfTheNewerReleaseToTheFillerOfTheOlderOne(t *testing.T) {
	for name, order := range map[string][2]bool{"copy in the newer release": {false, true}, "copy in the older release": {true, false}} {
		t.Run(name, func(t *testing.T) {
			got, err := Merge(copyData("2009-11-01", order[0]), copyData("2013-07-01", order[1]))
			if err != nil {
				t.Fatal(err)
			}
			c, err := catalog.New(got)
			if err != nil {
				t.Fatal(err)
			}
			if n := len(slices.Collect(c.Layouts())); n != 1 {
				t.Fatalf("%d layouts, want the one part of both releases", n)
			}
			rec := []byte(strings.Repeat(" ", catalog.RecordLen))
			copy(rec, "0100")
			copy(rec[catalog.RecordLen-1:], "1")
			copy(rec[9:], "1")
			if ch := c.Choose(catalog.Header{}, rec); ch.Kind != catalog.Certain {
				t.Errorf("a record of the part: %v, want Certain", ch.Kind)
			}
		})
	}
}

// What the older release has at the copy's byte is a field, not a filler: nothing
// says the two are the same part, and both stay.
func TestMergeDoesNotGiveTheCopyToAFieldOfTheOlderRelease(t *testing.T) {
	older := copyData("2009-11-01", true)
	older.Layouts[0].Discriminators = nil
	older.Layouts[0].Fields[slices.IndexFunc(older.Layouts[0].Fields, func(f catalog.Field) bool { return f.Pos == 10 })].Name = "Etwas anderes"
	got, err := Merge(older, copyData("2013-07-01", true))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Layouts) != 2 {
		t.Errorf("%d layouts, want both: the older one has a field where the newer one has the copy", len(got.Layouts))
	}
	if len(got.Layouts[1].Discriminators) != 0 {
		t.Errorf("the older layout got the discriminators %+v", got.Layouts[1].Discriminators)
	}
}

// Only a weak discriminator is a copy that may be given on: the strong one that
// both descriptions of the part share stays as it is, also where one of them has
// a filler.
func TestMergeNeverMakesAStrongDiscriminatorWeak(t *testing.T) {
	strong := []catalog.Discriminator{{Pos: 10, Values: []string{"1"}}}
	older, newer := copyData("2009-11-01", false), copyData("2013-07-01", true) // a filler at 10 in one, a field in the other
	older.Layouts[0].Discriminators, newer.Layouts[0].Discriminators = slices.Clone(strong), slices.Clone(strong)
	got, err := Merge(older, newer)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Layouts) != 2 {
		t.Fatalf("%d layouts, want both", len(got.Layouts))
	}
	for _, l := range got.Layouts {
		if !reflect.DeepEqual(l.Discriminators, strong) {
			t.Errorf("discriminators = %+v, want the strong one alone", l.Discriminators)
		}
	}
}

// Two newer descriptions of the part carry the same copy: the oldest, with a
// filler there, takes it once, not once from each.
func TestMergeGivesTheCopyOnceWhenTwoReleasesHaveIt(t *testing.T) {
	older := copyData("2009-11-01", false)
	middle := copyData("2013-07-01", true)
	// a real difference elsewhere keeps the two descriptions with the copy apart
	middle.Layouts[0].Fields[0].Kind = catalog.Numeric
	newest := copyData("2015-07-01", true)
	got, err := Merge(older, middle, newest)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Layouts) != 3 {
		t.Fatalf("%d layouts, want 3", len(got.Layouts))
	}
	for _, l := range got.Layouts {
		if n := len(l.Discriminators); n != 1 {
			t.Errorf("a layout has %d discriminators %+v, want the copy once", n, l.Discriminators)
		}
	}
}

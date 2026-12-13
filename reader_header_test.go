// SPDX-License-Identifier: MIT

package gdv_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// headerVersionCatalog has the header 0001 (parts 1 and 2), the record type 0300
// in the versions 1.5 and 1.9 with the amount at different places, and the
// trailer 9999. The header holds the version of 0300 at byte 99 of part 1, and
// at byte 99 of part 3 the version of 0400 (that has two versions, too).
func headerVersionCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	versioned := func(recordType, version string, pos int) catalog.LayoutData {
		return catalog.LayoutData{
			RecordType: recordType, Part: "1", PartPos: 256, Version: version,
			Fields: []catalog.Field{{Name: "Amount", Pos: pos, Len: 8}},
		}
	}
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{
			{RecordType: "0001", Part: "1", PartPos: 256, Version: "2.5"},
			{RecordType: "0001", Part: "2", PartPos: 256, Version: "2.5"},
			{RecordType: "0001", Part: "3", PartPos: 256, Version: "2.5"},
			versioned("0300", "1.5", 44), versioned("0300", "1.9", 60),
			versioned("0400", "1.1", 44), versioned("0400", "1.2", 60),
			{RecordType: "9999", Part: "1", PartPos: catalog.NoPartNumber, Version: "1.1"},
		},
		HeaderSlots: []catalog.HeaderSlotData{
			{HeaderVersion: "2.5", Part: "1", Pos: 96, RecordType: "0001"},
			{HeaderVersion: "2.5", Part: "1", Pos: 99, RecordType: "0300"},
			{HeaderVersion: "2.5", Part: "3", Pos: 99, RecordType: "0400"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// headerRecord is an invented header record 0001 of the given part.
func headerRecord(part string, at map[int]string) *builder {
	r := newRecord("0001", "").set(256, part)
	for pos, s := range at {
		r.set(pos, s)
	}
	return r
}

func versions(t *testing.T, c *catalog.Catalog, records ...*builder) []string {
	t.Helper()
	var got []string
	for _, r := range readAll(t, c, "\n", records...) {
		got = append(got, r.Choice().Version)
	}
	return got
}

func TestReaderPassesTheHeaderOfThePackage(t *testing.T) {
	t.Parallel()
	c := headerVersionCatalog(t)
	body := func(recordType string) *builder { return newRecord(recordType, "").set(256, "1") }
	tests := []struct {
		name    string
		records []*builder
		want    []string // the version of each record, "" for those without
	}{
		{"records of the package follow its header", []*builder{
			headerRecord("1", map[int]string{96: "2.5", 99: "1.5"}), body("0300"), body("0300"),
		}, []string{"2.5", "1.5", "1.5"}},
		{"each package has its own header", []*builder{
			headerRecord("1", map[int]string{96: "2.5", 99: "1.5"}), body("0300"), newRecord("9999", "").set(256, "1"),
			headerRecord("1", map[int]string{96: "2.5", 99: "1.9"}), body("0300"),
		}, []string{"2.5", "1.5", "1.1", "2.5", "1.9"}},
		{"the trailer ends the header", []*builder{
			headerRecord("1", map[int]string{96: "2.5", 99: "1.5"}), newRecord("9999", "").set(256, "1"), body("0300"),
		}, []string{"2.5", "1.1", "1.9"}}, // no header: the newest version
		{
			"no header before the first 0001",
			[]*builder{body("0300"), headerRecord("1", map[int]string{99: "1.5"}), body("0300")},
			[]string{"1.9", "2.5", "1.5"},
		},
		{"a header of three parts: the slots of all count", []*builder{
			headerRecord("1", map[int]string{96: "2.5", 99: "1.5"}), headerRecord("2", nil), headerRecord("3", map[int]string{99: "1.1"}), body("0300"), body("0400"),
		}, []string{"2.5", "2.5", "2.5", "1.5", "1.1"}},
		{"a part 1 starts a package even right after another header", []*builder{
			headerRecord("1", map[int]string{96: "2.5", 99: "1.5"}), headerRecord("1", map[int]string{96: "2.5", 99: "1.9"}), body("0300"),
		}, []string{"2.5", "2.5", "1.9"}},
		{"parts without their part 1 still make a header", []*builder{
			headerRecord("3", map[int]string{99: "1.1"}), body("0400"),
		}, []string{"2.5", "1.1"}},
		{"a part 3 behind other records starts a package with its own header", []*builder{
			headerRecord("1", map[int]string{96: "2.5", 99: "1.5"}), body("0300"), headerRecord("3", map[int]string{99: "1.1"}), body("0300"),
		}, []string{"2.5", "1.5", "2.5", "1.9"}},
		{"another part number is no part of the header", []*builder{
			headerRecord("1", map[int]string{96: "2.5", 99: "1.5"}), headerRecord("4", map[int]string{99: "1.1"}), body("0300"),
		}, []string{"2.5", "2.5", "1.5"}},
		{"a new 0001 behind other records starts a new header", []*builder{
			headerRecord("1", map[int]string{96: "2.5", 99: "1.5"}), body("0300"),
			headerRecord("1", map[int]string{96: "2.5", 99: "1.9"}), body("0300"),
		}, []string{"2.5", "1.5", "2.5", "1.9"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := versions(t, c, tt.records...)
			if strings.Join(got, " ") != strings.Join(tt.want, " ") {
				t.Errorf("versions = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestReaderKeepsOnlyTheFirstSixteenHeaderRecords(t *testing.T) {
	t.Parallel()
	// A file may repeat parts of the header without end; the reader keeps 16, so
	// memory does not depend on the file. Part 3 behind 15 records of part 2 is
	// the 17th and lost; behind 14 it is the 16th and still counts.
	c := headerVersionCatalog(t)
	for repeated, want := range map[int]string{14: "1.1", 15: "1.2"} {
		records := []*builder{headerRecord("1", map[int]string{96: "2.5"})}
		for range repeated {
			records = append(records, headerRecord("2", nil))
		}
		records = append(records, headerRecord("3", map[int]string{99: "1.1"}), newRecord("0400", "").set(256, "1"))
		got := versions(t, c, records...)
		if last := got[len(got)-1]; last != want {
			t.Errorf("%d records of part 2, then part 3: version of 0400 = %q, want %q", repeated, last, want)
		}
	}
}

func TestReaderIgnoresPiecesOfCutLinesAsHeaders(t *testing.T) {
	t.Parallel()
	c := headerVersionCatalog(t)
	header := headerRecord("1", map[int]string{96: "2.5", 99: "1.5"}).String()
	body := newRecord("0300", "").set(256, "1").String()
	// A line over 4 KiB is cut into pieces of 4096 bytes; the second piece starts
	// with "0001" and is no header, the first one is too long to be a record.
	// Another line over 256 bytes starts with 0001 and is no record either.
	cut := strings.Repeat("0001", 1024) + "0001" + strings.Repeat("x", 100)
	tooLong := "0001" + strings.Repeat("x", 300)
	// Both come after a record of another type, where a header would start anew.
	file := strings.Join([]string{header, body, cut, body, tooLong, body}, "\n") + "\n"
	var last *gdv.Record
	for r, err := range gdv.NewReader(strings.NewReader(file), gdv.WithCatalog(orZero(c))).Records() {
		if err != nil {
			t.Fatal(err)
		}
		last = r
	}
	if got := last.Choice().Version; got != "1.5" {
		t.Errorf("version = %q, want 1.5: pieces of a long line must not replace the header", got)
	}
}

func TestReaderWithoutACatalogHasNoHeaderToKeep(t *testing.T) {
	t.Parallel()
	file := headerRecord("1", map[int]string{96: "2.5"}).String() + "\n" + newRecord("0300", "").String() + "\n"
	for r, err := range gdv.NewReader(strings.NewReader(file), gdv.WithCatalog(new(catalog.Catalog))).Records() {
		if err != nil {
			t.Fatal(err)
		}
		if r.Layout() != nil {
			t.Error("a record has a layout without a catalog")
		}
	}
}

func TestReaderReportsAVersionTheCatalogDoesNotKnowOnceOnTheHeader(t *testing.T) {
	t.Parallel()
	c := headerVersionCatalog(t)
	body := newRecord("0300", "").set(256, "1")
	tests := []struct {
		name       string
		slot       string
		wantHeader []gdv.IssueKind
	}{
		{"a version the catalog has", "1.5", nil},
		// 1.7 lies between 1.5 and 1.9: the records are read as 1.5, and the
		// header, the evidence, says the file names something else.
		{"a version it has not", "1.7", []gdv.IssueKind{gdv.VersionUnknown}},
		{"bytes that are no version", ".13", []gdv.IssueKind{gdv.VersionUnknown}},
		// A blank slot is no claim; the guess is in Choice, not an issue.
		{"a blank slot", "   ", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			recs := readAll(t, c, "\n", headerRecord("1", map[int]string{96: "2.5", 99: tt.slot}), body, body)
			var kinds []gdv.IssueKind
			for _, is := range recs[0].Issues() {
				kinds = append(kinds, is.Kind)
			}
			if !slices.Equal(kinds, tt.wantHeader) {
				t.Fatalf("issues of the header record = %v, want %v", kinds, tt.wantHeader)
			}
			if is := recs[0].Issues(); len(is) == 1 && (is[0].RecordType != "0001" || is[0].Part != "1" || is[0].Line != 1) {
				t.Errorf("issue = %+v, want it to say line 1, record type 0001, part 1", is[0])
			}
			for _, r := range recs[1:] {
				if is := r.Issues(); len(is) != 0 {
					t.Errorf("a data record has issues %v: the header says it once", is)
				}
			}
		})
	}
}

func TestReaderTakesUTF8HeaderRecordsOf257BytesAsHeaders(t *testing.T) {
	t.Parallel()
	c := headerVersionCatalog(t)
	// the umlaut makes the record 257 bytes long: the part number is the last byte
	header := headerRecord("1", map[int]string{96: "2.5", 99: "1.5"}).String()
	header = header[:9] + "ä" + header[10:]
	body := newRecord("0300", "").set(256, "1").String()
	file := strings.Join([]string{header, body, header, body}, "\n") + "\n"
	n := 0
	for r, err := range gdv.NewReader(strings.NewReader(file), gdv.WithCatalog(orZero(c))).Records() {
		if err != nil {
			t.Fatal(err)
		}
		n++
		if r.RecordType() == "0001" && len(r.Raw()) != 257 {
			t.Errorf("header of %d bytes, want 257", len(r.Raw()))
		}
	}
	if n != 4 {
		t.Errorf("got %d records, want 4", n)
	}
}

// A header 0001 names its own version. The header of the package before must not
// decide it, with or without the trailer 9999 between the packages: after a
// missing trailer the next package once got the version of the one before.
func TestReaderReadsTheHeaderVersionOfANewPackageFromItsOwnBytes(t *testing.T) {
	t.Parallel()
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{
			{RecordType: "0001", Part: "1", PartPos: 256, Version: "2.3"},
			{RecordType: "0001", Part: "1", PartPos: 256, Version: "2.5"},
			{RecordType: "0001", Part: "2", PartPos: 256, Version: "2.3"},
			{RecordType: "0001", Part: "2", PartPos: 256, Version: "2.5"},
			{RecordType: "9999", Part: "1", PartPos: catalog.NoPartNumber, Version: "1.1"},
		},
		HeaderSlots: []catalog.HeaderSlotData{{HeaderVersion: "2.5", Part: "1", Pos: 96, RecordType: "0001"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	old, newer := map[int]string{96: "2.3"}, map[int]string{96: "2.5"}
	trailer := newRecord("9999", "").set(256, "1")
	tests := map[string]struct {
		records []*builder
		want    []string
	}{
		"missing trailer, older then newer": {
			[]*builder{headerRecord("1", old), headerRecord("1", newer)}, []string{"2.3", "2.5"},
		},
		"missing trailer, newer then older": {
			[]*builder{headerRecord("1", newer), headerRecord("1", old)}, []string{"2.5", "2.3"},
		},
		"trailer, older then newer": {
			[]*builder{headerRecord("1", old), trailer, headerRecord("1", newer)}, []string{"2.3", "1.1", "2.5"},
		},
		"a part 2 after the trailer has no part 1 to name the version": {
			[]*builder{headerRecord("1", old), trailer, headerRecord("2", nil)}, []string{"2.3", "1.1", "2.5"},
		},
		"a part 2 joins the part 1 before it": {
			[]*builder{headerRecord("1", old), headerRecord("2", nil)}, []string{"2.3", "2.3"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := versions(t, c, tt.records...); !slices.Equal(got, tt.want) {
				t.Errorf("versions = %v, want %v", got, tt.want)
			}
		})
	}
}

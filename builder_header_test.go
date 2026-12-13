// SPDX-License-Identifier: MIT

package gdv_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// headerLayout is an invented 0001 part with three slot fields of 3 bytes and a text field.
func headerLayout(part, version string, slotPositions ...int) catalog.LayoutData {
	fields := []catalog.Field{{Name: "Insurer", Pos: 5, Len: 5}}
	for _, pos := range slotPositions {
		fields = append(fields, catalog.Field{Name: "Slot", Pos: pos, Len: wire.VersionSlotLen})
	}
	return catalog.LayoutData{RecordType: "0001", Part: part, PartPos: bldPosPart, Version: version, Fields: fields}
}

// dataLayout is an invented part 1 of a record type with a field of the given length.
func dataLayout(recordType, line, version string, length int) catalog.LayoutData {
	return catalog.LayoutData{
		RecordType: recordType, LineOfBusiness: line, Part: "1", PartPos: bldPosPart, Version: version,
		Fields: []catalog.Field{{Name: "Data", Pos: 44, Len: length}},
	}
}

func headerData() catalog.Data {
	slot := func(part string, pos int, recordType, line string) catalog.HeaderSlotData {
		return catalog.HeaderSlotData{HeaderVersion: "2.2", Part: part, Pos: pos, RecordType: recordType, Line: line}
	}
	return catalog.Data{
		Layouts: []catalog.LayoutData{
			headerLayout("1", "2.2", 105, 108, 111), headerLayout("2", "2.2", 105, 108), headerLayout("3", "2.2"), headerLayout("1", "2.1", 105),
			// 0210 has two versions: the header names the older one, the newest is not the answer
			dataLayout("0210", "050", "2.6", 4), dataLayout("0210", "050", "2.7", 6), dataLayout("0200", "", "1.3", 4), dataLayout("0220", "050", "2.9", 4),
		},
		Releases: []catalog.ReleaseData{
			{Date: "2023-12-01", Versions: []catalog.VersionData{
				{RecordType: "0001", Version: "2.2"},
				{RecordType: "0200", Version: "1.3"},
				{RecordType: "0210", Line: "050", Version: "2.6"},
				{RecordType: "0220", Line: "050", Version: "2.9"},
			}},
			{Date: "2018-07-01", Versions: []catalog.VersionData{{RecordType: "0001", Version: "2.1"}}},
		},
		HeaderSlots: []catalog.HeaderSlotData{
			slot("1", 105, "0210", "050"), slot("1", 108, "0200", ""), slot("1", 111, "0001", ""),
			slot("2", 105, "0220", "050"), slot("2", 108, "0230", "999"), // 0230 is not in the release: the slot stays blank
			{HeaderVersion: "2.1", Part: "1", Pos: 105, RecordType: "0001"},
		},
	}
}

func headerCatalog(t *testing.T, mutate ...func(*catalog.Data)) *catalog.Catalog {
	t.Helper()
	d := headerData()
	for _, m := range mutate {
		m(&d)
	}
	c, err := catalog.New(d)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestNewHeaderFillsEverySlotWithTheVersionsOfTheRelease(t *testing.T) {
	t.Parallel()
	c := headerCatalog(t)
	got, err := gdv.NewHeader("2023-12-01", gdv.WithCatalog(orZero(c)))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("%d records, want the 3 parts of the header 2.2 in order (part 3 has no slot and must not vanish)", len(got))
	}
	want := []map[int]string{
		{bldPosType: "0001", bldPosPart: "1", 105: "2.6", 108: "1.3", 111: "2.2"},
		{bldPosType: "0001", bldPosPart: "2", 105: "2.9"}, // 108: the release has no 0230, the slot stays blank
		{bldPosType: "0001", bldPosPart: "3"},
	}
	for i, b := range got {
		if !bytes.Equal(b.Bytes(), bldBlank(want[i])) {
			t.Errorf("part %d is %q, want %q", i+1, b.Bytes(), bldBlank(want[i]))
		}
	}
}

func TestNewHeaderOfAnOlderRelease(t *testing.T) {
	t.Parallel()
	got, err := gdv.NewHeader("2018-07-01", gdv.WithCatalog(headerCatalog(t)))
	if err != nil || len(got) != 1 || !bytes.Equal(got[0].Bytes(), bldBlank(map[int]string{bldPosType: "0001", bldPosPart: "1", 105: "2.1"})) {
		t.Errorf("header of 2018-07-01: %v, %v; want one record with the header's own version 2.1", got, err)
	}
}

func TestNewHeaderForTheNewestReleaseTakesAnEmptyDate(t *testing.T) {
	t.Parallel()
	c := headerCatalog(t)
	newest, err1 := gdv.NewHeader("", gdv.WithCatalog(orZero(c)))
	named, err2 := gdv.NewHeader("2023-12-01", gdv.WithCatalog(orZero(c)))
	if err1 != nil || err2 != nil || len(newest) == 0 || len(newest) != len(named) || !bytes.Equal(newest[0].Bytes(), named[0].Bytes()) {
		t.Errorf("empty date: %v, %v; want the newest release: %v, %v", newest, err1, named, err2)
	}
}

func TestNewHeaderIsReadBackByTheCatalog(t *testing.T) {
	t.Parallel()
	c := headerCatalog(t)
	header, err := gdv.NewHeader("2023-12-01", gdv.WithCatalog(orZero(c)))
	if err != nil {
		t.Fatal(err)
	}
	var records [][]byte
	for _, b := range header {
		records = append(records, b.Bytes())
	}
	h := c.Header(records)
	if got := c.Choose(catalog.Header{}, gdv.NewRecordBuilder(bldNewLayout(t, c, "0210", "050")).Bytes()); got.Version != "2.7" {
		t.Fatalf("without a header the newest version is chosen, got %q: the test would prove nothing", got.Version)
	}
	for _, tt := range []struct{ recordType, line, want string }{{"0210", "050", "2.6"}, {"0200", "", "1.3"}, {"0001", "", "2.2"}, {"0220", "050", "2.9"}} {
		if got := c.Choose(h, bldRecord(t, c, tt.recordType, tt.line, tt.want)); got.Version != tt.want {
			t.Errorf("%s %s: version %q, want %q", tt.recordType, tt.line, got.Version, tt.want)
		}
	}
}

// bldNewLayout finds the first layout of the catalog by record type and line, nil if there is none.
func bldNewLayout(t *testing.T, c *catalog.Catalog, recordType, line string) *catalog.Layout {
	t.Helper()
	for l := range c.Layouts() {
		if l.RecordType() == recordType && l.LineOfBusiness() == line {
			return l
		}
	}
	t.Fatalf("no layout %s %s", recordType, line)
	return nil
}

// bldRecord returns the bytes of a record made from the layout of the version.
func bldRecord(t *testing.T, c *catalog.Catalog, recordType, line, version string) []byte {
	t.Helper()
	for l := range c.Layouts() {
		if l.RecordType() == recordType && l.LineOfBusiness() == line && l.Version() == version {
			return gdv.NewRecordBuilder(l).Bytes()
		}
	}
	t.Fatalf("no layout %s %s version %s", recordType, line, version)
	return nil
}

func TestNewHeaderRefusesWhatItCannotMake(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		c       *catalog.Catalog
		release string
	}{
		"an unknown release":                   {headerCatalog(t), "1999-01-01"},
		"a release that is no date":            {headerCatalog(t), "2023"},
		"a nil catalog":                        {nil, ""},
		"a zero catalog":                       {&catalog.Catalog{}, ""},
		"a release without the header version": {headerCatalog(t, func(d *catalog.Data) { d.Releases[1].Versions = nil }), "2018-07-01"},
		"a header version without slots":       {headerCatalog(t, func(d *catalog.Data) { d.Releases[1].Versions[0].Version = "2.0" }), "2018-07-01"},
		"a slot at no field":                   {headerCatalog(t, func(d *catalog.Data) { d.HeaderSlots[0].Pos = 150 }), "2023-12-01"},
		"a slot that is no field of 3 bytes":   {headerCatalog(t, func(d *catalog.Data) { d.Layouts[0].Fields[1].Len = 2 }), "2023-12-01"},
		"a blank slot at a field that is no slot": {headerCatalog(t, func(d *catalog.Data) {
			d.Layouts[0].Fields[1].Len = 2
			d.Releases[0].Versions = d.Releases[0].Versions[:1] // no version for any slot: all stay blank
		}), "2023-12-01"},
		"a part without a layout of its version": {headerCatalog(t, func(d *catalog.Data) { d.Layouts = d.Layouts[:1] }), "2023-12-01"},
		"a version longer than a slot":           {headerCatalog(t, func(d *catalog.Data) { d.Releases[0].Versions[1].Version = "10.3" }), "2023-12-01"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := gdv.NewHeader(tt.release, gdv.WithCatalog(orZero(tt.c)))
			if err == nil || got != nil {
				t.Errorf("NewHeader = %v, %v; want an error and no records", got, err)
			}
		})
	}
	if _, err := gdv.NewHeader("1999-01-01", gdv.WithCatalog(headerCatalog(t))); !errors.Is(err, gdv.ErrUnknownRelease) {
		t.Errorf("unknown release: %v, want ErrUnknownRelease", err)
	}
	if _, err := gdv.NewHeader("2023-12-01", gdv.WithCatalog(headerCatalog(t, func(d *catalog.Data) { d.Releases[0].Versions[1].Version = "10.3" }))); !errors.Is(err, gdv.ErrTooLarge) {
		t.Errorf("a version of four characters: %v, want ErrTooLarge", err)
	}
}

func TestNewHeaderUsesTheCharacterSetOption(t *testing.T) {
	t.Parallel()
	got, err := gdv.NewHeader("", gdv.WithCatalog(headerCatalog(t)), gdv.WithEncoding(gdv.CP850))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 {
		t.Fatal("no header records")
	}
	b := got[0]
	f, _ := b.Layout().Field("Insurer")
	if err := b.SetText(f, "Süd"); err != nil || !bytes.Contains(b.Bytes(), []byte("S\x81d")) {
		t.Errorf("a header record of a CP850 builder writes the umlaut as 0x81: %v, %q", err, b.Bytes()[4:10])
	}
}

func TestNewHeaderRefusesAnUnknownCharacterSet(t *testing.T) {
	t.Parallel()
	if got, err := gdv.NewHeader("", gdv.WithCatalog(headerCatalog(t)), gdv.WithEncoding(gdv.Encoding(99))); !errors.Is(err, gdv.ErrEncoding) || got != nil {
		t.Errorf("NewHeader = %v, %v; want ErrEncoding", got, err)
	}
}

// SPDX-License-Identifier: MIT

package catalog_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

// part is the part 1 of record type 0300 in the given version.
func part(version string, fields ...catalog.Field) catalog.LayoutData {
	return catalog.LayoutData{RecordType: "0300", Part: "1", PartPos: 256, Version: version, Fields: fields}
}

func fieldList(l *catalog.Layout) []catalog.Field { return slices.Collect(l.Fields()) }

func TestNewKeepsOnePartInSeveralVersions(t *testing.T) {
	t.Parallel()
	older := part("1.5", catalog.Field{Name: "Old", Pos: 44, Len: 8})
	newer := part("1.6", catalog.Field{Name: "New", Pos: 52, Len: 8})
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{older, newer}})
	if err != nil {
		t.Fatalf("New = %v, want the same part in two versions accepted", err)
	}
	var versions []string
	for l := range c.Layouts() {
		versions = append(versions, l.Version())
	}
	if want := []string{"1.5", "1.6"}; !slices.Equal(versions, want) {
		t.Errorf("versions of the layouts = %v, want %v: nothing may be merged across versions", versions, want)
	}
}

func TestNewMergesTheSameDescriptionOfOneVersion(t *testing.T) {
	t.Parallel()
	// Releases that did not touch the record type repeat its page; each page is
	// handed over, and the catalog keeps one layout.
	fields := []catalog.Field{{Name: "Name", Pos: 44, Len: 8}, {Name: "Rest", Pos: 52, Len: 4, Filler: true}}
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{part("1.5", fields...), part("1.5", fields...)}})
	if err != nil {
		t.Fatalf("New = %v, want identical descriptions of one version merged", err)
	}
	n := 0
	for l := range c.Layouts() {
		n++
		if got := fieldList(l); !slices.Equal(got, fields) {
			t.Errorf("fields = %v, want them unchanged", got)
		}
	}
	if n != 1 {
		t.Errorf("%d layouts, want 1", n)
	}
}

func TestNewRefusesTwoLayoutsOfAnUnknownVersion(t *testing.T) {
	t.Parallel()
	// Without a version nothing says the two come from different releases: it is
	// the mistake it always was.
	if _, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{part(""), part("")}}); err == nil {
		t.Error("New accepted two layouts that nothing tells apart")
	}
}

func TestNewTakesTheUnionOfFillerAndField(t *testing.T) {
	t.Parallel()
	// One release leaves 15 to 40 empty, another describes a field at 25 to 30
	// and leaves the rest of its own 10 to 24 empty. A blank field reads as empty,
	// so the union is the safe description.
	a := part("1.5", catalog.Field{Name: "A", Pos: 10, Len: 5}, catalog.Field{Name: "Leerstellen", Pos: 15, Len: 26, Filler: true})
	b := part("1.5", catalog.Field{Name: "Leerstellen", Pos: 10, Len: 15, Filler: true}, catalog.Field{Name: "B", Pos: 25, Len: 6})
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{a, b}})
	if err != nil {
		t.Fatalf("New = %v, want filler against field merged", err)
	}
	var got []catalog.Field
	for l := range c.Layouts() {
		got = fieldList(l)
	}
	want := []catalog.Field{
		{Name: "A", Pos: 10, Len: 5},
		{Name: "Leerstellen", Pos: 15, Len: 10, Filler: true},
		{Name: "B", Pos: 25, Len: 6},
		{Name: "Leerstellen", Pos: 31, Len: 10, Filler: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("fields = %v, want %v", got, want)
	}
}

func TestNewRefusesDifferentFieldsOnTheSameBytes(t *testing.T) {
	t.Parallel()
	base := catalog.Field{Name: "A", Pos: 10, Len: 8}
	tests := map[string]catalog.Field{
		"another name":     {Name: "B", Pos: 10, Len: 8},
		"shorter":          {Name: "A", Pos: 10, Len: 4},
		"shifted":          {Name: "A", Pos: 12, Len: 8},
		"another kind":     {Name: "A", Pos: 10, Len: 8, Kind: catalog.Numeric},
		"more decimals":    {Name: "A", Pos: 10, Len: 8, Kind: catalog.Numeric, Decimals: 2},
		"inside the first": {Name: "A", Pos: 12, Len: 2},
	}
	for name, other := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{part("1.5", base), part("1.5", other)}})
			if err == nil {
				t.Fatal("New merged two different fields that overlap")
			}
			// where, never what: the layouts and the first byte they fight for.
			for _, want := range []string{"layouts 0 and 1", "position"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not say %q", err, want)
				}
			}
		})
	}
}

func TestNewDoesNotMergeFieldsAcrossVersionsOrParts(t *testing.T) {
	t.Parallel()
	// The same bytes with different fields are no conflict when the versions or
	// the parts differ: this is how a field moves between releases.
	other := part("1.6", catalog.Field{Name: "B", Pos: 10, Len: 8})
	second := part("1.5", catalog.Field{Name: "B", Pos: 10, Len: 8})
	second.Part, second.PartPos = "2", 255
	for name, l := range map[string]catalog.LayoutData{"version": other, "part": second} {
		if _, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{part("1.5", catalog.Field{Name: "A", Pos: 10, Len: 8}), l}}); err != nil {
			t.Errorf("%s: New = %v, want no conflict", name, err)
		}
	}
}

func TestNewChecksTheLayoutsBeforeMerging(t *testing.T) {
	t.Parallel()
	good := part("1.5", catalog.Field{Name: "A", Pos: 10, Len: 8})
	bad := part("1.5", catalog.Field{Name: "A", Pos: 10, Len: 8}, catalog.Field{Name: "B", Pos: 12, Len: 2})
	if _, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{good, bad}}); err == nil {
		t.Error("New merged a layout whose own fields overlap")
	}
}

func release(date string, versions ...catalog.VersionData) catalog.ReleaseData {
	return catalog.ReleaseData{Date: date, Versions: versions}
}

func TestNewRejectsInvalidReleasesAndHeaderSlots(t *testing.T) {
	t.Parallel()
	ok := catalog.VersionData{RecordType: "0210", Line: "050", Version: "2.7"}
	slot := catalog.HeaderSlotData{HeaderVersion: "2.5", Part: "1", Pos: 105, RecordType: "0210", Line: "050"}
	withVersion := func(v catalog.VersionData) catalog.Data {
		return catalog.Data{Releases: []catalog.ReleaseData{release("2023-12-01", v)}}
	}
	withSlot := func(s ...catalog.HeaderSlotData) catalog.Data { return catalog.Data{HeaderSlots: s} }
	moved := func(f func(*catalog.HeaderSlotData)) catalog.Data { s := slot; f(&s); return withSlot(s) }
	tests := map[string]catalog.Data{
		"release without date":       {Releases: []catalog.ReleaseData{release("", ok)}},
		"date as the pages write it": {Releases: []catalog.ReleaseData{release("01.12.2023")}},
		"date with a month of 13":    {Releases: []catalog.ReleaseData{release("2023-13-01")}},
		"release given twice":        {Releases: []catalog.ReleaseData{release("2023-12-01", ok), release("2023-12-01")}},
		"record type of 3 bytes":     withVersion(catalog.VersionData{RecordType: "021", Version: "1.0"}),
		"line of 2 bytes":            withVersion(catalog.VersionData{RecordType: "0210", Line: "05", Version: "1.0"}),
		"version without dot":        withVersion(catalog.VersionData{RecordType: "0210", Version: "2"}),
		"version without a version":  withVersion(catalog.VersionData{RecordType: "0210"}),
		"version twice in a release": {Releases: []catalog.ReleaseData{release("2023-12-01", ok, ok)}},
		"record type not UTF-8":      withVersion(catalog.VersionData{RecordType: "02\xff0", Version: "1.0"}),
		"date not UTF-8":             {Releases: []catalog.ReleaseData{release("20\xff3")}},
		"slot of a bad header":       moved(func(s *catalog.HeaderSlotData) { s.HeaderVersion = "2.05" }),
		"slot without part":          moved(func(s *catalog.HeaderSlotData) { s.Part = "" }),
		"slot of a long part":        moved(func(s *catalog.HeaderSlotData) { s.Part = "12" }),
		"slot at 0":                  moved(func(s *catalog.HeaderSlotData) { s.Pos = 0 }),
		"slot over the end":          moved(func(s *catalog.HeaderSlotData) { s.Pos = 255 }),
		"slot end overflows the int": moved(func(s *catalog.HeaderSlotData) { s.Pos = math.MaxInt - 1 }),
		"slot without record type":   moved(func(s *catalog.HeaderSlotData) { s.RecordType = "" }),
		"slot with a line of 2":      moved(func(s *catalog.HeaderSlotData) { s.Line = "05" }),
		"slots on the same bytes":    withSlot(slot, catalog.HeaderSlotData{HeaderVersion: "2.5", Part: "1", Pos: 107, RecordType: "0210", Line: "130"}),
		"slot not UTF-8":             moved(func(s *catalog.HeaderSlotData) { s.Part = "\xff" }),
	}
	for name, d := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := catalog.New(d); err == nil {
				t.Error("New accepted invalid data")
			}
		})
	}
	// Counterexamples: what looks similar but is fine.
	fine := map[string]catalog.Data{
		"the same version in two releases": {Releases: []catalog.ReleaseData{release("2023-12-01", ok), release("2018-12-01", ok)}},
		"a line and none":                  {Releases: []catalog.ReleaseData{release("2023-12-01", ok, catalog.VersionData{RecordType: "0210", Version: "1.5"})}},
		"slots next to each other":         withSlot(slot, catalog.HeaderSlotData{HeaderVersion: "2.5", Part: "1", Pos: 108, RecordType: "0220", Line: "051"}),
		"the same position in two parts":   withSlot(slot, catalog.HeaderSlotData{HeaderVersion: "2.5", Part: "2", Pos: 105, RecordType: "0211", Line: "050"}),
		"the same position in two headers": withSlot(slot, catalog.HeaderSlotData{HeaderVersion: "2.6", Part: "1", Pos: 105, RecordType: "0210", Line: "050"}),
		"a slot at the last 3 bytes":       moved(func(s *catalog.HeaderSlotData) { s.Pos = 254 }),
	}
	for name, d := range fine {
		t.Run("fine: "+name, func(t *testing.T) {
			t.Parallel()
			if _, err := catalog.New(d); err != nil {
				t.Errorf("New = %v, want no error", err)
			}
		})
	}
}

func TestCompareVersionsOrdersAsNumbers(t *testing.T) {
	t.Parallel()
	tests := []struct {
		a, b string
		want int // the sign
	}{
		{"1.9", "1.10", -1}, // as text 1.9 is greater
		{"1.10", "1.9", 1},
		{"2.0", "1.99", 1},
		{"9.0", "10.0", -1},
		{"1.5", "1.5", 0},
		{"0.9", "1.0", -1},
		{"", "0.0", -1},
		{"1.0", "", 1},
		{"", "", 0},
	}
	for _, tt := range tests {
		if got := catalog.CompareVersions(tt.a, tt.b); (got > 0) != (tt.want > 0) || (got < 0) != (tt.want < 0) {
			t.Errorf("CompareVersions(%q, %q) = %d, want sign %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestNewMergesFillersThatAreAllThereIs(t *testing.T) {
	t.Parallel()
	// Two descriptions that only leave bytes empty, one of them more: one filler
	// stretch each way, however long.
	a := part("1.5", catalog.Field{Name: "Leerstellen", Pos: 10, Len: 5, Filler: true})
	b := part("1.5", catalog.Field{Name: "Leerstellen", Pos: 12, Len: 8, Filler: true})
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{a, b}})
	if err != nil {
		t.Fatal(err)
	}
	for l := range c.Layouts() {
		if got, want := fieldList(l), []catalog.Field{{Name: "Leerstellen", Pos: 10, Len: 10, Filler: true}}; !slices.Equal(got, want) {
			t.Errorf("fields = %v, want %v", got, want)
		}
	}
}

func TestNewKeepsFillersApartThatHaveAGapBetweenThem(t *testing.T) {
	t.Parallel()
	// 10-14 and 20-24: the bytes between them belong to no description of the
	// release, so the two stretches are not one filler.
	a := part("1.5", catalog.Field{Name: "Leerstellen", Pos: 10, Len: 5, Filler: true})
	b := part("1.5", catalog.Field{Name: "Leerstellen", Pos: 20, Len: 5, Filler: true})
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{a, b}})
	if err != nil {
		t.Fatal(err)
	}
	want := []catalog.Field{{Name: "Leerstellen", Pos: 10, Len: 5, Filler: true}, {Name: "Leerstellen", Pos: 20, Len: 5, Filler: true}}
	for l := range c.Layouts() {
		if got := fieldList(l); !slices.Equal(got, want) {
			t.Errorf("fields = %v, want %v", got, want)
		}
	}
}

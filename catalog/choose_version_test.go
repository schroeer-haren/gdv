// SPDX-License-Identifier: MIT

package catalog_test

import (
	"bytes"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

// versionedCatalog has the invented record type 0300 in three versions. Between
// 1.9 and 1.10 the amount moved from 44 to 52 and a code took its place; part 2
// exists in 1.9 only.
func versionedCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	v := func(version, part string, fields ...catalog.Field) catalog.LayoutData {
		return catalog.LayoutData{RecordType: "0300", Part: part, PartPos: 256, Version: version, Fields: fields}
	}
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{
		v("1.5", "1", catalog.Field{Name: "Amount", Pos: 44, Len: 8}),
		v("1.9", "1", catalog.Field{Name: "Amount", Pos: 44, Len: 8}),
		v("1.9", "2", catalog.Field{Name: "Extra", Pos: 44, Len: 8}),
		v("1.10", "1", catalog.Field{Name: "Code", Pos: 44, Len: 8}, catalog.Field{Name: "Amount", Pos: 52, Len: 8}),
	}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestChooseWithoutHeaderTakesTheNewestVersionThatFits(t *testing.T) {
	t.Parallel()
	c := versionedCatalog(t)
	tests := []struct {
		name        string
		record      []byte
		wantVersion string
		wantGuessed bool
	}{
		// 1.10 is newer than 1.9: compared as numbers, not as text.
		{"part 1 fits three versions", record("0300", "", map[int]string{256: "1"}), "1.10", true},
		// Part 2 exists in 1.9 only: nothing to guess.
		{"part 2 fits one version", record("0300", "", map[int]string{256: "2"}), "1.9", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := c.Choose(catalog.Header{}, tt.record)
			if got.Kind != catalog.Certain || got.Layout.Version() != tt.wantVersion {
				t.Fatalf("choice = %v, version %q, want Certain in %q", got.Kind, got.Version, tt.wantVersion)
			}
			if got.Version != tt.wantVersion || got.VersionGuessed != tt.wantGuessed {
				t.Errorf("Version = %q, VersionGuessed = %t, want %q, %t", got.Version, got.VersionGuessed, tt.wantVersion, tt.wantGuessed)
			}
		})
	}
}

func TestChooseTellsAFieldThatMovedBetweenVersions(t *testing.T) {
	t.Parallel()
	got := versionedCatalog(t).Choose(catalog.Header{}, record("0300", "", map[int]string{256: "1"}))
	if got.Kind != catalog.Certain {
		t.Fatalf("choice = %v, want Certain", got.Kind)
	}
	f, err := got.Layout.Field("Amount")
	if err != nil || f.Pos != 52 {
		t.Errorf("Amount = %+v, %v, want position 52 of the newest version", f, err)
	}
}

func TestChooseOfASingleVersionGuessesNothing(t *testing.T) {
	t.Parallel()
	single, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{
		{RecordType: "0300", Part: "1", PartPos: 256, Version: "1.5"},
		{RecordType: "0400", Part: "1", PartPos: 256}, // no version known
	}})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		recordType, wantVersion string
	}{{"0300", "1.5"}, {"0400", ""}}
	for _, tt := range tests {
		got := single.Choose(catalog.Header{}, record(tt.recordType, "", map[int]string{256: "1"}))
		if got.Kind != catalog.Certain || got.Version != tt.wantVersion || got.VersionGuessed {
			t.Errorf("%s: %v, Version = %q, VersionGuessed = %t, want Certain, %q, false", tt.recordType, got.Kind, got.Version, got.VersionGuessed, tt.wantVersion)
		}
	}
}

func TestChooseKeepsTheVersionOfALayoutThatDidNotFit(t *testing.T) {
	t.Parallel()
	// Part 3 is in no version; the record type is known, the newest version is
	// the one that was tried.
	got := versionedCatalog(t).Choose(catalog.Header{}, record("0300", "", map[int]string{256: "3"}))
	if got.Kind != catalog.Unknown || !got.KnownType || got.Version != "1.10" {
		t.Errorf("choice = %v, KnownType %t, Version %q, want Unknown, true, 1.10", got.Kind, got.KnownType, got.Version)
	}
}

// headerCatalog is versionedCatalog with a header record 0001 that holds the
// version of 0300 at byte 99 of part 1, and the version of the header itself at 96.
func headerCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	base := versionedCatalog(t)
	var d catalog.Data
	for l := range base.Layouts() {
		d.Layouts = append(d.Layouts, catalog.LayoutData{
			RecordType: l.RecordType(), Part: l.Part(), PartPos: l.PartPos(), Version: l.Version(), Fields: fieldList(l),
		})
	}
	for _, version := range []string{"2.4", "2.5"} {
		d.Layouts = append(d.Layouts,
			catalog.LayoutData{RecordType: "0001", Part: "1", PartPos: 256, Version: version, Fields: []catalog.Field{{Name: "Header" + version, Pos: 20, Len: 5}}},
			catalog.LayoutData{RecordType: "0001", Part: "2", PartPos: 256, Version: version},
		)
	}
	d.HeaderSlots = []catalog.HeaderSlotData{
		// The header 2.4 has the slot of 0300 two bytes further than 2.5.
		{HeaderVersion: "2.4", Part: "1", Pos: 96, RecordType: "0001"},
		{HeaderVersion: "2.4", Part: "1", Pos: 102, RecordType: "0300"},
		{HeaderVersion: "2.5", Part: "1", Pos: 96, RecordType: "0001"},
		{HeaderVersion: "2.5", Part: "1", Pos: 99, RecordType: "0300"},
		{HeaderVersion: "2.5", Part: "2", Pos: 99, RecordType: "0400"},
	}
	c, err := catalog.New(d)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// header is an invented header record 0001 of part number part with the given
// bytes.
func header(part string, at map[int]string) []byte {
	at[256] = part
	return record("0001", "", at)
}

func TestChooseReadsTheVersionFromAFilledSlot(t *testing.T) {
	t.Parallel()
	c := headerCatalog(t)
	part1 := record("0300", "", map[int]string{256: "1"})
	part2 := record("0300", "", map[int]string{256: "2"})
	tests := []struct {
		name        string
		slot        string
		record      []byte
		wantKind    catalog.ChoiceKind
		wantVersion string
	}{
		{"the header says 1.5", "1.5", part1, catalog.Certain, "1.5"},
		{"the header says 1.9, not the newest", "1.9", part1, catalog.Certain, "1.9"},
		{"part 2 exists in 1.9", "1.9", part2, catalog.Certain, "1.9"},
		// The header is believed: 1.5 has no part 2, and reading the part 2 of
		// another version could give wrong fields.
		{"part 2 does not exist in 1.5", "1.5", part2, catalog.Unknown, "1.5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := c.Header([][]byte{header("1", map[int]string{96: "2.5", 99: tt.slot})})
			got := c.Choose(h, tt.record)
			if got.Kind != tt.wantKind || got.Version != tt.wantVersion || got.VersionGuessed {
				t.Errorf("choice = %v, Version %q, VersionGuessed %t, want %v, %q, false", got.Kind, got.Version, got.VersionGuessed, tt.wantKind, tt.wantVersion)
			}
			if tt.wantKind == catalog.Certain && got.Layout.Version() != tt.wantVersion {
				t.Errorf("layout version = %q, want %q", got.Layout.Version(), tt.wantVersion)
			}
		})
	}
}

func TestHeaderReadsEveryPartOfTheHeader(t *testing.T) {
	t.Parallel()
	c := headerCatalog(t)
	// Slot of 0400 sits in part 2; part 1 and 2 arrive in any order. 0400 has one
	// version only, so the observable part is that 0300 still follows part 1.
	h := c.Header([][]byte{header("2", map[int]string{99: "1.7"}), header("1", map[int]string{96: "2.5", 99: "1.5"})})
	if got := c.Choose(h, record("0300", "", map[int]string{256: "1"})); got.Version != "1.5" || got.VersionGuessed {
		t.Errorf("Version = %q, guessed %t, want 1.5 read from part 1 although part 2 came first", got.Version, got.VersionGuessed)
	}
}

func TestHeaderOfNoHeaderRecordSaysNothing(t *testing.T) {
	t.Parallel()
	c := headerCatalog(t)
	part1 := record("0300", "", map[int]string{256: "1", 99: "1.5"}) // the same bytes in another record type
	want := c.Choose(catalog.Header{}, part1)
	for name, records := range map[string][][]byte{
		"no record":                   nil,
		"a record of another type":    {part1},
		"a header over 256 bytes":     {append(header("1", map[int]string{99: "1.5"}), 'x')},
		"a header of an unknown part": {header("9", map[int]string{99: "1.5"})},
	} {
		if got := c.Choose(c.Header(records), part1); got.Version != want.Version || got.VersionGuessed != want.VersionGuessed {
			t.Errorf("%s: Version %q guessed %t, want those of the zero header (%q, %t)", name, got.Version, got.VersionGuessed, want.Version, want.VersionGuessed)
		}
	}
}

func TestChooseReadsTheHeaderRecordByItsOwnSlot(t *testing.T) {
	t.Parallel()
	// 0001 holds the version of the header itself at 96 of part 1: the layouts
	// of 2.4 and 2.5 have the same positions, so only that slot tells them apart.
	c := headerCatalog(t)
	tests := []struct {
		name        string
		h           catalog.Header
		record      []byte
		wantVersion string
		wantGuessed bool
	}{
		{"part 1 names 2.4", catalog.Header{}, header("1", map[int]string{96: "2.4", 102: "1.5"}), "2.4", false},
		{"part 1 names 2.5", catalog.Header{}, header("1", map[int]string{96: "2.5"}), "2.5", false},
		{"part 1 names a version the catalog lacks: the newest below", catalog.Header{}, header("1", map[int]string{96: "2.9"}), "2.5", true},
		{"part 1 names none: the newest, guessed", catalog.Header{}, header("1", map[int]string{}), "2.5", true},
		{"part 2 knows the header of the package", c.Header([][]byte{header("1", map[int]string{96: "2.4"})}), header("2", map[int]string{}), "2.4", false},
		{"part 2 without a header: the newest, guessed", catalog.Header{}, header("2", map[int]string{}), "2.5", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := c.Choose(tt.h, tt.record)
			if got.Kind != catalog.Certain || got.Version != tt.wantVersion || got.VersionGuessed != tt.wantGuessed {
				t.Errorf("choice = %v, Version %q, guessed %t, want Certain, %q, %t", got.Kind, got.Version, got.VersionGuessed, tt.wantVersion, tt.wantGuessed)
			}
		})
	}
}

func TestHeaderUsesTheSlotsOfTheVersionOfTheHeader(t *testing.T) {
	t.Parallel()
	c := headerCatalog(t)
	tests := []struct {
		name string
		at   map[int]string
		want string
	}{
		{"2.4: the slot is at 102", map[int]string{96: "2.4", 99: "1.9", 102: "1.5"}, "1.5"},
		{"2.5: the slot is at 99", map[int]string{96: "2.5", 99: "1.9", 102: "1.5"}, "1.9"},
		{"the version of the header is above the known ones: the newest below it", map[int]string{96: "2.9", 99: "1.9", 102: "1.5"}, "1.9"},
		{"the version of the header is below the known ones: the newest", map[int]string{96: "2.0", 99: "1.9", 102: "1.5"}, "1.9"},
		{"the version of the header is blank: the newest", map[int]string{99: "1.9", 102: "1.5"}, "1.9"},
		{"the version of the header is no version: the newest", map[int]string{96: "x.y", 99: "1.9", 102: "1.5"}, "1.9"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := c.Header([][]byte{header("1", tt.at)})
			if got := c.Choose(h, record("0300", "", map[int]string{256: "1"})); got.Version != tt.want {
				t.Errorf("Version = %q, want %q", got.Version, tt.want)
			}
		})
	}
}

func TestChooseTakesTheNewestKnownVersionBelowAnUnknownOne(t *testing.T) {
	t.Parallel()
	c := headerCatalog(t)
	tests := []struct {
		name, slot, want string
	}{
		{"between 1.5 and 1.9", "1.7", "1.5"},
		{"above all", "9.9", "1.10"},
		{"below all", "1.1", "1.10"}, // the newest: a version older than any we know says nothing about it
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := c.Header([][]byte{header("1", map[int]string{96: "2.5", 99: tt.slot})})
			got := c.Choose(h, record("0300", "", map[int]string{256: "1"}))
			// The noise of an unknown version is reported once, on the header
			// record; a data record only says that its version was guessed.
			if got.Kind != catalog.Certain || got.Version != tt.want || !got.VersionGuessed || got.VersionUnknown {
				t.Errorf("choice = %v, Version %q, guessed %t, unknown %t, want Certain, %q, true, false",
					got.Kind, got.Version, got.VersionGuessed, got.VersionUnknown, tt.want)
			}
		})
	}
	known := c.Choose(c.Header([][]byte{header("1", map[int]string{96: "2.5", 99: "1.5"})}), record("0300", "", map[int]string{256: "1"}))
	if known.VersionGuessed {
		t.Error("VersionGuessed is set for a version the catalog describes")
	}
}

// inferCatalog has three invented releases and four record types that follow a
// header with slots at 99 (0300), 102 (0400), 105 (0500) and 108 (0600); 0700 has
// layouts in two versions but no slot and a release of 2015 only, 0800 layouts in two versions and no
// release at all:
//
//	          0300  0400  0500  0600  0700
//	2015-12   1.5   1.1   1.0   1.0   1.0
//	2018-12   1.9   1.1   1.0   1.0   -
//	2023-12   1.10  1.2   1.1   1.1   -
func inferCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	layout := func(recordType, version string) catalog.LayoutData {
		return catalog.LayoutData{RecordType: recordType, Part: "1", PartPos: 256, Version: version}
	}
	rel := func(date string, versions ...string) catalog.ReleaseData {
		r := catalog.ReleaseData{Date: date}
		for i, rt := range []string{"0001", "0300", "0400", "0500", "0600", "0700"} {
			if versions[i] != "" {
				r.Versions = append(r.Versions, catalog.VersionData{RecordType: rt, Version: versions[i]})
			}
		}
		return r
	}
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{
			layout("0001", "2.5"), layout("0300", "1.5"), layout("0300", "1.9"), layout("0300", "1.10"),
			layout("0700", "1.0"), layout("0700", "1.1"), layout("0800", "1.0"), layout("0800", "1.1"),
		},
		// Listed out of order: the newest is found by date.
		Releases: []catalog.ReleaseData{
			rel("2023-12-01", "2.5", "1.10", "1.2", "1.1", "1.1", ""),
			rel("2015-12-01", "2.5", "1.5", "1.1", "1.0", "1.0", "1.0"),
			rel("2018-12-01", "2.5", "1.9", "1.1", "1.0", "1.0", ""),
		},
		HeaderSlots: []catalog.HeaderSlotData{
			{HeaderVersion: "2.5", Part: "1", Pos: 96, RecordType: "0001"},
			{HeaderVersion: "2.5", Part: "1", Pos: 99, RecordType: "0300"},
			{HeaderVersion: "2.5", Part: "1", Pos: 102, RecordType: "0400"},
			{HeaderVersion: "2.5", Part: "1", Pos: 105, RecordType: "0500"},
			{HeaderVersion: "2.5", Part: "1", Pos: 108, RecordType: "0600"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestChooseInfersABlankSlotFromTheOtherSlotsOfTheHeader(t *testing.T) {
	t.Parallel()
	c := inferCatalog(t)
	tests := []struct {
		name                      string
		slots                     map[int]string // the slots that are filled, besides the header's own
		recordType, want, whyWant string
	}{
		{"the one release that fits all", map[int]string{102: "1.2"}, "0300", "1.10", "only 2023 has 0400 in 1.2"},
		{"two releases fit, the newest counts", map[int]string{102: "1.1"}, "0300", "1.9", "2015 and 2018 have 0400 in 1.1"},
		{"three slots, two releases fit", map[int]string{102: "1.1", 105: "1.1", 108: "1.0"}, "0300", "1.9", "2015 and 2018 miss only 0500"},
		{"no release fits all: the one that fits most", map[int]string{102: "1.2", 105: "1.0", 108: "1.0"}, "0300", "1.9", "2015 and 2018 miss one, 2023 two"},
		{"no release fits more than another: the newest", map[int]string{102: "1.2", 105: "1.0"}, "0300", "1.10", "each release misses one slot"},
		{"every slot blank: the newest release", nil, "0300", "1.10", "all releases fit"},
		// 2023 fits the header best but has no 0700, nor has 2018, which fits next:
		// the next best release that has it answers. The layout 1.1 of 0700 is in
		// no release, so only the ranking finds 1.0.
		{"the best releases lack the record type", map[int]string{102: "1.2"}, "0700", "1.0", "2015 is the only release with 0700"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			at := map[int]string{96: "2.5"}
			for pos, v := range tt.slots {
				at[pos] = v
			}
			got := c.Choose(c.Header([][]byte{header("1", at)}), record(tt.recordType, "", map[int]string{256: "1"}))
			if got.Kind != catalog.Certain || got.Version != tt.want || !got.VersionGuessed {
				t.Errorf("choice = %v, Version %q, guessed %t, want Certain, %q, true (%s)",
					got.Kind, got.Version, got.VersionGuessed, tt.want, tt.whyWant)
			}
		})
	}
}

func TestChooseAFilledSlotBeatsTheInferenceFromTheOthers(t *testing.T) {
	t.Parallel()
	c := inferCatalog(t)
	// The other slots say 2023; the slot of 0300 says 1.5 and is believed.
	h := c.Header([][]byte{header("1", map[int]string{96: "2.5", 99: "1.5", 102: "1.2", 105: "1.1"})})
	got := c.Choose(h, record("0300", "", map[int]string{256: "1"}))
	if got.Version != "1.5" || got.VersionGuessed {
		t.Errorf("Version = %q, guessed %t, want 1.5, false", got.Version, got.VersionGuessed)
	}
}

func TestChooseWithoutReleasesForTheRecordTypeFallsBackToTheNewestThatFits(t *testing.T) {
	t.Parallel()
	c := inferCatalog(t)
	h := c.Header([][]byte{header("1", map[int]string{96: "2.5", 102: "1.1"})})
	// 0800 is in no release (and has no slot), 0700 has no slot.
	got := c.Choose(h, record("0800", "", map[int]string{256: "1"}))
	if got.Kind != catalog.Certain || got.Version != "1.1" || !got.VersionGuessed {
		t.Errorf("choice = %v, Version %q, guessed %t, want Certain, 1.1, true", got.Kind, got.Version, got.VersionGuessed)
	}
}

func TestLoadedCatalogChoosesTheVersionsLikeTheOriginal(t *testing.T) {
	t.Parallel()
	c := inferCatalog(t)
	var b bytes.Buffer
	if err := c.Save(&b); err != nil {
		t.Fatal(err)
	}
	loaded, err := catalog.Load(&b)
	if err != nil {
		t.Fatal(err)
	}
	// The slots (to read the header) and the releases (to infer a blank slot)
	// must both survive the file: here the answer depends on each.
	filled := map[int]string{96: "2.5", 99: "1.5"}
	blank := map[int]string{96: "2.5", 102: "1.1"}
	for name, at := range map[string]map[int]string{"a filled slot": filled, "a blank slot": blank} {
		rec := record("0300", "", map[int]string{256: "1"})
		want := c.Choose(c.Header([][]byte{header("1", at)}), rec)
		got := loaded.Choose(loaded.Header([][]byte{header("1", at)}), rec)
		if got.Version != want.Version || got.VersionGuessed != want.VersionGuessed || got.Version == "1.10" {
			t.Errorf("%s: loaded %q (guessed %t), original %q (guessed %t); want equal and not the newest", name, got.Version, got.VersionGuessed, want.Version, want.VersionGuessed)
		}
	}
}

func TestChooseChecksTheHeaderAgainstASingleVersion(t *testing.T) {
	t.Parallel()
	// A catalog of one release has one version per record type. A header that
	// names another one still says something: the file is older or newer than
	// the description, and the layouts of the only version are a guess. The
	// release says 1.5 for 0300 and 2.5 for the header, so a blank slot is inferred
	// from the header's own slot, and the answer is the only version: no guess.
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{
			{RecordType: "0001", Part: "1", PartPos: 256, Version: "2.5"},
			{RecordType: "0300", Part: "1", PartPos: 256, Version: "1.5"},
		},
		Releases: []catalog.ReleaseData{{Date: "2023-12-01", Versions: []catalog.VersionData{
			{RecordType: "0001", Version: "2.5"}, {RecordType: "0300", Version: "1.5"},
		}}},
		HeaderSlots: []catalog.HeaderSlotData{
			{HeaderVersion: "2.5", Part: "1", Pos: 96, RecordType: "0001"},
			{HeaderVersion: "2.5", Part: "1", Pos: 99, RecordType: "0300"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name        string
		slot        string
		wantGuessed bool
	}{
		{"the same version", "1.5", false},
		{"an older version", "1.2", true},
		{"a newer version", "1.9", true},
		{"a blank slot", "   ", false}, // one version to take: nothing to guess
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := c.Header([][]byte{header("1", map[int]string{96: "2.5", 99: tt.slot})})
			got := c.Choose(h, record("0300", "", map[int]string{256: "1"}))
			if got.Kind != catalog.Certain || got.Version != "1.5" || got.VersionGuessed != tt.wantGuessed || got.VersionUnknown {
				t.Errorf("choice = %v, Version %q, guessed %t, unknown %t; want Certain, 1.5, %t, false",
					got.Kind, got.Version, got.VersionGuessed, got.VersionUnknown, tt.wantGuessed)
			}
		})
	}
}

func TestChooseInferringAVersionTheCatalogLacksIsAGuess(t *testing.T) {
	t.Parallel()
	// The release says 0300 had 1.7, but the layouts are 1.5, 1.9 and 1.10 (and in
	// the second catalog only 1.5): the inferred version is not there, the layouts
	// of the newest below it are read, and that is a guess even with one version.
	for name, layouts := range map[string][]string{"several versions": {"1.5", "1.9", "1.10"}, "one version": {"1.5"}} {
		d := catalog.Data{
			Releases: []catalog.ReleaseData{{Date: "2023-12-01", Versions: []catalog.VersionData{
				{RecordType: "0001", Version: "2.5"}, {RecordType: "0300", Version: "1.7"},
			}}},
			HeaderSlots: []catalog.HeaderSlotData{
				{HeaderVersion: "2.5", Part: "1", Pos: 96, RecordType: "0001"},
				{HeaderVersion: "2.5", Part: "1", Pos: 99, RecordType: "0300"},
			},
			Layouts: []catalog.LayoutData{{RecordType: "0001", Part: "1", PartPos: 256, Version: "2.5"}},
		}
		for _, v := range layouts {
			d.Layouts = append(d.Layouts, catalog.LayoutData{RecordType: "0300", Part: "1", PartPos: 256, Version: v})
		}
		c, err := catalog.New(d)
		if err != nil {
			t.Fatal(err)
		}
		h := c.Header([][]byte{header("1", map[int]string{96: "2.5"})})
		got := c.Choose(h, record("0300", "", map[int]string{256: "1"}))
		if got.Kind != catalog.Certain || got.Version != "1.5" || !got.VersionGuessed || got.VersionUnknown {
			t.Errorf("%s: choice = %v, Version %q, guessed %t, unknown %t; want Certain, 1.5, true, false", name, got.Kind, got.Version, got.VersionGuessed, got.VersionUnknown)
		}
	}
}

func TestChooseWithoutEvidenceDecidesLikeWithoutHeader(t *testing.T) {
	t.Parallel()
	// The only filled slot, 0400 in 1.7, is in no release, and the header's own
	// slot is blank: no release agrees with anything. Ranking the releases then
	// would take the oldest one that has 0700 (2015: 1.0), which is no evidence;
	// the answer is the one without header: the newest version that fits.
	c := inferCatalog(t)
	h := c.Header([][]byte{header("1", map[int]string{102: "1.7"})})
	rec := record("0700", "", map[int]string{256: "1"})
	got, want := c.Choose(h, rec), c.Choose(catalog.Header{}, rec)
	if got.Version != "1.1" || got.Version != want.Version || got.VersionGuessed != want.VersionGuessed {
		t.Errorf("Version %q guessed %t, want those of the choice without header (%q, %t) and 1.1", got.Version, got.VersionGuessed, want.Version, want.VersionGuessed)
	}
}

func TestChooseMarksTheHeaderRecordThatNamesVersionsTheCatalogLacks(t *testing.T) {
	t.Parallel()
	c := headerCatalog(t)
	tests := []struct {
		name string
		at   map[int]string
		want bool
	}{
		{"versions the catalog has", map[int]string{96: "2.5", 99: "1.5"}, false},
		{"a version between two it has", map[int]string{96: "2.5", 99: "1.7"}, true},
		{"a version above all", map[int]string{96: "2.5", 99: "9.9"}, true},
		{"a slot of bytes that are no version", map[int]string{96: "2.5", 99: ".13"}, true},
		{"a blank slot", map[int]string{96: "2.5"}, false},
		{"a slot of another part", map[int]string{96: "2.5", 99: "1.5", 102: "x"}, false},
		{"the header of an older version", map[int]string{96: "2.4", 102: "1.5"}, false},
		{"an unknown version of the header itself", map[int]string{96: "2.9", 99: "1.5"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := c.Choose(catalog.Header{}, header("1", tt.at))
			if got.Kind != catalog.Certain || got.VersionUnknown != tt.want {
				t.Errorf("choice = %v, VersionUnknown %t, want Certain, %t", got.Kind, got.VersionUnknown, tt.want)
			}
		})
	}
	// The part 2 slot names a record type without layouts: nothing to compare.
	if got := c.Choose(catalog.Header{}, header("2", map[int]string{99: "1.7"})); got.VersionUnknown {
		t.Error("VersionUnknown is set for a slot of a record type the catalog has no layouts for")
	}
}

func TestHeaderOfACatalogWithoutSlotsSaysNothing(t *testing.T) {
	t.Parallel()
	// Nothing says where the versions are: a header record gives the zero Header,
	// and the choice is that without header.
	c := versionedCatalog(t)
	h := c.Header([][]byte{header("1", map[int]string{96: "2.5", 99: "1.5"})})
	got := c.Choose(h, record("0300", "", map[int]string{256: "1"}))
	if got.Version != "1.10" || !got.VersionGuessed {
		t.Errorf("Version = %q, guessed %t, want 1.10, true", got.Version, got.VersionGuessed)
	}
}

func TestChooseOfAHeaderRecordWithoutKnownSlotsNamesNothingUnknown(t *testing.T) {
	t.Parallel()
	// A catalog with a header layout but no slots (an invented one, or one built
	// before the slots were known) has nothing to compare.
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{RecordType: "0001", Part: "1", PartPos: 256, Version: "2.5"}}})
	if err != nil {
		t.Fatal(err)
	}
	got := c.Choose(catalog.Header{}, header("1", map[int]string{99: "9.9"}))
	if got.Kind != catalog.Certain || got.VersionUnknown {
		t.Errorf("choice = %v, VersionUnknown %t, want Certain, false", got.Kind, got.VersionUnknown)
	}
}

func TestHeaderTakesTheFirstRecordOfAPart(t *testing.T) {
	t.Parallel()
	c := headerCatalog(t)
	h := c.Header([][]byte{header("1", map[int]string{99: "1.5"}), header("1", map[int]string{99: "1.9"})})
	if got := c.Choose(h, record("0300", "", map[int]string{256: "1"})); got.Version != "1.5" {
		t.Errorf("Version = %q, want 1.5 of the first record of part 1", got.Version)
	}
}

func TestHeaderTakesTheFirstFilledSlotOfARecordTypeAndLine(t *testing.T) {
	t.Parallel()
	// Two slots for 0300: the first is blank, the second filled; both filled.
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{
			{RecordType: "0001", Part: "1", PartPos: 256, Version: "2.5"},
			{RecordType: "0300", Part: "1", PartPos: 256, Version: "1.5"},
			{RecordType: "0300", Part: "1", PartPos: 256, Version: "1.9"},
		},
		HeaderSlots: []catalog.HeaderSlotData{
			{HeaderVersion: "2.5", Part: "1", Pos: 99, RecordType: "0300"},
			{HeaderVersion: "2.5", Part: "1", Pos: 102, RecordType: "0300"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct {
		at   map[int]string
		want string
	}{
		"the first is blank": {map[int]string{102: "1.5"}, "1.5"},
		"both are filled":    {map[int]string{99: "1.9", 102: "1.5"}, "1.9"},
	} {
		h := c.Header([][]byte{header("1", tt.at)})
		if got := c.Choose(h, record("0300", "", map[int]string{256: "1"})); got.Version != tt.want || got.VersionGuessed {
			t.Errorf("%s: Version %q guessed %t, want %q, false", name, got.Version, got.VersionGuessed, tt.want)
		}
	}
}

// utf8Header is a header record of a UTF-8 delivery: an umlaut at byte 10 makes
// it 257 bytes long, so the part number is the last byte, and every slot sits one
// byte further than its position in characters.
func utf8Header(part string, at map[int]string) []byte {
	h := header(part, at)
	return append(append(h[:9:9], "ä"...), h[10:]...)
}

// cutToDigit is a UTF-8 header whose slot at 99 is "1." and "ĵ" (U+0135); cut to
// one byte that would be "5", and the slot would hold 1.5.
func cutToDigit() []byte {
	h := header("1", map[int]string{99: "1.4"})
	return append(append(h[:100:100], "ĵ"...), h[101:]...)
}

func TestHeaderReadsUTF8HeaderRecordsOf257Bytes(t *testing.T) {
	t.Parallel()
	c := headerCatalog(t)
	part1 := record("0300", "", map[int]string{256: "1"})
	for name, records := range map[string][][]byte{
		"part 1 alone":              {utf8Header("1", map[int]string{96: "2.5", 99: "1.5"})},
		"part 1 and 2 in any order": {utf8Header("2", map[int]string{99: "1.7"}), utf8Header("1", map[int]string{96: "2.5", 99: "1.5"})},
		"next to a record of 256":   {header("2", map[int]string{99: "1.7"}), utf8Header("1", map[int]string{96: "2.5", 99: "1.5"})},
	} {
		if got := c.Choose(c.Header(records), part1); got.Version != "1.5" || got.VersionGuessed {
			t.Errorf("%s: Version %q, guessed %t, want 1.5 read from the slot, not guessed", name, got.Version, got.VersionGuessed)
		}
	}
	want := c.Choose(catalog.Header{}, part1)
	for name, bad := range map[string][]byte{
		"an unknown part": utf8Header("9", map[int]string{99: "1.5"}),
		"part 4":          utf8Header("4", map[int]string{99: "1.5"}),
		"257 characters":  append(header("1", map[int]string{99: "1.5"}), '1'),
		// 256 characters, but one byte is no UTF-8
		"an invalid byte": append(append(append(header("1", map[int]string{99: "1.5"})[:9:9], "ä"...), 0xff), header("1", map[int]string{99: "1.5"})[11:]...),
		// "ĵ" is U+0135: cut to a byte it would be "5" and make the slot "1.5"
		"a character cut to a digit": cutToDigit(),
		"bytes that are no UTF-8":    append(header("1", map[int]string{99: "1.5"}), 0xff),
		"more than 256 characters":   append(header("1", map[int]string{99: "1.5"}), 'x', '1'),
		"a part number not at last":  append(utf8Header("1", map[int]string{99: "1.5"}), 'x'),
	} {
		if got := c.Choose(c.Header([][]byte{bad}), part1); got.Version != want.Version || got.VersionGuessed != want.VersionGuessed {
			t.Errorf("%s: Version %q guessed %t, want those of the zero header", name, got.Version, got.VersionGuessed)
		}
	}
}

// withByte10 is the header record with the character at byte 10 replaced by text.
func withByte10(h []byte, text string) []byte {
	return append(append(h[:9:9], text...), h[10:]...)
}

// The rule "one byte per character" has its edges at 256 bytes (no check of the
// text at all: a record of exactly 256 bytes may hold Latin-1 bytes that are no
// UTF-8) and at U+00FF (the highest character of ISO-8859-1, two bytes in UTF-8,
// still one character; U+0100 is the first character that has no byte).
func TestHeaderReadsTheEdgesOfTheCharacterRule(t *testing.T) {
	t.Parallel()
	c := headerCatalog(t)
	part1 := record("0300", "", map[int]string{256: "1"})
	slots := map[int]string{96: "2.5", 99: "1.5"}
	for name, rec := range map[string][]byte{
		"256 bytes with a Latin-1 byte that is no UTF-8": withByte10(header("1", slots), "\xe4"),
		"U+00FF, 257 bytes": withByte10(header("1", slots), "\u00ff"),
		"U+0100, 257 bytes": withByte10(header("1", slots), "\u0100"),
	} {
		if got := c.Choose(c.Header([][]byte{rec}), part1); got.Version != "1.5" || got.VersionGuessed {
			t.Errorf("%s: Version %q, guessed %t, want 1.5 read from the slot", name, got.Version, got.VersionGuessed)
		}
	}
}

// Real deliveries carry a header of part 1 only. A record type whose slot sits
// in part 2 then has no version from the header: that is a blank slot, not a
// wrong one, so it is read like a blank slot (the newest version that fits,
// guessed) and nothing is reported as unknown.
func TestChooseOfAHeaderWithoutThePartThatHoldsTheSlotIsABlankSlot(t *testing.T) {
	t.Parallel()
	base := versionedCatalog(t)
	var d catalog.Data
	for l := range base.Layouts() {
		d.Layouts = append(d.Layouts, catalog.LayoutData{RecordType: l.RecordType(), Part: l.Part(), PartPos: l.PartPos(), Version: l.Version(), Fields: fieldList(l)})
	}
	d.Layouts = append(d.Layouts,
		catalog.LayoutData{RecordType: "0001", Part: "1", PartPos: 256, Version: "2.5", Fields: []catalog.Field{{Name: "Header", Pos: 20, Len: 5}}},
		catalog.LayoutData{RecordType: "0001", Part: "2", PartPos: 256, Version: "2.5"},
	)
	d.HeaderSlots = []catalog.HeaderSlotData{
		{HeaderVersion: "2.5", Part: "1", Pos: 96, RecordType: "0001"},
		{HeaderVersion: "2.5", Part: "2", Pos: 99, RecordType: "0300"},
	}
	c, err := catalog.New(d)
	if err != nil {
		t.Fatal(err)
	}
	rec := record("0300", "", map[int]string{256: "1"})
	only1 := c.Header([][]byte{header("1", map[int]string{96: "2.5"})})
	if got := c.Choose(only1, rec); got.Kind != catalog.Certain || got.Version != "1.10" || !got.VersionGuessed {
		t.Errorf("header of part 1 only: %v, Version %q, guessed %t, want Certain, 1.10, true", got.Kind, got.Version, got.VersionGuessed)
	}
	if got := c.Choose(only1, header("1", map[int]string{96: "2.5"})); got.VersionUnknown {
		t.Error("the header record of a header without part 2 says a version is unknown")
	}
	both := c.Header([][]byte{header("1", map[int]string{96: "2.5"}), header("2", map[int]string{99: "1.5"})})
	if got := c.Choose(both, rec); got.Version != "1.5" || got.VersionGuessed {
		t.Errorf("header of both parts: Version %q, guessed %t, want 1.5, false", got.Version, got.VersionGuessed)
	}
}

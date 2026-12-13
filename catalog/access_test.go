// SPDX-License-Identifier: MIT

package catalog_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/wire"
)

func accessCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := catalog.New(catalog.Data{
		Releases: []catalog.ReleaseData{
			release("2018-01-01",
				catalog.VersionData{RecordType: "0210", Line: "050", Version: "2.5"},
				catalog.VersionData{RecordType: "0001", Version: "2.1"}),
			release("2023-12-01",
				catalog.VersionData{RecordType: "0210", Line: "050", Version: "2.7"},
				catalog.VersionData{RecordType: "0001", Version: "2.2"},
				catalog.VersionData{RecordType: "0200", Version: "1.3"}),
		},
		HeaderSlots: []catalog.HeaderSlotData{
			{HeaderVersion: "2.2", Part: "1", Pos: 105, RecordType: "0210", Line: "050"},
			{HeaderVersion: "2.2", Part: "1", Pos: 108, RecordType: "0001"},
			{HeaderVersion: "2.1", Part: "1", Pos: 105, RecordType: "0210", Line: "050"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestReleaseReturnsTheNewestForAnEmptyDate(t *testing.T) {
	t.Parallel()
	got, ok := accessCatalog(t).Release("")
	want := release("2023-12-01",
		catalog.VersionData{RecordType: "0001", Version: "2.2"},
		catalog.VersionData{RecordType: "0200", Version: "1.3"},
		catalog.VersionData{RecordType: "0210", Line: "050", Version: "2.7"})
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("Release(\"\") = %+v, %v; want %+v (versions ordered by type and line)", got, ok, want)
	}
}

func TestReleaseByDate(t *testing.T) {
	t.Parallel()
	c := accessCatalog(t)
	got, ok := c.Release("2018-01-01")
	if !ok || got.Date != "2018-01-01" || len(got.Versions) != 2 || got.Versions[1].Version != "2.5" {
		t.Errorf("Release(2018-01-01) = %+v, %v", got, ok)
	}
	for _, date := range []string{"2018-01-02", "2018", "x"} {
		if got, ok := c.Release(date); ok || got.Date != "" {
			t.Errorf("Release(%q) = %+v, %v; want none", date, got, ok)
		}
	}
}

func TestReleaseOfACatalogWithoutReleases(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]*catalog.Catalog{"zero": {}, "nil": nil, "empty data": mustNew(t)} {
		if got, ok := c.Release(""); ok || got.Date != "" || got.Versions != nil {
			t.Errorf("%s catalog: Release = %+v, %v; want none", name, got, ok)
		}
	}
}

func TestReleaseIsACopy(t *testing.T) {
	t.Parallel()
	c := accessCatalog(t)
	got, _ := c.Release("")
	if len(got.Versions) == 0 {
		t.Fatal("Release returned no versions")
	}
	got.Versions[0].Version = "9.9"
	got.Date = "1999-01-01"
	again, _ := c.Release("")
	if len(again.Versions) == 0 {
		t.Fatal("Release returned no versions")
	}
	if again.Date != "2023-12-01" || again.Versions[0].Version != "2.2" {
		t.Errorf("changing the result changed the catalog: %+v", again)
	}
}

func TestHeaderSlotsOfAHeaderVersion(t *testing.T) {
	t.Parallel()
	c := accessCatalog(t)
	got := c.HeaderSlots("2.2")
	want := []catalog.HeaderSlotData{
		{HeaderVersion: "2.2", Part: "1", Pos: 105, RecordType: "0210", Line: "050"},
		{HeaderVersion: "2.2", Part: "1", Pos: 108, RecordType: "0001"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("HeaderSlots(2.2) = %+v, want %+v", got, want)
	}
	for _, v := range []string{"", "2.3", "2"} {
		if got := c.HeaderSlots(v); len(got) != 0 {
			t.Errorf("HeaderSlots(%q) = %+v, want none", v, got)
		}
	}
	if len(got) == 0 {
		t.Fatal("HeaderSlots returned no slots")
	}
	got[0].Pos = 1
	if again := c.HeaderSlots("2.2"); len(again) == 0 || again[0].Pos != 105 {
		t.Error("changing the result changed the catalog")
	}
	if got := (*catalog.Catalog)(nil).HeaderSlots("2.2"); len(got) != 0 {
		t.Errorf("nil catalog: %+v", got)
	}
}

func TestLayoutDiscriminatorsAreACopy(t *testing.T) {
	t.Parallel()
	ld := layout(catalog.Field{Name: "A", Pos: 44, Len: 8})
	ld.Discriminators = []catalog.Discriminator{{Pos: 20, Values: []string{"1", "3"}}, {Pos: 250, Values: []string{"1"}, Weak: true}}
	l := onlyLayout(t, mustNew(t, ld))
	got := l.Discriminators()
	if !reflect.DeepEqual(got, ld.Discriminators) {
		t.Fatalf("Discriminators = %+v, want %+v", got, ld.Discriminators)
	}
	got[0].Values[0] = "x"
	got[1].Pos = 1
	if again := l.Discriminators(); len(again) != 2 || again[0].Values[0] != "1" || again[1].Pos != 250 {
		t.Errorf("changing the result changed the layout: %+v", again)
	}
	if none := onlyLayout(t, mustNew(t, layout())).Discriminators(); len(none) != 0 {
		t.Errorf("layout without discriminators: %+v", none)
	}
}

func TestKindString(t *testing.T) {
	t.Parallel()
	for kind, want := range map[catalog.Kind]string{
		catalog.Alphanumeric: "Alphanumeric",
		catalog.Numeric:      "Numeric",
		catalog.Date:         "Date",
		catalog.Date + 1:     "Kind(3)",
		catalog.Kind(200):    "Kind(200)",
	} {
		if got := kind.String(); got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	}
}

// A record without a layout hands out a nil *Layout (Record.Layout), so the
// natural loop over its fields must not panic: a nil layout is a layout without
// fields.
func TestNilLayoutIsAnEmptyLayout(t *testing.T) {
	t.Parallel()
	var l *catalog.Layout
	for f := range l.Fields() {
		t.Errorf("a nil layout has the field %v", f)
	}
	if got := l.RecordType() + l.LineOfBusiness() + l.Part() + l.Version(); got != "" {
		t.Errorf("text of a nil layout = %q, want none", got)
	}
	if l.PartPos() != catalog.NoPartNumber {
		t.Errorf("PartPos = %d, want NoPartNumber", l.PartPos())
	}
	if _, err := l.Field("Name"); !errors.Is(err, catalog.ErrNoField) {
		t.Errorf("Field error = %v, want ErrNoField", err)
	}
	if _, ok := l.FieldAt(1); ok {
		t.Error("FieldAt found a field in a nil layout")
	}
	f := catalog.Field{Name: "A", Pos: 1, Len: 1}
	if _, ok := l.Sign(f); ok {
		t.Error("Sign found a sign in a nil layout")
	}
	if text, ok := l.Meaning(f, "1"); ok || text != "" {
		t.Errorf("Meaning = %q, %v; want none", text, ok)
	}
	if l.HasKey(f, "1") {
		t.Error("HasKey is true for a nil layout")
	}
	if len(l.Discriminators()) != 0 {
		t.Error("a nil layout has discriminators")
	}
}

// RecordLen is written out in the public package (so that go doc shows a number, not
// an internal package); it must stay the length the library's own code uses.
func TestRecordLenIsTheLengthOfTheWireFormat(t *testing.T) {
	t.Parallel()
	if catalog.RecordLen != wire.RecordLen {
		t.Errorf("catalog.RecordLen = %d, wire.RecordLen = %d, want them equal", catalog.RecordLen, wire.RecordLen)
	}
}

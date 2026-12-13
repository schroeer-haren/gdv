// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// The catalog of release 2023 as a catalog of versions: one release, the version of each record type and line, and the 115 slots
// of the header. The tests here check what only the whole catalog shows.

func TestRealCatalogHasTheOneRelease2023AndTheSlotsOfItsHeader(t *testing.T) {
	o := realOfficial(t)
	if len(o.data.Releases) != 1 || o.data.Releases[0].Date != "2023-12-01" {
		t.Fatalf("releases = %+v, want the one of 2023-12-01", o.data.Releases)
	}
	versions := map[[2]string]string{}
	for _, v := range o.data.Releases[0].Versions {
		versions[[2]string{v.RecordType, v.Line}] = v.Version
	}
	if len(versions) != 115 {
		t.Errorf("%d record types and lines have a version, want 115", len(versions))
	}
	// Every layout has the version of its record type and line: one version per
	// group, so that the choice is what it was before versions.
	for _, l := range o.data.Layouts {
		if v := versions[[2]string{l.RecordType, l.LineOfBusiness}]; l.Version != v || v == "" {
			t.Errorf("layout %s.%s/%s has version %q, the release lists %q", l.RecordType, l.LineOfBusiness, l.Part, l.Version, v)
		}
	}
	if len(o.data.HeaderSlots) != 115 {
		t.Fatalf("%d header slots, want 115", len(o.data.HeaderSlots))
	}
	header := versions[[2]string{"0001", ""}]
	for _, s := range o.data.HeaderSlots {
		if s.HeaderVersion != header {
			t.Errorf("slot %+v belongs to header %q, want the version of 0001 (%q)", s, s.HeaderVersion, header)
		}
		// A slot names a record type and line the release describes: the header
		// holds a version for each of them and nothing else.
		if _, ok := versions[[2]string{s.RecordType, s.Line}]; !ok {
			t.Errorf("slot %+v names a record type and line without a version in the release", s)
		}
	}
	// ... and the other way round: each of the 115 versions has its slot.
	slots := map[[2]string]int{}
	for _, s := range o.data.HeaderSlots {
		slots[[2]string{s.RecordType, s.Line}]++
	}
	for k := range versions {
		if slots[k] != 1 {
			t.Errorf("%s.%s has %d slots, want 1", k[0], k[1], slots[k])
		}
	}
}

func TestRealHeaderSlotsSitOnFieldsOfTheHeaderPage(t *testing.T) {
	o := realOfficial(t)
	for _, s := range o.data.HeaderSlots {
		i := slices.IndexFunc(o.data.Layouts, func(l catalog.LayoutData) bool { return l.RecordType == "0001" && l.Part == s.Part })
		if i < 0 {
			t.Fatalf("slot %+v: the header has no part %s", s, s.Part)
		}
		field, ok := fieldAt(o.data.Layouts[i], s.Pos)
		if !ok || field.Len != wire.VersionSlotLen {
			t.Errorf("slot %+v sits on no field of %d bytes of 0001 part %s (found %+v)", s, wire.VersionSlotLen, s.Part, field)
		}
	}
}

func fieldAt(l catalog.LayoutData, pos int) (catalog.Field, bool) {
	i := slices.IndexFunc(l.Fields, func(f catalog.Field) bool { return f.Pos == pos })
	if i < 0 {
		return catalog.Field{}, false
	}
	return l.Fields[i], true
}

// The sample files carry headers of older releases (1.9 and 2.0 for themselves,
// 1.0 to 2.3 for the record types): the 2023 catalog has no such version. What the records
// get must not change because of that: each has the layout it had before the
// header was read, and the versions are reported, not hidden.
func TestRealSampleFilesAreChosenAsBeforeAndTheirOlderVersionsAreReported(t *testing.T) {
	o := realOfficial(t)
	release := map[[2]string]string{}
	for _, v := range o.data.Releases[0].Versions {
		release[[2]string{v.RecordType, v.Line}] = v.Version
	}
	slotPos := map[string]catalog.HeaderSlotData{} // record types without line: where their slot is
	for _, s := range o.data.HeaderSlots {
		if s.Line == "" {
			slotPos[s.RecordType] = s
		}
	}
	for _, file := range []string{"musterdatei_041222.txt", "musterdatei_kfzantrag.txt"} {
		t.Run(file, func(t *testing.T) {
			path := cached(t, file)
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			// independent of the reader: the header records by their part number,
			// the slot values by their position
			headers := map[string]string{}
			for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
				if strings.HasPrefix(line, "0001") && len(line) == catalog.RecordLen {
					if _, ok := headers[line[255:]]; !ok {
						headers[line[255:]] = line
					}
				}
			}
			if len(headers) == 0 {
				t.Fatal("no header record in the file")
			}
			in, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = in.Close() }()
			checked, unknown := 0, 0
			for rec, err := range gdv.NewReader(in, gdv.WithCatalog(o.catalog)).Records() {
				if err != nil {
					t.Fatal(err)
				}
				c, plain := rec.Choice(), o.catalog.Choose(catalog.Header{}, rec.Raw())
				if c.Layout != plain.Layout || c.Kind != plain.Kind || c.NoNumber != plain.NoNumber || (c.Origin == catalog.OriginFallback) != (plain.Origin == catalog.OriginFallback) || c.WeakMismatch != plain.WeakMismatch {
					t.Errorf("line %d (%s): the header changed the choice: %+v vs %+v", rec.Line(), rec.RecordType(), c, plain)
				}
				if rec.RecordType() == "0001" {
					// the header says it once: some slot of this part holds a version
					// other than the one of the release
					part := rec.Part()
					want := false
					for _, sl := range o.data.HeaderSlots {
						raw := headers[part][sl.Pos-1 : sl.Pos-1+wire.VersionSlotLen]
						want = want || (sl.Part == part && strings.TrimSpace(raw) != "" && raw != release[[2]string{sl.RecordType, sl.Line}])
					}
					if c.VersionUnknown != want || !want {
						t.Errorf("header record of part %s: VersionUnknown = %t, want %t (and the samples are older than 2023: true)", part, c.VersionUnknown, want)
					}
					continue
				}
				s, ok := slotPos[rec.RecordType()]
				if !ok {
					continue
				}
				want := headers[s.Part][s.Pos-1:s.Pos-1+wire.VersionSlotLen] != release[[2]string{s.RecordType, ""}]
				if c.VersionUnknown {
					t.Errorf("line %d (%s): a data record carries VersionUnknown; the header record says it", rec.Line(), rec.RecordType())
				}
				if got := c.VersionGuessed; got != want {
					t.Errorf("line %d (%s): VersionGuessed = %t, want %t (the file says %q, the catalog has %q)", rec.Line(), rec.RecordType(), got, want,
						headers[s.Part][s.Pos-1:s.Pos-1+wire.VersionSlotLen], release[[2]string{s.RecordType, ""}])
				}
				checked++
				if want {
					unknown++
				}
			}
			if checked == 0 || unknown == 0 {
				t.Errorf("%d records checked, %d of an older version: the test should see both a slot and records of other versions", checked, unknown)
			}
		})
	}
}

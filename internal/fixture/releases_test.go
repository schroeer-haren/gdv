// SPDX-License-Identifier: MIT

package fixture

import (
	"testing"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// versionKey says which version of a record type and line a release names.
func releaseVersions(t *testing.T, c *catalog.Catalog, date string) map[[2]string]string {
	t.Helper()
	rel, ok := c.Release(date)
	if !ok {
		t.Fatalf("no release %s", date)
	}
	out := map[[2]string]string{}
	for _, v := range rel.Versions {
		out[[2]string{v.RecordType, v.Line}] = v.Version
	}
	return out
}

// Every older release has a file with its header (every slot filled) and two contracts of two
// lines: each record has the layout of the version its release names, read from the header and
// not guessed, and every field reads back as set. The two header parts of 2005 against three
// later are the release's own.
func TestRealEveryOlderReleaseHasAFileWithItsOwnVersions(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	for _, date := range olderReleases {
		t.Run(date, func(t *testing.T) {
			rel, err := g.release(date)
			if err != nil {
				t.Fatal(err)
			}
			fb, file, err := g.releaseFile("releases/"+date, rel)
			if err != nil {
				t.Fatal(err)
			}
			records, packages := readPackages(t, g.Cat, file)
			if len(packages) != 1 || len(packages[0].Issues()) != 0 || len(packages[0].Contracts()) != 2 {
				t.Fatalf("%d packages, issues %v, %d contracts", len(packages), packages[0].Issues(), len(packages[0].Contracts()))
			}
			header, _ := gdv.NewHeader(date, gdv.WithCatalog(g.Cat))
			if len(packages[0].Header()) != len(header) {
				t.Errorf("%d header records, want %d", len(packages[0].Header()), len(header))
			}
			versions := releaseVersions(t, g.Cat, date)
			lines := map[string]bool{}
			for _, r := range records {
				ch := r.Choice()
				if ch.Kind != catalog.Certain || ch.VersionGuessed || len(r.Issues()) != 0 {
					t.Fatalf("record %d: kind %v, guessed %v, issues %v", r.Line(), ch.Kind, ch.VersionGuessed, r.Issues())
				}
				l := r.Layout()
				if want := versions[[2]string{l.RecordType(), l.LineOfBusiness()}]; l.Version() != want {
					t.Errorf("record %d (%s %s) has version %s, the release names %s", r.Line(), l.RecordType(), l.LineOfBusiness(), l.Version(), want)
				}
				if l.LineOfBusiness() != "" {
					lines[l.LineOfBusiness()] = true
				}
			}
			if !lines[lineA] || !lines[lineB] || len(lines) != 2 {
				t.Errorf("lines in the file: %v", lines)
			}
			compare(t, g.Cat, file, fb.Written)
		})
	}
}

// The mixed file has two packages like real files do. The first header is of one release but names
// the versions of one line from an older one: its records of that line have the older layouts, read
// from the slots, the others the newer ones. The second header leaves the slots of another line
// blank: its records of that line read with the version the other slots point to, and the reader
// says it guessed.
func TestRealMixedFileHasSlotsOfTwoReleasesAndBlankSlots(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	fb, file, err := g.mixedFile()
	if err != nil {
		t.Fatal(err)
	}
	records, packages := readPackages(t, g.Cat, file)
	if len(packages) != 2 {
		t.Fatalf("%d packages, want 2", len(packages))
	}
	for i, p := range packages {
		if len(p.Issues()) != 0 || len(p.Contracts()) != 1 || p.Trailer() == nil {
			t.Errorf("package %d: issues %v, %d contracts", i+1, p.Issues(), len(p.Contracts()))
		}
	}
	newer, older, inferred := releaseVersions(t, g.Cat, "2018-07-01"), releaseVersions(t, g.Cat, "2013-07-01"), releaseVersions(t, g.Cat, "2015-06-01")
	for pi, p := range packages {
		counts := map[string]int{}
		for _, r := range p.Contracts()[0].Records() {
			l, ch := r.Layout(), r.Choice()
			key := [2]string{l.RecordType(), l.LineOfBusiness()}
			switch {
			case pi == 0 && l.LineOfBusiness() == lineA:
				if l.Version() != older[key] || ch.VersionGuessed {
					t.Errorf("package 1: %s %s has version %s (guessed %v), the older release names %s", key[0], key[1], l.Version(), ch.VersionGuessed, older[key])
				}
				counts["old"]++
			case pi == 0:
				if l.Version() != newer[key] || ch.VersionGuessed {
					t.Errorf("package 1: %s has version %s (guessed %v), the newer release names %s", key[0], l.Version(), ch.VersionGuessed, newer[key])
				}
			case l.LineOfBusiness() == lineB:
				if l.Version() != inferred[key] {
					t.Errorf("package 2: %s %s has version %s (guessed %v), want %s", key[0], key[1], l.Version(), ch.VersionGuessed, inferred[key])
				}
				counts["guessed"]++
			}
		}
		if (pi == 0 && counts["old"] == 0) || (pi == 1 && counts["guessed"] == 0) {
			t.Errorf("package %d has no record of the line whose versions it mixes or blanks", pi+1)
		}
	}
	// the versions the two lines name differ between the releases, or the file would prove nothing
	if older[[2]string{"0220", lineA}] == newer[[2]string{"0220", lineA}] {
		t.Error("the older and the newer release name the same version of the line: the file proves nothing")
	}
	compare(t, g.Cat, file, fb.Written)
	guessed := 0
	for _, r := range records {
		if r.Choice().VersionGuessed {
			guessed++
		}
	}
	if guessed == 0 {
		t.Error("no record of the second package was guessed: the blank slots prove nothing")
	}
}

// The blank slots of the second header are blank, not filled with a random text by the filler that
// fills the rest of the header: a slot that reads as an unknown version is no slot that is left
// out, and the file would not prove that the reader infers the version.
func TestRealMixedFileBlankSlotsAreBlank(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	_, file, err := g.mixedFile()
	if err != nil {
		t.Fatal(err)
	}
	_, packages := readPackages(t, g.Cat, file)
	_, headerVersion := g.versionsOf("2015-06-01", lineB)
	blank := 0
	for _, s := range g.Cat.HeaderSlots(headerVersion) {
		if s.Line != lineB {
			continue
		}
		for _, h := range packages[1].Header() {
			if h.Part() == s.Part {
				blank++
				if got := string(h.Raw()[s.Pos-1 : s.Pos-1+wire.VersionSlotLen]); got != "   " {
					t.Errorf("slot of %s %s at %d part %s holds %q", s.RecordType, s.Line, s.Pos, s.Part, got)
				}
			}
		}
	}
	if blank == 0 {
		t.Error("no slot of line 030 found")
	}
}

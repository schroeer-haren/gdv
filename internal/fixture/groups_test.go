// SPDX-License-Identifier: MIT

package fixture

import (
	"testing"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// The groups file has a contract for every probe line, and the records read as the description says:
// a line that uses the records of another line gets that line's layout, a line without records of
// its own gets the fallback and the reader says so, and a line delivered without 021X and 022X, or
// a line that has layouts in other types but not in this one, gets nothing and no fallback.
func TestRealGroupsFileShowsGroupsFallbackAndTheCasesWithoutBoth(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	rel := newest(t, g)
	_, file, probes, err := g.groupsFile(rel)
	if err != nil {
		t.Fatal(err)
	}
	if len(probes.group) != 4 || len(probes.fallback) != 3 || len(probes.none) != 3 {
		t.Fatalf("%d group lines, %d fallback lines, %d lines without: want 4, 3 and 3", len(probes.group), len(probes.fallback), len(probes.none))
	}
	types := map[string]bool{}
	for _, l := range ofLine(rel.layouts, lineWithoutType) {
		types[l.RecordType()] = true
	}
	if !types["0210"] || !types["0211"] || types["0220"] {
		t.Errorf("line %s has layouts of %v, want 0210 and 0211 but not 0220: the file would not show the case", lineWithoutType, types)
	}
	records, packages := readPackages(t, g.Cat, file)
	if len(packages) != 1 || len(packages[0].Contracts()) != 10 {
		t.Fatalf("%d packages, %d contracts, want one package of 10 contracts", len(packages), len(packages[0].Contracts()))
	}
	var group, fallback, unknown int
	for _, r := range records {
		if r.RecordType() != "0210" && r.RecordType() != "0220" {
			continue
		}
		line := string(r.Raw()[wire.LineOfBusinessPos-1 : wire.LineOfBusinessPos+2])
		ch := r.Choice()
		switch {
		case inProbes(probes.group, line) && ch.Kind == catalog.Certain && ch.Origin != catalog.OriginFallback && ch.Layout.LineOfBusiness() != line:
			group++
		case inProbes(probes.fallback, line) && ch.Kind == catalog.Certain && (ch.Origin == catalog.OriginFallback) && hasIssue(r, gdv.FallbackUsed):
			fallback++
		case inProbes(probes.none, line) && ch.Kind == catalog.Unknown && hasIssue(r, gdv.RecordUnknown):
			unknown++
		default:
			t.Errorf("record %d of line %s: kind %v, fallback %v, issues %v", r.Line(), line, ch.Kind, (ch.Origin == catalog.OriginFallback), r.Issues())
		}
	}
	if group != 8 || fallback != 6 || unknown != 3 {
		t.Errorf("%d group records, %d fallback records, %d refused records, want 8, 6 and 3", group, fallback, unknown)
	}
}

func inProbes(ps []probe, line string) bool {
	for _, p := range ps {
		if p.line == line {
			return true
		}
	}
	return false
}

func hasIssue(r *gdv.Record, kind gdv.IssueKind) bool {
	for _, is := range r.Issues() {
		if is.Kind == kind {
			return true
		}
	}
	return false
}

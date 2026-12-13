// SPDX-License-Identifier: MIT

package check_test

import (
	"bytes"
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/check"
)

// wantCount is a number of findings of one rule and severity.
type wantCount struct {
	rule check.Rule
	sev  check.Severity
	n    int
}

// brokenWants is what each broken file must report, written by hand from the defect the generator injected
// (internal/fixture/broken.go and its table brokenWants), never from a run of the check. The consequences
// of a defect are named, not hidden: records-before-header has a count mismatch too (its trailer stands
// after an empty package), nul-at-end has five findings. type-sorted and 0221-between-0220 are
// counterexamples: files that are valid and must have none. The blanks the builder leaves in fields it was
// not told to fill (NumberBlank, DateBlank, Info) are not counted.
var brokenWants = map[string][]wantCount{
	"truncated-last-record":      {{check.RecordTooShort, check.Error, 1}},
	"record-too-long":            {{check.RecordTooLong, check.Error, 1}},
	"empty-part-number-listed":   {{check.NumberEmpty, check.Warning, 1}},
	"empty-part-number-unlisted": {{check.RecordUnknown, check.Error, 1}},
	"unknown-part":               {{check.RecordUnknown, check.Error, 1}},
	"missing-trailer":            {{check.MissingTrailer, check.Error, 1}},
	// the generator moves the records of the contract in front of the header: the trailer, whose count was right
	// for all of them, now closes a package that holds only those behind the header
	"records-before-header": {{check.MissingHeader, check.Error, 1}, {check.MissingTrailer, check.Error, 1}, {check.TrailerCountMismatch, check.Error, 1}},
	"version-unknown":       {{check.VersionUnknown, check.Warning, 2}},
	// the generator writes a date and a number that are none, in two filled fields
	"invalid-date-and-number": {{check.DateInvalid, check.Error, 1}, {check.NumberInvalid, check.Error, 1}},
	"ambiguous-accident-pair": {{check.LayoutAmbiguous, check.Info, 1}},
	// line 041 is not in the directory: only the fallback layouts were tried, so the library cannot tell a
	// broken record from an old line it lacks (a warning, not an error)
	"old-line-041": {{check.RecordUnknown, check.Warning, 1}},
	"nul-at-end": {
		{check.RecordTooShort, check.Error, 1},
		{check.SuspectCharacters, check.Warning, 1},
		{check.RecordTypeInvalid, check.Error, 1},
		{check.MissingHeader, check.Error, 1},
		{check.MissingTrailer, check.Error, 1},
	},
	"type-sorted":       nil,
	"0221-between-0220": nil,
	"insurer-change":    {{check.InsurerMismatch, check.Warning, 1}},
	"extension-0800":    {{check.TypeUndescribed, check.Warning, 1}},
}

// blanksOfTheBuilder are the findings of fields that the builder leaves blank; they say nothing about a defect.
func blanksOfTheBuilder(r check.Rule) bool { return r == check.NumberBlank || r == check.DateBlank }

type kind struct {
	rule check.Rule
	sev  check.Severity
}

func countKinds(fs []check.Finding) map[kind]int {
	got := map[kind]int{}
	for i := range fs {
		if !blanksOfTheBuilder(fs[i].Rule) {
			got[kind{fs[i].Rule, fs[i].Severity}]++
		}
	}
	return got
}

func TestRealBrokenFilesReportTheirDefectAndItsConsequences(t *testing.T) {
	t.Parallel()
	c := realCatalog(t)
	files := fixtureFiles(t, "broken")
	names := map[string]bool{}
	for name := range files {
		names[strings.TrimSuffix(name, ".gdv")] = true
	}
	if len(names) != len(brokenWants) {
		t.Fatalf("%d broken files, the table has %d rows", len(names), len(brokenWants))
	}
	for name := range names {
		if _, ok := brokenWants[name]; !ok {
			t.Errorf("%s has no row in the table", name)
		}
	}
	for name, want := range brokenWants {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			data, ok := files[name+".gdv"]
			if !ok {
				t.Fatalf("no file %s.gdv", name)
			}
			var all []check.Finding
			for p := range packagesIter(t, c, bytes.NewReader(data)) {
				all = append(all, check.Package(p, gdv.WithCatalog(orZero(c)))...)
			}
			wantKinds := map[kind]int{}
			for _, w := range want {
				wantKinds[kind{w.rule, w.sev}] = w.n
			}
			if got := countKinds(all); !maps.Equal(got, wantKinds) {
				t.Errorf("findings %v, want %v", fmtKinds(got), fmtKinds(wantKinds))
			}
		})
	}
}

func fmtKinds(m map[kind]int) string {
	var parts []string
	for k, n := range m {
		parts = append(parts, fmt.Sprintf("%s/%s=%d", k.rule, k.sev, n))
	}
	return strings.Join(parts, " ")
}

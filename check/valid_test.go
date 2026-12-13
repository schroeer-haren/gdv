// SPDX-License-Identifier: MIT

package check_test

import (
	"bytes"
	"maps"
	"path"
	"sort"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/check"
)

// validWants names the errors and warnings the valid fixtures have, with their cause; every other valid fixture
// has none. They are not defects of the files: the cause is how the file was made or what the check cannot tell.
var validWants = map[string][]wantCount{
	// UTF-8 read as ISO-8859-1, the default: every multi-byte character is two bytes, so seven records are longer
	// than 256 bytes, and the C1 controls of the second bytes are suspect
	"framing/utf8.gdv": {{check.RecordTooLong, check.Error, 7}, {check.SuspectCharacters, check.Warning, 4}},
	// CP850 read as ISO-8859-1, the default: the umlauts of the file are C1 controls (docs/architecture.md 3.2)
	"framing/cp850.gdv": {{check.SuspectCharacters, check.Warning, 5}},
	// the probes of lines the catalog has no layouts for: 0210 of the lines 200 and 201 and 0220 of line 050 where
	// no fallback applies (groups.gdv); the library cannot tell them from an old line
	"groups.gdv": {{check.RecordUnknown, check.Warning, 3}},
}

func TestRealValidFixturesHaveNoErrorsAndNoWarningsExceptTheNamedOnes(t *testing.T) {
	t.Parallel()
	c := realCatalog(t)
	all := map[string][]byte{}
	for _, folder := range []string{".", "lines", "releases", "framing"} {
		for name, data := range fixtureFiles(t, folder) {
			all[path.Join(folder, name)] = data
		}
	}
	if len(all) != 44 {
		t.Fatalf("%d valid fixtures, want 44", len(all))
	}
	var names []string
	for name := range all {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var findings []check.Finding
			for p := range packagesIter(t, c, bytes.NewReader(all[name])) {
				findings = append(findings, check.Package(p, gdv.WithCatalog(orZero(c)))...)
			}
			got := map[kind]int{}
			for k, n := range countKinds(findings) {
				if k.sev >= check.Warning {
					got[k] = n
				}
			}
			want := map[kind]int{}
			for _, w := range validWants[strings.TrimPrefix(name, "./")] {
				want[kind{w.rule, w.sev}] = w.n
			}
			if !maps.Equal(got, want) {
				t.Errorf("errors and warnings %s, want %s", fmtKinds(got), fmtKinds(want))
			}
		})
	}
}

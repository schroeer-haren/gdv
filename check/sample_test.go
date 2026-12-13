// SPDX-License-Identifier: MIT

package check_test

import (
	"bytes"
	"maps"
	"path/filepath"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/check"
	"github.com/schroeer-haren/gdv/internal/leakscan"
)

// sampleWants is what the two sample files of the GDV make the check say, by rule: no error at all, and for each
// warning a cause the edge cases name. The blanks are the sample's own (60 of 1,689 numbers and 6 of 235 dates of
// the first, 28 of 351 and 8 of 81 of the second were counted once).
var sampleWants = map[string]map[kind]int{
	// the part number of 11 records is empty ("The GDV sample file leaves the part number empty in 11 of 165
	// records"), two header slots name versions the catalog lacks, and 4 keys are not in the tables of release 2023 (the fifth, a field of ten one-byte keys, is checked key by key)
	"musterdatei_041222.txt": {
		{check.NumberEmpty, check.Warning}: 11, {check.VersionUnknown, check.Warning}: 2, {check.KeyUnknown, check.Warning}: 4,
		{check.NumberBlank, check.Info}: 60, {check.DateBlank, check.Info}: 6,
	},
	// the one motor application: its trailer says 108 records for its 35 (38 lines, two of header 0001 and the trailer),
	// which no source explains; the file has transactions, so the finding is an info
	"musterdatei_kfzantrag.txt": {
		{check.TrailerCountMismatch, check.Info}: 1, {check.VersionUnknown, check.Warning}: 1,
		{check.NumberBlank, check.Info}: 28, {check.DateBlank, check.Info}: 8,
	},
}

func TestRealSampleFilesHaveNoErrorAndTheNamedWarnings(t *testing.T) {
	t.Parallel()
	c := realCatalog(t)
	for name, want := range sampleWants {
		data := leakscan.Need(t, filepath.Join(cacheDir(), "source", name))
		got := map[kind]int{}
		for f, err := range check.File(bytes.NewReader(data), gdv.WithCatalog(orZero(c))) {
			if err != nil {
				t.Fatal(err)
			}
			got[kind{f.Rule, f.Severity}]++
		}
		for k := range got {
			if k.sev == check.Error {
				t.Errorf("%s: an error: %v", name, k)
			}
		}
		for k := range maps.Keys(got) {
			if k.rule == check.FallbackUsed || k.rule == check.LayoutAmbiguous {
				delete(got, k)
			}
		}
		if !maps.Equal(got, want) {
			t.Errorf("%s: findings %s, want %s", name, fmtKinds(got), fmtKinds(want))
		}
	}
}

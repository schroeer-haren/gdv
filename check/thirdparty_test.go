// SPDX-License-Identifier: MIT

package check_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/check"
	"github.com/schroeer-haren/gdv/internal/leakscan"
)

// thirdPartyWants is the table of the records without a layout of docs/edge-cases.md, "Third-party files",
// as findings: tooLong records are RecordTooLong, a record of a type the catalog lacks is TypeUndescribed, an empty
// or foreign line is RecordTypeInvalid (the three empty lines of zwei_datenpakete.txt and the garbage of opengdv),
// and a type with layouts but no fitting part is RecordUnknown. A file that is not listed has none of these.
var thirdPartyWants = map[string]struct{ tooLong, noType, unknownPart int }{
	"gdv.xport/datenpakete_test0820satzregistry.txt":                 {4, 2, 0},
	"gdv.xport/gdv_xport_satz_Satz0123.txt":                          {0, 1, 0},
	"gdv.xport/gdv_xport_satz_Satz0220051.txt":                       {0, 0, 1},
	"gdv.xport/gdv_xport_satz_Test_import_0220_020_1-satz-kaput.txt": {0, 0, 1},
	"gdv.xport/satz220.20.fehlerhaft.txt":                            {0, 0, 3},
	"gdv.xport/zwei_datenpakete.txt":                                 {0, 3, 11},
	"github-csanders194/gdv_example.txt":                             {16, 0, 0},
	"opengdv/garbage.gdv":                                            {0, 1, 0},
	"opengdv/kranken.gdv":                                            {0, 1, 0},
	"opengdv/missing_nachsatz.gdv":                                   {0, 1, 0},
	"opengdv/multi_package.gdv":                                      {0, 2, 0},
	"opengdv/multiple_addresses.gdv":                                 {0, 1, 0},
}

// ownCountMismatches counts the trailers whose count is not the number of lines between the last line of type 0001
// since the previous trailer and the trailer, by splitting the file at its line feeds: no reader, no catalog.
func ownCountMismatches(data []byte) int {
	lines := strings.Split(string(data), "\n")
	prev, mismatches := -1, 0
	for i, l := range lines {
		l = strings.TrimSuffix(l, "\r")
		if !strings.HasPrefix(l, "9999") {
			continue
		}
		last := prev
		for k := prev + 1; k < i; k++ {
			if strings.HasPrefix(lines[k], "0001") {
				last = k
			}
		}
		stated, err := strconv.Atoi(strings.TrimSpace(l[min(len(l), 4):min(len(l), 14)]))
		if err == nil && stated != i-last-1 {
			mismatches++
		}
		prev = i
	}
	return mismatches
}

// Over every third-party file: no panic, every finding names a line the file has, the findings of records without
// layout are those of that table, and the trailers whose count is wrong are those a plain count of lines
// finds. Only counts are compared.
func TestRealThirdPartyFindingsAreTheOnesOfTheTableAndOfAPlainLineCount(t *testing.T) {
	t.Parallel()
	c := realCatalog(t)
	var checked int
	for _, p := range leakscan.Corpus(t, "..", cacheDir()) {
		rel, ok := strings.CutPrefix(p, filepath.Join(cacheDir(), "extern")+string(filepath.Separator))
		if !ok {
			continue
		}
		checked++
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		lines := bytes.Count(data, []byte("\n")) + 1
		got := map[check.Rule]int{}
		for f, err := range check.File(bytes.NewReader(data), gdv.WithCatalog(orZero(c))) {
			if err != nil {
				t.Fatal(err)
			}
			got[f.Rule]++
			if f.Line < 0 || f.Line > lines {
				t.Errorf("%s: a finding at line %d of %d", rel, f.Line, lines)
			}
		}
		want := thirdPartyWants[filepath.ToSlash(rel)]
		if got[check.RecordTooLong] != want.tooLong || got[check.TypeUndescribed]+got[check.RecordTypeInvalid] != want.noType ||
			got[check.RecordUnknown] != want.unknownPart {
			t.Errorf("%s: too long %d, no type %d, unknown part %d; want %+v", rel, got[check.RecordTooLong],
				got[check.TypeUndescribed]+got[check.RecordTypeInvalid], got[check.RecordUnknown], want)
		}
		if own := ownCountMismatches(data); got[check.TrailerCountMismatch] != own {
			t.Errorf("%s: %d count mismatches, a count of lines finds %d", rel, got[check.TrailerCountMismatch], own)
		}
	}
	if checked < 30 {
		t.Errorf("%d third-party files: the test would prove little", checked)
	}
}

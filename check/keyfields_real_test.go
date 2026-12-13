// SPDX-License-Identifier: MIT

package check_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

// The key rule relaxes KeyUnknown for two kinds of fields: those that hold several keys of one width
// (read key by key) and those no key can fill (not read). Every relaxed rule is counted over the real
// catalog, by place (record type, line, part, position) over all versions, so that a changed
// description or a changed rule is looked at: the six series fields of "N x W Stellen" in their remarks,
// and the one 3-byte field of version 1.4 of 0210.170 against keys of 4.
func TestRealFieldsReadKeyByKeyAndFieldsNotReadAreCounted(t *testing.T) {
	c := realCatalog(t)
	chunked, skipped := map[string]bool{}, map[string]bool{}
	for l := range c.Layouts() {
		for f := range l.Fields() {
			shortest, longest := l.KeyLengths(f)
			place := fmt.Sprintf("%s.%s/%s@%d", l.RecordType(), l.LineOfBusiness(), l.Part(), f.Pos)
			switch {
			case f.Table == "" || longest == 0:
			case longest > f.Len:
				skipped[place] = true
			case shortest == longest && f.Kind == catalog.Alphanumeric && f.Len > longest && f.Len%longest == 0:
				chunked[place] = true
			}
		}
	}
	wantChunked := []string{"0210.130/1@68", "0220.010/2@202", "0220.010/3@63", "0220.010/3@93", "0220.080/2@154", "0220.140/2@190"}
	if got := sortedKeys(chunked); !slices.Equal(got, wantChunked) {
		t.Errorf("fields read key by key = %v, want %v", got, wantChunked)
	}
	if got := sortedKeys(skipped); !slices.Equal(got, []string{"0210.170/1@120"}) {
		t.Errorf("fields not read = %v, want 0210.170/1@120 only", got)
	}
}

func sortedKeys(m map[string]bool) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

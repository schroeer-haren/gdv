// SPDX-License-Identifier: MIT

package check_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/check"
)

// foreignRecord is a record of 256 bytes whose first four bytes are the digits d: they are no record type the
// catalog knows, so they are foreign bytes (a policy number, a customer number) and no output may quote them.
func foreignRecord(d string) string {
	return d + strings.Repeat(";x ", (recordLen-len(d))/3+1)[:recordLen-len(d)]
}

// Digits at bytes 1 to 4 are as private as letters: a file of lines that start with a number reports no type.
func TestFindingsNameNoTypeThatTheCatalogDoesNotKnow(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	for _, digits := range []string{"4971", "1985", "0800", "0000", "9998"} {
		content := file(foreignRecord(digits), foreignRecord(digits), foreignRecord(digits)) // no header, no trailer, no policy
		var all []check.Finding
		for f, err := range check.File(strings.NewReader(content), gdv.WithCatalog(orZero(c))) {
			if err != nil {
				t.Fatal(err)
			}
			all = append(all, f)
		}
		for i := range all {
			if all[i].RecordType != "" || strings.Contains(fmt.Sprintf("%+v", all[i]), digits) {
				t.Errorf("%s: %+v names the type", digits, all[i])
			}
		}
		if len(all) < 3 {
			t.Errorf("%s: %v: the file must have findings", digits, rules(all))
		}
	}
	// a type the catalog knows is named
	got := check.Package(onePackage(t, c, file(header(), contractRecord()[:200], trailer("1"))), gdv.WithCatalog(orZero(c)))
	if len(got) == 0 || got[0].RecordType != "0200" {
		t.Errorf("a known type is not named: %+v", got)
	}
}

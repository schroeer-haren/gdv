// SPDX-License-Identifier: MIT

package portfolio_test

import (
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/portfolio"
)

// A package issue names the type of its record only if it is four digits and the catalog
// has layouts for it: the bytes of a record of another form (EBCDIC, text, a type cut off)
// and four digits at the start of a content line (a policy number can start a line) are
// foreign and not for a report.
func TestPackageIssueNamesNoRecordTypeThatIsNotFourDigits(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		last string // the last line of a package without a trailer: it gets MissingTrailer
		want string
	}{
		"four digits":                            {data("0100", "8001", "050", "A1").String(), "0100"},
		"EBCDIC digits":                          {"\xf0\xf1\xf0\xf0" + "\x40", ""},
		"text":                                   {"Secret Name", ""},
		"type cut off":                           {"00", ""},
		"letter in a type":                       {"01X0", ""},
		"digits then blank":                      {"0100", "0100"},
		"digits the catalog does not know":       {"4711" + strings.Repeat(" ", 20), ""},
		"digits of a content line with a letter": {"4711 Muster", ""},
		"third digit lost":                       {"010X", ""},
		"three digits":                           {"010", ""},
		// the remainder of a line over 4 KiB is content, whatever it starts with
		"cut remainder with digits": {strings.Repeat("A", 4096) + "4711", ""},
		"first piece, then digits":  {"0100" + strings.Repeat("A", 4092) + "4711", ""},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ps := packagesWith(t, knownTypes(t), file(header("8001", '1'))+tc.last+"\n")
			if len(ps) != 1 {
				t.Fatalf("%d packages, want 1", len(ps))
			}
			var got []portfolio.Issue
			for _, is := range ps[0].Issues() {
				if is.Kind == portfolio.MissingTrailer {
					got = append(got, is)
				}
			}
			if len(got) != 1 || got[0].RecordType != tc.want || got[0].Line != 2 {
				t.Errorf("MissingTrailer issues = %+v, want one on line 2 with record type %q", got, tc.want)
			}
		})
	}
}

// Without a catalog no type is known, so none is named.
func TestPackageIssueNamesNoRecordTypeWithoutACatalog(t *testing.T) {
	t.Parallel()
	ps := packages(t, file(header("8001", '1'))+data("0100", "8001", "050", "A1").String()+"\n")
	for _, is := range ps[0].Issues() {
		if is.RecordType != "" {
			t.Errorf("issue %+v names a record type without a catalog", is)
		}
	}
	if len(ps[0].Issues()) == 0 {
		t.Fatal("the package has no issue to look at")
	}
}

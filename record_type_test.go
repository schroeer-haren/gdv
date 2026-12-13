// SPDX-License-Identifier: MIT

package gdv_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// invalidTypes counts the records of a file that report RecordTypeInvalid, and says
// whether any such issue names a record type or a part (it must not: the bytes are foreign).
func invalidTypes(t *testing.T, input string) (counts []int, named bool) {
	t.Helper()
	for _, got := range collect(gdv.NewReader(strings.NewReader(input), gdv.WithCatalog(new(catalog.Catalog))).Records()) {
		if got.err != nil {
			t.Fatal(got.err)
		}
		n := 0
		for _, is := range got.rec.Issues() {
			if is.Kind == gdv.RecordTypeInvalid {
				n++
				named = named || is.RecordType != "" || is.Part != ""
			}
		}
		counts = append(counts, n)
	}
	return counts, named
}

// A record whose first four bytes are not four digits has no type, with no catalog: one
// issue per record, also for records that are too short to have one, and none for the pieces
// of a cut line (not at a record boundary) or the "record" of a file of only a byte order mark.
func TestRecordTypeInvalidIsReportedPerRecordWithoutACatalog(t *testing.T) {
	t.Parallel()
	piece := strings.Repeat("A", 4096) + "tail of the line"
	tests := map[string]struct {
		input string
		want  []int // per record, in file order
	}{
		"four digits":                      {rec("0001") + "\n" + rec("9999") + "\n", []int{0, 0}},
		"digits only, short":               {"0100\n" + rec("9999") + "\n", []int{0, 0}},
		"text line":                        {rec("0001") + "\nSecret Name\n" + rec("9999") + "\n", []int{0, 1, 0}},
		"letter in the type":               {rec("0A01") + "\n", []int{1}},
		"blank type":                       {"    " + strings.Repeat("0", 252) + "\n", []int{1}},
		"type cut off after two digits":    {rec("0001") + "\n" + "00\n" + rec("9999") + "\n", []int{0, 1, 0}},
		"empty line inside the file":       {rec("0001") + "\n\n" + rec("9999") + "\n", []int{0, 1, 0}},
		"NUL record at the end":            {rec("0001") + "\n" + rec("9999") + "\n\x00", []int{0, 0, 1}},
		"EBCDIC digits in a block file":    {strings.Repeat("\xf0\xf0\xf0\xf1"+strings.Repeat("\x40", 252), 3), []int{1, 1, 1}},
		"UTF-8 record over 256 bytes":      {rec("0100") + "x\n" + rec("9999") + "\n", []int{0, 0}},
		"first piece is checked, rest not": {rec("0001") + "\n" + piece + "\n" + rec("9999") + "\n", []int{0, 1, 0, 0}},
		"byte order mark only":             {"\xef\xbb\xbf", []int{1}},
		"mark, then an empty line":         {"\xef\xbb\xbf\n" + rec("9999") + "\n", []int{1, 0}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, named := invalidTypes(t, tc.input)
			if !slices.Equal(got, tc.want) {
				t.Errorf("RecordTypeInvalid per record = %v, want %v", got, tc.want)
			}
			if named {
				t.Error("the issue names a record type or part taken from foreign bytes")
			}
		})
	}
}

// HasRecordType is the one rule that reports use before they name a type: four digits at a
// record boundary. A remainder of a cut line that starts with digits has none; the first piece of
// the line is a record start and has one if it starts with digits.
func TestHasRecordTypeIsTrueOnlyForFourDigitsAtARecordStart(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		input string
		want  []bool
	}{
		"four digits":                      {rec("0100") + "\n" + rec("9999") + "\n", []bool{true, true}},
		"foreign":                          {rec("0100") + "\n" + "\xf0\xf1\xf0\xf0 abc\n" + rec("9999") + "\n", []bool{true, false, true}},
		"three digits":                     {"010\n" + rec("9999") + "\n", []bool{false, true}},
		"a letter last":                    {rec("010X") + "\n", []bool{false}},
		"empty":                            {rec("0100") + "\n\n" + rec("9999") + "\n", []bool{true, false, true}},
		"first piece with digits":          {rec("0001") + "\n" + "0100" + strings.Repeat("A", 4092) + "4711\n" + rec("9999") + "\n", []bool{true, true, false, true}},
		"first piece without, rest digits": {rec("0001") + "\n" + strings.Repeat("A", 4096) + "4711\n" + rec("9999") + "\n", []bool{true, false, false, true}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var got []bool
			for _, g := range collect(gdv.NewReader(strings.NewReader(tc.input), gdv.WithCatalog(new(catalog.Catalog))).Records()) {
				got = append(got, g.rec.HasRecordType())
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("HasRecordType per record = %v, want %v", got, tc.want)
			}
		})
	}
	var zero gdv.Record
	if zero.HasRecordType() {
		t.Error("the zero Record has a type")
	}
}

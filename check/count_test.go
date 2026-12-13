// SPDX-License-Identifier: MIT

package check_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/check"
	"github.com/schroeer-haren/gdv/portfolio"
)

func contractRecord() string { return line("0200", '1', nil) }

// The count in bytes 5 to 14 of the trailer is the number of records between the header and the trailer; the
// finding is on the trailer, names its count field, and is an error.
func TestTrailerCountMismatchIsAnErrorOnTheTrailer(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	body := []string{contractRecord(), contractRecord(), contractRecord()}
	for _, row := range []struct {
		name  string
		count string
		want  bool
	}{
		{"equal, zero padded", "0000000003", false},
		{"equal, blank padded", "         3", false},
		{"one too many", "0000000004", true},
		{"one too few", "0000000002", true},
		{"zero", "0000000000", true},
	} {
		var got []check.Finding
		for _, f := range check.Package(onePackage(t, c, file(append(append([]string{header()}, body...), trailer(row.count))...)), gdv.WithCatalog(orZero(c))) {
			if f.Rule == check.TrailerCountMismatch {
				got = append(got, f)
			}
		}
		if !row.want {
			if len(got) != 0 {
				t.Errorf("%s: findings %+v", row.name, got)
			}
			continue
		}
		want := check.Finding{
			Rule: check.TrailerCountMismatch, Severity: check.Error, Line: 5, RecordType: "9999", Part: "1",
			Field: catalog.Field{Name: "Anzahl", Pos: 5, Len: 10, Kind: catalog.Numeric},
		}
		if len(got) != 1 || got[0] != want {
			t.Errorf("%s: findings %+v, want [%+v]", row.name, got, want)
		}
	}
}

// What counts: every record between the last header record and the trailer, of any type, also one that is no
// record; not the header parts, not the piece of a line that was cut.
func TestTrailerCountCountsEveryRecordOfThePackageButNoHeaderPartAndNoCutPiece(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	header2 := line("0001", '2', nil)
	ebcdic := strings.Repeat("\xf0", recordLen)
	long := "0200" + strings.Repeat("x", 5000) // 4096 bytes and the rest: two pieces, one record
	for _, row := range []struct {
		name  string
		lines []string
		count string
	}{
		{"two header parts do not count", []string{header(), header2, contractRecord(), trailer("0000000001")}, ""},
		{"a type the catalog does not know counts", []string{header(), line("0800", '1', nil), trailer("0000000001")}, ""},
		{"bytes that are no record count", []string{header(), ebcdic, trailer("0000000001")}, ""},
		{"a cut line is one record", []string{header(), long, trailer("0000000001")}, ""},
		{"an empty package", []string{header(), trailer("0000000000")}, ""},
	} {
		got := check.Package(onePackage(t, c, file(row.lines...)), gdv.WithCatalog(orZero(c)))
		if slices.Contains(rules(got), check.TrailerCountMismatch) {
			t.Errorf("%s: %v", row.name, rules(got))
		}
	}
}

// Records before the first header are in the package that ends at the trailer; a count that is not a number, a
// trailer cut off inside its count and a trailer without layout have nothing to compare.
func TestTrailerCountNeedsAReadableCountAndALayout(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	mismatch := func(cat *catalog.Catalog, lines ...string) bool {
		return slices.Contains(rules(check.Package(onePackage(t, cat, file(lines...)), gdv.WithCatalog(orZero(cat)))), check.TrailerCountMismatch)
	}
	if !mismatch(c, contractRecord(), trailer("0000000002")) {
		t.Error("a package without header: 1 record, count 2: no mismatch")
	}
	if mismatch(c, contractRecord(), trailer("0000000001")) {
		t.Error("a package without header: 1 record, count 1: a mismatch")
	}
	for _, count := range []string{"          ", "ABCDEFGHIJ", "00000000 3", "3         "} {
		if mismatch(c, header(), contractRecord(), trailer(count)) {
			t.Errorf("count %q cannot be read and must not be compared", count)
		}
	}
	cut := trailer("0000000002")[:12] // cut inside the count
	if mismatch(c, header(), contractRecord(), cut) {
		t.Error("a trailer cut before byte 14 was compared")
	}
	if mismatch(nil, header(), contractRecord(), trailer("0000000002")) {
		t.Error("a trailer read without a catalog has no layout and was compared")
	}
}

// The statements 3001 and 3999 are not counted: their count is unproven by analogy.
func TestTrailerCountDoesNotCheckStatements(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	got := check.Package(onePackage(t, c, file(line("3001", '1', nil), line("3100", '1', nil), line("3999", 0, map[int]string{5: "0000000009"}))), gdv.WithCatalog(orZero(c)))
	if slices.Contains(rules(got), check.TrailerCountMismatch) {
		t.Errorf("statement: %v", rules(got))
	}
}

// The count of the trailer is read at a fixed position; in every layout of 9999 of the catalog the field that
// starts there is a number of ten digits without decimals. The catalog of all seven releases has one such layout:
// where releases agree the merge keeps one layout, so a release that differed would show as a second one.
func TestRealTrailerCountIsANumberOfTenDigitsAtByteFiveInEveryRelease(t *testing.T) {
	t.Parallel()
	c := realCatalog(t)
	seen := 0
	for l := range c.Layouts() {
		if l.RecordType() != "9999" {
			continue
		}
		seen++
		f, ok := l.FieldAt(5)
		if !ok || f.Kind != catalog.Numeric || f.Len != 10 || f.Decimals != 0 {
			t.Errorf("9999 version %q: field at 5 is %+v (found %v)", l.Version(), f, ok)
		}
	}
	if seen == 0 {
		t.Error("no layout of 9999: the test would prove nothing")
	}
}

// In a package of application data (transactions 0052 to 9952) the count is only an info: the GDV's own sample of a
// motor application states 108 for its 35 records between header and trailer, which nothing explains, and no
// other source shows the rule for applications. The plan's definition of an info: the file departs from the
// description the way the GDV's own sample does.
func TestTrailerCountOfAPackageWithTransactionsIsOnlyAnInfo(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	records := []string{line("0052", '1', nil), contractRecord(), line("9952", '1', nil)}
	for count, want := range map[string][]check.Severity{"0000000003": nil, "0000000108": {check.Info}} {
		var got []check.Severity
		for _, f := range check.Package(onePackage(t, c, file(append(append([]string{header()}, records...), trailer(count))...)), gdv.WithCatalog(orZero(c))) {
			if f.Rule == check.TrailerCountMismatch {
				got = append(got, f.Severity)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("count %s: severities %v, want %v", count, got, want)
		}
	}
}

// A package that a header 3001 began is a statement even if a trailer 9999 ends it ("whichever header it began
// with"): its count is not compared.
func TestTrailerCountIsNotComparedForAStatementThatEndsWith9999(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	p := onePackage(t, c, file(line("3001", '1', nil), line("3100", '1', nil), trailer("9")))
	if p.Kind() != portfolio.Statement {
		t.Fatalf("kind %v: the test would prove nothing", p.Kind())
	}
	if slices.Contains(rules(check.Package(p, gdv.WithCatalog(orZero(c)))), check.TrailerCountMismatch) {
		t.Error("the count of a statement was compared")
	}
}

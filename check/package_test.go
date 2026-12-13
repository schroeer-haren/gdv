// SPDX-License-Identifier: MIT

package check_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/check"
	"github.com/schroeer-haren/gdv/portfolio"
)

// A record issue and a package issue become findings of the rule of the same name, with the severity of
// the table; the findings of the records come before those of the package, whatever their lines.
func TestPackageReportsTheIssuesOfRecordsAndOfThePackage(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	short := line("0200", '1', nil)[:200]
	got := check.Package(onePackage(t, c, file(header(), short)), gdv.WithCatalog(orZero(c)))
	want := []check.Finding{
		{Rule: check.NumberEmpty, Severity: check.Warning, Line: 2, RecordType: "0200", Part: "1"},
		{Rule: check.RecordTooShort, Severity: check.Error, Line: 2, RecordType: "0200", Part: "1"},
		{Rule: check.MissingTrailer, Severity: check.Error, Line: 2, RecordType: "0200"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings\n got %+v\nwant %+v", got, want)
	}
}

// A record that has no type is foreign bytes: the finding names no type, as the issue does not.
func TestPackageNamesNoTypeForForeignBytes(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	ebcdic := strings.Repeat("\xf0\xf2\xf0\xf0", recordLen/4)
	got := check.Package(onePackage(t, c, file(header(), ebcdic, trailer("1"))), gdv.WithCatalog(orZero(c)))
	for _, f := range got {
		if f.RecordType != "" || f.Part != "" {
			t.Errorf("%+v names a type or part of a record that has none", f)
		}
	}
	if !slices.Contains(rules(got), check.RecordTypeInvalid) {
		t.Errorf("rules %v lack RecordTypeInvalid", rules(got))
	}
}

func TestPackageFindingsAreOrderedByLineThenRuleAndRepeatable(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	// line 2 has a NUL and no type: the reader reports the NUL first, the rule name sorts the other first
	nul := "\x00200" + line("0200", '1', nil)[4:]
	long := line("0200", '1', nil) + "xx"
	p := onePackage(t, c, file(header(), nul, long, trailer("2")))
	first := check.Package(p, gdv.WithCatalog(orZero(c)))
	want := []check.Rule{check.RecordTypeInvalid, check.SuspectCharacters, check.RecordTooLong}
	if !slices.Equal(rules(first), want) {
		t.Errorf("rules %v, want %v", rules(first), want)
	}
	if second := check.Package(p, gdv.WithCatalog(orZero(c))); !slices.Equal(first, second) {
		t.Errorf("two calls differ:\n%+v\n%+v", first, second)
	}
}

func TestPackageWithoutAPackageOrCatalogGivesWhatItCan(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	if got := check.Package(nil, gdv.WithCatalog(orZero(c))); len(got) != 0 {
		t.Errorf("nil package: %+v", got)
	}
	if got := check.Package(&portfolio.Package{}, gdv.WithCatalog(orZero(c))); len(got) != 0 {
		t.Errorf("zero package: %+v", got)
	}
	// read without a catalog: framing and package findings only
	p := onePackage(t, nil, file(header(), line("0200", '1', nil)[:200]))
	got := rules(check.Package(p, gdv.WithCatalog(new(catalog.Catalog))))
	if !slices.Equal(got, []check.Rule{check.RecordTooShort, check.MissingTrailer}) {
		t.Errorf("without a catalog: %v", got)
	}
}

// A record of four digits that the catalog has no layout for is an insurer's own type; it is no finding
// where the catalog says nothing (nil, or without layouts), nor for a record that is no record (too long,
// foreign bytes), which report themselves.
func TestPackageReportsATypeTheCatalogDoesNotDescribe(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	empty, err := catalog.New(catalog.Data{})
	if err != nil {
		t.Fatal(err)
	}
	content := file(header(), line("0800", '1', nil), trailer("1"))
	for _, row := range []struct {
		name string
		cat  *catalog.Catalog
		want []check.Rule
	}{
		{"the type is not in the catalog", c, []check.Rule{check.TypeUndescribed}},
		{"nil catalog", nil, nil},
		{"catalog without layouts", empty, nil},
	} {
		got := check.Package(onePackage(t, row.cat, content), gdv.WithCatalog(orZero(row.cat)))
		if !slices.Equal(rules(got), row.want) {
			t.Errorf("%s: %v, want %v", row.name, rules(got), row.want)
		}
	}
	got := check.Package(onePackage(t, c, content), gdv.WithCatalog(orZero(c)))
	want := check.Finding{Rule: check.TypeUndescribed, Severity: check.Warning, Line: 2}
	if len(got) != 1 || got[0] != want {
		t.Errorf("finding %+v, want %+v", got, want)
	}
	tooLong := line("0800", '1', nil) + "xx"
	got = check.Package(onePackage(t, c, file(header(), tooLong, trailer("1"))), gdv.WithCatalog(orZero(c)))
	if !slices.Equal(rules(got), []check.Rule{check.RecordTooLong}) {
		t.Errorf("a record too long: %v, want RecordTooLong only", rules(got))
	}
}

// A record cut off before its line of business has no bytes to key a lookup by: no panic, and the line it
// would have is blank, which the catalog has no layouts for.
func TestPackageHandlesARecordCutOffBeforeItsLineOfBusiness(t *testing.T) {
	t.Parallel()
	c := lineCatalog(t)
	got := check.Package(onePackage(t, c, file(header(), "0210", trailer("1"))), gdv.WithCatalog(orZero(c)))
	want := []check.Finding{
		{Rule: check.FallbackUsed, Severity: check.Info, Line: 2, RecordType: "0210"},
		{Rule: check.RecordTooShort, Severity: check.Error, Line: 2, RecordType: "0210"},
		{Rule: check.RecordUnknown, Severity: check.Warning, Line: 2, RecordType: "0210"},
		{Rule: check.PolicyNumberEmpty, Severity: check.Warning, Line: 2, RecordType: "0210"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings\n got %+v\nwant %+v", got, want)
	}
}

// A record of a type the catalog describes but of a line it has no layouts for is unknown, and only a warning:
// nothing in the catalog says it is wrong.
func TestPackageRecordUnknownIsAWarningWhereTheLineHasNoLayouts(t *testing.T) {
	t.Parallel()
	c := lineCatalog(t)
	// 0210 of line 041 has no layouts; line 030 has them, and so has the fallback 000
	got := check.Package(onePackage(t, c, file(header(), line("0210", '1', map[int]string{11: "041"}), line("0210", '9', map[int]string{11: "030"}), trailer("2"))), gdv.WithCatalog(orZero(c)))
	want := []check.Finding{
		{Rule: check.FallbackUsed, Severity: check.Info, Line: 2, RecordType: "0210"},
		{Rule: check.RecordUnknown, Severity: check.Warning, Line: 2, RecordType: "0210"},
		{Rule: check.RecordUnknown, Severity: check.Error, Line: 3, RecordType: "0210"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings\n got %+v\nwant %+v", got, want)
	}
}

// Without a catalog nothing says that the line has no layouts: a package read with one and checked without keeps
// the error.
func TestPackageWithoutACatalogDoesNotDowngradeRecordUnknown(t *testing.T) {
	t.Parallel()
	c := lineCatalog(t)
	p := onePackage(t, c, file(header(), line("0210", '1', map[int]string{11: "041"}), trailer("1")))
	for _, f := range check.Package(p, gdv.WithCatalog(new(catalog.Catalog))) {
		if f.Rule == check.RecordUnknown && f.Severity != check.Error {
			t.Errorf("RecordUnknown is %v without a catalog, want error", f.Severity)
		}
	}
	if !slices.Contains(rules(check.Package(p, gdv.WithCatalog(new(catalog.Catalog)))), check.RecordUnknown) {
		t.Error("the test would prove nothing: no RecordUnknown")
	}
}

// A check that was asked to use no description checks nothing, and says so: a nil catalog is an error finding,
// not a silent pass; the zero catalog is the way to check without layouts.
func TestPackageWithANilCatalogReportsItself(t *testing.T) {
	t.Parallel()
	p := onePackage(t, nil, file(header(), trailer("0000000002")))
	got := check.Package(p, gdv.WithCatalog(nil))
	if len(got) != 1 || got[0].Rule != check.CatalogUnusable || got[0].Severity != check.Error {
		t.Errorf("findings = %+v, want one CatalogUnusable error", got)
	}
	for f, err := range check.File(strings.NewReader("x"), gdv.WithCatalog(nil)) {
		if !errors.Is(err, gdv.ErrInvalidOption) || f.Rule != "" {
			t.Errorf("File: %v, %+v", err, f)
		}
		break
	}
}

// A subline without layouts of its own is offered those of its main line as candidates (Choice.Origin) but the
// record stays unknown, and only a warning: the borrowed layouts are no proof that the record is wrong, and no
// FallbackUsed is reported, as no fallback layout was considered.
func TestPackageRecordOfASublineIsAWarningNotAnError(t *testing.T) {
	t.Parallel()
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{
			{RecordType: "0001", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Satzart", Pos: 1, Len: 4, Kind: catalog.Numeric}}},
			{RecordType: "9999", Part: "1", PartPos: catalog.NoPartNumber, Fields: []catalog.Field{{Name: "Anzahl", Pos: 5, Len: 10, Kind: catalog.Numeric}}},
			{RecordType: "0210", LineOfBusiness: "030", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Eins", Pos: 50, Len: 4}}},
		},
		LinesOfBusiness: []catalog.LineOfBusinessData{{Code: "030"}, {Code: "031", NoLineRecords: true, MainLine: "030"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	p := onePackage(t, c, file(header(), line("0210", '1', map[int]string{11: "031"}), line("0210", '7', map[int]string{11: "031"}), trailer("2")))
	got := check.Package(p, gdv.WithCatalog(c))
	want := []check.Finding{
		{Rule: check.RecordUnknown, Severity: check.Warning, Line: 2, RecordType: "0210"},
		{Rule: check.RecordUnknown, Severity: check.Warning, Line: 3, RecordType: "0210"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings\n got %+v\nwant %+v", got, want)
	}
}

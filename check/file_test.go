// SPDX-License-Identifier: MIT

package check_test

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/check"
)

// collect reads all findings of File and the error that ends them.
func collect(r io.Reader, c *catalog.Catalog, opt ...gdv.Option) ([]check.Finding, error) {
	var out []check.Finding
	for f, err := range check.File(r, append([]gdv.Option{gdv.WithCatalog(orZero(c))}, opt...)...) {
		if err != nil {
			return out, err
		}
		out = append(out, f)
	}
	return out, nil
}

// File gives the findings of Package for every package of the file, one package after the other.
func TestFileYieldsTheFindingsOfEveryPackageInOrder(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	bad := line("0200", '1', map[int]string{50: "0000x234"})
	content := file(header(), bad, trailer("1"), header(), contractRecord(), trailer("5"))
	got, err := collect(strings.NewReader(content), c)
	if err != nil {
		t.Fatal(err)
	}
	var want []check.Finding
	for _, p := range packagesOf(t, c, content) {
		want = append(want, check.Package(p, gdv.WithCatalog(orZero(c)))...)
	}
	if len(want) != 2 || !slices.Equal(got, want) {
		t.Fatalf("findings\n got %+v\nwant %+v (two packages, one finding each)", got, want)
	}
	if got[0].Rule != check.NumberInvalid || got[1].Rule != check.TrailerCountMismatch || got[1].Line <= got[0].Line {
		t.Errorf("rules %v and lines %d, %d: the second package must follow the first", rules(got), got[0].Line, got[1].Line)
	}
}

func TestFileWithoutACatalogReportsOnlyFramingAndPackages(t *testing.T) {
	t.Parallel()
	bad := line("0200", '1', map[int]string{50: "0000x234"})[:200]
	got, err := collect(strings.NewReader(file(header(), bad)), nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []check.Rule{check.RecordTooShort, check.MissingTrailer}; !slices.Equal(rules(got), want) {
		t.Errorf("rules %v, want %v", rules(got), want)
	}
	// a file of no byte has no record: one finding, so that a transfer cut at the start does not pass (a file of
	// only a line ending is one empty record and reports itself)
	got, err = collect(strings.NewReader(""), toyCatalog(t))
	if err != nil || len(got) != 1 || got[0] != (check.Finding{Rule: check.FileEmpty, Severity: check.Warning}) {
		t.Errorf("an empty file: %+v, %v", got, err)
	}
}

// A read error ends the sequence once, after the findings of what was read: the package that was open has no
// trailer.
func TestFileReportsAnIOErrorOnceAfterTheFindingsSoFar(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	boom := errors.New("disk gone")
	r := io.MultiReader(strings.NewReader(file(header(), contractRecord())), iotest.ErrReader(boom))
	var got []check.Finding
	errs := 0
	for f, err := range check.File(r, gdv.WithCatalog(orZero(c))) {
		if err != nil {
			errs++
			if !errors.Is(err, boom) {
				t.Errorf("error %v, want %v", err, boom)
			}
			continue
		}
		if errs > 0 {
			t.Error("a finding after the error")
		}
		got = append(got, f)
	}
	if errs != 1 {
		t.Errorf("%d errors, want 1", errs)
	}
	if !slices.Contains(rules(got), check.MissingTrailer) {
		t.Errorf("rules %v: the open package must be reported without trailer", rules(got))
	}
}

func TestFileStopsWhenTheCallerStops(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	content := file(header(), contractRecord(), trailer("9"), header(), contractRecord(), trailer("9"))
	n := 0
	for _, err := range check.File(strings.NewReader(content), gdv.WithCatalog(orZero(c))) {
		if err != nil {
			t.Fatal(err)
		}
		n++
		break
	}
	if n != 1 {
		t.Errorf("%d iterations after break", n)
	}
}

// The options of the reader reach it: a file in CP850 is suspect as ISO-8859-1 and clean as CP850.
func TestRealFileTakesTheEncodingOfTheCaller(t *testing.T) {
	t.Parallel()
	c := realCatalog(t)
	data := fixtureFiles(t, "framing")["cp850.gdv"]
	count := func(opt ...gdv.Option) int {
		got, err := collect(bytes.NewReader(data), c, opt...)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for i := range got {
			if got[i].Rule == check.SuspectCharacters {
				n++
			}
		}
		return n
	}
	if latin1, cp850 := count(), count(gdv.WithEncoding(gdv.CP850)); latin1 == 0 || cp850 != 0 {
		t.Errorf("suspect records: %d as ISO-8859-1, %d as CP850; want some, then none", latin1, cp850)
	}
}

// A nil catalog cannot check anything: File ends at once with ErrInvalidOption as the error of the
// sequence, and yields no finding.
func TestFileWithANilCatalogEndsWithAnError(t *testing.T) {
	t.Parallel()
	var nilCatalog *catalog.Catalog
	n := 0
	var got error
	for _, err := range check.File(strings.NewReader("x"), gdv.WithCatalog(nilCatalog)) {
		n++
		got = err
	}
	if n != 1 || !errors.Is(got, gdv.ErrInvalidOption) {
		t.Errorf("%d results, error %v; want one error, ErrInvalidOption", n, got)
	}
}

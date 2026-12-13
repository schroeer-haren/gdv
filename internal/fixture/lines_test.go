// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/portfolio"
)

// readPackages reads a file and returns its records and packages.
func readPackages(t *testing.T, c *catalog.Catalog, file []byte, opt ...gdv.Option) ([]*gdv.Record, []*portfolio.Package) {
	t.Helper()
	var records []*gdv.Record
	for r, err := range gdv.NewReader(bytes.NewReader(file), append([]gdv.Option{gdv.WithCatalog(c)}, opt...)...).Records() {
		if err != nil {
			t.Fatal(err)
		}
		records = append(records, r)
	}
	var packages []*portfolio.Package
	for p, err := range portfolio.Packages(func(yield func(*gdv.Record, error) bool) {
		for _, r := range records {
			if !yield(r, nil) {
				return
			}
		}
	}) {
		if err != nil {
			t.Fatal(err)
		}
		packages = append(packages, p)
	}
	return records, packages
}

// There is a file for every line of business that has layouts of its own in the newest release
// (25 of them): it reads as one package of three contracts without any issue, every layout of
// the line is in its first contract, and every field that was set reads back as set.
func TestRealEveryLineOfBusinessHasAFileOfThreeContracts(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	rel, err := g.release("")
	if err != nil {
		t.Fatal(err)
	}
	lines := lineCodes(rel)
	if len(lines) != 25 {
		t.Errorf("%d lines have layouts of their own, want 25: the catalog changed, look at why", len(lines))
	}
	for _, line := range lines {
		t.Run(line, func(t *testing.T) {
			fb, file, err := g.linesFile(rel, line)
			if err != nil {
				t.Fatal(err)
			}
			records, packages := readPackages(t, g.Cat, file)
			if len(packages) != 1 || len(packages[0].Issues()) != 0 {
				t.Fatalf("%d packages, issues %v", len(packages), packages[0].Issues())
			}
			if n := len(packages[0].Contracts()); n != 3 {
				t.Errorf("%d contracts, want 3", n)
			}
			for _, r := range records {
				if len(r.Issues()) != 0 {
					t.Fatalf("issues %v at record %d", r.Issues(), r.Line())
				}
			}
			compare(t, g.Cat, file, fb.Written)
			t.Logf("%d records, %d bytes", len(records), len(file))
			own := 0
			for _, l := range rel.layouts {
				if l.LineOfBusiness() == line {
					own++
				}
			}
			contracts := packages[0].Contracts()
			if n := len(contracts[2].Records()); n != 2 {
				t.Errorf("the third contract has %d records, want its contract and one record of the line", n)
			}
			second := map[[2]string]int{}
			for _, r := range contracts[1].Records() {
				second[[2]string{r.RecordType(), r.Part()}]++
			}
			if second[[2]string{typePerson, "1"}] != 1 || second[[2]string{typeContract, "1"}] != 1 {
				t.Errorf("the second contract lacks the first person or contract part: %v", second)
			}
			for k, n := range second {
				if n != 1 {
					t.Errorf("the second contract has %d records of type %s part %s, want one", n, k[0], k[1])
				}
			}
			n, err := readTrailerCount(packages[0])
			if err != nil || n != int64(len(records)-len(packages[0].Header())-1) {
				t.Errorf("the trailer counts %d records (%v), the package has %d between header and trailer", n, err, len(records)-len(packages[0].Header())-1)
			}
			first := contracts[0]
			got := 0
			for _, r := range first.Records() {
				if r.Layout().LineOfBusiness() == line {
					got++
				}
			}
			if got != own {
				t.Errorf("the first contract has %d records of the line, want its %d layouts", got, own)
			}
		})
	}
}

// readTrailerCount reads the count of records of a package's trailer.
func readTrailerCount(p *portfolio.Package) (int64, error) {
	v, err := p.Trailer().FieldAt(posTrailerCount)
	if err != nil {
		return 0, err
	}
	d, err := v.Magnitude()
	return d.Unscaled(), err
}

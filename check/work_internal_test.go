// SPDX-License-Identifier: MIT

package check

import (
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/portfolio"
)

// workOf is the steps Package takes for a package of records between a header of headerParts records and
// the trailer.
func workOf(t *testing.T, records, headerParts int) int64 {
	t.Helper()
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{
		{RecordType: "0001", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Satzart", Pos: 1, Len: 4, Kind: catalog.Numeric}}},
		{RecordType: "9999", Part: "1", PartPos: catalog.NoPartNumber, Fields: []catalog.Field{{Name: "Anzahl", Pos: 5, Len: 10, Kind: catalog.Numeric}}},
		{RecordType: "0200", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Betrag", Pos: 50, Len: 8, Kind: catalog.Numeric}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	pad := func(s string) string { return s + strings.Repeat(" ", 255-len(s)) }
	lines := []string{pad("0001") + "1"}
	for range headerParts - 1 {
		lines = append(lines, pad("0001")+"2")
	}
	for range records {
		lines = append(lines, "0200"+strings.Repeat(" ", 9)+"POLICY1"+strings.Repeat(" ", 235)+"1")
	}
	lines = append(lines, pad("9999"+"0000000009")+" ") // a count that is a number, so that it is compared
	var pkgs []*portfolio.Package
	for p, err := range portfolio.Packages(gdv.NewReader(strings.NewReader(strings.Join(lines, "\n")+"\n"), gdv.WithCatalog(c)).Records()) {
		if err != nil {
			t.Fatal(err)
		}
		pkgs = append(pkgs, p)
	}
	if len(pkgs) != 1 {
		t.Fatalf("%d packages", len(pkgs))
	}
	before := work.Load()
	Package(pkgs[0], gdv.WithCatalog(c))
	return work.Load() - before
}

// Four times the records take about four times the steps, not sixteen. The test is serial: the counter is shared.
func TestWorkGrowsLinearlyWithTheRecordsOfAPackage(t *testing.T) {
	small, large := workOf(t, 1000, 1), workOf(t, 4000, 1)
	if small < 1000 {
		t.Fatalf("%d steps for 1000 records: the counter does not count", small)
	}
	if large > 5*small {
		t.Errorf("1000 records took %d steps, 4000 took %d: more than linear", small, large)
	}
}

// A header of many parts (0001 of part 2 in a row, the library keeps every record) must not make the count of
// the records quadratic: twice the parts take about twice the steps, not four times.
func TestWorkGrowsLinearlyWithTheHeaderRecordsOfAPackage(t *testing.T) {
	small, large := workOf(t, 10, 2000), workOf(t, 10, 8000)
	if small < 2000 {
		t.Fatalf("%d steps for 2000 header records: the counter does not count", small)
	}
	if large > 5*small {
		t.Errorf("2000 header records took %d steps, 8000 took %d: more than linear", small, large)
	}
}

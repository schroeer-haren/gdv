// SPDX-License-Identifier: MIT

package check_test

import (
	"fmt"
	"strings"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/check"
	"github.com/schroeer-haren/gdv/portfolio"
)

// exampleCatalog describes a header, a trailer and part 1 of 0200 with one amount. A real catalog comes from the
// official description; this one is built by hand.
func exampleCatalog() *catalog.Catalog {
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{
		{RecordType: "0001", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Satzart", Pos: 1, Len: 4, Kind: catalog.Numeric}}},
		{RecordType: "0200", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Beitrag", Pos: 44, Len: 8, Kind: catalog.Numeric, Decimals: 2}}},
		{RecordType: "9999", Part: "1", PartPos: catalog.NoPartNumber, Fields: []catalog.Field{{Name: "Anzahl", Pos: 5, Len: 10, Kind: catalog.Numeric}}},
	}})
	if err != nil {
		panic(err)
	}
	return c
}

// exampleFile is an invented package of one contract whose amount holds a letter and whose trailer counts two.
func exampleFile() string {
	record := func(recordType string, at map[int]string, number byte) string {
		b := []byte(strings.Repeat(" ", 256))
		copy(b, recordType)
		for pos, s := range at {
			copy(b[pos-1:], s)
		}
		if number != 0 {
			b[255] = number
		}
		return string(b) + "\n"
	}
	return record("0001", nil, '1') + record("0200", map[int]string{14: "POLICY1", 44: "0000x234"}, '1') + record("9999", map[int]string{5: "0000000002"}, 0)
}

func ExampleFile() {
	for f, err := range check.File(strings.NewReader(exampleFile()), gdv.WithCatalog(exampleCatalog())) {
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("line %d: %s %s %s %q\n", f.Line, f.Severity, f.Rule, f.RecordType, f.Field.Name)
	}
	// Output:
	// line 2: error NumberInvalid 0200 "Beitrag"
	// line 3: error TrailerCountMismatch 9999 "Anzahl"
}

func ExamplePackage() {
	c := exampleCatalog()
	for p, err := range portfolio.Packages(gdv.NewReader(strings.NewReader(exampleFile()), gdv.WithCatalog(orZero(c))).Records()) {
		if err != nil {
			fmt.Println(err)
			return
		}
		findings := check.Package(p, gdv.WithCatalog(orZero(c)))
		fmt.Println(len(findings), "findings, the first on line", findings[0].Line)
		for i := range findings {
			if findings[i].Severity >= check.Error { // a caller decides what fails
				fmt.Println(findings[i].Rule)
			}
		}
	}
	// Output:
	// 2 findings, the first on line 2
	// NumberInvalid
	// TrailerCountMismatch
}

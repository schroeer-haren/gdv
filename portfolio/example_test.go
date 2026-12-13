// SPDX-License-Identifier: MIT

package portfolio_test

import (
	"fmt"
	"strings"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/portfolio"
)

// line builds an invented record of 256 bytes: type, insurer, line of business,
// policy number, sequence number 01 and part number 1.
func line(recordType, insurer, lob, policy string) string {
	b := []byte(strings.Repeat(" ", 256))
	copy(b[0:], recordType)
	copy(b[4:], insurer)
	copy(b[10:], lob)
	copy(b[13:], policy)
	copy(b[30:], "01")
	b[255] = '1'
	return string(b)
}

func lines(rs ...string) *gdv.Reader {
	return gdv.NewReader(strings.NewReader(strings.Join(rs, "\n")+"\n"), gdv.WithCatalog(new(catalog.Catalog)))
}

// A file holds one package or several. Records of one contract belong together
// even if they are not next to each other and even if a motor policy carries
// several lines of business. What does not fit becomes an issue, never an error:
// here the second package has no trailer.
func ExamplePackages() {
	r := lines(
		line("0001", "8001", "", ""), line("0100", "8001", "050", "KFZ1"), line("0200", "8001", "050", "KFZ1"),
		line("0210", "8001", "050", "KFZ1"), line("0220", "8001", "051", "KFZ1"), line("0220", "8001", "053", "KFZ1"),
		line("0200", "8001", "030", "UNF9"), line("9999", "", "", ""),
		line("0001", "8002", "", ""), line("0200", "8002", "040", "LEB5"),
	)
	for p, err := range portfolio.Packages(r.Records()) {
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("package with %d records, trailer: %t\n", len(p.Records()), p.Trailer() != nil)
		for _, c := range p.Contracts() {
			k := c.Key()
			fmt.Println(" ", k.PolicyNumber, len(c.Records()), "records, lines", c.LinesOfBusiness())
		}
		for _, is := range p.Issues() {
			fmt.Println("  issue:", is.Kind, "at line", is.Line)
		}
	}
	// Output:
	// package with 8 records, trailer: true
	//   KFZ1 5 records, lines [050 051 053]
	//   UNF9 1 records, lines [030]
	// package with 2 records, trailer: false
	//   LEB5 1 records, lines [040]
	//   issue: MissingTrailer at line 10
}

// In an application (0052 to 9952) the transaction counts, not the policy number:
// the persons of the second transaction may carry the policy number of the first.
// They stay in their transaction.
func ExamplePackage_Transactions() {
	r := lines(
		line("0001", "8001", "", ""),
		line("0052", "8001", "050", "A1"), line("0100", "8001", "050", "A1"), line("0200", "8001", "050", "A1"), line("9952", "8001", "050", "A1"),
		line("0052", "8001", "050", "B1"), line("0100", "8001", "050", "A1"), line("0200", "8001", "050", "B1"), line("9952", "8001", "050", "B1"),
		line("9999", "", "", ""),
	)
	for p, err := range portfolio.Packages(r.Records()) {
		if err != nil {
			fmt.Println(err)
			return
		}
		for i, x := range p.Transactions() {
			fmt.Printf("transaction %d, %d records:", i+1, len(x.Records()))
			for _, c := range x.Contracts() {
				fmt.Print(" ", c.Key().PolicyNumber)
			}
			fmt.Println()
		}
	}
	// Output:
	// transaction 1, 4 records: A1
	// transaction 2, 4 records: A1 B1
}

// Contracts lists the contracts of a package by key: the policy number and the
// sequence number, with the lines of business of all their records. Records of one
// contract belong together wherever they stand in the file.
func ExamplePackage_Contracts() {
	r := lines(
		line("0001", "8001", "", ""), line("0200", "8001", "050", "KFZ1"), line("0200", "8001", "030", "UNF9"),
		line("0210", "8001", "050", "KFZ1"), line("9999", "", "", ""),
	)
	for p, err := range portfolio.Packages(r.Records()) {
		if err != nil {
			fmt.Println(err)
			return
		}
		for _, c := range p.Contracts() {
			k := c.Key()
			fmt.Println(k.PolicyNumber, k.SequenceNumber, len(c.Records()), "records, lines", c.LinesOfBusiness())
		}
	}
	// Output:
	// KFZ1 01 2 records, lines [050]
	// UNF9 01 1 records, lines [030]
}

// SPDX-License-Identifier: MIT

package gdv_test

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// The whole path in one place: load the catalog, read a file, read a field. In
// real code the catalog is the file you built from the official description
// (os.Open of ~/.cache/gdv/catalog.gdv) and the file is os.Open of the delivery;
// here both are invented and held in memory.
func Example() {
	// The catalog: a file as ./dev.sh catalog-build writes it, read by catalog.Load.
	var stored bytes.Buffer
	if err := exampleCatalog().Save(&stored); err != nil {
		fmt.Println(err)
		return
	}
	cat, err := catalog.Load(&stored)
	if err != nil {
		fmt.Println(err)
		return
	}

	// The file: records of 256 bytes, read one by one. Only an I/O error ends the loop.
	for rec, err := range gdv.NewReader(strings.NewReader(exampleFile()), gdv.WithCatalog(orZero(cat))).Records() {
		if err != nil {
			fmt.Println(err)
			return
		}
		if rec.Layout() == nil {
			fmt.Printf("line %d: type %s has no layout, its bytes are still there\n", rec.Line(), rec.RecordType())
			continue
		}
		// Fields by position: names change between releases, positions do not.
		start, err := rec.FieldAt(44)
		if err != nil {
			fmt.Println(err)
			return
		}
		date, err := start.Date()
		if err != nil {
			fmt.Println(err)
			return
		}
		premium, err := rec.FieldAt(116)
		if err != nil {
			fmt.Println(err)
			return
		}
		amount, err := premium.Decimal() // exact, with its sign; never a float64
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("line %d: type %s, start %s, premium %s\n", rec.Line(), rec.RecordType(), date, amount)
	}
	// Output:
	// line 1: type 0200, start 2024-01-01, premium 412.34
	// line 2: type 0999 has no layout, its bytes are still there
}

// Field reads a field by its name, which suits tools and display. The GDV repeats
// technical names within a part, so a name can be ambiguous (ErrAmbiguous), and
// names change between releases: lasting code uses FieldAt.
func ExampleRecord_Field() {
	rec := firstRecord()
	premium, err := rec.Field("NetPremium")
	if err != nil {
		fmt.Println(err)
		return
	}
	amount, err := premium.Decimal()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(amount)

	_, err = rec.Field("NoSuchField")
	fmt.Println(err)
	// Output:
	// 412.34
	// catalog: layout has no such field: line 1, record type 0200, field NoSuchField
}

// NewHeader makes the header records 0001 of a release with every version slot
// filled; the insurer and the dates are the caller's. An unknown release is
// ErrUnknownRelease.
func ExampleNewHeader() {
	c := buildExampleCatalog()
	header, err := gdv.NewHeader("2023-12-01", gdv.WithCatalog(orZero(c)))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(len(header), "record of", len(header[0].Bytes()), "bytes")
	slot, _ := header[0].Layout().FieldAt(105)
	fmt.Printf("slot %q of the contract record: %q\n", slot.Name, header[0].Bytes()[104:107])

	_, err = gdv.NewHeader("1999-01-01", gdv.WithCatalog(orZero(c)))
	fmt.Println(err)
	// Output:
	// 1 record of 256 bytes
	// slot "Slot" of the contract record: "1.2"
	// gdv: catalog cannot make a header for the release
}

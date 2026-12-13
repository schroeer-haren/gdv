// SPDX-License-Identifier: MIT

package catalog_test

import (
	"fmt"
	"strings"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv/catalog"
)

// Build a catalog by hand and let it choose the layout of a record. Choose
// never guesses: a record that fits no layout, or several, gets none.
func ExampleCatalog_Choose() {
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{
		{RecordType: "0210", LineOfBusiness: "050", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Plate", Pos: 114, Len: 12}}},
		{RecordType: "0210", LineOfBusiness: catalog.Fallback, Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Object", Pos: 44, Len: 30}}},
	}})
	if err != nil {
		fmt.Println(err)
		return
	}
	record := func(lineOfBusiness, part string) []byte {
		b := []byte(strings.Repeat(" ", catalog.RecordLen))
		copy(b, "0210")
		copy(b[wire.LineOfBusinessPos-1:], lineOfBusiness)
		copy(b[255:], part)
		return b
	}
	for _, rec := range [][]byte{record("050", "1"), record("130", "1"), record("050", "2")} {
		choice := c.Choose(catalog.Header{}, rec)
		if choice.Layout == nil {
			fmt.Println("no layout")
			continue
		}
		for f := range choice.Layout.Fields() {
			fmt.Println(f.Name)
		}
	}
	// Output:
	// Plate
	// Object
	// no layout
}

// New refuses a description that cannot be right, naming the layout and field by number but
// no content.
func ExampleNew_invalid() {
	_, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{
		RecordType: "0200", Part: "1", PartPos: 256,
		Fields: []catalog.Field{{Name: "A", Pos: 44, Len: 8}, {Name: "B", Pos: 51, Len: 4}},
	}}})
	fmt.Println(err)
	// Output:
	// catalog: layout 0, field 1: overlaps another field at position 51
}

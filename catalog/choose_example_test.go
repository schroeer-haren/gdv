// SPDX-License-Identifier: MIT

package catalog_test

import (
	"fmt"
	"strings"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv/catalog"
)

// An empty part number gives the first part only where that is certain: for a
// record type with a single layout. Where a wrong guess would read the bytes of
// one part as the fields of another, the record gets no layout and the candidates
// are listed.
func ExampleChoice_emptyPartNumber() {
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{
		{RecordType: "0400", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Only", Pos: 44, Len: 8}}},
		{RecordType: "0100", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Name", Pos: 44, Len: 8}}},
		{RecordType: "0100", Part: "4", PartPos: 256, Fields: []catalog.Field{{Name: "Bank", Pos: 44, Len: 8}}},
	}})
	if err != nil {
		fmt.Println(err)
		return
	}
	blank := func(recordType string) []byte {
		b := []byte(strings.Repeat(" ", catalog.RecordLen))
		copy(b, recordType)
		return b
	}
	single := c.Choose(catalog.Header{}, blank("0400"))
	fmt.Println("0400:", single.Kind, "without number:", single.NoNumber)
	several := c.Choose(catalog.Header{}, blank("0100"))
	fmt.Println("0100:", several.Kind, "candidates:", len(several.Candidates))
	// Output:
	// 0400: Certain without number: true
	// 0100: Unknown candidates: 2
}

// One layout can allow several values at one position: here the type of risk of
// a life part is "1" or "3" (the describing documents write it as one part with
// two digits). Every other value, and blanks, fit no layout.
func ExampleDiscriminator_values() {
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{
		RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256,
		Discriminators: []catalog.Discriminator{{Pos: 60, Values: []string{"1", "3"}}},
		Fields:         []catalog.Field{{Name: "Risk", Pos: 100, Len: 4}},
	}}})
	if err != nil {
		fmt.Println(err)
		return
	}
	b := []byte(strings.Repeat(" ", catalog.RecordLen))
	copy(b, "0220")
	copy(b[wire.LineOfBusinessPos-1:], "010")
	copy(b[255:], "1")
	for _, risk := range []string{"1", "3", "2", " "} {
		copy(b[59:], risk)
		fmt.Printf("%q: %v\n", risk, c.Choose(catalog.Header{}, b).Kind)
	}
	// Output:
	// "1": Certain
	// "3": Certain
	// "2": Unknown
	// " ": Unknown
}

// A weak discriminator, such as the repetition of the part number near the end of
// the record, rules out a layout only with another, non-blank value, and never the
// only layout that fits; the choice then says so. Blanks say nothing.
func ExampleDiscriminator_weak() {
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{
		RecordType: "0220", LineOfBusiness: "030", Part: "3", PartPos: 43,
		Discriminators: []catalog.Discriminator{{Pos: 249, Values: []string{"3"}, Weak: true}},
		Fields:         []catalog.Field{{Name: "Group", Pos: 100, Len: 4}},
	}}})
	if err != nil {
		fmt.Println(err)
		return
	}
	b := []byte(strings.Repeat(" ", catalog.RecordLen))
	copy(b, "0220")
	copy(b[wire.LineOfBusinessPos-1:], "030")
	copy(b[42:], "3")
	blank := c.Choose(catalog.Header{}, b) // the repetition at 249 is left blank
	fmt.Println("blank:", blank.Kind, "mismatch:", blank.WeakMismatch)
	copy(b[248:], "7")
	other := c.Choose(catalog.Header{}, b) // the repetition says 7
	fmt.Println("other:", other.Kind, "mismatch:", other.WeakMismatch)
	// Output:
	// blank: Certain mismatch: false
	// other: Certain mismatch: true
}

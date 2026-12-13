// SPDX-License-Identifier: MIT

package gdv_test

import (
	"bytes"
	"fmt"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// buildExampleCatalog is a tiny invented description: a header that names the version of
// the contract record, the contract record and the trailer.
func buildExampleCatalog() *catalog.Catalog {
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{
			{RecordType: "0001", Part: "1", PartPos: 256, Version: "1.0", Fields: []catalog.Field{{Name: "Insurer", Pos: 5, Len: 5}, {Name: "Slot", Pos: 105, Len: 3}}},
			{RecordType: "0200", LineOfBusiness: "050", Part: "1", PartPos: 256, Version: "1.2", Fields: []catalog.Field{
				{Name: "Name", Pos: 44, Len: 20},
				{Name: "Premium", Pos: 64, Len: 8, Kind: catalog.Numeric, Decimals: 2},
				{Name: "Sign", Pos: 72, Len: 1, Table: "signs"},
				{Name: "Start", Pos: 73, Len: 8, Kind: catalog.Date},
			}},
			{RecordType: "9999", Part: "1", PartPos: catalog.NoPartNumber, Version: "1.0", Fields: []catalog.Field{{Name: "Records", Pos: 5, Len: 6, Kind: catalog.Numeric}}},
		},
		Tables:      []catalog.TableData{{Name: "signs", Entries: []catalog.Entry{{Key: "+", Text: "positive"}, {Key: "-", Text: "negative"}}}},
		Releases:    []catalog.ReleaseData{{Date: "2023-12-01", Versions: []catalog.VersionData{{RecordType: "0001", Version: "1.0"}, {RecordType: "0200", Line: "050", Version: "1.2"}}}},
		HeaderSlots: []catalog.HeaderSlotData{{HeaderVersion: "1.0", Part: "1", Pos: 105, RecordType: "0200", Line: "050"}},
	})
	if err != nil {
		panic(err)
	}
	return c
}

// A record is made from a layout and its fields are set by kind. Every setter checks
// the value against the field and never cuts or rounds: here the amount has more
// decimal places than the field.
func ExampleRecordBuilder() {
	c := buildExampleCatalog()
	var contract *catalog.Layout
	for l := range c.Layouts() {
		if l.RecordType() == "0200" {
			contract = l
		}
	}
	b := gdv.NewRecordBuilder(contract)
	name, _ := contract.Field("Name")
	premium, _ := contract.Field("Premium")
	start, _ := contract.Field("Start")
	fmt.Println(b.SetText(name, "Erika Mustermann"))
	fmt.Println(b.SetDecimal(premium, gdv.NewDecimal(-1250, 2))) // the sign field behind it gets "-"
	fmt.Println(b.SetDate(start, gdv.Date{Year: 2024, Month: 1, Day: 31}))
	fmt.Println(b.SetDecimal(premium, gdv.NewDecimal(1, 3)) != nil)
	fmt.Printf("%q\n", b.Bytes()[43:80])
	// Output:
	// <nil>
	// <nil>
	// <nil>
	// true
	// "Erika Mustermann    00001250-31012024"
}

// FileWriter writes a package: the header of a release, the records, the trailer. It
// reads every record back with the catalog before it writes it, so the file reads
// back with the layouts the builders had. The caller sets the totals of the trailer.
func ExampleFileWriter() {
	c := buildExampleCatalog()
	var file bytes.Buffer
	w := gdv.NewFileWriter(&file, gdv.WithCatalog(orZero(c)))

	header, err := gdv.NewHeader("2023-12-01", gdv.WithCatalog(orZero(c)))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(w.Begin(header))

	var contract, trailer *catalog.Layout
	for l := range c.Layouts() {
		switch l.RecordType() {
		case "0200":
			contract = l
		case "9999":
			trailer = l
		}
	}
	b := gdv.NewRecordBuilder(contract)
	name, _ := contract.Field("Name")
	fmt.Println(b.SetText(name, "Erika Mustermann"))
	fmt.Println(w.Write(b))

	t := gdv.NewRecordBuilder(trailer)
	records, _ := trailer.Field("Records")
	fmt.Println(t.SetDecimal(records, gdv.NewDecimal(1, 0)))
	fmt.Println(w.End(t))

	for r, err := range gdv.NewReader(&file, gdv.WithCatalog(orZero(c))).Records() {
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(r.RecordType(), r.Layout() != nil)
	}
	// Output:
	// <nil>
	// <nil>
	// <nil>
	// <nil>
	// <nil>
	// 0001 true
	// 0200 true
	// 9999 true
}

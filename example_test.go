// SPDX-License-Identifier: MIT

package gdv_test

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// exampleCatalog describes part 1 of record type 0200 with two fields. A real
// catalog comes from the official description; this one is built by hand.
func exampleCatalog() *catalog.Catalog {
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{
		RecordType: "0200", Part: "1", PartPos: 256,
		Fields: []catalog.Field{
			{Name: "StartDate", Pos: 44, Len: 8, Kind: catalog.Date},
			{Name: "NetPremium", Pos: 116, Len: 12, Kind: catalog.Numeric, Decimals: 2},
		},
	}}})
	if err != nil {
		panic(err)
	}
	return c
}

// exampleFile is an invented file of two lines: a record of 256 bytes with the
// start date 1 January 2024 and the net premium 412.34, and one nobody described.
func exampleFile() string {
	contract := []byte(strings.Repeat(" ", 256))
	copy(contract, "0200")
	copy(contract[43:], "01012024")
	copy(contract[115:], "000000041234")
	contract[255] = '1'
	other := []byte(strings.Repeat(" ", 256))
	copy(other, "0999")
	return string(contract) + "\r\n" + string(other) + "\r\n"
}

// Read a file record by record. A record without layout is not an error: ask for
// its fields and the error says so.
func ExampleReader_Records() {
	for rec, err := range gdv.NewReader(strings.NewReader(exampleFile()), gdv.WithCatalog(exampleCatalog())).Records() {
		if err != nil {
			fmt.Println("cannot read:", err) // only an I/O error ends the file
			return
		}
		_, err := rec.FieldAt(44)
		fmt.Printf("line %d: type %s, part %q, readable: %v\n", rec.Line(), rec.RecordType(), rec.Part(), err == nil)
	}
	// Output:
	// line 1: type 0200, part "1", readable: true
	// line 2: type 0999, part "", readable: false
}

// Read fields by position. Names change between releases of the GDV and repeat
// within a part, positions do not; use Field(name) for tools and display. An empty
// field and the amount 0 are different things: ask IsEmpty before you trust a number.
func ExampleRecord_FieldAt() {
	rec := firstRecord()

	start, err := rec.FieldAt(44)
	if err != nil {
		fmt.Println(err)
		return
	}
	date, err := start.Date()
	fmt.Println(date, err)

	premium, err := rec.Field("NetPremium")
	if err != nil {
		fmt.Println(err)
		return
	}
	amount, err := premium.Decimal()
	fmt.Println(amount, premium.IsEmpty(), err)

	// Printing a value or record never shows its content, only that it is hidden.
	fmt.Println(start)
	// Output:
	// 2024-01-01 <nil>
	// 412.34 false <nil>
	// gdv.Value{redacted}
}

func firstRecord() *gdv.Record { return firstRecordOf(exampleFile()) }

// A field that does not fit its kind is an error that names the place, never the content.
func ExampleValue_Decimal() {
	file := strings.Replace(exampleFile(), "000000041234", "00000004123X", 1)
	for rec, err := range gdv.NewReader(strings.NewReader(file), gdv.WithCatalog(exampleCatalog())).Records() {
		if err != nil {
			fmt.Println(err)
			return
		}
		premium, err := rec.Field("NetPremium")
		if err != nil {
			fmt.Println(err)
			return
		}
		_, err = premium.Decimal()
		fmt.Println(err)
		return
	}
	// Output:
	// gdv: value cannot be read: line 1, record type 0200, field NetPremium
}

// Insurers write unknown parts of a date as zeros or blanks. Date keeps what is known
// and never invents the rest; IsEmpty tells a field with nothing in it from a date.
func ExampleValue_Date() {
	for _, written := range []string{"15032024", "0103    ", "00000000", "29022023"} {
		file := strings.Replace(exampleFile(), "01012024", written, 1)
		rec := firstRecordOf(file)
		start, err := rec.FieldAt(44)
		if err != nil {
			fmt.Println(err)
			return
		}
		date, err := start.Date()
		fmt.Printf("%s: %v, empty: %v, error: %v\n", written, date, start.IsEmpty(), err != nil)
	}
	// Output:
	// 15032024: 2024-03-15, empty: false, error: false
	// 0103    : 0000-03-01, empty: false, error: false
	// 00000000: 0000-00-00, empty: true, error: false
	// 29022023: 0000-00-00, empty: false, error: true
}

func firstRecordOf(file string) *gdv.Record {
	for rec, err := range gdv.NewReader(strings.NewReader(file), gdv.WithCatalog(exampleCatalog())).Records() {
		if err != nil {
			panic(err)
		}
		return rec
	}
	panic("no record")
}

// Records of the wrong length are read, not refused: they report it as an issue,
// and a record that is too long has no layout, because after the first multi-byte
// character every position would be wrong.
func ExampleRecord_Issues() {
	file := exampleFile() + "0999 short\r\n" + strings.Repeat("x", 256) + "\u00fc\r\n" + "text\r\n"
	for rec, err := range gdv.NewReader(strings.NewReader(file), gdv.WithCatalog(exampleCatalog())).Records() {
		if err != nil {
			fmt.Println(err)
			return
		}
		var kinds []gdv.IssueKind
		for _, issue := range rec.Issues() {
			kinds = append(kinds, issue.Kind)
		}
		fmt.Printf("line %d: %d bytes, issues %v\n", rec.Line(), len(rec.Raw()), kinds)
	}
	// Output:
	// line 1: 256 bytes, issues []
	// line 2: 256 bytes, issues []
	// line 3: 10 bytes, issues [RecordTooShort]
	// line 4: 258 bytes, issues [RecordTooLong RecordTypeInvalid]
	// line 5: 4 bytes, issues [RecordTooShort RecordTypeInvalid]
}

// A Writer gives back what the Reader read, byte for byte: line endings, a missing
// last ending, a byte order mark, even records of the wrong length. Copy a file
// through it and nothing changes.
func ExampleWriter() {
	file := exampleFile() + "0999 short"
	var out bytes.Buffer
	w := gdv.NewWriter(&out)
	for rec, err := range gdv.NewReader(strings.NewReader(file), gdv.WithCatalog(new(catalog.Catalog))).Records() {
		if err != nil {
			fmt.Println(err)
			return
		}
		if err := w.Write(rec); err != nil {
			fmt.Println(err)
			return
		}
	}
	fmt.Println(out.String() == file)
	// Output: true
}

// The character set is never guessed: tell the reader what the agreement with the
// insurer says. The option changes only how Text decodes; Raw keeps the bytes.
func ExampleWithEncoding() {
	record := []byte(strings.Repeat(" ", 256))
	copy(record, "0200")
	copy(record[43:], []byte{'M', 0x84, 'r', 'z'}) // "März" in CP850; in ISO-8859-1 0x84 is a control character
	cat, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{
		RecordType: "0200", Part: "1", PartPos: 256,
		Fields: []catalog.Field{{Name: "Name", Pos: 44, Len: 10}},
	}}})
	if err != nil {
		fmt.Println(err)
		return
	}
	record[255] = '1'
	for _, enc := range []gdv.Encoding{gdv.Latin1, gdv.CP850} {
		for rec, err := range gdv.NewReader(bytes.NewReader(record), gdv.WithCatalog(orZero(cat)), gdv.WithEncoding(enc)).Records() {
			if err != nil {
				fmt.Println(err)
				return
			}
			name, _ := rec.Field("Name")
			fmt.Printf("%q\n", name.Text())
		}
	}
	// Output:
	// "M rz"
	// "März"
}

// A description of your own replaces the built-in one: here a small one made by hand,
// for a file that the built-in description does not cover or in a test.
func ExampleWithCatalog() {
	rd := gdv.NewReader(strings.NewReader(exampleFile()), gdv.WithCatalog(exampleCatalog()))
	cat, err := rd.Catalog()
	if err != nil {
		fmt.Println(err)
		return
	}
	n := 0
	for range cat.Layouts() {
		n++
	}
	fmt.Println(n, "layout")
	// Output: 1 layout
}

// A number whose decimal places the description does not state is refused instead of
// being read with a guessed scale; Raw gives its digits.
func ExampleValue_Raw() {
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{
		RecordType: "0200", Part: "1", PartPos: 256,
		Fields: []catalog.Field{{Name: "Sum", Pos: 44, Len: 14, Kind: catalog.Numeric, DecimalsUnstated: true}},
	}}})
	if err != nil {
		panic(err)
	}
	record := []byte(strings.Repeat(" ", 256))
	copy(record, "0200")
	copy(record[43:], "00000000041234")
	record[255] = '1'
	for rec, err := range gdv.NewReader(bytes.NewReader(record), gdv.WithCatalog(c)).Records() {
		if err != nil {
			panic(err)
		}
		v, err := rec.Field("Sum")
		if err != nil {
			panic(err)
		}
		_, err = v.Decimal()
		fmt.Println(errors.Is(err, gdv.ErrDecimalsUnstated), string(v.Raw()))
	}
	// Output: true 00000000041234
}

// A scale that the description does not state is the caller's to give: read the digits with Raw, ask the insurer, and
// build the number with NewDecimal. Here the insurer says the amount is in whole cents.
func ExampleNewDecimal() {
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{
		RecordType: "0200", Part: "1", PartPos: 256,
		Fields: []catalog.Field{{Name: "Sum", Pos: 44, Len: 9, Kind: catalog.Numeric, DecimalsUnstated: true}},
	}}})
	if err != nil {
		panic(err)
	}
	record := []byte(strings.Repeat(" ", 256))
	copy(record, "0200")
	copy(record[43:], "000041234")
	record[255] = '1'
	for rec, err := range gdv.NewReader(bytes.NewReader(record), gdv.WithCatalog(c)).Records() {
		if err != nil {
			panic(err)
		}
		v, err := rec.Field("Sum")
		if err != nil {
			panic(err)
		}
		if _, err := v.Decimal(); err != nil {
			unscaled, err := strconv.ParseInt(strings.TrimLeft(string(v.Raw()), "0"), 10, 64)
			if err != nil {
				panic(err)
			}
			fmt.Println(gdv.NewDecimal(unscaled, 2)) // the scale comes from the insurer, not from the file
		}
	}
	// Output: 412.34
}

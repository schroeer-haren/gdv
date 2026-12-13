// SPDX-License-Identifier: MIT

package gdv_test

// Acceptance test of the walking skeleton: the six parts of a portfolio file that
// a typical consumer reads are built with catalog.New, and invented records, put
// together byte by byte, are read through the public API. Positions and kinds come
// from a consumer's layout table (a second, independent source), the expected values
// are written out by hand from the same documentation, not computed by code under test.

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

func text(name string, pos, length int) catalog.Field {
	return catalog.Field{Name: name, Pos: pos, Len: length}
}

func date(name string, pos int) catalog.Field {
	return catalog.Field{Name: name, Pos: pos, Len: 8, Kind: catalog.Date}
}

func amount(name string, pos int) catalog.Field {
	return catalog.Field{Name: name, Pos: pos, Len: 12, Kind: catalog.Numeric, Decimals: 2}
}

// portfolioCatalog holds the six parts the consumer reads, plus the accident part 3 that
// the consumer recognizes only to skip it.
func portfolioCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	const partPos = 256
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{
		{RecordType: "0200", Part: "1", PartPos: partPos, Fields: []catalog.Field{
			date("StartDate", 44), date("EndDate", 52), date("MainDueDate", 60),
			text("PaymentMode", 68, 1), text("Status", 69, 1),
			date("TerminationDate", 72), date("ChangeDate", 90),
			text("Currency", 113, 3), amount("NetPremium", 116), date("ApplicationDate", 201),
		}},
		{RecordType: "0200", Part: "2", PartPos: partPos, Fields: []catalog.Field{amount("Premium", 72)}},
		{RecordType: "0100", Part: "1", PartPos: partPos, Fields: []catalog.Field{
			text("Name", 44, 30), text("Name2", 74, 30), text("FirstName", 104, 30),
			date("BirthDate", 226), text("Role", 237, 2),
		}},
		{RecordType: "0210", LineOfBusiness: "050", Part: "1", PartPos: partPos, Fields: []catalog.Field{
			text("Make", 50, 15), text("Model", 65, 25), text("HSN", 90, 4), text("TSN", 94, 3),
			text("VIN", 97, 17), text("Plate", 114, 12), date("FirstRegistration", 126),
		}},
		{RecordType: "0220", LineOfBusiness: "051", Part: "1", PartPos: partPos, Fields: []catalog.Field{
			text("LiabilityClass", 102, 5),
		}},
		// accident, insured person: the part number sits at 49, not at 256
		{RecordType: "0220", LineOfBusiness: "030", Part: "1", PartPos: 49, Fields: []catalog.Field{
			text("Name", 86, 30), text("FirstName", 116, 30), date("BirthDate", 146),
		}},
		// accident part 3 carries its number at 43; the consumer does not read it
		{RecordType: "0220", LineOfBusiness: "030", Part: "3", PartPos: 43},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// builder puts an invented record together byte by byte.
type builder struct{ b [catalog.RecordLen]byte }

func newRecord(recordType, lineOfBusiness string) *builder {
	r := &builder{}
	for i := range r.b {
		r.b[i] = ' '
	}
	return r.set(1, recordType).set(11, lineOfBusiness)
}

// set writes s from the 1-based pos; escapes such as \xfc stand for single ISO-8859-1 bytes.
func (r *builder) set(pos int, s string) *builder {
	copy(r.b[pos-1:], s)
	return r
}

func (r *builder) String() string { return string(r.b[:]) }

// read reads the records with CRLF line endings and fails on any error.
func readAll(t *testing.T, c *catalog.Catalog, ending string, records ...*builder) []*gdv.Record {
	t.Helper()
	var sb strings.Builder
	for _, r := range records {
		sb.WriteString(r.String() + ending)
	}
	var out []*gdv.Record
	for r, err := range gdv.NewReader(strings.NewReader(sb.String()), gdv.WithCatalog(orZero(c))).Records() {
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	if len(out) != len(records) {
		t.Fatalf("read %d records, want %d", len(out), len(records))
	}
	return out
}

// consumer renders a value the way a simple parser stores it: empty text, empty or
// zero amounts and dates with an unknown day or month are "no value" (""), dates are
// ISO, amounts have their decimal places. It reads the value through the public API only.
func consumer(t *testing.T, r *gdv.Record, name string) string {
	t.Helper()
	v, err := r.Field(name)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	f, _ := r.Layout().Field(name) // names are unique in these layouts
	switch {
	case v.IsEmpty():
		return ""
	case f.Kind == catalog.Date:
		d, err := v.Date()
		if err != nil {
			return "unreadable"
		}
		if d.Day == 0 || d.Month == 0 {
			return ""
		}
		return d.String()
	case f.Kind == catalog.Numeric:
		d, err := v.Magnitude()
		if err != nil {
			return "unreadable"
		}
		return d.String()
	}
	return v.Text()
}

func contract() *builder {
	return newRecord("0200", "050").set(5, "9001 ").set(14, "        KF-100200").set(31, "00").
		set(43, "1").set(44, "01012024").set(52, "01012027").set(60, "01010000").set(68, "1").set(69, "1").
		set(90, "15102026").set(113, "EUR").set(116, "000000041234").set(201, "20122023").set(256, "1")
}

func TestPortfolioContractPart1(t *testing.T) {
	t.Parallel()
	r := readAll(t, portfolioCatalog(t), "\r\n", contract())[0]
	if r.RecordType() != "0200" || r.Part() != "1" {
		t.Fatalf("record %s part %s", r.RecordType(), r.Part())
	}
	want := map[string]string{
		"StartDate": "2024-01-01", "EndDate": "2027-01-01", "PaymentMode": "1", "Status": "1",
		"TerminationDate": "", "ChangeDate": "2026-10-15", "Currency": "EUR", "NetPremium": "412.34", "ApplicationDate": "2023-12-20",
	}
	for name, w := range want {
		if got := consumer(t, r, name); got != w {
			t.Errorf("%s = %q, want %q", name, got, w)
		}
	}
	// the main due date keeps day and month only; the consumer stores "01.01."
	if d, err := mustField(t, r, "MainDueDate").Date(); err != nil || d != (gdv.Date{Month: 1, Day: 1}) {
		t.Errorf("MainDueDate = %v, %v; want day 1, month 1, no year", d, err)
	}
}

func mustField(t *testing.T, r *gdv.Record, name string) gdv.Value {
	t.Helper()
	v, err := r.Field(name)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestPortfolioContractPart1Faulty(t *testing.T) {
	t.Parallel()
	r := readAll(t, portfolioCatalog(t), "\r\n",
		contract().set(44, "31022024").set(52, "0101ABCD").set(60, "15130000").set(116, "00000001234X").set(72, "00000000"))[0]
	for _, name := range []string{"StartDate", "EndDate", "MainDueDate", "NetPremium"} {
		if got := consumer(t, r, name); got != "unreadable" {
			t.Errorf("%s = %q, want unreadable", name, got)
		}
	}
	for _, name := range []string{"StartDate", "EndDate", "NetPremium"} {
		v := mustField(t, r, name)
		_, errDate := v.Date()
		_, errDecimal := v.Magnitude()
		if !errors.Is(errors.Join(errDate, errDecimal), gdv.ErrValue) {
			t.Errorf("%s: want ErrValue", name)
		}
	}
	if got := consumer(t, r, "TerminationDate"); got != "" {
		t.Errorf("TerminationDate of zeros = %q, want no value", got)
	}
}

// Every remaining difference to a simple parser, one row each, with the reason. The "consumer" column
// is a literal written by hand from reading a typical consumer's code, not computed; "library" is what the library gives. The consumer's policies stay with the caller: it decides what a
// partial date or a year before 1900 means for its own data.
func TestPortfolioDeviationsFromASimpleParser(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		field    string
		pos      int
		bytes    string
		consumer string
		library  string
		reason   string
	}{
		{
			"year range", "StartDate", 44, "01011850", "unreadable", "1850-01-01",
			"The consumer accepts years 1900 to 2199 only; the library knows every calendar year, the caller applies the range",
		},
		{
			"unknown day", "StartDate", 44, "00032024", "no value", "2024-03-00",
			"The consumer drops dates with day or month 0; the library keeps the part that is known",
		},
		{
			"unknown year in blanks", "StartDate", 44, "0101    ", "unreadable", "0000-01-01",
			"insurers pad with blanks; the consumer only reads blank-padded main due dates, the library every date",
		},
		{
			"main due date, impossible day", "MainDueDate", 60, "29022023", "29.02.", "unreadable",
			"The consumer reads only day and month and takes year 2000 for the check; the library checks the whole date. A caller that wants day and month reads Raw",
		},
		{
			"main due date, garbage year", "MainDueDate", 60, "0101ABCD", "01.01.", "unreadable",
			"The consumer ignores everything after day and month; the library does not read half a date. A caller that wants day and month reads Raw",
		},
		{
			"left-aligned amount", "NetPremium", 116, "41234       ", "412.34", "unreadable",
			"The consumer trims blanks on both sides; trailing blanks make the scale unclear, so the library refuses instead of shifting silently",
		},
		{
			"amount of zeros", "NetPremium", 116, "000000000000", "no value", "0.00",
			"The consumer sees no value; the library gives the number 0 and IsEmpty says the field is empty",
		},
		{
			"blank amount", "NetPremium", 116, "            ", "no value", "unreadable",
			"The consumer sees no value; the library has no number there (ErrValue) and IsEmpty says empty",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := readAll(t, portfolioCatalog(t), "\r\n", contract().set(tt.pos, tt.bytes))[0]
			v := mustField(t, r, tt.field)
			got := "unreadable"
			if f, _ := r.Layout().Field(tt.field); f.Kind == catalog.Date {
				if d, err := v.Date(); err == nil {
					got = d.String()
				}
			} else if d, err := v.Magnitude(); err == nil {
				got = d.String()
			}
			if got != tt.library {
				t.Errorf("library = %q, want %q (%s)", got, tt.library, tt.reason)
			}
			if tt.consumer == tt.library {
				t.Errorf("row is no deviation: the consumer and the library both give %q", tt.consumer)
			}
		})
	}
}

func TestPortfolioContractPart2(t *testing.T) {
	t.Parallel()
	r := readAll(t, portfolioCatalog(t), "\r\n", newRecord("0200", "000").set(72, "000000011900").set(256, "2"))[0]
	if r.Part() != "2" || consumer(t, r, "Premium") != "119.00" {
		t.Errorf("part %q, premium %q; want 2 and 119.00", r.Part(), consumer(t, r, "Premium"))
	}
}

func TestPortfolioAddressPart1(t *testing.T) {
	t.Parallel()
	person := newRecord("0100", "050").set(43, "1").set(44, "M\xfcller").set(104, "J\xfcrgen").set(226, "03041970").set(237, "01").set(256, "1")
	company := newRecord("0100", "050").set(43, "3").set(44, "Halterfirma GmbH").set(74, "& Co. KG").set(226, "00000000").set(237, "11").set(256, "1")
	unknownDay := newRecord("0100", "040").set(44, "\xd6zdemir").set(104, "Ay?e").set(226, "00001985").set(237, "01").set(256, "1")
	got := readAll(t, portfolioCatalog(t), "\r\n", person, company, unknownDay)
	want := []map[string]string{
		{"Name": "Müller", "Name2": "", "FirstName": "Jürgen", "BirthDate": "1970-04-03", "Role": "01"},
		{"Name": "Halterfirma GmbH", "Name2": "& Co. KG", "FirstName": "", "BirthDate": "", "Role": "11"},
		{"Name": "Özdemir", "Name2": "", "FirstName": "Ay?e", "BirthDate": "", "Role": "01"},
	}
	for i, w := range want {
		for name, v := range w {
			if g := consumer(t, got[i], name); g != v {
				t.Errorf("record %d %s = %q, want %q", i, name, g, v)
			}
		}
	}
	// the unknown day and month stay visible to the caller: only the year is known
	d, err := mustField(t, got[2], "BirthDate").Date()
	if err != nil || d != (gdv.Date{Year: 1985}) {
		t.Errorf("BirthDate = %v, %v; want only the year 1985", d, err)
	}
}

// Parts 2 to 5 of 0100 carry bank, contact and tax data: the consumer never reads them,
// and no layout means no field to read by mistake.
func TestPortfolioAddressPartsWithPersonalDataHaveNoLayout(t *testing.T) {
	t.Parallel()
	for _, part := range []string{"2", "3", "4", "5"} {
		r := readAll(t, portfolioCatalog(t), "\r\n", newRecord("0100", "050").set(43, "DE02120300000000202051").set(256, part))[0]
		if r.Layout() != nil {
			t.Errorf("0100 part %s has a layout", part)
		}
		if _, err := r.FieldAt(44); !errors.Is(err, gdv.ErrNoLayout) {
			t.Errorf("0100 part %s: error = %v, want ErrNoLayout", part, err)
		}
		for f := range r.Layout().Fields() { // the natural loop must not panic on a record without layout
			t.Errorf("0100 part %s: field %v of a record without layout", part, f)
		}
	}
}

func TestPortfolioMotorVehicle(t *testing.T) {
	t.Parallel()
	vehicle := newRecord("0210", "050").set(50, "VW").set(65, "Golf Variant").set(90, "0603").set(94, "BRK").
		set(97, "WVWZZZ1KZAW000001").set(114, "EL-AB 123").set(126, "15062019").set(256, "1")
	liability := newRecord("0220", "051").set(102, "SF12").set(110, "00045000").set(256, "1")
	got := readAll(t, portfolioCatalog(t), "\r\n", vehicle, liability)
	for name, want := range map[string]string{
		"Make": "VW", "Model": "Golf Variant", "HSN": "0603", "TSN": "BRK", "VIN": "WVWZZZ1KZAW000001",
		"Plate": "EL-AB 123", "FirstRegistration": "2019-06-15",
	} {
		if g := consumer(t, got[0], name); g != want {
			t.Errorf("%s = %q, want %q", name, g, want)
		}
	}
	if g := consumer(t, got[1], "LiabilityClass"); g != "SF12" {
		t.Errorf("LiabilityClass = %q, want SF12", g)
	}
}

func TestPortfolioOtherPartsAreNotRead(t *testing.T) {
	t.Parallel()
	records := []*builder{
		newRecord("0210", "040").set(256, "1"), // line of business without a layout
		newRecord("0210", "050").set(256, "2"), // part without a layout
		newRecord("0211", "050").set(256, "1"),
		newRecord("0362", "050").set(256, "1"),
		newRecord("0001", "").set(256, "1"),
		newRecord("9999", ""),
	}
	for i, r := range readAll(t, portfolioCatalog(t), "\r\n", records...) {
		if _, err := r.FieldAt(50); !errors.Is(err, gdv.ErrNoLayout) {
			t.Errorf("record %d (%s): error = %v, want ErrNoLayout", i, r.RecordType(), err)
		}
	}
}

func person(counter, name, first, birth string) *builder {
	return newRecord("0220", "030").set(43, counter).set(49, "1").set(86, name).set(116, first).set(146, birth).set(256, "X")
}

func TestPortfolioAccidentInsuredPersons(t *testing.T) {
	t.Parallel()
	got := readAll(t, portfolioCatalog(t), "\r\n",
		person("000001", "Schr\xf6der", "Anna", "01022010"), person("000002", "Schr\xf6der", "Ben", "05062012"))
	for i, want := range [][3]string{{"Schröder", "Anna", "2010-02-01"}, {"Schröder", "Ben", "2012-06-05"}} {
		r := got[i]
		if r.Part() != "1" || consumer(t, r, "Name") != want[0] || consumer(t, r, "FirstName") != want[1] || consumer(t, r, "BirthDate") != want[2] {
			t.Errorf("person %d wrong: part %q", i, r.Part())
		}
	}
}

// Part 3 has its number at 43. The consumer skips such records, also when the byte at 49
// happens to say 1: wrong fields are worse than none.
func TestPortfolioAccidentPart3IsNotReadAsAPerson(t *testing.T) {
	t.Parallel()
	clean := newRecord("0220", "030").set(43, "3").set(86, "Do not read").set(256, "X")
	clash := newRecord("0220", "030").set(43, "3").set(49, "1").set(86, "Do not read").set(256, "X")
	got := readAll(t, portfolioCatalog(t), "\r\n", clean, clash)
	if got[0].Part() != "3" {
		t.Errorf("part = %q, want 3", got[0].Part())
	}
	if _, err := got[0].Field("Name"); !errors.Is(err, gdv.ErrNoField) {
		t.Errorf("part 3: error = %v, want ErrNoField", err)
	}
	if got[1].Layout() != nil {
		t.Error("record that fits parts 1 and 3 got a layout")
	}
	if _, err := got[1].FieldAt(86); !errors.Is(err, gdv.ErrNoLayout) {
		t.Errorf("error = %v, want ErrNoLayout", err)
	}
}

func TestPortfolioWholeFileMixesRecordTypes(t *testing.T) {
	t.Parallel()
	header := newRecord("0001", "").set(5, "9001").set(256, "1")
	trailer := newRecord("9999", "").set(5, "9001")
	got := readAll(t, portfolioCatalog(t), "\n",
		header, newRecord("0100", "050").set(44, "Muster").set(237, "01").set(256, "1"), contract(), trailer)
	var parts []string
	for _, r := range got {
		parts = append(parts, fmt.Sprintf("%s/%s", r.RecordType(), r.Part()))
	}
	if want := "0001/ 0100/1 0200/1 9999/"; strings.Join(parts, " ") != want {
		t.Errorf("record types and parts = %q, want %q", strings.Join(parts, " "), want)
	}
}

// Framings a simple parser accepts, and the reader accepts them as well: a Ctrl-Z at the end, trailing blank
// lines and block mode (256 bytes per record without line endings). a simple parser decides by itself; the
// library takes the same files without an error, with the same records, and keeps every byte.
func TestPortfolioFramingsASimpleParserAccepts(t *testing.T) {
	t.Parallel()
	one := contract().String()
	tests := map[string]string{
		"Ctrl-Z at the end":        one + "\r\n" + one + "\r\n\x1a",
		"trailing blank lines":     one + "\r\n" + one + "\r\n\r\n\n",
		"block mode, no line ends": one + one,
		"block mode, Ctrl-Z":       one + one + "\x1a",
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			n := 0
			for r, err := range gdv.NewReader(strings.NewReader(input), gdv.WithCatalog(portfolioCatalog(t))).Records() {
				if err != nil || r.Layout() == nil || len(r.Issues()) != 0 {
					t.Fatalf("record %d: error %v, layout %v, issues %v", n+1, err, r.Layout(), r.Issues())
				}
				n++
			}
			if n != 2 {
				t.Errorf("records = %d, want 2", n)
			}
		})
	}
}

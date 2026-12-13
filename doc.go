// SPDX-License-Identifier: MIT

// Package gdv reads and writes files in the GDV format completely and without
// loss.
//
// GDV is the exchange format of the German insurance industry between insurers
// and intermediaries (Gesamtverband der Deutschen Versicherungswirtschaft). A
// file is a sequence of records of 256 bytes. Every record starts with a four
// digit record type (0200 is a contract, 9999 the trailer) and ends with a part
// number, and its fields sit at fixed positions. Which fields a record has is
// not in the code of this package but in the description of the GDV, which the library
// carries with it (package catalog, catalog.Default): readers, writers and checks use
// it without being told, and every layout links to its page on the GDV website.
// WithCatalog names a description of your own (a release the library does not know
// yet, an insurer's extension, a small description for a test).
//
// # Reading
//
// The path is Reader, Record, Value:
//
//	for rec, err := range gdv.NewReader(file).Records() {
//		if err != nil { ... } // only an I/O error ends the file
//		start, err := rec.FieldAt(44)
//		date, err := start.Date()
//	}
//
// A Reader gives every record of the file in order, whatever it holds: a line
// that is no record, a record of another length, a record type the catalog does
// not know. Nothing is skipped and nothing stops the file; what is odd becomes an
// Issue of the record (Record.Issues), and a record whose layout cannot be chosen
// has no layout, so asking for its fields is an error that says so (ErrNoLayout).
// A Writer writes the records back byte for byte, line endings and byte order
// mark included. Package portfolio groups records into packages, transactions and
// contracts, and package check validates a file and reports findings.
//
// A Value is the bytes of one field. Read them by their kind: Text for
// alphanumeric fields, Date for dates, Decimal and Magnitude for numbers, Meaning
// for what a value table says about the key. Raw gives the bytes unchanged.
//
// # Writing
//
// RecordBuilder makes records from a layout and checks every value against its
// field. FileWriter writes the header (NewHeader), the records and the trailer of
// a package and reads every record back with the catalog before it writes it.
//
// # Pitfalls
//
// Character set: nothing is detected. The default is ISO-8859-1; a file in another
// set is read with WithEncoding (CP850, CP437, Windows-1252, ISO-8859-15). Files
// that a program saved as UTF-8 have records longer than 256 bytes (an umlaut takes
// two bytes) and no layout.
//
// Amounts: a number is exact, never a float64. Decimal reads an amount with its
// sign field ("+" or "-" in the byte behind it) and is the one to use. Magnitude
// is the digits alone: an amount of minus 12.50 is 12.50 there. A field that is
// empty and a field that holds 0 are different things; ask Value.IsEmpty before you
// trust a zero.
//
// Premiums and dates in practice (seen in files of life insurance, line 010; the
// description does not say so, see docs/edge-cases.md; ask your insurer): the net
// total of 0200 part 1 may be what the customer pays, and the gross total of 0200
// part 2 the tariff premium before surplus participation, often higher. Insurers
// may deliver the coming state weeks ahead, so a change date in the future may mean
// that the values apply from then: compare it with today before a value is
// applied. The library applies nothing.
//
// Names and positions: the GDV repeats field names within a part and renames them
// between releases, so the same name can mean two fields (ErrAmbiguous). Lasting
// code reads by position (Record.FieldAt).
//
// Privacy: records and values hold personal data. Printing, logging (log/slog) or
// serializing a Record, Value or RecordBuilder shows "redacted" or fails, and
// errors, issues and reports name the line, the record type and the field, never
// content. Whoever needs the content asks for it explicitly with Text, Raw or
// Decimal.
//
// Memory: a Reader holds one record at a time, but package portfolio holds a whole
// package, and a file may be a single package.
//
// The GDV description itself is wrong in places and files in practice deviate from it
// in habits that are no corruption (blank signs, left-aligned numbers, unknown line
// endings). docs/edge-cases.md in the repository lists every oddity found with its
// source and the test that covers it.
package gdv

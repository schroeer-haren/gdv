// SPDX-License-Identifier: MIT

// Package check validates GDV files and reports every deviation as a Finding
// without ever showing content.
//
// A finding names a rule, a severity, a line, a record type, a part and a field
// of the catalog: never a byte of the file, so a report carries no personal
// data. The record type is named only if the catalog has layouts for it: four
// digits at the start of a line may be a policy or customer number, so a line of
// a type the catalog lacks (an insurer's own 0800 included) has none. File reads a file, Package checks a package that is already read.
//
// What is checked (levels (a) and (b) of docs/check.md): the framing and
// the packages (everything the reader and package of this library already
// report), the count of the trailer 9999, and the fields of every record that
// has a layout: numbers, dates, signs and value tables. Not checked: the order
// and multiplicity of the records (level (c)), alphanumeric content, the sums of
// the trailer.
//
// Pitfall: most findings are warnings on purpose. A field finding on a record
// whose layout is a guess (Finding.Guessed) is at most a warning, and real
// insurers deviate from the description in habits that are no corruption.
// Whoever fails a delivery on any finding rejects files that every other reader
// accepts.
package check

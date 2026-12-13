// SPDX-License-Identifier: MIT

// Package portfolio groups the records of a GDV file into packages,
// transactions and contracts.
//
// The reader gives records one by one; this package gives them a structure
// without losing one: the records of all packages, in order, are the records
// that went in. What it does not understand becomes an Issue on the package,
// never an error.
//
// It works on the bytes every portfolio record shares (record type, insurer,
// policy number, sequence number, line of business, part number) and needs no
// catalog, so it works on records read without one.
package portfolio

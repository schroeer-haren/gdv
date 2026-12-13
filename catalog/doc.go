// SPDX-License-Identifier: MIT

// Package catalog describes the layouts of GDV records: which fields a part of a
// record type has and where they sit, which value tables belong to them, and which
// layout applies to a record.
//
// # The built-in catalog
//
// Default returns the description of the GDV that ships with the library, ready to
// use: the portfolio releases 2005 to 2023 and the commission statements. It is Go
// source in this package (data_*.go, one file per record type), transferred once from
// the public pages of the GDV and maintained by hand since; every layout links to its
// page (Layout.Source), every release to its index page (Catalog.Sources), and a
// comment names each place where a supplement corrected the description.
//
//	cat, err := catalog.Default()
//
// A program that keeps a catalog of its own reads it with Load (a file that Save wrote,
// at most MaxFileSize unpacked; one made by another version of the library may be
// refused with ErrFormat). New builds a catalog from open data: for a release the
// library does not know yet, an insurer's extension, or a small description in a test.
//
// # Choosing a layout
//
// A record does not say which layout it has: the same record type has several parts,
// lines of business and versions. Catalog.Choose decides from the record type, the
// line of business, the part number, discriminating bytes and the version of the
// header of the file (Catalog.Header). The result, Choice, is Certain (exactly one
// layout), Ambiguous (several fit and none is chosen) or Unknown, with flags that
// name what was assumed on the way (a guessed version, the fallback layout of a line
// of business, a part number that was blank). Wrong fields are worse than none, so
// an uncertain record has no layout rather than a guessed one.
//
// A subline that the description lists without layouts of its own (041 under 040,
// 029 under 020) is Unknown, with the layouts of its main line that fit the record as
// Candidates and Choice.Origin set to OriginMainLine: they are borrowed and never
// Certain.
//
// # Pitfalls
//
// A Layout or Catalog is read-only and safe for concurrent use. A nil *Layout, which
// a record without layout hands out, behaves as a layout without fields. Layout.Field
// finds a field by name and can fail as ErrNoField or ErrAmbiguous (the GDV repeats
// names within a part), Layout.FieldAt by position and can only fail to find.
// Versions are strings like "2.10": compare them with CompareVersions, not as text.
package catalog

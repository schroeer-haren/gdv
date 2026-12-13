// SPDX-License-Identifier: MIT

// Package gdvdesc is the source-neutral description of the official GDV record
// layouts. The parser of the HTML pages produces a
// Description; Build turns it into catalog data. Everything the pages get
// wrong or leave out is decided here, in named supplements that each check
// their evidence in the description and fail loudly when it is gone.
package gdvdesc

import (
	"cmp"
	"slices"
	"strings"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv/catalog"
)

// Description is everything a parser read from one release of the official
// description.
type Description struct {
	// Set says which description this is. The broker statements (3001 to 3999)
	// are a description of their own, with their own supplements.
	Set Set
	// Release is the day the release takes effect, as YYYY-MM-DD; "" if the
	// source does not say. Without it the catalog lists no release, and a blank
	// version slot of a header cannot be inferred.
	Release string
	Sources []catalog.Source
	// PageBase is the address the pages of the source are published under, with the closing slash. Build
	// links every layout of a part with a page to PageBase+Page. "" gives no links.
	PageBase string
	Parts    []Part
	// Appendix holds the value tables of the appendices, which fields reference
	// by number.
	Appendix []AppendixTable
	// Lines is the line-of-business directory (Anlage 1).
	Lines []LineEntry
	// Slots are the version slots of the header record 0001.
	Slots []Slot
}

// Set is the description a Description belongs to: the zero value is the
// portfolio and the other records the library reads; the statements are
// another description, published once (release 2005) and in no release of the
// portfolio.
type Set int

const (
	// Portfolio is the description of the portfolio, collection, claims and the
	// other records of the releases since 2005.
	Portfolio Set = iota
	// Statement is the description of the broker statements 3001 to 3999.
	Statement
)

// IsStatementRecordType is the one rule of which record types are the broker
// statements: 3001 to 3999. Every parser and the merge use it.
func IsStatementRecordType(recordType string) bool { return strings.HasPrefix(recordType, "3") }

// Part is one part of a record type, as the description lists it.
type Part struct {
	RecordType string // "0220"
	// Line is the three-digit line of business, "" if the record type has none.
	Line string
	// Subtype is the digits of a page like 0220.010.13: the values of the subtype
	// field. "" if the part has no subtype.
	Subtype string
	// Number is the part ("Teildatensatz") number, one byte.
	Number string
	// Version is the header version of the record type, "" if the source does
	// not say.
	Version string
	// Title is the name of the page of the part ("Bezeichnung"); some header
	// slots name a record type only by it.
	Title string
	// Page names the page of the source the part comes from; errors name it.
	// "" if the source has no pages.
	Page   string
	Fields []Field
}

// Field is one row of a part, in the order of the description.
type Field struct {
	// Number is the row number of the description; 0 means the ordinal in the
	// part. It names inline value tables.
	Number int
	Name   string
	Kind   catalog.Kind
	// Pos is the stated position (1-based), 0 if the source states none. A
	// stated position must agree with the running sum of the lengths.
	Pos      int
	Len      int
	Decimals int
	// DecimalsUnstated says the pages state no decimal places for this number
	// and no other page states them for the field (supplement S8, group U):
	// Decimals is 0, and the catalog field carries catalog.Field.DecimalsUnstated.
	DecimalsUnstated bool
	// DecimalsDisputed says the remark states two different numbers of
	// decimals (a copied statement in the page of 2013); Decimals is then 0 and
	// only a row of S8 for the field decides.
	DecimalsDisputed bool
	// Remark is the text of the remark column. Supplements look for their
	// evidence in it; it is never copied into the catalog.
	Remark string
	// Placeholder marks a filler row. A placeholder with Len 0 takes the
	// bytes left up to 256.
	Placeholder bool
	// Appendix references the value table of an appendix by number; 0 if none.
	Appendix int
	// Entries is a value table written into the page itself.
	Entries []catalog.Entry
}

// AppendixTable is a value table of an appendix.
type AppendixTable struct {
	Number  int
	Entries []catalog.Entry
}

// LineEntry is a row of the line-of-business directory.
type LineEntry struct {
	Code  string // "080"
	Name  string // the name of the line in the directory
	Group string // the text of the column "Gruppe"
	Page  string // the page of the source; errors name it
}

const (
	// fillerName and fillerRemark are what the filler at the end of a part says.
	// Fields of the same name with another remark are fields (the 9 rows named
	// "Leerstellen" in the middle of a part of release 2023 have an empty remark).
	fillerName   = "Leerstellen"
	fillerRemark = "Leerstellen Freie Stellen für weitere Belegung"
)

// IsFiller is the one rule of which rows of the pages are fillers: the name and the start of the remark say so.
func IsFiller(name, remark string) bool {
	return name == fillerName && strings.HasPrefix(remark, fillerRemark)
}

// InNumberOrder puts the fields of a part in the order of their numbers where
// the source lists them in another (the pages of releases 2005 and 2007
// list the filler of number 33 at 251 before number 32 at 250). It is only
// done where the addresses agree with the numbers: it returns false, with the
// fields sorted, when they do not, which is no mistake of the order but of the
// source.
//
// The items are fields or anything that carries one (of returns it).
func InNumberOrder[T any](items []T, of func(T) Field) bool {
	byNumber := func(a, b T) int { return cmp.Compare(of(a).Number, of(b).Number) }
	if slices.IsSortedFunc(items, byNumber) {
		return true
	}
	slices.SortFunc(items, byNumber)
	for i := 1; i < len(items); i++ {
		if of(items[i]).Pos <= of(items[i-1]).Pos {
			return false
		}
	}
	return true
}

// IsSlot is the one rule of which fields of the header page are version slots,
// a field that is no placeholder and is either a member of a
// group (the marker "- " of the pages) or three bytes long
// (release 2013 has ten plain ones).
func IsSlot(f Field, inGroup bool) bool {
	return !f.Placeholder && (inGroup || f.Len == wire.VersionSlotLen)
}

// Slot is a version slot of the header: the bytes at Pos of part Part of record
// 0001 hold the version of RecordType (and Line, if the slot names one). Name
// is the text of its row, without the marker of a group; a slot that names no
// record type has only that.
type Slot struct {
	Part       string
	Pos        int
	RecordType string
	Line       string
	Name       string
	// Heading is the group heading above the slot rows in the source; some
	// slots name the line only through it.
	Heading string
	Page    string // the page of the source; errors name it
}

// pageLink is the address of the page of the part, "" if the description does not say (no base, no page).
func (d *Description) pageLink(p *Part) string {
	if d.PageBase == "" || p.Page == "" {
		return ""
	}
	return d.PageBase + p.Page
}

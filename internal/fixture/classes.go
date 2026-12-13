// SPDX-License-Identifier: MIT

package fixture

import "github.com/schroeer-haren/gdv/catalog"

// class says which invented value a field gets when its kind and table do not say enough.
type class uint8

const (
	classPerson class = iota + 1
	classStreet
	classPlace
	classPostal
	classBankCode
	classIBAN
	classBirth
)

// classRow places one class: record type, part, first byte, and the kind and length the field has
// there. It holds positions only, no names and no descriptions; a test checks every row against
// the catalog in every version that has the part.
type classRow struct {
	recordType, part string
	pos, length      int
	kind             catalog.Kind
	class            class
}

// classTable is the short list of fields that need more than a kind: the person and address of
// the record type 0100, its bank data, and the date of birth.
var classTable = []classRow{
	{"0100", "1", 44, 30, catalog.Alphanumeric, classPerson},
	{"0100", "1", 157, 6, catalog.Alphanumeric, classPostal},
	{"0100", "1", 163, 25, catalog.Alphanumeric, classPlace},
	{"0100", "1", 188, 30, catalog.Alphanumeric, classStreet},
	{"0100", "1", 226, 8, catalog.Date, classBirth},
	{"0100", "2", 119, 8, catalog.Alphanumeric, classBankCode},
	{"0100", "4", 119, 8, catalog.Alphanumeric, classBankCode},
	{"0100", "4", 209, 34, catalog.Alphanumeric, classIBAN},
	{"0100", "5", 43, 34, catalog.Alphanumeric, classIBAN},
}

// classOf returns the class of a field of a layout, if the table places one there.
func classOf(l *catalog.Layout, f catalog.Field) (class, bool) {
	for _, r := range classTable {
		if r.recordType == l.RecordType() && r.part == l.Part() && r.pos == f.Pos && r.length == f.Len && r.kind == f.Kind {
			return r.class, true
		}
	}
	return 0, false
}

// The bytes every record of a contract shares: insurer, line of business, policy number and
// sequence number. The byte 10 (bundle flag) is left blank everywhere: it changes how files read.
const (
	posInsurer, lenInsurer   = 5, 5
	posBundle                = 10
	posLine, lenLine         = 11, 3
	posPolicy, lenPolicy     = 14, 17
	posSequence, lenSequence = 31, 2
)

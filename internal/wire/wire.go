// SPDX-License-Identifier: MIT

// Package wire holds the geometry and the two small rules of the GDV record that
// the library's own packages share: where the record type, the line of business
// and the part number sit, and which record types have a fallback layout. Public code that a user of the library needs (RecordLen) is
// re-exported by package catalog; everything else stays here, so that the public
// API does not carry what only the reader, the portfolio and the tools use.
package wire

// Layout sizes and field widths of the GDV record, named once.
const (
	// RecordLen is the length of every GDV record in bytes.
	RecordLen = 256

	// RecordTypePos and RecordTypeLen locate the record type, LineOfBusinessPos and
	// LineOfBusinessLen the line of business, in every record.
	RecordTypePos     = 1
	RecordTypeLen     = 4
	LineOfBusinessPos = 11
	LineOfBusinessLen = 3

	// DateLen is the length of a date field: DDMMYYYY.
	DateLen = 8

	// VersionSlotLen is the length of a version slot of the header and of a version
	// field of a record: "2.6" and the like.
	VersionSlotLen = 3
)

// PartNumberByte returns the part number of a record of the header kind: the byte
// at position 256, the last byte of a record over 256 bytes (UTF-8 deliveries are
// longer, because an umlaut takes two bytes), and a blank for a shorter record.
// It is the one rule of where the part number sits.
func PartNumberByte(record []byte) byte {
	if len(record) < RecordLen {
		return ' '
	}
	return record[len(record)-1]
}

// HasFallback reports whether the record type has a layout for lines of
// business without one of their own (0210, 0211, 0220 and 0221). It is the one
// rule for choosing and for reading the descriptions.
func HasFallback(recordType string) bool {
	switch recordType {
	case "0210", "0211", "0220", "0221":
		return true
	}
	return false
}

// SPDX-License-Identifier: MIT

// Package boundary is the one rule of where a GDV package starts and ends, for
// every code that follows packages: the reader, which keeps the header of the
// package, and portfolio. It is not public API; a user reads packages with
// package portfolio.
package boundary

import (
	"strconv"

	"github.com/schroeer-haren/gdv/internal/wire"
)

// Kind says what a record does to the package it is in.
type Kind uint8

const (
	// Inside means the record neither opens nor closes a package. It is
	// the zero value, and the answer for anything that is no record: fewer than
	// four bytes.
	Inside Kind = iota
	// Start means a new package begins with the record: a header record
	// 0001 of part 1 (or of a blank part number), or the first record 3001 of a
	// broker statement.
	Start
	// HeaderPart means the record is a further part of the header: a 0001 of part
	// 2 or 3. After turns it into Start where no header
	// record comes before it.
	HeaderPart
	// End means the package ends with the record: the trailer 9999, or the
	// last record 3999 of a broker statement.
	End
)

var kindNames = [...]string{"Inside", "Start", "HeaderPart", "End"}

// String returns the name of the boundary.
func (b Kind) String() string {
	if int(b) < len(kindNames) {
		return kindNames[b]
	}
	return "Kind(" + strconv.Itoa(int(b)) + ")"
}

// The record types that bound a package.
const (
	HeaderRecordType     = "0001"
	TrailerRecordType    = "9999"
	StatementFirstRecord = "3001"
	StatementLastRecord  = "3999"
)

// Of is the one rule of where a package begins and ends, for every
// code that follows packages (the reader, which keeps the header of the package,
// and the portfolio): a 0001 of part 1 or of a blank part number always starts a
// package, even right after another 0001 or without a 9999 before it; 0001 of
// another part joins the header; 9999 ends the package; 3001 starts and 3999
// ends a broker statement. The part number is the byte at position 256, and a
// record cut short has a blank one. Records over 256 bytes count, because UTF-8
// deliveries are longer: the type decides, and the part number is the last byte.
// A 0001 of any other part number is no header
// record and inside the package. Pitfall: Of alone does not know
// whether a header part has a header before it; After does. A
// header whose part 1 repeats is two packages.
func Of(record []byte) Kind {
	if len(record) < wire.RecordTypeLen {
		return Inside
	}
	switch string(record[:wire.RecordTypeLen]) {
	case HeaderRecordType:
		switch wire.PartNumberByte(record) {
		case '1', ' ':
			return Start
		case '2', '3':
			return HeaderPart
		}
		return Inside
	case StatementFirstRecord:
		return Start
	case TrailerRecordType, StatementLastRecord:
		return End
	}
	return Inside
}

// After is Of with the boundary of the record before:
// a header part joins the header only directly behind header records (the start
// and its parts). Anywhere else, behind data, behind a trailer or at the start of
// a file, it begins a package of its own, because the header it belongs to is
// not there. prev is the result of the last call for the same file, the zero
// value Inside at its start.
func After(prev Kind, record []byte) Kind {
	b := Of(record)
	if b == HeaderPart && prev != Start && prev != HeaderPart {
		return Start
	}
	return b
}

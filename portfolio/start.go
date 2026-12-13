// SPDX-License-Identifier: MIT

package portfolio

import (
	"bytes"
	"strings"

	"github.com/schroeer-haren/gdv/internal/boundary"

	"github.com/schroeer-haren/gdv"
)

// Positions (1-based, as in the description) of what the records of a portfolio
// share. The numbers are read from the bytes, not through a layout: the grouping
// must work for records of unknown layout and without a catalog.
const (
	insurerPos, insurerLen   = 5, 5
	linePos, lineLen         = 11, 3
	policyPos, policyLen     = 14, 17
	sequencePos, sequenceLen = 31, 2
	partPos                  = 256
)

// The record types that frame or structure a file.
const (
	typeContract           = "0200"
	typeTransactionHead    = "0052"
	typeTransactionTrailer = "9952"
	typeHeader             = "0001"
	statementFamily        = "3"
)

// start is what a record says about where it belongs.
type start struct {
	recordType string
	// part is the byte at 256, the part number of most records, the last byte of
	// a record over 256 bytes; ' ' if the record is shorter.
	part byte
	// boundary is what the record does to the package (boundary.After);
	// misplaced is set for a header part that begins a package because no header
	// record comes before it.
	boundary  boundary.Kind
	misplaced bool
	// hasKey is set for records that carry insurer, line of business, policy
	// number and sequence number at bytes 5 to 42 (the "record start").
	hasKey                          bool
	insurer, line, policy, sequence string
}

func (s start) isStatement() bool { return strings.HasPrefix(s.recordType, statementFamily) }

// startOf reads the start of a record, after a record whose boundary was prev. A
// record whose type is not four digits is no portfolio record: it has no key (a
// piece of a cut line, a garbled record).
func startOf(r *gdv.Record, prev boundary.Kind) start {
	raw := r.Raw()
	s := start{recordType: r.RecordType(), part: ' ', boundary: boundary.After(prev, raw)}
	s.misplaced = s.boundary == boundary.Start && boundary.Of(raw) == boundary.HeaderPart
	if len(raw) >= partPos {
		s.part = raw[len(raw)-1] // a record of more than 256 bytes (UTF-8) has it last
	}
	if s.recordType == typeHeader {
		s.insurer = field(raw, insurerPos, insurerLen)
	}
	if !s.keyed(r) {
		return s
	}
	s.hasKey = true
	s.insurer = field(raw, insurerPos, insurerLen)
	s.line = field(raw, linePos, lineLen)
	s.policy = field(raw, policyPos, policyLen)
	s.sequence = field(raw, sequencePos, sequenceLen)
	return s
}

// keyed reports whether the record carries the record start. The header, the
// trailer and the commission statement do not: their bytes 5 to 42 mean something
// else. The MIME records 9950 and 9951 do (the pages of 2002 to 2023), so a
// document stays with its contract.
func (s start) keyed(r *gdv.Record) bool {
	switch {
	case !isDigits(s.recordType), s.boundary != boundary.Inside, s.recordType == typeHeader, s.isStatement():
		return false
	}
	for _, is := range r.Issues() {
		if is.Kind == gdv.LineCut {
			return false
		}
	}
	return true
}

func isDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != ""
}

// field returns the bytes from pos (1-based) for length bytes without
// surrounding blanks (spaces only), read as ISO-8859-1. A record that ends
// earlier reads as padded with blanks.
func field(raw []byte, pos, length int) string {
	from := min(pos-1, len(raw))
	return latin1(bytes.Trim(raw[from:min(from+length, len(raw))], " "))
}

// latin1 converts bytes read as ISO-8859-1 to a Go string: each byte is the rune
// of the same number.
func latin1(b []byte) string {
	runes := make([]rune, len(b))
	for i, c := range b {
		runes[i] = rune(c)
	}
	return string(runes)
}

// SPDX-License-Identifier: MIT

package gdv

import (
	"slices"
	"strconv"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv/catalog"
)

// IssueKind says what is remarkable about a record. An issue is not an error:
// the record stays readable.
type IssueKind uint8

const (
	// RecordTooShort means the record has fewer than 256 bytes. Missing bytes
	// read as blanks.
	RecordTooShort IssueKind = iota + 1
	// RecordTooLong means the record has more than 256 bytes. It has no layout,
	// because after the first multi-byte character every position is wrong.
	RecordTooLong
	// SuspectCharacters means the record holds control characters (C0, DEL, C1) or
	// bytes the character set does not assign (U+FFFD) in the set it is read with:
	// a sign that the file is in another one (a CP850 file read as ISO-8859-1 shows
	// its umlauts as C1 controls) or damaged. The library only reports it and never
	// guesses. Pitfall: CP850 and CP437 give a letter to every byte from 0x80 on, so
	// an ISO-8859-1 file read as CP850 is never flagged; the report is a hint, not a
	// proof. Line breaks inside 9950 and 9951 are not reported.
	SuspectCharacters
	// LineCut means the record is the continuation of a line over 4 KiB that was
	// cut: it does not start at a record boundary and has no layout. The first piece
	// reports RecordTooLong, every later one LineCut (and its length, if it is not 256).
	LineCut
	// LayoutAmbiguous means several layouts fit and none was chosen: see
	// Record.Candidates and Record.As.
	LayoutAmbiguous
	// NumberEmpty means the part number is empty and the first part was assumed
	// (Choice.NoNumber).
	NumberEmpty
	// DiscriminatorMismatch means the only layout that fits has a weak
	// discriminator, such as a repetition of the part number, with another value
	// (Choice.WeakMismatch). The layout was chosen anyway.
	DiscriminatorMismatch
	// FallbackUsed means the record's line of business has no layout of its own
	// and the fallback layouts were considered (Choice.Origin is OriginFallback).
	FallbackUsed
	// RecordUnknown means the catalog knows the record type but no layout fits the
	// record, for example an unknown part number. A record type the catalog does
	// not know at all is reported by nothing: that is normal for a partial catalog.
	RecordUnknown
	// VersionUnknown is reported on a header record 0001 whose slots name a version
	// that the catalog does not describe for the record type and line, or hold
	// bytes that are no version (Choice.VersionUnknown). It says it once for the
	// package: the records after it are read with the layouts of the newest
	// version below the one named, or of the newest, and are not reported.
	VersionUnknown
	// RecordTypeInvalid means the first four bytes of the record are not four
	// digits: the record has no type, whatever the catalog knows. It is the sign of
	// a file in another form (EBCDIC, a compressed or text file), of a damaged
	// line, of a blank line or of a record cut off before its type. It does not
	// depend on the catalog or on WithEncoding, since the digits are the same bytes
	// in every set; a piece of a cut line (LineCut) is not checked, because it
	// does not start at a record boundary. One issue per record: a file of 10,000
	// EBCDIC records has 10,000 of them. The issue names no record type, which is
	// foreign bytes.
	RecordTypeInvalid
)

// String returns the name of the kind.
func (k IssueKind) String() string {
	switch k {
	case RecordTooShort:
		return "RecordTooShort"
	case RecordTooLong:
		return "RecordTooLong"
	case SuspectCharacters:
		return "SuspectCharacters"
	case LineCut:
		return "LineCut"
	case LayoutAmbiguous:
		return "LayoutAmbiguous"
	case NumberEmpty:
		return "NumberEmpty"
	case DiscriminatorMismatch:
		return "DiscriminatorMismatch"
	case FallbackUsed:
		return "FallbackUsed"
	case RecordUnknown:
		return "RecordUnknown"
	case VersionUnknown:
		return "VersionUnknown"
	case RecordTypeInvalid:
		return "RecordTypeInvalid"
	}
	return "IssueKind(" + strconv.Itoa(int(k)) + ")"
}

// Issue is one remark on a record: where it is, never what it contains, because
// the content is personal data.
type Issue struct {
	Kind IssueKind
	// Line is the line number of the record.
	Line int
	// RecordType is set if a layout knows it, or if the catalog knows the type of
	// a record that has no layout; the bytes of an unknown record may be anything.
	// It is never set for a record over 256 bytes or a piece of a cut line, which
	// do not start at a record boundary. Part is set only from a layout.
	RecordType, Part string
	// Field is the name or position of the field the issue is about, or "".
	Field string
}

// isSuspect reports whether the byte is no part of a text in the record's character
// set. Line breaks inside the mail text of 9950 and 9951 are content.
func (d *recordData) isSuspect(c byte) bool {
	if (c == '\r' || c == '\n') && isMime(d.payload) {
		return false
	}
	return isSuspect(d.decode(c))
}

// Issues returns what is remarkable about the record's bytes: length and
// characters. It looks at the framing, never at the content of fields.
func (r *Record) Issues() []Issue {
	d := r.data()
	var out []Issue
	add := func(k IssueKind) {
		is := Issue{Kind: k, Line: d.line}
		if d.layout != nil {
			is.RecordType, is.Part = d.layout.RecordType(), d.layout.Part()
		} else if d.choice.KnownType {
			is.RecordType = string(d.span(0, wire.RecordTypeLen))
		}
		out = append(out, is)
	}
	switch {
	case len(d.payload) < catalog.RecordLen:
		add(RecordTooShort)
	case len(d.payload) > catalog.RecordLen:
		add(RecordTooLong)
	}
	if d.cut {
		add(LineCut)
	}
	if slices.ContainsFunc(d.payload, func(c byte) bool { return d.isSuspect(c) }) {
		add(SuspectCharacters)
	}
	if !d.cut && !d.hasType() {
		add(RecordTypeInvalid)
	}
	d.choiceIssues(add)
	return out
}

// hasType reports whether the record starts at a record boundary with four digits as
// its type (blank-padded like RecordType). The digits are the same bytes in every
// character set the reader knows, so no decoding is needed. A remainder of a cut line has
// none: it is no record start, and reports LineCut instead of RecordTypeInvalid. An empty
// record (a file of a line ending, of 0x1A or of a byte order mark only) has none either.
func (d *recordData) hasType() bool {
	return !d.cut && isDigits(d.span(0, wire.RecordTypeLen))
}

// choiceIssues reports what the layout choice assumed or could not decide. A
// record over 256 bytes and a piece of a cut line were not offered to the choice,
// and KnownType is not set for them.
func (d *recordData) choiceIssues(add func(IssueKind)) {
	c := d.choice
	switch {
	case c.Kind == catalog.Ambiguous:
		add(LayoutAmbiguous)
	case c.Kind == catalog.Unknown && d.choice.KnownType:
		add(RecordUnknown)
	}
	if c.NoNumber {
		add(NumberEmpty)
	}
	if c.WeakMismatch {
		add(DiscriminatorMismatch)
	}
	if c.Origin == catalog.OriginFallback {
		add(FallbackUsed)
	}
	if c.VersionUnknown {
		add(VersionUnknown)
	}
}

// SPDX-License-Identifier: MIT

package gdv

import (
	"errors"
	"fmt"

	"github.com/schroeer-haren/gdv/catalog"
)

var (
	// ErrNoLayout means the record has no layout, so no field can be read (or, for a
	// RecordBuilder without layout, set).
	ErrNoLayout = errors.New("gdv: record has no layout")
	// ErrNoField means the layout has no such field. For a call with a literal
	// name or position this is a programming error.
	ErrNoField = catalog.ErrNoField
	// ErrAmbiguous means several fields of the layout have the name; use FieldAt.
	ErrAmbiguous = catalog.ErrAmbiguous
	// ErrValue means the bytes of a field cannot be read as its kind.
	ErrValue = errors.New("gdv: value cannot be read")
	// ErrEncoding means the character set is unknown: not one of the Encoding
	// constants. Reading treats it as Latin1; writing refuses it.
	ErrEncoding = errors.New("gdv: unknown character set")
	// ErrEncodingMismatch means FileWriter was given a record that its builder
	// made in another character set than the file's: a file never mixes sets.
	ErrEncodingMismatch = errors.New("gdv: record built in another character set than the file")
	// ErrDecimalsUnstated means the description does not state the decimal places
	// of the number (catalog.Field.DecimalsUnstated), so no scale can be applied;
	// Value.Raw gives the digits.
	ErrDecimalsUnstated = errors.New("gdv: decimal places of the field are not stated")
	// ErrTooLarge means a number has more digits than Decimal can hold, or a
	// value does not fit into its field (RecordBuilder).
	ErrTooLarge = errors.New("gdv: value too large")
	// ErrNoHeader means the records given to FileWriter.Begin are no header: a
	// package begins with the records 0001 of a portfolio or one 3001.
	ErrNoHeader = errors.New("gdv: records are no package header")
	// ErrUnknownRelease means NewHeader cannot make the header of the release: the
	// catalog does not know the release, the release has no version of the header
	// record 0001, or the catalog has no layout or slot for it.
	ErrUnknownRelease = errors.New("gdv: catalog cannot make a header for the release")
	// ErrOrder means a FileWriter was used out of order: Write before Begin, Begin
	// twice, End without Begin, a header or trailer record through Write, the wrong
	// trailer for the package.
	ErrOrder = errors.New("gdv: file writer used out of order")
	// ErrInvalidOption means an option or argument cannot be used: an unknown
	// LineEnding, a nil destination or a nil catalog of FileWriter (and so its
	// zero value), a nil destination of Writer, a nil source of Reader (and so
	// their zero values). Nothing is written or read then; the error comes at the
	// first call.
	ErrInvalidOption = errors.New("gdv: invalid option or argument")
	// ErrLayoutAmbiguous means several layouts fit the record, so it would read back
	// without a layout. FileWriter returns it, together with ErrLayoutMismatch, for a
	// record that is one of two parts the reader cannot tell apart.
	ErrLayoutAmbiguous = errors.New("gdv: several layouts fit the record")
	// ErrLayoutMismatch means a layout does not describe the record: it is nil or
	// not one of the layouts the catalog considers for the record's type and line
	// of business. FileWriter returns it for a record that reads back with another
	// layout than its builder's.
	ErrLayoutMismatch = errors.New("gdv: layout does not fit the record")
)

// FieldError tells where a call failed: line, record type and field, never the
// content, because it is personal data. Unwrap gives one of the Err values above.
type FieldError struct {
	Err error
	// Line is the line number of the record; 0 for a record a builder makes.
	Line int
	// RecordType is set only if a layout knows the record type; bytes of a record
	// without layout may be anything.
	RecordType string
	// Part is the part number of the layout, set by RecordBuilder (a reader's
	// errors leave it empty).
	Part string
	// Field is the name or the position of the field as it was asked for, or "".
	Field string
}

// Error implements error.
func (e *FieldError) Error() string {
	s := fmt.Sprintf("%v", e.Err)
	if e.Line > 0 { // a builder's record has no line
		s += fmt.Sprintf(": line %d", e.Line)
	}
	if e.RecordType != "" {
		s += ", record type " + e.RecordType
	}
	if e.Part != "" {
		s += ", part " + e.Part
	}
	if e.Field != "" {
		s += ", field " + e.Field
	}
	return s
}

// Unwrap returns the underlying Err value.
func (e *FieldError) Unwrap() error { return e.Err }

// SPDX-License-Identifier: MIT

package gdv

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/schroeer-haren/gdv/catalog"
)

// Value is the content of one field. It points into its record; the record's
// bytes never change.
type Value struct {
	rec   *recordData
	field catalog.Field
}

// bytes returns the field's bytes inside the record; the record never changes them.
func (v Value) bytes() []byte {
	if v.rec == nil {
		return nil
	}
	return v.rec.span(v.field.Pos-1, v.field.End())
}

// Raw returns a copy of the field's bytes.
func (v Value) Raw() []byte { return bytes.Clone(v.bytes()) }

// Text returns the bytes as text, with control characters (C0, DEL and C1) and
// bytes the character set does not assign (U+FFFD) replaced by blanks, and blanks
// at both ends removed. Raw keeps every byte. The character set is ISO-8859-1
// unless the Reader was given WithEncoding; it is never guessed, so a file in CP850
// reads umlauts as control characters (blanks) or wrong letters without being
// told. Zeros in a text field are text, not "no value".
func (v Value) Text() string {
	var b strings.Builder
	for _, c := range v.bytes() {
		r := v.rec.decode(c)
		if isSuspect(r) {
			r = ' '
		}
		b.WriteRune(r)
	}
	return strings.Trim(b.String(), " ")
}

// IsEmpty reports whether the field is empty: only blanks, and for numbers and
// dates also only zeros.
func (v Value) IsEmpty() bool {
	empty := " "
	if v.field.Kind != catalog.Alphanumeric {
		empty = " 0"
	}
	return len(bytes.Trim(v.bytes(), empty)) == 0
}

// fieldLabel names a field by its name, or by its position if it has none.
func fieldLabel(f catalog.Field) string {
	if f.Name == "" {
		return positionLabel(f.Pos)
	}
	return f.Name
}

func positionLabel(pos int) string { return "position " + strconv.Itoa(pos) }

// fail returns an error for this value that names where it is, not what it holds.
func (v Value) fail(err error) error {
	if v.rec == nil {
		return &FieldError{Err: err}
	}
	return &FieldError{Err: err, Line: v.rec.line, RecordType: v.rec.layout.RecordType(), Field: fieldLabel(v.field)}
}

// SPDX-License-Identifier: MIT

package gdv

import (
	"bytes"

	"github.com/schroeer-haren/gdv/internal/wire"

	"golang.org/x/text/encoding/charmap"

	"github.com/schroeer-haren/gdv/catalog"
)

// Record is one record of a GDV file. It holds the bytes as they were read.
//
// The bytes live behind a pointer on purpose: fmt reads unexported struct fields by
// reflection and cannot call the redacting methods on them, so a Record or Value
// stored in such a field would print its content. Tools that read everything by
// reflection (spew, go-cmp) still see the bytes behind the pointer.
//
// Receivers: the methods that read the record have pointer receivers, as the
// reader hands out *Record; the redacting methods (Format, LogValue, MarshalText)
// have value receivers, so that a Record printed or logged by value, through a
// pointer or inside another value hides its content in every case.
type Record struct {
	d *recordData
}

type recordData struct {
	payload []byte
	line    int
	// layout is the layout the record is read with: the chosen one, or the one
	// given to As.
	layout  *catalog.Layout
	choice  catalog.Choice
	charmap *charmap.Charmap // nil: ISO-8859-1
	framing
}

// Raw returns a copy of the record's bytes.
func (r *Record) Raw() []byte { return bytes.Clone(r.data().payload) }

// Line returns the 1-based line number the record was read from.
func (r *Record) Line() int { return r.data().line }

// HasRecordType reports whether the record has a type: it starts at a record
// boundary (it is no remainder of a cut line) and its first four bytes, padded with
// blanks, are four digits. It is the one rule behind the issue RecordTypeInvalid and
// behind the types that reports name: a record without a type is foreign bytes or
// content, and no report quotes it.
func (r *Record) HasRecordType() bool { return r.data().hasType() }

// RecordType returns the first four bytes of the record, padded with blanks if it
// is shorter. Pitfall: they are the raw bytes, whatever they are (EBCDIC, text):
// the record type is four digits only if Issues has no RecordTypeInvalid, so do not
// put the result into a message before checking. The issues and the portfolio's
// issues never carry it for a record that has no type.
func (r *Record) RecordType() string {
	if r.d == nil {
		return ""
	}
	return string(r.d.span(0, wire.RecordTypeLen))
}

// span returns the bytes from..to (0-based, to exclusive) of the record read as if
// it were padded with blanks to the end of the field. Inside the payload it is
// the payload itself: do not change it.
func (d *recordData) span(from, to int) []byte {
	end := min(to, len(d.payload))
	b := d.payload[min(from, end):end]
	if len(b) == to-from {
		return b
	}
	padded := bytes.Repeat([]byte{' '}, to-from)
	copy(padded, b)
	return padded
}

// data returns the record's data; the zero Record has an empty one.
func (r *Record) data() *recordData {
	if r.d == nil {
		return &recordData{}
	}
	return r.d
}

// Part returns the part number from the layout, or "" if the record has none.
func (r *Record) Part() string {
	if r.data().layout == nil {
		return ""
	}
	return r.d.layout.Part()
}

// Layout returns the layout the record is read with: the one the catalog chose
// (Choice().Layout), the one given to As, or nil if there is none. A nil layout
// is safe to use: it has no fields, so a loop over r.Layout().Fields() simply does
// not run.
func (r *Record) Layout() *catalog.Layout { return r.data().layout }

// FieldAt returns the field that starts at pos (1-based). It is the recommended
// call for lasting code: names change between releases, positions do not. It
// returns an error, where catalog.Layout.FieldAt returns a bool, because a record
// can fail for more reasons than a layout (no layout, no such field), and the
// error says which and where.
func (r *Record) FieldAt(pos int) (Value, error) {
	return r.lookup(positionLabel(pos), func(l *catalog.Layout) (catalog.Field, error) {
		if f, ok := l.FieldAt(pos); ok {
			return f, nil
		}
		return catalog.Field{}, ErrNoField
	})
}

// Field returns the field with the given name, for tools and display.
func (r *Record) Field(name string) (Value, error) {
	return r.lookup(name, func(l *catalog.Layout) (catalog.Field, error) { return l.Field(name) })
}

func (r *Record) lookup(asked string, find func(*catalog.Layout) (catalog.Field, error)) (Value, error) {
	if r.data().layout == nil {
		return Value{}, &FieldError{Err: ErrNoLayout, Line: r.data().line}
	}
	f, err := find(r.d.layout)
	if err != nil {
		return Value{}, &FieldError{Err: err, Line: r.d.line, RecordType: r.d.layout.RecordType(), Field: asked}
	}
	return Value{rec: r.d, field: f}, nil
}

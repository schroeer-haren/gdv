// SPDX-License-Identifier: MIT

package gdv

import (
	"errors"
	"fmt"
	"io"
	"slices"
)

// errNilRecord is returned by Write for a nil record.
var errNilRecord = errors.New("gdv: cannot write a nil record")

// Writer writes records exactly as they were read: the same bytes, with the line
// ending the record had. It belongs to one goroutine and does not buffer; wrap
// the destination in a bufio.Writer for speed.
type Writer struct {
	w io.Writer
}

// NewWriter returns a writer that writes to w. A nil w (and the zero Writer) writes
// nothing: Write returns ErrInvalidOption.
func NewWriter(w io.Writer) *Writer { return &Writer{w: w} }

// Write writes the record, then its original line ending. The record of a file
// that had no final line ending is written without one, so a file read and
// written again has the same bytes, byte order mark included. A write error says which line it was.
func (w *Writer) Write(r *Record) error {
	if r == nil {
		return errNilRecord
	}
	if w.w == nil { // the zero Writer, or one made with a nil destination
		return fmt.Errorf("gdv: no destination to write to: %w", ErrInvalidOption)
	}
	d := r.data()
	line := slices.Concat(d.bom, d.payload, d.ending)
	if _, err := w.w.Write(line); err != nil {
		return fmt.Errorf("gdv: line %d: %w", d.line, err)
	}
	return nil
}

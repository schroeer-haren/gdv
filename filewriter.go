// SPDX-License-Identifier: MIT

package gdv

import (
	"fmt"
	"io"
	"strconv"

	"github.com/schroeer-haren/gdv/internal/boundary"

	"github.com/schroeer-haren/gdv/catalog"
)

// LineEnding is what FileWriter puts behind every record.
type LineEnding uint8

const (
	// CRLF is a carriage return and a line feed, the usual ending of GDV files.
	// It is the zero value.
	CRLF LineEnding = iota
	// LF is a line feed.
	LF
	// NoLineEnding writes the records one behind the other, 256 bytes each: block
	// mode.
	NoLineEnding
)

var lineEndingNames = [...]string{CRLF: "CRLF", LF: "LF", NoLineEnding: "NoLineEnding"}

// String returns the name of the line ending.
func (e LineEnding) String() string {
	if int(e) < len(lineEndingNames) {
		return lineEndingNames[e]
	}
	return "LineEnding(" + strconv.Itoa(int(e)) + ")"
}

// bytes returns the bytes of the line ending.
func (e LineEnding) bytes() []byte {
	switch e {
	case LF:
		return []byte("\n")
	case CRLF:
		return []byte("\r\n")
	case NoLineEnding:
	}
	return nil
}

// valid reports whether the line ending is one of the constants.
func (e LineEnding) valid() bool { return e <= NoLineEnding }

// FileWriter writes the records of RecordBuilders as a GDV file, one package after
// the other: Begin with the header, Write for every record, End with the trailer.
// It belongs to one goroutine and does not buffer; wrap the destination in a
// bufio.Writer for speed.
//
// Every record is read back before it is written: the catalog chooses a layout for
// its bytes with the header written so far, exactly as a Reader will, and the
// record is refused with ErrLayoutMismatch unless that is Certain and exactly the
// layout of the builder, without WeakMismatch. This catches a layout of another
// version than the header names, a line of business the group does not take or
// another layout that fits too, without a rule of its own for each. A record that
// reads back Ambiguous (two layouts fit, as two accident parts whose person number
// starts with "3") is refused too, also matching ErrLayoutAmbiguous: the file would read
// back without a layout. VersionGuessed and an Origin of OriginFallback are accepted: real files
// leave header slots blank. A refused record writes nothing and the writer stays
// usable; an I/O error is kept and returned by every later call, as bufio.Writer
// does, so a file is never written with a hole.
//
// Pitfalls: the read-back checks the layout, not the data: value tables, the
// totals of the trailer (which the caller sets: the description's prose says which
// records a count includes) and the order of record types are not checked. A file
// can hold several packages: Begin again after End. A file without End (a missing
// trailer) is the caller's to make. The zero value is not usable: its calls return
// ErrInvalidOption.
type FileWriter struct {
	out       io.Writer
	cat       *catalog.Catalog
	ending    []byte
	encoding  Encoding // the character set of the file: its records are built in it
	setup     error    // set if the options are unusable
	open      bool     // a package is begun
	statement bool     // the package is a broker statement (3001 to 3999)
	header    catalog.Header
	err       error // the first I/O error
}

// NewFileWriter returns a writer for the file w that reads records back with the
// built-in description (WithCatalog names another). Both options apply (see Option). WithLineEnding says how lines end
// (CRLF by default; an unknown value is ErrInvalidOption at the first call, never
// CRLF silently, and so are a nil destination and a nil catalog). WithEncoding names the
// character set of the file (Latin1 by default): the text of the records is
// encoded by their builders, which must have been made with the same option, or
// the record is refused with ErrEncodingMismatch, so that a file never mixes character
// sets; an unknown character set is ErrEncoding at the first call.
func NewFileWriter(w io.Writer, opt ...Option) *FileWriter {
	o := newOptions(opt)
	c, err := o.catalog()
	fw := &FileWriter{out: w, cat: c, ending: o.ending.bytes(), encoding: o.encoding}
	switch {
	case err != nil:
		fw.setup = err
	case !o.encoding.valid():
		fw.setup = ErrEncoding
	case !o.ending.valid() || w == nil || c == nil:
		fw.setup = ErrInvalidOption
	}
	return fw
}

// Begin starts a package with its header: the records 0001 of a portfolio (see
// NewHeader) or the one record 3001 of a broker statement. A header record is read
// back as the Reader does, each with the header records before it; the package
// then reads with the header the records name (none for a statement). Nothing is
// written if a record is refused. ErrNoHeader is returned for records that are no
// header; ErrOrder if a package is already begun.
func (w *FileWriter) Begin(header []*RecordBuilder) error {
	if err := w.usable(); err != nil {
		return err
	}
	if w.open {
		return ErrOrder
	}
	statement, err := headerKind(header)
	if err != nil {
		return err
	}
	var raw [][]byte
	h := catalog.Header{}
	for _, b := range header {
		if err := w.readBack(b, h); err != nil {
			return err
		}
		if !statement {
			raw = append(raw, b.Bytes())
			h = w.cat.Header(raw)
		}
	}
	for _, b := range header {
		if err := w.emit(b); err != nil {
			return err
		}
	}
	w.open, w.statement, w.header = true, statement, h
	return nil
}

// headerKind returns whether the records are the start of a statement, and ErrNoHeader if they are no header.
func headerKind(header []*RecordBuilder) (statement bool, _ error) {
	for _, b := range header {
		if b == nil || b.d == nil {
			return false, ErrNoHeader
		}
	}
	switch {
	case len(header) == 1 && header[0].d.layout.RecordType() == boundary.StatementFirstRecord:
		return true, nil
	case len(header) == 0:
		return false, ErrNoHeader
	}
	for _, b := range header {
		if b.d.layout.RecordType() != boundary.HeaderRecordType {
			return false, ErrNoHeader
		}
	}
	return false, nil
}

// Write writes a record of the package. The header and the trailer have their own
// calls: a record that begins or ends a package (0001, 3001, 9999, 3999) is
// ErrOrder, so that a package is never opened or closed by accident.
func (w *FileWriter) Write(b *RecordBuilder) error {
	if err := w.usable(); err != nil {
		return err
	}
	if !w.open {
		return ErrOrder
	}
	if b == nil || b.d == nil {
		return &FieldError{Err: ErrNoLayout}
	}
	if boundary.Of(b.d.record[:]) != boundary.Inside {
		return ErrOrder
	}
	if err := w.readBack(b, w.header); err != nil {
		return err
	}
	return w.emit(b)
}

// End writes the trailer, 9999 after the header of a portfolio and 3999 after a
// broker statement, and ends the package; Begin may start the next one. The caller
// sets the totals in the trailer.
func (w *FileWriter) End(trailer *RecordBuilder) error {
	if err := w.usable(); err != nil {
		return err
	}
	if !w.open {
		return ErrOrder
	}
	if trailer == nil || trailer.d == nil {
		return &FieldError{Err: ErrNoLayout}
	}
	want := boundary.TrailerRecordType
	if w.statement {
		want = boundary.StatementLastRecord
	}
	if trailer.d.layout.RecordType() != want {
		return ErrOrder
	}
	if err := w.readBack(trailer, w.header); err != nil {
		return err
	}
	if err := w.emit(trailer); err != nil {
		return err
	}
	w.open, w.statement, w.header = false, false, catalog.Header{}
	return nil
}

// usable returns the error that stops every call: the writer is not set up, or an I/O error happened.
func (w *FileWriter) usable() error {
	switch {
	case w.err != nil:
		return w.err
	case w.setup != nil:
		return w.setup
	case w.out == nil || w.cat == nil:
		return ErrInvalidOption // the zero value
	}
	return nil
}

// readBack asks the catalog which layout the bytes of the record have and refuses
// the record unless it is the one of the builder.
func (w *FileWriter) readBack(b *RecordBuilder, h catalog.Header) error {
	d := b.d
	if d.encoding != w.encoding {
		return d.failRecord(ErrEncodingMismatch)
	}
	choice := w.cat.Choose(h, d.record[:])
	switch {
	case choice.Kind == catalog.Ambiguous:
		return d.failRecord(fmt.Errorf("%w: %w", ErrLayoutMismatch, ErrLayoutAmbiguous))
	case choice.Kind != catalog.Certain || choice.Layout != d.layout || choice.WeakMismatch:
		return d.failRecord(ErrLayoutMismatch)
	}
	return nil
}

// emit writes the record and its line ending, and keeps the first error.
func (w *FileWriter) emit(b *RecordBuilder) error {
	line := append(b.Bytes(), w.ending...)
	if _, err := w.out.Write(line); err != nil {
		w.err = fmt.Errorf("gdv: writing a record: %w", err)
		return w.err
	}
	return nil
}

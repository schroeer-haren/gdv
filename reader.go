// SPDX-License-Identifier: MIT

package gdv

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"iter"
	"slices"

	"github.com/schroeer-haren/gdv/internal/boundary"
	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv/catalog"
)

const (
	// maxLine is the longest payload of one record. A longer line is cut into
	// records of this length, so memory does not depend on the file.
	maxLine = 4096
	// windowLen is what the reader looks at to find the end of a line: the payload
	// of maxLine bytes and a CRLF.
	windowLen = maxLine + 2
)

// Reader reads records from a GDV file. It belongs to one goroutine.
//
// Every byte of the input ends up in a record, so a Writer gives the file back.
// What the reader decides, and what surprises:
//
//   - Framing is guessed from the first 4 KiB, after a byte order mark. No LF
//     there: block mode, records of 256 bytes without line endings. An LF at the
//     last or last but one byte of a 256-byte stretch: line mode. Any other LF:
//     block mode only if every 256th byte starts a record type of four digits (so
//     a line break inside a MIME record does not turn a block file into lines),
//     otherwise line mode. A lone CR is no line ending: a file with CR only is read
//     as blocks and its records are cut at the wrong places. A short file with one
//     record over 256 bytes and one line ending is cut into blocks. Lines of
//     other lengths made of nothing but digits look like blocks.
//   - A line over 4 KiB is cut into records of 4096 bytes. The first reports
//     RecordTooLong, each later one LineCut; none of them has a layout. They share
//     the line number.
//   - Line endings and 0x1A that close the file (up to 1 KiB) are the ending of the
//     last record, not records; a last record of exactly 256 bytes keeps its last
//     byte even if it is CR or 0x1A.
//   - Lines of 9950 and 9951 that are shorter than 256 bytes are joined with the
//     lines that follow if together they have exactly 256 bytes and end in eight
//     digits and a digit (sequence and part number). That is our reading of the
//     description of the record type (ds9951.htm on gdv-online.de/vuvm), not proven
//     against real files.
//   - A byte order mark is skipped for the content, kept for writing; a file of only
//     the mark has one record without payload.
//   - Shorter records read as if padded with blanks, longer ones have no layout.
//   - An I/O error ends the sequence after the records that were complete. It is
//     kept: the sequence stays ended on later calls of Records even if the
//     underlying reader recovers, so a file is never read with a hole in it.
type Reader struct {
	br      *bufio.Reader
	cat     *catalog.Catalog
	line    int   // line of the next record, so a second Records call goes on counting
	err     error // the I/O error that ended the sequence
	setup   error // the options cannot be used: Records reports it once and gives nothing
	cutLine bool  // the last record was a piece of a line that goes on
	ioErr   error // the first I/O error of the underlying reader

	started bool
	block   bool   // block mode: records of 256 bytes without line endings
	bom     []byte // the byte order mark, until the first record takes it
	opts    readerOptions

	// The header of the current package, for the choice of versions: its 0001
	// records and what the catalog made of them. See track.
	headerRecords [][]byte
	boundary      boundary.Kind // of the last record, for boundary.After
	header        catalog.Header
}

// byteOrderMark is the UTF-8 mark some programs put in front of a file.
const byteOrderMark = "\xef\xbb\xbf"

// blockProbe is how far into the file the reader looks for a line ending to
// decide between line mode and block mode.
const blockProbe = 4096

// NewReader returns a reader for the file r. The records have the layouts of the
// built-in description of the GDV (catalog.Default); WithCatalog names another, and the
// zero catalog, new(catalog.Catalog), gives records without layout (a nil one is
// ErrInvalidOption). The framing is decided on the first call of Records by looking at the
// first 4 KiB, so a reader on a slow stream waits for them; see Reader for the rules
// and their pitfalls. Of the options only WithEncoding applies: the character set
// of Value.Text and of the SuspectCharacters check, never detected. A nil r (and the
// zero Reader) gives no records, only one error that is ErrInvalidOption.
func NewReader(r io.Reader, opt ...Option) *Reader {
	rd := &Reader{line: 1}
	if r != nil { // without a source Records reports ErrInvalidOption, as for the zero Reader
		rd.br = bufio.NewReaderSize(r, 2*windowLen)
	}
	for _, o := range opt {
		o(&rd.opts)
	}
	if rd.opts.endingSet {
		rd.setup = ErrInvalidOption
		return rd
	}
	rd.cat, rd.setup = rd.opts.catalog() // an error: a nil catalog, or a built-in description that cannot be made, which a test excludes
	return rd
}

// Catalog returns the description the reader uses: the built-in one, or the one of
// WithCatalog. A nil catalog and the zero Reader give ErrInvalidOption; a nil source
// does not matter, since the description does not depend on the source. Package check asks it, so that it checks against the description the records were read with.
func (r *Reader) Catalog() (*catalog.Catalog, error) {
	if r.setup != nil {
		return nil, r.setup
	}
	if r.cat == nil {
		return nil, ErrInvalidOption
	}
	return r.cat, nil
}

// Records returns the records in file order. Only an I/O error ends the sequence
// with an error; a record of the wrong length is read and reports it as an issue.
func (r *Reader) Records() iter.Seq2[*Record, error] {
	return func(yield func(*Record, error) bool) {
		if r.br == nil { // the zero Reader, or one made without a source
			yield(nil, fmt.Errorf("gdv: nothing to read from: %w", ErrInvalidOption))
			return
		}
		if r.setup != nil {
			yield(nil, fmt.Errorf("gdv: %w", r.setup))
			return
		}
		for r.err == nil {
			d, err := r.next()
			if errors.Is(err, io.EOF) {
				return
			}
			if err != nil {
				r.err = err
				yield(nil, fmt.Errorf("gdv: line %d: %w", r.line, err))
				return
			}
			if !yield(&Record{d: d}, nil) {
				return
			}
		}
	}
}

// peek returns up to n bytes without consuming them. If there are fewer, the error
// is io.EOF when the file ends, otherwise the I/O error. bufio reports an error only
// once, so the reader keeps the first one and gives it again for every short window:
// no I/O error is taken for the end of the file.
func (r *Reader) peek(n int) ([]byte, error) {
	b, err := r.br.Peek(n) // n never exceeds the buffer, so there is no bufio.ErrBufferFull
	if err != nil && !errors.Is(err, io.EOF) && r.ioErr == nil {
		r.ioErr = err
	}
	if errors.Is(err, io.EOF) && r.ioErr != nil { // the error was reported once and then replaced by EOF
		err = r.ioErr
	}
	return b, err
}

// next reads the record at the current position, or returns io.EOF.
func (r *Reader) next() (*recordData, error) {
	if !r.started {
		r.start()
	}
	w, err := r.peek(r.windowLen())
	n, m, err := r.split(w, err)
	if err != nil {
		return r.bomRecord(err)
	}
	data, ending := bytes.Clone(w[:n]), bytes.Clone(w[n:n+m])
	_, _ = r.br.Discard(len(data) + len(ending))
	line := r.line
	r.line += r.linesIn(w[:len(data)+len(ending)])
	data, ending = r.takeEndOfFile(data, ending)
	// len(w) > n: the line goes on. A final line of exactly maxLine bytes is not cut.
	goesOn := !r.block && len(ending) == 0 && n == maxLine && len(w) > n
	atBoundary := !r.cutLine && !goesOn // a piece of a cut line is not at a record boundary
	b, header := r.boundaryOf(data, atBoundary)
	d := r.newRecord(data, line, header)
	d.ending = ending
	switch {
	case r.cutLine:
		d.cut = true // not at a record boundary
		d.apply(catalog.Choice{})
	case atBoundary: // the first piece of a cut line is too long to be a record
		r.track(b, data)
	}
	r.cutLine = goesOn
	d.bom, r.bom = r.bom, nil
	d.charmap = r.opts.charmap
	return d, nil
}

// maxHeaderRecords is how many header records 0001 the reader keeps for the
// header of a package: a header has three parts, and a file that repeats them
// without end must not grow the memory. The first of each part counts.
const maxHeaderRecords = 16

// boundaryOf says what the record does to the package (boundary.After) and
// which header applies to it. A record that starts a package is read without the
// header of the package before: it names its own version, and the header of the
// one before may belong to another release (the trailer 9999 can be missing).
// A record that is not at a record boundary changes nothing.
func (r *Reader) boundaryOf(payload []byte, atBoundary bool) (boundary.Kind, catalog.Header) {
	if r.cat == nil || !atBoundary {
		return r.boundary, r.header
	}
	b := boundary.After(r.boundary, payload)
	if b == boundary.Start {
		return b, catalog.Header{}
	}
	return b, r.header
}

// track follows the package the record belongs to: the header records 0001 of
// the package, kept for the choice of versions. b is the boundary of the record
// (boundaryOf). It runs after the record was chosen: the trailer is still read
// with the header it closes.
func (r *Reader) track(b boundary.Kind, payload []byte) {
	if r.cat == nil {
		return
	}
	r.boundary = b
	if b == boundary.Start || b == boundary.End {
		r.headerRecords, r.header = nil, catalog.Header{}
	}
	isHeader := string(payload[:min(len(payload), wire.RecordTypeLen)]) == boundary.HeaderRecordType
	if (b == boundary.Start || b == boundary.HeaderPart) && isHeader && len(r.headerRecords) < maxHeaderRecords {
		r.headerRecords = append(r.headerRecords, bytes.Clone(payload))
		r.header = r.cat.Header(r.headerRecords)
	}
}

// start looks at the beginning of the file: the byte order mark and the framing.
// Block mode is for files without line endings in the first 4 KiB; a line ending
// at the very end of the file does not count, so a single record followed by CRLF
// is still the same record.
func (r *Reader) start() {
	r.started = true
	if b, _ := r.peek(len(byteOrderMark)); string(b) == byteOrderMark {
		r.bom = bytes.Clone(b)
		_, _ = r.br.Discard(len(b))
	}
	b, err := r.peek(blockProbe)
	if errors.Is(err, io.EOF) {
		b = bytes.TrimRight(b, endOfFile)
	}
	r.block = looksLikeBlocks(b)
}

// looksLikeBlocks decides on the first 4 KiB of a file whether it is block mode.
// No LF at all: blocks. An LF where a record of 254 to 255 bytes plus its line
// ending ends (the last or last but one byte of a 256-byte stretch) is a line
// ending of a file of lines. Any other LF is a short line, a longer one, or a
// line break inside a MIME record of a block file; then it is blocks only if every
// 256th byte from the start begins a record type of four digits. Lines of another
// length that consist of nothing but digits cannot be told from blocks.
func looksLikeBlocks(b []byte) bool {
	lf := bytes.IndexByte(b, '\n')
	if lf < 0 {
		return true
	}
	for i := lf; i < len(b); i++ {
		if b[i] == '\n' && i%catalog.RecordLen >= catalog.RecordLen-2 {
			return false
		}
	}
	for off := 0; off+wire.RecordTypeLen <= len(b); off += catalog.RecordLen {
		if !isDigits(b[off : off+wire.RecordTypeLen]) {
			return false
		}
	}
	return true
}

func isDigits(b []byte) bool {
	return !slices.ContainsFunc(b, func(c byte) bool { return c < '0' || c > '9' })
}

// bomRecord ends the file: a file of only a byte order mark still has to be written
// back, so it becomes a record without payload.
func (r *Reader) bomRecord(err error) (*recordData, error) {
	if r.bom == nil || !errors.Is(err, io.EOF) {
		return nil, err
	}
	d := r.newRecord(nil, r.line, r.header)
	d.bom, r.bom = r.bom, nil
	return d, nil
}

func (r *Reader) windowLen() int {
	if r.block {
		return catalog.RecordLen
	}
	return windowLen
}

// split finds the next record in the window w, in the framing of the file.
func (r *Reader) split(w []byte, err error) (payload, ending int, _ error) {
	if r.block {
		return splitBlock(w, err)
	}
	payload, ending, splitErr := splitLine(w, err)
	if splitErr != nil {
		return 0, 0, splitErr
	}
	if isMime(w) {
		if n, m, ok := joinMime(w, payload, ending, errors.Is(err, io.EOF)); ok {
			return n, m, nil
		}
	}
	return payload, ending, nil
}

// isMime reports whether the record type of the line is 9950 or 9951: the records
// that carry mail text, in which a line break may be content.
func isMime(w []byte) bool {
	return bytes.HasPrefix(w, []byte("9950")) || bytes.HasPrefix(w, []byte("9951"))
}

// joinMime extends a short MIME line over the line endings that follow, as long as
// they are content, if the record then has exactly 256 bytes and ends like a MIME
// record: the break inside was part of the mail text. Otherwise the line stays what
// it is. This is our reading of the description of 9951, not proven against real files.
func joinMime(w []byte, payload, ending int, atEOF bool) (n, m int, ok bool) {
	for payload < catalog.RecordLen {
		next := payload + ending
		length, e, found := scanLine(w[next:])
		if !found && !atEOF {
			return 0, 0, false
		}
		if !found { // the last line of the file has no ending
			return len(w), 0, len(w) == catalog.RecordLen && endsLikeMime(w)
		}
		payload, ending = next+length, e
	}
	return payload, ending, payload == catalog.RecordLen && endsLikeMime(w)
}

// endsLikeMime checks the last bytes of a joined record: eight digits of the
// sequence number at bytes 248 to 255 and the part number, a digit, at byte 256.
// Without it a short 9951 line followed by another record would be glued to it.
func endsLikeMime(w []byte) bool {
	return isDigits(w[sequenceNumberPos-1 : catalog.RecordLen])
}

// sequenceNumberPos is where the eight digits of the sequence number of a MIME
// record start (byte 248); the part number follows at byte 256.
const sequenceNumberPos = 248

// linesIn counts the lines a record covers; block mode has no lines, each record is one.
func (r *Reader) linesIn(b []byte) int {
	if r.block {
		return 1
	}
	return bytes.Count(b, []byte{'\n'})
}

// splitBlock takes a block of 256 bytes, or what is left of the file.
func splitBlock(w []byte, err error) (payload, ending int, _ error) {
	switch {
	case len(w) == catalog.RecordLen:
		return len(w), 0, nil
	case errors.Is(err, io.EOF) && len(w) == 0:
		return 0, 0, io.EOF
	case err != nil && !errors.Is(err, io.EOF):
		return 0, 0, err
	}
	return len(w), 0, nil
}

// endOfFile is the set of bytes that may close a file: line endings and the
// end-of-file mark 0x1A of DOS.
const endOfFile = "\r\n\x1a"

// maxEndOfFile is how much of such bytes the reader looks ahead for. More than
// that and the lines become records of their own: memory does not grow with the file.
const maxEndOfFile = 1024

// takeEndOfFile moves the end of the file into the ending of the last record, if
// only line endings and 0x1A follow it: they are not records. The same bytes at
// the end of a record that is not exactly 256 bytes long are taken as well.
func (r *Reader) takeEndOfFile(payload, ending []byte) (newPayload, newEnding []byte) {
	rest, err := r.peek(maxEndOfFile + 1)
	if !errors.Is(err, io.EOF) || len(bytes.Trim(rest, endOfFile)) > 0 {
		return payload, ending
	}
	kept := len(payload)
	if kept != catalog.RecordLen { // a record of 256 bytes ends in content, whatever its last byte is
		kept = len(bytes.TrimRight(payload, endOfFile))
	}
	_, _ = r.br.Discard(len(rest))
	return payload[:kept], slices.Concat(payload[kept:], ending, rest)
}

// scanLine returns the length of the payload and of the ending of the first line
// in w, or false if w has no line ending. A CR in front of the LF belongs to the ending.
func scanLine(w []byte) (payload, ending int, ok bool) {
	i := bytes.IndexByte(w, '\n')
	switch {
	case i < 0:
		return 0, 0, false
	case i > 0 && w[i-1] == '\r':
		return i - 1, 2, true
	}
	return i, 1, true
}

// splitLine finds the first line in the window w: the length of its payload and of
// its ending. A line that has no ending within the window and is longer than maxLine
// is cut at maxLine.
func splitLine(w []byte, err error) (payload, ending int, _ error) {
	if n, m, ok := scanLine(w); ok && n <= maxLine {
		return n, m, nil
	}
	switch {
	case errors.Is(err, io.EOF) && len(w) == 0:
		return 0, 0, io.EOF
	case err != nil && !errors.Is(err, io.EOF):
		return 0, 0, err
	}
	return min(len(w), maxLine), 0, nil // no ending: the rest of the file, or a piece of a long line
}

// newRecord returns the record for the payload and lets the catalog choose its
// layout with the header of its package; the catalog pads a short record and
// refuses one over 256 bytes.
func (r *Reader) newRecord(payload []byte, line int, header catalog.Header) *recordData {
	d := &recordData{payload: payload, line: line}
	if r.cat != nil {
		d.apply(r.cat.Choose(header, payload))
	}
	return d
}

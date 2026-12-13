// SPDX-License-Identifier: MIT

package gdv

import (
	"strconv"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"

	"github.com/schroeer-haren/gdv/catalog"
)

// Option sets how a Reader reads and how RecordBuilder, NewHeader and FileWriter
// write. Options are created by the With functions. There is one Option type for
// all of them, so the compiler does not say which applies where; WithLineEnding,
// which only a FileWriter can use, is refused everywhere else with ErrInvalidOption
// instead of being ignored:
//
//	NewReader, check.File   WithEncoding, WithCatalog
//	NewRecordBuilder        WithEncoding (WithCatalog(nil) refuses every field)
//	NewHeader               WithEncoding, WithCatalog
//	NewFileWriter           WithEncoding, WithLineEnding and WithCatalog
//	check.Package           WithCatalog
//
// Pass the same options to the FileWriter and to the builders of its records, or
// the writer refuses them (ErrEncodingMismatch).
type Option func(*readerOptions)

// readerOptions is what the options set.
type readerOptions struct {
	encoding Encoding
	charmap  *charmap.Charmap // nil: ISO-8859-1
	ending   LineEnding
	// endingSet says WithLineEnding was given; only a FileWriter takes it.
	endingSet bool
	// cat is the description of the options; catSet says WithCatalog was given (also with nil, "no description").
	cat    *catalog.Catalog
	catSet bool
}

// WithCatalog makes the reader, the writer and the checks use the description c instead of the built-in one
// (catalog.Default), which they use without it: an advanced option for a custom or older description, and for tests.
// A nil catalog is refused everywhere with ErrInvalidOption (a Reader reports it from Records, a FileWriter, NewHeader and
// the checks at their first call, a RecordBuilder refuses every field): to read without layouts, pass the zero
// catalog, new(catalog.Catalog), which describes nothing.
func WithCatalog(c *catalog.Catalog) Option {
	return func(o *readerOptions) { o.cat, o.catSet = c, true }
}

// catalog returns the description of the options.
func (o readerOptions) catalog() (*catalog.Catalog, error) {
	switch {
	case o.catSet && o.cat == nil:
		return nil, ErrInvalidOption
	case o.catSet:
		return o.cat, nil
	}
	return catalog.Default()
}

// Encoding is a character set of GDV files. The file does not say which one it is
// in, and the library never guesses: the FAQ of the GDV names CP850, ISO-8859-1 and
// ISO-8859-15 "by agreement". EBCDIC, which insurers use for file transfer, is not
// among them: the reader keeps such a file whole and does not decode it. Every
// record of it reports RecordTypeInvalid, whatever the set or the catalog; the
// other reports depend on the set (ISO-8859-1: SuspectCharacters on most records;
// CP850: none), so convert the file before reading (docs/edge-cases.md,
// "Framing and encodings").
type Encoding uint8

const (
	// Latin1 is ISO-8859-1, the default. Bytes 0x80 to 0x9F are C1 control characters.
	Latin1 Encoding = iota
	// Latin9 is ISO-8859-15, which has the euro sign. Like Latin1 it has C1 control
	// characters at 0x80 to 0x9F.
	Latin9
	// CP850 is the DOS code page of Western Europe. It gives a letter or symbol to
	// every byte from 0x80 on, so a file in another character set read as CP850 is
	// never reported as suspect, only wrong.
	CP850
	// CP437 is the original DOS code page. Like CP850 it maps every byte from 0x80 on.
	CP437
	// Windows1252 is the Windows code page of Western Europe. Five bytes (0x81,
	// 0x8D, 0x8F, 0x90, 0x9D) are unassigned and read as U+FFFD.
	Windows1252
)

// String returns the usual name of the character set.
func (e Encoding) String() string {
	switch e {
	case Latin1:
		return "ISO-8859-1"
	case Latin9:
		return "ISO-8859-15"
	case CP850:
		return "CP850"
	case CP437:
		return "CP437"
	case Windows1252:
		return "Windows-1252"
	}
	return "Encoding(" + strconv.Itoa(int(e)) + ")"
}

// WithEncoding sets the character set that Value.Text decodes with and that
// Record.Issues checks the characters against (Reader), and that RecordBuilder.SetText
// and NewHeader write and FileWriter demands of every record: a file never mixes
// character sets, so FileWriter refuses a record whose builder used another one
// (ErrEncodingMismatch). It changes nothing else: bytes, positions, Raw and the layout choice
// stay as they are. An unknown value reads as Latin1, but is refused for writing
// (ErrEncoding), because writing it as Latin1 would put wrong bytes into a file.
//
// Pitfalls: the choice is yours, nothing is detected. Record.Issues reports
// SuspectCharacters only where the set has control characters or unassigned bytes:
// a CP850 file read as Latin1 is flagged (its umlauts are C1 controls), but an
// ISO-8859-1 file read as CP850 or CP437 never is, because those map every high byte
// to a letter.
func WithEncoding(e Encoding) Option {
	return func(o *readerOptions) { o.encoding, o.charmap = e, e.charmap() }
}

// WithLineEnding sets the line ending FileWriter puts behind every record, CRLF by
// default. Only NewFileWriter takes it: a Reader finds the ending itself, and NewReader,
// NewHeader and NewRecordBuilder refuse the option (ErrInvalidOption).
func WithLineEnding(e LineEnding) Option {
	return func(o *readerOptions) { o.ending, o.endingSet = e, true }
}

// valid reports whether the character set is one of the constants.
func (e Encoding) valid() bool { return e >= Latin1 && e <= Windows1252 }

// charmap returns the code table of the character set, or nil for Latin1, in
// which every byte is the rune of the same number.
func (e Encoding) charmap() *charmap.Charmap {
	switch e {
	case Latin1:
		return nil
	case Latin9:
		return charmap.ISO8859_15
	case CP850:
		return charmap.CodePage850
	case CP437:
		return charmap.CodePage437
	case Windows1252:
		return charmap.Windows1252
	}
	return nil
}

// decode returns the rune of the byte in the record's character set.
func (d *recordData) decode(c byte) rune {
	if d.charmap == nil {
		return rune(c)
	}
	return d.charmap.DecodeByte(c)
}

// isSuspect reports the runes that are never part of a text: the C0 and C1
// control characters, DEL, and U+FFFD, which stands for a byte the character set
// does not assign.
func isSuspect(r rune) bool { return r <= 0x1f || (r >= 0x7f && r <= 0x9f) || r == utf8.RuneError }

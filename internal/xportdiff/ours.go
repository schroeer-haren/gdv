// SPDX-License-Identifier: MIT

package xportdiff

import (
	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/internal/boundary"
)

const (
	typeLen     = 4
	sparteStart = 10 // bytes 11 to 13, 0-based
	sparteEnd   = 13
	unknownType = "????"
)

// Package is the records of one data package of a file, in the neutral form and as the bytes they were read from.
// gdv.xport reads exactly one package per file (a second 0001 ends up in the same one), so the comparison runs per package.
type Package struct {
	Records []Record
	Lines   [][]byte // the payload of every record, without the line ending
}

// Packages reads every record and cuts the file into packages with boundary.After, the one rule of the library: a
// package starts with its header and ends with its trailer; records before the first header, and after a trailer without a
// header, form a package of their own. A record without a layout has no fields.
func Packages(r *gdv.Reader) ([]Package, error) {
	var pkgs []Package
	prev := boundary.Inside
	startNew := true
	for rec, err := range r.Records() {
		if err != nil {
			return pkgs, err
		}
		raw := rec.Raw()
		b := boundary.After(prev, raw)
		if b == boundary.Start || startNew {
			pkgs = append(pkgs, Package{})
		}
		p := &pkgs[len(pkgs)-1]
		p.Records = append(p.Records, fromRecord(rec))
		p.Lines = append(p.Lines, raw)
		prev, startNew = b, b == boundary.End
	}
	return pkgs, nil
}

func fromRecord(rec *gdv.Record) Record {
	raw := rec.Raw()
	out := Record{Type: typeOf(raw), HasSparte: true, Sparte: sparteOf(raw), Part: rec.Part(), Line: Hash(raw)}
	l := rec.Layout()
	if l == nil {
		out.NoLayout = true
		return out
	}
	for f := range l.Fields() {
		if f.Pos < 1 || f.Pos-1+f.Len > len(raw) {
			// A short record: the reader reads it as if blanks followed, the bytes it does not have hash as nothing.
			out.Fields = append(out.Fields, Field{Pos: f.Pos, Len: f.Len, Filler: f.Filler, Hash: Hash(padded(raw, f.Pos, f.Len))})
			continue
		}
		out.Fields = append(out.Fields, Field{Pos: f.Pos, Len: f.Len, Filler: f.Filler, Hash: Hash(raw[f.Pos-1 : f.Pos-1+f.Len])})
	}
	return out
}

// padded returns the bytes of a field of a record that is too short, blanks for the missing ones.
func padded(raw []byte, pos, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = ' '
		if j := pos - 1 + i; j >= 0 && j < len(raw) {
			b[i] = raw[j]
		}
	}
	return b
}

// typeOf is the record type as four digits; anything else is "????" so that no byte of a foreign file gets into a report.
func typeOf(raw []byte) string {
	if len(raw) < typeLen || !digits(raw[:typeLen]) {
		return unknownType
	}
	return string(raw[:typeLen])
}

// sparteOf is bytes 11 to 13 if they are digits or blanks, otherwise "???".
func sparteOf(raw []byte) string {
	if len(raw) < sparteEnd {
		return "   "
	}
	return cleanSparte(raw[sparteStart:sparteEnd])
}

// cleanSparte is the three bytes if they are digits or blanks, otherwise "???": no byte of a foreign file gets into a report.
func cleanSparte(s []byte) string {
	if len(s) != sparteEnd-sparteStart {
		return "???"
	}
	for _, c := range s {
		if (c < '0' || c > '9') && c != ' ' {
			return "???"
		}
	}
	return string(s)
}

func digits(b []byte) bool {
	for _, c := range b {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

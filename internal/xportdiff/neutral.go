// SPDX-License-Identifier: MIT

// Package xportdiff compares what this library reads from a GDV file with what gdv.xport reads from it, through a neutral
// form that holds positions and hashes of field bytes, never the bytes themselves (the files may be real). It is the
// differential test against gdv.xport (./dev.sh xport-diff).
package xportdiff

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// hashLen is how many bytes of the SHA-256 the neutral form keeps: enough to tell two values apart, too short to be a
// reliable proof of a value (a short value of few possibilities is still guessable: the form stays in the cache).
const hashLen = 8

// Hash is the neutral form of the bytes of one field.
func Hash(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:hashLen])
}

// Field is one field of a record: bytes Pos (1-based) to Pos+Len-1.
type Field struct {
	Pos, Len int
	Filler   bool // the description calls the bytes "Leerstellen"
	Hash     string
}

// Record is one record (one line, one part) in the neutral form.
type Record struct {
	Type      string // four digits, "????" if the bytes are not four digits
	Sparte    string // bytes 11 to 13 (ours), the attribute "sparte" (theirs); only compared when HasSparte
	HasSparte bool
	Part      string // part number; "" if the record has none or ours has no layout
	NoLayout  bool   // ours only: no layout was chosen, so there are no fields
	// Line is the hash of all the bytes of the record: ours of the payload, theirs of its fields put one after the other. "" if
	// theirs does not cover the bytes from 1 on without a gap. It tells a different cut of the same bytes from different bytes.
	Line   string
	Fields []Field
}

// WriteNeutral writes the records as tab separated lines: "R", type, sparte (or "-"), part, "layout" or "none", the hash of the line (or "-"), then one
// line "F", pos, len, "filler" or "-", hash per field.
func WriteNeutral(w io.Writer, recs []Record) error {
	bw := bufio.NewWriter(w)
	for _, r := range recs {
		sparte, layout := "-", "layout"
		if r.HasSparte {
			sparte = "s" + r.Sparte
		}
		if r.NoLayout {
			layout = "none"
		}
		line := r.Line
		if line == "" {
			line = "-"
		}
		if _, err := fmt.Fprintf(bw, "R\t%s\t%s\t%s\t%s\t%s\n", r.Type, sparte, "p"+r.Part, layout, line); err != nil {
			return err
		}
		for _, f := range r.Fields {
			fill := "-"
			if f.Filler {
				fill = "filler"
			}
			if _, err := fmt.Fprintf(bw, "F\t%d\t%d\t%s\t%s\n", f.Pos, f.Len, fill, f.Hash); err != nil {
				return err
			}
		}
	}
	return bw.Flush()
}

// ReadNeutral reads what WriteNeutral wrote.
func ReadNeutral(r io.Reader) ([]Record, error) {
	var recs []Record
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		c := strings.Split(sc.Text(), "\t")
		switch {
		case c[0] == "R" && len(c) == 6:
			rec := Record{Type: c[1], Part: strings.TrimPrefix(c[3], "p"), NoLayout: c[4] == "none"}
			if c[5] != "-" {
				rec.Line = c[5]
			}
			if c[2] != "-" {
				rec.HasSparte, rec.Sparte = true, strings.TrimPrefix(c[2], "s")
			}
			recs = append(recs, rec)
		case c[0] == "F" && len(c) == 5 && len(recs) > 0:
			pos, err1 := strconv.Atoi(c[1])
			length, err2 := strconv.Atoi(c[2])
			if err1 != nil || err2 != nil {
				return nil, fmt.Errorf("xportdiff: line %d: position or length is no number", n)
			}
			last := &recs[len(recs)-1]
			last.Fields = append(last.Fields, Field{Pos: pos, Len: length, Filler: c[3] == "filler", Hash: c[4]})
		default:
			return nil, fmt.Errorf("xportdiff: line %d: not a neutral line", n)
		}
	}
	return recs, sc.Err()
}

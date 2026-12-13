// SPDX-License-Identifier: MIT

package xportdiff

import (
	"bytes"
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// ErrNoPackage means the XML of gdv.xport holds no data package: it failed or the file had no record it knows.
var ErrNoPackage = errors.New("xportdiff: no data package in the XML of gdv.xport")

// The output of its XmlFormatter is regular, but it writes control characters of a file as they are, which makes it invalid
// XML, so it is scanned, not parsed. All of it is read as ISO-8859-1: a byte is a character, so offsets and bytes stay.
var (
	tokenRE = regexp.MustCompile(`(?s)<satz ([^>]*)>|<teildatensatz nr="([^"]*)">|<feld bytes="\s*(\d+)-\s*(\d+)" bezeichnung="([^"]*)">(.*?)</feld>|<feld bytes="\s*(\d+)-\s*(\d+)" bezeichnung="([^"]*)"/>`)
	attrRE  = regexp.MustCompile(`(satzart|sparte)="([^"]*)"`)
)

// ParseTheirs reads the XML that `gdv.xport.Main -xml` writes: one record per teildatensatz, in the order of the package.
func ParseTheirs(xml []byte) ([]Record, error) {
	var recs []Record
	var lines []*lineBuilder
	var satz Record
	for _, m := range tokenRE.FindAllSubmatch(xml, -1) {
		switch {
		case m[1] != nil:
			satz = Record{}
			for _, a := range attrRE.FindAllSubmatch(m[1], -1) {
				switch string(a[1]) {
				case "satzart":
					satz.Type = typeOf(a[2])
				case "sparte":
					satz.Sparte, satz.HasSparte = cleanSparte(a[2]), true
				}
			}
		case m[2] != nil:
			rec := satz
			rec.Part = partOf(bytes.TrimSpace(m[2]))
			recs = append(recs, rec)
			lines = append(lines, &lineBuilder{next: 1})
		case len(recs) > 0:
			from, to, name, value := m[3], m[4], m[5], m[6]
			if from == nil {
				from, to, name, value = m[7], m[8], m[9], nil
			}
			pos, err1 := strconv.Atoi(string(from))
			end, err2 := strconv.Atoi(string(to))
			if err1 != nil || err2 != nil || end < pos {
				return nil, errors.New("xportdiff: a field of the XML has no valid byte range")
			}
			value = unescape(value)
			last := &recs[len(recs)-1]
			last.Fields = append(last.Fields, Field{
				Pos: pos, Len: end - pos + 1, Hash: Hash(value),
				Filler: strings.HasPrefix(strings.TrimSpace(string(unescape(name))), "Leerstellen"),
			})
			lines[len(lines)-1].add(pos, value)
		}
	}
	if len(recs) == 0 {
		return nil, ErrNoPackage
	}
	for i := range recs {
		recs[i].Line = lines[i].hash()
	}
	return recs, nil
}

// lineBuilder puts the fields of a record together. A gap or an overlap makes the line unknown: the bytes of a field of
// theirs are what they wrote, which need not be as many as the range says.
type lineBuilder struct {
	next   int
	buf    []byte
	broken bool
}

func (l *lineBuilder) add(pos int, value []byte) {
	if l.broken || pos != l.next {
		l.broken = true
		return
	}
	l.buf = append(l.buf, value...)
	l.next = pos + len(value)
}

// hash is the hash of the line, "" if the fields left a gap.
func (l *lineBuilder) hash() string {
	if l.broken || len(l.buf) == 0 {
		return ""
	}
	return Hash(l.buf)
}

var reference = regexp.MustCompile(`&(#x[0-9a-fA-F]+|#\d+|lt|gt|quot|apos|amp);`)

// unescape resolves the entities and character references that the XML writer produces, in one pass (a decoded "&" never
// starts another reference). A reference above 255 cannot occur in ISO-8859-1 output and is left as it is.
func unescape(b []byte) []byte {
	return reference.ReplaceAllFunc(b, func(ref []byte) []byte {
		name := string(ref[1 : len(ref)-1])
		switch name {
		case "lt":
			return []byte("<")
		case "gt":
			return []byte(">")
		case "quot":
			return []byte(`"`)
		case "apos":
			return []byte("'")
		case "amp":
			return []byte("&")
		}
		digits, base := name[1:], 10
		if digits[0] == 'x' {
			digits, base = digits[1:], 16
		}
		if v, err := strconv.ParseUint(digits, base, 8); err == nil {
			return []byte{byte(v)}
		}
		return ref
	})
}

// maxPartLen is the most digits of a part number that is kept.
const maxPartLen = 2

// partOf is the part number if it is one to two digits, otherwise "": the XML is foreign input and nothing but digits gets into a record.
func partOf(b []byte) string {
	if len(b) == 0 || len(b) > maxPartLen || !digits(b) {
		return ""
	}
	return string(b)
}

// SPDX-License-Identifier: MIT

package catalog

import (
	"bytes"
	"unicode/utf8"

	"github.com/schroeer-haren/gdv/internal/wire"
)

// headerType is the record type of the header record, the 0001 that opens a
// package. It carries the versions of the record types that follow.
const headerType = "0001"

// Header is what the header records 0001 of one package say about the versions
// of the records after them. It is made by Catalog.Header and given to Choose.
// The zero Header knows nothing. It holds no personal data, only versions.
type Header struct {
	known bool
	slots []headerSlot
}

// headerSlot is one slot of a header: the version it holds for a record type and
// line, "" if the slot is blank or holds no version.
type headerSlot struct {
	key     versionKey
	version string
}

// Header returns the header of a package from its records 0001, given in file
// order. Records of another type, records whose part is unknown and records over
// 256 bytes that are no UTF-8 text of at most 256 characters are ignored; if a part is given twice the first counts. Slots of
// parts that are missing, blank slots, and slots that do not hold a version read
// as empty. A catalog without header slots, and records that hold no header,
// give the zero Header.
func (c *Catalog) Header(records [][]byte) Header {
	if len(c.headerVersions) == 0 {
		return Header{}
	}
	byPart := map[string][]byte{}
	for _, r := range records {
		if part, ok := c.headerPart(r); ok && byPart[part] == nil {
			if chars := characters(r); chars != nil {
				byPart[part] = padded(chars)
			}
		}
	}
	if len(byPart) == 0 {
		return Header{}
	}
	h := Header{known: true}
	for _, s := range c.slots[c.headerVersionOf(byPart)] {
		h.slots = append(h.slots, headerSlot{versionKey{s.RecordType, s.Line}, slotVersion(byPart[s.Part], s.Pos)})
	}
	return h
}

// headerVersionOf returns the version of the header that the records name for
// themselves, in the slot the newest known header keeps for the record type
// 0001: the descriptions keep this slot where it is, so it can be found before
// the version is known. If the slot is blank, or names no known header, it is the
// newest known version or the newest below the named one.
func (c *Catalog) headerVersionOf(byPart map[string][]byte) string {
	newest := c.headerVersions[len(c.headerVersions)-1]
	for _, s := range c.slots[newest] {
		if s.RecordType == headerType {
			if v := slotVersion(byPart[s.Part], s.Pos); v != "" {
				got, _ := resolveVersion(c.headerVersions, v)
				return got
			}
		}
	}
	return newest
}

// characters returns the record as one byte per character, so that positions of
// the description hold in a record over 256 bytes: UTF-8 text is decoded, and a
// character above U+00FF becomes "?". It is nil for a record that is no UTF-8 text
// or has more than 256 characters.
func characters(record []byte) []byte {
	if len(record) <= RecordLen {
		return record
	}
	if !utf8.Valid(record) || utf8.RuneCount(record) > RecordLen {
		return nil
	}
	out := make([]byte, 0, RecordLen)
	for _, r := range string(record) {
		out = append(out, byteOf(r))
	}
	return out
}

// headerPart returns the part number of a header record.
func (c *Catalog) headerPart(record []byte) (string, bool) {
	if !bytes.HasPrefix(record, []byte(headerType)) {
		return "", false
	}
	if len(record) > RecordLen { // no layout: the part is the last byte
		switch p := wire.PartNumberByte(record); p {
		case '1', '2', '3':
			return string(p), true
		}
		return "", false
	}
	choice := c.Choose(Header{}, record)
	if choice.Kind != Certain {
		return "", false
	}
	return choice.Layout.Part(), true
}

// slotVersion reads the slot at pos of a header record: the version it holds, or
// "" if there is no record, the slot is blank, or its bytes are no version.
func slotVersion(record []byte, pos int) string {
	if record == nil {
		return ""
	}
	v := string(record[pos-1 : pos-1+wire.VersionSlotLen])
	if !versionPattern(v) {
		return ""
	}
	return v
}

// version returns the version the header holds for a record type and line, and
// whether it holds one: the first filled slot for them counts.
func (h Header) version(k versionKey) (string, bool) {
	for _, s := range h.slots {
		if s.key == k && s.version != "" {
			return s.version, true
		}
	}
	return "", false
}

// byteOf is the byte of a character of ISO-8859-1, "?" for any other.
func byteOf(r rune) byte {
	if r > 0xFF {
		return '?'
	}
	return byte(r)
}

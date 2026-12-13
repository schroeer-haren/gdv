// SPDX-License-Identifier: MIT

package gdv

import (
	"strings"

	"github.com/schroeer-haren/gdv/catalog"
)

// Meaning returns the text the field's value table gives for the field's content,
// and false if the field has no table, the table lacks the key, or the table gives
// the key several different texts.
//
// The key is the field's Text, compared exactly: "1" is not "01". Blanks in front
// of a number read as zeros, as in Decimal, so " 1" in a two-byte numeric field is
// the key "01"; a numeric field of blanks is the empty key, and blanks behind or inside the digits make the key one no table has (as in Decimal, they are not read as a number). There is no shortcut
// for empty values: an empty or all-zero key has a meaning if the table lists it,
// so check IsEmpty first if "not filled" must not count.
//
// Pitfalls: the table is the one of the catalog, which describes one release (2023
// for the official description). Some keys changed their meaning between releases
// and the 2023 table has errors of its own, so the text says what the key means
// today, not what the insurer meant when it wrote an older file. Real files also
// hold keys that no table lists, so false is common and not an error. The official
// tables repeat some keys; the text counts only if every entry for the key agrees.
func (v Value) Meaning() (string, bool) {
	if v.rec == nil {
		return "", false
	}
	return v.rec.layout.Meaning(v.field, v.key())
}

// KeyListed reports whether the field's value table lists the field's key, read as
// Meaning reads it. It is false if the field has no table. Unlike Meaning it is
// true for a key the table gives several different texts: the key is there, only
// its meaning is not one text. A key that is not listed is the common case in real
// files (see Meaning), so it is a hint, not an error.
func (v Value) KeyListed() bool {
	if v.rec == nil {
		return false
	}
	return v.rec.layout.HasKey(v.field, v.key())
}

// key is what the value table is asked for.
func (v Value) key() string {
	if v.field.Kind != catalog.Numeric {
		return v.Text()
	}
	raw := string(v.bytes())
	digits := strings.TrimLeft(raw, " ")
	if digits == "" {
		return "" // blanks only: the empty key
	}
	return strings.Repeat("0", len(raw)-len(digits)) + digits // other blanks stay: no table key has them
}

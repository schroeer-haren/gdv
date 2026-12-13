// SPDX-License-Identifier: MIT

// Package leakscan is what the tests of the checker use to prove that no output quotes a word of a file: it
// takes the words of a file that are worth looking for, the words of an output, and says which of the first
// are in the second. It only reads; it prints nothing, so a test that uses it reports counts.
package leakscan

import (
	"strings"
	"unicode/utf8"

	"github.com/schroeer-haren/gdv/catalog"
)

// minLetters is the length from which a word is looked for; a number of fewer digits is a line number or a count.
const (
	minLen    = 4
	minDigits = 8
)

// Separators are the characters an output separates its words with: blanks, line ends and the punctuation of the
// text and JSON formats.
func isSeparator(r rune) bool { return strings.ContainsRune(" \t\r\n:\"{}[](),;/", r) }

// Tokens returns the words of an output.
func Tokens(output string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(output, isSeparator) {
		out[w] = true
	}
	return out
}

// CatalogWords returns the words of the description that a report may name: every field name, table name and
// table key and text.
func CatalogWords(c *catalog.Catalog) map[string]bool {
	words := map[string]bool{}
	add := func(s string) {
		for _, w := range strings.FieldsFunc(s, isSeparator) {
			words[w] = true
		}
	}
	tables := map[string]bool{}
	for l := range c.Layouts() {
		for f := range l.Fields() {
			add(f.Name)
			tables[f.Table] = true
		}
	}
	for name := range tables {
		add(name)
		for k, text := range c.Table(name) {
			add(k)
			add(text)
		}
	}
	return words
}

// Candidates returns the words of a file that an output must not quote: at least four characters, not one
// character repeated, with a letter or eight digits, and not in skip (the words the output prints itself, the
// words of the description). A word that is no UTF-8 is also given as the UTF-8 text of its ISO-8859-1 bytes.
func Candidates(data []byte, skip map[string]bool) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(string(data), isBlank) {
		if !worthLookingFor(w) || skip[w] {
			continue
		}
		out[w] = true
		if !utf8.ValidString(w) {
			out[latin1AsUTF8(w)] = true
		}
	}
	return out
}

func isBlank(r rune) bool { return r == ' ' || r == '\r' || r == '\n' || r == 0x1a || r == 0 }

func worthLookingFor(w string) bool {
	if len(w) < minLen || strings.Count(w, w[:1]) == len(w) {
		return false
	}
	letter := strings.IndexFunc(w, func(r rune) bool { return r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= 0x80 }) >= 0
	return letter || len(w) >= minDigits
}

func latin1AsUTF8(w string) string {
	var b strings.Builder
	for _, c := range []byte(w) {
		b.WriteRune(rune(c))
	}
	return b.String()
}

// CatalogTypes returns the record types the catalog has layouts for: the four digits a report may name.
func CatalogTypes(c *catalog.Catalog) map[string]bool {
	types := map[string]bool{}
	for l := range c.Layouts() {
		types[l.RecordType()] = true
	}
	return types
}

// TypeCandidates returns the first four bytes of every line of the file that are four digits and no record type of
// the catalog. Such a number is foreign (the line may start with a policy or customer number), so no output may
// name it, short as it is: Candidates does not look for words under eight digits, but here they sit where a
// report would put a type.
func TypeCandidates(data []byte, known map[string]bool) map[string]bool {
	out := map[string]bool{}
	for _, l := range strings.Split(string(data), "\n") {
		if len(l) < minLen {
			continue
		}
		head := l[:minLen]
		if strings.Trim(head, "0123456789") == "" && !known[head] {
			out[head] = true
		}
	}
	return out
}

// Leaked returns how many of the candidates the output quotes as a word.
func Leaked(candidates map[string]bool, output string) int {
	tokens := Tokens(output)
	n := 0
	for w := range candidates {
		if tokens[w] {
			n++
		}
	}
	return n
}

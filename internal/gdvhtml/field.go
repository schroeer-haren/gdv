// SPDX-License-Identifier: MIT

package gdvhtml

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
)

// dateMarker is what the remark of every date field says; no other field has
// it (398 of 398 date fields of release 2023, none more).
const dateMarker = "TTMMJJJJ"

// dateLen is the length of a date field.
const dateLen = 8

var (
	// decimalStatement is how the remarks state the places of a number: "(3,2
	// Stellen)", "6,4 Stellen", "(3,3 Byte)": digits before and after the comma.
	decimalStatement = regexp.MustCompile(`(\d+)\s*,\s*(\d+)\s*(?:Stellen|Byte)`)
	// explanationRef is a remark that sends the reader to another field for
	// everything it says, the decimals included.
	explanationRef = regexp.MustCompile(`(?i)(?:s\.|siehe)\s+Erläuterung(?:en)?\s+(?:für\s+)?(.+)$`)
	appendixLink   = regexp.MustCompile(`(?i)href="anl(\d+)\.htm"`)
	lineBreak      = regexp.MustCompile(`(?i)<br[^>]*>`)
	// tableEntry is a line of an inline value table as the pages are generated:
	// the key, "=", a line break and the meaning. A line of prose that names a
	// key ("1 = gebündelt") has the meaning on the same line.
	tableEntry = regexp.MustCompile(`(?s)^\s*([^\s=<>]+)[ \t]*=[ \t]*\r?\n(.*)$`)
)

// finish sets what depends on the remark and on the fields before: date kind
// and decimals.
func finish(f *gdvdesc.Field, before []gdvdesc.Field) error {
	if f.Kind == catalog.Numeric && f.Len == dateLen && strings.Contains(f.Remark, dateMarker) {
		f.Kind = catalog.Date
	}
	if f.Kind != catalog.Numeric {
		return nil
	}
	decimals, found, disputed, err := statedDecimals(f.Remark)
	if err != nil {
		return err
	}
	if disputed {
		f.DecimalsDisputed = true
		return nil
	}
	if !found {
		if decimals, err = referencedDecimals(f.Remark, before); err != nil {
			return err
		}
	}
	f.Decimals = decimals
	return nil
}

// statedDecimals returns the decimals a remark states. Several statements must
// agree; if they do not, the remark is disputed and says no decimals.
func statedDecimals(remark string) (decimals int, found, disputed bool, err error) {
	for _, m := range decimalStatement.FindAllStringSubmatch(remark, -1) {
		n, err := strconv.Atoi(m[2])
		if err != nil {
			return 0, false, false, fmt.Errorf("a statement of decimals is not a number")
		}
		if found && n != decimals {
			return 0, false, true, nil
		}
		decimals, found = n, true
	}
	return decimals, found, false, nil
}

// referenceComparisons counts the fields compared while references are
// resolved, so that a test measures the work and not the time (a clock under
// load and -race says little).
var referenceComparisons atomic.Int64

// minSharedWords is how many leading words a remark and a field name must
// share when the remark goes on after the name differently ("Deckungssumme 1
// es gilt …" for "Deckungssumme 1 in Tausend Währungseinheiten").
const minSharedWords = 2

// referencedDecimals returns the decimals of the earlier numeric field a
// remark refers to ("s. Erläuterung für Abschlussprovision"), 0 if the remark
// refers to none. The nearest field whose name is the start of the reference,
// or that starts with it, is meant; failing that, the one with most leading
// words in common (at least two). A reference that names no field, or two
// equally near ones, is an error: it would give 0 places without a sign.
func referencedDecimals(remark string, before []gdvdesc.Field) (int, error) {
	m := explanationRef.FindStringSubmatch(remark)
	if m == nil {
		return 0, nil
	}
	tail := strings.Fields(m[1])
	best, bestWords, tie := 0, 0, false
	for i := len(before) - 1; i >= 0; i-- {
		if before[i].Kind != catalog.Numeric {
			continue
		}
		referenceComparisons.Add(1)
		shared, nameWords := commonWords(tail, before[i].Name)
		if shared == nameWords || shared == len(tail) {
			if before[i].DecimalsDisputed {
				return 0, fmt.Errorf("the remark refers to a field whose decimals are disputed")
			}
			return before[i].Decimals, nil
		}
		switch {
		case shared > bestWords:
			best, bestWords, tie = i, shared, false
		case shared == bestWords:
			tie = true
		}
	}
	if bestWords < minSharedWords || tie {
		return 0, fmt.Errorf("the remark refers to a field the reader cannot identify")
	}
	return before[best].Decimals, nil
}

// commonWords counts how many leading words the name shares with the words of
// the tail, and how many words the name has. The names are squashed: one space
// between words. It allocates nothing, because it runs for every field before.
func commonWords(tail []string, name string) (shared, nameWords int) {
	for rest := name; rest != ""; {
		word, after, _ := strings.Cut(rest, " ")
		if shared == nameWords && shared < len(tail) && sameWord(tail[shared], word) {
			shared++
		}
		nameWords++
		rest = after
	}
	return shared, nameWords
}

// minTypoWordLen is how long a word must be to count as the same word with a
// slip of one letter: release 2018 names a field "Abschlusprovision" and refers
// to it as "Abschlussprovision". Short
// words differ in one letter on purpose ("Betrag 1", "Betrag 2").
const minTypoWordLen = 8

// sameWord reports whether two words are equal, or long and one letter apart
// (one letter missing, added or changed). It allocates nothing.
func sameWord(a, b string) bool {
	if a == b {
		return true
	}
	if len(a) < minTypoWordLen || len(b) < minTypoWordLen || len(a)-len(b) > 1 || len(b)-len(a) > 1 {
		return false
	}
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	switch {
	case len(a) > len(b):
		return a[i+1:] == b[i:]
	case len(a) < len(b):
		return a[i:] == b[i+1:]
	default:
		return a[i+1:] == b[i+1:]
	}
}

// linkedAppendix returns the number of the appendix a remark links to, 0 if it
// links to none.
func linkedAppendix(raw string) (int, error) {
	number := 0
	for _, m := range appendixLink.FindAllStringSubmatch(raw, -1) {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			return 0, fmt.Errorf("a link to an appendix has no usable number")
		}
		if number != 0 && n != number {
			return 0, fmt.Errorf("the remark links to two appendices")
		}
		number = n
	}
	return number, nil
}

// tableEntries returns the entries of the inline value table a remark ends
// in, in the order of the page.
func tableEntries(raw string) ([]catalog.Entry, error) {
	var entries []catalog.Entry
	for _, line := range lineBreak.Split(raw, -1) {
		m := tableEntry.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		text := plain(m[2])
		if text == "" {
			return nil, fmt.Errorf("an entry of a value table has no meaning")
		}
		entries = append(entries, catalog.Entry{Key: m[1], Text: text})
	}
	return entries, nil
}

// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/schroeer-haren/gdv/catalog"
)

// tableBuilder gives the value tables stable names of our own, so that nothing
// depends on technical names: an appendix table is named after
// its number ("anlage-5"), an inline table after the page, part and field
// number of its first occurrence ("0220.030/1/15"), and fields with equal
// inline entries share the table of the first. A table without entries is no
// table.
type tableBuilder struct {
	set      Set
	appendix map[int][]catalog.Entry
	inline   []catalog.TableData
	byEntry  map[string]string // contents of an inline table → its name
}

func newTableBuilder(appendix []AppendixTable, set Set) (*tableBuilder, error) {
	b := &tableBuilder{set: set, appendix: make(map[int][]catalog.Entry, len(appendix)), byEntry: map[string]string{}}
	for _, t := range appendix {
		if t.Number < 1 {
			return nil, fmt.Errorf("%w: appendix table number %d", ErrDescription, t.Number)
		}
		if _, dup := b.appendix[t.Number]; dup {
			return nil, fmt.Errorf("%w: appendix table %d is given twice", ErrDescription, t.Number)
		}
		b.appendix[t.Number] = t.Entries
	}
	return b, nil
}

// appendixName names the table of an appendix. The appendices of the statements
// share their numbers with those of the portfolio, not their contents (13 of 16
// differ), so they have a name of their own.
func (b *tableBuilder) appendixName(number int) string {
	if b.set == Statement {
		return "abrechnung-anlage-" + strconv.Itoa(number)
	}
	return "anlage-" + strconv.Itoa(number)
}

// tableOf returns the name of the value table of a field, "" if it has none.
func (b *tableBuilder) tableOf(p Part, pf *placed) (string, error) {
	f := pf.src
	if f.Appendix != 0 && len(f.Entries) != 0 {
		return "", fmt.Errorf("%w: part %s, field %d has an appendix table and entries of its own", ErrDescription, partID(p), pf.ordinal)
	}
	if f.Appendix != 0 {
		entries, ok := b.appendix[f.Appendix]
		switch {
		case !ok:
			return "", fmt.Errorf("%w: part %s, field %d references appendix table %d, which is not in the description", ErrDescription, partID(p), pf.ordinal, f.Appendix)
		case len(entries) == 0:
			return "", nil
		}
		return b.appendixName(f.Appendix), nil
	}
	if len(f.Entries) == 0 {
		return "", nil
	}
	content := entriesKey(f.Entries)
	if name, ok := b.byEntry[content]; ok {
		return name, nil
	}
	number := f.Number
	if number == 0 {
		number = pf.ordinal
	}
	name := fmt.Sprintf("%s/%d", partID(p), number)
	b.byEntry[content] = name
	b.inline = append(b.inline, catalog.TableData{Name: name, Entries: slices.Clone(f.Entries)})
	return name, nil
}

// tables returns the appendix tables by number, then the inline tables in the
// order of their first occurrence.
func (b *tableBuilder) tables() []catalog.TableData {
	numbers := make([]int, 0, len(b.appendix))
	for n, entries := range b.appendix {
		if len(entries) > 0 {
			numbers = append(numbers, n)
		}
	}
	slices.Sort(numbers)
	var out []catalog.TableData
	for _, n := range numbers {
		out = append(out, catalog.TableData{Name: b.appendixName(n), Entries: slices.Clone(b.appendix[n])})
	}
	return append(out, b.inline...)
}

// entriesKey encodes the entries unambiguously: each part is length-prefixed,
// so that no text can imitate a separator.
func entriesKey(entries []catalog.Entry) string {
	var sb strings.Builder
	for _, e := range entries {
		fmt.Fprintf(&sb, "%d:%s%d:%s", len(e.Key), e.Key, len(e.Text), e.Text)
	}
	return sb.String()
}

// SPDX-License-Identifier: MIT

// Package gdvversions reads the official version directory of the GDV
// (Versionsverzeichnis.pdf), as text made with `pdftotext -layout`.
package gdvversions

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

// ErrFormat means the text is not a version directory.
var ErrFormat = errors.New("gdvversions: unexpected text")

const maxBytes = 1 << 20

// Table is the directory: the dates of the releases, oldest first, and one
// row per row of the directory.
type Table struct {
	Dates []string // ISO dates
	Rows  []Row
}

// Row is a row: a record type with the version it had in each release.
type Row struct {
	RecordType string
	// Line is the line of business of the nearest row above that names one,
	// "" before the first.
	Line string
	// Subtype is the value of the "Wagnisart" column of life, health and
	// building savings ("13" for "1 und 3"), of the row or the row above;
	// Part is the "Baustein" column of such a row ("bezugsrechte"), lower case.
	// Both are "" for the other rows.
	Subtype, Part string
	// Versions has one entry per date; "" where the release has none.
	Versions []string
	// words are the words of the row before its first version (Parse works the
	// subtype and the part out of them).
	words []string
}

var (
	dateToken    = regexp.MustCompile(`\b(\d\d)\.(\d\d)\.(\d{4})\b`)
	versionToken = regexp.MustCompile(`\d*\.\d+`)
	recordType   = regexp.MustCompile(`^ {0,2}(\d{4})(?:\s|$)`)
	lineToken    = regexp.MustCompile(`^\d{3}$`)
)

// Parse reads the text of the directory. The columns of a page are found from
// the positions of its versions: the versions of one release end at the same
// place, and the newest release is the one on the right, so a page that has no
// version in the oldest columns still reads right.
func Parse(text string) (Table, error) {
	if len(text) > maxBytes {
		return Table{}, fmt.Errorf("%w: more than %d bytes", ErrFormat, maxBytes)
	}
	t, pages, err := split(text)
	if err != nil {
		return Table{}, err
	}
	var ctx context
	for _, rows := range pages {
		out, err := columns(rows, len(t.Dates))
		if err != nil {
			return Table{}, err
		}
		for _, r := range out {
			t.Rows = append(t.Rows, ctx.apply(r))
		}
	}
	if len(t.Rows) == 0 {
		return Table{}, fmt.Errorf("%w: no rows", ErrFormat)
	}
	return t, nil
}

// SubtypeLines are the lines whose records 0220 and 0221 the directory lists
// per subtype ("Wagnisart") and part ("Baustein"): life, health, building
// savings.
var SubtypeLines = []string{"010", "020", "580"}

// context is what a row inherits from the rows above it: the line (a row that
// names a line starts it), and for the lines with subtypes the subtype.
type context struct{ line, subtype string }

// apply gives the row its line, subtype and part. A row of the type 0210 is the
// first of a section: without a line code its line is unknown ("") until the
// next code, not the one of the section above.
func (c *context) apply(r Row) Row {
	words, named := r.words, r.Line != ""
	r.words = nil
	switch {
	case r.Line != "":
		c.line, c.subtype = r.Line, ""
	case r.RecordType == "0210":
		c.line, c.subtype = "", ""
	}
	r.Line = c.line
	if r.RecordType != "0220" && r.RecordType != "0221" || !slices.Contains(SubtypeLines, c.line) || named {
		return r
	}
	var digits, text []string
	for _, w := range words {
		switch {
		case len(w) == 1 && w[0] >= '0' && w[0] <= '9':
			digits = append(digits, w)
		case w != "und":
			text = append(text, strings.ToLower(w))
		}
	}
	if len(digits) > 0 {
		c.subtype = strings.Join(digits, "")
	}
	r.Subtype, r.Part = c.subtype, strings.Join(text, " ")
	return r
}

// split reads the dates and cuts the rows into pages: a "Stand" line starts one.
func split(text string) (Table, [][]rawRow, error) {
	var t Table
	pages := [][]rawRow{nil}
	for _, l := range strings.Split(text, "\n") {
		switch {
		case strings.Contains(l, "Stand:"):
			pages = append(pages, nil)
		case strings.HasPrefix(l, "Satzart") && dateToken.MatchString(l):
			dates, err := parseDates(l)
			if err != nil {
				return Table{}, nil, err
			}
			t.Dates = dates
		default:
			if r, ok := parseRow(l); ok {
				pages[len(pages)-1] = append(pages[len(pages)-1], r)
			}
		}
	}
	if len(t.Dates) == 0 {
		return Table{}, nil, fmt.Errorf("%w: no row of dates", ErrFormat)
	}
	return t, pages, nil
}

func parseDates(l string) ([]string, error) {
	var out []string
	for _, m := range dateToken.FindAllStringSubmatch(l, -1) {
		d, err := time.Parse("02.01.2006", m[0])
		if err != nil {
			return nil, fmt.Errorf("%w: a date of the header is none", ErrFormat)
		}
		out = append(out, d.Format(time.DateOnly))
	}
	return out, nil
}

// rawRow is a row with the end position of each of its versions.
type rawRow struct {
	recordType, line string
	// words are the words of the row before its first version, without the
	// record type and the line code.
	words    []string
	versions []string
	ends     []int
}

// parseRow reads a line of the directory: a row begins with a record type; a
// line that has versions and no other text is a row whose record type the text
// layer lost.
func parseRow(l string) (rawRow, bool) {
	var r rawRow
	rest := l
	if m := recordType.FindStringSubmatch(l); m != nil {
		r.recordType, rest = m[1], l[len(m[0]):]
	}
	for _, v := range versionToken.FindAllStringIndex(l, -1) {
		if (v[0] > 0 && l[v[0]-1] != ' ') || (v[1] < len(l) && l[v[1]] != ' ') {
			continue // part of a longer word
		}
		r.versions = append(r.versions, l[v[0]:v[1]])
		r.ends = append(r.ends, v[1])
	}
	if len(r.ends) > 0 {
		rest = l[min(len(l), len(l)-len(rest)) : r.ends[0]-len(r.versions[0])]
	}
	r.words = strings.Fields(rest)
	if r.recordType == "" && (len(r.words) > 0 || len(r.versions) == 0) {
		return rawRow{}, false
	}
	if i := slices.IndexFunc(r.words, func(w string) bool { return lineToken.MatchString(w) }); i >= 0 {
		r.line = r.words[i]
		r.words = slices.Delete(r.words, i, i+1)
	}
	return r, true
}

// columns puts the versions of the rows of one page into the columns of the
// dates, counted from the right. The ends of the versions of one column lie
// within a character of each other; a series of ends each one apart is one column.
func columns(rows []rawRow, n int) ([]Row, error) {
	var ends []int
	for _, r := range rows {
		ends = append(ends, r.ends...)
	}
	slices.Sort(ends)
	type span struct{ lo, hi int }
	var cols []span
	for i, e := range ends {
		if i > 0 && e-ends[i-1] <= 1 {
			cols[len(cols)-1].hi = e
			continue
		}
		cols = append(cols, span{e, e})
	}
	if len(cols) > n {
		return nil, fmt.Errorf("%w: a page has %d columns of versions, the header %d dates", ErrFormat, len(cols), n)
	}
	out := make([]Row, 0, len(rows))
	for _, r := range rows {
		row := Row{RecordType: r.recordType, Line: r.line, Versions: make([]string, n), words: r.words}
		for i, e := range r.ends {
			c := slices.IndexFunc(cols, func(x span) bool { return e >= x.lo && e <= x.hi })
			row.Versions[n-len(cols)+c] = r.versions[i]
		}
		out = append(out, row)
	}
	return out, nil
}

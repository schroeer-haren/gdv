// SPDX-License-Identifier: MIT

package gdvhtml

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
)

// linesAppendix is the number of the appendix that is the directory of the
// lines of business ("Spartenverzeichnis", Anlage 1).
const linesAppendix = 1

var (
	appendixFile  = regexp.MustCompile(`^anl(\d+)\.htm$`)
	menuTitle     = titleWithDate("Anlagen")
	appendixLabel = regexp.MustCompile(`^Nummer:\s*(\d+)\b`)
)

// menuEntry is a row of the menu of the appendices (anlmenue.html).
type menuEntry struct {
	file   string
	number int
	title  string
}

// parseMenu reads the menu of the appendices: the date of the release and one
// entry per appendix page.
func parseMenu(page, src string) (stand string, entries []menuEntry, err error) {
	rows, err := tableRows(page, src)
	if err != nil {
		return "", nil, err
	}
	stand = releaseDate(src, menuTitle)
	seen := map[string]bool{}
	for n, r := range rows {
		if len(r) < 2 || !numberOnly.MatchString(r[0].text) {
			continue
		}
		// the link is in the cell of the number, or release 2005 in the cell of the title
		m := linkTarget.FindStringSubmatch(r[0].raw)
		if m == nil {
			m = linkTarget.FindStringSubmatch(r[1].raw)
		}
		if m == nil {
			return "", nil, fmt.Errorf("%w: page %s, row %d: an appendix without a link", ErrFormat, page, n+1)
		}
		fm := appendixFile.FindStringSubmatch(m[1])
		switch {
		case fm == nil:
			return "", nil, fmt.Errorf("%w: page %s, row %d: the link is to no appendix page", ErrFormat, page, n+1)
		case seen[m[1]]:
			return "", nil, fmt.Errorf("%w: page %s, row %d: a page listed a second time", ErrFormat, page, n+1)
		case fm[1] != r[0].text:
			return "", nil, fmt.Errorf("%w: page %s, row %d: the number differs from the link", ErrFormat, page, n+1)
		}
		seen[m[1]] = true
		n, _ := strconv.Atoi(r[0].text)
		entries = append(entries, menuEntry{file: m[1], number: n, title: r[1].text})
	}
	if stand == "" {
		return "", nil, fmt.Errorf("%w: page %s has no release date", ErrFormat, page)
	}
	return stand, entries, nil
}

// appendixRow is a row of the table of an appendix: key, meaning and group.
type appendixRow struct {
	key, text, group string
}

// appendixPage is what one appendix page holds; number is 0 until the page
// says one (the appendices are numbered from 1).
type appendixPage struct {
	number int
	title  string
	stand  string
	rows   []appendixRow
}

// parseAppendixPage reads an appendix page. A row without any text (a
// damaged cell in an empty row) is no entry, nor is the footer.
func parseAppendixPage(page, src string) (appendixPage, error) {
	rows, err := tableRows(page, src)
	if err != nil {
		return appendixPage{}, err
	}
	ap := appendixPage{}
	inTable := false
	for i, r := range rows {
		switch {
		case len(r) == 3 && r[0].text == "Ausprägung":
			inTable = true
		case !inTable:
			ap.header(r)
		case len(r) == 3:
			if row := (appendixRow{r[0].text, r[1].text, r[2].text}); row != (appendixRow{}) {
				ap.rows = append(ap.rows, row)
			}
		case isPageFooter(r):
		default:
			return appendixPage{}, fmt.Errorf("%w: page %s, row %d: the row has a shape the reader does not know", ErrFormat, page, i+1)
		}
	}
	if ap.number < 1 || ap.title == "" || ap.stand == "" || !inTable {
		return appendixPage{}, fmt.Errorf("%w: page %s has no title, number, date or table", ErrFormat, page)
	}
	return ap, nil
}

// header takes title, number and date from a row of the header block. The date
// is in the cell that says "Stand:", wherever it is (release 2005 has it in a
// row of its own); the title is headed by "Bezeichnung:", or "Anlage:" in
// release 2005.
func (ap *appendixPage) header(r []cell) {
	if len(r) == 3 && (r[0].text == "Bezeichnung:" || r[0].text == "Anlage:") {
		ap.title = r[1].text
		if m := appendixLabel.FindStringSubmatch(r[2].text); m != nil {
			ap.number, _ = strconv.Atoi(m[1])
		}
	}
	for _, c := range r {
		if v, ok := value(c, "Stand:"); ok {
			ap.stand = v
		}
	}
}

// table returns the appendix as a value table.
func (ap appendixPage) table() gdvdesc.AppendixTable {
	t := gdvdesc.AppendixTable{Number: ap.number}
	for _, r := range ap.rows {
		t.Entries = append(t.Entries, catalog.Entry{Key: r.key, Text: r.text})
	}
	return t
}

// lines returns the rows of the directory of the lines of business.
func (ap appendixPage) lines(page string) ([]gdvdesc.LineEntry, error) {
	var out []gdvdesc.LineEntry
	for i, r := range ap.rows {
		if len(r.key) != wire.LineOfBusinessLen || !numberOnly.MatchString(r.key) {
			return nil, fmt.Errorf("%w: page %s, entry %d: the key is not a line of business", ErrFormat, page, i+1)
		}
		out = append(out, gdvdesc.LineEntry{Code: r.key, Name: r.text, Group: r.group, Page: page})
	}
	return out, nil
}

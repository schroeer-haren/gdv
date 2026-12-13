// SPDX-License-Identifier: MIT

package gdvhtml

import (
	"errors"
	"fmt"
	"html"
	"regexp"
	"strings"
	"unicode/utf8"
)

// ErrFormat means a page does not have the structure the reader relies on. The
// error names the page and the place, never the text found there.
var ErrFormat = errors.New("gdvhtml: unexpected page structure")

// The tables are scanned with patterns instead of an HTML parser: the pages
// are generated, regular and partly damaged (an empty cell is written as
// `<td WIDTH="47%"../../td>`, which no parser reads as a cell end), and the
// scan has no dependency.
var (
	bodyStart = regexp.MustCompile(`(?i)<body\b`)
	rowStart  = regexp.MustCompile(`(?i)<tr\b`)
	cellStart = regexp.MustCompile(`(?i)<td\b[^>]*>`)
	cellEnd   = regexp.MustCompile(`(?i)</t[dr]\b|</table\b`)
	anyTag    = regexp.MustCompile(`<[^>]*>`)
	// comment is an HTML comment. Release 2009 hides two rows of the footer in
	// comments on every page; later releases have none that holds a row.
	comment = regexp.MustCompile(`(?s)<!--.*?-->`)
)

// titleWithDate matches the title of an index page, "<what> im Release
// 16.02.2005", in the element of class titelweiss: a cell of a table (releases
// 2007 and later) or a paragraph between two tables (release 2005).
func titleWithDate(what string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)class="titelweiss"[^>]*>\s*` + what + `\s+im\s+Release\s+(\d\d\.\d\d\.\d{4})\s*<`)
}

// releaseDate returns the date of the release that the title of an index page
// names, "" if the page has none (a title in a comment does not count).
func releaseDate(src string, title *regexp.Regexp) string {
	if m := title.FindStringSubmatch(comment.ReplaceAllString(src, "")); m != nil {
		return m[1]
	}
	return ""
}

// cell is one table cell: its HTML without the closing tag, and its text with
// the tags removed, entities decoded and white space collapsed.
type cell struct {
	raw  string
	text string
}

// squash collapses runs of white space, including the no-break space.
func squash(s string) string { return strings.Join(strings.Fields(s), " ") }

// plain turns HTML into text.
func plain(raw string) string {
	return squash(html.UnescapeString(anyTag.ReplaceAllString(raw, " ")))
}

// charsetDeclaration is what every page of release 2023 declares in its meta
// tag.
var charsetDeclaration = regexp.MustCompile(`(?i)charset\s*=\s*ISO-8859-1\b`)

// decode turns a page into UTF-8. The pages are ISO-8859-1: all 233 of release
// 2023 declare it, none holds a byte from 0x80 to 0x9F (where windows-1252
// differs) and none is valid UTF-8 with letters outside ASCII. A page that is
// not so has changed its encoding, and reading it as ISO-8859-1 anyway would
// turn its letters into other ones without a sign.
func decode(page string, raw []byte) (string, error) {
	bad := func(why string) (string, error) {
		return "", fmt.Errorf("%w: page %s %s", ErrFormat, page, why)
	}
	if !charsetDeclaration.Match(raw) {
		return bad("does not declare ISO-8859-1")
	}
	ascii := true
	for _, b := range raw {
		if b < 0x80 {
			continue
		}
		if b <= 0x9f {
			return bad("has a control character of ISO-8859-1 (another encoding?)")
		}
		ascii = false
	}
	if !ascii && utf8.Valid(raw) {
		return bad("is UTF-8 but declares ISO-8859-1")
	}
	// ISO-8859-1 is the first 256 code points of Unicode
	runes := make([]rune, len(raw))
	for i, b := range raw {
		runes[i] = rune(b)
	}
	return string(runes), nil
}

// tableRows returns the rows of the tables in the body, each as its cells.
func tableRows(page, src string) ([][]cell, error) {
	loc := bodyStart.FindStringIndex(src)
	if loc == nil {
		return nil, fmt.Errorf("%w: page %s has no body", ErrFormat, page)
	}
	body := comment.ReplaceAllString(src[loc[0]:], "")
	if strings.Contains(body, "<!--") {
		return nil, fmt.Errorf("%w: page %s has a comment that is never closed", ErrFormat, page)
	}
	var rows [][]cell
	for _, tr := range rowStart.Split(body, -1)[1:] {
		var cells []cell
		for _, td := range cellStart.Split(tr, -1)[1:] {
			if end := cellEnd.FindStringIndex(td); end != nil {
				td = td[:end[0]]
			}
			cells = append(cells, cell{raw: td, text: plain(td)})
		}
		rows = append(rows, cells)
	}
	return rows, nil
}

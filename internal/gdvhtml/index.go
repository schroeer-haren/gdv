// SPDX-License-Identifier: MIT

package gdvhtml

import (
	"fmt"
	"regexp"
	"strings"
)

// indexEntry is a row of the index of record types (samenue.html).
type indexEntry struct {
	file    string
	code    string
	title   string
	version string
}

var (
	linkTarget = regexp.MustCompile(`(?i)href="([^"]+)"`)
	// recordFile is the name of a record page; the index must not point
	// anywhere else.
	recordFile   = regexp.MustCompile(`^ds[0-9.]+\.htm$`)
	releaseTitle = titleWithDate("Satzarten")
)

// parseIndex reads the index of record types: the date of the release and one
// entry per record page.
func parseIndex(page, src string) (stand string, entries []indexEntry, err error) {
	rows, err := tableRows(page, src)
	if err != nil {
		return "", nil, err
	}
	stand = releaseDate(src, releaseTitle)
	seen := map[string]bool{}
	for n, r := range rows {
		if len(r) < 3 || !satzartAddress.MatchString(r[0].text) {
			continue
		}
		m := linkTarget.FindStringSubmatch(r[0].raw)
		switch {
		case m == nil:
			return "", nil, fmt.Errorf("%w: page %s, row %d: a record type without a link", ErrFormat, page, n+1)
		case !recordFile.MatchString(m[1]):
			return "", nil, fmt.Errorf("%w: page %s, row %d: the link is to no record page", ErrFormat, page, n+1)
		case seen[m[1]]:
			return "", nil, fmt.Errorf("%w: page %s, row %d: a page listed a second time", ErrFormat, page, n+1)
		}
		seen[m[1]] = true
		entries = append(entries, indexEntry{file: m[1], code: r[0].text, title: r[1].text, version: r[2].text})
	}
	if stand == "" || len(entries) == 0 {
		return "", nil, fmt.Errorf("%w: page %s has no release date or lists no record page", ErrFormat, page)
	}
	return stand, entries, nil
}

// agreesWith checks the page against its row of the index: the two are
// generated from one source, so a difference means one of them is not the
// release the other describes.
func (rp recordPage) agreesWith(e indexEntry, stand string) error {
	switch {
	case !addressAgrees(rp.satzart, e.code) || e.file != "ds"+e.code+".htm":
		return fmt.Errorf("%w: page %s: its address differs from the index or from its file name", ErrFormat, e.file)
	case rp.version != e.version:
		return fmt.Errorf("%w: page %s: its version differs from the index", ErrFormat, e.file)
	case rp.title != e.title:
		return fmt.Errorf("%w: page %s: its title differs from the index", ErrFormat, e.file)
	case rp.stand != stand:
		return fmt.Errorf("%w: page %s: its date differs from the release of the index", ErrFormat, e.file)
	}
	return nil
}

// addressAgrees compares the address a page heads itself with and the one of
// its row in the index. They are equal, except that a page of release 2018
// may leave out the group of parts that the index and the file name add
// ("0220.010.13" for "0220.010.13.1").
func addressAgrees(page, code string) bool {
	rest, ok := strings.CutPrefix(code, page+".")
	return page == code || (ok && numberOnly.MatchString(rest))
}

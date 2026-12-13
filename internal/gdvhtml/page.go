// SPDX-License-Identifier: MIT

package gdvhtml

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
)

var (
	partTitle = regexp.MustCompile(`^Teildatensatz (\d)$`)
	// satzartAddress is the address of a page: record type, line of business,
	// subtype and the first part the page holds ("0220.010.13.1").
	satzartAddress = regexp.MustCompile(`^(\d{4})(?:\.(\d{3})(?:\.(\d+)(?:\.\d+)?)?)?$`)
	versionNumber  = regexp.MustCompile(`^\d+\.\d+$`)
	numberOnly     = regexp.MustCompile(`^\d+$`)
)

const (
	// groupMarker precedes the name of a field that belongs to a group heading,
	// once per level ("- - Vorzeichen"); the catalog has the names
	// without it.
	groupMarker = "- "
)

// recordPage is what one record page holds.
type recordPage struct {
	satzart string
	title   string
	version string
	stand   string
	parts   []gdvdesc.Part
	slots   []gdvdesc.Slot
}

// value returns the text after label in a cell ("Satzart: 0210.130").
func value(c cell, label string) (string, bool) {
	rest, ok := strings.CutPrefix(c.text, label)
	return strings.TrimSpace(rest), ok
}

// pageHeader reads title, address and version from the header rows, which
// come before the first part.
func pageHeader(page string, rows [][]cell) (title, satzart, version, stand string, err error) {
	for _, r := range rows {
		for i, c := range r {
			// release 2005 heads the title with "Abschnitt:"
			_, isTitle := value(c, "Bezeichnung:")
			if _, section := value(c, "Abschnitt:"); (isTitle || section) && i+1 < len(r) {
				title = r[i+1].text
			}
			if v, ok := value(c, "Satzart:"); ok {
				satzart = v
			}
			if v, ok := value(c, "Version:"); ok {
				version = v
			}
			if v, ok := value(c, "Stand:"); ok {
				stand = v
			}
		}
	}
	if title == "" || !satzartAddress.MatchString(satzart) || !versionNumber.MatchString(version) || stand == "" {
		return "", "", "", "", fmt.Errorf("%w: page %s has no title, address, version or date in its header", ErrFormat, page)
	}
	return title, satzart, version, stand, nil
}

// pageParser reads the rows of a record page one by one.
type pageParser struct {
	page    string
	base    gdvdesc.Part // what every part of the page shares
	rp      recordPage
	heading string // the group heading above the current row, "" at the start of a part
	// seen holds the numbers of the fields of the current part
	seen map[int]bool
}

// parseRecordPage reads a record page.
func parseRecordPage(page, src string) (recordPage, error) {
	rows, err := tableRows(page, src)
	if err != nil {
		return recordPage{}, err
	}
	title, satzart, version, stand, err := pageHeader(page, rows)
	if err != nil {
		return recordPage{}, err
	}
	m := satzartAddress.FindStringSubmatch(satzart)
	pp := &pageParser{
		page: page,
		base: gdvdesc.Part{RecordType: m[1], Line: m[2], Subtype: m[3], Version: version, Title: title, Page: page},
		rp:   recordPage{satzart: satzart, title: title, version: version, stand: stand},
	}
	for i, r := range rows {
		if err := pp.row(r, i+1); err != nil {
			return recordPage{}, err
		}
	}
	if len(pp.rp.parts) == 0 {
		return recordPage{}, fmt.Errorf("%w: page %s has no part", ErrFormat, page)
	}
	last := pp.current()
	if len(last.Fields) == 0 {
		return recordPage{}, pp.fail(last.Number, len(rows), "the part has no fields")
	}
	if err := pp.inNumberOrder(last, len(rows)); err != nil {
		return recordPage{}, err
	}
	return pp.rp, nil
}

func (pp *pageParser) fail(part string, row int, why string) error {
	return fmt.Errorf("%w: page %s, part %s, row %d: %s", ErrFormat, pp.page, part, row, why)
}

// current returns the part being read, nil before the first.
func (pp *pageParser) current() *gdvdesc.Part {
	if len(pp.rp.parts) == 0 {
		return nil
	}
	return &pp.rp.parts[len(pp.rp.parts)-1]
}

// row reads the n-th row of the page.
func (pp *pageParser) row(r []cell, n int) error {
	cur := pp.current()
	switch {
	// release 2015 heads a part with one cell, the later ones with two (the second
	// links to the other parts)
	case (len(r) == 1 || len(r) == 2) && partTitle.MatchString(r[0].text):
		return pp.startPart(partTitle.FindStringSubmatch(r[0].text)[1], n)
	case cur == nil:
		return nil // the header of the page
	case len(r) == 6 && numberOnly.MatchString(r[0].text):
		return pp.addField(cur, r, n)
	case len(r) == 3 && r[0].text == "", isSixCellHeading(r):
		pp.heading = r[1].text
	case len(r) == 6 && r[0].text == "Nr.", isPageFooter(r):
		// column titles, the footer
	default:
		return pp.fail(cur.Number, n, "the row has a shape the reader does not know")
	}
	return nil
}

func (pp *pageParser) startPart(number string, n int) error {
	if cur := pp.current(); cur != nil {
		switch {
		case number <= cur.Number:
			return pp.fail(number, n, "the parts are not in ascending order")
		case len(cur.Fields) == 0:
			return pp.fail(cur.Number, n, "the part has no fields")
		}
		if err := pp.inNumberOrder(cur, n); err != nil {
			return err
		}
	}
	p := pp.base
	p.Number = number
	pp.rp.parts = append(pp.rp.parts, p)
	pp.heading = ""
	pp.seen = map[int]bool{}
	return nil
}

// inNumberOrder puts the rows of a finished part in the order of their numbers
// (gdvdesc.InNumberOrder).
func (pp *pageParser) inNumberOrder(p *gdvdesc.Part, n int) error {
	if !gdvdesc.InNumberOrder(p.Fields, func(f gdvdesc.Field) gdvdesc.Field { return f }) {
		return pp.fail(p.Number, n, "the rows are not in the order of their numbers, and their addresses do not follow the numbers")
	}
	return nil
}

func (pp *pageParser) addField(cur *gdvdesc.Part, r []cell, n int) error {
	if len(cur.Fields) >= maxFields {
		return pp.fail(cur.Number, n, "the part has more fields than a record has bytes")
	}
	f, err := newField(r)
	if err != nil {
		return pp.fail(cur.Number, n, err.Error())
	}
	// a part starts at 1; release 2018 skips one number in seven parts, the
	// numbers still ascend; a number never repeats, and release 2007 lists one
	// row too early (inNumberOrder)
	if pp.seen[f.Number] || f.Number < 1 || (len(cur.Fields) == 0 && f.Number != 1) {
		return pp.fail(cur.Number, n, "the field numbers repeat or do not start at 1")
	}
	pp.seen[f.Number] = true
	if err := finish(&f, cur.Fields); err != nil {
		return pp.fail(cur.Number, n, err.Error())
	}
	cur.Fields = append(cur.Fields, f)
	if pp.base.RecordType == headerRecordType && gdvdesc.IsSlot(f, strings.HasPrefix(r[1].text, groupMarker)) {
		pp.rp.slots = append(pp.rp.slots, newSlot(pp.page, cur.Number, pp.heading, f))
	}
	return nil
}

// isSixCellHeading reports whether the row is a group row as release 2005 writes
// it: six cells, of which the number, the representation, the length and the
// address are empty.
func isSixCellHeading(r []cell) bool {
	return len(r) == 6 && r[0].text == "" && r[2].text == "" && r[3].text == "" && r[4].text == ""
}

// isPageFooter reports whether the row belongs to the footer of the page: one
// cell, or two without text (the table of images).
func isPageFooter(r []cell) bool {
	return len(r) == 1 || (len(r) == 2 && r[0].text == "" && r[1].text == "")
}

// headerRecordType is the record type of the header page, whose rows below a
// group heading ("- " in front of the name) and whose rows of three bytes (the
// plain rows of release 2013) are the slots for the versions of the other
// record types.
const headerRecordType = "0001"

// maxFields is the most fields a part can have: every field has a byte.
const maxFields = catalog.RecordLen

// newSlot makes the slot of a row of the header page. The name of the row says
// which record type (and line of business) the version is for: "Satzart 0210
// 050", "Fondsdatensatz - Leben 0230". Every slot keeps its text.
func newSlot(page, part, heading string, f gdvdesc.Field) gdvdesc.Slot {
	s := gdvdesc.Slot{Part: part, Pos: f.Pos, Name: f.Name, Heading: heading, Page: page}
	words := strings.Fields(f.Name)
	for i, w := range words {
		if len(w) == wire.RecordTypeLen && numberOnly.MatchString(w) {
			s.RecordType = w
			if i+1 < len(words) && len(words[i+1]) == wire.LineOfBusinessLen && numberOnly.MatchString(words[i+1]) {
				s.Line = words[i+1]
			}
			return s
		}
	}
	return s
}

// newField reads a row of six cells: number, name, AN or N, length, address
// and remark.
func newField(r []cell) (gdvdesc.Field, error) {
	number, err := strconv.Atoi(r[0].text)
	if err != nil {
		return gdvdesc.Field{}, fmt.Errorf("the number is not a number")
	}
	length, err := strconv.Atoi(r[3].text)
	if err != nil {
		return gdvdesc.Field{}, fmt.Errorf("the length is not a number")
	}
	pos, err := strconv.Atoi(r[4].text)
	if err != nil {
		return gdvdesc.Field{}, fmt.Errorf("the address is not a number")
	}
	var kind catalog.Kind
	switch r[2].text {
	case "AN":
		kind = catalog.Alphanumeric
	case "N":
		kind = catalog.Numeric
	default:
		return gdvdesc.Field{}, fmt.Errorf("the representation is neither AN nor N")
	}
	name := r[1].text
	for strings.HasPrefix(name, groupMarker) {
		name = name[len(groupMarker):]
	}
	remark := r[5].text
	appendix, err := linkedAppendix(r[5].raw)
	if err != nil {
		return gdvdesc.Field{}, err
	}
	entries, err := tableEntries(r[5].raw)
	if err != nil {
		return gdvdesc.Field{}, err
	}
	return gdvdesc.Field{
		Number: number, Name: name, Kind: kind, Pos: pos, Len: length, Remark: remark,
		Placeholder: gdvdesc.IsFiller(name, remark),
		Appendix:    appendix, Entries: entries,
	}, nil
}

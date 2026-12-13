// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"errors"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/internal/wire"

	"golang.org/x/text/encoding/charmap"

	"github.com/schroeer-haren/gdv/catalog"
)

// The tests in this file check every supplement against the official pages
// that ./dev.sh catalog keeps in the cache: invented descriptions only show
// that the code does what we assumed, not that the pages say it. Nothing of
// the pages is copied into the repository. The tests read the pages with a
// small reader of their own, just enough for the rows the supplements need.

// cachedPages returns the directory of the HTML pages of release 2023. Without
// them the test is skipped, unless GDV_REQUIRE=1 (set by ./dev.sh check when
// the catalog is there) makes that a failure.
func cachedPages(t *testing.T) string {
	t.Helper()
	data := os.Getenv("GDV_DATA")
	if data == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			t.Fatal(err)
		}
		data = filepath.Join(home, ".cache", "gdv")
	}
	dir := filepath.Join(data, "source", "rel2023")
	if _, err := os.Stat(filepath.Join(dir, "anl1.htm")); err != nil {
		if os.Getenv("GDV_REQUIRE") == "1" {
			t.Fatalf("the official pages are missing (./dev.sh catalog): %v", err)
		}
		t.Skipf("the official pages are missing (./dev.sh catalog): %v", err)
	}
	return dir
}

var (
	rowStart  = regexp.MustCompile(`(?i)<tr\b`)
	cellStart = regexp.MustCompile(`(?i)<td\b[^>]*>`)
	anyTag    = regexp.MustCompile(`<[^>]*>`)
	partTitle = regexp.MustCompile(`^Teildatensatz (\d)$`)
)

// pageRow is a row of a table of a page: the part ("Teildatensatz") it belongs
// to and the text of its cells.
type pageRow struct {
	part  string
	cells []string
}

// page is what the tests need of an official page.
type page struct {
	name  string // "ds0220.051.htm"
	title string // the text after "Bezeichnung:"
	text  string // the text of the whole page
	rows  []pageRow
}

// plainText turns HTML into text with entities decoded and white space
// collapsed.
func plainText(s string) string { return squash(html.UnescapeString(anyTag.ReplaceAllString(s, " "))) }

func readPage(t *testing.T, dir, name string) page {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	b, err := charmap.ISO8859_1.NewDecoder().Bytes(raw)
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	pg := page{name: name, text: plainText(src)}
	part := ""
	for _, tr := range rowStart.Split(src, -1)[1:] {
		var cells []string
		for _, td := range cellStart.Split(tr, -1)[1:] {
			cells = append(cells, plainText(td))
		}
		switch {
		case len(cells) == 0:
		case partTitle.MatchString(cells[0]):
			part = partTitle.FindStringSubmatch(cells[0])[1]
		case cells[0] == "Bezeichnung:" && len(cells) > 1:
			pg.title = cells[1]
		default:
			pg.rows = append(pg.rows, pageRow{part: part, cells: cells})
		}
	}
	return pg
}

// fieldRow returns the row as a field if it is one: number, name, AN/N,
// length, address, remark.
func fieldRow(r pageRow) (Field, bool) {
	if len(r.cells) != 6 {
		return Field{}, false
	}
	number, err1 := strconv.Atoi(r.cells[0])
	length, err2 := strconv.Atoi(r.cells[3])
	pos, err3 := strconv.Atoi(r.cells[4])
	if err1 != nil || err2 != nil || err3 != nil {
		return Field{}, false
	}
	kind := catalog.Alphanumeric
	if r.cells[2] == "N" {
		kind = catalog.Numeric
	}
	return Field{Number: number, Name: r.cells[1], Kind: kind, Pos: pos, Len: length, Remark: r.cells[5]}, true
}

// pagePart is a part without number, title and fields that says which page
// it comes from. The address of the page names record type, line and
// subtype: ds0220.010.13.1.htm is 0220, line 010, subtype 13.
func pagePart(name string) Part {
	address := strings.Split(strings.TrimSuffix(strings.TrimPrefix(name, "ds"), ".htm"), ".")
	p := Part{RecordType: address[0], Page: name}
	if len(address) > 1 {
		p.Line = address[1]
	}
	if len(address) > 2 {
		p.Subtype = address[2]
	}
	return p
}

// pageParts reads the parts of a record page.
func pageParts(t *testing.T, dir, name string) []Part {
	t.Helper()
	pg := readPage(t, dir, name)
	base := pagePart(name)
	base.Title = pg.title
	var parts []Part
	for _, r := range pg.rows {
		f, ok := fieldRow(r)
		if !ok {
			continue
		}
		if len(parts) == 0 || parts[len(parts)-1].Number != r.part {
			p := base
			p.Number = r.part
			parts = append(parts, p)
		}
		parts[len(parts)-1].Fields = append(parts[len(parts)-1].Fields, f)
	}
	if len(parts) == 0 {
		t.Fatalf("%s: no parts read", name)
	}
	return parts
}

// pagesMatching reads the parts of every page that matches one of the
// patterns.
func pagesMatching(t *testing.T, dir string, patterns ...string) []Part {
	t.Helper()
	var parts []Part
	for _, pattern := range patterns {
		names, err := filepath.Glob(filepath.Join(dir, pattern))
		if err != nil || len(names) == 0 {
			t.Fatalf("no page matches %s (err %v)", pattern, err)
		}
		for _, name := range names {
			parts = append(parts, pageParts(t, dir, filepath.Base(name))...)
		}
	}
	return parts
}

func TestSupplementsOfPartsHoldOnTheOfficialPages(t *testing.T) {
	dir := cachedPages(t)
	parts := pagesMatching(t, dir,
		"ds0220.010.*.htm", "ds0221.010.*.htm", "ds0220.020.*.htm", "ds0220.580.*.htm", // S1
		"ds0220.030.htm", "ds0221.030.htm", // S2, S4
		"ds0500.htm", "ds0220.140.htm", // S3
		"ds0220.051.htm", "ds0221.051.htm", // S7
		"ds0001.htm", // S12
	)
	all := newSupplements()
	s := &supplements{subtypes: all.subtypes, weak: all.weak, splits: all.splits}
	// build fails if a rule finds its part without the evidence, or finds no
	// part at all.
	data, err := build(Description{Parts: parts}, s)
	if err != nil {
		t.Fatal(err)
	}
	// The period of the header is two dates of 8 bytes.
	headers := 0
	for _, l := range data.Layouts {
		if l.RecordType != "0001" || l.Part != "1" {
			continue
		}
		headers++
		got := fieldsAt(l, 70, 85)
		if len(got) != 2 || got[0].Len != 8 || got[1].Len != 8 || got[0].Pos != 70 || got[1].Pos != 78 || got[0].Kind != catalog.Date || got[1].Kind != catalog.Date {
			t.Errorf("0001/1 at 70: %+v", got)
		}
	}
	if headers != 1 {
		t.Errorf("%d layouts of 0001/1, want 1", headers)
	}
	// The split amounts are numbers of the stated width.
	for _, tt := range []struct {
		recordType string
		pos, width int
	}{{"0220", 73, 9}, {"0221", 43, 14}} {
		l := find(t, data, tt.recordType, "051", "1")
		for k := range 3 {
			got := fieldsAt(l, tt.pos+k*tt.width, tt.pos+k*tt.width)
			if len(got) != 1 || got[0].Len != tt.width || got[0].Kind != catalog.Numeric {
				t.Errorf("%s.051/1 at %d: %+v", tt.recordType, tt.pos+k*tt.width, got)
			}
		}
	}
}

func TestSupplementLineGroupsHoldOnTheOfficialPages(t *testing.T) {
	dir := cachedPages(t)
	pg := readPage(t, dir, "anl1.htm")
	var entries []LineEntry
	for _, r := range pg.rows {
		if len(r.cells) == 3 && len(r.cells[0]) == wire.LineOfBusinessLen {
			if _, err := strconv.Atoi(r.cells[0]); err == nil {
				entries = append(entries, LineEntry{Code: r.cells[0], Name: r.cells[1], Group: r.cells[2], Page: pg.name})
			}
		}
	}
	s := newSupplements()
	// lines fails on a text the table does not know, on a row of the table no
	// line carries, and on a target line with another name.
	if _, err := s.lines(entries, nil); err != nil {
		t.Fatal(err)
	}
	for i, r := range s.groups {
		if r.note != "" && !containsPhrase(pg.text, r.note) {
			t.Errorf("group text %d: the note it relies on is not on %s", i+1, pg.name)
		}
	}
}

// headerSlots reads the version slots of the header page: rows "- Satzart 0210
// 050" below a heading row, or rows that name no record type at all.
func headerSlots(pg page) []Slot {
	recordType := regexp.MustCompile(`^\d{4}$`)
	line := regexp.MustCompile(`^\d{3}$`)
	var slots []Slot
	heading := ""
	for _, r := range pg.rows {
		if len(r.cells) == 3 && r.cells[0] == "" {
			heading = r.cells[1]
			continue
		}
		f, ok := fieldRow(r)
		if !ok || !strings.HasPrefix(f.Name, "- ") {
			continue
		}
		sl := Slot{Part: r.part, Pos: f.Pos, Heading: heading, Page: pg.name}
		words := strings.Fields(f.Name)
		for i, w := range words {
			if recordType.MatchString(w) {
				sl.RecordType = w
				if i+1 < len(words) && line.MatchString(words[i+1]) {
					sl.Line = words[i+1]
				}
				break
			}
		}
		if sl.RecordType == "" {
			sl.Name = strings.TrimPrefix(f.Name, "- ")
		}
		slots = append(slots, sl)
	}
	return slots
}

func TestSupplementSlotsHoldOnTheOfficialPages(t *testing.T) {
	dir := cachedPages(t)
	slots := headerSlots(readPage(t, dir, "ds0001.htm"))
	names, err := filepath.Glob(filepath.Join(dir, "ds*.htm"))
	if err != nil {
		t.Fatal(err)
	}
	s := newSupplements()
	// Every page counts for the headings; the pages that named slots mean
	// are read for their title.
	var pages []Part
	for _, name := range names {
		pages = append(pages, pagePart(filepath.Base(name)))
	}
	for _, r := range s.named {
		pages = append(pages, pageParts(t, dir, "ds"+r.recordType+"."+r.line+".htm")...)
	}
	// 0212 has its line from the field "Sparte" of its page.
	pages = append(pages, pageParts(t, dir, "ds0212.050.htm")...)
	// slots fails on a slot of 021X or 022X without line below an unknown
	// heading, on a heading whose line has no page of the record type, on an
	// unknown text, on a page without the expected title, and on a heading or
	// text that no slot has.
	got, err := s.slots(slots, pages)
	if err != nil {
		t.Fatal(err)
	}
	for _, sl := range got {
		if hasLines(sl.RecordType) && sl.Line == "" {
			t.Errorf("slot at %d of part %s: %s without line", sl.Pos, sl.Part, sl.RecordType)
		}
	}
}

// The value forms of S1 must tell the subtypes of a line apart on the real
// pages: a part read with the subtype of another page of its line fails.
func TestSupplementSubtypeEvidenceIsSelectiveOnTheOfficialPages(t *testing.T) {
	dir := cachedPages(t)
	parts := pagesMatching(t, dir, "ds0220.010.*.htm", "ds0221.010.*.htm", "ds0220.020.*.htm", "ds0220.580.*.htm")
	subtypes := map[string][]string{}
	for i := range parts {
		p := &parts[i]
		if !slices.Contains(subtypes[p.Line], p.Subtype) {
			subtypes[p.Line] = append(subtypes[p.Line], p.Subtype)
		}
	}
	s := newSupplements()
	for i := range parts {
		own := parts[i].Subtype
		for _, other := range subtypes[parts[i].Line] {
			if strings.Trim(other, own) == "" {
				continue // every digit of other is a value of the part
			}
			p := parts[i]
			p.Subtype = other
			placed, err := place(p)
			if err != nil {
				t.Fatal(err)
			}
			var se *SupplementError
			if _, err := s.discriminators(p, placed); !errors.As(err, &se) || se.ID != "S1" {
				t.Errorf("%s/%s read as subtype %s: err = %v, want S1", parts[i].Page, parts[i].Number, other, err)
			}
		}
	}
}

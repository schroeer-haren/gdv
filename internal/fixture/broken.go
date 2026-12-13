// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// The defects of the broken files, in the words of the expected-results table of the tests. A
// generator lists the one it injected; a test checks that the list matches the table, and the table
// says what the reader and the package must make of the file.
const (
	defectTruncated       = "last record cut short"
	defectTooLong         = "record with more than 256 bytes"
	defectNumberListed    = "empty part number in a group that delivers it empty"
	defectNumberUnlisted  = "empty part number in another group"
	defectUnknownPart     = "part number no layout has"
	defectNoTrailer       = "no trailer"
	defectBeforeHeader    = "records before the header"
	defectVersionUnknown  = "version the catalog does not know"
	defectInvalidValues   = "date and number that are none"
	defectAccidentPair    = "accident part 2 that fits part 3 as well"
	defectOldLine         = "line of business that the directory no longer lists"
	defectNUL             = "NUL byte after the last record"
	defectSortedByType    = "records sorted by record type, contracts mixed"
	defectBetweenParts    = "0221 between two parts of 0220"
	defectInsurerChange   = "insurer number that changes inside the package"
	defectExtensionRecord = "extension record 0800"
)

// errNoLayout says that a layout a file is made of is not in the catalog.
var errNoLayout = errors.New("a layout the file is made of is not in the catalog")

// splitRecords cuts a CRLF file into its records.
func splitRecords(data []byte) [][]byte {
	parts := bytes.Split(data, []byte("\r\n"))
	if len(parts) > 0 && len(parts[len(parts)-1]) == 0 {
		parts = parts[:len(parts)-1]
	}
	return parts
}

// joinRecords puts records back together with CRLF after each.
func joinRecords(records [][]byte) []byte {
	var out bytes.Buffer
	for _, r := range records {
		out.Write(r)
		out.WriteString("\r\n")
	}
	return out.Bytes()
}

// indexOf returns the index of the first record of a type, or -1.
func indexOf(records [][]byte, recordType string) int {
	return slices.IndexFunc(records, func(r []byte) bool { return bytes.HasPrefix(r, []byte(recordType)) })
}

// find returns the layout of a record type, line and part in the release.
func (rel release) find(recordType, line, part string) *catalog.Layout {
	for _, l := range rel.layouts {
		if l.RecordType() == recordType && l.LineOfBusiness() == line && l.Part() == part {
			return l
		}
	}
	return nil
}

// brokenDefects are the broken files, each with the defect its generator injects.
var brokenDefects = []struct {
	name   string
	defect string
	make   func(*brokenCtx) ([]byte, error)
}{
	{"truncated-last-record", defectTruncated, (*brokenCtx).truncated},
	{"record-too-long", defectTooLong, (*brokenCtx).tooLong},
	{"empty-part-number-listed", defectNumberListed, (*brokenCtx).emptyNumberListed},
	{"empty-part-number-unlisted", defectNumberUnlisted, (*brokenCtx).emptyNumberUnlisted},
	{"unknown-part", defectUnknownPart, (*brokenCtx).unknownPart},
	{"missing-trailer", defectNoTrailer, (*brokenCtx).missingTrailer},
	{"records-before-header", defectBeforeHeader, (*brokenCtx).beforeHeader},
	{"version-unknown", defectVersionUnknown, (*brokenCtx).versionUnknown},
	{"invalid-date-and-number", defectInvalidValues, (*brokenCtx).invalidValues},
	{"ambiguous-accident-pair", defectAccidentPair, (*brokenCtx).accidentPair},
	{"old-line-041", defectOldLine, (*brokenCtx).oldLine},
	{"nul-at-end", defectNUL, (*brokenCtx).nulAtEnd},
	{"type-sorted", defectSortedByType, (*brokenCtx).sortedByType},
	{"0221-between-0220", defectBetweenParts, (*brokenCtx).betweenParts},
	{"insurer-change", defectInsurerChange, (*brokenCtx).insurerChange},
	{"extension-0800", defectExtensionRecord, (*brokenCtx).extension},
}

// brokenFiles makes the files with one defect each, from small valid packages. Whole-file defects and
// bytes the builder refuses are made outside the writer, from the bytes of its records.
func (g *Gen) brokenFiles() ([]File, error) {
	rel, err := g.release("")
	if err != nil {
		return nil, err
	}
	var out []File
	for _, f := range brokenDefects {
		bc := &brokenCtx{g: g, rel: rel, name: "broken/" + f.name}
		data, err := f.make(bc)
		if err != nil {
			return nil, fmt.Errorf("fixture: %s: %w", f.name, err)
		}
		out = append(out, File{Name: bc.name + ".gdv", Data: data, Defects: []string{f.defect}})
	}
	return out, nil
}

// brokenCtx is what one broken file is made from.
type brokenCtx struct {
	g    *Gen
	rel  release
	name string
}

// base writes a small valid package of one contract of the line A with the given layouts after the
// person and the contract, and returns its records.
func (bc *brokenCtx) base(extra ...*catalog.Layout) ([][]byte, *fileBuilder, error) {
	if slices.Contains(extra, nil) {
		return nil, nil, errNoLayout
	}
	layouts := slices.Concat(firstOf(ofType(bc.rel.layouts, typePerson)), firstOf(ofType(bc.rel.layouts, typeContract)), extra)
	fb, data, err := bc.g.portfolioFile(bc.name, bc.rel, []contractSpec{{lineA, layouts}})
	if err != nil {
		return nil, nil, err
	}
	return splitRecords(data), fb, nil
}

// line0210 is the first record of the 0210 of the line A.
func (bc *brokenCtx) line0210() []*catalog.Layout {
	return []*catalog.Layout{bc.rel.find("0210", lineA, "1")}
}

func (bc *brokenCtx) truncated() ([]byte, error) {
	recs, _, err := bc.base(bc.line0210()...)
	if err != nil {
		return nil, err
	}
	last := len(recs) - 1
	cut := bytes.Join(recs[:last], []byte("\r\n"))
	return append(append(cut, "\r\n"...), recs[last][:100]...), nil
}

func (bc *brokenCtx) tooLong() ([]byte, error) {
	recs, _, err := bc.base(bc.line0210()...)
	if err != nil {
		return nil, err
	}
	i := indexOf(recs, "0210")
	recs[i] = append(recs[i], "0123456789"...)
	return joinRecords(recs), nil
}

// bumpCount adds one to the count of records in the trailer, after a record was put in: a file has
// the one defect it names, not a wrong total as well.
func bumpCount(recs [][]byte) [][]byte {
	i := indexOf(recs, typeTrailer)
	field := recs[i][posTrailerCount-1 : posTrailerCount-1+lenTrailerCount]
	n, _ := strconv.Atoi(string(field))
	copy(field, fmt.Sprintf("%0*d", lenTrailerCount, n+1))
	return recs
}

// withPart replaces the part number byte of the first record of a type.
func withPart(recs [][]byte, recordType string, part byte) {
	recs[indexOf(recs, recordType)][catalog.RecordLen-1] = part
}

func (bc *brokenCtx) emptyNumberListed() ([]byte, error) {
	l := bc.rel.find("0220", "051", "1")
	if l == nil {
		return nil, fmt.Errorf("no 0220 of line 051")
	}
	return bc.withRecord(l, func(r []byte) { r[catalog.RecordLen-1] = ' ' })
}

func (bc *brokenCtx) emptyNumberUnlisted() ([]byte, error) {
	recs, _, err := bc.base()
	if err != nil {
		return nil, err
	}
	withPart(recs, typeContract, ' ')
	return joinRecords(recs), nil
}

func (bc *brokenCtx) unknownPart() ([]byte, error) {
	recs, _, err := bc.base()
	if err != nil {
		return nil, err
	}
	withPart(recs, typeContract, '9')
	return joinRecords(recs), nil
}

func (bc *brokenCtx) missingTrailer() ([]byte, error) {
	recs, _, err := bc.base(bc.line0210()...)
	if err != nil {
		return nil, err
	}
	return joinRecords(recs[:len(recs)-1]), nil
}

func (bc *brokenCtx) beforeHeader() ([]byte, error) {
	recs, _, err := bc.base(bc.line0210()...)
	if err != nil {
		return nil, err
	}
	first := indexOf(recs, typePerson)
	last := len(recs) - 1
	reordered := slices.Concat(recs[first:last], recs[:first], recs[last:])
	return joinRecords(reordered), nil
}

// withRecord writes the base with one more record of the layout, changed by edit, behind the
// contract record: the edit works on the bytes after the builder is done with them.
func (bc *brokenCtx) withRecord(l *catalog.Layout, edit func([]byte)) ([]byte, error) {
	if l == nil {
		return nil, errNoLayout
	}
	recs, fb, err := bc.base()
	if err != nil {
		return nil, err
	}
	b, _, err := fb.build(l, Common{Insurer: insurerOf(recs), Line: l.LineOfBusiness(), Policy: policyOf(recs), Sequence: 1})
	if err != nil {
		return nil, err
	}
	rec := b.Bytes()
	edit(rec)
	at := indexOf(recs, typeContract) + 1
	return joinRecords(bumpCount(slices.Insert(recs, at, rec))), nil
}

// insurerOf and policyOf read the common start of the contract record of a base package.
func insurerOf(recs [][]byte) string {
	return string(recs[indexOf(recs, typeContract)][posInsurer-1 : posInsurer-1+lenInsurer])
}

func policyOf(recs [][]byte) string {
	return string(bytes.TrimRight(recs[indexOf(recs, typeContract)][posPolicy-1:posPolicy-1+lenPolicy], " "))
}

func (bc *brokenCtx) versionUnknown() ([]byte, error) {
	fb := bc.g.newFile(bc.name, defaultShare, gdv.CRLF)
	insurer := InsurerNumber(fb.s)
	_, headerVersion := bc.g.versionsOf(bc.rel.date, lineA)
	fb.beginPortfolio(bc.rel, insurer, func(h []*gdv.RecordBuilder) error {
		return bc.g.setSlots(h, headerVersion, lineA, func(string) string { return "9.9" })
	})
	fb.contract(Common{Insurer: insurer, Line: lineA, Policy: PolicyNumber(fb.s, lenPolicy), Sequence: 1}, firstOf(ofType(bc.rel.layouts, typeContract)))
	return fb.end()
}

// invalidValues has a contract record whose first date is the 32nd of the 13th month and whose first
// number is text: the typed setters refuse both, SetRaw writes them as real files have them.
func (bc *brokenCtx) invalidValues() ([]byte, error) {
	contracts := firstOf(ofType(bc.rel.layouts, typeContract))
	if len(contracts) == 0 {
		return nil, errNoLayout
	}
	contract := contracts[0]
	date, number, err := breakable(contract)
	if err != nil {
		return nil, err
	}
	fb := bc.g.newFile(bc.name, 0, gdv.CRLF)
	insurer := InsurerNumber(fb.s)
	fb.beginPortfolio(bc.rel, insurer)
	b, _, err := fb.build(contract, Common{Insurer: insurer, Line: lineA, Policy: PolicyNumber(fb.s, lenPolicy), Sequence: 1})
	if fb.fail(err) || fb.fail(b.SetRaw(date, []byte("32132024"[:date.Len]))) || fb.fail(b.SetRaw(number, bytes.Repeat([]byte("X"), number.Len))) || fb.fail(fb.w.Write(b)) {
		return nil, fb.err
	}
	fb.count++
	return fb.end()
}

// breakable returns the first date and the first number of a layout that the builder would let
// a record carry: not part of the start of the record, not a filler.
func breakable(l *catalog.Layout) (date, number catalog.Field, err error) {
	locked := reserved(l)
	for f := range l.Fields() {
		switch {
		case locked.overlaps(f.Pos, f.Len) || f.Filler:
		case f.Kind == catalog.Date && date.Len == 0:
			date = f
		case f.Kind == catalog.Numeric && number.Len == 0 && f.Pos > posSequence+lenSequence:
			number = f
		}
	}
	if date.Len == 0 || number.Len == 0 {
		err = fmt.Errorf("the contract has no date or no number to break")
	}
	return date, number, err
}

func (bc *brokenCtx) accidentPair() ([]byte, error) {
	l := bc.rel.find("0221", "030", "2")
	if l == nil {
		return nil, fmt.Errorf("no 0221 part 2 of line 030")
	}
	return bc.withRecord(l, func(r []byte) { r[42] = '3' })
}

func (bc *brokenCtx) oldLine() ([]byte, error) {
	l := bc.rel.find("0210", catalog.Fallback, "1")
	if l == nil {
		return nil, fmt.Errorf("no fallback 0210")
	}
	return bc.withRecord(l, func(r []byte) { copy(r[wire.LineOfBusinessPos-1:], "041") })
}

func (bc *brokenCtx) nulAtEnd() ([]byte, error) {
	recs, _, err := bc.base(bc.line0210()...)
	if err != nil {
		return nil, err
	}
	return append(joinRecords(recs), 0), nil
}

func (bc *brokenCtx) sortedByType() ([]byte, error) {
	_, data, err := bc.g.portfolioFile(bc.name, bc.rel, []contractSpec{plans(bc.rel, lineA)[1], plans(bc.rel, lineA)[1]})
	if err != nil {
		return nil, err
	}
	recs := splitRecords(data)
	body := recs[indexOf(recs, typePerson) : len(recs)-1]
	slices.SortStableFunc(body, func(a, z []byte) int { return bytes.Compare(a[:wire.RecordTypeLen], z[:wire.RecordTypeLen]) })
	return joinRecords(slices.Concat(recs[:indexOf(recs, typePerson)], body, recs[len(recs)-1:])), nil
}

func (bc *brokenCtx) betweenParts() ([]byte, error) {
	l1, l2, l21 := bc.rel.find("0220", lineA, "1"), bc.rel.find("0220", lineA, "2"), bc.rel.find("0221", lineA, "1")
	if l1 == nil || l2 == nil || l21 == nil {
		return nil, fmt.Errorf("no 0220 parts 1 and 2 and 0221 part 1 of line %s", lineA)
	}
	_, data, err := bc.g.portfolioFile(bc.name, bc.rel, []contractSpec{{lineA, slices.Concat(
		firstOf(ofType(bc.rel.layouts, typePerson)), firstOf(ofType(bc.rel.layouts, typeContract)), []*catalog.Layout{l1, l21, l2})}})
	return data, err
}

func (bc *brokenCtx) insurerChange() ([]byte, error) {
	recs, fb, err := bc.base()
	if err != nil {
		return nil, err
	}
	l := bc.rel.find("0210", lineA, "1")
	if l == nil {
		return nil, errNoLayout
	}
	other := InsurerNumber(fb.s)
	for other == insurerOf(recs) {
		other = InsurerNumber(fb.s)
	}
	b, _, err := fb.build(l, Common{Insurer: other, Line: lineA, Policy: policyOf(recs), Sequence: 1})
	if err != nil {
		return nil, err
	}
	at := indexOf(recs, typeContract) + 1
	return joinRecords(bumpCount(slices.Insert(recs, at, b.Bytes()))), nil
}

func (bc *brokenCtx) extension() ([]byte, error) {
	l := bc.rel.find("0210", lineA, "1")
	return bc.withRecord(l, func(r []byte) { copy(r, "0800") })
}

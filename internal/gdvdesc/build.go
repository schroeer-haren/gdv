// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/schroeer-haren/gdv/catalog"
)

var (
	// ErrGap means a field starts after the end of the previous one.
	ErrGap = errors.New("gdvdesc: gap between fields")
	// ErrOverlap means a field starts inside the previous one.
	ErrOverlap = errors.New("gdvdesc: fields overlap")
	// ErrLength means a part does not add up to exactly 256 bytes, or a field
	// has no length.
	ErrLength = errors.New("gdvdesc: part does not cover the record")
	// ErrPlaceholder means a part has more than one placeholder to fill.
	ErrPlaceholder = errors.New("gdvdesc: several placeholders in a part")
	// ErrDescription means the description is inconsistent in another way.
	ErrDescription = errors.New("gdvdesc: inconsistent description")
)

// partNumberField is the name of the field that holds the part number.
const partNumberField = "Satznummer"

// Build turns the description into catalog data. Positions follow from the
// order and lengths of the fields; a placeholder takes the bytes left up to
// 256. Errors name the part and the position, never a name or text of the
// description.
//
// The statements (Set Statement) are built with their own supplements and give
// data that is no release of the portfolio: no ReleaseData, no header slots and
// no lines of business, and their appendices are named "abrechnung-anlage-N".
func Build(d Description) (catalog.Data, error) {
	data, _, err := BuildNoted(d)
	return data, err
}

// BuildNoted is Build that also returns where a supplement changed or completed what the description says, and which
// layout each part became (Provenance).
func BuildNoted(d Description) (catalog.Data, Provenance, error) {
	s := newSupplements()
	if d.Set == Statement {
		if len(d.Lines) != 0 || len(d.Slots) != 0 {
			return catalog.Data{}, Provenance{}, fmt.Errorf("%w: a statement description has no directory of lines and no header slots", ErrDescription)
		}
		d.Release = cmp.Or(d.Release, statementRelease)
		s = newStatementSupplements()
	}
	data, err := build(d, s)
	return data, Provenance{Notes: s.notes, Origins: s.origins, PageVersions: s.pageVersions}, err
}

func build(d Description, s *supplements) (catalog.Data, error) {
	s.release = cmp.Or(d.Release, defaultRelease)
	data := catalog.Data{Sources: slices.Clone(d.Sources)}
	tb, err := newTableBuilder(d.Appendix, d.Set)
	if err != nil {
		return catalog.Data{}, err
	}
	s.published, s.keyLen = make(map[int]bool, len(d.Appendix)), make(map[int]int, len(d.Appendix))
	for _, t := range d.Appendix {
		s.published[t.Number], s.keyLen[t.Number] = true, longestKey(t.Entries)
	}
	if err := s.checkUnpublished(d.Parts); err != nil {
		return catalog.Data{}, err
	}
	versions, err := recordVersions(d.Parts)
	if err != nil {
		return catalog.Data{}, err
	}
	for i := range d.Parts {
		s.cur = i
		ld, err := buildPart(&d.Parts[i], s, tb)
		if err != nil {
			return catalog.Data{}, err
		}
		ld.Version = versions[[2]string{ld.RecordType, ld.LineOfBusiness}]
		ld.Source = d.pageLink(&d.Parts[i])
		s.arrived(i, ld)
		s.pageVersions = append(s.pageVersions, d.Parts[i].Version)
		data.Layouts = append(data.Layouts, ld)
	}
	if err := s.unused(); err != nil {
		return catalog.Data{}, err
	}
	data.Tables = tb.tables()
	if d.Set == Statement {
		return data, nil
	}
	if data.LinesOfBusiness, err = s.lines(d.Lines, d.Parts); err != nil {
		return catalog.Data{}, err
	}
	slots, err := s.slots(d.Slots, d.Parts)
	if err != nil {
		return catalog.Data{}, err
	}
	if data.HeaderSlots, err = catalogSlots(slots, d.Parts); err != nil {
		return catalog.Data{}, err
	}
	data.Releases = releases(d, versions)
	return data, nil
}

// recordVersions returns the version of each record type and line: the newest
// of its pages. A page of one record type and line can be older than another: the
// header holds one version, and all pages are valid in it (0220.580 has pages of
// 1.1 and 1.2). A page without a version next to one with a version is
// ErrDescription.
func recordVersions(parts []Part) (map[[2]string]string, error) {
	out := map[[2]string]string{}
	for i := range parts {
		p := &parts[i]
		k := [2]string{p.RecordType, p.Line}
		v, seen := out[k]
		if seen && (v == "") != (p.Version == "") {
			return nil, fmt.Errorf("%w: some pages of %s name a version and some do not, at part %s", ErrDescription, typeAndLine(*p), p.Number)
		}
		out[k] = slices.MaxFunc([]string{v, p.Version}, catalog.CompareVersions)
	}
	return out, nil
}

// releases lists the version of every record type and line that the parts name,
// in the order of their first part. Without the date of the release there is
// none to list.
func releases(d Description, versions map[[2]string]string) []catalog.ReleaseData {
	if d.Release == "" {
		return nil
	}
	r := catalog.ReleaseData{Date: d.Release}
	listed := map[[2]string]bool{}
	for i := range d.Parts {
		p := &d.Parts[i]
		k := [2]string{p.RecordType, p.Line}
		if v := versions[k]; v != "" && !listed[k] {
			listed[k] = true
			r.Versions = append(r.Versions, catalog.VersionData{RecordType: p.RecordType, Line: p.Line, Version: v})
		}
	}
	return []catalog.ReleaseData{r}
}

// catalogSlots turns the slots of the header into catalog data. They belong to
// the header version the page of 0001 states; the parts of 0001 must agree on it.
func catalogSlots(slots []Slot, parts []Part) ([]catalog.HeaderSlotData, error) {
	if len(slots) == 0 {
		return nil, nil
	}
	var found []string // the versions of the header the parts name, "" for none
	for i := range parts {
		if p := &parts[i]; p.RecordType == "0001" && !slices.Contains(found, p.Version) {
			found = append(found, p.Version)
		}
	}
	if len(found) > 1 {
		return nil, fmt.Errorf("%w: the parts of the header 0001 differ in their version", ErrDescription)
	}
	if len(found) == 0 || found[0] == "" {
		return nil, fmt.Errorf("%w: header slots, but no version of the header 0001", ErrDescription)
	}
	version := found[0]
	out := make([]catalog.HeaderSlotData, len(slots))
	for i, s := range slots {
		out[i] = catalog.HeaderSlotData{HeaderVersion: version, Part: s.Part, Pos: s.Pos, RecordType: s.RecordType, Line: s.Line}
	}
	return out, nil
}

// buildPart places the fields of a part, applies the supplements and makes
// its layout.
func buildPart(p *Part, s *supplements, tb *tableBuilder) (catalog.LayoutData, error) {
	part := *p
	placed, err := place(part)
	if err != nil {
		return catalog.LayoutData{}, err
	}
	discs, err := s.discriminators(part, placed)
	if err != nil {
		return catalog.LayoutData{}, err
	}
	if placed, err = s.fields(part, placed); err != nil {
		return catalog.LayoutData{}, err
	}
	ld, err := layoutOf(part, placed, tb, discs)
	if err != nil {
		return catalog.LayoutData{}, err
	}
	ld.Discriminators = discs
	return ld, nil
}

// typeAndLine names the record type and line of a part in errors.
func typeAndLine(p Part) string {
	if p.Line == "" {
		return p.RecordType
	}
	return p.RecordType + "." + p.Line
}

// partID names a part in errors.
func partID(p Part) string {
	id := p.RecordType
	if p.Line != "" {
		id += "." + p.Line
	}
	if p.Subtype != "" {
		id += "." + p.Subtype
	}
	return id + "/" + p.Number
}

// placed is a field with the position and length Build worked out.
type placed struct {
	src     Field
	ordinal int // 1-based index of the field in the part
	pos     int
	length  int
}

// isFill reports whether the field is a placeholder that takes the bytes left.
func (f Field) isFill() bool { return f.Placeholder && f.Len == 0 }

// totalLength checks the lengths of a part and returns the sum of the stated
// ones; it fails if the part cannot cover exactly 256 bytes.
func totalLength(p Part) (int, error) {
	fills, sum := 0, 0
	for _, f := range p.Fields {
		if f.isFill() {
			fills++
		}
		sum += max(f.Len, 0)
	}
	if fills > 1 {
		return 0, fmt.Errorf("%w: part %s", ErrPlaceholder, partID(p))
	}
	if sum > catalog.RecordLen || (fills == 0 && sum != catalog.RecordLen) {
		return 0, fmt.Errorf("%w: part %s covers %d bytes, want %d", ErrLength, partID(p), sum, catalog.RecordLen)
	}
	return sum, nil
}

// place works out the position of every field and checks that they cover the
// 256 bytes exactly. A placeholder of length 0 gets the rest and, if there is
// none, no byte (it is dropped).
func place(p Part) ([]placed, error) {
	sum, err := totalLength(p)
	if err != nil {
		return nil, err
	}
	id := partID(p)
	out := make([]placed, 0, len(p.Fields))
	pos := 1
	for i := range p.Fields {
		f := p.Fields[i]
		length := f.Len
		if f.isFill() {
			length = catalog.RecordLen - sum
		}
		if length < 0 || (length == 0 && !f.isFill()) {
			return nil, fmt.Errorf("%w: part %s has a field of length %d at position %d", ErrLength, id, length, pos)
		}
		switch {
		case f.Pos > pos:
			return nil, fmt.Errorf("%w: part %s, bytes %d to %d are covered by no field (field stated at position %d)", ErrGap, id, pos, f.Pos-1, f.Pos)
		case f.Pos != 0 && f.Pos < pos:
			return nil, fmt.Errorf("%w: part %s, field stated at position %d starts inside the previous field (running position %d)", ErrOverlap, id, f.Pos, pos)
		}
		if length > 0 {
			out = append(out, placed{src: f, ordinal: i + 1, pos: pos, length: length})
		}
		pos += length
	}
	return out, nil
}

// isCopy reports whether a discriminator stands at the position (the only ones
// of a part at this point are weak): the field there repeats the part number (release 2013 names the copy like the number).
func isCopy(discs []catalog.Discriminator, pos int) bool {
	return slices.ContainsFunc(discs, func(d catalog.Discriminator) bool { return d.Pos == pos })
}

// layoutOf makes the catalog layout of a placed part.
func layoutOf(p Part, fields []placed, tb *tableBuilder, discs []catalog.Discriminator) (catalog.LayoutData, error) {
	ld := catalog.LayoutData{
		RecordType:     p.RecordType,
		LineOfBusiness: p.Line,
		Part:           p.Number,
		Version:        p.Version,
	}
	for i := range fields {
		pf := &fields[i]
		if pf.src.Name == partNumberField && !isCopy(discs, pf.pos) {
			if ld.PartPos != catalog.NoPartNumber {
				return catalog.LayoutData{}, fmt.Errorf("%w: part %s has two part number fields", ErrDescription, partID(p))
			}
			ld.PartPos = pf.pos
		}
		table, err := tb.tableOf(p, pf)
		if err != nil {
			return catalog.LayoutData{}, err
		}
		ld.Fields = append(ld.Fields, catalog.Field{
			Name: pf.src.Name, Pos: pf.pos, Len: pf.length, Kind: pf.src.Kind, Decimals: pf.src.Decimals, DecimalsUnstated: pf.src.DecimalsUnstated, Table: table, Filler: pf.src.Placeholder, AlwaysNegative: alwaysNegative(pf.src),
		})
	}
	return ld, nil
}

// alwaysNegativePhrase is how the description says that an amount without a sign
// field is negative whatever its digits ("Immer negativ", 0220.580 "Rückstand").
const alwaysNegativePhrase = "immer negativ"

// alwaysNegative reports whether the remark of an amount says it is always
// negative: only numeric fields, only that phrase.
func alwaysNegative(f Field) bool {
	return f.Kind == catalog.Numeric && strings.Contains(strings.ToLower(f.Remark), alwaysNegativePhrase)
}

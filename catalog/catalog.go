// SPDX-License-Identifier: MIT

package catalog

import (
	"cmp"
	"errors"
	"fmt"
	"iter"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/schroeer-haren/gdv/internal/wire"
)

// RecordLen is the length of every GDV record in bytes. The other positions of
// the record (record type, line of business) are the library's own business: a
// Layout and a Field say where everything sits.
const RecordLen = 256

const (
	partLen = 1

	// NoPartNumber is the PartPos of a part whose records carry no part number
	// (0410, 9999, the health parts of 0220.020 and others). Such a layout fits
	// by record type, line of business and discriminators alone.
	NoPartNumber = 0
)

// Kind is how the bytes of a field are to be read.
type Kind uint8

const (
	// Alphanumeric is text, padded with blanks.
	Alphanumeric Kind = iota
	// Numeric is a number made of digits only, with a fixed count of decimal places.
	Numeric
	// Date is a date written as DDMMYYYY; day and month may be 00.
	Date
)

var kindLabels = [...]string{Alphanumeric: "Alphanumeric", Numeric: "Numeric", Date: "Date"}

// String returns the name of the kind.
func (k Kind) String() string {
	if int(k) < len(kindLabels) {
		return kindLabels[k]
	}
	return "Kind(" + strconv.Itoa(int(k)) + ")"
}

// Field is one field of a layout. Pos is 1-based.
type Field struct {
	Name     string
	Pos      int
	Len      int
	Kind     Kind
	Decimals int // decimal places of a Numeric field
	// Table names the value table whose keys this field holds; "" if it has none.
	// New checks that the table exists.
	Table string
	// Filler marks bytes the description leaves empty ("Leerstellen"). When New
	// merges the descriptions of one part from several releases, a filler gives
	// way to a field of another release at the same bytes.
	Filler bool
	// AlwaysNegative marks an amount the description calls "immer negativ" and
	// gives no sign field: its digits are the magnitude of a negative number.
	AlwaysNegative bool
	// DecimalsUnstated marks a Numeric field whose decimal places the description
	// does not state anywhere. Decimals is 0 and means nothing then; a reader must
	// not invent a scale, so gdv.Value.Magnitude and Decimal refuse the field
	// (gdv.ErrDecimalsUnstated) and Value.Raw gives its digits.
	DecimalsUnstated bool
}

// End returns the position of the last byte of the field.
func (f Field) End() int { return f.Pos + f.Len - 1 }

// Discriminator is a condition on the bytes of a record that a layout needs: the
// bytes starting at Pos must equal one of Values (unless it is Weak). One layout
// can thus stand for a part that allows several values, such as the type of risk
// "1" or "3" of a life part; the alternative, one layout per value, would
// describe the same fields several times.
type Discriminator struct {
	Pos int
	// Values are the allowed values: at least one, none empty, all of the same
	// length (the condition looks at that many bytes). New refuses anything else.
	// Their order and repetitions do not matter.
	Values []string
	// Weak marks a discriminator that only repeats information, such as a copy of
	// the part number or a constant letter at the end of the record. A weak
	// discriminator is never required: blanks at its position say nothing, and
	// only another, non-blank value rules the layout out, unless no other layout
	// fits. One that holds does not beat a layout whose position is blank. A weak
	// discriminator copies one value, so it has exactly one.
	Weak bool
}

// LayoutData describes one part of a record type. LineOfBusiness is empty only if
// the record type has no line of business; Fallback marks the layout for lines
// without one of their own. The part number sits at PartPos, which is
// NoPartNumber if the records of the part carry none; Part still names the part.
type LayoutData struct {
	RecordType     string
	LineOfBusiness string
	Part           string
	PartPos        int
	// Version is the header version of the record type this layout is described
	// for, as the description writes it; "" if unknown.
	Version        string
	Discriminators []Discriminator
	Fields         []Field
	// Source is the link to the page of the description the layout was made from, "" if it has none.
	// It is no part of the identity of a layout: of two descriptions of one part that New merges, the
	// first one's is kept.
	Source string
}

// Data is the open description a Catalog is built from.
type Data struct {
	// Sources says where the description comes from; it does not affect any lookup.
	Sources         []Source
	Layouts         []LayoutData
	LinesOfBusiness []LineOfBusinessData
	Tables          []TableData
	// Releases say which version each record type had in each release of the
	// description the layouts come from; a header names versions, and the release
	// that fits most of them fills in a version the header leaves blank.
	Releases []ReleaseData
	// HeaderSlots say where the header record 0001 holds the version of a record
	// type. The list changes with the version of the header itself.
	HeaderSlots []HeaderSlotData
}

// ReleaseData is one release of the GDV description: its date and the version
// of every record type in it.
type ReleaseData struct {
	// Date is the day the release takes effect, as YYYY-MM-DD. Releases are
	// ordered by it, newest first, and a date is given once.
	Date     string
	Versions []VersionData
}

// VersionData is the version a record type, and line of business if it has
// them, had in a release. A record type is described once per release.
type VersionData struct {
	RecordType string
	Line       string // "" if the record type has no lines of business
	Version    string
}

// HeaderSlotData is a version slot of the header: the three bytes at
// Pos of the part Part of record 0001, in a header of version HeaderVersion, hold
// the version of the record type (and line of business). A blank slot says
// nothing.
type HeaderSlotData struct {
	HeaderVersion string
	Part          string
	Pos           int
	RecordType    string
	Line          string // "" if the record type has no lines of business
}

// LineOfBusinessData is an entry of the GDV's line-of-business directory
// (Anlage 1 "Spartenverzeichnis"): which record definitions a line of business
// uses. A line without an entry uses its own layouts, or the fallback.
type LineOfBusinessData struct {
	// Code is the three-digit line of business.
	Code string
	// Group is the line whose layouts the records of Code use ("Nutzung dieser
	// Sparte nach der Satzdefinition von …"); empty or Code itself if the line
	// uses its own. It is never Fallback: a line without layouts of its own gets
	// the fallback anyway, and a group's group would not be followed.
	Group string
	// NoLineRecords marks a line delivered without records of types 021X and
	// 022X ("ohne Satzarten 021X und 022X"); such a line never gets the fallback.
	NoLineRecords bool
	// MainLine is the line this one is a subline of ("041" of "040", "029" of
	// "020"): a line the directory lists but that has no layouts of its own,
	// whose records may be laid out like those of its main line (Anmerkung 1 of
	// Anlage 1 says only that the main line appears in predefined records; nothing
	// says the sublines' records are the same). Choose offers the layouts of the
	// main line as Candidates and never chooses one. Empty for every other line.
	MainLine string
}

// Catalog holds the layouts and the line-of-business directory. It is immutable
// and may be shared between goroutines.
type Catalog struct {
	layouts []*Layout
	// layoutOf is the index in Data.Layouts of the layout that first gave
	// each of layouts; merging says which layouts it refused by these.
	layoutOf []int
	sources  []Source
	lines    map[string]LineOfBusinessData
	types    map[string]bool // record types that have layouts
	tables   tables
	// tableList keeps the order of the tables for Save.
	tableList []*table
	// releases are the releases of the description, newest first.
	releases []release
	// slots are the header slots by version of the header, in the order given.
	slots map[string][]HeaderSlotData
	// headerVersions are the versions of the header that have slots, oldest first.
	headerVersions []string
}

// Layout is the immutable description of one part of a record type.
//
// A nil *Layout is safe to use and is a layout without fields: Record.Layout
// returns nil for a record that has none, and a loop over its Fields, a lookup or
// a text accessor then finds nothing instead of panicking.
type Layout struct {
	data   LayoutData
	tables tables
}

// New builds a catalog from open data and checks it. Use it for a description of
// your own (a release the library does not know yet, an insurer's extension, a
// small description in a test) and pass it with gdv.WithCatalog; the description
// that ships with the library is Default. Load calls New on the content of a file.
// New checks: record type, line of business and part
// number have their widths, every position lies within the 256 bytes of a record,
// fields do not overlap, dates have 8 bytes, decimals fit into their field, and no
// two layouts are identical, a record type has either lines of business or none,
// and the parts of a record type and line of business all have a part number or
// none has.
// Lines of business have three bytes, are given once, and their group is
// neither Fallback nor a line that belongs to another group. The data is copied.
func New(d Data) (*Catalog, error) {
	if err := checkUTF8(d); err != nil {
		return nil, err
	}
	if err := checkSources(d.Sources); err != nil {
		return nil, err
	}
	lines, err := newLines(d.LinesOfBusiness)
	if err != nil {
		return nil, err
	}
	ts, order, err := newTables(d.Tables)
	if err != nil {
		return nil, err
	}
	if err := checkReleases(d.Releases); err != nil {
		return nil, err
	}
	if err := checkSlots(d.HeaderSlots); err != nil {
		return nil, err
	}
	c := &Catalog{releases: newReleases(d.Releases), slots: groupSlots(d.HeaderSlots), lines: lines, tables: ts, tableList: order, sources: slices.Clone(d.Sources), types: map[string]bool{}}
	c.headerVersions = slices.SortedFunc(maps.Keys(c.slots), CompareVersions)
	type firstLayout struct{ data, at int } // data index of the first layout of an identity, and its index in c.layouts
	first := make(map[string]firstLayout)
	var m mixing
	for i := range d.Layouts {
		ld := d.Layouts[i]
		tick(1)
		if err := validate(i, ld, ts); err != nil {
			return nil, err
		}
		key := identity(ld)
		if f, dup := first[key]; dup {
			if err := c.merge(f.at, f.data, i, ld); err != nil {
				return nil, err
			}
			continue
		}
		first[key] = firstLayout{data: i, at: len(c.layouts)}
		if err := m.check(i, ld); err != nil {
			return nil, err
		}
		c.layouts = append(c.layouts, &Layout{data: clone(ld), tables: ts})
		c.layoutOf = append(c.layoutOf, i)
		c.types[ld.RecordType] = true
	}
	return c, nil
}

// mixing finds record types that are given with and without lines of business,
// and groups (record type and line of business) whose parts have a part number
// and none: Choose could not say which layout a record is meant for. It keeps the
// index of the latest layout of each kind, in maps of their own.
type mixing struct {
	withLine, withoutLine map[string]int // by record type
	numbered, unnumbered  map[string]int // by record type, line of business and version
}

func (m *mixing) check(i int, ld LayoutData) error {
	if m.withLine == nil {
		m.withLine, m.withoutLine = map[string]int{}, map[string]int{}
		m.numbered, m.unnumbered = map[string]int{}, map[string]int{}
	}
	group := ld.RecordType + "/" + ld.LineOfBusiness + "/" + ld.Version
	if ld.PartPos != NoPartNumber {
		if j, ok := m.unnumbered[group]; ok {
			return fmt.Errorf("catalog: layout %d has a part number, layout %d has none", i, j)
		}
		m.numbered[group] = i
	} else {
		if j, ok := m.numbered[group]; ok {
			return fmt.Errorf("catalog: layout %d has a part number, layout %d has none", j, i)
		}
		m.unnumbered[group] = i
	}
	if ld.LineOfBusiness != "" {
		if j, ok := m.withoutLine[ld.RecordType]; ok {
			return fmt.Errorf("catalog: layout %d has a line of business, layout %d has none", i, j)
		}
		m.withLine[ld.RecordType] = i
	} else {
		if j, ok := m.withLine[ld.RecordType]; ok {
			return fmt.Errorf("catalog: layout %d has a line of business, layout %d has none", j, i)
		}
		m.withoutLine[ld.RecordType] = i
	}
	return nil
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// identity is the same for layouts that no record can tell apart: same record
// type, line of business, part number, its position, version and discriminators
// (in any order). It is only a map key, never shown.
func identity(l LayoutData) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%q %q %q %d %q", l.RecordType, l.LineOfBusiness, l.Part, l.PartPos, l.Version)
	for _, d := range sortedDiscriminators(l) {
		fmt.Fprintf(&b, " %d:%q:%t", d.Pos, d.Values, d.Weak) // quoted: no value can imitate another
	}
	return b.String()
}

func newLines(entries []LineOfBusinessData) (map[string]LineOfBusinessData, error) {
	lines := make(map[string]LineOfBusinessData, len(entries))
	for i, e := range entries {
		if err := validateLine(e); err != nil {
			return nil, fmt.Errorf("catalog: line of business %d: %w", i, err)
		}
		if _, dup := lines[e.Code]; dup {
			return nil, fmt.Errorf("catalog: line of business %d is given twice", i)
		}
		lines[e.Code] = e
	}
	for i, e := range entries {
		if g := lines[e.Group]; e.Group != e.Code && g.Group != "" && g.Group != g.Code {
			return nil, fmt.Errorf("catalog: line of business %d: its group belongs to another group", i)
		}
		if err := checkMainLine(e, lines); err != nil {
			return nil, fmt.Errorf("catalog: line of business %d: %w", i, err)
		}
	}
	return lines, nil
}

// checkMainLine refuses a main line that cannot be followed: one the directory
// does not list, a line that is a member of a group at the same time (its
// records would have two owners), and a chain (a main line that is a subline
// itself, or has a group).
func checkMainLine(e LineOfBusinessData, lines map[string]LineOfBusinessData) error {
	if e.MainLine == "" {
		return nil
	}
	main, ok := lines[e.MainLine]
	switch {
	case !ok:
		return errors.New("the main line is not in the directory")
	case e.Group != "" && e.Group != e.Code:
		return errors.New("a line cannot have a main line and a group")
	case main.MainLine != "":
		return errors.New("the main line is a subline itself")
	case main.Group != "" && main.Group != main.Code:
		return errors.New("the main line uses the records of another line")
	}
	return nil
}

func validateLine(e LineOfBusinessData) error {
	if len(e.Code) != wire.LineOfBusinessLen {
		return fmt.Errorf("code must have %d bytes", wire.LineOfBusinessLen)
	}
	if e.Group != "" && len(e.Group) != wire.LineOfBusinessLen {
		return fmt.Errorf("group must be empty or have %d bytes", wire.LineOfBusinessLen)
	}
	if e.Group == Fallback {
		return errors.New("the fallback is no group")
	}
	if e.MainLine != "" && (len(e.MainLine) != wire.LineOfBusinessLen || e.MainLine == e.Code || e.MainLine == Fallback) {
		return errors.New("the main line must be another line of business with three bytes, not the fallback")
	}
	return nil
}

// sortedDiscriminators returns the discriminators in a canonical order with the
// values of each as a sorted set, so that equal conditions print equally.
func sortedDiscriminators(l LayoutData) []Discriminator {
	d := cloneDiscriminators(l.Discriminators)
	for i := range d {
		slices.Sort(d[i].Values)
		d[i].Values = slices.Compact(d[i].Values)
	}
	slices.SortFunc(d, func(x, y Discriminator) int {
		return cmp.Or(cmp.Compare(x.Pos, y.Pos), slices.Compare(x.Values, y.Values), cmp.Compare(b2i(x.Weak), b2i(y.Weak)))
	})
	return d
}

// cloneDiscriminators copies the discriminators and their values, so that the
// catalog does not follow later changes of the caller's slices.
func cloneDiscriminators(ds []Discriminator) []Discriminator {
	c := slices.Clone(ds)
	for i := range c {
		c[i].Values = slices.Clone(c[i].Values)
	}
	return c
}

// Layouts returns all layouts in the order they were given.
func (c *Catalog) Layouts() iter.Seq[*Layout] { return slices.Values(c.layouts) }

// layoutData returns the data of the layout; a nil layout has none.
func (l *Layout) layoutData() LayoutData {
	if l == nil {
		return LayoutData{}
	}
	return l.data
}

// Source returns the link to the page of the GDV description this layout was made from (the newest
// release that describes it), "" if the catalog does not say or for a nil layout.
func (l *Layout) Source() string { return l.layoutData().Source }

// RecordType returns the four-digit record type, "" for a nil layout.
func (l *Layout) RecordType() string { return l.layoutData().RecordType }

// LineOfBusiness returns the line of business, or "" if the layout holds for all.
func (l *Layout) LineOfBusiness() string { return l.layoutData().LineOfBusiness }

// Part returns the part number.
func (l *Layout) Part() string { return l.layoutData().Part }

// PartPos returns the position of the part number, or NoPartNumber.
func (l *Layout) PartPos() int { return l.layoutData().PartPos }

// Field returns the field with the given name: ErrNoField if there is none (an
// empty name is never found), ErrAmbiguous if several have it. The GDV repeats
// technical names within a part, so lasting code uses FieldAt. A name can fail in
// two ways, which is why Field returns an error where FieldAt, whose position can
// fail in one way, returns a bool.
func (l *Layout) Field(name string) (Field, error) {
	if name == "" {
		return Field{}, ErrNoField
	}
	var found []Field
	for _, f := range l.layoutData().Fields {
		if f.Name == name {
			found = append(found, f)
		}
	}
	switch len(found) {
	case 0:
		return Field{}, ErrNoField
	case 1:
		return found[0], nil
	default:
		return Field{}, ErrAmbiguous
	}
}

// FieldAt returns the field that starts at pos.
func (l *Layout) FieldAt(pos int) (Field, bool) {
	for _, f := range l.layoutData().Fields {
		if f.Pos == pos {
			return f, true
		}
	}
	return Field{}, false
}

// Sign returns the sign field that belongs to the amount f: the field directly
// behind it, if it is one byte long and has the table of signs (exactly the keys
// "+" and "-"). ok is false if f is not a numeric field of the layout or no such
// field follows it. The description names every sign "Vorzeichen", so the
// pairing is by position and table, never by name; the one field named
// "Vorzeichen" with the keys "0" and "1" (record 0410) is no sign.
func (l *Layout) Sign(f Field) (sign Field, ok bool) {
	if own, found := l.FieldAt(f.Pos); !found || own != f || f.Kind != Numeric {
		return Field{}, false
	}
	next, found := l.FieldAt(f.End() + 1)
	if !found || next.Len != 1 || !l.tables.isSigns(next.Table) {
		return Field{}, false
	}
	return next, true
}

// Version returns the header version the layout is described for, or "" if the
// description does not say. The version of a layout is not the version of a
// file: a record type keeps its layout across releases as long as nothing in it
// moved.
func (l *Layout) Version() string { return l.layoutData().Version }

// Fields returns the fields in the order they were given.
func (l *Layout) Fields() iter.Seq[Field] { return slices.Values(l.layoutData().Fields) }

func clone(ld LayoutData) LayoutData {
	ld.Discriminators = cloneDiscriminators(ld.Discriminators)
	ld.Fields = slices.Clone(ld.Fields)
	return ld
}

// validate checks layout i; its errors say where (layout, field), never what.
func validate(i int, ld LayoutData, ts tables) error {
	if err := validateLayout(ld); err != nil {
		return fmt.Errorf("catalog: layout %d: %w", i, err)
	}
	return validateFields(i, ld.Fields, ts)
}

func validateLayout(ld LayoutData) error {
	if len(ld.RecordType) != wire.RecordTypeLen {
		return fmt.Errorf("record type must have %d bytes", wire.RecordTypeLen)
	}
	if ld.LineOfBusiness != "" && len(ld.LineOfBusiness) != wire.LineOfBusinessLen {
		return fmt.Errorf("line of business must be empty or have %d bytes", wire.LineOfBusinessLen)
	}
	if len(ld.Part) != partLen {
		return fmt.Errorf("part must have %d byte", partLen)
	}
	if ld.PartPos != NoPartNumber && !inRecord(ld.PartPos, partLen) {
		return fmt.Errorf("part position %d outside the record", ld.PartPos)
	}
	for _, d := range ld.Discriminators {
		if err := validateDiscriminator(d); err != nil {
			return fmt.Errorf("discriminator at position %d: %w", d.Pos, err)
		}
	}
	if ld.Version != "" && !versionPattern(ld.Version) {
		return errors.New("version must be digits.digits")
	}
	if err := checkLink(ld.Source); err != nil {
		return fmt.Errorf("source %w", err)
	}
	return nil
}

func validateDiscriminator(d Discriminator) error {
	if len(d.Values) == 0 {
		return errors.New("has no value")
	}
	n := len(d.Values[0])
	if !inRecord(d.Pos, n) {
		return errors.New("is empty or outside the record")
	}
	if slices.ContainsFunc(d.Values, func(v string) bool { return len(v) != n }) {
		return errors.New("values differ in length")
	}
	if d.Weak && len(d.Values) != 1 {
		return errors.New("is weak and needs exactly one value")
	}
	return nil
}

func validateFields(layoutIndex int, fields []Field, ts tables) error {
	var taken [RecordLen + 1]bool
	for j, f := range fields {
		if err := validateField(f, ts); err != nil {
			return fmt.Errorf("catalog: layout %d, field %d: %w", layoutIndex, j, err)
		}
		for p := f.Pos; p <= f.End(); p++ {
			if taken[p] {
				return fmt.Errorf("catalog: layout %d, field %d: overlaps another field at position %d", layoutIndex, j, p)
			}
			taken[p] = true
		}
	}
	return nil
}

func validateField(f Field, ts tables) error {
	if !inRecord(f.Pos, f.Len) {
		return fmt.Errorf("position %d, length %d outside the record", f.Pos, f.Len)
	}
	if f.Table != "" && !ts.has(f.Table) {
		return errors.New("value table does not exist")
	}
	if err := validateNumberFlags(f); err != nil {
		return err
	}
	switch f.Kind {
	case Alphanumeric:
		if f.Decimals != 0 {
			return errors.New("decimals only on numeric fields")
		}
	case Date:
		if f.Decimals != 0 || f.Len != wire.DateLen {
			return fmt.Errorf("a date has %d bytes and no decimals", wire.DateLen)
		}
	case Numeric:
		if f.Decimals < 0 || f.Decimals >= f.Len {
			return fmt.Errorf("decimals %d do not fit into length %d", f.Decimals, f.Len)
		}
	default:
		return fmt.Errorf("unknown kind %d", f.Kind)
	}
	return nil
}

// validateNumberFlags checks the flags that only a number can have.
func validateNumberFlags(f Field) error {
	if f.AlwaysNegative && f.Kind != Numeric {
		return errors.New("always negative only on numeric fields")
	}
	if f.DecimalsUnstated && (f.Kind != Numeric || f.Decimals != 0) {
		return errors.New("unstated decimals only on numeric fields without decimals")
	}
	return nil
}

// inRecord reports whether length bytes from the 1-based pos lie within a record.
// The end is compared as a length, never as pos+length: a crafted file may hold
// numbers near the largest int, and a sum would wrap around.
func inRecord(pos, length int) bool {
	return pos >= 1 && pos <= RecordLen && length >= 1 && length <= RecordLen-pos+1
}

// Discriminators returns the conditions a record needs for the layout, as a copy.
func (l *Layout) Discriminators() []Discriminator {
	return cloneDiscriminators(l.layoutData().Discriminators)
}

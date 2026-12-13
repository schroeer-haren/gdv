// SPDX-License-Identifier: MIT

package catalog

import (
	"cmp"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
)

// MaxFileSize is the most bytes Load accepts of a catalog file once it is
// unpacked. A catalog of the whole portfolio has about a tenth of it.
const MaxFileSize = 8 << 20

// fileFormat is the format number written to and required of a catalog file.
// Format 2 replaced the single discriminator value of format 1 by a list.
// Format 3 added the versions of a catalog: the releases, the header slots and
// the filler flag of a field. Format 4 added the flag of an amount that is always
// negative: read with format 3 it would come out positive. Format 5 added the flag of
// a number whose decimal places the description does not state: read with format 4
// it would come out as a whole number.
const fileFormat = 5

// The file is gzip-compressed JSON. The structs below are the file format and
// nothing else, so that renaming a Go field never changes a file.
type fileJSON struct {
	Format  int          `json:"format"`
	Sources []sourceJSON `json:"sources,omitempty"`
	Layouts []layoutJSON `json:"layouts,omitempty"`
	Lines   []lineJSON   `json:"linesOfBusiness,omitempty"`
	Tables  []tableJSON  `json:"tables,omitempty"`
	// Both change which layout is chosen.
	Releases    []releaseJSON `json:"releases,omitempty"`
	HeaderSlots []slotJSON    `json:"headerSlots,omitempty"`
}

type releaseJSON struct {
	Date     string        `json:"date"`
	Versions []versionJSON `json:"versions,omitempty"`
}

type versionJSON struct {
	RecordType string `json:"recordType"`
	Line       string `json:"line,omitempty"`
	Version    string `json:"version"`
}

type slotJSON struct {
	HeaderVersion string `json:"headerVersion"`
	Part          string `json:"part"`
	Pos           int    `json:"pos"`
	RecordType    string `json:"recordType"`
	Line          string `json:"line,omitempty"`
}

type sourceJSON struct {
	Name   string `json:"name,omitempty"`
	Date   string `json:"date,omitempty"`
	SHA256 string `json:"sha256,omitempty"`
	URL    string `json:"url,omitempty"`
}

type layoutJSON struct {
	RecordType     string              `json:"recordType"`
	LineOfBusiness string              `json:"lineOfBusiness,omitempty"`
	Part           string              `json:"part"`
	PartPos        int                 `json:"partPos"`
	Version        string              `json:"version,omitempty"`
	Discriminators []discriminatorJSON `json:"discriminators,omitempty"`
	Fields         []fieldJSON         `json:"fields,omitempty"`
	// Source and the URL of a source are for people: older readers ignore them, so they need no new format number.
	Source string `json:"source,omitempty"`
}

// A field that changes how a record is read or a layout chosen is always written
// and has no omitempty: it belongs to the contract of the format number.
type discriminatorJSON struct {
	Pos    int      `json:"pos"`
	Values []string `json:"values"`
	Weak   bool     `json:"weak"`
}

type lineJSON struct {
	Code          string `json:"code"`
	Group         string `json:"group"`
	NoLineRecords bool   `json:"noLineRecords"`
	// MainLine only adds candidates and never changes a choice, so a file without it is still format 5.
	MainLine string `json:"mainLine,omitempty"`
}

type fieldJSON struct {
	Name     string `json:"name,omitempty"`
	Pos      int    `json:"pos"`
	Len      int    `json:"len"`
	Kind     string `json:"kind"`
	Decimals int    `json:"decimals,omitempty"`
	Table    string `json:"table,omitempty"`
	Filler   bool   `json:"filler,omitempty"`
	// AlwaysNegative changes the sign of the number a caller reads.
	AlwaysNegative bool `json:"alwaysNegative,omitempty"`
	// DecimalsUnstated changes whether a caller can read the number at all.
	DecimalsUnstated bool `json:"decimalsUnstated,omitempty"`
}

type tableJSON struct {
	Name    string      `json:"name"`
	Entries []entryJSON `json:"entries,omitempty"`
}

type entryJSON struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

// kindNames are the names of the kinds in the file; a new kind needs a new name.
var kindNames = map[Kind]string{Alphanumeric: "alphanumeric", Numeric: "numeric", Date: "date"}

// Load reads a catalog file as Save writes it and checks it like New does.
//
// At most MaxFileSize bytes are read once unpacked, so a hostile file cannot use
// more memory than that; more is ErrFileTooLarge. A format number other than the one
// this version writes is ErrFormat, but fields this version does not know are
// ignored: a newer catalog may add information without breaking older readers.
// Errors never contain the content of the file.
func Load(r io.Reader) (*Catalog, error) {
	zr, err := gzip.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFormat, err)
	}
	zr.Multistream(false) // one member: nothing follows that Load would not check
	raw, err := io.ReadAll(io.LimitReader(zr, MaxFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFormat, err)
	}
	if len(raw) > MaxFileSize {
		return nil, ErrFileTooLarge
	}
	var f fileJSON
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("%w: not valid JSON", ErrFormat)
	}
	if f.Format != fileFormat {
		return nil, fmt.Errorf("%w: format number %d, want %d", ErrFormat, f.Format, fileFormat)
	}
	d, err := f.data()
	if err != nil {
		return nil, err
	}
	return New(d)
}

func (f fileJSON) data() (Data, error) {
	var d Data
	for _, s := range f.Sources {
		d.Sources = append(d.Sources, Source(s))
	}
	for i := range f.Layouts {
		l := &f.Layouts[i]
		ld := LayoutData{
			RecordType: l.RecordType, LineOfBusiness: l.LineOfBusiness, Part: l.Part, PartPos: l.PartPos, Version: l.Version, Source: l.Source,
		}
		for _, x := range l.Discriminators {
			ld.Discriminators = append(ld.Discriminators, Discriminator(x))
		}
		for j, fj := range l.Fields {
			k, ok := kindByName(fj.Kind)
			if !ok {
				return Data{}, fmt.Errorf("%w: unknown field kind in layout %d, field %d", ErrFormat, i, j)
			}
			ld.Fields = append(ld.Fields, Field{Name: fj.Name, Pos: fj.Pos, Len: fj.Len, Kind: k, Decimals: fj.Decimals, Table: fj.Table, Filler: fj.Filler, AlwaysNegative: fj.AlwaysNegative, DecimalsUnstated: fj.DecimalsUnstated})
		}
		d.Layouts = append(d.Layouts, ld)
	}
	for _, l := range f.Lines {
		d.LinesOfBusiness = append(d.LinesOfBusiness, LineOfBusinessData(l))
	}
	for _, r := range f.Releases {
		rd := ReleaseData{Date: r.Date}
		for _, v := range r.Versions {
			rd.Versions = append(rd.Versions, VersionData(v))
		}
		d.Releases = append(d.Releases, rd)
	}
	for _, s := range f.HeaderSlots {
		d.HeaderSlots = append(d.HeaderSlots, HeaderSlotData(s))
	}
	for _, t := range f.Tables {
		td := TableData{Name: t.Name}
		for _, e := range t.Entries {
			td.Entries = append(td.Entries, Entry(e))
		}
		d.Tables = append(d.Tables, td)
	}
	return d, nil
}

func kindByName(name string) (Kind, bool) {
	for k, n := range kindNames {
		if n == name {
			return k, true
		}
	}
	return 0, false
}

// Save writes the catalog as a catalog file: gzip-compressed JSON that Load reads.
//
// The bytes depend only on the catalog, not on time or map order, so equal
// catalogs give equal files. That holds for one version of Go: the compressor is
// not promised to stay the same, so compare catalogs by Load, not by file hash.
//
// The file format (its format number, see ErrFormat) is not part of the promise of
// version 1 of the library: a later version may write another format, and Load
// refuses a format it does not know. Keep the data you need as Go source or
// rebuild the file; do not archive catalog files as the only copy.
func (c *Catalog) Save(w io.Writer) error {
	zw := gzip.NewWriter(w)
	if err := json.NewEncoder(zw).Encode(c.file()); err != nil {
		return err
	}
	return zw.Close()
}

func (c *Catalog) file() fileJSON {
	f := fileJSON{Format: fileFormat}
	for _, s := range c.sources {
		f.Sources = append(f.Sources, sourceJSON(s))
	}
	for _, l := range c.layouts {
		lj := layoutJSON{
			RecordType: l.data.RecordType, LineOfBusiness: l.data.LineOfBusiness, Part: l.data.Part, PartPos: l.data.PartPos, Version: l.data.Version, Source: l.data.Source,
		}
		for _, d := range l.data.Discriminators {
			lj.Discriminators = append(lj.Discriminators, discriminatorJSON(d))
		}
		for _, fl := range l.data.Fields {
			lj.Fields = append(lj.Fields, fieldJSON{
				Name: fl.Name, Pos: fl.Pos, Len: fl.Len, Kind: kindNames[fl.Kind], Decimals: fl.Decimals, Table: fl.Table, Filler: fl.Filler, AlwaysNegative: fl.AlwaysNegative, DecimalsUnstated: fl.DecimalsUnstated,
			})
		}
		f.Layouts = append(f.Layouts, lj)
	}
	for _, code := range slices.Sorted(maps.Keys(c.lines)) { // a map: sorted, so the file is deterministic
		f.Lines = append(f.Lines, lineJSON(c.lines[code]))
	}
	for _, t := range c.tableList {
		tj := tableJSON{Name: t.name}
		for _, e := range t.entries {
			tj.Entries = append(tj.Entries, entryJSON(e))
		}
		f.Tables = append(f.Tables, tj)
	}
	for _, r := range c.releases {
		rj := releaseJSON{Date: r.date}
		for _, k := range slices.SortedFunc(maps.Keys(r.versions), func(a, b versionKey) int {
			return cmp.Or(strings.Compare(a.recordType, b.recordType), strings.Compare(a.line, b.line))
		}) {
			rj.Versions = append(rj.Versions, versionJSON{RecordType: k.recordType, Line: k.line, Version: r.versions[k]})
		}
		f.Releases = append(f.Releases, rj)
	}
	for _, hv := range c.headerVersions {
		for _, s := range c.slots[hv] {
			f.HeaderSlots = append(f.HeaderSlots, slotJSON(s))
		}
	}
	return f
}

// checkUTF8 refuses text the file cannot hold: JSON would replace invalid bytes
// and the catalog read back would differ from the one saved. Error messages name
// where the text sits, not what it is.
func checkUTF8(d Data) error {
	check := func(where, s string) error {
		if !utf8.ValidString(s) {
			return fmt.Errorf("catalog: %s is not valid UTF-8", where)
		}
		return nil
	}
	for _, s := range d.Sources {
		if err := errors.Join(check("source name", s.Name), check("source date", s.Date), check("source hash", s.SHA256), check("source URL", s.URL)); err != nil {
			return err
		}
	}
	for i := range d.Layouts {
		if err := checkLayoutUTF8(fmt.Sprintf("layout %d", i), d.Layouts[i], check); err != nil {
			return err
		}
	}
	for i, l := range d.LinesOfBusiness {
		if err := errors.Join(check(fmt.Sprintf("line of business %d code", i), l.Code), check(fmt.Sprintf("line of business %d group", i), l.Group)); err != nil {
			return err
		}
	}
	if err := checkVersionsUTF8(d, check); err != nil {
		return err
	}
	for _, t := range d.Tables {
		err := check("table name", t.Name)
		for _, e := range t.Entries {
			err = errors.Join(err, check("table entry", e.Key), check("table entry", e.Text))
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// checkVersionsUTF8 checks the texts of the releases and the header slots.
func checkVersionsUTF8(d Data, check func(where, s string) error) error {
	for i, r := range d.Releases {
		err := check(fmt.Sprintf("release %d date", i), r.Date)
		for _, v := range r.Versions {
			err = errors.Join(err, check(fmt.Sprintf("release %d record type", i), v.RecordType), check(fmt.Sprintf("release %d line of business", i), v.Line))
		}
		if err != nil {
			return err
		}
	}
	for i, s := range d.HeaderSlots {
		where := fmt.Sprintf("header slot %d", i)
		if err := errors.Join(check(where+" header version", s.HeaderVersion), check(where+" part", s.Part),
			check(where+" record type", s.RecordType), check(where+" line of business", s.Line)); err != nil {
			return err
		}
	}
	return nil
}

func checkLayoutUTF8(where string, l LayoutData, check func(where, s string) error) error {
	err := errors.Join(check(where+" record type", l.RecordType), check(where+" line of business", l.LineOfBusiness),
		check(where+" part", l.Part), check(where+" version", l.Version), check(where+" source", l.Source))
	for _, x := range l.Discriminators {
		for _, v := range x.Values {
			err = errors.Join(err, check(where+" discriminator", v))
		}
	}
	for _, f := range l.Fields {
		err = errors.Join(err, check(where+" field name", f.Name), check(where+" field table", f.Table))
	}
	return err
}

// versionPattern reports whether v is two numbers without leading zeros
// separated by a dot, so that versions can be compared as numbers (2.10 is newer
// than 2.9), never as text, and have one spelling each.
func versionPattern(v string) bool {
	major, minor, found := strings.Cut(v, ".")
	return found && canonicalNumber(major) && canonicalNumber(minor)
}

func canonicalNumber(s string) bool {
	digits := s != "" && !strings.ContainsFunc(s, func(r rune) bool { return r < '0' || r > '9' })
	return digits && (s == "0" || s[0] != '0')
}

// maxLinkLen bounds a link of a source; the longest page name of the GDV is a tenth of it.
const maxLinkLen = 256

// checkLink accepts "" or an https link without blanks and control characters, which a program may
// show or open.
func checkLink(s string) error {
	switch rest, ok := strings.CutPrefix(s, "https://"); {
	case s == "":
		return nil
	case !ok || rest == "":
		return errors.New("must be empty or an https link")
	case len(s) > maxLinkLen:
		return fmt.Errorf("link is longer than %d bytes", maxLinkLen)
	case strings.ContainsFunc(s, func(r rune) bool { return r <= ' ' || r == 0x7f }):
		return errors.New("link has a blank or control character")
	}
	return nil
}

// sha256HexLen is the length of a SHA-256 hash written in hex.
const sha256HexLen = 64

// checkSources requires every source to carry the hash that identifies the
// description file: "release 2023" circulates in several versions.
func checkSources(sources []Source) error {
	for i, s := range sources {
		if len(s.SHA256) != sha256HexLen || strings.ContainsFunc(s.SHA256, func(r rune) bool {
			return (r < '0' || r > '9') && (r < 'a' || r > 'f')
		}) {
			return fmt.Errorf("catalog: source %d: SHA-256 must be %d lowercase hex digits", i, sha256HexLen)
		}
		if err := checkLink(s.URL); err != nil {
			return fmt.Errorf("catalog: source %d: URL %w", i, err)
		}
	}
	return nil
}

// Data returns the open description the catalog holds: New(c.Data()) is a catalog equal to c. Layouts
// that New merged are one, and their order is that of Layouts. The nil and zero catalogs give no data.
// It is how the generated code of this package is written (./dev.sh catalog-gen). It panics only if an invariant
// of the catalog is broken (a field kind the file format has no name for), which New excludes: no input can cause it.
func (c *Catalog) Data() Data {
	d, err := c.file().data()
	if err != nil { // file only writes the kinds it knows
		panic("catalog: " + err.Error())
	}
	return d
}

// SPDX-License-Identifier: MIT

// Package gdvgen writes the description of the GDV that a catalog holds as Go source for package catalog:
// one file per record type, a file of value tables and one for the rest, which package catalog turns into
// the catalog Default returns. The files are readable on purpose: each layout and field is a literal with a
// comment that names its source, and every place where a supplement corrected or completed the description
// carries a comment that says what and why, so that the review of a new release is the review of a diff.
//
// The transfer happens once per release. The files are maintained by hand afterwards, so Write never
// overwrites a file: a new release is generated into a directory of its own and merged by hand.
//
// Notes and origins (gdvdesc.Provenance) are placed exactly: a note belongs to one layout (record type, part,
// version, subtype) and one field, and Render fails if a note finds no layout, no field at its position, another
// name, or (S8) other decimals, rather than writing a comment at the wrong place.
package gdvgen

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"go/format"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
)

const (
	// filePrefix and fileSuffix name the generated files: data_0200.go, data_tables.go, data_index.go.
	filePrefix = "data_"
	fileSuffix = ".go"
	// mark starts the second paragraph of every file: the statement that the code was transferred once.
	mark = "// Transferred once on "
)

// maxFileSize is the size above which the layouts of a record type are split into several files: the pre-commit
// hook refuses a file of 1 MB and more. It is the size after gofmt. A variable so that a test can split a small file.
var maxFileSize = 700 << 10

// Options say when and from which provenance the code is written.
type Options struct {
	// Date is the day of the transfer, YYYY-MM-DD; it goes into the header of every file.
	Date string
	// Provenance holds the notes of the supplements and the origins of the layouts (gdvdesc.BuildNoted), of all releases.
	Provenance gdvdesc.Provenance
	// Appendices say in which releases each appendix has a page, so that a table links a page that exists.
	Appendices []AppendixOrigin
}

// AppendixOrigin says that the release of the year (a portfolio release, or the statements) has a page for the appendix.
type AppendixOrigin struct {
	Number    int
	Year      string
	Statement bool
}

// Render returns the files, by name, that hold the data.
func Render(d catalog.Data, o Options) (map[string][]byte, error) {
	if o.Date == "" {
		return nil, errors.New("gdvgen: no date of the transfer")
	}
	pl, err := newPlan(d, o.Provenance)
	if err != nil {
		return nil, err
	}
	h := header(o.Date, d.Releases)
	byType := map[string][]catalog.LayoutData{}
	for i := range d.Layouts {
		l := d.Layouts[i]
		l.Source = pl.info[gdvdesc.PartIdentity(l)].source
		byType[l.RecordType] = append(byType[l.RecordType], l)
	}
	e := &emitter{head: h, plan: pl, files: map[string][]byte{}}
	for _, t := range slices.Sorted(maps.Keys(byType)) {
		if err := e.emit(t, byType[t], true); err != nil {
			return nil, err
		}
	}
	for name, src := range map[string][]byte{
		filePrefix + "tables" + fileSuffix: tablesFile(h, d.Tables, o.Appendices),
		filePrefix + "index" + fileSuffix:  indexFile(h, d, e.functions),
	} {
		formatted, err := format.Source(src)
		if err != nil {
			return nil, fmt.Errorf("gdvgen: %s: %w", name, err)
		}
		e.files[name] = formatted
	}
	return e.files, nil
}

// Write renders the data into dir. It refuses to overwrite a file: once transferred, the code is maintained by
// hand, and a later release is generated into a directory of its own.
func Write(dir string, d catalog.Data, o Options) error {
	files, err := Render(d, o)
	if err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return fmt.Errorf("gdvgen: %s exists in %s; generate into an empty directory", name, dir)
		}
	}
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), src, 0o644); err != nil { //nolint:gosec // source code, read by everyone
			return err
		}
	}
	return nil
}

// header is the start of every file: the license line and the statement that the code is maintained by hand.
func header(date string, releases []catalog.ReleaseData) string {
	years := make([]string, 0, len(releases))
	for _, r := range slices.Backward(releases) {
		years = append(years, r.Date[:len("2006")])
	}
	return "// SPDX-License-Identifier: MIT\n\n" + mark + date + " from the public pages of the GDV description (releases " + strings.Join(years, ", ") +
		"; the index pages are listed in data_index.go)\n// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;\n" +
		"// a change needs a comment with its source or evidence and a test.\n\n"
}

// info is what the provenance says of one layout.
type info struct {
	years  []string // the releases that described it, oldest first
	source string   // the page of the newest of them
	notes  []groupedNote
}

// plan places the notes and origins on the layouts.
type plan struct{ info map[string]*info }

// groupedNote is one correction at a layout, with the releases it was applied to.
type groupedNote struct {
	pos      int
	id, text string
	years    []string
}

func (g groupedNote) comment() string {
	where := ""
	if g.pos != 0 {
		where = fmt.Sprintf(" at position %d", g.pos)
	}
	return fmt.Sprintf("Supplement %s%s (release %s): %s. Evidence: docs/edge-cases.md, \"Official description (supplements)\".", g.id, where, strings.Join(g.years, ", "), g.text)
}

// newPlan gives every layout its releases, its page and its notes, and fails if the provenance does not fit the data: a
// layout without origin, a note without layout or field, a field of another name, or other decimals than S8 set.
func newPlan(d catalog.Data, p gdvdesc.Provenance) (*plan, error) {
	pl := &plan{info: map[string]*info{}}
	layouts := map[string][]*catalog.LayoutData{}
	for i := range d.Layouts {
		id := gdvdesc.PartIdentity(d.Layouts[i])
		layouts[id] = append(layouts[id], &d.Layouts[i])
		pl.info[id] = &info{}
	}
	newest := pl.addOrigins(p.Origins)
	for id, in := range pl.info {
		if len(in.years) == 0 {
			return nil, fmt.Errorf("gdvgen: layout %s has no origin in the provenance", layoutName(layouts[id][0]))
		}
		slices.Sort(in.years)
	}
	for _, n := range p.Notes {
		in, ok := pl.info[n.Layout]
		if !ok {
			return nil, fmt.Errorf("gdvgen: the note of %s (%s) at position %d belongs to no layout", n.ID, n.Release, n.Pos)
		}
		for _, l := range layouts[n.Layout] {
			if err := checkNote(n, l, newest[n.Layout]); err != nil {
				return nil, err
			}
		}
		in.addNote(n)
	}
	for _, in := range pl.info {
		in.sortNotes()
	}
	return pl, nil
}

// addOrigins gives every layout the years of its origins and the page of the newest; it returns the newest year of each.
func (pl *plan) addOrigins(origins []gdvdesc.Origin) map[string]string {
	newest := map[string]string{}
	for _, o := range origins {
		in, ok := pl.info[o.Layout]
		if !ok {
			continue // a part that the merge replaced by another description of the same layout is not in the data
		}
		if !slices.Contains(in.years, o.Release) {
			in.years = append(in.years, o.Release)
		}
		if o.Release >= newest[o.Layout] {
			newest[o.Layout], in.source = o.Release, o.Source
		}
	}
	return newest
}

// addNote adds the correction once, with every release it applies to.
func (in *info) addNote(n gdvdesc.Note) {
	i := slices.IndexFunc(in.notes, func(g groupedNote) bool { return g.pos == n.Pos && g.id == n.ID && g.text == n.Text })
	if i < 0 {
		in.notes = append(in.notes, groupedNote{pos: n.Pos, id: n.ID, text: n.Text})
		i = len(in.notes) - 1
	}
	if !slices.Contains(in.notes[i].years, n.Release) {
		in.notes[i].years = append(in.notes[i].years, n.Release)
	}
}

func (in *info) sortNotes() {
	for i := range in.notes {
		slices.Sort(in.notes[i].years)
	}
	slices.SortStableFunc(in.notes, func(a, b groupedNote) int {
		return cmp.Or(cmp.Compare(a.pos, b.pos), cmp.Compare(a.id, b.id), cmp.Compare(a.text, b.text))
	})
}

// checkNote requires the layout to have what the note speaks of. The names of a layout are those of the newest release
// that described it (a later release corrects names within a version), so a name is compared only for a note of that release.
func checkNote(n gdvdesc.Note, l *catalog.LayoutData, newest string) error {
	if n.Pos == 0 {
		return nil
	}
	for _, f := range l.Fields {
		if f.Pos != n.Pos {
			continue
		}
		switch {
		case n.Field != "" && n.Release == newest && f.Name != n.Field:
			return fmt.Errorf("gdvgen: the note of %s (%s) at position %d of %s names another field than the layout has there", n.ID, n.Release, n.Pos, layoutName(l))
		case n.HasDecimals && f.Decimals != n.Decimals:
			return fmt.Errorf("gdvgen: the note of %s (%s) at position %d of %s says %d decimals, the layout has %d", n.ID, n.Release, n.Pos, layoutName(l), n.Decimals, f.Decimals)
		}
		return nil
	}
	return fmt.Errorf("gdvgen: the note of %s (%s) at position %d of %s: no field starts there", n.ID, n.Release, n.Pos, layoutName(l))
}

// layoutName names a layout in errors: record type, line, part, version (never content).
func layoutName(l *catalog.LayoutData) string {
	return fmt.Sprintf("%s/%s/%s v%s", l.RecordType, l.LineOfBusiness, l.Part, l.Version)
}

// layoutsFile writes the layouts of one record type as the function layouts<type>.
func layoutsFile(h, name string, layouts []catalog.LayoutData, pl *plan) []byte {
	var b bytes.Buffer
	b.WriteString(h)
	fmt.Fprintf(&b, "package catalog\n\n// layouts%[1]s returns the layouts of %[1]s (a record type, with its line of business if the record type did not fit one file).\nfunc layouts%[1]s() []LayoutData {\n\treturn []LayoutData{\n", name)
	for i := range layouts {
		l := &layouts[i]
		in := pl.info[gdvdesc.PartIdentity(*l)]
		for _, line := range layoutComment(l, in) {
			fmt.Fprintf(&b, "// %s\n", line)
		}
		for _, n := range in.notes {
			if n.pos == 0 {
				fmt.Fprintf(&b, "// %s\n", n.comment())
			}
		}
		layoutLiteral(&b, l, in.notes)
	}
	b.WriteString("}\n}\n")
	return b.Bytes()
}

// layoutLiteral writes the layout as a literal; the notes of a position stand above the field that starts there.
func layoutLiteral(b *bytes.Buffer, l *catalog.LayoutData, own []groupedNote) {
	fmt.Fprintf(b, "{\nRecordType: %s,", quote(l.RecordType))
	switch l.LineOfBusiness {
	case "":
	case catalog.Fallback:
		b.WriteString(" LineOfBusiness: Fallback,")
	default:
		fmt.Fprintf(b, " LineOfBusiness: %s,", quote(l.LineOfBusiness))
	}
	fmt.Fprintf(b, " Part: %s, PartPos: %s,", quote(l.Part), partPos(l.PartPos))
	if l.Version != "" {
		fmt.Fprintf(b, " Version: %s,", quote(l.Version))
	}
	b.WriteString("\n")
	if l.Source != "" {
		fmt.Fprintf(b, "Source: %s,\n", quote(l.Source))
	}
	if len(l.Discriminators) > 0 {
		b.WriteString("Discriminators: []Discriminator{\n")
		for _, d := range l.Discriminators {
			fmt.Fprintf(b, "{Pos: %d, Values: %s", d.Pos, stringList(d.Values))
			if d.Weak {
				b.WriteString(", Weak: true")
			}
			b.WriteString("},\n")
		}
		b.WriteString("},\n")
	}
	b.WriteString("Fields: []Field{\n")
	for _, f := range l.Fields {
		for _, n := range own {
			if n.pos == f.Pos {
				fmt.Fprintf(b, "// %s\n", n.comment())
			}
		}
		fieldLine(b, f)
	}
	b.WriteString("},\n},\n")
}

// layoutComment says what a layout is, in English: its identity, the releases that described it and where its page is.
func layoutComment(l *catalog.LayoutData, in *info) []string {
	line := fmt.Sprintf("Record type %s, part %s", l.RecordType, l.Part)
	switch l.LineOfBusiness {
	case "":
	case catalog.Fallback:
		line += ", fallback layout of the lines of business"
	default:
		line += ", line of business " + l.LineOfBusiness
	}
	if l.Version != "" {
		line += ", version " + l.Version
	}
	line += ". Described in the releases " + strings.Join(in.years, ", ") + "."
	if in.source == "" {
		return []string{line}
	}
	return []string{line, "Source (the newest of them): " + in.source}
}

// fieldLine writes one field as a literal with a comment on its place and kind.
func fieldLine(b *bytes.Buffer, f catalog.Field) {
	fmt.Fprintf(b, "{")
	if f.Name != "" {
		fmt.Fprintf(b, "Name: %s, ", quote(f.Name))
	}
	fmt.Fprintf(b, "Pos: %d, Len: %d", f.Pos, f.Len)
	switch f.Kind {
	case catalog.Alphanumeric:
	case catalog.Numeric:
		b.WriteString(", Kind: Numeric")
	case catalog.Date:
		b.WriteString(", Kind: Date")
	}
	if f.Decimals != 0 {
		fmt.Fprintf(b, ", Decimals: %d", f.Decimals)
	}
	if f.DecimalsUnstated {
		b.WriteString(", DecimalsUnstated: true")
	}
	if f.Table != "" {
		fmt.Fprintf(b, ", Table: %s", quote(f.Table))
	}
	if f.Filler {
		b.WriteString(", Filler: true")
	}
	if f.AlwaysNegative {
		b.WriteString(", AlwaysNegative: true")
	}
	fmt.Fprintf(b, "}, // %s\n", fieldComment(f))
}

// fieldComment describes what the field holds, in English.
func fieldComment(f catalog.Field) string {
	where := fmt.Sprintf("%d", f.Pos)
	if f.Len > 1 {
		where = fmt.Sprintf("%d-%d", f.Pos, f.End())
	}
	var what string
	switch {
	case f.Filler:
		what = "filler, blank"
	case f.Kind == catalog.Date:
		what = "date DDMMYYYY, unknown parts as 00"
	case f.Kind == catalog.Numeric && f.DecimalsUnstated:
		what = "number, decimal places not stated"
	case f.Kind == catalog.Numeric && f.Decimals > 0:
		what = fmt.Sprintf("number, %d decimals", f.Decimals)
	case f.Kind == catalog.Numeric:
		what = "number, no decimals"
	default:
		what = "text"
	}
	if f.AlwaysNegative {
		what += ", always negative"
	}
	if f.Table != "" {
		what += ", values in table " + f.Table
	}
	return where + " " + what
}

// tablesFile writes the value tables as the function generatedTables.
func tablesFile(h string, tables []catalog.TableData, appendices []AppendixOrigin) []byte {
	var b bytes.Buffer
	b.WriteString(h)
	b.WriteString("package catalog\n\n// generatedTables are the value tables of the appendices; the texts are those of the GDV pages, in German.\nfunc generatedTables() []TableData {\n\treturn []TableData{\n")
	for _, t := range tables {
		fmt.Fprintf(&b, "// %s\n{Name: %s, Entries: []Entry{\n", tableComment(t.Name, appendices), quote(t.Name))
		for _, e := range t.Entries {
			fmt.Fprintf(&b, "{Key: %s, Text: %s},\n", quote(e.Key), quote(e.Text))
		}
		b.WriteString("}},\n")
	}
	b.WriteString("}\n}\n")
	return b.Bytes()
}

// tableComment names the appendix of a table and its page in the newest release that has the page.
func tableComment(name string, appendices []AppendixOrigin) string {
	statement := strings.HasPrefix(name, "abrechnung-anlage-")
	digits := strings.TrimPrefix(strings.TrimPrefix(name, "abrechnung-"), "anlage-")
	n, err := strconv.Atoi(digits)
	if err != nil || !statement && !strings.HasPrefix(name, "anlage-") {
		return "Value table listed on the page of a record part."
	}
	year := ""
	for _, a := range appendices {
		if a.Number == n && a.Statement == statement && a.Year > year {
			year = a.Year
		}
	}
	switch {
	case year == "":
		return fmt.Sprintf("Appendix %d (no release page is known).", n)
	case statement:
		return fmt.Sprintf("Appendix %d of the broker statements. Source: %sanl%d.htm", n, gdvdesc.StatementPages, n)
	}
	return fmt.Sprintf("Appendix %d. Source (newest release that has the page): %sanl%d.htm", n, gdvdesc.PortfolioPages(year), n)
}

// indexFile writes what is not a layout or a table: the sources, the lines of business, the releases with the
// versions of their record types and the version slots of the header, and the list of the layout functions.
func indexFile(h string, d catalog.Data, functions []string) []byte {
	var b bytes.Buffer
	b.WriteString(h)
	b.WriteString("package catalog\n\n// generatedLayouts has the layouts of every record type.\nvar generatedLayouts = []func() []LayoutData{\n")
	for _, t := range functions {
		fmt.Fprintf(&b, "layouts%s,\n", t)
	}
	b.WriteString("}\n\n// generatedRest is the data that is neither layout nor table.\nfunc generatedRest() Data {\n\treturn Data{\n")
	b.WriteString("// The descriptions the catalog was built from, with the index page of each.\nSources: []Source{\n")
	for _, s := range d.Sources {
		fmt.Fprintf(&b, "{Name: %s, Date: %s, SHA256: %s, URL: %s},\n", quote(s.Name), quote(s.Date), quote(s.SHA256), quote(s.URL))
	}
	b.WriteString("},\n// The directory of the lines of business (Appendix 1, " + gdvdesc.PortfolioPages(newestYear) + "anl1.htm).\n// Supplement S5: the column \"Gruppe\" of the directory is free text (\"Nutzung dieser Sparte nach der Satzdefinition von Leben\"), so\n" +
		"// each text of it is mapped by hand to the line whose layouts the line uses, and a line that no text maps keeps its own layouts or\n// has none (NoLineRecords). Evidence: docs/edge-cases.md, \"Official description (supplements)\".\nLinesOfBusiness: []LineOfBusinessData{\n")
	for _, l := range d.LinesOfBusiness {
		fmt.Fprintf(&b, "{Code: %s, Group: %s", quote(l.Code), quote(l.Group))
		if l.NoLineRecords {
			b.WriteString(", NoLineRecords: true")
		}
		if l.MainLine != "" {
			b.WriteString(", MainLine: " + quote(l.MainLine))
		}
		b.WriteString("},\n")
	}
	b.WriteString("},\n// The version of every record type in each release, newest release first.\nReleases: []ReleaseData{\n")
	for _, r := range d.Releases {
		fmt.Fprintf(&b, "{Date: %s, Versions: []VersionData{\n", quote(r.Date))
		for _, v := range r.Versions {
			fmt.Fprintf(&b, "{RecordType: %s, Line: %s, Version: %s},\n", quote(v.RecordType), quote(v.Line), quote(v.Version))
		}
		b.WriteString("}},\n")
	}
	b.WriteString("},\n// Where the header record 0001 holds the version of a record type (the rows of three bytes of " + gdvdesc.PortfolioPages(newestYear) + "ds0001.htm).\n" +
		"// Supplement S6: a slot names a record type without its line (\"- Satzart 0210\") below a heading, or only the title of a page; the\n// line comes from the heading or the title by hand-written rows. Evidence: docs/edge-cases.md, \"Official description (supplements)\".\nHeaderSlots: []HeaderSlotData{\n")
	for _, s := range d.HeaderSlots {
		fmt.Fprintf(&b, "{HeaderVersion: %s, Part: %s, Pos: %d, RecordType: %s, Line: %s},\n", quote(s.HeaderVersion), quote(s.Part), s.Pos, quote(s.RecordType), quote(s.Line))
	}
	b.WriteString("},\n}\n}\n")
	return b.Bytes()
}

// newestYear is the release whose pages the comments of the index name.
const newestYear = "2023"

func quote(s string) string { return strconv.Quote(s) }

// stringList renders a list of strings as a Go literal.
func stringList(v []string) string {
	q := make([]string, len(v))
	for i, s := range v {
		q[i] = quote(s)
	}
	return "[]string{" + strings.Join(q, ", ") + "}"
}

func partPos(p int) string {
	if p == catalog.NoPartNumber {
		return "NoPartNumber"
	}
	return strconv.Itoa(p)
}

// emitter writes layouts into files and remembers their functions, in the order of the files.
type emitter struct {
	head      string
	plan      *plan
	files     map[string][]byte
	functions []string // the names after "layouts"
}

// emit writes the layouts as the file of name. One that is too big for a file (the pre-commit hook refuses 1 MB, measured after
// gofmt) is split by line of business, if it has several and byLine says so, else into two halves named a and b, again as far as needed.
func (e *emitter) emit(name string, layouts []catalog.LayoutData, byLine bool) error {
	src, err := format.Source(layoutsFile(e.head, name, layouts, e.plan))
	if err != nil {
		return fmt.Errorf("gdvgen: %s: %w", name, err)
	}
	if len(src) <= maxFileSize || len(layouts) == 1 {
		e.files[filePrefix+name+fileSuffix] = src
		e.functions = append(e.functions, name)
		return nil
	}
	if byLine {
		var lines []string
		groups := map[string][]catalog.LayoutData{}
		for i := range layouts {
			line := layouts[i].LineOfBusiness
			if _, seen := groups[line]; !seen {
				lines = append(lines, line)
			}
			groups[line] = append(groups[line], layouts[i])
		}
		if len(lines) > 1 {
			slices.Sort(lines)
			for _, line := range lines {
				if err := e.emit(name+"_"+cmp.Or(line, "none"), groups[line], false); err != nil {
					return err
				}
			}
			return nil
		}
	}
	half := len(layouts) / 2
	if err := e.emit(name+"_a", layouts[:half], false); err != nil {
		return err
	}
	return e.emit(name+"_b", layouts[half:], false)
}

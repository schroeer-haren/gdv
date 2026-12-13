// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// Gen makes the fixtures of one catalog.
type Gen struct {
	Cat *catalog.Catalog
	// Salt is put before the name of every stream. The files of the repository are made with
	// the empty salt; the copy guard makes a second set with another one, to tell chance from copying.
	Salt string
}

// stream returns the stream of one fixture.
func (g *Gen) stream(name string) *Stream { return NewStream(g.Salt + name) }

// maxRerolls bounds the draws for one record: a valid record can read back as ambiguous (the part
// of a person number that starts with "3"), and another draw settles it.
const maxRerolls = 40

// Where the count of records sits in the trailers 9999 and 3999.
const (
	posTrailerCount, lenTrailerCount  = 5, 10
	typeTrailer, typeStatementTrailer = "9999", "3999"
	typeStatementStart                = "3001"
)

// release is the layouts a release of the description names, in catalog order.
type release struct {
	date    string
	layouts []*catalog.Layout
}

// release returns the layouts of the release with the date ("" is the newest).
func (g *Gen) release(date string) (release, error) {
	rel, ok := g.Cat.Release(date)
	if !ok {
		return release{}, fmt.Errorf("fixture: the catalog has no release %q", date)
	}
	versions := map[[2]string]string{}
	for _, v := range rel.Versions {
		versions[[2]string{v.RecordType, v.Line}] = v.Version
	}
	out := release{date: rel.Date}
	for l := range g.Cat.Layouts() {
		if want, ok := versions[[2]string{l.RecordType(), l.LineOfBusiness()}]; ok && want == l.Version() {
			out.layouts = append(out.layouts, l)
		}
	}
	return out, nil
}

// statementLayouts returns the layouts of the broker statements (3001 to 3999), in catalog order.
func (g *Gen) statementLayouts() []*catalog.Layout {
	var out []*catalog.Layout
	for l := range g.Cat.Layouts() {
		if l.RecordType()[0] == '3' {
			out = append(out, l)
		}
	}
	return out
}

// pick returns the layouts that the keep function accepts, ordered by record type and part (the
// order of a contract in a file), stable otherwise.
func pick(layouts []*catalog.Layout, keep func(*catalog.Layout) bool) []*catalog.Layout {
	var out []*catalog.Layout
	for _, l := range layouts {
		if keep(l) {
			out = append(out, l)
		}
	}
	slices.SortStableFunc(out, func(a, z *catalog.Layout) int {
		return cmp.Or(cmp.Compare(a.RecordType(), z.RecordType()), cmp.Compare(a.Part(), z.Part()))
	})
	return out
}

// fileBuilder writes one fixture through the public builder and writer.
type fileBuilder struct {
	g         *Gen
	s         *Stream
	fill      *Filler
	opts      []gdv.Option
	buf       bytes.Buffer
	w         *gdv.FileWriter
	header    catalog.Header
	count     int
	statement bool
	trailer   *catalog.Layout
	rerolls   int // draws for a record before it is an error
	err       error
	open      bool // a package is begun and its trailer is not written
	// Written lists, per record written, its layout and what was set: the tests read it back.
	Written []Written
}

// Written is one record of a fixture and the values it was built from.
type Written struct {
	Layout *catalog.Layout
	Sets   []Set
}

// newFile starts the file of a fixture; share is the part of the other fields that is filled. The line ending is
// the writer's alone, the other options also go to the builders of the records.
func (g *Gen) newFile(name string, share int, ending gdv.LineEnding, opts ...gdv.Option) *fileBuilder {
	fb := &fileBuilder{g: g, s: g.stream(name), fill: NewFiller(g.Cat, share), opts: opts, rerolls: maxRerolls}
	fb.w = gdv.NewFileWriter(&fb.buf, append([]gdv.Option{gdv.WithCatalog(g.Cat), gdv.WithLineEnding(ending)}, opts...)...)
	return fb
}

// fail keeps the first error of the file: the methods after it do nothing, as with a bufio.Writer,
// so a generator checks once, at the end. It reports whether there was an error.
func (fb *fileBuilder) fail(err error) bool {
	if err != nil && fb.err == nil {
		fb.err = err
	}
	return err != nil
}

// beginPortfolio writes the header of a release (0001, every slot filled) and starts the package.
// The tweaks change the header records before they are filled and again after it, before they are
// written (mixed or blank slots).
func (fb *fileBuilder) beginPortfolio(rel release, insurer string, tweaks ...func([]*gdv.RecordBuilder) error) {
	if fb.err != nil {
		return
	}
	for _, typ := range []string{typePerson, typeContract} {
		if len(ofType(rel.layouts, typ)) == 0 {
			fb.fail(fmt.Errorf("fixture: the release has no layout of %s", typ))
			return
		}
	}
	header, err := gdv.NewHeader(rel.date, append([]gdv.Option{gdv.WithCatalog(fb.g.Cat)}, fb.opts...)...)
	if fb.fail(err) {
		return
	}
	raw, ok := fb.fillHeader(header, insurer, tweaks)
	if !ok {
		return
	}
	fb.trailer = nil
	for _, l := range rel.layouts {
		if l.RecordType() == typeTrailer {
			fb.trailer = l
		}
	}
	if fb.trailer == nil {
		fb.fail(errors.New("fixture: the release has no trailer layout"))
		return
	}
	if !fb.fail(fb.w.Begin(header)) {
		fb.header, fb.count, fb.statement, fb.open = fb.g.Cat.Header(raw), 0, false, true
	}
}

// fillHeader tweaks and fills the header records and returns their bytes. The filler treats a blank
// field as one that is not set yet, so it fills a slot the tweaks left blank with a text: the tweaks
// are applied again after it to give the slots back.
func (fb *fileBuilder) fillHeader(header []*gdv.RecordBuilder, insurer string, tweaks []func([]*gdv.RecordBuilder) error) ([][]byte, bool) {
	apply := func() bool {
		for _, tweak := range tweaks {
			if fb.fail(tweak(header)) {
				return false
			}
		}
		return true
	}
	if !apply() {
		return nil, false
	}
	for _, b := range header {
		if _, err := fb.fill.Fill(fb.s, b, Common{Insurer: insurer}); fb.fail(err) {
			return nil, false
		}
	}
	if !apply() {
		return nil, false
	}
	raw := make([][]byte, 0, len(header))
	for _, b := range header {
		raw = append(raw, b.Bytes())
	}
	return raw, true
}

// beginStatement starts a package of the broker statements: 3001 with the zero header.
func (fb *fileBuilder) beginStatement(insurer string) {
	if fb.err != nil {
		return
	}
	var start *catalog.Layout
	for _, l := range fb.g.statementLayouts() {
		switch l.RecordType() {
		case typeStatementStart:
			start = l
		case typeStatementTrailer:
			fb.trailer = l
		}
	}
	if start == nil || fb.trailer == nil {
		fb.fail(errors.New("fixture: the catalog has no statement start or trailer"))
		return
	}
	b, sets, err := fb.build(start, Common{Insurer: insurer})
	if fb.fail(err) || fb.fail(fb.w.Begin([]*gdv.RecordBuilder{b})) {
		return
	}
	fb.statement, fb.count, fb.open = true, 0, true
	fb.Written = append(fb.Written, Written{start, sets})
}

// build makes the record of a layout from the next values of the stream, drawing again while it
// would not read back as exactly this layout.
func (fb *fileBuilder) build(l *catalog.Layout, c Common) (*gdv.RecordBuilder, []Set, error) {
	for range fb.rerolls {
		b := gdv.NewRecordBuilder(l, fb.opts...)
		sets, err := fb.fill.Fill(fb.s, b, c)
		if err != nil {
			return nil, nil, fmt.Errorf("fixture: %s %s part %s: %w", l.RecordType(), l.LineOfBusiness(), l.Part(), err)
		}
		ch := fb.g.Cat.Choose(fb.header, b.Bytes())
		if ch.Kind == catalog.Certain && ch.Layout == l && !ch.WeakMismatch {
			return b, sets, nil
		}
	}
	return nil, nil, fmt.Errorf("fixture: layout %s %s part %s of version %s never read back as itself in %d draws",
		l.RecordType(), l.LineOfBusiness(), l.Part(), l.Version(), fb.rerolls)
}

// record builds and writes one record.
func (fb *fileBuilder) record(l *catalog.Layout, c Common) {
	if fb.err != nil {
		return
	}
	b, sets, err := fb.build(l, c)
	if fb.fail(err) {
		return
	}
	if !fb.fail(fb.w.Write(b)) {
		fb.count++
		fb.Written = append(fb.Written, Written{l, sets})
	}
}

// contract writes the records of the layouts with the common start of one contract.
func (fb *fileBuilder) contract(c Common, layouts []*catalog.Layout) {
	for _, l := range layouts {
		fb.record(l, c)
	}
}

// closePackage writes the trailer of the package. The count is that of the records between header and
// trailer (neither 0001 nor 9999 is counted): measured on both sample files and the third-party files
// (counts only, docs/edge-cases.md). For the statements
// (3001, 3999) the same rule is taken by analogy and is unproven. The sums are zero.
func (fb *fileBuilder) closePackage() {
	if fb.err != nil || !fb.open {
		return
	}
	fb.open = false
	b := gdv.NewRecordBuilder(fb.trailer, fb.opts...)
	for f := range fb.trailer.Fields() {
		if f.Kind != catalog.Numeric || f.Filler || f.Pos == wire.RecordTypePos {
			continue
		}
		n := gdv.NewDecimal(0, 0)
		if f.Pos == posTrailerCount && f.Len == lenTrailerCount {
			n = gdv.NewDecimal(int64(fb.count), 0)
		}
		if fb.fail(b.SetDecimal(f, n)) {
			return
		}
	}
	fb.fail(fb.w.End(b))
}

// end closes the package and returns the file, or the first error of the file.
func (fb *fileBuilder) end() ([]byte, error) {
	fb.closePackage()
	if fb.err != nil {
		return nil, fb.err
	}
	return fb.buf.Bytes(), nil
}

// releases returns the releases with the given dates.
func (g *Gen) releases(dates ...string) ([]release, error) {
	out := make([]release, 0, len(dates))
	for _, date := range dates {
		rel, err := g.release(date)
		if err != nil {
			return nil, err
		}
		out = append(out, rel)
	}
	return out, nil
}

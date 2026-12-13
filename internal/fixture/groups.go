// SPDX-License-Identifier: MIT

package fixture

import (
	"errors"
	"fmt"
	"slices"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv/catalog"
)

// probe is one contract of the groups file: the line its records carry, and the line and record
// types whose layouts the bytes of the records come from.
type probe struct {
	line, base string
	types      []string
}

// groupProbes lists the lines of the groups file: lines that use the layouts of another line, lines
// that get the fallback, and lines that must get nothing.
type groupProbes struct {
	group, fallback, none []probe
}

// Lines that the description delivers without the records 021X and 022X: the fallback never applies
// to them. The catalog marks them; the file shows it.
var noLineRecords = []string{"200", "201"}

// A line that has layouts of its own in 0210 and 0211 but none in 0220: it gets no layout for a 0220
// record and not the fallback (the "never where not" case).
const lineWithoutType = "050"

var fallbackTypes = []string{"0210", "0220"}

// layoutOf returns the first part of a record type of a line.
func layoutOf(rel release, recordType, line string) (*catalog.Layout, bool) {
	for _, l := range rel.layouts {
		if l.RecordType() == recordType && l.LineOfBusiness() == line && l.Part() == "1" {
			return l, true
		}
	}
	return nil, false
}

// findProbes asks the catalog which lines use another line's layouts and which get the fallback,
// by reading a record of the fallback layout with each code from 001 to 999: the answers are the
// catalog's own, the code is only a number we try.
func (g *Gen) findProbes(rel release, fb *fileBuilder) (groupProbes, error) {
	base, ok := layoutOf(rel, "0210", catalog.Fallback)
	if !ok {
		return groupProbes{}, errors.New("fixture: no fallback layout of 0210 part 1")
	}
	b, _, err := fb.build(base, Common{Line: catalog.Fallback})
	if err != nil {
		return groupProbes{}, err
	}
	var out groupProbes
	for code := 1; code < 1000; code++ {
		line := fmt.Sprintf("%03d", code)
		ch := g.Cat.Choose(fb.header, withLine(b.Bytes(), line))
		switch {
		case ch.Kind == catalog.Certain && ch.Origin == catalog.OriginFallback && len(out.fallback) < 3:
			out.fallback = append(out.fallback, probe{line, catalog.Fallback, fallbackTypes})
		case ch.Kind == catalog.Certain && ch.Origin != catalog.OriginFallback && ch.Layout.LineOfBusiness() != line && len(out.group) < 4:
			out.group = append(out.group, probe{line, ch.Layout.LineOfBusiness(), fallbackTypes})
		}
	}
	for _, line := range noLineRecords {
		out.none = append(out.none, probe{line, catalog.Fallback, []string{"0210"}})
	}
	out.none = append(out.none, probe{lineWithoutType, catalog.Fallback, []string{"0220"}})
	return out, nil
}

// withLine returns a copy of a record with another line of business.
func withLine(record []byte, line string) []byte {
	out := append([]byte(nil), record...)
	copy(out[wire.LineOfBusinessPos-1:], line)
	return out
}

// raw writes a record's bytes and a line ending beside the file writer, which refuses a record whose
// line is not the one its layout is locked to: the records of this file are the point of the file.
func (fb *fileBuilder) raw(record []byte) {
	fb.buf.Write(record)
	fb.buf.WriteString("\r\n")
	fb.count++
}

// groupsFile writes one contract for each probe line: the contract record through the writer, and the
// records of the fallback layouts with the line of the probe written beside it.
func (g *Gen) groupsFile(rel release) (*fileBuilder, []byte, groupProbes, error) {
	fb := g.newFile("groups", defaultShare, gdv.CRLF)
	insurer := InsurerNumber(fb.s)
	fb.beginPortfolio(rel, insurer)
	fb.fill.Share = 0 // the records of the other lines read the bytes beyond the start as theirs: leave them blank
	probes, err := g.findProbes(rel, fb)
	if fb.fail(err) {
		return nil, nil, probes, fb.err
	}
	contract, _ := firstOfType(rel, typeContract) // beginPortfolio has checked that there is one
	for _, p := range slices.Concat(probes.group, probes.fallback, probes.none) {
		c := Common{Insurer: insurer, Line: p.line, Policy: PolicyNumber(fb.s, lenPolicy), Sequence: 1}
		fb.record(contract, c)
		for _, typ := range p.types {
			if l, ok := layoutOf(rel, typ, p.base); ok { // a line of a group may lack a type
				fb.probeRecord(l, c, p)
			}
		}
	}
	data, err := fb.end()
	return fb, data, probes, err
}

// probeRecord writes a record of the layout of the probe's base line with the line of the probe,
// beside the writer.
func (fb *fileBuilder) probeRecord(l *catalog.Layout, c Common, p probe) {
	if fb.err != nil {
		return
	}
	c.Line = p.base
	b, _, err := fb.build(l, c)
	if !fb.fail(err) {
		fb.raw(withLine(b.Bytes(), p.line))
	}
}

func firstOfType(rel release, recordType string) (*catalog.Layout, bool) {
	for _, l := range pick(rel.layouts, func(l *catalog.Layout) bool { return l.RecordType() == recordType }) {
		return l, true
	}
	return nil, false
}

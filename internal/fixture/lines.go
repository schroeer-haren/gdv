// SPDX-License-Identifier: MIT

package fixture

import (
	"slices"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// defaultShare is the percentage of the fields outside the class table that the files fill.
const defaultShare = 60

// The record types every contract starts with: the person and the contract itself.
const (
	typePerson   = "0100"
	typeContract = "0200"
)

// lineCodes returns the lines of business a release has layouts of their own for, sorted.
func lineCodes(rel release) []string {
	var out []string
	for _, l := range rel.layouts {
		if l.LineOfBusiness() != "" {
			out = append(out, l.LineOfBusiness())
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// firstPerPart keeps the first layout of every record type and part: the variants of one part that
// differ in a discriminator (the type of risk) are left out.
func firstPerPart(layouts []*catalog.Layout) []*catalog.Layout {
	var out []*catalog.Layout
	seen := map[[2]string]bool{}
	for _, l := range layouts {
		if k := [2]string{l.RecordType(), l.Part()}; !seen[k] {
			seen[k] = true
			out = append(out, l)
		}
	}
	return out
}

func ofType(layouts []*catalog.Layout, recordType string) []*catalog.Layout {
	return pick(layouts, func(l *catalog.Layout) bool { return l.RecordType() == recordType })
}

func ofLine(layouts []*catalog.Layout, line string) []*catalog.Layout {
	return pick(layouts, func(l *catalog.Layout) bool { return l.LineOfBusiness() == line })
}

// contractSpec is one contract of a file: its line of business and the layouts of its records.
type contractSpec struct {
	line    string
	layouts []*catalog.Layout
}

// plans lists three contracts of a line: the first has every part of the person, the contract and
// the line, the second one of every part, the third only the contract and the first record of the
// line.
func plans(rel release, line string) []contractSpec {
	persons, contracts, own := ofType(rel.layouts, typePerson), ofType(rel.layouts, typeContract), ofLine(rel.layouts, line)
	return []contractSpec{
		{line, slices.Concat(persons, contracts, own)},
		{line, slices.Concat(persons[:min(1, len(persons))], contracts[:min(1, len(contracts))], firstPerPart(own))},
		{line, slices.Concat(contracts[:min(1, len(contracts))], own[:min(1, len(own))])},
	}
}

// portfolioFile writes one package of a release with the given contracts, each with a policy number
// of its own. share is the part of the other fields that is filled.
func (g *Gen) portfolioFile(name string, rel release, specs []contractSpec) (*fileBuilder, []byte, error) {
	return g.portfolioFileEnding(name, rel, specs, gdv.CRLF)
}

// portfolioFileEnding is portfolioFile for a file with another line ending.
func (g *Gen) portfolioFileEnding(name string, rel release, specs []contractSpec, ending gdv.LineEnding, opts ...gdv.Option) (*fileBuilder, []byte, error) {
	fb := g.newFile(name, defaultShare, ending, opts...)
	insurer := InsurerNumber(fb.s)
	fb.beginPortfolio(rel, insurer)
	policies := map[string]bool{}
	for _, spec := range specs {
		policy := PolicyNumber(fb.s, lenPolicy)
		for policies[policy] {
			policy = PolicyNumber(fb.s, lenPolicy)
		}
		policies[policy] = true
		fb.contract(Common{Insurer: insurer, Line: spec.line, Policy: policy, Sequence: 1}, spec.layouts)
	}
	data, err := fb.end()
	return fb, data, err
}

// linesFile writes the file of one line of business of a release.
func (g *Gen) linesFile(rel release, line string) (*fileBuilder, []byte, error) {
	return g.portfolioFile("lines/"+line, rel, plans(rel, line))
}

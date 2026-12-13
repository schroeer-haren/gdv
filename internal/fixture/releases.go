// SPDX-License-Identifier: MIT

package fixture

import (
	"fmt"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// The two lines of the files of the older releases and of the mixed file. Every release
// describes both (measured on the catalog of the seven releases).
const (
	lineA = "040"
	lineB = "030"
)

// olderReleases are the releases before the newest one that have a file of their own.
var olderReleases = []string{"2018-07-01", "2015-06-01", "2013-07-01", "2009-11-01", "2007-05-15", "2005-02-16"}

// releaseFile writes a package of a release with its header and two contracts, one for each of
// the two lines, the records chosen with the version that release names for them.
func (g *Gen) releaseFile(name string, rel release) (*fileBuilder, []byte, error) {
	return g.portfolioFile(name, rel, []contractSpec{plans(rel, lineA)[1], plans(rel, lineB)[1]})
}

// setSlots writes the three bytes of the slots of a line's record types in the header records:
// version is the text of the slot ("   " leaves it blank, which the reader infers from the others).
func (g *Gen) setSlots(header []*gdv.RecordBuilder, headerVersion, line string, version func(recordType string) string) error {
	for _, b := range header {
		for _, s := range g.Cat.HeaderSlots(headerVersion) {
			if s.Line != line || s.Part != b.Layout().Part() {
				continue
			}
			f, ok := b.Layout().FieldAt(s.Pos)
			if !ok {
				return fmt.Errorf("fixture: no slot field at %d of header part %s", s.Pos, s.Part)
			}
			if err := b.SetRaw(f, []byte(version(s.RecordType))); err != nil {
				return err
			}
		}
	}
	return nil
}

// versionsOf returns the version a release names for each record type of a line, and the version of
// its header; empty for a release the catalog does not have (the caller has looked it up).
func (g *Gen) versionsOf(date, line string) (versions map[string]string, headerVersion string) {
	rel, _ := g.Cat.Release(date)
	versions = map[string]string{}
	for _, v := range rel.Versions {
		switch {
		case v.RecordType == "0001":
			headerVersion = v.Version
		case v.Line == line:
			versions[v.RecordType] = v.Version
		}
	}
	return versions, headerVersion
}

// mixedFile writes two packages in one file, as real files have them: the first has a header of the
// newer release that names the versions of one line from an older release (slots of two releases
// in one header), the second a header with blank slots for another line, whose versions the
// reader infers from the slots that are filled.
func (g *Gen) mixedFile() (*fileBuilder, []byte, error) {
	const newer, older, inferred = "2018-07-01", "2013-07-01", "2015-06-01"
	rels, err := g.releases(newer, older, inferred)
	if err != nil {
		return nil, nil, err
	}
	oldVersions, _ := g.versionsOf(older, lineA)
	_, headerVersion := g.versionsOf(newer, lineA)
	_, infHeaderVersion := g.versionsOf(inferred, lineB)
	fb := g.newFile("mixed", defaultShare, gdv.CRLF)
	for _, p := range []struct {
		rel      release
		insurer  string
		tweak    func([]*gdv.RecordBuilder) error
		contract contractSpec
	}{
		{rels[0], InsurerNumber(fb.s), func(h []*gdv.RecordBuilder) error {
			return g.setSlots(h, headerVersion, lineA, func(t string) string { return oldVersions[t] })
		}, mixedContract(rels[0], rels[1], lineA)},
		{rels[2], InsurerNumber(fb.s), func(h []*gdv.RecordBuilder) error {
			return g.setSlots(h, infHeaderVersion, lineB, func(string) string { return "   " })
		}, plans(rels[2], lineB)[1]},
	} {
		fb.beginPortfolio(p.rel, p.insurer, p.tweak)
		fb.contract(Common{Insurer: p.insurer, Line: p.contract.line, Policy: PolicyNumber(fb.s, lenPolicy), Sequence: 1}, p.contract.layouts)
		fb.closePackage()
	}
	data, err := fb.end()
	return fb, data, err
}

// mixedContract is a contract whose person and contract records are of the newer release and whose
// records of one line are of the older one.
func mixedContract(newer, older release, line string) contractSpec {
	spec := plans(newer, line)[1]
	var layouts []*catalog.Layout
	for _, l := range spec.layouts {
		if l.LineOfBusiness() == line {
			continue
		}
		layouts = append(layouts, l)
	}
	layouts = append(layouts, firstPerPart(ofLine(older.layouts, line))...)
	return contractSpec{line, layouts}
}

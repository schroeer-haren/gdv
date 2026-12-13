// SPDX-License-Identifier: MIT

package fixture

import (
	"errors"
	"fmt"
	"slices"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// unknownSlot is what an unknown version in a slot is written as: three bytes no release of the
// description has as a version.
const unknownSlot = "9.9"

// Delivery describes one file to invent: its framing, its packages with their headers and the
// shape of every contract. The values are the generator's.
type Delivery struct {
	// Name fixes the stream of the file together with Gen.Salt.
	Name     string
	Ending   gdv.LineEnding
	Encoding gdv.Encoding
	// UTF8 writes the file in UTF-8 after it was made in Encoding (as a program that thinks in UTF-8
	// saves it); BOM and EOF add a byte order mark in front and the end-of-file character behind.
	UTF8, BOM, EOF bool
	// Plan, if set, decides how the fields are filled.
	Plan     Planner
	Packages []PackageSpec
}

// PackageSpec is one package: the version of its header 0001, what its version slots say (in the
// order of Catalog.HeaderSlots: "" blank, "?" a version the catalog does not know, else the
// version; nil leaves the slots as NewHeader writes them, the versions of the release of that header)
// and its contracts.
type PackageSpec struct {
	HeaderVersion string
	Slots         []string
	Contracts     []ContractSpec
}

// ContractSpec is one contract: its line of business ("" for none) and its records in order.
type ContractSpec struct {
	Line    string
	Records []RecordSpec
}

// RecordSpec is a run of records of one part: the record type, the line of business and the part
// number of the layout, and how often it is written.
type RecordSpec struct {
	RecordType, Line, Part string
	Repeat                 int
}

// Delivery writes the file. It fails if a header version, a record or the number of slots does not
// fit the catalog.
func (g *Gen) Delivery(d Delivery) ([]byte, error) {
	if len(d.Packages) == 0 {
		return nil, errors.New("fixture: a delivery needs a package")
	}
	fb := g.newFile(d.Name, defaultShare, d.Ending, gdv.WithEncoding(d.Encoding))
	fb.fill.Plan = d.Plan
	policies := map[string]bool{}
	for i, p := range d.Packages {
		if err := g.deliveryPackage(fb, p, policies); err != nil {
			return nil, fmt.Errorf("fixture: package %d: %w", i+1, err)
		}
	}
	data, err := fb.end()
	if err != nil {
		return nil, err
	}
	if d.UTF8 {
		data = utf8Of(data)
	}
	if d.BOM {
		data = append(slices.Clone(byteOrderMark), data...)
	}
	if d.EOF {
		data = append(data, endOfFile...)
	}
	return data, nil
}

// releaseOfHeader returns the newest release whose header has the version.
func (g *Gen) releaseOfHeader(version string) (release, error) {
	for _, date := range append([]string{""}, olderReleases...) {
		if _, hv := g.versionsOf(date, ""); hv == version {
			return g.release(date)
		}
	}
	return release{}, fmt.Errorf("no release has the header version %q", version)
}

// deliveryPackage writes one package: header with its slots, then the contracts.
func (g *Gen) deliveryPackage(fb *fileBuilder, p PackageSpec, policies map[string]bool) error {
	rel, err := g.releaseOfHeader(p.HeaderVersion)
	if err != nil {
		return err
	}
	slots := g.Cat.HeaderSlots(p.HeaderVersion)
	if p.Slots != nil && len(p.Slots) != len(slots) {
		return fmt.Errorf("%d slots, the header of version %s has %d", len(p.Slots), p.HeaderVersion, len(slots))
	}
	named := map[[2]string]string{} // the versions the slots name, by record type and line
	for i, s := range slots {
		if p.Slots == nil {
			break
		}
		if v := p.Slots[i]; v != "" && v != "?" {
			named[[2]string{s.RecordType, s.Line}] = v
		}
	}
	var layouts [][]*catalog.Layout
	for _, c := range p.Contracts {
		ls, err := g.contractLayouts(c, named, rel)
		if err != nil {
			return err
		}
		layouts = append(layouts, ls)
	}
	insurer := InsurerNumber(fb.s)
	var tweaks []func([]*gdv.RecordBuilder) error
	if p.Slots != nil {
		tweaks = append(tweaks, func(header []*gdv.RecordBuilder) error { return setSlotBytes(header, slots, p.Slots) })
	}
	fb.beginPortfolio(rel, insurer, tweaks...)
	for i, c := range p.Contracts {
		policy := PolicyNumber(fb.s, lenPolicy)
		for policies[policy] {
			policy = PolicyNumber(fb.s, lenPolicy)
		}
		policies[policy] = true
		fb.contract(Common{Insurer: insurer, Line: c.Line, Policy: policy, Sequence: 1}, layouts[i])
	}
	fb.closePackage()
	return nil
}

// setSlotBytes writes what the package's slots say into the header records.
func setSlotBytes(header []*gdv.RecordBuilder, slots []catalog.HeaderSlotData, values []string) error {
	for i, s := range slots {
		raw := values[i]
		switch raw {
		case "":
			raw = "   "
		case "?":
			raw = unknownSlot
		}
		for _, b := range header {
			if b.Layout().Part() != s.Part {
				continue
			}
			f, ok := b.Layout().FieldAt(s.Pos)
			if !ok || f.Len != wire.VersionSlotLen {
				return fmt.Errorf("no slot field at %d of header part %s", s.Pos, s.Part)
			}
			if err := b.SetRaw(f, []byte(raw)); err != nil {
				return err
			}
		}
	}
	return nil
}

// contractLayouts resolves the records of a contract to layouts, repeated as often as asked.
func (g *Gen) contractLayouts(c ContractSpec, named map[[2]string]string, rel release) ([]*catalog.Layout, error) {
	var out []*catalog.Layout
	for _, r := range c.Records {
		if r.Repeat < 1 || r.Repeat > maxRepeat {
			return nil, fmt.Errorf("repeat %d of %s is not between 1 and %d", r.Repeat, r.RecordType, maxRepeat)
		}
		l, ok := g.layoutOf(r, named, rel)
		if !ok {
			return nil, fmt.Errorf("no layout of record type %s, line %q, part %q", r.RecordType, r.Line, r.Part)
		}
		for range r.Repeat {
			out = append(out, l)
		}
	}
	return out, nil
}

// maxRepeat bounds a run of records: a delivery is a test file.
const maxRepeat = 1000

// layoutOf chooses the layout of a record: of the version the header names for it, else of the
// release of the header, else the newest version there is.
func (g *Gen) layoutOf(r RecordSpec, named map[[2]string]string, rel release) (*catalog.Layout, bool) {
	var best *catalog.Layout
	var inRelease, ofSlot *catalog.Layout
	for l := range g.Cat.Layouts() {
		if l.RecordType() != r.RecordType || l.LineOfBusiness() != r.Line || l.Part() != r.Part {
			continue
		}
		switch {
		case ofSlot == nil && l.Version() == named[[2]string{r.RecordType, r.Line}]:
			ofSlot = l
		case inRelease == nil && slices.Contains(rel.layouts, l):
			inRelease = l
		}
		if best == nil || catalog.CompareVersions(l.Version(), best.Version()) > 0 {
			best = l
		}
	}
	for _, l := range []*catalog.Layout{ofSlot, inRelease, best} {
		if l != nil {
			return l, true
		}
	}
	return nil, false
}

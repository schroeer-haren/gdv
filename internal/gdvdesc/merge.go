// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/schroeer-haren/gdv/catalog"
)

// Merge makes one catalog description of the data of several releases, each
// built by Build from one release (it names its date in Releases). The result
// lists every release, newest first, with all the layouts of every version of
// every part: a part that two releases describe in the same version is kept
// once.
//
// What Merge decides, and what it leaves to catalog.New:
//
//   - A layout that a newer release already has in the same version, and that
//     differs from it at most in the names and value tables of its fields,
//     gives way to the newer one: names and tables are those of the newest
//     release that describes the part (a later release corrects typos within a
//     version). Any other difference stays, and catalog.New merges the two
//     (a filler gives way to a field) or refuses them (different fields that
//     overlap). The exception is two pages of different versions (a header
//     version can stand over pages of older versions): what a filler leaves
//     empty on a page of 2.1 is not known to be empty on a page of 2.2, so
//     pages of different versions merge only when their fields are the same,
//     and Merge refuses them otherwise (ErrDescription). It knows the page
//     versions from Release.PageVersions; without them it cannot tell.
//   - The lines of business are those of the newest release. A value table
//     that only an older release has is kept for its layouts; one of the same
//     name has the content of the newest release.
//   - The header slots of a header version are those of the newest release
//     that has the version; an older release must give the same slots, or the
//     two cannot be told apart (ErrDescription).
func Merge(releases ...catalog.Data) (catalog.Data, error) {
	rs := make([]Release, len(releases))
	for i := range releases {
		rs[i] = Release{Data: releases[i]}
	}
	return MergeReleases(rs...)
}

// Release is the data of one release with the version of the page each of its
// layouts was read from (Provenance.PageVersions of its build, one per layout,
// or none if they are not known).
type Release struct {
	Data         catalog.Data
	PageVersions []string
}

// MergeReleases is Merge for releases that know the versions of their pages.
func MergeReleases(releases ...Release) (catalog.Data, error) {
	if len(releases) == 0 {
		return catalog.Data{}, fmt.Errorf("%w: no release to merge", ErrDescription)
	}
	ordered := slices.Clone(releases)
	for i := range ordered {
		if n := len(ordered[i].PageVersions); n != 0 && n != len(ordered[i].Data.Layouts) {
			return catalog.Data{}, fmt.Errorf("%w: release %d of the merge has %d page versions for %d layouts", ErrDescription, i, n, len(ordered[i].Data.Layouts))
		}
		if len(ordered[i].Data.Releases) != 1 {
			return catalog.Data{}, fmt.Errorf("%w: release %d of the merge names %d releases, want one", ErrDescription, i, len(ordered[i].Data.Releases))
		}
	}
	slices.SortFunc(ordered, func(a, b Release) int { return strings.Compare(b.Data.Releases[0].Date, a.Data.Releases[0].Date) })
	for i := 1; i < len(ordered); i++ {
		if ordered[i].Data.Releases[0].Date == ordered[i-1].Data.Releases[0].Date {
			return catalog.Data{}, fmt.Errorf("%w: two releases have the date of release %d", ErrDescription, i)
		}
	}
	var out catalog.Data
	m := merger{seen: map[string]seenLayout{}, tables: map[string]bool{}}
	for i := range ordered {
		d := &ordered[i].Data
		out.Sources = append(out.Sources, d.Sources...)
		out.Releases = append(out.Releases, d.Releases...)
		if i == 0 {
			out.LinesOfBusiness = slices.Clone(d.LinesOfBusiness)
		} else {
			out.LinesOfBusiness = addOlderLines(out.LinesOfBusiness, d.LinesOfBusiness)
		}
		if err := m.addLayouts(&out, d.Layouts, ordered[i].PageVersions); err != nil {
			return catalog.Data{}, err
		}
		m.addTables(&out, d.Tables)
		var err error
		if out.HeaderSlots, err = mergeSlots(out.HeaderSlots, d.HeaderSlots); err != nil {
			return catalog.Data{}, err
		}
	}
	shareCopies(out.Layouts)
	return out, nil
}

// shareCopies gives every layout the weak discriminators of the layouts of the
// same part and version that put them where it has a filler. A release adds the
// copy of the part number to a version in the filler of an earlier release
// (0220.140 part 2 in 1.5, since 2013): the part is one, and catalog.New can
// only merge its two descriptions when their discriminators agree; with the
// copy on one only, every record of the part would fit both.
func shareCopies(layouts []catalog.LayoutData) {
	byPart := map[string][]int{}
	for i := range layouts {
		k := partIdentity(layouts[i])
		byPart[k] = append(byPart[k], i)
	}
	for _, same := range byPart {
		for _, i := range same {
			for _, j := range same {
				layouts[i].Discriminators = withCopiesOf(layouts[i], layouts[j])
			}
		}
	}
}

// PartIdentity names the part a layout describes: record type, line, part, position of the part number, version and the
// hard discriminators (a subtype), without the weak ones, which a release may add (shareCopies). Two layouts of the
// releases are the same part in the same version exactly if their identities are equal.
func PartIdentity(l catalog.LayoutData) string { return partIdentity(l) }

// partIdentity is layoutIdentity without the weak discriminators.
func partIdentity(l catalog.LayoutData) string {
	l.Discriminators = slices.DeleteFunc(slices.Clone(l.Discriminators), func(d catalog.Discriminator) bool { return d.Weak })
	return layoutIdentity(l)
}

// withCopiesOf returns the discriminators of l and the weak ones of other that
// sit on a filler of l and that l has no weak discriminator at.
func withCopiesOf(l, other catalog.LayoutData) []catalog.Discriminator {
	out := slices.Clone(l.Discriminators)
	for _, d := range other.Discriminators {
		if !d.Weak || slices.ContainsFunc(out, func(x catalog.Discriminator) bool { return x.Weak && x.Pos == d.Pos }) {
			continue
		}
		if slices.ContainsFunc(l.Fields, func(f catalog.Field) bool { return f.Filler && f.Pos <= d.Pos && d.Pos <= f.End() }) {
			out = append(out, catalog.Discriminator{Pos: d.Pos, Values: slices.Clone(d.Values), Weak: true})
		}
	}
	return out
}

// merger remembers what the newer releases gave.
type merger struct {
	seen   map[string]seenLayout // identity of a layout → the newest one
	tables map[string]bool
}

// seenLayout is the newest layout of an identity and the version of its page ("" if not known).
type seenLayout struct {
	layout      catalog.LayoutData
	pageVersion string
}

// addLayouts adds the layouts of an older release that no newer one has in the
// same version and with the same fields.
func (m *merger) addLayouts(out *catalog.Data, layouts []catalog.LayoutData, pageVersions []string) error {
	for i := range layouts {
		l := layouts[i]
		k := layoutIdentity(l)
		page := ""
		if pageVersions != nil {
			page = pageVersions[i]
		}
		newer, ok := m.seen[k]
		if ok && sameFields(newer.layout, l) {
			continue
		}
		if ok && newer.pageVersion != "" && page != "" && newer.pageVersion != page {
			return fmt.Errorf("%w: pages of different versions describe %s.%s/%s in version %s with different fields", ErrDescription, l.RecordType, l.LineOfBusiness, l.Part, l.Version)
		}
		if !ok {
			m.seen[k] = seenLayout{layout: l, pageVersion: page}
		}
		out.Layouts = append(out.Layouts, l)
	}
	return nil
}

// addTables adds the tables whose name no newer release has used.
func (m *merger) addTables(out *catalog.Data, tables []catalog.TableData) {
	for _, t := range tables {
		if !m.tables[t.Name] {
			m.tables[t.Name] = true
			out.Tables = append(out.Tables, t)
		}
	}
}

// addOlderLines adds the lines that only an older directory has. Nothing in
// the sources says which records such a line uses (the directories of 2007 and
// 2009 list 041 and 029 with an empty group), so it gets none: its records are
// not read with the fallback layouts, where the first byte that differs would
// read them wrongly without a sign. A line that the older directory sends to a
// group keeps the group while the group is a line of the directory.
func addOlderLines(have, older []catalog.LineOfBusinessData) []catalog.LineOfBusinessData {
	known := map[string]bool{}
	for _, l := range have {
		known[l.Code] = true
	}
	for _, l := range older {
		if known[l.Code] {
			continue
		}
		if l.Group == l.Code || !known[l.Group] {
			l.Group = ""
			l.NoLineRecords = true
		}
		have = append(have, l)
	}
	return have
}

// layoutIdentity names a layout like the catalog does: part, version and
// discriminators.
func layoutIdentity(l catalog.LayoutData) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%q %q %q %d %q", l.RecordType, l.LineOfBusiness, l.Part, l.PartPos, l.Version)
	for _, d := range l.Discriminators {
		fmt.Fprintf(&b, " %d:%q:%t", d.Pos, slices.Sorted(slices.Values(d.Values)), d.Weak)
	}
	return b.String()
}

// sameFields reports whether two layouts of one identity have the same fields
// except for their names and value tables: the places, lengths, kinds and
// decimals are what the part is.
func sameFields(a, b catalog.LayoutData) bool {
	return slices.EqualFunc(a.Fields, b.Fields, func(x, y catalog.Field) bool {
		x.Table, y.Table, x.Name, y.Name = "", "", "", ""
		return x == y
	})
}

// mergeSlots adds the slots of an older release: a header version that is
// already there must have the same slots.
func mergeSlots(have, older []catalog.HeaderSlotData) ([]catalog.HeaderSlotData, error) {
	byHeader := map[string][]catalog.HeaderSlotData{}
	for _, s := range older {
		byHeader[s.HeaderVersion] = append(byHeader[s.HeaderVersion], s)
	}
	for _, header := range slices.Sorted(maps.Keys(byHeader)) {
		mine := slices.DeleteFunc(slices.Clone(have), func(s catalog.HeaderSlotData) bool { return s.HeaderVersion != header })
		if len(mine) == 0 {
			have = append(have, byHeader[header]...)
			continue
		}
		if !sameSlots(mine, byHeader[header]) {
			return nil, fmt.Errorf("%w: two releases give different slots for the header version %s", ErrDescription, header)
		}
	}
	return have, nil
}

func sameSlots(a, b []catalog.HeaderSlotData) bool {
	cmp := func(x, y catalog.HeaderSlotData) int {
		return strings.Compare(fmt.Sprintf("%s %05d", x.Part, x.Pos), fmt.Sprintf("%s %05d", y.Part, y.Pos))
	}
	return slices.Equal(slices.SortedFunc(slices.Values(a), cmp), slices.SortedFunc(slices.Values(b), cmp))
}

// AddStatement adds the data of the broker statements (Build of a description of
// the Statement set) to the data of the portfolio, which Merge made of its
// releases. It is not Merge: Merge keeps the content of the newest table of a
// name and gives way to a newer layout, so a statement table of a number the
// portfolio has would silently be read with the portfolio's. AddStatement refuses
// a table name both sides have, a record type of the statements in the portfolio
// or of the portfolio in the statements, and statement data that belongs to a
// release, the header or the directory of the lines: the statements enter none
// of them. The arguments are not changed.
func AddStatement(portfolio, statement catalog.Data) (catalog.Data, error) {
	switch {
	case len(statement.Releases) != 0 || len(statement.HeaderSlots) != 0 || len(statement.LinesOfBusiness) != 0:
		return catalog.Data{}, fmt.Errorf("%w: the statements are no release, no header and no directory of lines", ErrDescription)
	case slices.ContainsFunc(portfolio.Layouts, isStatementLayout):
		return catalog.Data{}, fmt.Errorf("%w: the portfolio has a record type of the statements", ErrDescription)
	case slices.ContainsFunc(statement.Layouts, func(l catalog.LayoutData) bool { return !isStatementLayout(l) }):
		return catalog.Data{}, fmt.Errorf("%w: the statements have a record type of the portfolio", ErrDescription)
	}
	names := map[string]bool{}
	for _, t := range portfolio.Tables {
		names[t.Name] = true
	}
	for _, t := range statement.Tables {
		if names[t.Name] {
			return catalog.Data{}, fmt.Errorf("%w: a table of the statements has the name of a table of the portfolio", ErrDescription)
		}
	}
	out := portfolio
	out.Sources = append(slices.Clone(portfolio.Sources), statement.Sources...)
	out.Layouts = append(slices.Clone(portfolio.Layouts), statement.Layouts...)
	out.Tables = append(slices.Clone(portfolio.Tables), statement.Tables...)
	return out, nil
}

func isStatementLayout(l catalog.LayoutData) bool { return IsStatementRecordType(l.RecordType) }

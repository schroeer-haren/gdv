// SPDX-License-Identifier: MIT

package catalog

import (
	"cmp"
	"slices"
	"strings"

	"github.com/schroeer-haren/gdv/internal/wire"
)

// CompareVersions orders versions as numbers, not as text: 1.10 is newer than
// 1.9. It returns a negative number if a is older than b, 0 if they are the same
// and a positive number if a is newer. Both are "digits.digits" without leading
// zeros, as New requires, or "" for no version, which is older than any; the
// order of anything else is not defined.
func CompareVersions(a, b string) int {
	if a == "" || b == "" {
		return cmp.Compare(len(a), len(b))
	}
	aMajor, aMinor, _ := strings.Cut(a, ".")
	bMajor, bMinor, _ := strings.Cut(b, ".")
	return cmp.Or(compareNumbers(aMajor, bMajor), compareNumbers(aMinor, bMinor))
}

// compareNumbers compares numbers written without leading zeros: the longer is
// the greater, equal lengths compare as text.
func compareNumbers(a, b string) int {
	return cmp.Or(cmp.Compare(len(a), len(b)), strings.Compare(a, b))
}

// versions returns the versions of the layouts of the group, oldest first.
func (g group) versions() []string {
	var out []string
	for _, l := range g.layouts {
		out = append(out, l.data.Version)
	}
	slices.SortFunc(out, CompareVersions)
	return slices.Compact(out)
}

// in returns the group restricted to the layouts of one version.
func (g group) in(version string) group {
	g.layouts = slices.DeleteFunc(slices.Clone(g.layouts), func(l *Layout) bool { return l.data.Version != version })
	return g
}

// decideVersion chooses the version of the layouts of the group and the layout
// in it: by the header if it holds the version, else by what its other slots
// say, else by what fits the record.
func (c *Catalog) decideVersion(g group, h Header, record []byte) Choice {
	versions := g.versions()
	if !slices.ContainsFunc(versions, func(v string) bool { return v != "" }) { // no version is known
		return g.decide(record)
	}
	k := versionKey{g.key.recordType, g.key.line}
	if g.key.recordType == headerType {
		return c.decideHeaderVersion(g, h, versions, record)
	}
	if !h.known {
		return g.newestFit(versions, record)
	}
	if v, ok := h.version(k); ok {
		got, known := resolveVersion(versions, v)
		choice := g.in(got).decide(record)
		choice.Version, choice.VersionGuessed = got, !known
		return choice
	}
	if v, ok := c.inferVersion(h, k); ok {
		got, known := resolveVersion(versions, v)
		choice := g.in(got).decide(record)
		choice.Version, choice.VersionGuessed = got, len(versions) > 1 || !known // one version to take: nothing to guess
		return choice
	}
	return g.newestFit(versions, record)
}

// decideHeaderVersion chooses the version of a header record 0001. Its layouts
// of different versions can have the same positions, so the fit says nothing:
// the header names its own version in a slot of part 1. A record of another
// part reads it from the Header of the package, a part 1 from its own bytes;
// without either the newest version is a guess.
func (c *Catalog) decideHeaderVersion(g group, h Header, versions []string, record []byte) Choice {
	v, ok := h.version(versionKey{headerType, ""})
	if !ok {
		v, ok = c.ownVersion(record)
	}
	if !ok {
		return g.newestFit(versions, record)
	}
	got, known := resolveVersion(versions, v)
	choice := g.in(got).decide(record)
	choice.Version, choice.VersionGuessed = got, !known
	return choice
}

// ownVersion reads the version a header record names for the header, from the
// slot the newest known header keeps for it, if the record is the part that
// holds it.
func (c *Catalog) ownVersion(record []byte) (string, bool) {
	if len(c.headerVersions) == 0 {
		return "", false
	}
	for _, s := range c.slots[c.headerVersions[len(c.headerVersions)-1]] {
		if s.RecordType == headerType && s.Part == string(record[RecordLen-1:]) {
			if v := slotVersion(record, s.Pos); v != "" {
				return v, true
			}
		}
	}
	return "", false
}

// inferVersion returns the version a record type and line had in the release
// that agrees with most of the versions the header does name: a release that
// agrees with all of them, or if there is none, with the most; the newest on a
// tie. A release without the record type is passed over for the next best. If no
// release agrees with any version the header names, there is no evidence and
// nothing is inferred.
func (c *Catalog) inferVersion(h Header, k versionKey) (string, bool) {
	type ranked struct {
		release
		agree int
	}
	rs := make([]ranked, len(c.releases)) // newest first, so the stable sort keeps the newest first on a tie
	for i, r := range c.releases {
		rs[i].release = r
		for _, s := range h.slots {
			if s.version != "" && r.versions[s.key] == s.version {
				rs[i].agree++
			}
		}
	}
	slices.SortStableFunc(rs, func(a, b ranked) int { return b.agree - a.agree })
	for _, r := range rs {
		if r.agree == 0 {
			break
		}
		if v, ok := r.versions[k]; ok {
			return v, true
		}
	}
	return "", false
}

// newestFit takes the newest version in which a layout fits the record, for a
// record without a header to say which version it is. A record that fits more
// than one version is a guess: the descriptions differ in some other part of the
// record type, not necessarily in this one. If no version fits, the outcome is
// that of the newest.
func (g group) newestFit(versions []string, record []byte) Choice {
	var best, newest Choice
	fits := 0
	for i := len(versions) - 1; i >= 0; i-- {
		choice := g.in(versions[i]).decide(record)
		choice.Version = versions[i]
		if i == len(versions)-1 {
			newest = choice
		}
		if choice.Kind == Unknown {
			continue
		}
		fits++
		if fits == 1 {
			best = choice
		}
	}
	if fits == 0 {
		if g.origin == OriginMainLine {
			return g.borrowedFromEveryVersion(versions, record, newest)
		}
		return newest
	}
	best.VersionGuessed = fits > 1
	return best
}

// resolveVersion finds the version to use for a version that was asked for among
// the known ones, oldest first: itself if it is known, else the newest below it,
// else the newest known. It reports whether the version itself is known.
func resolveVersion(known []string, v string) (string, bool) {
	i, found := slices.BinarySearchFunc(known, v, CompareVersions)
	switch {
	case found:
		return v, true
	case i > 0:
		return known[i-1], false
	}
	return known[len(known)-1], false
}

// namesUnknown reports whether the slots of a header record hold versions the
// catalog does not describe: a slot that is filled with bytes that are no
// version, or with a version that none of the layouts of its record type and
// line has. A record type and line without versioned layouts cannot be judged.
// Data records do not carry this, it is the header that says it, once.
func (c *Catalog) namesUnknown(record []byte, part string) bool {
	if len(c.headerVersions) == 0 {
		return false
	}
	for _, s := range c.slots[c.headerVersionOf(map[string][]byte{part: record})] {
		if s.Part != part {
			continue
		}
		raw := record[s.Pos-1 : s.Pos-1+wire.VersionSlotLen]
		if isBlank(raw) {
			continue
		}
		known := c.layoutVersions(versionKey{s.RecordType, s.Line})
		if !versionPattern(string(raw)) || (len(known) > 0 && !slices.Contains(known, string(raw))) {
			return true
		}
	}
	return false
}

// layoutVersions returns the versions the layouts of a record type and line have.
func (c *Catalog) layoutVersions(k versionKey) []string {
	var out []string
	for _, l := range c.layouts {
		if l.data.RecordType == k.recordType && l.data.LineOfBusiness == k.line && l.data.Version != "" {
			out = append(out, l.data.Version)
		}
	}
	return out
}

// borrowedFromEveryVersion offers the layouts of every version of the main line
// that fit the record, newest first, as the candidates of a subline whose own
// version is not known: the first of them says the version, and more than one
// version is a guess. The outcome is that of the newest version if none fits.
func (g group) borrowedFromEveryVersion(versions []string, record []byte, newest Choice) Choice {
	var out Choice
	found := 0
	for i := len(versions) - 1; i >= 0; i-- {
		choice := g.in(versions[i]).decide(record)
		if len(choice.Candidates) == 0 {
			continue
		}
		if found == 0 {
			out = choice
			out.Version = versions[i]
		} else {
			out.Candidates = append(out.Candidates, choice.Candidates...)
		}
		found++
	}
	if found == 0 {
		return newest
	}
	out.VersionGuessed = found > 1
	return out
}

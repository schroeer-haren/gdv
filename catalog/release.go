// SPDX-License-Identifier: MIT

package catalog

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/schroeer-haren/gdv/internal/wire"
)

// checkReleases checks the releases; errors say which release and entry, never
// what it holds.
func checkReleases(releases []ReleaseData) error {
	dates := map[string]bool{}
	for i, r := range releases {
		if _, err := time.Parse(time.DateOnly, r.Date); err != nil {
			return fmt.Errorf("catalog: release %d: date must be YYYY-MM-DD", i)
		}
		if dates[r.Date] {
			return fmt.Errorf("catalog: release %d is given twice", i)
		}
		dates[r.Date] = true
		seen := map[versionKey]bool{}
		for j, v := range r.Versions {
			if err := checkTypeAndLine(v.RecordType, v.Line); err != nil {
				return fmt.Errorf("catalog: release %d, version %d: %w", i, j, err)
			}
			if !versionPattern(v.Version) {
				return fmt.Errorf("catalog: release %d, version %d: %w", i, j, errVersion)
			}
			k := versionKey{v.RecordType, v.Line}
			if seen[k] {
				return fmt.Errorf("catalog: release %d, version %d: record type and line given twice", i, j)
			}
			seen[k] = true
		}
	}
	return nil
}

// versionKey names what has a version: a record type and, if it has them, a line.
type versionKey struct{ recordType, line string }

var errVersion = errors.New("version must be digits.digits without leading zeros")

func checkTypeAndLine(recordType, line string) error {
	if len(recordType) != wire.RecordTypeLen {
		return fmt.Errorf("record type must have %d bytes", wire.RecordTypeLen)
	}
	if line != "" && len(line) != wire.LineOfBusinessLen {
		return fmt.Errorf("line of business must be empty or have %d bytes", wire.LineOfBusinessLen)
	}
	return nil
}

// checkSlots checks the header slots: each lies within the record, and no two
// of one header version and part share a byte.
func checkSlots(slots []HeaderSlotData) error {
	type place struct{ header, part string }
	taken := map[place]*[RecordLen + 1]bool{}
	for i, s := range slots {
		switch {
		case !versionPattern(s.HeaderVersion):
			return fmt.Errorf("catalog: header slot %d: header %w", i, errVersion)
		case len(s.Part) != partLen:
			return fmt.Errorf("catalog: header slot %d: part must have %d byte", i, partLen)
		case !inRecord(s.Pos, wire.VersionSlotLen):
			return fmt.Errorf("catalog: header slot %d: position %d outside the record", i, s.Pos)
		}
		if err := checkTypeAndLine(s.RecordType, s.Line); err != nil {
			return fmt.Errorf("catalog: header slot %d: %w", i, err)
		}
		t := taken[place{s.HeaderVersion, s.Part}]
		if t == nil {
			t = new([RecordLen + 1]bool)
			taken[place{s.HeaderVersion, s.Part}] = t
		}
		for p := s.Pos; p < s.Pos+wire.VersionSlotLen; p++ {
			if t[p] {
				return fmt.Errorf("catalog: header slot %d overlaps another slot at position %d", i, p)
			}
			t[p] = true
		}
	}
	return nil
}

// release is a release of the description with the version of each record type.
type release struct {
	date     string
	versions map[versionKey]string
}

// newReleases returns the releases, newest first. Dates are ISO dates, so their
// text order is their time order.
func newReleases(data []ReleaseData) []release {
	out := make([]release, 0, len(data))
	for _, r := range data {
		rel := release{date: r.Date, versions: make(map[versionKey]string, len(r.Versions))}
		for _, v := range r.Versions {
			rel.versions[versionKey{v.RecordType, v.Line}] = v.Version
		}
		out = append(out, rel)
	}
	slices.SortFunc(out, func(a, b release) int { return strings.Compare(b.date, a.date) })
	return out
}

// groupSlots sorts the header slots by the version of the header.
func groupSlots(slots []HeaderSlotData) map[string][]HeaderSlotData {
	out := map[string][]HeaderSlotData{}
	for _, s := range slots {
		out[s.HeaderVersion] = append(out[s.HeaderVersion], s)
	}
	return out
}

// Release returns the release of the description with the given date, "" for the
// newest. The result is a copy; its versions are ordered by record type and line.
func (c *Catalog) Release(date string) (ReleaseData, bool) {
	if c == nil {
		return ReleaseData{}, false
	}
	for i, r := range c.releases { // newest first
		if r.date != date && (date != "" || i != 0) {
			continue
		}
		out := ReleaseData{Date: r.date}
		for k, v := range r.versions {
			out.Versions = append(out.Versions, VersionData{RecordType: k.recordType, Line: k.line, Version: v})
		}
		slices.SortFunc(out.Versions, func(a, b VersionData) int {
			return cmp.Or(strings.Compare(a.RecordType, b.RecordType), strings.Compare(a.Line, b.Line))
		})
		return out, true
	}
	return ReleaseData{}, false
}

// HeaderSlots returns the version slots of a header of the given version, in
// the order the catalog was given them; none if the catalog knows no such header.
// The result is a copy.
func (c *Catalog) HeaderSlots(headerVersion string) []HeaderSlotData {
	if c == nil {
		return nil
	}
	return slices.Clone(c.slots[headerVersion])
}

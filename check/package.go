// SPDX-License-Identifier: MIT

package check

import (
	"cmp"
	"slices"
	"strings"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/portfolio"
)

// Package checks a package that is already read and returns its findings: those
// of every record, ordered by line, rule and position, then those of the package
// itself, ordered the same way. The description is the built-in one, and gdv.WithCatalog (the option the package was read with) names
// another; the zero catalog, new(catalog.Catalog), or one without layouts, says nothing about record types.
// A nil catalog (gdv.WithCatalog(nil)) cannot check anything and reports CatalogUnusable.
func Package(p *portfolio.Package, opt ...gdv.Option) []Finding {
	if p == nil {
		return nil
	}
	c, err := gdv.NewReader(nil, opt...).Catalog()
	if err != nil {
		return []Finding{{Rule: CatalogUnusable, Severity: severities[CatalogUnusable]}}
	}
	return packageWith(p, c)
}

// packageWith is Package for a description that is already chosen.
func packageWith(p *portfolio.Package, c *catalog.Catalog) []Finding {
	ck := newChecker(c)
	var records, pkg []Finding
	for _, r := range p.Records() {
		tick(1)
		records = append(records, ck.record(r)...)
	}
	for _, is := range p.Issues() {
		rule := Rule(is.Kind.String())
		pkg = append(pkg, Finding{Rule: rule, Severity: severities[rule], Line: is.Line, RecordType: ck.knownType(is.RecordType)})
	}
	pkg = append(pkg, trailerCount(p)...)
	sortFindings(records)
	sortFindings(pkg)
	return append(records, pkg...)
}

// sortFindings orders findings by line, then position of the field, then rule.
func sortFindings(fs []Finding) {
	slices.SortStableFunc(fs, func(a, b Finding) int {
		return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Field.Pos, b.Field.Pos), cmp.Compare(a.Rule, b.Rule))
	})
}

// checker holds what one call of Package learns about the catalog.
type checker struct {
	c *catalog.Catalog
	// types are the record types the catalog has layouts for; empty for a catalog that says nothing.
	types map[string]bool
	// described remembers per record type and line of business whether the catalog has layouts of them.
	described map[string]bool
}

func newChecker(c *catalog.Catalog) *checker {
	ck := &checker{c: c, types: map[string]bool{}, described: map[string]bool{}}
	if c != nil {
		for l := range c.Layouts() {
			ck.types[l.RecordType()] = true
		}
	}
	return ck
}

// knownType returns the record type if the catalog has layouts for it, otherwise "": four digits that no
// layout names are foreign bytes (a policy number, a customer number can start a line) and no report quotes them.
func (ck *checker) knownType(recordType string) string {
	if ck.types[recordType] {
		return recordType
	}
	return ""
}

// record returns the findings of one record: its issues, and a type of four
// digits that the catalog does not describe.
func (ck *checker) record(r *gdv.Record) []Finding {
	var out []Finding
	for _, is := range r.Issues() {
		rule := Rule(is.Kind.String())
		sev := severities[rule]
		if rule == RecordUnknown && len(ck.types) > 0 && !ck.hasLayoutsOfItsLine(r) {
			sev = Warning
		}
		out = append(out, Finding{Rule: rule, Severity: sev, Line: is.Line, RecordType: ck.knownType(is.RecordType), Part: is.Part})
	}
	if len(ck.types) > 0 && r.HasRecordType() && len(r.Raw()) <= catalog.RecordLen && !ck.types[r.RecordType()] {
		out = append(out, Finding{Rule: TypeUndescribed, Severity: severities[TypeUndescribed], Line: r.Line()})
	}
	return append(out, fields(r)...)
}

// hasLayoutsOfItsLine reports whether the catalog has layouts for the record's type and line of business, of
// which none fits. Where it has none, the library cannot tell a broken record from an old line it lacks: in the
// files in practice, records of the lines 041 and 029 (directories of 2007 and 2009) are unknown for
// that reason and fit their sister line exactly. The layouts of the main line of a subline (Choice.Origin is OriginMainLine) are
// only candidates: the line has none of its own, so the record is a warning, as before they were offered.
func (ck *checker) hasLayoutsOfItsLine(r *gdv.Record) bool {
	// the record may be shorter than the bytes the key needs: the reader treats it as blank-padded
	const keyLen = wire.LineOfBusinessPos - 1 + wire.LineOfBusinessLen
	head := []byte(strings.Repeat(" ", keyLen))
	copy(head, r.Raw())
	key := string(head[:wire.RecordTypeLen]) + string(head[wire.LineOfBusinessPos-1:])
	if has, ok := ck.described[key]; ok {
		return has
	}
	has := false
	if ck.c != nil {
		ch := r.Choice()
		if ch.Origin == catalog.OriginMainLine {
			ck.described[key] = false
			return false
		}
		for l := range ck.c.Layouts() {
			tick(1)
			if ch.Admits(l) {
				has = true
				break
			}
		}
	}
	ck.described[key] = has
	return has
}

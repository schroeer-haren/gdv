// SPDX-License-Identifier: MIT

package check

import (
	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/portfolio"
)

const (
	// trailerType is the record type of the trailer of a portfolio package.
	trailerType = "9999"
	// trailerCountPos is where the field "Anzahl der Sätze" of the trailer starts: bytes 5 to 14, in every
	// release of the catalog (a test reads it from all of them).
	trailerCountPos = 5
)

// trailerCount compares the count in the trailer with the records of the package. It says nothing where there
// is nothing to compare: no trailer, a trailer without layout (read without a catalog), a trailer cut off inside
// its count (blank padding makes it no number, and the record reports RecordTooShort), a count that is no number (the field check reports it), or a package
// of statements, whose count is unproven.
func trailerCount(p *portfolio.Package) []Finding {
	trailer := p.Trailer()
	if p.Kind() != portfolio.Portfolio || trailer == nil || trailer.RecordType() != trailerType || trailer.Layout() == nil {
		return nil
	}
	field, _ := trailer.Layout().FieldAt(trailerCountPos) // a layout without the field makes FieldAt fail below
	value, err := trailer.FieldAt(trailerCountPos)
	if err != nil {
		return nil
	}
	stated, err := value.Magnitude()
	if err != nil || stated.Unscaled() == int64(recordsOf(p)) {
		return nil
	}
	sev := severities[TrailerCountMismatch]
	if len(p.Transactions()) > 0 {
		// the rule is proven for contract data; the one sample of application data that exists, the GDV's own,
		// disagrees with it (108 for 35), so the file departs the way the sample does: an info
		sev = Info
	}
	return []Finding{{
		Rule: TrailerCountMismatch, Severity: sev, Line: trailer.Line(),
		RecordType: trailer.RecordType(), Part: trailer.Layout().Part(), Field: field,
	}}
}

// recordsOf counts the records strictly between the header and the trailer, of every type; a piece of a cut
// line continues a record and does not count. The header is the start of the package (portfolio starts a new
// package where a header part stands behind anything else), so no search for it is needed.
func recordsOf(p *portfolio.Package) int {
	records := p.Records()
	first := len(p.Header())
	n := 0
	for _, r := range records[first:] {
		tick(1)
		if r == p.Trailer() {
			break
		}
		if !continuesALine(r) {
			n++
		}
	}
	return n
}

// continuesALine reports whether the record is the rest of a line that was cut: it reports LineCut.
func continuesALine(r *gdv.Record) bool {
	for _, is := range r.Issues() {
		if is.Kind == gdv.LineCut {
			return true
		}
	}
	return false
}

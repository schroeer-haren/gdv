// SPDX-License-Identifier: MIT

package gdv

import (
	"slices"

	"github.com/schroeer-haren/gdv/catalog"
)

// apply stores the outcome of the layout choice.
func (d *recordData) apply(c catalog.Choice) {
	d.choice = c
	d.layout = c.Layout
}

// Choice returns the choice the catalog made when the record was read: the
// kind, the candidates and the assumptions (empty part number, fallback, weak
// mismatch). As changes the layout, not the choice. The zero Record and a
// record read without a catalog have the zero Choice. Issues derived from the
// choice (LayoutAmbiguous, NumberEmpty, DiscriminatorMismatch, FallbackUsed,
// RecordUnknown) are in Issues.
func (r *Record) Choice() catalog.Choice {
	c := r.data().choice
	c.Candidates = slices.Clone(c.Candidates)
	return c
}

// Candidates returns the layouts that fit the record when none could be chosen:
// several fit (an accident part whose repetition does not tell them apart), or
// the part number is empty in a group where the first part cannot be assumed.
// It is empty if the layout is known, the record type is not, or the part
// number is filled but unknown. It is the Candidates of Choice.
func (r *Record) Candidates() []*catalog.Layout { return slices.Clone(r.data().choice.Candidates) }

// As returns the same record read with another layout, for a caller who knows
// better than the catalog which of the Candidates applies. The record itself is
// not changed, and the copy keeps its Choice. The layout must be one the catalog
// considers for the record (Choice.Admits): of its record type and its line of
// business, of the line whose records it uses, or of the fallback where that
// applies. Otherwise the error is ErrLayoutMismatch.
func (r *Record) As(l *catalog.Layout) (*Record, error) {
	d := r.data()
	if !d.choice.Admits(l) {
		return nil, &FieldError{Err: ErrLayoutMismatch, Line: d.line}
	}
	as := *d
	as.layout = l
	return &Record{d: &as}, nil
}

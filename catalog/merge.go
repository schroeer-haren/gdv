// SPDX-License-Identifier: MIT

package catalog

import (
	"fmt"
	"slices"
)

// positions has one entry per byte of a record, counted from 1.
type positions [RecordLen + 1]int

// merge folds layout i (data index), a second description of the layout that
// data index j gave and that sits at index at of the catalog, into the catalog. Without a version nothing says the two
// come from different releases of the description, so they are a mistake. With
// one, they are the same part described again, by another release or page: they
// must agree, except that a filler of one may stand where the other has fields.
func (c *Catalog) merge(at, j, i int, ld LayoutData) error {
	if ld.Version == "" {
		return fmt.Errorf("catalog: layouts %d and %d cannot be told apart", j, i)
	}
	tick(1)
	l := c.layouts[at]
	fields, err := mergeFields(l.data.Fields, ld.Fields)
	if err != nil {
		return fmt.Errorf("catalog: layouts %d and %d: %w", j, i, err)
	}
	l.data.Fields = fields
	return nil
}

// mergeFields returns the fields of both descriptions of one part. Fields that
// are equal are kept once; a field that overlaps a different one is a conflict
// at the first byte they share. A filler gives way to fields: it keeps only the
// bytes no field takes, so that a blank field reads as empty and nothing a
// release describes is lost. The fields come back in the order of their positions.
func mergeFields(a, b []Field) ([]Field, error) {
	var owner positions // 0: free, else 1 + index in out
	var out []Field
	for _, f := range slices.Concat(a, b) {
		if f.Filler {
			continue
		}
		if o := owner[f.Pos]; o != 0 && out[o-1] == f {
			continue // the same field again
		}
		for p := f.Pos; p <= f.End(); p++ {
			if owner[p] != 0 {
				return nil, fmt.Errorf("different fields overlap at position %d", p)
			}
			owner[p] = len(out) + 1
		}
		out = append(out, f)
	}
	for _, f := range slices.Concat(a, b) {
		if !f.Filler {
			continue
		}
		out = appendFreeRuns(out, &owner, f)
	}
	slices.SortFunc(out, func(x, y Field) int { return x.Pos - y.Pos })
	return joinFillers(out), nil
}

// joinFillers makes one filler of fillers that follow each other: two releases
// that leave different stretches empty leave their union empty.
func joinFillers(fields []Field) []Field {
	var out []Field
	for _, f := range fields {
		if n := len(out); n > 0 && f.Filler && out[n-1].Filler && out[n-1].End()+1 == f.Pos {
			out[n-1].Len += f.Len
			continue
		}
		out = append(out, f)
	}
	return out
}

// appendFreeRuns adds the bytes of the filler f that no field takes, each
// stretch as a filler of its own, and marks them taken.
func appendFreeRuns(out []Field, owner *positions, f Field) []Field {
	inRun := false // the last byte seen is free and belongs to the last filler of out
	for p := f.Pos; p <= f.End(); p++ {
		if owner[p] != 0 {
			inRun = false
			continue
		}
		if !inRun {
			stretch := f
			stretch.Pos, stretch.Len = p, 0
			out = append(out, stretch)
			inRun = true
		}
		out[len(out)-1].Len++
		owner[p] = len(out)
	}
	return out
}

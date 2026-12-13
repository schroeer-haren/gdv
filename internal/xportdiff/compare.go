// SPDX-License-Identifier: MIT

package xportdiff

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// Kind says in what way two readings of a record differ.
type Kind string

// The kinds of difference.
const (
	OnlyOurs      Kind = "only-ours"      // a record of ours that theirs lacks
	OnlyTheirs    Kind = "only-theirs"    // a record of theirs that ours lacks
	KeyMismatch   Kind = "key"            // aligned, but the part differs (or, between two matches, the type)
	SparteDiffers Kind = "sparte"         // same type and part, other line of business
	NoLayout      Kind = "no-layout"      // ours chose no layout, theirs has fields
	LineDiffers   Kind = "line"           // the bytes of the record as a whole differ (theirs covers them without a gap)
	SegmentOurs   Kind = "segment-ours"   // a field of ours that is no field of theirs (other position or length)
	SegmentTheirs Kind = "segment-theirs" // a field of theirs that is no field of ours
	Value         Kind = "value"          // the same field, other bytes
	TheirsFailed  Kind = "theirs-failed"  // gdv.xport wrote no package for the file
)

// Category is what a difference is counted under: no value, only where it is.
type Category struct {
	Kind Kind
	Type string // record type (ours)
	Part string // part number (ours)
	Pos  int    // first byte of the field, 0 for a difference of a record
	// Other names the other side in a key mismatch ("type/part" of theirs) and marks fields that are fillers on one side.
	Other string
}

// Report counts what was compared and every difference by category.
type Report struct {
	Files, Packages, Failed    int
	OursRecords, TheirsRecords int
	Unread                     int // records of ours in packages that gdv.xport failed on: not compared
	Matched                    int // records aligned with the same type and part
	FieldsCompared             int // fields with the same segment on both sides
	FieldsEqual                int
	Diffs                      map[Category]int
}

// NewReport returns an empty report.
func NewReport() *Report { return &Report{Diffs: map[Category]int{}} }

// Add adds the counts of another report.
func (r *Report) Add(o *Report) {
	r.Files += o.Files
	r.Packages += o.Packages
	r.Failed += o.Failed
	r.OursRecords += o.OursRecords
	r.TheirsRecords += o.TheirsRecords
	r.Unread += o.Unread
	r.Matched += o.Matched
	r.FieldsCompared += o.FieldsCompared
	r.FieldsEqual += o.FieldsEqual
	for c, n := range o.Diffs {
		r.Diffs[c] += n
	}
}

// Unread is the report of a package that gdv.xport could not read: its n records of ours were not compared.
func Unread(n int) *Report {
	rep := NewReport()
	rep.Packages = 1
	rep.OursRecords, rep.Unread = n, n
	return rep
}

// maxCells bounds the table of the alignment (memory); a longer pair of sequences is aligned by position.
const maxCells = 40_000_000

// key is what records are aligned by: the record type. The part number is compared afterwards, so that a record that the two
// readings give different parts stays one aligned pair and is not counted as two missing records.
func key(r Record) string { return r.Type }

func fullKey(r Record) string { return r.Type + "/" + r.Part }

// Compare aligns the records in file order and compares the aligned ones.
func Compare(ours, theirs []Record) *Report {
	rep := NewReport()
	rep.Files = 1
	rep.OursRecords, rep.TheirsRecords = len(ours), len(theirs)
	pairs := align(ours, theirs)
	oi, ti := 0, 0
	flush := func(oEnd, tEnd int) { // the stretch between two matches: pair by position, count the rest
		for oi < oEnd && ti < tEnd {
			o, t := ours[oi], theirs[ti]
			rep.Diffs[Category{Kind: KeyMismatch, Type: o.Type, Part: o.Part, Other: fullKey(t)}]++
			oi++
			ti++
		}
		for ; oi < oEnd; oi++ {
			rep.Diffs[Category{Kind: OnlyOurs, Type: ours[oi].Type, Part: ours[oi].Part}]++
		}
		for ; ti < tEnd; ti++ {
			rep.Diffs[Category{Kind: OnlyTheirs, Type: theirs[ti].Type, Part: theirs[ti].Part}]++
		}
	}
	for _, p := range pairs {
		flush(p[0], p[1])
		compareRecords(rep, ours[p[0]], theirs[p[1]])
		oi, ti = p[0]+1, p[1]+1
	}
	flush(len(ours), len(theirs))
	return rep
}

func compareRecords(rep *Report, o, t Record) {
	rep.Matched++
	lineEqual := o.Line != "" && o.Line == t.Line
	if o.Line != "" && t.Line != "" && !lineEqual {
		rep.Diffs[Category{Kind: LineDiffers, Type: o.Type, Part: o.Part}]++
	}
	if o.Part != t.Part {
		rep.Diffs[Category{Kind: KeyMismatch, Type: o.Type, Part: o.Part, Other: fullKey(t)}]++
		return
	}
	if t.HasSparte && o.Sparte != t.Sparte {
		rep.Diffs[Category{Kind: SparteDiffers, Type: o.Type, Part: o.Part}]++
	}
	if o.NoLayout {
		rep.Diffs[Category{Kind: NoLayout, Type: o.Type, Part: o.Part}]++
		return
	}
	same := ""
	if lineEqual {
		same = "same-bytes"
	}
	compareFields(rep, o, t, same)
}

// compareFields compares the fields of two records of the same type and part by their segments. same marks a record whose bytes
// are the same on both sides (only the cut differs).
func compareFields(rep *Report, o, t Record, same string) {
	type segment struct{ pos, n int }
	theirsBy := make(map[segment]Field, len(t.Fields))
	for _, f := range t.Fields {
		theirsBy[segment{f.Pos, f.Len}] = f
	}
	oursBy := make(map[segment]bool, len(o.Fields))
	for _, f := range o.Fields {
		s := segment{f.Pos, f.Len}
		oursBy[s] = true
		tf, ok := theirsBy[s]
		switch {
		case !ok:
			rep.Diffs[Category{Kind: SegmentOurs, Type: o.Type, Part: o.Part, Pos: f.Pos, Other: fillerTag(f.Filler, same)}]++
		case tf.Hash != f.Hash:
			rep.FieldsCompared++
			rep.Diffs[Category{Kind: Value, Type: o.Type, Part: o.Part, Pos: f.Pos, Other: fillerTag(f.Filler, same)}]++
		default:
			rep.FieldsCompared++
			rep.FieldsEqual++
		}
	}
	for _, f := range t.Fields {
		if !oursBy[segment{f.Pos, f.Len}] {
			rep.Diffs[Category{Kind: SegmentTheirs, Type: o.Type, Part: o.Part, Pos: f.Pos, Other: fillerTag(f.Filler, same)}]++
		}
	}
}

// fillerTag marks a field that is a filler on one side, and a record whose bytes are the same on both sides.
func fillerTag(filler bool, same string) string {
	if filler {
		return strings.TrimSpace("filler " + same)
	}
	return same
}

// align returns the matched index pairs (a longest common subsequence of the keys), in order.
func align(ours, theirs []Record) [][2]int {
	n, m := len(ours), len(theirs)
	if n == 0 || m == 0 {
		return nil
	}
	if (n+1)*(m+1) > maxCells {
		var pairs [][2]int
		for i := 0; i < n && i < m; i++ {
			if key(ours[i]) == key(theirs[i]) {
				pairs = append(pairs, [2]int{i, i})
			}
		}
		return pairs
	}
	w := m + 1
	lcs := make([]uint32, (n+1)*w)
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			switch {
			case key(ours[i]) == key(theirs[j]):
				lcs[i*w+j] = lcs[(i+1)*w+j+1] + 1
			case lcs[(i+1)*w+j] >= lcs[i*w+j+1]:
				lcs[i*w+j] = lcs[(i+1)*w+j]
			default:
				lcs[i*w+j] = lcs[i*w+j+1]
			}
		}
	}
	var pairs [][2]int
	for i, j := 0, 0; i < n && j < m; {
		switch {
		case key(ours[i]) == key(theirs[j]):
			pairs = append(pairs, [2]int{i, j})
			i++
			j++
		case lcs[(i+1)*w+j] >= lcs[i*w+j+1]:
			i++
		default:
			j++
		}
	}
	return pairs
}

// Write prints the totals and the categories, sorted, one per line. It names kinds, record types, parts and positions only.
func (r *Report) Write(w io.Writer) error {
	var b strings.Builder
	fmt.Fprintf(&b, "files %d, packages %d (gdv.xport wrote nothing for %d), records ours %d (%d of them in packages gdv.xport failed on) theirs %d, aligned with the same type %d\n",
		r.Files, r.Packages, r.Failed, r.OursRecords, r.Unread, r.TheirsRecords, r.Matched)
	fmt.Fprintf(&b, "fields compared %d, equal %d, different %d\n", r.FieldsCompared, r.FieldsEqual, r.FieldsCompared-r.FieldsEqual)
	cats := make([]Category, 0, len(r.Diffs))
	for c := range r.Diffs {
		cats = append(cats, c)
	}
	sort.Slice(cats, func(i, j int) bool {
		a, c := cats[i], cats[j]
		if a.Kind != c.Kind {
			return a.Kind < c.Kind
		}
		if a.Type != c.Type {
			return a.Type < c.Type
		}
		if a.Part != c.Part {
			return a.Part < c.Part
		}
		if a.Pos != c.Pos {
			return a.Pos < c.Pos
		}
		return a.Other < c.Other
	})
	for _, c := range cats {
		fmt.Fprintf(&b, "%6d  %-14s type %s part %q pos %3d %s\n", r.Diffs[c], c.Kind, c.Type, c.Part, c.Pos, c.Other)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

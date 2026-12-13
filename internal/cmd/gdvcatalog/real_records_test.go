// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// Criterion 3: the two sample files of the GDV. Every record has a layout (the
// reader gives each one), none is ambiguous, and the only records read by the
// "empty part number means the first part" rule are the 11 the documentation
// lists: motor 0220.051 to 054 (10 records) and the one household record
// 0210.130 (docs/architecture.md 1.2). The files are the 2023 description's
// own samples of release 2002 and 2009; they are read with the
// layouts of 2023. Counts of record types were made with awk on the files,
// independent of the reader.
func TestRealSampleFilesGetALayoutForEveryRecordExceptNothing(t *testing.T) {
	o := realOfficial(t)
	for _, f := range []struct {
		file    string
		records int
		types   map[string]int
		noNum   map[string]int // records without a part number, by layout: 11 in the first sample, 0 in the second
	}{
		{
			"musterdatei_041222.txt", 165,
			map[string]int{"0001": 2, "0100": 41, "0200": 14, "0210": 15, "0211": 11, "0220": 50, "0221": 31, "9999": 1},
			map[string]int{"0210.130/1": 1, "0220.051/1": 4, "0220.052/1": 3, "0220.053/1": 1, "0220.054/1": 2},
		},
		{
			"musterdatei_kfzantrag.txt", 38,
			map[string]int{"0001": 2, "0052": 4, "0100": 8, "0200": 4, "0210": 8, "0220": 7, "9952": 4, "9999": 1},
			map[string]int{},
		},
	} {
		t.Run(f.file, func(t *testing.T) {
			in, err := os.Open(cached(t, f.file))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = in.Close() }()
			types, noNum := map[string]int{}, map[string]int{}
			records := 0
			for r, err := range gdv.NewReader(in, gdv.WithCatalog(o.catalog)).Records() {
				if err != nil {
					t.Fatalf("a record fails to read (line %d)", records+1)
				}
				records++
				types[r.RecordType()]++
				c := r.Choice()
				if c.Kind != catalog.Certain || r.Layout() == nil {
					t.Errorf("record %d (type %s): %v with %d candidates; want a layout", records, r.RecordType(), c.Kind, len(c.Candidates))
					continue
				}
				if c.NoNumber {
					l := r.Layout()
					noNum[fmt.Sprintf("%s.%s/%s", l.RecordType(), l.LineOfBusiness(), l.Part())]++
				}
			}
			if records != f.records || !equalCounts(types, f.types) {
				t.Errorf("read %d records of types %v, want %d of %v", records, types, f.records, f.types)
			}
			if !equalCounts(noNum, f.noNum) {
				t.Errorf("records read as the first part for want of a number: %v, want %v", noNum, f.noNum)
			}
		})
	}
}

func equalCounts(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// Criterion 5: a record made from each layout chooses that layout. The
// record has the record type, the line of business, the part number at its
// position and the first value of every discriminator; the rest is blank or
// filled with data that cannot be mistaken for a part number or a
// discriminator (a letter in text, a zero in numbers and dates). No layout
// is an exception: the accident parts of docs/architecture.md 3.1 are
// settled by their weak discriminators when those are filled, as here, and
// the pairs that are not settled need data that happens to look like another
// part, which the filling here avoids.
func TestRealCatalogChoosesTheLayoutAGeneratedRecordIsMadeFrom(t *testing.T) {
	o := realOfficial(t)
	layouts := slices.Collect(o.catalog.Layouts())
	if len(layouts) != len(o.data.Layouts) {
		t.Fatalf("%d layouts in the catalog, %d in the data", len(layouts), len(o.data.Layouts))
	}
	for _, m := range []struct {
		name       string
		fill, weak bool
	}{{"blank data", false, true}, {"filled data", true, true}, {"filled data, weak discriminators blank", true, false}} {
		wrong := 0
		for i, ld := range o.data.Layouts {
			c := o.catalog.Choose(catalog.Header{}, generated(ld, m.fill, m.weak))
			if c.Kind != catalog.Certain || c.Layout != layouts[i] || c.NoNumber || c.WeakMismatch {
				wrong++
				t.Errorf("%s: a record of layout %s.%s/%s (number %d in the catalog, discriminators %v) is %v with layout %v, no number %v, weak mismatch %v",
					m.name, ld.RecordType, ld.LineOfBusiness, ld.Part, i, ld.Discriminators, c.Kind, c.Layout, c.NoNumber, c.WeakMismatch)
			}
		}
		t.Logf("%s: %d of %d layouts not found", m.name, wrong, len(layouts))
	}
}

// generated makes a record that belongs to the layout; withWeak says whether
// the weak discriminators are written or left blank.
func generated(l catalog.LayoutData, fill, withWeak bool) []byte {
	rec := blankRecord(l.RecordType, l.LineOfBusiness, l.Part, l.PartPos)
	taken := make([]bool, catalog.RecordLen+1) // bytes that identify the record
	mark := func(pos, n int) {
		for k := pos; k < pos+n && k <= catalog.RecordLen; k++ {
			taken[k] = true
		}
	}
	mark(wire.RecordTypePos, wire.RecordTypeLen)
	if l.LineOfBusiness != "" {
		mark(wire.LineOfBusinessPos, wire.LineOfBusinessLen)
	}
	if l.PartPos != catalog.NoPartNumber {
		mark(l.PartPos, 1)
	}
	for _, d := range l.Discriminators {
		if d.Weak && !withWeak {
			mark(d.Pos, len(d.Values[0])) // stays blank and is not data either
			continue
		}
		copy(rec[d.Pos-1:], d.Values[0])
		mark(d.Pos, len(d.Values[0]))
	}
	if !fill {
		return rec
	}
	for _, f := range l.Fields {
		if slices.Contains(taken[f.Pos:f.End()+1], true) {
			continue
		}
		pad := "Q"
		if f.Kind != catalog.Alphanumeric {
			pad = "0"
		}
		copy(rec[f.Pos-1:], strings.Repeat(pad, f.Len))
	}
	return rec
}

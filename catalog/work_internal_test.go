// SPDX-License-Identifier: MIT

package catalog

import (
	"fmt"
	"testing"
)

// workOfNew is the steps New takes for n layouts that differ in one discriminator, or, with merges, for n parts that
// are each described twice, so that New folds the second description into the first.
func workOfNew(t *testing.T, n int, merges bool) int64 {
	t.Helper()
	var d Data
	for i := range n {
		ld := LayoutData{
			RecordType: "0200", Part: "1", PartPos: 256, Version: "1.0",
			Discriminators: []Discriminator{{Pos: 60, Values: []string{fmt.Sprintf("%08d", i)}}},
		}
		d.Layouts = append(d.Layouts, ld)
		if merges {
			d.Layouts = append(d.Layouts, ld) // the same part again, as a later release describes it
		}
	}
	before := work.Load()
	if _, err := New(d); err != nil {
		t.Fatal(err)
	}
	return work.Load() - before
}

// New must stay linear: it once compared every layout with every other one. Four times the layouts take about four times the
// steps, not sixteen, and at most a small multiple of them. The test is serial: the counter is shared.
func TestNewWorkGrowsLinearlyWithTheLayouts(t *testing.T) {
	const n = 20_000
	small, large := workOfNew(t, n, false), workOfNew(t, 4*n, false)
	if small < n {
		t.Fatalf("%d steps for %d layouts: the counter does not count", small, n)
	}
	if large > 5*small || large > 10*4*n {
		t.Errorf("%d layouts took %d steps, %d took %d: more than linear", n, small, 4*n, large)
	}
}

// Folding the second description of a part into the first stays linear too: the layout is found by its index, not searched.
func TestNewWorkOfMergesGrowsLinearlyWithTheDescriptions(t *testing.T) {
	const n = 5_000
	small, large := workOfNew(t, n, true), workOfNew(t, 4*n, true)
	if small < n {
		t.Fatalf("%d steps for %d descriptions: the counter does not count", small, n)
	}
	if large > 5*small || large > 10*8*n {
		t.Errorf("%d parts took %d steps, %d took %d: more than linear", n, small, 4*n, large)
	}
}

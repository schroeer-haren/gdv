// SPDX-License-Identifier: MIT

package gdv_test

import (
	"bytes"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// The deductibles of comprehensive and partial cover state no decimal places on their pages. They are read as whole
// currency units (docs/edge-cases.md, "Motor deductibles") in every layout that has them; the repetition in 0221
// states two decimals.
func TestMotorDeductiblesAreWholeCurrencyUnits(t *testing.T) {
	t.Parallel()
	c, err := catalog.Default()
	if err != nil {
		t.Fatal(err)
	}
	type place struct {
		line string
		pos  int
	}
	// 0220: position and length, the versions of the layouts that have the place (all releases)
	want := map[place]int{{"052", 128}: 3, {"052", 151}: 3, {"053", 116}: 2}
	got := map[place]int{}
	for l := range c.Layouts() {
		if l.RecordType() != "0220" || l.Part() != "1" {
			continue
		}
		for f := range l.Fields() {
			p := place{l.LineOfBusiness(), f.Pos}
			if _, ok := want[p]; !ok {
				continue
			}
			got[p]++
			if f.Len != 10 || f.Decimals != 0 || f.DecimalsUnstated {
				t.Errorf("0220.%s version %s pos %d: len %d, decimals %d, unstated %v; want 10, 0, false",
					p.line, l.Version(), p.pos, f.Len, f.Decimals, f.DecimalsUnstated)
			}
		}
	}
	for p, n := range want {
		if got[p] != n {
			t.Errorf("0220.%s pos %d in %d layouts, want %d", p.line, p.pos, got[p], n)
		}
	}
}

// A deductible of 300 units is written as 300 and read back as 300, not as 3.00; a fraction cannot be written.
func TestMotorDeductibleIsWrittenAndReadInWholeUnits(t *testing.T) {
	t.Parallel()
	c, err := catalog.Default()
	if err != nil {
		t.Fatal(err)
	}
	for l := range c.Layouts() {
		if l.RecordType() != "0220" || l.LineOfBusiness() != "053" || l.Part() != "1" {
			continue
		}
		f, ok := l.FieldAt(116)
		if !ok {
			t.Fatalf("version %s has no field at 116", l.Version())
		}
		b := gdv.NewRecordBuilder(l)
		if err := b.SetDecimal(f, gdv.NewDecimal(3005, 1)); err == nil {
			t.Errorf("version %s: 300.5 was written into a field of whole units", l.Version())
		}
		if err := b.SetDecimal(f, gdv.NewDecimal(300, 0)); err != nil {
			t.Fatal(err)
		}
		var rec *gdv.Record
		for r, err := range gdv.NewReader(bytes.NewReader(b.Bytes())).Records() {
			if err != nil {
				t.Fatal(err)
			}
			rec = r
		}
		if got := string(rec.Raw()[115:125]); got != "0000000300" {
			t.Errorf("version %s: bytes 116-125 = %q", l.Version(), got)
		}
		v, err := rec.FieldAt(116)
		if err != nil {
			t.Fatal(err)
		}
		d, err := v.Decimal()
		if err != nil || d.String() != "300" {
			t.Errorf("version %s: Decimal = %v, %v; want 300", l.Version(), d, err)
		}
	}
}

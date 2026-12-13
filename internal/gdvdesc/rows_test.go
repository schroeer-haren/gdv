// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"slices"
	"testing"
)

func TestIsFillerNeedsTheNameAndTheStartOfTheRemark(t *testing.T) {
	const remark = "Leerstellen Freie Stellen für weitere Belegung"
	tests := []struct {
		name, remark string
		want         bool
	}{
		{"Leerstellen", remark, true},
		{"Leerstellen", remark + " und mehr", true},
		{"Leerstellen", "", false}, // the nine rows of release 2023 that are fields
		{"Leerstellen", "Hier " + remark, false},
		{"Leerstelle", remark, false},
		{"leerstellen", remark, false},
	}
	for _, tt := range tests {
		if got := IsFiller(tt.name, tt.remark); got != tt.want {
			t.Errorf("IsFiller(%q, %q) = %t, want %t", tt.name, tt.remark, got, tt.want)
		}
	}
}

func TestInNumberOrder(t *testing.T) {
	row := func(number, pos int) Field { return Field{Number: number, Pos: pos} }
	numbers := func(fs []Field) (out []int) {
		for _, f := range fs {
			out = append(out, f.Number)
		}
		return out
	}
	id := func(f Field) Field { return f }
	tests := []struct {
		name   string
		fields []Field
		want   []int
		ok     bool
	}{
		{"in order", []Field{row(1, 1), row(2, 5), row(3, 9)}, []int{1, 2, 3}, true},
		{"two rows swapped, addresses follow the numbers", []Field{row(1, 1), row(3, 9), row(2, 5)}, []int{1, 2, 3}, true},
		{"numbers skipped stay skipped", []Field{row(1, 1), row(4, 9), row(3, 5)}, []int{1, 3, 4}, true},
		{"swapped, addresses do not follow", []Field{row(1, 1), row(3, 5), row(2, 9)}, []int{1, 2, 3}, false},
		// a part that is in order of numbers is not looked at, whatever its addresses do (Build finds a gap or an overlap)
		{"in order, addresses go down", []Field{row(1, 9), row(2, 5)}, []int{1, 2}, true},
		{"swapped with the same address", []Field{row(1, 5), row(3, 5), row(2, 9)}, []int{1, 2, 3}, false},
		{"empty", nil, nil, true},
		{"one", []Field{row(7, 3)}, []int{7}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := slices.Clone(tt.fields)
			if got := InNumberOrder(fs, id); got != tt.ok {
				t.Errorf("InNumberOrder = %t, want %t", got, tt.ok)
			}
			if got := numbers(fs); !slices.Equal(got, tt.want) {
				t.Errorf("numbers = %v, want %v", got, tt.want)
			}
		})
	}
}

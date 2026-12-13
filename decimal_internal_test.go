// SPDX-License-Identifier: MIT

package gdv

import "testing"

// No file field is signed yet (the sign field behind an amount comes with the first layout
// that has one), so negative numbers are built here, inside the package, not through the API.
func TestDecimalStringOfNegativeNumbers(t *testing.T) {
	t.Parallel()
	tests := []struct {
		d    Decimal
		want string
	}{
		{Decimal{unscaled: -5, scale: 2}, "-0.05"},
		{Decimal{unscaled: -123450, scale: 2}, "-1234.50"},
		{Decimal{unscaled: -42, scale: 0}, "-42"},
		{Decimal{unscaled: 5, scale: 2}, "0.05"},
	}
	for _, tt := range tests {
		if got := tt.d.String(); got != tt.want {
			t.Errorf("Decimal{%d, %d}.String() = %q, want %q", tt.d.unscaled, tt.d.scale, got, tt.want)
		}
	}
}

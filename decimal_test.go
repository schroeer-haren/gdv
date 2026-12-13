// SPDX-License-Identifier: MIT

package gdv_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

func numberCatalog(t *testing.T, length, decimals int) *catalog.Catalog {
	t.Helper()
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{
		RecordType: "0200", Part: "1", PartPos: 256,
		Fields: []catalog.Field{
			{Name: "Number", Pos: 44, Len: length, Kind: catalog.Numeric, Decimals: decimals},
			{Name: "Text", Pos: 100, Len: 5},
		},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func numberValue(t *testing.T, length, decimals int, bytes string) gdv.Value {
	t.Helper()
	r := readOne(t, numberCatalog(t, length, decimals), put("0200", map[int]string{256: "1", 44: bytes}))
	v, err := r.Field("Number")
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestMagnitude(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name            string
		length, decimal int
		bytes           string
		want            string
		unscaled        int64
	}{
		{"two decimal places", 12, 2, "000000123450", "1234.50", 123450},
		{"below one", 12, 2, "000000000005", "0.05", 5},
		{"zero", 12, 2, "000000000000", "0.00", 0},
		{"no decimal places", 4, 0, "0042", "42", 42},
		{"leading zeros beyond 18 digits", 20, 2, "00000000000000012345", "123.45", 12345},
		{"leading blank padding", 8, 2, "    1234", "12.34", 1234},
		{"18 digits", 18, 2, "999999999999999999", "9999999999999999.99", 999999999999999999},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d, err := numberValue(t, tt.length, tt.decimal, tt.bytes).Magnitude()
			if err != nil {
				t.Fatal(err)
			}
			if d.String() != tt.want || d.Unscaled() != tt.unscaled || d.Scale() != tt.decimal {
				t.Errorf("Decimal = %s (unscaled %d, scale %d), want %s (%d, %d)",
					d, d.Unscaled(), d.Scale(), tt.want, tt.unscaled, tt.decimal)
			}
		})
	}
}

func TestMagnitudeErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name            string
		length, decimal int
		bytes           string
		want            error
	}{
		{"letter", 3, 0, "12A", gdv.ErrValue},
		{"blanks", 3, 0, "", gdv.ErrValue},
		{"trailing blanks: a left-aligned number has an unclear scale", 8, 2, "1234    ", gdv.ErrValue},
		{"inner blank", 4, 0, "1 34", gdv.ErrValue},
		{"sign character", 4, 0, "-123", gdv.ErrValue},
		{"19 significant digits", 19, 0, "1234567890123456789", gdv.ErrTooLarge},
		{"27 digits", 27, 2, "123456789012345678901234567", gdv.ErrTooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d, err := numberValue(t, tt.length, tt.decimal, tt.bytes).Magnitude()
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			if d != (gdv.Decimal{}) {
				t.Errorf("Decimal = %v on error, want zero", d)
			}
			msg := err.Error()
			if strings.Contains(msg, "12A") || strings.Contains(msg, "1234") {
				t.Errorf("error reveals content: %q", msg)
			}
			for _, want := range []string{"line 1", "0200", "Number"} {
				if !strings.Contains(msg, want) {
					t.Errorf("error %q does not name %q", msg, want)
				}
			}
		})
	}
}

func TestMagnitudeOnTextField(t *testing.T) {
	t.Parallel()
	r := readOne(t, numberCatalog(t, 4, 0), put("0200", map[int]string{256: "1", 100: "12345"}))
	v, err := r.Field("Text")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.Magnitude(); !errors.Is(err, gdv.ErrValue) {
		t.Errorf("error = %v, want ErrValue for a text field", err)
	}
}

func TestErrorNamesThePositionOfAnUnnamedField(t *testing.T) {
	t.Parallel()
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{
		RecordType: "0200", Part: "1", PartPos: 256,
		Fields: []catalog.Field{{Pos: 44, Len: 4, Kind: catalog.Numeric}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	v, err := readOne(t, c, put("0200", map[int]string{256: "1", 44: "12A4"})).FieldAt(44)
	if err != nil {
		t.Fatal(err)
	}
	_, err = v.Magnitude()
	if err == nil || !strings.Contains(err.Error(), "position 44") {
		t.Errorf("error = %v, want it to name position 44", err)
	}
}

func TestZeroValueIsSafe(t *testing.T) {
	t.Parallel()
	var v gdv.Value
	if v.Text() != "" || !v.IsEmpty() || len(v.Raw()) != 0 {
		t.Error("zero Value is not empty")
	}
	if _, err := v.Magnitude(); !errors.Is(err, gdv.ErrValue) {
		t.Errorf("Decimal error = %v, want ErrValue", err)
	}
	if _, err := v.Date(); !errors.Is(err, gdv.ErrValue) {
		t.Errorf("Date error = %v, want ErrValue", err)
	}
}

func TestNewDecimal(t *testing.T) {
	t.Parallel()
	tests := []struct {
		unscaled int64
		scale    int
		want     string
	}{
		{123450, 2, "1234.50"},
		{-5, 2, "-0.05"},
		{7, 0, "7"},
		{0, 3, "0.000"},
		{5, -1, "50"},
		{-7, -2, "-700"},
		{0, -3, "0"}, // a negative scale scales up exactly
	}
	for _, tt := range tests {
		got := gdv.NewDecimal(tt.unscaled, tt.scale)
		if got.String() != tt.want {
			t.Errorf("NewDecimal(%d, %d) = %s, want %s", tt.unscaled, tt.scale, got, tt.want)
		}
		if got.Unscaled() != tt.unscaled || got.Scale() != tt.scale {
			t.Errorf("NewDecimal(%d, %d) has unscaled %d and scale %d", tt.unscaled, tt.scale, got.Unscaled(), got.Scale())
		}
	}
}

// String writes every decimal place and every zero, the documented pitfall of NewDecimal: a scale
// of 50 gives 50 places, with no limit and no rounding.
func TestDecimalStringWritesAllPlacesOfALargeScale(t *testing.T) {
	t.Parallel()
	tests := []struct {
		d    gdv.Decimal
		want string
	}{
		{gdv.NewDecimal(5, 50), "0." + strings.Repeat("0", 49) + "5"},
		{gdv.NewDecimal(-5, 50), "-0." + strings.Repeat("0", 49) + "5"},
		{gdv.NewDecimal(5, -50), "5" + strings.Repeat("0", 50)},
		{gdv.NewDecimal(0, -50), "0"},
	}
	for _, tt := range tests {
		if got := tt.d.String(); got != tt.want {
			t.Errorf("String of unscaled %d, scale %d = %q, want %q", tt.d.Unscaled(), tt.d.Scale(), got, tt.want)
		}
	}
}

// A number whose decimal places the description does not state has no scale a
// caller could trust: Magnitude and Decimal refuse it instead of reading it as a
// whole number, and Raw still gives the digits.
func TestNumberWithUnstatedDecimalsIsRefused(t *testing.T) {
	t.Parallel()
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{
		RecordType: "0200", Part: "1", PartPos: 256,
		Fields: []catalog.Field{{Name: "Number", Pos: 44, Len: 14, Kind: catalog.Numeric, DecimalsUnstated: true}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	v, err := readOne(t, c, put("0200", map[int]string{256: "1", 44: "00000000012345"})).Field("Number")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.Magnitude(); !errors.Is(err, gdv.ErrDecimalsUnstated) {
		t.Errorf("Magnitude error = %v, want ErrDecimalsUnstated", err)
	}
	if _, err := v.Decimal(); !errors.Is(err, gdv.ErrDecimalsUnstated) {
		t.Errorf("Decimal error = %v, want ErrDecimalsUnstated", err)
	}
	if string(v.Raw()) != "00000000012345" {
		t.Error("Raw changed")
	}
	if _, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{
		RecordType: "0200", Part: "1", PartPos: 256,
		Fields: []catalog.Field{{Name: "N", Pos: 44, Len: 14, Kind: catalog.Numeric, Decimals: 2, DecimalsUnstated: true}},
	}}}); err == nil {
		t.Error("New accepted unstated decimals together with decimals")
	}
}

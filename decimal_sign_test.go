// SPDX-License-Identifier: MIT

package gdv_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

func signedCatalog(tb testing.TB) *catalog.Catalog {
	tb.Helper()
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{{
			RecordType: "0200", Part: "1", PartPos: 256,
			Fields: []catalog.Field{
				{Name: "Amount", Pos: 44, Len: 12, Kind: catalog.Numeric, Decimals: 2},
				{Name: "Sign", Pos: 56, Len: 1, Table: "signs"},
				{Name: "Plain", Pos: 60, Len: 6, Kind: catalog.Numeric, Decimals: 2},
				{Name: "Text", Pos: 100, Len: 5},
				{Name: "Debt", Pos: 110, Len: 6, Kind: catalog.Numeric, Decimals: 2, AlwaysNegative: true},
			},
		}},
		Tables: []catalog.TableData{{Name: "signs", Entries: []catalog.Entry{{Key: "-", Text: "negative"}, {Key: "+", Text: "positive"}}}},
	})
	if err != nil {
		tb.Fatal(err)
	}
	return c
}

func signedValue(t *testing.T, field, amount, sign string) gdv.Value {
	t.Helper()
	r := readOne(t, signedCatalog(t), put("0200", map[int]string{256: "1", 44: amount, 56: sign, 60: "000042", 100: "ab"}))
	v, err := r.Field(field)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestDecimal(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, amount, sign, want string
		unscaled                 int64
	}{
		{"plus", "000000123450", "+", "1234.50", 123450},
		{"minus negates", "000000123450", "-", "-1234.50", -123450},
		{"minus below one", "000000000005", "-", "-0.05", -5},
		{"minus with zero is zero", "000000000000", "-", "0.00", 0},
		{"blank sign of a zero amount is zero: insurers leave it blank", "000000000000", " ", "0.00", 0},
		{"plus with zero", "000000000000", "+", "0.00", 0},
		{"blank padding in front of the digits", "      123450", "-", "-1234.50", -123450},
		{"a large amount", "000999999999", "-", "-9999999.99", -999999999},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d, err := signedValue(t, "Amount", tt.amount, tt.sign).Decimal()
			if err != nil {
				t.Fatal(err)
			}
			if d.String() != tt.want || d.Unscaled() != tt.unscaled || d.Scale() != 2 {
				t.Errorf("Decimal = %s (unscaled %d, scale %d), want %s (%d, 2)", d, d.Unscaled(), d.Scale(), tt.want, tt.unscaled)
			}
		})
	}
}

// Magnitude is the unsigned number, whatever the sign field says.
func TestMagnitudeIgnoresTheSignField(t *testing.T) {
	t.Parallel()
	d, err := signedValue(t, "Amount", "000000123450", "-").Magnitude()
	if err != nil || d.String() != "1234.50" {
		t.Errorf("Magnitude = %v, %v; want 1234.50 (magnitude)", d, err)
	}
}

func TestDecimalOfAFieldWithoutSignIsTheMagnitude(t *testing.T) {
	t.Parallel()
	d, err := signedValue(t, "Plain", "000000123450", "-").Decimal()
	if err != nil || d.String() != "0.42" {
		t.Errorf("Decimal = %v, %v; want 0.42", d, err)
	}
}

func TestDecimalRefusesWhatItCannotRead(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, field, amount, sign string
		want                      error
	}{
		{"blank sign with an amount: no evidence which it means", "Amount", "000000123450", " ", gdv.ErrValue},
		{"another byte", "Amount", "000000123450", "X", gdv.ErrValue},
		{"zero as sign", "Amount", "000000123450", "0", gdv.ErrValue},
		{"amount not a number", "Amount", "00000012345A", "+", gdv.ErrValue},
		{"blank amount", "Amount", "", "+", gdv.ErrValue},
		{"a text field", "Text", "000000123450", "+", gdv.ErrValue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d, err := signedValue(t, tt.field, tt.amount, tt.sign).Decimal()
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			if d != (gdv.Decimal{}) {
				t.Errorf("Decimal = %v on error, want zero", d)
			}
			msg := err.Error()
			for _, want := range []string{"line 1", "0200", tt.field} {
				if !strings.Contains(msg, want) {
					t.Errorf("error %q does not name %q", msg, want)
				}
			}
			if strings.Contains(msg, "12345") {
				t.Errorf("error reveals content: %q", msg)
			}
		})
	}
}

// The description says "Immer negativ" and has no sign field: the digits are the
// magnitude of a negative number, and no byte confirms it. A positive number
// would be a wrong value, a negative one a guess, so the caller is told.
func TestDecimalRefusesAnAmountThatIsAlwaysNegative(t *testing.T) {
	t.Parallel()
	r := readOne(t, signedCatalog(t), put("0200", map[int]string{256: "1", 110: "000042"}))
	v, err := r.Field("Debt")
	if err != nil {
		t.Fatal(err)
	}
	d, err := v.Decimal()
	if !errors.Is(err, gdv.ErrValue) || d != (gdv.Decimal{}) {
		t.Errorf("Decimal = %v, %v; want ErrValue and no number", d, err)
	}
	if msg := err.Error(); !strings.Contains(msg, "Debt") || strings.Contains(msg, "42") {
		t.Errorf("error %q must name the field and no content", msg)
	}
	if got, err := v.Magnitude(); err != nil || got.String() != "0.42" {
		t.Errorf("Decimal = %v, %v; want the magnitude 0.42", got, err)
	}
}

func TestDecimalOfAValueWithoutRecordIsAnError(t *testing.T) {
	t.Parallel()
	var v gdv.Value
	if _, err := v.Decimal(); !errors.Is(err, gdv.ErrValue) {
		t.Errorf("error = %v, want ErrValue", err)
	}
}

// Magnitude gives the digits of an amount and ignores its sign field; Decimal
// reads the sign too.
func ExampleValue_Magnitude() {
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{{RecordType: "0200", Part: "1", PartPos: 256, Fields: []catalog.Field{
			{Name: "Amount", Pos: 44, Len: 12, Kind: catalog.Numeric, Decimals: 2},
			{Name: "Sign", Pos: 56, Len: 1, Table: "signs"},
		}}},
		Tables: []catalog.TableData{{Name: "signs", Entries: []catalog.Entry{{Key: "-", Text: "negative"}, {Key: "+", Text: "positive"}}}},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	line := put("0200", map[int]string{256: "1", 44: "000000123450", 56: "-"})
	for rec, err := range gdv.NewReader(strings.NewReader(line), gdv.WithCatalog(orZero(c))).Records() {
		if err != nil {
			fmt.Println(err)
			return
		}
		amount, _ := rec.Field("Amount")
		magnitude, _ := amount.Magnitude()
		signed, _ := amount.Decimal()
		fmt.Println(magnitude, signed)
	}
	// Output: 1234.50 -1234.50
}

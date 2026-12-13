// SPDX-License-Identifier: MIT

package gdv

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/schroeer-haren/gdv/catalog"
)

// maxDecimalDigits is the number of significant digits Decimal holds: every
// number of that many digits fits into an int64.
const maxDecimalDigits = 18

// Decimal is an exact number: Unscaled divided by ten to the power of Scale.
// Amounts are never floating point.
type Decimal struct {
	unscaled int64
	scale    int
}

// Unscaled returns the number without its decimal point: 1234.50 gives 123450.
func (d Decimal) Unscaled() int64 { return d.unscaled }

// Scale returns the number of decimal places; it is negative only for a number
// made by NewDecimal with a negative scale.
func (d Decimal) Scale() int { return d.scale }

// String returns the number with all its decimal places: "1234.50".
func (d Decimal) String() string {
	sign := ""
	digits := strconv.FormatInt(d.unscaled, 10)
	if d.unscaled < 0 {
		sign, digits = "-", digits[1:]
	}
	switch {
	case d.scale == 0:
		return sign + digits
	case d.scale < 0 && d.unscaled == 0:
		return "0"
	case d.scale < 0:
		return sign + digits + strings.Repeat("0", -d.scale)
	}
	digits = strings.Repeat("0", max(0, d.scale+1-len(digits))) + digits
	cut := len(digits) - d.scale
	return sign + digits[:cut] + "." + digits[cut:]
}

// Magnitude reads the digits of a numeric field as an unsigned number and ignores
// the sign field that may follow it: an amount of minus 12.50 reads as 12.50. Use
// Decimal for the amount itself; Magnitude is for what is only a count or a size,
// for an amount the description calls always negative (Decimal refuses it) and for
// the check whether the digits are a number at all. Blanks in front of the digits
// are padding and ignored (insurers pad with blanks). Trailing blanks are an
// error: a left-aligned number has an unclear scale, and a silent shift is worse
// than an error. Blanks only, other characters, blanks between digits and fields
// of another kind give ErrValue; more than 18 significant digits give
// ErrTooLarge. A field whose description does not state the decimal places gives
// ErrDecimalsUnstated (read Raw, ask the insurer for the scale and use NewDecimal). A field of zeros is the number 0: ask IsEmpty first if "no value"
// matters.
func (v Value) Magnitude() (Decimal, error) {
	digits := bytes.TrimLeft(v.bytes(), " ")
	if v.field.DecimalsUnstated {
		return Decimal{}, v.fail(ErrDecimalsUnstated)
	}
	if v.field.Kind != catalog.Numeric || !allDigits(digits) {
		return Decimal{}, v.fail(ErrValue)
	}
	significant := bytes.TrimLeft(digits, "0")
	if len(significant) > maxDecimalDigits {
		return Decimal{}, v.fail(ErrTooLarge)
	}
	n := int64(0)
	for _, c := range significant {
		n = n*10 + int64(c-'0')
	}
	return Decimal{unscaled: n, scale: v.field.Decimals}, nil
}

func allDigits(b []byte) bool {
	for _, c := range b {
		if c < '0' || c > '9' {
			return false
		}
	}
	return len(b) > 0
}

// Decimal reads an amount with its sign: a numeric field together with its sign
// field, the field directly behind it that holds "+" or "-" (see
// catalog.Layout.Sign). "-" gives a negative number, "+" a positive one. A blank
// sign counts only for a zero amount, which is how insurers write it; a blank
// sign with an amount that is not zero, any other byte and a sign byte that is
// not there give ErrValue, because nothing says which meaning was intended. A
// field without a sign field reads as Magnitude does, except one the description
// calls always negative (catalog.Field.AlwaysNegative, 0220.580 "Rückstand"): it
// has no sign byte, so the result is ErrValue and the caller applies the
// description's rule to the Magnitude. Pitfall: the digits alone are Magnitude,
// not Decimal; an amount of minus 12.50 is -12.50 here and 12.50 there. A field whose
// description does not state the decimal places (catalog.Field.DecimalsUnstated) gives
// ErrDecimalsUnstated, here as with Magnitude: no scale is ever guessed. An error
// names the amount field.
func (v Value) Decimal() (Decimal, error) {
	d, err := v.Magnitude()
	if err != nil {
		return Decimal{}, err
	}
	if v.field.AlwaysNegative {
		// "Immer negativ" and no sign byte: the file never says it, and a positive
		// number would be wrong, so the caller decides (Magnitude is the number without sign).
		return Decimal{}, v.fail(ErrValue)
	}
	sign, ok := v.rec.layout.Sign(v.field)
	if !ok {
		return d, nil
	}
	switch b := v.rec.span(sign.Pos-1, sign.End())[0]; {
	case b == '+':
		return d, nil
	case b == '-':
		d.unscaled = -d.unscaled
		return d, nil
	case b == ' ' && d.unscaled == 0:
		return d, nil
	}
	return Decimal{}, v.fail(ErrValue)
}

// NewDecimal returns the number unscaled divided by ten to the power of scale:
// NewDecimal(123450, 2) is 1234.50. A negative scale multiplies: NewDecimal(5, -1)
// is 50 and has Scale -1, exactly, whatever int64 can hold in Unscaled. Pitfall:
// String of a number with a huge scale, positive or negative, writes all its zeros:
// NewDecimal(1, 1<<40).String() needs a terabyte. The amounts the library reads
// have at most 18 digits and a scale the catalog gives; only a number built by
// the caller can have more.
func NewDecimal(unscaled int64, scale int) Decimal {
	return Decimal{unscaled: unscaled, scale: scale}
}

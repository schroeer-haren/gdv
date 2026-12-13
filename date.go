// SPDX-License-Identifier: MIT

package gdv

import (
	"bytes"
	"fmt"

	"github.com/schroeer-haren/gdv/catalog"
)

const (
	dayDigits    = 2
	monthDigits  = 2
	maxMonth     = 12
	maxYear      = 9999 // four digits
	leapYearBase = 4
)

// Date is a date as the GDV writes it. Day and month may be 0 for "unknown", and
// the year may be 0, for example in a main due date: nothing is invented.
type Date struct {
	Year, Month, Day int
}

// String returns the date as "2024-01-31", with 0 for unknown parts.
func (d Date) String() string { return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day) }

// Date reads a date field written as DDMMYYYY. Day, month and year are each
// either digits or, if unknown, zeros or blanks (insurers pad with blanks): a field
// of zeros or blanks gives the zero Date, "0101    " the 1st of January of an
// unknown year. Any calendar year is valid; limiting it is the caller's policy.
// Other characters, half-filled parts, a month above 12, a day the month does not
// have (29 February of a year that is no leap year) and fields of another kind
// give ErrValue. Ask IsEmpty first if "no value" matters.
func (v Value) Date() (Date, error) {
	raw := v.bytes()
	if v.field.Kind != catalog.Date { // New guarantees the 8 bytes of a date field
		return Date{}, v.fail(ErrValue)
	}
	day, okDay := datePart(raw[:dayDigits])
	month, okMonth := datePart(raw[dayDigits : dayDigits+monthDigits])
	year, okYear := datePart(raw[dayDigits+monthDigits:])
	d := Date{Year: year, Month: month, Day: day}
	if !okDay || !okMonth || !okYear || !d.valid() {
		return Date{}, v.fail(ErrValue)
	}
	return d, nil
}

// valid reports whether the date can be written in a date field and read back:
// each part has its digits, the month is at most 12 and the day is one the month
// has. Value.Date and RecordBuilder.SetDate share this one rule.
func (d Date) valid() bool {
	return d.Year >= 0 && d.Year <= maxYear && d.Month >= 0 && d.Month <= maxMonth && d.Day >= 0 && d.Day <= daysIn(d.Month, d.Year)
}

// datePart reads digits, or 0 for a part that is all blanks.
func datePart(b []byte) (int, bool) {
	if len(bytes.Trim(b, " ")) == 0 {
		return 0, true
	}
	if !allDigits(b) {
		return 0, false
	}
	n := 0
	for _, c := range b {
		n = n*10 + int(c-'0')
	}
	return n, true
}

// daysIn returns the most days a month can have in the year. Month 0 (unknown)
// allows 31 days, year 0 (unknown) allows 29 days in February (it is a leap year
// by the rule of the calendar).
func daysIn(month, year int) int {
	switch month {
	case 2:
		if isLeap(year) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	default:
		return 31
	}
}

func isLeap(year int) bool {
	return year%leapYearBase == 0 && (year%100 != 0 || year%400 == 0)
}

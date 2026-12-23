// SPDX-License-Identifier: MIT

package check

import (
	"bytes"
	"errors"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// fields returns the findings of the fields of a record that has a layout. A record without layout has no
// fields to read; bytes behind the end of a short record are no blanks the writer put there, so a field that
// reaches over the end is not read (the record reports RecordTooShort).
func fields(r *gdv.Record) []Finding {
	l := r.Layout()
	if l == nil {
		return nil
	}
	size := len(r.Raw())
	ch := r.Choice()
	guessed := ch.VersionGuessed || ch.NoNumber || ch.Origin == catalog.OriginFallback || ch.WeakMismatch
	var out []Finding
	signs := map[int]bool{} // the sign fields found so far: they follow their amount
	for f := range l.Fields() {
		if f.Kind == catalog.Numeric {
			if sign, ok := l.Sign(f); ok {
				signs[sign.Pos] = true
			}
		}
		if f.Filler || f.End() > size {
			continue
		}
		v, err := r.FieldAt(f.Pos)
		if err != nil {
			continue
		}
		for _, rule := range fieldRules(l, f, v, signs[f.Pos]) {
			sev := severities[rule]
			if guessed {
				sev = min(sev, Warning)
			}
			out = append(out, Finding{Rule: rule, Severity: sev, Line: r.Line(), RecordType: l.RecordType(), Part: l.Part(), Field: f, Guessed: guessed})
		}
	}
	return out
}

// fieldRules returns the rules a field breaks: at most one about its form, and a sign or a key that is wrong.
// A sign field is checked by the amount it belongs to, and not again as a key.
func fieldRules(l *catalog.Layout, f catalog.Field, v gdv.Value, isSign bool) []Rule {
	var out []Rule
	switch f.Kind {
	case catalog.Numeric:
		if rule := numberRule(v); rule != "" {
			out = append(out, rule)
		}
		if signInvalid(l, f, v) {
			out = append(out, SignInvalid)
		}
	case catalog.Date:
		if rule := dateRule(v); rule != "" {
			out = append(out, rule)
		}
	case catalog.Alphanumeric:
	}
	if f.Table != "" && !isSign && !v.IsEmpty() {
		if rule := keyRule(l, f, v); rule != "" {
			out = append(out, rule)
		}
	}
	return out
}

// keyRule classifies the content of a field with a value table. A key that the table does not list is KeyUnknown,
// or KeyZero when it holds only zeros, which insurers write for "not stated"; a zero that the table lists is a key
// like any other. The description writes some fields as a series of keys of one width ("10 x 1 Stelle", "15 x 2
// Stellen"): when the keys of the table all have one width and the field is a whole number of them, each key is
// checked, and a blank one is none; the field is KeyZero only if every unlisted key is zeros. A field that no key can
// fill, because every key is longer, is not checked: the table is not a table of its values. Anything else is one key.
func keyRule(l *catalog.Layout, f catalog.Field, v gdv.Value) Rule {
	shortest, longest := l.KeyLengths(f)
	switch {
	case longest > f.Len:
		return ""
	case longest > 0 && shortest == longest && f.Kind == catalog.Alphanumeric && f.Len > longest && f.Len%longest == 0:
		var rule Rule
		raw := v.Raw()
		for i := 0; i < len(raw); i += longest {
			key := raw[i : i+longest]
			if len(bytes.Trim(key, " ")) == 0 || l.HasKey(f, string(key)) {
				continue
			}
			if !onlyZeros(key) {
				return KeyUnknown
			}
			rule = KeyZero
		}
		return rule
	}
	switch {
	case v.KeyListed():
		return ""
	case onlyZeros(v.Raw()):
		return KeyZero
	}
	return KeyUnknown
}

// onlyZeros reports whether b, apart from blanks around it, holds zeros and nothing else.
func onlyZeros(b []byte) bool {
	digits := bytes.Trim(b, " ")
	return len(digits) > 0 && len(bytes.Trim(digits, "0")) == 0
}

// numberRule classifies the form of a number. A number of more than 18 digits is valid (the motor sums have 27
// and 42), only too large for Magnitude.
func numberRule(v gdv.Value) Rule {
	raw := v.Raw()
	digits := bytes.TrimLeft(raw, " ")
	_, err := v.Magnitude()
	if errors.Is(err, gdv.ErrDecimalsUnstated) {
		// the scale is unknown, the form of the digits is still checked
		err = nil
		if len(bytes.Trim(digits, "0123456789")) > 0 {
			err = gdv.ErrValue
		}
	}
	switch {
	case len(digits) == 0:
		return NumberBlank
	case errors.Is(err, gdv.ErrTooLarge):
		return ""
	case err != nil && isLeftAligned(digits):
		return NumberLeftAligned
	case err != nil:
		return NumberInvalid
	case len(digits) < len(raw):
		return NumberBlankPadded
	}
	return ""
}

// isLeftAligned reports whether b, which Magnitude refused and which does not start with a blank, is digits
// followed by blanks: only blanks behind can be what it refused (b is not blank only, so digits is not empty).
func isLeftAligned(b []byte) bool {
	digits := bytes.TrimRight(b, " ")
	return bytes.IndexFunc(digits, func(r rune) bool { return r < '0' || r > '9' }) < 0
}

func dateRule(v gdv.Value) Rule {
	raw := v.Raw()
	switch _, err := v.Date(); {
	case len(bytes.Trim(raw, " ")) == 0:
		return DateBlank
	case err != nil:
		return DateInvalid
	case bytes.Contains(raw, []byte(" ")):
		return DateBlankPadded
	}
	return ""
}

// signInvalid reports whether the amount reads as a number but its sign does not: the sign byte is not "+" or
// "-", nor blank behind a zero. An amount that is always negative has no sign byte, and the description's
// remark says so: Decimal refuses it by design, so it is skipped.
func signInvalid(l *catalog.Layout, f catalog.Field, v gdv.Value) bool {
	if f.AlwaysNegative {
		return false
	}
	if _, ok := l.Sign(f); !ok {
		return false
	}
	if _, err := v.Magnitude(); err != nil {
		return false
	}
	_, err := v.Decimal()
	return errors.Is(err, gdv.ErrValue)
}

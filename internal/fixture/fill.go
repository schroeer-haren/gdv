// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// Common is what every record of one contract shares: the bytes of the common start.
type Common struct {
	Insurer  string
	Line     string
	Policy   string
	Sequence int
}

// Set is one field Fill has set, with the value as the caller reads it back: Text for an
// alphanumeric field, Number (signed) for a numeric one, Date for a date.
type Set struct {
	Field  catalog.Field
	Text   string
	Number gdv.Decimal
	Date   gdv.Date
}

// Filler fills builders with invented values chosen by kind, length, decimals and table, never by
// field name. It is not safe for concurrent use.
type Filler struct {
	// Share is the percentage of the fields outside the class table and the common start that
	// are filled.
	Share int
	// Negative lets amounts that have a sign field be negative now and then.
	Negative bool
	// Plan, if set, decides how the fields outside the common start are filled (Treatment, text
	// length, sign); a field it says nothing about follows Share.
	Plan Planner

	cat  *catalog.Catalog
	keys map[string][]string // the keys of a table, sorted
}

// NewFiller returns a Filler that fills share percent of the other fields.
func NewFiller(c *catalog.Catalog, share int) *Filler {
	return &Filler{Share: share, cat: c, keys: map[string][]string{}}
}

// Fill sets the fields of the builder from the stream. It leaves alone what would make the record
// leave its layout (record type, line of business, part number, discriminators), the fillers,
// the bundle flag, fields that have a value already and fields that overlap one it has set (a sign field sits behind its amount,
// which writes it). A refusal of the builder is an error: the values are chosen to fit.
func (f *Filler) Fill(s *Stream, b *gdv.RecordBuilder, c Common) ([]Set, error) {
	l := b.Layout()
	if l == nil {
		return nil, gdv.ErrNoLayout
	}
	taken := reserved(l)
	start := b.Bytes()
	var sets []Set
	for _, fl := range slices.SortedFunc(l.Fields(), func(a, z catalog.Field) int { return a.Pos - z.Pos }) {
		if fl.Filler || taken.overlaps(fl.Pos, fl.Len) {
			continue
		}
		if strings.TrimSpace(string(start[fl.Pos-1:fl.Pos-1+fl.Len])) != "" { // already set
			taken.take(fl.Pos, fl.Len)
			continue
		}
		cl, classed := classOf(l, fl)
		plan := f.planFor(s, l, fl)
		switch {
		case plan.Treatment == TreatBlank:
			continue
		case plan.Treatment == 0 && !classed && !f.isCommon(fl) && s.Intn(100) >= f.Share:
			continue
		}
		set, ok, err := f.set(s, b, fl, cl, c, plan)
		if err != nil {
			return sets, err
		}
		if !ok {
			continue
		}
		taken.take(fl.Pos, fl.Len)
		if sign, ok := l.Sign(fl); ok {
			taken.take(sign.Pos, sign.Len)
		}
		sets = append(sets, set)
	}
	return sets, nil
}

// mask marks bytes of a record (1-based) that are no longer free.
type mask [catalog.RecordLen + 1]bool

func (m *mask) take(first, n int) {
	for i := first; i < first+n && i <= catalog.RecordLen; i++ {
		m[i] = true
	}
}

func (m *mask) overlaps(first, n int) bool {
	for i := first; i < first+n && i <= catalog.RecordLen; i++ {
		if m[i] {
			return true
		}
	}
	return false
}

// reserved marks what a record may not change without leaving its layout, and the bundle flag.
func reserved(l *catalog.Layout) *mask {
	var m mask
	m.take(wire.RecordTypePos, wire.RecordTypeLen)
	if l.LineOfBusiness() != "" {
		m.take(wire.LineOfBusinessPos, lenLine)
	}
	if l.PartPos() != catalog.NoPartNumber {
		m.take(l.PartPos(), len(l.Part()))
	}
	for _, d := range l.Discriminators() {
		m.take(d.Pos, len(d.Values[0]))
	}
	m.take(posBundle, 1)
	return &m
}

// Fixed says whether a field is left to the record and not to the plan: the record type, line of
// business and part number, the discriminators, the bundle flag and the common start. A statistic
// of such a field is of no use to the generator.
func Fixed(l *catalog.Layout, fl catalog.Field) bool {
	return reserved(l).overlaps(fl.Pos, fl.Len) || isCommon(fl)
}

// isCommon says whether a field is one of the common start: the same position and size in every
// record that has it.
func (f *Filler) isCommon(fl catalog.Field) bool { return isCommon(fl) }

func isCommon(fl catalog.Field) bool {
	switch fl.Pos {
	case posInsurer:
		return fl.Len == lenInsurer
	case posLine:
		return fl.Len == lenLine
	case posPolicy:
		return fl.Len == lenPolicy
	case posSequence:
		return fl.Len == lenSequence
	}
	return false
}

// planFor asks the Plan about a field; the common start is never planned: it is what ties the
// records of a contract together.
func (f *Filler) planFor(s *Stream, l *catalog.Layout, fl catalog.Field) FieldPlan {
	if f.Plan == nil || f.isCommon(fl) {
		return FieldPlan{}
	}
	return f.Plan(l, fl, s)
}

// set sets one field; ok is false if there was nothing to set (a numeric table without digit keys).
func (f *Filler) set(s *Stream, b *gdv.RecordBuilder, fl catalog.Field, cl class, c Common, plan FieldPlan) (set Set, ok bool, err error) {
	set = Set{Field: fl}
	switch plan.Treatment {
	case TreatZeros, TreatInvalid:
		return set, true, b.SetRaw(fl, rawOf(fl, plan.Treatment))
	case TreatBlank, TreatValid, TreatPadded, TreatLeftAligned:
	}
	switch fl.Kind {
	case catalog.Numeric:
		n, found := f.number(s, b.Layout(), fl, c)
		if !found {
			return set, false, nil
		}
		set.Number = n
		if err := b.SetDecimal(fl, n); err != nil {
			return set, true, err
		}
		if raw, changed := alignedOf(b.Bytes()[fl.Pos-1:fl.Pos-1+fl.Len], plan.Treatment); changed {
			return set, true, b.SetRaw(fl, raw)
		}
		return set, true, nil
	case catalog.Date:
		set.Date = chooseDate(s, cl == classBirth)
		return set, true, b.SetDate(fl, set.Date)
	case catalog.Alphanumeric:
	}
	shown := fl
	if plan.Quarter > 0 && fl.Table == "" {
		shown.Len = max(1, fl.Len*plan.Quarter/4)
	}
	set.Text = f.text(s, shown, cl, c)
	return set, true, b.SetText(fl, set.Text)
}

// rawOf is the content of a field the typed setters do not write: zeros, or bytes that read as
// nothing (a control character in a text, letters in a number or date).
func rawOf(fl catalog.Field, t Treatment) []byte {
	if t == TreatZeros {
		return bytes.Repeat([]byte{'0'}, fl.Len)
	}
	if fl.Kind == catalog.Alphanumeric {
		return append([]byte{0x01}, bytes.Repeat([]byte{' '}, fl.Len-1)...)
	}
	return bytes.Repeat([]byte{'X'}, fl.Len)
}

// alignedOf rewrites the digits of a number the builder wrote: padded gives blanks for the leading
// zeros (at least one blank), left-aligned moves the digits to the left. changed is false for
// every other treatment and for a field of one byte, which has no room for a blank.
func alignedOf(digits []byte, t Treatment) (raw []byte, changed bool) {
	if (t != TreatPadded && t != TreatLeftAligned) || len(digits) < 2 {
		return nil, false
	}
	lead := 0
	for lead < len(digits)-1 && digits[lead] == '0' {
		lead++
	}
	if lead == 0 { // no zero to give up: the first digit goes (padded), the last one (left-aligned)
		lead = 1
		if t == TreatLeftAligned {
			return append(bytes.Clone(digits[:len(digits)-1]), ' '), true
		}
	}
	blanks := bytes.Repeat([]byte{' '}, lead)
	if t == TreatPadded {
		return append(blanks, digits[lead:]...), true
	}
	return append(bytes.Clone(digits[lead:]), blanks...), true
}

// number chooses an amount: a count of a few digits, or a magnitude spread evenly over the number of
// digits (log-uniform) for longer fields. The common start decides line and sequence.
func (f *Filler) number(s *Stream, l *catalog.Layout, fl catalog.Field, c Common) (gdv.Decimal, bool) {
	switch {
	case fl.Pos == posLine && fl.Len == lenLine:
		n, err := strconv.Atoi(c.Line)
		return gdv.NewDecimal(int64(n), 0), err == nil
	case fl.Pos == posSequence && fl.Len == lenSequence:
		return gdv.NewDecimal(int64(c.Sequence), 0), true
	case fl.Table != "":
		keys := f.tableKeys(fl, true)
		if len(keys) == 0 {
			return gdv.Decimal{}, false
		}
		n, _ := strconv.ParseInt(Pick(s, keys), 10, 64)
		return gdv.NewDecimal(n, 0), true
	}
	digits := min(fl.Len, 12)
	if fl.Len > 3 {
		digits = s.Range(1, digits)
	}
	low := int64(1)
	for range digits - 1 {
		low *= 10
	}
	n := low + int64(s.Intn(int(low*9)))
	if fl.Len <= 3 {
		n = int64(s.Intn(int(low * 10)))
	}
	if f.negative(s, l, fl) {
		n = -n
	}
	return gdv.NewDecimal(n, fl.Decimals), true
}

// negative says whether an amount is negative: the Plan decides if it has a say, otherwise the
// description (always negative) or now and then a draw.
func (f *Filler) negative(s *Stream, l *catalog.Layout, fl catalog.Field) bool {
	sign, hasSign := l.Sign(fl)
	switch planned := f.signPlan(s, l, sign, hasSign); {
	case planned != 0:
		return planned == '-'
	case fl.AlwaysNegative:
		return true
	}
	return f.Negative && hasSign && s.Intn(4) == 0
}

// signPlan returns the sign the Plan wants for the amount of a sign field, '+' or '-', or 0.
func (f *Filler) signPlan(s *Stream, l *catalog.Layout, sign catalog.Field, hasSign bool) byte {
	if f.Plan == nil || !hasSign {
		return 0
	}
	if p := f.Plan(l, sign, s); p.Sign == '+' || p.Sign == '-' {
		return p.Sign
	}
	return 0
}

func (f *Filler) text(s *Stream, fl catalog.Field, cl class, c Common) string {
	switch {
	case fl.Pos == posInsurer && fl.Len == lenInsurer:
		return c.Insurer
	case fl.Pos == posPolicy && fl.Len == lenPolicy:
		return c.Policy
	}
	if t, ok := classText(s, fl, cl); ok {
		return t
	}
	if fl.Table != "" {
		if keys := f.tableKeys(fl, false); len(keys) > 0 {
			return Pick(s, keys)
		}
	}
	switch {
	case fl.Len == 1:
		return string(rune('A' + s.Intn(26)))
	case fl.Len <= 4:
		return strings.ToUpper(Text(s, fl.Len))
	}
	return Text(s, fl.Len)
}

// classText makes the text of a field of the class table.
func classText(s *Stream, fl catalog.Field, cl class) (string, bool) {
	switch cl {
	case classPerson:
		return PersonName(s, fl.Len), true
	case classStreet:
		return Street(s, fl.Len), true
	case classPlace:
		return Place(s, fl.Len), true
	case classPostal:
		return PostalCode(s), true
	case classBankCode:
		return strings.Repeat("0", fl.Len), true
	case classIBAN:
		return IBAN(s), true
	case classBirth: // a date, never a text field
	}
	return "", false
}

// tableKeys returns the keys of the field's table that fit it, sorted: with digits only for a
// numeric field, without blanks at the ends for a text field.
func (f *Filler) tableKeys(fl catalog.Field, numeric bool) []string {
	all, ok := f.keys[fl.Table]
	if !ok {
		for k := range f.cat.Table(fl.Table) {
			all = append(all, k)
		}
		slices.Sort(all)
		all = slices.Compact(all)
		f.keys[fl.Table] = all
	}
	var out []string
	for _, k := range all {
		switch {
		case utf8.RuneCountInString(k) > fl.Len || k == "" || k != strings.TrimSpace(k):
		case numeric && strings.Trim(k, "0123456789") != "":
		default:
			out = append(out, k)
		}
	}
	return out
}

// chooseDate chooses a date of a window around the fixed reference year 2024, or of the years of
// a person's birth; the day is at most 28 so it always exists, and now and then the day or the
// month is unknown (0), as in real files.
func chooseDate(s *Stream, birth bool) gdv.Date {
	year := s.Range(2016, 2026)
	if birth {
		year = s.Range(1940, 2005)
	}
	d := gdv.Date{Year: year, Month: s.Range(1, 12), Day: s.Range(1, 28)}
	switch s.Intn(12) {
	case 0:
		d.Day = 0
	case 1:
		d.Month, d.Day = 0, 0
	}
	return d
}

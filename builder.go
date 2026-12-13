// SPDX-License-Identifier: MIT

package gdv

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/schroeer-haren/gdv/internal/boundary"
	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv/catalog"
)

// RecordBuilder makes one new record of 256 bytes from a layout, the counterpart
// of what a Reader reads. It starts with blanks, the record type, the line of
// business, the part number and the first value of every discriminator of the
// layout; the setters write the other fields, each checked against the kind and
// length of its field. The zero value has no layout: every setter returns
// ErrNoLayout. A RecordBuilder belongs to one goroutine.
//
// A RecordBuilder holds what the caller sets, which may be personal data: it
// never prints, logs or serializes its bytes (as Record), and its errors name
// the layout and the field, never a value. It is not a Record: a Record stays
// what a reader produced; read the bytes of a builder back with a Reader.
//
// Pitfalls: the builder does not check value tables (they are those of the newest
// release, real files use other keys; that is the job of a validator), the
// totals of a trailer, or whether the record is valid for the version a header
// names; FileWriter reads every record back against the catalog. Record type,
// line of business and part number cannot be changed by any setter, SetRaw
// included, and a position of a hard discriminator accepts only the values the
// layout lists for it (a life part allows "1" or "3"; the first is the default):
// a record that leaves its layout would be another record. The character set
// (WithEncoding, Latin1 by default) must be the file's: FileWriter refuses
// another one.
type RecordBuilder struct {
	d *builderData // behind a pointer, so that fmt cannot read the bytes by reflection
}

type builderData struct {
	layout   *catalog.Layout
	record   [catalog.RecordLen]byte
	encoding Encoding
	locked   []span                  // record type, line of business and part number
	hard     []catalog.Discriminator // positions that accept only their values
}

// span is a range of bytes of the record, 1-based and inclusive, like a field.
type span struct{ first, last int }

// NewRecordBuilder returns a builder for the layout; a nil layout gives a builder
// that refuses every field, and so does WithCatalog(nil). Of the options only WithEncoding applies: the character
// set of SetText, which a FileWriter must share; WithLineEnding is refused (every field).
func NewRecordBuilder(l *catalog.Layout, opt ...Option) *RecordBuilder {
	o := newOptions(opt)
	if l == nil || o.catSet && o.cat == nil || o.endingSet {
		return &RecordBuilder{}
	}
	d := &builderData{layout: l, encoding: o.encoding}
	d.record = [catalog.RecordLen]byte(bytes.Repeat([]byte{' '}, catalog.RecordLen))
	d.lock(wire.RecordTypePos, l.RecordType())
	if l.LineOfBusiness() != "" {
		d.lock(wire.LineOfBusinessPos, l.LineOfBusiness())
	}
	if l.PartPos() != catalog.NoPartNumber {
		d.lock(l.PartPos(), l.Part())
	}
	for _, disc := range l.Discriminators() {
		copy(d.record[disc.Pos-1:], disc.Values[0]) // a weak one is a repetition: any value is allowed later
		if !disc.Weak {
			d.hard = append(d.hard, disc)
		}
	}
	return &RecordBuilder{d: d}
}

// newOptions applies the options.
func newOptions(opt []Option) readerOptions {
	var o readerOptions
	for _, f := range opt {
		f(&o)
	}
	return o
}

// lock writes the bytes and forbids the setters to change them.
func (d *builderData) lock(pos int, s string) {
	copy(d.record[pos-1:], s)
	d.locked = append(d.locked, span{pos, pos + len(s) - 1})
}

// Layout returns the layout of the builder, nil for the zero value.
func (b *RecordBuilder) Layout() *catalog.Layout {
	if b == nil || b.d == nil {
		return nil
	}
	return b.d.layout
}

// Bytes returns a copy of the 256 bytes of the record, nil for the zero value.
func (b *RecordBuilder) Bytes() []byte {
	if b == nil || b.d == nil {
		return nil
	}
	return bytes.Clone(b.d.record[:])
}

// target checks that the field belongs to the layout of the builder.
func (b *RecordBuilder) target(f catalog.Field) error {
	if b == nil || b.d == nil {
		return &FieldError{Err: ErrNoLayout}
	}
	if own, ok := b.d.layout.FieldAt(f.Pos); !ok || own != f {
		return b.d.fail(f, ErrNoField)
	}
	return nil
}

// edit is bytes for a field: p, padded to the length of the field with pad, in
// front of p if right is set.
type edit struct {
	f     catalog.Field
	p     []byte
	pad   byte
	right bool
}

// apply writes the edits into a copy of the record and keeps it only if the
// locked bytes are unchanged and every hard discriminator holds one of its values:
// otherwise the record stays as it was and the error is ErrValue for the field.
func (d *builderData) apply(f catalog.Field, edits ...edit) error {
	trial := d.record
	for _, e := range edits {
		field := trial[e.f.Pos-1 : e.f.Pos-1+e.f.Len]
		fill := bytes.Repeat([]byte{e.pad}, e.f.Len-len(e.p))
		if e.right {
			copy(field, fill)
			copy(field[len(fill):], e.p)
		} else {
			copy(field, e.p)
			copy(field[len(e.p):], fill)
		}
	}
	if !d.admits(&trial) {
		return d.fail(f, ErrValue)
	}
	d.record = trial
	return nil
}

// admits reports whether the record keeps what the layout fixes.
func (d *builderData) admits(rec *[catalog.RecordLen]byte) bool {
	for _, s := range d.locked {
		if !bytes.Equal(rec[s.first-1:s.last], d.record[s.first-1:s.last]) {
			return false
		}
	}
	for _, disc := range d.hard {
		if !slices.Contains(disc.Values, string(rec[disc.Pos-1:disc.Pos-1+len(disc.Values[0])])) {
			return false
		}
	}
	return true
}

// fail returns an error that names the layout and the field, never a value.
func (d *builderData) fail(f catalog.Field, err error) error {
	return &FieldError{Err: err, RecordType: d.layout.RecordType(), Part: d.layout.Part(), Field: fieldLabel(f)}
}

// failRecord returns an error that names the layout of the record, never a value.
func (d *builderData) failRecord(err error) error {
	return &FieldError{Err: err, RecordType: d.layout.RecordType(), Part: d.layout.Part()}
}

// SetText sets an alphanumeric field: the text is encoded in the character set of
// the builder, left-aligned and padded with blanks. A text that is longer than the
// field is ErrTooLarge and never cut. A character the set cannot hold, a control
// character (C0, DEL, C1), invalid UTF-8 and a field of another kind (numeric or
// date) are ErrValue, and an unknown character set is ErrEncoding (it would write
// wrong bytes); the record stays as it was. Blanks at either end are written as
// given, and Value.Text trims them on reading.
func (b *RecordBuilder) SetText(f catalog.Field, s string) error {
	if err := b.target(f); err != nil {
		return err
	}
	switch {
	case !b.d.encoding.valid():
		return b.d.fail(f, ErrEncoding)
	case f.Kind != catalog.Alphanumeric:
		return b.d.fail(f, ErrValue)
	}
	p, err := b.d.encode(s)
	if err != nil {
		return b.d.fail(f, err)
	}
	if len(p) > f.Len {
		return b.d.fail(f, ErrTooLarge)
	}
	return b.d.apply(f, edit{f: f, p: p, pad: ' '})
}

// encode returns the bytes of the text in the character set of the builder, one
// byte per character. It refuses what the reader would not give back as the same
// text: control characters, characters the set does not hold, invalid UTF-8.
func (d *builderData) encode(s string) ([]byte, error) {
	out := make([]byte, 0, len(s))
	for _, r := range s { // invalid UTF-8 reads as U+FFFD, which isSuspect refuses
		c, ok := d.byteOf(r)
		if !ok || isSuspect(r) {
			return nil, ErrValue
		}
		out = append(out, c)
	}
	return out, nil
}

// byteOf returns the byte of the rune in the character set, if it holds it.
func (d *builderData) byteOf(r rune) (byte, bool) {
	if cm := d.encoding.charmap(); cm != nil {
		return cm.EncodeRune(r)
	}
	return byte(r), r <= 0xFF
}

// SetDecimal sets a numeric field: the digits right-aligned with zeros, a number
// with fewer decimal places than the field scaled up exactly. More places than the
// field (never rounded) or more digits than its length are ErrTooLarge; a field of
// another kind is ErrValue.
//
// The sign is the sign field behind the amount (catalog.Layout.Sign), the one rule
// of Value.Decimal: "-" for a negative number, "+" for zero and positive
// numbers, as the FAQ names "+" as the default filling. A negative number for an
// amount without a sign field is ErrValue: the file could not say it. An amount
// the description calls always negative (catalog.Field.AlwaysNegative) has no sign
// byte and its digits are the magnitude: a negative number or zero is written as
// the magnitude, a positive number is ErrValue, because the file would then read as
// the opposite. The record stays as it was after an error.
func (b *RecordBuilder) SetDecimal(f catalog.Field, n Decimal) error {
	if err := b.target(f); err != nil {
		return err
	}
	d := b.d
	if f.Kind != catalog.Numeric {
		return d.fail(f, ErrValue)
	}
	// a negative scale needs zeros: more than the field holds is refused before they are made
	if n.scale > f.Decimals || (n.unscaled != 0 && n.scale < -f.Len) {
		return d.fail(f, ErrTooLarge)
	}
	digits := n.digits(f.Decimals)
	if len(digits) > f.Len {
		return d.fail(f, ErrTooLarge)
	}
	edits := []edit{{f: f, p: digits, pad: '0', right: true}}
	sign, hasSign := d.layout.Sign(f)
	switch {
	case f.AlwaysNegative && n.unscaled > 0:
		return d.fail(f, ErrValue)
	case n.unscaled < 0 && !f.AlwaysNegative && !hasSign:
		return d.fail(f, ErrValue)
	case hasSign:
		mark := byte('+')
		if n.unscaled < 0 {
			mark = '-'
		}
		edits = append(edits, edit{f: sign, p: []byte{mark}, pad: ' '})
	}
	return d.apply(f, edits...)
}

// digits returns the digits of the magnitude scaled up to the given number of
// decimal places, without leading zeros; none for zero.
func (n Decimal) digits(decimals int) []byte {
	if n.unscaled == 0 {
		return nil
	}
	magnitude := uint64(n.unscaled)
	if n.unscaled < 0 {
		magnitude = -magnitude // two's complement: right for the smallest int64 too
	}
	return append(strconv.AppendUint(nil, magnitude, 10), bytes.Repeat([]byte{'0'}, decimals-n.scale)...)
}

// SetDate sets a date field, written DDMMYYYY. Unknown parts are zeros, so the
// zero Date gives a field of zeros. A month above 12, a day the month does not have
// (also 29 February of a year that is no leap year; year 0 is unknown and allows
// it), a part that does not fit its digits and a field of another kind are
// ErrValue: the rule is the one of Value.Date.
func (b *RecordBuilder) SetDate(f catalog.Field, d Date) error {
	if err := b.target(f); err != nil {
		return err
	}
	if f.Kind != catalog.Date || !d.valid() {
		return b.d.fail(f, ErrValue)
	}
	return b.d.apply(f, edit{f: f, p: fmt.Appendf(nil, "%02d%02d%04d", d.Day, d.Month, d.Year), pad: '0', right: true})
}

// SetRaw sets the bytes of a field as they are: exactly as many as the field has
// (otherwise ErrValue), with no check of kind, characters or calendar. It exists
// for values that real files carry and the typed setters refuse: numbers padded
// with blanks or left-aligned, dates with blank parts, invalid dates and numbers.
// Pitfall: a record made with it can be one that no reader accepts as valid, and
// FileWriter may refuse it (a changed weak discriminator). Record type, line of
// business and part number stay out of reach, and so do the values a hard
// discriminator does not list. The bytes are copied.
func (b *RecordBuilder) SetRaw(f catalog.Field, p []byte) error {
	if err := b.target(f); err != nil {
		return err
	}
	if len(p) != f.Len {
		return b.d.fail(f, ErrValue)
	}
	return b.d.apply(f, edit{f: f, p: p, pad: ' '})
}

// NewHeader returns the header records 0001 of a release, one builder per part in
// part order: the record type, the part number and every version slot of the
// header version of the release filled with the versions of the release. The parts
// are those of the layouts of 0001 in that version, so a part without a slot is
// still there. A slot whose record type the release does not have stays blank. The
// other fields (insurer, dates) are the caller's. An empty release is the newest.
// WithEncoding is passed to the builders; an unknown character set is ErrEncoding.
// A catalog that cannot make the header is ErrUnknownRelease.
func NewHeader(release string, opt ...Option) ([]*RecordBuilder, error) {
	o := newOptions(opt)
	if o.endingSet {
		return nil, ErrInvalidOption
	}
	if !o.encoding.valid() {
		return nil, ErrEncoding
	}
	c, err := o.catalog()
	if err != nil {
		return nil, err
	}
	rel, ok := c.Release(release)
	if !ok {
		return nil, ErrUnknownRelease
	}
	versions := map[[2]string]string{}
	for _, v := range rel.Versions {
		versions[[2]string{v.RecordType, v.Line}] = v.Version
	}
	version := versions[[2]string{boundary.HeaderRecordType, ""}]
	layouts := headerLayouts(c, version)
	if version == "" || len(layouts) == 0 {
		return nil, ErrUnknownRelease
	}
	builders := map[string]*RecordBuilder{}
	for part, l := range layouts {
		builders[part] = NewRecordBuilder(l, opt...)
	}
	for _, s := range c.HeaderSlots(version) {
		b, ok := builders[s.Part]
		if !ok {
			return nil, ErrUnknownRelease // a slot in a part the catalog has no layout for
		}
		if err := setSlot(b, s, versions[[2]string{s.RecordType, s.Line}]); err != nil {
			return nil, err
		}
	}
	var out []*RecordBuilder
	for _, part := range slices.Sorted(maps.Keys(builders)) {
		out = append(out, builders[part])
	}
	return out, nil
}

// headerLayouts returns the layouts of the header record of a header version by part.
func headerLayouts(c *catalog.Catalog, version string) map[string]*catalog.Layout {
	out := map[string]*catalog.Layout{}
	for l := range c.Layouts() {
		if l.RecordType() == boundary.HeaderRecordType && l.Version() == version {
			out[l.Part()] = l
		}
	}
	return out
}

// setSlot writes the version into the slot; a blank version leaves the slot blank.
func setSlot(b *RecordBuilder, s catalog.HeaderSlotData, version string) error {
	f, ok := b.Layout().FieldAt(s.Pos)
	if !ok || f.Len != wire.VersionSlotLen {
		return ErrUnknownRelease // the catalog says a slot sits where its layout has no field of that size
	}
	if version == "" {
		return nil
	}
	if len(version) != wire.VersionSlotLen {
		return b.d.fail(f, ErrTooLarge)
	}
	return b.SetRaw(f, []byte(version))
}

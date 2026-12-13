// SPDX-License-Identifier: MIT

package gdv_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"sync"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// The positions of the invented layout of these tests.
const (
	bldPosType   = 1
	bldPosLine   = 11
	bldPosPolicy = 14
	bldPosKind   = 20 // hard discriminator, values "1" and "3"
	bldPosName   = 21
	bldPosAmount = 31
	bldPosSign   = 39
	bldPosPlain  = 40
	bldPosStart  = 45
	bldPosDebt   = 53
	bldPosCopy   = 250 // weak discriminator: a copy of the part number
	bldPosPart   = 256
)

var bldSigns = catalog.TableData{Name: "signs", Entries: []catalog.Entry{{Key: "-", Text: "negative"}, {Key: "+", Text: "positive"}}}

// bldData is an invented layout of line 050 with every kind of field.
func bldData() catalog.Data {
	return catalog.Data{
		Layouts: []catalog.LayoutData{{
			RecordType: "0200", LineOfBusiness: "050", Part: "1", PartPos: bldPosPart,
			Discriminators: []catalog.Discriminator{
				{Pos: bldPosKind, Values: []string{"1", "3"}},
				{Pos: bldPosCopy, Values: []string{"1"}, Weak: true},
			},
			Fields: []catalog.Field{
				{Name: "Type", Pos: bldPosType, Len: 4},
				{Name: "Insurer", Pos: 5, Len: 6},
				{Name: "Line", Pos: bldPosLine, Len: 3},
				{Name: "Policy", Pos: bldPosPolicy, Len: 6},
				{Name: "Kind", Pos: bldPosKind, Len: 1},
				{Name: "Name", Pos: bldPosName, Len: 10},
				{Name: "Amount", Pos: bldPosAmount, Len: 8, Kind: catalog.Numeric, Decimals: 2},
				{Name: "Sign", Pos: bldPosSign, Len: 1, Table: "signs"},
				{Name: "Plain", Pos: bldPosPlain, Len: 5, Kind: catalog.Numeric},
				{Name: "Start", Pos: bldPosStart, Len: 8, Kind: catalog.Date},
				{Name: "Debt", Pos: bldPosDebt, Len: 6, Kind: catalog.Numeric, Decimals: 2, AlwaysNegative: true},
				{Name: "Copy", Pos: bldPosCopy, Len: 1},
				{Name: "Part", Pos: bldPosPart, Len: 1},
			},
		}, {
			// a part without a line of business and without a part number
			RecordType: "9999", Part: "1", PartPos: catalog.NoPartNumber,
			Fields: []catalog.Field{{Name: "Count", Pos: 5, Len: 6, Kind: catalog.Numeric}},
		}},
		Tables: []catalog.TableData{bldSigns},
	}
}

// bldCatalog is the catalog of the invented layouts, made once: it is immutable.
var bldCatalog = sync.OnceValues(func() (*catalog.Catalog, error) { return catalog.New(bldData()) })

func bldLayouts(tb testing.TB) (line, trailer *catalog.Layout) {
	tb.Helper()
	c, err := bldCatalog()
	if err != nil {
		tb.Fatal(err)
	}
	for l := range c.Layouts() {
		if l.RecordType() == "0200" {
			line = l
		} else {
			trailer = l
		}
	}
	return line, trailer
}

// bldRead reads the bytes of a builder with a Reader and the catalog of the tests.
func bldRead(t *testing.T, b *gdv.RecordBuilder) *gdv.Record {
	t.Helper()
	c, err := bldCatalog()
	if err != nil {
		t.Fatal(err)
	}
	for r, err := range gdv.NewReader(bytes.NewReader(b.Bytes()), gdv.WithCatalog(orZero(c))).Records() {
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	t.Fatal("no record read")
	return nil
}

func bldField(tb testing.TB, l *catalog.Layout, pos int) catalog.Field {
	tb.Helper()
	f, ok := l.FieldAt(pos)
	if !ok {
		tb.Fatalf("the test layout has no field at %d", pos)
	}
	return f
}

// bldBlank is 256 blanks with the given bytes at the given 1-based positions.
func bldBlank(put map[int]string) []byte {
	b := bytes.Repeat([]byte{' '}, catalog.RecordLen)
	for pos, s := range put {
		copy(b[pos-1:], s)
	}
	return b
}

func TestNewRecordBuilderStartsWithTheFixedBytes(t *testing.T) {
	t.Parallel()
	line, trailer := bldLayouts(t)
	tests := []struct {
		name   string
		layout *catalog.Layout
		want   []byte
	}{
		{
			"record type, line, part number, first value of the hard and the weak discriminator", line,
			bldBlank(map[int]string{bldPosType: "0200", bldPosLine: "050", bldPosKind: "1", bldPosCopy: "1", bldPosPart: "1"}),
		},
		{"no line of business and no part number: only the type", trailer, bldBlank(map[int]string{bldPosType: "9999"})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b := gdv.NewRecordBuilder(tt.layout)
			if got := b.Bytes(); !bytes.Equal(got, tt.want) {
				t.Errorf("Bytes = %q, want %q", got, tt.want)
			}
			if b.Layout() != tt.layout {
				t.Error("Layout is not the layout of the builder")
			}
		})
	}
}

func TestBuilderBytesIsACopy(t *testing.T) {
	t.Parallel()
	line, _ := bldLayouts(t)
	b := gdv.NewRecordBuilder(line)
	first := b.Bytes()
	if len(first) != catalog.RecordLen {
		t.Fatalf("Bytes has %d bytes, want %d", len(first), catalog.RecordLen)
	}
	first[0] = 'X'
	if got := b.Bytes(); got[0] != '0' {
		t.Errorf("changing the result changed the builder: %q", got[:4])
	}
}

func TestBuilderWithoutLayoutRefusesEveryField(t *testing.T) {
	t.Parallel()
	line, _ := bldLayouts(t)
	f := bldField(t, line, bldPosName)
	amount, start := bldField(t, line, bldPosAmount), bldField(t, line, bldPosStart)
	for name, b := range map[string]*gdv.RecordBuilder{"zero value": {}, "nil layout": gdv.NewRecordBuilder(nil), "nil builder": nil} {
		errs := map[string]error{
			"SetText":    b.SetText(f, "x"),
			"SetDecimal": b.SetDecimal(amount, gdv.NewDecimal(1, 2)),
			"SetDate":    b.SetDate(start, gdv.Date{Year: 2024, Month: 1, Day: 1}),
			"SetRaw":     b.SetRaw(f, bytes.Repeat([]byte{'x'}, f.Len)),
		}
		for set, err := range errs {
			if !errors.Is(err, gdv.ErrNoLayout) {
				t.Errorf("%s, %s: error %v, want ErrNoLayout", name, set, err)
			}
		}
		if b.Layout() != nil || b.Bytes() != nil {
			t.Errorf("%s: Layout %v, Bytes %q; want nil and nil", name, b.Layout(), b.Bytes())
		}
	}
}

// bldNew returns a new builder of the line layout and the layout.
func bldNew(t *testing.T, opt ...gdv.Option) (*gdv.RecordBuilder, *catalog.Layout) {
	t.Helper()
	line, _ := bldLayouts(t)
	return gdv.NewRecordBuilder(line, opt...), line
}

// bldAt returns the bytes at the 1-based position.
func bldAt(b *gdv.RecordBuilder, pos, length int) string {
	return string(b.Bytes()[pos-1 : pos-1+length])
}

func TestSetTextIsLeftAlignedAndBlankPadded(t *testing.T) {
	t.Parallel()
	b, line := bldNew(t)
	name := bldField(t, line, bldPosName)
	for _, tt := range []struct{ in, want string }{
		{"Anna", "Anna      "},
		{"0123456789", "0123456789"}, // exactly as long as the field
		{"x", "x         "},          // a shorter value replaces a longer one completely
		{"", "          "},
		{" a b ", " a b      "}, // blanks are the caller's: Text trims them on reading
	} {
		if err := b.SetText(name, tt.in); err != nil {
			t.Fatalf("SetText(%q): %v", tt.in, err)
		}
		if got := bldAt(b, bldPosName, 10); got != tt.want {
			t.Errorf("after SetText(%q): %q, want %q", tt.in, got, tt.want)
		}
	}
	if got := bldAt(b, bldPosAmount, 1); got != " " || bldAt(b, bldPosName-2, 1) != " " {
		t.Error("SetText wrote outside of its field")
	}
}

func TestSetTextEncodesWithTheChosenCharacterSet(t *testing.T) {
	t.Parallel()
	tests := []struct {
		enc  gdv.Encoding
		in   string
		want []byte
	}{
		{gdv.Latin1, "Müßé", []byte{'M', 0xFC, 0xDF, 0xE9}},
		{gdv.Latin1, "ÿ", []byte{0xFF}}, // U+00FF is the last character ISO-8859-1 holds
		{gdv.Latin9, "€Ž", []byte{0xA4, 0xB4}},
		{gdv.CP850, "Müßé", []byte{'M', 0x81, 0xE1, 0x82}},
		{gdv.CP437, "Müßé", []byte{'M', 0x81, 0xE1, 0x82}},
		{gdv.Windows1252, "€Ž", []byte{0x80, 0x8E}},
	}
	for _, tt := range tests {
		t.Run(tt.enc.String(), func(t *testing.T) {
			t.Parallel()
			b, line := bldNew(t, gdv.WithEncoding(tt.enc))
			if err := b.SetText(bldField(t, line, bldPosName), tt.in); err != nil {
				t.Fatal(err)
			}
			if got := b.Bytes()[bldPosName-1 : bldPosName-1+len(tt.want)]; !bytes.Equal(got, tt.want) {
				t.Errorf("%q is % x, want % x", tt.in, got, tt.want)
			}
		})
	}
}

func TestSetTextRefusesWhatTheCharacterSetCannotHoldAndControlCharacters(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		enc  gdv.Encoding
		in   string
	}{
		{"euro sign in Latin1", gdv.Latin1, "€"},
		{"Greek letter in Latin9", gdv.Latin9, "α"},
		{"Latin1 character that Latin9 replaced", gdv.Latin9, "¤"},
		{"euro sign in CP850", gdv.CP850, "€"},
		{"euro sign in CP437", gdv.CP437, "€"},
		{"a character that Windows-1252 does not have", gdv.Windows1252, "α"},
		{"unassigned byte of Windows-1252 as a control character", gdv.Windows1252, "\u0081"},
		{"the first character above ISO-8859-1", gdv.Latin1, "Ā"}, // U+0100
		{"NUL", gdv.Latin1, "a\x00b"},
		{"line feed", gdv.Latin1, "a\nb"},
		{"tab", gdv.Latin1, "a\tb"},
		{"DEL", gdv.Latin1, "a\x7fb"},
		{"C1 control character", gdv.Latin1, "a\u0085b"},
		{"invalid UTF-8", gdv.Latin1, "a\xffb"},
		{"replacement character", gdv.CP850, "�"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b, line := bldNew(t, gdv.WithEncoding(tt.enc))
			before := b.Bytes()
			err := b.SetText(bldField(t, line, bldPosName), tt.in)
			if !errors.Is(err, gdv.ErrValue) {
				t.Errorf("error %v, want ErrValue", err)
			}
			if !bytes.Equal(b.Bytes(), before) {
				t.Error("a refused value changed the record")
			}
		})
	}
}

func TestSetTextCountsCharactersNotBytes(t *testing.T) {
	t.Parallel()
	b, line := bldNew(t)
	name := bldField(t, line, bldPosName)
	if err := b.SetText(name, strings.Repeat("ü", 10)); err != nil { // 20 bytes of UTF-8, 10 of ISO-8859-1
		t.Errorf("ten umlauts in a field of ten: %v", err)
	}
}

func TestSetTextNeverCutsALongValue(t *testing.T) {
	t.Parallel()
	b, line := bldNew(t)
	name := bldField(t, line, bldPosName)
	if err := b.SetText(name, "0123456789"); err != nil {
		t.Fatal(err)
	}
	before := b.Bytes()
	err := b.SetText(name, "01234567890")
	var fe *gdv.FieldError
	if !errors.Is(err, gdv.ErrTooLarge) || !errors.As(err, &fe) {
		t.Fatalf("error %v, want ErrTooLarge in a FieldError", err)
	}
	if !bytes.Equal(b.Bytes(), before) {
		t.Error("a value that is too long changed the record")
	}
	if want := "gdv: value too large, record type 0200, part 1, field Name"; err.Error() != want {
		t.Errorf("message %q, want %q (no line: a built record has none; no value)", err.Error(), want)
	}
}

func TestSetTextRefusesAFieldOfAnotherKind(t *testing.T) {
	t.Parallel()
	b, line := bldNew(t)
	for _, pos := range []int{bldPosAmount, bldPosStart} {
		if err := b.SetText(bldField(t, line, pos), "1"); !errors.Is(err, gdv.ErrValue) {
			t.Errorf("SetText on the field at %d: %v, want ErrValue", pos, err)
		}
	}
}

func TestSetTextRefusesAFieldOfAnotherLayout(t *testing.T) {
	t.Parallel()
	b, line := bldNew(t)
	name := bldField(t, line, bldPosName)
	moved, longer, renamed, kind := name, name, name, name
	moved.Pos++
	longer.Len++
	renamed.Name = "Other"
	kind.Decimals = 1
	_, trailer := bldLayouts(t)
	for label, f := range map[string]catalog.Field{
		"a field of another layout": bldField(t, trailer, 5), "one shifted": moved, "one longer": longer,
		"another name": renamed, "other decimals": kind, "the zero field": {},
	} {
		if err := b.SetText(f, "x"); !errors.Is(err, gdv.ErrNoField) {
			t.Errorf("%s: error %v, want ErrNoField", label, err)
		}
	}
}

func TestSettersNeverWriteTheFixedBytes(t *testing.T) {
	t.Parallel()
	b, line := bldNew(t)
	for _, pos := range []int{bldPosType, bldPosLine, bldPosKind, bldPosPart} {
		f := bldField(t, line, pos)
		if err := b.SetText(f, "9"); !errors.Is(err, gdv.ErrValue) {
			t.Errorf("SetText on the field at %d: %v, want ErrValue", pos, err)
		}
		if err := b.SetRaw(f, bytes.Repeat([]byte("9"), f.Len)); !errors.Is(err, gdv.ErrValue) {
			t.Errorf("SetRaw on the field at %d: %v, want ErrValue", pos, err)
		}
	}
	if want := bldBlank(map[int]string{bldPosType: "0200", bldPosLine: "050", bldPosKind: "1", bldPosCopy: "1", bldPosPart: "1"}); !bytes.Equal(b.Bytes(), want) {
		t.Errorf("a refused field changed the record: %q", b.Bytes())
	}
	// the weak copy of the part number is data to the builder: real files carry other values there
	if err := b.SetText(bldField(t, line, bldPosCopy), "2"); err != nil || bldAt(b, bldPosCopy, 1) != "2" {
		t.Errorf("the weak discriminator at %d: error %v, byte %q; want it to be writable", bldPosCopy, err, bldAt(b, bldPosCopy, 1))
	}
}

func TestSetTextErrorsNameTheFieldNeverTheValue(t *testing.T) {
	t.Parallel()
	b, line := bldNew(t)
	const secret = "Zebrastreifen-Geheimnis"
	err := b.SetText(bldField(t, line, bldPosName), secret)
	if err == nil || strings.Contains(err.Error(), secret) || strings.Contains(fmt.Sprintf("%+v %#v", err, err), "Zebra") {
		t.Errorf("error %v must exist and must not contain the value", err)
	}
}

func TestBuilderNeverRevealsContent(t *testing.T) {
	t.Parallel()
	const secret = "Zebrastr"
	b, line := bldNew(t)
	if err := b.SetText(bldField(t, line, bldPosName), secret); err != nil {
		t.Fatal(err)
	}
	type holder struct {
		b  *gdv.RecordBuilder
		bv gdv.RecordBuilder
	}
	h := holder{b, *b}
	subjects := map[string]any{"pointer": b, "value": *b, "in a map": map[string]*gdv.RecordBuilder{"k": b}}
	for name, subject := range subjects {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
			if got := fmt.Sprintf(verb, subject); strings.Contains(got, secret) || strings.Contains(got, fmt.Sprintf("%x", secret)) || !strings.Contains(got, "redacted") {
				t.Errorf("%s with %s = %q, want a placeholder without the content", name, verb, got)
			}
		}
	}
	// fmt cannot call methods on unexported fields; the bytes stay behind a pointer (the %s of a nested pointer is a limit of fmt, as for Record)
	for _, got := range []string{fmt.Sprintf("%v", h), fmt.Sprintf("%+v", h), fmt.Sprintf("%#v", h)} {
		if strings.Contains(got, secret) || strings.Contains(got, "90 101 98") {
			t.Errorf("in an unexported field: %q", got)
		}
	}
	var logged bytes.Buffer
	slog.New(slog.NewTextHandler(&logged, nil)).Info("built", "record", b)
	if strings.Contains(logged.String(), secret) {
		t.Errorf("slog: %s", logged.String())
	}
	if out, err := json.Marshal(b); err == nil || strings.Contains(string(out), secret) {
		t.Errorf("json.Marshal = %q, %v; want an error", out, err)
	}
}

func TestSetDecimalWritesDigitsRightAlignedWithZeros(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		pos   int
		d     gdv.Decimal
		want  string // the bytes of the field
		wantS string // the sign byte, "" if the field has none
	}{
		{"two places", bldPosAmount, gdv.NewDecimal(123450, 2), "00123450", "+"},
		{"fewer places than the field are scaled up exactly", bldPosAmount, gdv.NewDecimal(12, 0), "00001200", "+"},
		{"one place", bldPosAmount, gdv.NewDecimal(125, 1), "00001250", "+"},
		{"zero", bldPosAmount, gdv.NewDecimal(0, 2), "00000000", "+"},
		{"the most the field holds", bldPosAmount, gdv.NewDecimal(99999999, 2), "99999999", "+"},
		{"negative: minus in the sign field", bldPosAmount, gdv.NewDecimal(-5, 2), "00000005", "-"},
		{"a field without decimals", bldPosPlain, gdv.NewDecimal(42, 0), "00042", ""},
		{"the zero Decimal", bldPosPlain, gdv.Decimal{}, "00000", ""},
		{"a negative scale is scaled up exactly", bldPosAmount, gdv.NewDecimal(5, -1), "00005000", "+"},
		{"a negative scale in a field without decimals", bldPosPlain, gdv.NewDecimal(42, -2), "04200", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b, line := bldNew(t)
			f := bldField(t, line, tt.pos)
			if err := b.SetDecimal(f, tt.d); err != nil {
				t.Fatal(err)
			}
			if got := bldAt(b, tt.pos, f.Len); got != tt.want {
				t.Errorf("field %q, want %q", got, tt.want)
			}
			if got := bldAt(b, bldPosSign, 1); tt.wantS != "" && got != tt.wantS || tt.wantS == "" && got != " " {
				t.Errorf("sign byte %q, want %q", got, tt.wantS)
			}
		})
	}
}

// What SetDecimal writes, Decimal reads: the sign rule is one rule.
func TestSetDecimalIsReadBackByDecimal(t *testing.T) {
	t.Parallel()
	for _, n := range []int64{0, 1, -1, 5, -5, 99, 123456, -123456, 99999999, -99999999} {
		b, line := bldNew(t)
		if err := b.SetDecimal(bldField(t, line, bldPosAmount), gdv.NewDecimal(n, 2)); err != nil {
			t.Fatalf("%d: %v", n, err)
		}
		v, err := bldRead(t, b).FieldAt(bldPosAmount)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := v.Decimal(); err != nil || got.Unscaled() != n || got.Scale() != 2 {
			t.Errorf("%d written, read %v (unscaled %d), %v", n, got, got.Unscaled(), err)
		}
	}
}

func TestSetDecimalOverwritesTheSign(t *testing.T) {
	t.Parallel()
	b, line := bldNew(t)
	f := bldField(t, line, bldPosAmount)
	for _, tt := range []struct {
		n    int64
		want string
	}{{-1, "-"}, {1, "+"}, {-1, "-"}, {0, "+"}} {
		if err := b.SetDecimal(f, gdv.NewDecimal(tt.n, 2)); err != nil || bldAt(b, bldPosSign, 1) != tt.want {
			t.Errorf("after %d: sign %q, error %v; want %q", tt.n, bldAt(b, bldPosSign, 1), err, tt.want)
		}
	}
}

func TestSetDecimalRefusesWhatDoesNotFitAndKeepsTheRecord(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		pos  int
		d    gdv.Decimal
		want error
	}{
		{"more places than the field: no rounding", bldPosAmount, gdv.NewDecimal(1234, 3), gdv.ErrTooLarge},
		{"more places than the field even if they are zeros", bldPosAmount, gdv.NewDecimal(1230, 3), gdv.ErrTooLarge},
		{"places in a field without decimals", bldPosPlain, gdv.NewDecimal(10, 1), gdv.ErrTooLarge},
		{"one digit too many", bldPosAmount, gdv.NewDecimal(100000000, 2), gdv.ErrTooLarge},
		{"one digit too many after scaling up", bldPosAmount, gdv.NewDecimal(1000000, 0), gdv.ErrTooLarge},
		{"more digits than int64 holds after scaling up", bldPosAmount, gdv.NewDecimal(math.MaxInt64, 0), gdv.ErrTooLarge},
		{"a negative scale that does not fit", bldPosAmount, gdv.NewDecimal(1, -7), gdv.ErrTooLarge},
		{"a negative scale that would exhaust memory", bldPosAmount, gdv.NewDecimal(1, math.MinInt), gdv.ErrTooLarge},
		{"the smallest int64", bldPosAmount, gdv.NewDecimal(math.MinInt64, 2), gdv.ErrTooLarge},
		{"negative without a sign field", bldPosPlain, gdv.NewDecimal(-1, 0), gdv.ErrValue},
		{"a text field", bldPosName, gdv.NewDecimal(1, 0), gdv.ErrValue},
		{"a date field", bldPosStart, gdv.NewDecimal(1, 0), gdv.ErrValue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b, line := bldNew(t)
			before := b.Bytes()
			err := b.SetDecimal(bldField(t, line, tt.pos), tt.d)
			if !errors.Is(err, tt.want) {
				t.Errorf("error %v, want %v", err, tt.want)
			}
			if !bytes.Equal(b.Bytes(), before) {
				t.Error("a refused value changed the record")
			}
		})
	}
}

// An amount the description calls always negative has no sign byte: the digits are
// the magnitude of a negative number. A positive number would read as negative.
func TestSetDecimalOfAnAlwaysNegativeAmountWritesTheMagnitude(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		n       int64
		want    string
		refused bool
	}{{-12345, "012345", false}, {0, "000000", false}, {12345, "", true}} {
		b, line := bldNew(t)
		f := bldField(t, line, bldPosDebt)
		err := b.SetDecimal(f, gdv.NewDecimal(tt.n, 2))
		if tt.refused {
			if !errors.Is(err, gdv.ErrValue) || bldAt(b, bldPosDebt, 6) != "      " {
				t.Errorf("%d: error %v, field %q; want ErrValue and no change", tt.n, err, bldAt(b, bldPosDebt, 6))
			}
			continue
		}
		if err != nil || bldAt(b, bldPosDebt, 6) != tt.want {
			t.Errorf("%d: error %v, field %q, want %q", tt.n, err, bldAt(b, bldPosDebt, 6), tt.want)
		}
		v, err := bldRead(t, b).FieldAt(bldPosDebt)
		if err != nil {
			t.Fatal(err)
		}
		if d, err := v.Magnitude(); err != nil || d.Unscaled() != abs(tt.n) {
			t.Errorf("%d: Decimal reads %v, %v; want the magnitude", tt.n, d, err)
		}
	}
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

func TestSetDateWritesDDMMYYYYWithUnknownPartsAsZeros(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		d    gdv.Date
		want string
	}{
		{"a full date", gdv.Date{Year: 2024, Month: 1, Day: 31}, "31012024"},
		{"the zero Date is no date: zeros", gdv.Date{}, "00000000"},
		{"unknown day", gdv.Date{Year: 2024, Month: 5}, "00052024"},
		{"unknown day and month", gdv.Date{Year: 2024}, "00002024"},
		{"unknown year: a main due date", gdv.Date{Month: 1, Day: 1}, "01010000"},
		{"year with leading zeros", gdv.Date{Year: 987, Month: 3, Day: 4}, "04030987"},
		{"29 February of a leap year", gdv.Date{Year: 2000, Month: 2, Day: 29}, "29022000"},
		{"29 February of an unknown year", gdv.Date{Month: 2, Day: 29}, "29020000"},
		{"31st of an unknown month", gdv.Date{Year: 2024, Day: 31}, "31002024"},
		{"the last year a date holds", gdv.Date{Year: 9999, Month: 12, Day: 31}, "31129999"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b, line := bldNew(t)
			if err := b.SetDate(bldField(t, line, bldPosStart), tt.d); err != nil {
				t.Fatal(err)
			}
			if got := bldAt(b, bldPosStart, 8); got != tt.want {
				t.Errorf("field %q, want %q", got, tt.want)
			}
			v, err := bldRead(t, b).FieldAt(bldPosStart)
			if err != nil {
				t.Fatal(err)
			}
			if got, err := v.Date(); err != nil || got != tt.d {
				t.Errorf("read back %v, %v; want %v", got, err, tt.d)
			}
		})
	}
}

func TestSetDateRefusesWhatTheReaderRefuses(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		pos int
		d   gdv.Date
	}{
		"month 13":                      {bldPosStart, gdv.Date{Year: 2024, Month: 13, Day: 1}},
		"day 32":                        {bldPosStart, gdv.Date{Year: 2024, Month: 1, Day: 32}},
		"30 February":                   {bldPosStart, gdv.Date{Year: 2024, Month: 2, Day: 30}},
		"29 February 1900":              {bldPosStart, gdv.Date{Year: 1900, Month: 2, Day: 29}},
		"31 April":                      {bldPosStart, gdv.Date{Year: 2024, Month: 4, Day: 31}},
		"a negative day":                {bldPosStart, gdv.Date{Year: 2024, Month: 1, Day: -1}},
		"a negative month":              {bldPosStart, gdv.Date{Year: 2024, Month: -1, Day: 1}},
		"a negative year":               {bldPosStart, gdv.Date{Year: -1, Month: 1, Day: 1}},
		"a year with five digits":       {bldPosStart, gdv.Date{Year: 10000, Month: 1, Day: 1}},
		"a day with three digits":       {bldPosStart, gdv.Date{Year: 2024, Month: 1, Day: 100}},
		"a text field":                  {bldPosName, gdv.Date{Year: 2024, Month: 1, Day: 1}},
		"an amount":                     {bldPosAmount, gdv.Date{Year: 2024, Month: 1, Day: 1}},
		"29 February of a century year": {bldPosStart, gdv.Date{Year: 2100, Month: 2, Day: 29}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b, line := bldNew(t)
			before := b.Bytes()
			if err := b.SetDate(bldField(t, line, tt.pos), tt.d); !errors.Is(err, gdv.ErrValue) {
				t.Errorf("error %v, want ErrValue", err)
			}
			if !bytes.Equal(b.Bytes(), before) {
				t.Error("a refused value changed the record")
			}
		})
	}
}

func TestSetRawWritesExactlyTheBytesOfTheFieldWithoutAKindCheck(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		pos  int
		raw  string
	}{
		{"a number padded with blanks", bldPosAmount, "    1234"},
		{"a left-aligned number", bldPosAmount, "1234    "},
		{"letters in a number", bldPosAmount, "12A45678"},
		{"a date with blank parts", bldPosStart, "0101    "},
		{"an impossible date", bldPosStart, "31022024"},
		{"text with a control character", bldPosName, "a\x00\x7f\x85\xff     "},
		{"a sign that is neither plus nor minus", bldPosSign, "?"},
		{"a blank sign", bldPosSign, " "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b, line := bldNew(t)
			f := bldField(t, line, tt.pos)
			if err := b.SetRaw(f, []byte(tt.raw)); err != nil {
				t.Fatal(err)
			}
			if got := bldAt(b, tt.pos, f.Len); got != tt.raw {
				t.Errorf("field %q, want %q", got, tt.raw)
			}
			fresh, _ := bldNew(t)
			if got, want := b.Bytes(), fresh.Bytes(); !bytes.Equal(got[:tt.pos-1], want[:tt.pos-1]) || !bytes.Equal(got[tt.pos-1+f.Len:], want[tt.pos-1+f.Len:]) {
				t.Error("SetRaw wrote outside of its field")
			}
		})
	}
}

func TestSetRawNeedsTheLengthOfTheField(t *testing.T) {
	t.Parallel()
	b, line := bldNew(t)
	f := bldField(t, line, bldPosName)
	before := b.Bytes()
	for name, p := range map[string][]byte{"shorter": []byte("123456789"), "longer": []byte("12345678901"), "empty": {}, "nil": nil} {
		if err := b.SetRaw(f, p); !errors.Is(err, gdv.ErrValue) {
			t.Errorf("%s: error %v, want ErrValue", name, err)
		}
	}
	if !bytes.Equal(b.Bytes(), before) {
		t.Error("a refused value changed the record")
	}
}

func TestSetRawCopiesTheBytes(t *testing.T) {
	t.Parallel()
	b, line := bldNew(t)
	p := []byte("0123456789")
	if err := b.SetRaw(bldField(t, line, bldPosName), p); err != nil {
		t.Fatal(err)
	}
	p[0] = 'X'
	if got := bldAt(b, bldPosName, 10); got != "0123456789" {
		t.Errorf("changing the argument changed the record: %q", got)
	}
}

// What SetRaw makes, the reader reads as the caller meant it: the values real files carry and the
// typed setters refuse.
func TestSetRawMakesTheValuesThatRealFilesCarry(t *testing.T) {
	t.Parallel()
	b, line := bldNew(t)
	for pos, raw := range map[int]string{bldPosAmount: "    1234", bldPosStart: "0101    ", bldPosPlain: "12345"} {
		if err := b.SetRaw(bldField(t, line, pos), []byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	r := bldRead(t, b)
	amount, _ := r.FieldAt(bldPosAmount)
	start, _ := r.FieldAt(bldPosStart)
	if d, err := amount.Magnitude(); err != nil || d.Unscaled() != 1234 {
		t.Errorf("blank-padded amount: %v, %v", d, err)
	}
	if d, err := start.Date(); err != nil || d != (gdv.Date{Month: 1, Day: 1}) {
		t.Errorf("date with an unknown year: %v, %v", d, err)
	}
	if err := b.SetRaw(bldField(t, line, bldPosAmount), []byte("1234    ")); err != nil {
		t.Fatal(err)
	}
	left, _ := bldRead(t, b).FieldAt(bldPosAmount)
	if _, err := left.Magnitude(); !errors.Is(err, gdv.ErrValue) {
		t.Errorf("a left-aligned amount must read as ErrValue, got %v", err)
	}
}

// SetDate and Value.Date are one rule: a date the setter accepts reads back, a date it
// refuses is refused by the reader too.
func TestSetDateAndValueDateAgree(t *testing.T) {
	t.Parallel()
	b, line := bldNew(t)
	f := bldField(t, line, bldPosStart)
	for _, year := range []int{0, 1900, 2000, 2023, 2024, 2100} {
		for month := 0; month <= 13; month++ {
			for day := 0; day <= 32; day++ {
				d := gdv.Date{Year: year, Month: month, Day: day}
				setErr := b.SetDate(f, d)
				if err := b.SetRaw(f, fmt.Appendf(nil, "%02d%02d%04d", day, month, year)); err != nil {
					t.Fatal(err)
				}
				v, _ := bldRead(t, b).FieldAt(bldPosStart)
				got, readErr := v.Date()
				if (setErr == nil) != (readErr == nil) || (readErr == nil && got != d) {
					t.Fatalf("%v: SetDate %v, Value.Date %v, %v", d, setErr, got, readErr)
				}
			}
		}
	}
}

// A hard discriminator holds one of several values (a life part allows "1" or "3"): the position
// stays locked to those values, the first is the default.
func TestSettersAcceptEveryValueOfAHardDiscriminatorAndNoOther(t *testing.T) {
	t.Parallel()
	b, line := bldNew(t)
	kind := bldField(t, line, bldPosKind)
	if got := bldAt(b, bldPosKind, 1); got != "1" {
		t.Fatalf("default %q, want the first value", got)
	}
	for _, tt := range []struct {
		set  func() error
		want string
		ok   bool
	}{
		{func() error { return b.SetText(kind, "3") }, "3", true},
		{func() error { return b.SetRaw(kind, []byte("1")) }, "1", true},
		{func() error { return b.SetRaw(kind, []byte("3")) }, "3", true},
		{func() error { return b.SetText(kind, "2") }, "3", false},
		{func() error { return b.SetText(kind, "") }, "3", false},
		{func() error { return b.SetRaw(kind, []byte(" ")) }, "3", false},
	} {
		if err := tt.set(); (err == nil) != tt.ok || (err != nil && !errors.Is(err, gdv.ErrValue)) || bldAt(b, bldPosKind, 1) != tt.want {
			t.Errorf("error %v, byte %q; want ok %v, byte %q", err, bldAt(b, bldPosKind, 1), tt.ok, tt.want)
		}
	}
}

func TestBuilderOfAnUnknownCharacterSetRefusesText(t *testing.T) {
	t.Parallel()
	b, line := bldNew(t, gdv.WithEncoding(gdv.Encoding(99)))
	if err := b.SetText(bldField(t, line, bldPosName), "Anna"); !errors.Is(err, gdv.ErrEncoding) {
		t.Errorf("error %v, want ErrEncoding: an unknown character set must not write Latin1 silently", err)
	}
}

// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// The positions of the invented layout of these tests: a part of record type 0100, so that the
// class table applies to its name field.
const (
	tPosInsurer = 5
	tPosBundle  = 10
	tPosLine    = 11
	tPosPolicy  = 14
	tPosSeq     = 31
	tPosKind    = 43 // hard discriminator, values "1" and "3"
	tPosName    = 44
	tPosAmount  = 90
	tPosSign    = 98
	tPosColor   = 100
	tPosPlain   = 110
	tPosStart   = 120
	tPosDebt    = 130
	tPosFiller  = 140
	tPosText    = 150
	tPosSmall   = 175
	tPosCopy    = 250 // weak discriminator: a copy of the part number
	tPosPart    = 256
)

// miniCatalog has one invented part of 0100 with every kind of field, and the trailer.
var miniCatalog = sync.OnceValues(func() (*catalog.Catalog, error) {
	return catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{{
			RecordType: "0100", Part: "1", PartPos: tPosPart,
			Discriminators: []catalog.Discriminator{
				{Pos: tPosKind, Values: []string{"1", "3"}},
				{Pos: tPosCopy, Values: []string{"1"}, Weak: true},
			},
			Fields: []catalog.Field{
				{Name: "Type", Pos: 1, Len: 4, Kind: catalog.Numeric},
				{Name: "Insurer", Pos: tPosInsurer, Len: 5},
				{Name: "Bundle", Pos: tPosBundle, Len: 1},
				{Name: "Line", Pos: tPosLine, Len: 3, Kind: catalog.Numeric},
				{Name: "Policy", Pos: tPosPolicy, Len: 17},
				{Name: "Sequence", Pos: tPosSeq, Len: 2, Kind: catalog.Numeric},
				{Name: "Kind", Pos: tPosKind, Len: 1},
				{Name: "Name", Pos: tPosName, Len: 30},
				{Name: "Amount", Pos: tPosAmount, Len: 8, Kind: catalog.Numeric, Decimals: 2},
				{Name: "Sign", Pos: tPosSign, Len: 1, Table: "signs"},
				{Name: "Color", Pos: tPosColor, Len: 3, Table: "colors"},
				{Name: "Plain", Pos: tPosPlain, Len: 5, Kind: catalog.Numeric},
				{Name: "Start", Pos: tPosStart, Len: 8, Kind: catalog.Date},
				{Name: "Debt", Pos: tPosDebt, Len: 6, Kind: catalog.Numeric, Decimals: 2, AlwaysNegative: true},
				{Name: "Blank", Pos: tPosFiller, Len: 3, Filler: true},
				{Name: "Text", Pos: tPosText, Len: 20},
				{Name: "Small", Pos: tPosSmall, Len: 3, Kind: catalog.Numeric},
				{Name: "Copy", Pos: tPosCopy, Len: 1},
				{Name: "Part", Pos: tPosPart, Len: 1, Kind: catalog.Numeric},
			},
		}},
		Tables: []catalog.TableData{
			{Name: "signs", Entries: []catalog.Entry{{Key: "-", Text: "negative"}, {Key: "+", Text: "positive"}}},
			{Name: "colors", Entries: []catalog.Entry{{Key: "RT", Text: "a"}, {Key: "GR", Text: "b"}, {Key: "TOOLONG", Text: "c"}, {Key: " R", Text: "d"}, {Key: "", Text: "e"}}},
		},
	})
})

func miniLayout(t *testing.T) (*catalog.Catalog, *catalog.Layout) {
	t.Helper()
	c, err := miniCatalog()
	if err != nil {
		t.Fatal(err)
	}
	for l := range c.Layouts() {
		return c, l
	}
	t.Fatal("no layout")
	return nil, nil
}

var tCommon = Common{Insurer: "90001", Line: "050", Policy: "AB/12345", Sequence: 7}

func fill(t *testing.T, f *Filler, name string) (*gdv.RecordBuilder, []Set) {
	t.Helper()
	_, l := miniLayout(t)
	b := gdv.NewRecordBuilder(l)
	sets, err := f.Fill(NewStream(name), b, tCommon)
	if err != nil {
		t.Fatal(err)
	}
	return b, sets
}

func text(b *gdv.RecordBuilder, pos, n int) string { return string(b.Bytes()[pos-1 : pos-1+n]) }

// The common start of a record comes from the caller, whatever the share: insurer, line,
// policy number and sequence number sit at the same bytes in every record of a contract, and the
// bundle flag stays blank.
func TestFillSetsTheCommonStartAndNeverTheBundleFlag(t *testing.T) {
	c, _ := miniLayout(t)
	for _, share := range []int{0, 100} {
		b, _ := fill(t, NewFiller(c, share), "common")
		if got := text(b, tPosInsurer, 5); got != "90001" {
			t.Errorf("share %d: insurer %q", share, got)
		}
		if got := text(b, tPosLine, 3); got != "050" {
			t.Errorf("share %d: line %q", share, got)
		}
		if got := text(b, tPosPolicy, 17); got != "AB/12345         " {
			t.Errorf("share %d: policy %q", share, got)
		}
		if got := text(b, tPosSeq, 2); got != "07" {
			t.Errorf("share %d: sequence %q", share, got)
		}
		if got := text(b, tPosBundle, 1); got != " " {
			t.Errorf("share %d: bundle flag %q", share, got)
		}
	}
}

// A field of the class table is always filled, even with a share of 0 (the name), and what is
// not in the table stays blank then.
func TestFillShareZeroSetsOnlyTheClassFields(t *testing.T) {
	c, l := miniLayout(t)
	b, sets := fill(t, NewFiller(c, 0), "share0")
	if strings.TrimSpace(text(b, tPosName, 30)) == "" {
		t.Error("the name of the class table is blank")
	}
	f := NewFiller(c, 0)
	for i := range 300 { // a share of 0 is exact, not "rarely"
		bb := gdv.NewRecordBuilder(l)
		if _, err := f.Fill(NewStream("zero"+strconv.Itoa(i)), bb, tCommon); err != nil {
			t.Fatal(err)
		}
		for _, pos := range []int{tPosAmount, tPosColor, tPosPlain, tPosStart, tPosDebt, tPosText} {
			if got := text(bb, pos, 3); strings.TrimSpace(got) != "" {
				t.Fatalf("field at %d is %q with a share of 0", pos, got)
			}
		}
	}
	if len(sets) == 0 {
		t.Error("nothing reported as set")
	}
}

// With a share of 100 every field is filled except the discriminators, the fillers, the sign
// (which belongs to its amount) and the bundle flag; the values are what the kind and the table say.
func TestFillShare100FillsEveryFieldByItsKind(t *testing.T) {
	c, _ := miniLayout(t)
	b, sets := fill(t, NewFiller(c, 100), "share100")
	byPos := map[int]Set{}
	for _, s := range sets {
		byPos[s.Field.Pos] = s
	}
	if got := text(b, tPosColor, 3); got != "RT " && got != "GR " {
		t.Errorf("color %q is no key of its table that fits the field", got)
	}
	if got := text(b, tPosFiller, 3); got != "   " {
		t.Errorf("the filler holds %q", got)
	}
	if got := text(b, tPosKind, 1); got != "1" {
		t.Errorf("the discriminator holds %q", got)
	}
	if got := text(b, tPosCopy, 1); got != "1" {
		t.Errorf("the weak copy holds %q", got)
	}
	if got := text(b, tPosSign, 1); got != "+" {
		t.Errorf("the sign of a positive amount is %q", got)
	}
	for _, pos := range []int{tPosAmount, tPosPlain, tPosStart, tPosText, tPosName, tPosDebt} {
		if _, ok := byPos[pos]; !ok {
			t.Errorf("no value reported for the field at %d", pos)
		}
	}
	if _, ok := byPos[tPosSign]; ok || byPos[tPosFiller].Field.Pos != 0 {
		t.Error("the sign or the filler is reported as a set field")
	}
}

// An amount that is always negative gets a negative number; the others are positive unless the
// filler is told to make some negative, and then the sign field says so.
func TestFillNegativeAmounts(t *testing.T) {
	c, l := miniLayout(t)
	_, sets := fill(t, NewFiller(c, 100), "debt")
	for _, s := range sets {
		if s.Field.AlwaysNegative && s.Number.Unscaled() >= 0 {
			t.Errorf("the always negative amount is %v", s.Number)
		}
		if s.Field.Kind == catalog.Numeric && !s.Field.AlwaysNegative && s.Number.Unscaled() < 0 {
			t.Errorf("a field %q is negative without being asked", s.Field.Name)
		}
	}
	f := NewFiller(c, 100)
	f.Negative = true
	neg := 0
	for i := range 40 {
		b := gdv.NewRecordBuilder(l)
		sets, err := f.Fill(NewStream("neg"+strconv.Itoa(i)), b, tCommon)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range sets {
			if s.Field.Pos == tPosAmount && s.Number.Unscaled() < 0 {
				neg++
				if got := text(b, tPosSign, 1); got != "-" {
					t.Errorf("negative amount with sign %q", got)
				}
			}
		}
	}
	if neg == 0 || neg == 40 {
		t.Errorf("%d of 40 amounts negative, want some", neg)
	}
}

// What Fill reports is what a reader finds in the bytes: text, decimals and dates read back equal.
func TestFillReportsWhatTheReaderFinds(t *testing.T) {
	c, l := miniLayout(t)
	f := NewFiller(c, 100)
	f.Negative = true
	for i := range 30 {
		b := gdv.NewRecordBuilder(l)
		sets, err := f.Fill(NewStream("readback"+strconv.Itoa(i)), b, tCommon)
		if err != nil {
			t.Fatal(err)
		}
		r := readOne(t, c, b.Bytes())
		for _, s := range sets {
			v, err := r.FieldAt(s.Field.Pos)
			if err != nil {
				t.Fatal(err)
			}
			switch s.Field.Kind {
			case catalog.Alphanumeric:
				if v.Text() != s.Text {
					t.Errorf("field at %d reads %q, set %q", s.Field.Pos, v.Text(), s.Text)
				}
			case catalog.Numeric:
				got, err := readNumber(l, s.Field, v)
				if err != nil || got != s.Number.Unscaled() {
					t.Errorf("field at %d reads %d (%v), set %v", s.Field.Pos, got, err, s.Number)
				}
			case catalog.Date:
				if got, err := v.Date(); err != nil || got != s.Date {
					t.Errorf("date at %d reads %v (%v), set %v", s.Field.Pos, got, err, s.Date)
				}
			}
		}
	}
}

// readNumber reads an amount the way the format says: with its sign if it has a field for it, and
// as the magnitude of a negative number if the description calls it always negative.
func readNumber(l *catalog.Layout, f catalog.Field, v gdv.Value) (int64, error) {
	if f.DecimalsUnstated { // no scale to apply (gdv.ErrDecimalsUnstated): the digits are the number
		return strconv.ParseInt(string(v.Raw()), 10, 64)
	}
	if _, ok := l.Sign(f); ok {
		d, err := v.Decimal()
		return d.Unscaled(), err
	}
	d, err := v.Magnitude()
	if f.AlwaysNegative {
		return -d.Unscaled(), err
	}
	return d.Unscaled(), err
}

func readOne(t *testing.T, c *catalog.Catalog, record []byte) *gdv.Record {
	t.Helper()
	for r, err := range gdv.NewReader(bytes.NewReader(record), gdv.WithCatalog(c)).Records() {
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	t.Fatal("no record")
	return nil
}

// The same stream gives the same record, another stream another one, and dates stay valid:
// day 0 and month 0 mean unknown, never an impossible day.
func TestFillIsDeterministicAndDatesAreValid(t *testing.T) {
	c, l := miniLayout(t)
	a, _ := fill(t, NewFiller(c, 100), "same")
	b, _ := fill(t, NewFiller(c, 100), "same")
	d, _ := fill(t, NewFiller(c, 100), "other")
	if !slices.Equal(a.Bytes(), b.Bytes()) || slices.Equal(a.Bytes(), d.Bytes()) {
		t.Error("the same name must give the same record and another name another one")
	}
	var noDay, noMonth int
	small := map[int64]bool{}
	f := NewFiller(c, 100)
	for i := range 300 {
		bb := gdv.NewRecordBuilder(l)
		sets, err := f.Fill(NewStream("dates"+strconv.Itoa(i)), bb, tCommon)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range sets {
			switch {
			case s.Field.Kind == catalog.Date && s.Date.Month == 0 && s.Date.Day == 0:
				noMonth++
			case s.Field.Kind == catalog.Date && s.Date.Day == 0:
				noDay++
			case s.Field.Pos == tPosSmall:
				if n := s.Number.Unscaled(); n < 0 || n > 999 {
					t.Fatalf("a count of three digits is %d", n)
				}
				small[s.Number.Unscaled()] = true
			}
		}
	}
	if noDay == 0 || noMonth == 0 || noDay+noMonth > 100 {
		t.Errorf("%d dates without day and %d without month of 300, want both kinds but not most", noDay, noMonth)
	}
	if len(small) < 100 {
		t.Errorf("only %d different counts in 300", len(small))
	}
}

// A table field gets only keys that fit and carry no blanks at their ends or are empty, and
// both of the usable keys turn up.
func TestFillTableKeysAreUsableKeysOnly(t *testing.T) {
	c, l := miniLayout(t)
	f := NewFiller(c, 100)
	seen := map[string]bool{}
	for i := range 200 {
		b := gdv.NewRecordBuilder(l)
		if _, err := f.Fill(NewStream("keys"+strconv.Itoa(i)), b, tCommon); err != nil {
			t.Fatal(err)
		}
		seen[text(b, tPosColor, 3)] = true
	}
	if len(seen) != 2 || !seen["RT "] || !seen["GR "] {
		t.Errorf("colors %v, want only RT and GR", seen)
	}
}

// A field that already has a value (the version slots of a header, set by the builder) is not
// overwritten, whatever the share.
func TestFillKeepsWhatIsAlreadySet(t *testing.T) {
	c, l := miniLayout(t)
	text20, _ := l.Field("Text")
	b := gdv.NewRecordBuilder(l)
	if err := b.SetText(text20, "kept"); err != nil {
		t.Fatal(err)
	}
	if _, err := NewFiller(c, 100).Fill(NewStream("kept"), b, tCommon); err != nil {
		t.Fatal(err)
	}
	if got := text(b, tPosText, 4); got != "kept" {
		t.Errorf("the field holds %q", got)
	}
}

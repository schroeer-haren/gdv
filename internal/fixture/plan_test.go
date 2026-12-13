// SPDX-License-Identifier: MIT

package fixture

import (
	"strconv"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// planAt makes a Planner from the plans of positions; every other field gets the zero plan.
func planAt(m map[int]FieldPlan) Planner {
	return func(_ *catalog.Layout, f catalog.Field, _ *Stream) FieldPlan { return m[f.Pos] }
}

func filledWith(t *testing.T, share int, plan map[int]FieldPlan, name string) *gdv.RecordBuilder {
	t.Helper()
	c, _ := miniLayout(t)
	f := NewFiller(c, share)
	f.Plan = planAt(plan)
	b, _ := fill(t, f, name)
	return b
}

func TestPlanBlankLeavesTheFieldUnsetEvenWithAFullShare(t *testing.T) {
	b := filledWith(t, 100, map[int]FieldPlan{tPosText: {Treatment: TreatBlank}, tPosAmount: {Treatment: TreatBlank}}, "blank")
	if got := text(b, tPosText, 20); strings.TrimSpace(got) != "" {
		t.Errorf("text %q", got)
	}
	if got := text(b, tPosAmount, 8); got != "        " {
		t.Errorf("amount %q, want blanks (not zeros)", got)
	}
}

func TestPlanZerosFillsTheWholeFieldWithZeros(t *testing.T) {
	b := filledWith(t, 0, map[int]FieldPlan{tPosText: {Treatment: TreatZeros}, tPosAmount: {Treatment: TreatZeros}, tPosStart: {Treatment: TreatZeros}}, "zeros")
	for pos, n := range map[int]int{tPosText: 20, tPosAmount: 8, tPosStart: 8} {
		if got := text(b, pos, n); got != strings.Repeat("0", n) {
			t.Errorf("field at %d is %q", pos, got)
		}
	}
}

func TestPlanValidSetsAValueOfItsKindEvenWithAShareOfZero(t *testing.T) {
	b := filledWith(t, 0, map[int]FieldPlan{tPosText: {Treatment: TreatValid}, tPosAmount: {Treatment: TreatValid}}, "valid")
	if strings.TrimSpace(text(b, tPosText, 20)) == "" {
		t.Error("the text is blank")
	}
	if got := text(b, tPosAmount, 8); strings.Trim(got, "0123456789") != "" || got == "00000000" {
		t.Errorf("amount %q is no number", got)
	}
}

func TestPlanPaddedPutsBlanksInFrontOfTheDigits(t *testing.T) {
	b := filledWith(t, 0, map[int]FieldPlan{tPosAmount: {Treatment: TreatPadded}}, "padded")
	got := text(b, tPosAmount, 8)
	digits := strings.TrimLeft(got, " ")
	if len(digits) == len(got) || digits == "" || strings.Trim(digits, "0123456789") != "" || (len(digits) > 1 && digits[0] == '0') {
		t.Errorf("amount %q is not blanks followed by digits without leading zeros", got)
	}
}

func TestPlanLeftAlignedPutsBlanksBehindTheDigits(t *testing.T) {
	b := filledWith(t, 0, map[int]FieldPlan{tPosAmount: {Treatment: TreatLeftAligned}}, "left")
	got := text(b, tPosAmount, 8)
	digits := strings.TrimRight(got, " ")
	if len(digits) == len(got) || digits == "" || strings.Trim(digits, "0123456789") != "" {
		t.Errorf("amount %q is not digits followed by blanks", got)
	}
}

func TestPlanInvalidWritesBytesNoValueReadsFrom(t *testing.T) {
	b := filledWith(t, 0, map[int]FieldPlan{tPosAmount: {Treatment: TreatInvalid}, tPosText: {Treatment: TreatInvalid}, tPosStart: {Treatment: TreatInvalid}}, "invalid")
	_, l := miniLayout(t)
	rec := b.Bytes()
	for _, f := range []struct {
		pos  int
		name string
	}{{tPosAmount, "amount"}, {tPosStart, "date"}} {
		field, _ := l.FieldAt(f.pos)
		if got := text(b, f.pos, field.Len); strings.Trim(got, "0123456789 ") == "" {
			t.Errorf("%s %q could be a value", f.name, got)
		}
	}
	if rec[tPosText-1] >= 0x20 {
		t.Errorf("the invalid text starts with %q, want a control character", rec[tPosText-1])
	}
}

func TestPlanQuarterLimitsTheLengthOfAText(t *testing.T) {
	for q := 1; q <= 4; q++ {
		longest := 0
		for i := range 60 {
			b := filledWith(t, 0, map[int]FieldPlan{tPosText: {Treatment: TreatValid, Quarter: q}}, "quarter"+strconv.Itoa(i))
			longest = max(longest, len(strings.TrimSpace(text(b, tPosText, 20))))
		}
		if longest == 0 || longest > 5*q {
			t.Errorf("quarter %d: the longest text has %d characters, want 1 to %d", q, longest, 5*q)
		}
	}
}

func TestPlanSignDecidesTheSignOfTheAmount(t *testing.T) {
	for _, c := range []struct {
		sign byte
		want string
	}{{'-', "-"}, {'+', "+"}} {
		b := filledWith(t, 0, map[int]FieldPlan{tPosAmount: {Treatment: TreatValid}, tPosSign: {Sign: c.sign}}, "sign"+c.want)
		if got := text(b, tPosSign, 1); got != c.want {
			t.Errorf("sign %q written as %q", c.sign, got)
		}
	}
}

func TestPlanNeverChangesTheCommonStart(t *testing.T) {
	b := filledWith(t, 0, map[int]FieldPlan{tPosInsurer: {Treatment: TreatBlank}, tPosPolicy: {Treatment: TreatZeros}, tPosLine: {Treatment: TreatBlank}}, "common")
	if got := text(b, tPosInsurer, 5); got != "90001" {
		t.Errorf("insurer %q", got)
	}
	if got := text(b, tPosPolicy, 17); !strings.HasPrefix(got, "AB/12345") {
		t.Errorf("policy %q", got)
	}
	if got := text(b, tPosLine, 3); got != "050" {
		t.Errorf("line %q", got)
	}
}

func TestPlanWithoutAnswerFollowsTheShare(t *testing.T) {
	filled := filledWith(t, 100, nil, "share100")
	if strings.TrimSpace(text(filled, tPosText, 20)) == "" {
		t.Error("a share of 100 left the text blank")
	}
	empty := filledWith(t, 0, nil, "share0")
	if strings.TrimSpace(text(empty, tPosText, 20)) != "" {
		t.Error("a share of 0 filled the text")
	}
}

func TestPlanTreatmentNames(t *testing.T) {
	for tr := TreatBlank; tr <= TreatInvalid; tr++ {
		back, ok := ParseTreatment(tr.String())
		if !ok || back != tr {
			t.Errorf("%d -> %q -> %d, %v", tr, tr.String(), back, ok)
		}
	}
	if _, ok := ParseTreatment("Meier"); ok {
		t.Error("an unknown name parsed")
	}
	if Treatment(0).String() != "" || Treatment(99).String() != "" {
		t.Error("the zero and an unknown treatment have a name")
	}
}

func TestAlignedOfMovesOrBlanksTheDigits(t *testing.T) {
	for _, c := range []struct {
		in    string
		t     Treatment
		want  string
		moved bool
	}{
		{"00001234", TreatPadded, "    1234", true},
		{"00000000", TreatPadded, "       0", true},
		{"12345678", TreatPadded, " 2345678", true},
		{"00001234", TreatLeftAligned, "1234    ", true},
		{"00000000", TreatLeftAligned, "0       ", true},
		{"12345678", TreatLeftAligned, "1234567 ", true},
		{"7", TreatPadded, "", false},
		{"7", TreatLeftAligned, "", false},
		{"00001234", TreatValid, "", false},
		{"00001234", TreatZeros, "", false},
	} {
		got, moved := alignedOf([]byte(c.in), c.t)
		if moved != c.moved || string(got) != c.want {
			t.Errorf("alignedOf(%q, %v) = %q, %v; want %q, %v", c.in, c.t, got, moved, c.want, c.moved)
		}
	}
}

func TestRawOfIsZerosOrBytesThatReadAsNothing(t *testing.T) {
	text := catalog.Field{Len: 4, Kind: catalog.Alphanumeric}
	number := catalog.Field{Len: 3, Kind: catalog.Numeric}
	for _, c := range []struct {
		f    catalog.Field
		t    Treatment
		want string
	}{
		{text, TreatZeros, "0000"},
		{number, TreatZeros, "000"},
		{text, TreatInvalid, "\x01   "},
		{number, TreatInvalid, "XXX"},
		{catalog.Field{Len: 8, Kind: catalog.Date}, TreatInvalid, "XXXXXXXX"},
	} {
		if got := rawOf(c.f, c.t); string(got) != c.want {
			t.Errorf("rawOf(%+v, %v) = %q, want %q", c.f, c.t, got, c.want)
		}
	}
}

// A field with a table keeps its keys whatever the quarter: a key that is cut would be no key.
func TestPlanQuarterLeavesTheKeysOfATableAlone(t *testing.T) {
	for i := range 20 {
		b := filledWith(t, 0, map[int]FieldPlan{tPosColor: {Treatment: TreatValid, Quarter: 1}}, "table"+strconv.Itoa(i))
		if got := text(b, tPosColor, 3); got != "RT " && got != "GR " {
			t.Fatalf("color %q is no key of its table", got)
		}
	}
}

func TestFixedFieldsAreTheOnesTheRecordDecides(t *testing.T) {
	_, l := miniLayout(t)
	for f := range l.Fields() {
		want := false
		switch f.Pos {
		case 1, tPosInsurer, tPosBundle, tPosLine, tPosPolicy, tPosSeq, tPosKind, tPosCopy, tPosPart:
			want = true
		}
		if got := Fixed(l, f); got != want {
			t.Errorf("field at %d: Fixed = %v, want %v", f.Pos, got, want)
		}
	}
}

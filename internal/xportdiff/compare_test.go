// SPDX-License-Identifier: MIT

package xportdiff

import (
	"bytes"
	"strings"
	"testing"
)

func rec(typ, part string, fields ...Field) Record {
	return Record{Type: typ, Part: part, Fields: fields, Line: Hash([]byte(typ + part))}
}

func fld(pos, n int, value string) Field { return Field{Pos: pos, Len: n, Hash: Hash([]byte(value))} }

func count(r *Report, k Kind) int {
	n := 0
	for c, v := range r.Diffs {
		if c.Kind == k {
			n += v
		}
	}
	return n
}

func TestCompareEqualReadingsHaveNoDifference(t *testing.T) {
	a := []Record{rec("0001", "1", fld(1, 4, "0001")), rec("0200", "1", fld(1, 4, "0200"), fld(5, 2, "ab"))}
	r := Compare(a, a)
	if len(r.Diffs) != 0 || r.Matched != 2 || r.FieldsCompared != 3 || r.FieldsEqual != 3 {
		t.Errorf("%+v", r)
	}
}

func TestCompareNamesTheFieldWhoseBytesDiffer(t *testing.T) {
	o := []Record{rec("0200", "1", fld(1, 4, "0200"), fld(5, 2, "ab"))}
	th := []Record{rec("0200", "1", fld(1, 4, "0200"), fld(5, 2, "ac"))}
	th[0].Line = Hash([]byte("0200ac")) // other bytes, so the line differs too
	r := Compare(o, th)
	if got := r.Diffs[Category{Kind: Value, Type: "0200", Part: "1", Pos: 5}]; got != 1 || count(r, LineDiffers) != 1 || len(r.Diffs) != 2 {
		t.Errorf("diffs %v", r.Diffs)
	}
	if r.FieldsCompared != 2 || r.FieldsEqual != 1 {
		t.Errorf("compared %d equal %d", r.FieldsCompared, r.FieldsEqual)
	}
}

func TestCompareTellsADifferentCutOfTheSameBytesFromDifferentBytes(t *testing.T) {
	o := rec("0220", "1", fld(1, 4, "0220"), fld(5, 3, "abc"), fld(8, 3, "def"))
	th := rec("0220", "1", fld(1, 4, "0220"), fld(5, 6, "abcdef"))
	r := Compare([]Record{o}, []Record{th})
	if r.Diffs[Category{Kind: SegmentOurs, Type: "0220", Part: "1", Pos: 5, Other: "same-bytes"}] != 1 ||
		r.Diffs[Category{Kind: SegmentOurs, Type: "0220", Part: "1", Pos: 8, Other: "same-bytes"}] != 1 ||
		r.Diffs[Category{Kind: SegmentTheirs, Type: "0220", Part: "1", Pos: 5, Other: "same-bytes"}] != 1 {
		t.Errorf("diffs %v", r.Diffs)
	}
	th.Line = Hash([]byte("other bytes"))
	r = Compare([]Record{o}, []Record{th})
	if r.Diffs[Category{Kind: SegmentOurs, Type: "0220", Part: "1", Pos: 5}] != 1 || count(r, LineDiffers) != 1 {
		t.Errorf("different bytes: diffs %v", r.Diffs)
	}
}

func TestCompareMarksFillersOnEitherSide(t *testing.T) {
	o := rec("0200", "2", Field{Pos: 170, Len: 86, Filler: true, Hash: Hash([]byte("x"))})
	o.Line = "ours"
	th := rec("0200", "2", fld(170, 50, "a"), Field{Pos: 220, Len: 36, Filler: true, Hash: Hash([]byte("y"))})
	th.Line = "theirs"
	r := Compare([]Record{o}, []Record{th})
	if r.Diffs[Category{Kind: SegmentOurs, Type: "0200", Part: "2", Pos: 170, Other: "filler"}] != 1 ||
		r.Diffs[Category{Kind: SegmentTheirs, Type: "0200", Part: "2", Pos: 170}] != 1 ||
		r.Diffs[Category{Kind: SegmentTheirs, Type: "0200", Part: "2", Pos: 220, Other: "filler"}] != 1 {
		t.Errorf("diffs %v", r.Diffs)
	}
}

func TestCompareAlignsAroundARecordOneSideLacks(t *testing.T) {
	o := []Record{rec("0001", "1"), rec("0100", "1"), rec("0200", "1"), rec("9999", "1")}
	th := []Record{rec("0001", "1"), rec("0200", "1"), rec("9999", "1")}
	r := Compare(o, th)
	if r.Diffs[Category{Kind: OnlyOurs, Type: "0100", Part: "1"}] != 1 || len(r.Diffs) != 1 || r.Matched != 3 {
		t.Errorf("diffs %v matched %d", r.Diffs, r.Matched)
	}
	r = Compare(th, o)
	if r.Diffs[Category{Kind: OnlyTheirs, Type: "0100", Part: "1"}] != 1 || len(r.Diffs) != 1 {
		t.Errorf("the other way: %v", r.Diffs)
	}
}

func TestCompareCountsADifferentPartAsOneDifferenceNotTwoMissingRecords(t *testing.T) {
	o := []Record{rec("0221", "1", fld(1, 4, "a"))}
	th := []Record{rec("0221", "2", fld(1, 4, "a"))}
	r := Compare(o, th)
	if r.Diffs[Category{Kind: KeyMismatch, Type: "0221", Part: "1", Other: "0221/2"}] != 1 || count(r, OnlyOurs)+count(r, OnlyTheirs) != 0 {
		t.Errorf("diffs %v", r.Diffs)
	}
	if r.FieldsCompared != 0 {
		t.Error("fields of two different parts are not compared")
	}
	if r.Matched != 1 {
		t.Error("two records of one type are one pair, whatever their parts")
	}
}

func TestComparePairsADifferentTypeByPosition(t *testing.T) {
	o := []Record{rec("0001", "1"), rec("0800", ""), rec("9999", "1")}
	th := []Record{rec("0001", "1"), rec("0210", "1"), rec("9999", "1")}
	r := Compare(o, th)
	if r.Diffs[Category{Kind: KeyMismatch, Type: "0800", Other: "0210/1"}] != 1 || len(r.Diffs) != 1 {
		t.Errorf("diffs %v", r.Diffs)
	}
}

func TestCompareReportsNoLayoutAndSparte(t *testing.T) {
	o := Record{Type: "0220", Part: "", NoLayout: true, HasSparte: true, Sparte: "020", Line: "l"}
	th := Record{Type: "0220", Part: "", HasSparte: true, Sparte: "030", Line: "l", Fields: []Field{fld(1, 4, "0220")}}
	r := Compare([]Record{o}, []Record{th})
	if r.Diffs[Category{Kind: NoLayout, Type: "0220"}] != 1 || r.Diffs[Category{Kind: SparteDiffers, Type: "0220"}] != 1 {
		t.Errorf("diffs %v", r.Diffs)
	}
	// ours has a sparte for every record, theirs only for a Datensatz: no attribute, no comparison
	th.HasSparte = false
	if r = Compare([]Record{o}, []Record{th}); count(r, SparteDiffers) != 0 {
		t.Error("a record of theirs without a sparte is not compared")
	}
}

// Above maxCells the table of the alignment is not built (memory): the records are paired by position, so a shifted pair of
// sequences matches nothing, where the table would match all but one.
func TestCompareLongSequencesAreAlignedByPositionNotByTable(t *testing.T) {
	n := 7000 // (n+1)*(n+1) is above maxCells
	o := make([]Record, n)
	th := make([]Record, n)
	for i := range o {
		o[i], th[i] = rec("0200", "1"), rec("0210", "1")
		if i%2 == 1 {
			o[i], th[i] = th[i], o[i]
		}
	}
	shifted := append([]Record{rec("0210", "1")}, o[:n-1]...)
	if r := Compare(o, o); r.Matched != n {
		t.Errorf("equal sequences: matched %d, want %d", r.Matched, n)
	}
	if r := Compare(o, shifted); r.Matched != 0 {
		t.Errorf("shifted by one: matched %d, want 0 (by position)", r.Matched)
	}
	short := append([]Record{rec("0210", "1")}, o[:99]...)
	if r := Compare(o[:100], short); r.Matched != 99 {
		t.Errorf("small sequences are aligned by the table: matched %d, want 99", r.Matched)
	}
}

func TestReportWriteNamesNoValue(t *testing.T) {
	canary := "CANARY-PERSON-Schröer"
	o := []Record{rec("0100", "1", fld(1, 20, canary))}
	th := []Record{rec("0100", "1", fld(1, 20, canary+"x"))}
	var b bytes.Buffer
	if err := Compare(o, th).Write(&b); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "CANARY") || strings.Contains(b.String(), Hash([]byte(canary))) {
		t.Errorf("the report holds a value or its hash:\n%s", b.String())
	}
	if !strings.Contains(b.String(), "value") || !strings.Contains(b.String(), "0100") {
		t.Errorf("report:\n%s", b.String())
	}
}

func TestReportAddSumsEverything(t *testing.T) {
	a, b := NewReport(), NewReport()
	a.Files, a.Matched, a.Diffs[Category{Kind: Value}] = 1, 2, 3
	b.Files, b.Matched, b.Diffs[Category{Kind: Value}], b.Unread, b.Failed, b.Packages = 4, 5, 6, 7, 1, 2
	a.Add(b)
	if a.Files != 5 || a.Matched != 7 || a.Diffs[Category{Kind: Value}] != 9 || a.Unread != 7 || a.Failed != 1 || a.Packages != 2 {
		t.Errorf("%+v", a)
	}
}

func TestUnreadCountsTheRecordsNotCompared(t *testing.T) {
	r := Unread(5)
	if r.OursRecords != 5 || r.Unread != 5 || r.Packages != 1 || len(r.Diffs) != 0 {
		t.Errorf("%+v", r)
	}
}

func TestReportWriteReturnsTheErrorOfTheWriter(t *testing.T) {
	if err := Compare([]Record{rec("0100", "1")}, nil).Write(&failAfter{}); err == nil {
		t.Error("no error")
	}
}

func TestCompareWithOneEmptySideCountsEveryRecordOfTheOther(t *testing.T) {
	recs := []Record{rec("0001", "1"), rec("0100", "1")}
	if r := Compare(recs, nil); count(r, OnlyOurs) != 2 || r.Matched != 0 {
		t.Errorf("ours only: %v", r.Diffs)
	}
	if r := Compare(nil, recs); count(r, OnlyTheirs) != 2 || r.Matched != 0 {
		t.Errorf("theirs only: %v", r.Diffs)
	}
}

func TestReportWriteSortsByKindTypePartPositionAndOther(t *testing.T) {
	r := NewReport()
	for _, c := range []Category{
		{Kind: Value, Type: "0200", Part: "2", Pos: 9, Other: "z"},
		{Kind: Value, Type: "0200", Part: "2", Pos: 9, Other: "a"},
		{Kind: Value, Type: "0200", Part: "2", Pos: 5},
		{Kind: Value, Type: "0200", Part: "1", Pos: 50},
		{Kind: Value, Type: "0100", Part: "9", Pos: 70},
		{Kind: OnlyOurs, Type: "0300"},
	} {
		r.Diffs[c] = 1
	}
	var b bytes.Buffer
	if err := r.Write(&b); err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, l := range strings.Split(strings.TrimSpace(b.String()), "\n")[2:] {
		f := strings.Fields(l)
		order = append(order, f[1]+" "+f[3]+" "+f[5]+" "+f[7])
	}
	want := []string{`only-ours 0300 "" 0`, `value 0100 "9" 70`, `value 0200 "1" 50`, `value 0200 "2" 5`, `value 0200 "2" 9`, `value 0200 "2" 9`}
	if strings.Join(order, "|") != strings.Join(want, "|") {
		t.Errorf("order %q, want %q", order, want)
	}
	if !strings.Contains(b.String(), "9 a\n") || strings.Index(b.String(), "9 a\n") > strings.Index(b.String(), "9 z\n") {
		t.Errorf("a before z:\n%s", b.String())
	}
}

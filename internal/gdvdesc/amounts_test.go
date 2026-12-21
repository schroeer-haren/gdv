// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

func fieldsAt(l catalog.LayoutData, from, to int) []catalog.Field {
	var out []catalog.Field
	for _, f := range l.Fields {
		if f.Pos >= from && f.Pos <= to {
			out = append(out, f)
		}
	}
	return out
}

func TestSupplementSplitsCollectiveAmountsIntoThreeNumbers(t *testing.T) {
	data, err := Build(fullDescription())
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		recordType string
		want       []catalog.Field
	}{
		{"0220", []catalog.Field{
			{Name: "Sammelbetrag Teil 1", Pos: 73, Len: 9, Kind: catalog.Numeric},
			{Name: "Sammelbetrag Teil 2", Pos: 82, Len: 9, Kind: catalog.Numeric},
			{Name: "Sammelbetrag Teil 3", Pos: 91, Len: 9, Kind: catalog.Numeric},
		}},
		{"0221", []catalog.Field{
			{Name: "Sammelbetrag Teil 1", Pos: 43, Len: 14, Kind: catalog.Numeric, Decimals: 2},
			{Name: "Sammelbetrag Teil 2", Pos: 57, Len: 14, Kind: catalog.Numeric, Decimals: 2},
			{Name: "Sammelbetrag Teil 3", Pos: 71, Len: 14, Kind: catalog.Numeric, Decimals: 2},
		}},
	}
	for _, tt := range tests {
		l := find(t, data, tt.recordType, "051", "1")
		if got := fieldsAt(l, tt.want[0].Pos, tt.want[2].Pos); !slices.Equal(got, tt.want) {
			t.Errorf("%s: fields = %+v, want %+v", tt.recordType, got, tt.want)
		}
	}
}

func TestSupplementEvidenceOfCollectiveAmountsRemovedFailsAsS7(t *testing.T) {
	amount := func(pos, length int, remark string) special {
		return special{pos: pos, length: length, name: "Betrag", remark: remark}
	}
	const (
		whole   = "Teil 1 = A (9 Stellen), Teil 2 = B (9 Stellen), Teil 3 = C (9 Stellen)"
		decimal = "Teil 1 = A (12,2 Stellen), Teil 2 = B (12,2 Stellen), Teil 3 = C (12,2 Stellen)"
	)
	tests := []struct {
		name  string
		part  Part
		where string
	}{
		{"0220: remark no longer says Teil 3", partAt("0220", "051", "", "1", amount(73, 27, "Teil 1 = A (9 Stellen), Teil 2 = B (9 Stellen)")), "part 0220.051/1, position 73"},
		{"0220: remark no longer says 9 Stellen", partAt("0220", "051", "", "1", amount(73, 27, "Teil 1 = A, Teil 2 = B, Teil 3 = C")), "part 0220.051/1, position 73"},
		{"0220: field has another length", partAt("0220", "051", "", "1", amount(73, 9, whole)), "part 0220.051/1, position 73"},
		{"0220: field moved", partAt("0220", "051", "", "1", amount(74, 27, whole)), "part 0220.051/1, position 73"},
		{"0221: remark no longer says Teil 3", partAt("0221", "051", "", "1", amount(43, 42, "Teil 1 = A (12,2 Stellen), Teil 2 = B (12,2 Stellen)")), "part 0221.051/1, position 43"},
		{"0221: remark no longer says 12,2 Stellen", partAt("0221", "051", "", "1", amount(43, 42, "Teil 1 = A, Teil 2 = B, Teil 3 = C")), "part 0221.051/1, position 43"},
		{"0221: remark names the digits of the other part", partAt("0221", "051", "", "1", amount(43, 42, whole)), "part 0221.051/1, position 43"},
		{"0221: field has another length", partAt("0221", "051", "", "1", amount(43, 27, decimal)), "part 0221.051/1, position 43"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Both parts are there, so that the rule of the other part is used
			// and only the changed one can fail.
			parts := []Part{
				partAt("0220", "051", "", "1", amount(73, 27, whole)),
				partAt("0221", "051", "", "1", amount(43, 42, decimal)),
			}
			for i := range parts {
				if parts[i].RecordType == tt.part.RecordType {
					parts[i] = tt.part
				}
			}
			s := &supplements{splits: newSupplements().splits}
			_, err := build(Description{Parts: parts}, s)
			var se *SupplementError
			if !errors.As(err, &se) || se.ID != "S7" || se.Where != tt.where {
				t.Errorf("err = %v, want S7 at %s", err, tt.where)
			}
		})
	}
}

// The header writes the period as one numeric field of 16 bytes: two dates of 8, each readable.
func TestSupplementSplitsThePeriodOfTheHeaderIntoTwoDates(t *testing.T) {
	data, err := Build(fullDescription())
	if err != nil {
		t.Fatal(err)
	}
	want := []catalog.Field{
		{Name: "Zeitraum vom", Pos: 70, Len: 8, Kind: catalog.Date},
		{Name: "Zeitraum bis", Pos: 78, Len: 8, Kind: catalog.Date},
	}
	if got := fieldsAt(find(t, data, "0001", "", "1"), 70, 85); !slices.Equal(got, want) {
		t.Errorf("fields = %+v, want %+v", got, want)
	}
}

// The row of S12 checks that the gap is still there: the field of 16 at 70 with its name and its
// remark. A page that already has two fields, or says something else, fails.
func TestSupplementEvidenceOfThePeriodRemovedFailsAsS12(t *testing.T) {
	const name, remark = "Erstellungs-Datum- Zeitraum vom- Zeitraum bis", "Tag/Monat/Jahr (TTMMJJJJ), 2 * 8 Byte"
	tests := map[string]Part{
		"remark no longer says 2 * 8 Byte": partAt("0001", "", "", "1", special{pos: 70, length: 16, name: name, remark: "Tag/Monat/Jahr (TTMMJJJJ)"}),
		"remark no longer names the form":  partAt("0001", "", "", "1", special{pos: 70, length: 16, name: name, remark: "2 * 8 Byte"}),
		"field has another name":           partAt("0001", "", "", "1", special{pos: 70, length: 16, name: "Zeitraum", remark: remark}),
		"the page already has 8 bytes":     partAt("0001", "", "", "1", special{pos: 70, length: 8, name: name, remark: remark}, special{pos: 78, length: 8, name: "Zeitraum bis"}),
		"field moved":                      partAt("0001", "", "", "1", special{pos: 71, length: 16, name: name, remark: remark}),
	}
	for label, p := range tests {
		t.Run(label, func(t *testing.T) {
			var rule splitRule
			for _, r := range newSupplements().splits {
				if r.supplement() == "S12" {
					rule = r
				}
			}
			_, err := build(Description{Parts: []Part{p}}, &supplements{splits: []splitRule{rule}})
			var se *SupplementError
			if !errors.As(err, &se) || se.ID != "S12" || !strings.HasSuffix(se.Where, "position 70") {
				t.Errorf("err = %v, want S12 at position 70 of 0001/1", err)
			}
		})
	}
}

func TestSupplementThePeriodWithoutItsPartFailsAsS12(t *testing.T) {
	d := fullDescription()
	d.Parts = slices.DeleteFunc(d.Parts, func(p Part) bool { return p.RecordType == "0001" })
	_, err := Build(d)
	var se *SupplementError
	if !errors.As(err, &se) || se.ID != "S12" {
		t.Errorf("err = %v, want S12", err)
	}
}

func TestSupplementCollectiveAmountWithoutItsPartFailsAsS7(t *testing.T) {
	d := fullDescription()
	d.Parts = slices.DeleteFunc(d.Parts, func(p Part) bool { return p.RecordType == "0221" && p.Line == "051" })
	_, err := Build(d)
	var se *SupplementError
	if !errors.As(err, &se) || se.ID != "S7" || se.Where != "part 0221.051/1" {
		t.Errorf("err = %v, want S7 at part 0221.051/1", err)
	}
}

func TestSupplementDecimalsWithoutNoteAreSetOnTheFieldOnly(t *testing.T) {
	rule := decimalRule{
		recordType: "0900", part: "1",
		evidence: fieldEvidence{pos: 20, length: 5, name: "Satz"},
		decimals: 2,
	}
	p := partAt("0900", "", "", "1",
		special{pos: 20, length: 5, name: "Satz"}, special{pos: 30, length: 5, name: "Satz"})
	for i := range p.Fields {
		if p.Fields[i].Name == "Satz" {
			p.Fields[i].Kind = catalog.Numeric
		}
	}
	data, err := build(Description{Parts: []Part{p}}, &supplements{decimals: []decimalRule{rule}})
	if err != nil {
		t.Fatal(err)
	}
	l := data.Layouts[0]
	if got := fieldsAt(l, 20, 20)[0].Decimals; got != 2 {
		t.Errorf("decimals at 20 = %d, want 2", got)
	}
	if got := fieldsAt(l, 30, 30)[0].Decimals; got != 0 {
		t.Errorf("decimals at 30 = %d, want 0: the rule names one position", got)
	}
}

// The pages of release 2005 state two decimals ("(10,2 Stellen)") for 15
// amounts in currency units; the pages of 2007 to 2023 state none
// ("(12,0 Stellen)") for the same version of the page. A catalog has one layout per
// version, so the row makes the page of 2005 read as the later ones: the field
// must state exactly the decimals of 2005, and has the decimals of the row.
func TestSupplementDecimalRowSupersedesTheStatementOfRelease2005(t *testing.T) {
	rule := decimalRule{
		recordType: "0900", part: "1", evidence: fieldEvidence{pos: 20, length: 12, name: "Summe", remark: []string{"(10,2 Stellen)"}},
		supersedes: true, was: 2, scope: only2005,
	}
	tests := []struct {
		name     string
		release  string
		decimals int
		wantErr  bool
	}{
		{"pages state 2", "2005-02-16", 2, false},
		{"pages state none: the statement is gone", "2005-02-16", 0, true},
		{"pages state 1", "2005-02-16", 1, true},
		{"another release is not looked at", "2007-05-15", 2, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := partAt("0900", "", "", "1", special{pos: 20, length: 12, name: "Summe", remark: "Summe (10,2 Stellen)"})
			for i := range p.Fields {
				if p.Fields[i].Pos == 20 {
					p.Fields[i].Kind, p.Fields[i].Decimals = catalog.Numeric, tt.decimals
				}
			}
			data, err := build(Description{Release: tt.release, Parts: []Part{p}}, &supplements{decimals: []decimalRule{rule}})
			var se *SupplementError
			if tt.wantErr != errors.As(err, &se) || (se != nil && se.ID != "S8") {
				t.Fatalf("err = %v, want an S8 error: %t", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			want := 0
			if tt.release != "2005-02-16" {
				want = tt.decimals // not looked at: the field is read as it is
			}
			if got := fieldsAt(data.Layouts[0], 20, 20)[0].Decimals; got != want {
				t.Errorf("decimals = %d, want %d", got, want)
			}
		})
	}
}

func TestSupplementDecimalsEvidenceRemovedFailsAsS8(t *testing.T) {
	rule := decimalRule{recordType: "0900", part: "1", evidence: fieldEvidence{pos: 20, length: 5, name: "Satz"}, decimals: 2}
	tests := []struct {
		name string
		part Part
	}{
		{"name changed", partAt("0900", "", "", "1", special{pos: 20, length: 5, name: "Anderes"})},
		{"length changed", partAt("0900", "", "", "1", special{pos: 20, length: 6, name: "Satz"})},
		{"moved", partAt("0900", "", "", "1", special{pos: 21, length: 5, name: "Satz"})},
		{"part is gone", partAt("0901", "", "", "1", special{pos: 20, length: 5, name: "Satz"})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := build(Description{Parts: []Part{tt.part}}, &supplements{decimals: []decimalRule{rule}})
			var se *SupplementError
			if !errors.As(err, &se) || se.ID != "S8" {
				t.Errorf("err = %v, want S8", err)
			}
		})
	}
}

// The table of S8 is checked row by row: each row needs its own evidence.
func TestSupplementDecimalRowsEachNeedTheirEvidence(t *testing.T) {
	rules := s8Rules()
	if len(rules) != 75 {
		t.Fatalf("S8 has %d rows, want 75 (3 motor deductibles read as whole units; 32 gaps: 28 fields without a statement and 4 that refer to one; 3 rows that confirm what a page states; 1 for a dispute of the page of 2013; 21 for what the pages of 2005 state; 15 for what 2005 states and 2007 to 2023 do not)", len(rules))
	}
	for _, r := range rules {
		changes := map[string]func(f *Field){
			"name": func(f *Field) { f.Name = "Anderes Feld" },
		}
		changes["decimals"] = func(f *Field) { f.Decimals = r.decimals + 1 }
		if r.disputed {
			// a decision of a dispute does not read the decimals of the pages: its evidence is the dispute
			changes["decimals"] = func(f *Field) { f.DecimalsDisputed = false }
		}
		for i := range r.evidence.remark {
			changes[fmt.Sprintf("remark phrase %d", i+1)] = func(f *Field) { f.Remark = "Etwas anderes" }
		}
		for what, change := range changes {
			t.Run(fmt.Sprintf("%s: %s", r.key(), what), func(t *testing.T) {
				d := fullDescription()
				if len(r.scope) > 0 {
					d = inRelease(d, r.scope[0])
				}
				var field *Field
				for i := range d.Parts {
					p := &d.Parts[i]
					if p.RecordType != r.recordType || p.Line != r.line || p.Subtype != r.subtype || p.Number != r.part {
						continue
					}
					for j := range p.Fields {
						if p.Fields[j].Pos == r.evidence.pos {
							field = &p.Fields[j]
						}
					}
				}
				if field == nil {
					t.Fatal("the invented description has no part for the row")
				}
				change(field)
				_, err := Build(d)
				var se *SupplementError
				if !errors.As(err, &se) {
					t.Fatalf("err = %v, want a SupplementError", err)
				}
				if se.ID != "S8" || !strings.Contains(se.Where, fmt.Sprintf("position %d", r.evidence.pos)) {
					t.Errorf("err = %v, want S8 at position %d", err, r.evidence.pos)
				}
			})
		}
	}
}

// The places of a row are what its length leaves after the whole digits, and a
// phrase "(a,b)" of the page says so.
func TestSupplementDecimalRowsAgreeWithTheirPhrases(t *testing.T) {
	statement := regexp.MustCompile(`^\((\d+),(\d+)(?: Stellen)?\)$`)
	seen := map[string]bool{}
	for _, r := range s8Rules() {
		if seen[r.key()] {
			t.Errorf("row %s twice", r.key())
		}
		seen[r.key()] = true
		if r.decimals < 0 || (r.decimals == 0 && !r.confirms && !r.supersedes && !r.unstated) || r.decimals >= r.evidence.length {
			t.Errorf("row %s: %d decimals in %d bytes", r.key(), r.decimals, r.evidence.length)
		}
		for _, phrase := range r.evidence.remark {
			m := statement.FindStringSubmatch(phrase)
			if m == nil {
				continue
			}
			whole, _ := strconv.Atoi(m[1])
			places, _ := strconv.Atoi(m[2])
			stated := r.decimals
			if r.supersedes {
				stated = r.was // the row reads other places than the phrase states
			}
			if places != stated || whole+places != r.evidence.length {
				t.Errorf("row %s: the page states (%s,%s) for %d bytes, the row says %d decimals", r.key(), m[1], m[2], r.evidence.length, stated)
			}
		}
	}
}

// S8 fills a gap. A page that now states the places, or a field that is no
// number, means the gap is gone: that is an error, never a silent overwrite.
func TestSupplementDecimalsFailWhenThePageNoLongerHasTheGap(t *testing.T) {
	rule := decimalRule{recordType: "0900", part: "1", evidence: fieldEvidence{pos: 20, length: 5, name: "Satz"}, decimals: 2}
	tests := []struct {
		name  string
		field func(f *Field)
	}{
		{"the page states other decimals", func(f *Field) { f.Kind, f.Decimals = catalog.Numeric, 3 }},
		{"the field is a text", func(f *Field) { f.Kind = catalog.Alphanumeric }},
		{"the field is a date", func(f *Field) { f.Kind = catalog.Date }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := partAt("0900", "", "", "1", special{pos: 20, length: 5, name: "Satz"})
			for i := range p.Fields {
				if p.Fields[i].Name == "Satz" {
					tt.field(&p.Fields[i])
				}
			}
			_, err := build(Description{Parts: []Part{p}}, &supplements{decimals: []decimalRule{rule}})
			var se *SupplementError
			if !errors.As(err, &se) || se.ID != "S8" || !strings.Contains(se.Where, "position 20") {
				t.Errorf("err = %v, want S8 at position 20", err)
			}
		})
	}
}

// A row that confirms a page: the pages must state exactly the decimals.
func TestSupplementDecimalConfirmationWantsExactlyWhatThePagesState(t *testing.T) {
	rule := decimalRule{recordType: "0900", part: "1", evidence: fieldEvidence{pos: 20, length: 5, name: "Satz"}, decimals: 1, confirms: true}
	tests := []struct {
		name     string
		decimals int
		wantErr  bool
	}{
		{"pages state it", 1, false},
		{"pages state nothing", 0, true},
		{"pages state another", 2, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := partAt("0900", "", "", "1", special{pos: 20, length: 5, name: "Satz"})
			for i := range p.Fields {
				if p.Fields[i].Name == "Satz" {
					p.Fields[i].Kind, p.Fields[i].Decimals = catalog.Numeric, tt.decimals
				}
			}
			data, err := build(Description{Parts: []Part{p}}, &supplements{decimals: []decimalRule{rule}})
			var se *SupplementError
			if tt.wantErr != errors.As(err, &se) || (se != nil && se.ID != "S8") {
				t.Fatalf("err = %v, want an S8 error: %t", err, tt.wantErr)
			}
			if err == nil {
				if got := fieldsAt(data.Layouts[0], 20, 20)[0].Decimals; got != 1 {
					t.Errorf("decimals = %d, want 1", got)
				}
			}
		})
	}
}

// The four numbers whose decimal places no page states are the rows of the
// group "unstated": the field has no decimals and carries DecimalsUnstated.
func TestSupplementDecimalRowsNameWhatIsUnstated(t *testing.T) {
	var unstated []string
	for _, r := range slices.Concat(s8Rules(), newStatementSupplements().decimals) {
		if r.unstated {
			unstated = append(unstated, fmt.Sprintf("%s.%s/%s@%d %s", r.recordType, r.line, r.part, r.evidence.pos, r.evidence.name))
			if r.decimals != 0 || r.confirms || r.supersedes || r.disputed {
				t.Errorf("row %s: an unstated row has no decimals and decides nothing else: %+v", r.key(), r)
			}
		}
	}
	want := []string{
		"0220.684/2@197 Versicherungssumme in WE",
		"0220.010/3@105 Anteil an den Bewertungsreserven", "0220.010/3@210 Anteil an den Bewertungsreserven", "0220.010/3@107 Anteil an den Bewertungsreserven",
	}
	if !slices.Equal(unstated, want) {
		t.Errorf("unstated rows = %q, want %q", unstated, want)
	}
}

// An unstated row gives the field DecimalsUnstated and no decimals, and says so
// in its note; a page that does state decimals now makes the row an error.
func TestSupplementDecimalsUnstatedMarksTheFieldAndFailsWhenAPageStatesThem(t *testing.T) {
	rule := decimalRule{recordType: "0900", part: "1", evidence: fieldEvidence{pos: 20, length: 14, name: "Summe"}, unstated: true}
	for _, tt := range []struct {
		name     string
		decimals int
		wantErr  bool
	}{{"the page states none", 0, false}, {"the page states 2 now", 2, true}} {
		t.Run(tt.name, func(t *testing.T) {
			p := partAt("0900", "", "", "1", special{pos: 20, length: 14, name: "Summe"})
			for i := range p.Fields {
				if p.Fields[i].Pos == 20 {
					p.Fields[i].Kind, p.Fields[i].Decimals = catalog.Numeric, tt.decimals
				}
			}
			s := &supplements{decimals: []decimalRule{rule}}
			data, err := build(Description{Parts: []Part{p}}, s)
			var se *SupplementError
			if tt.wantErr != errors.As(err, &se) || (se != nil && se.ID != "S8") {
				t.Fatalf("err = %v, want an S8 error: %t", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			f := fieldsAt(data.Layouts[0], 20, 20)[0]
			if f.Decimals != 0 || !f.DecimalsUnstated {
				t.Errorf("field = %+v, want no decimals and DecimalsUnstated", f)
			}
			if len(s.notes) != 1 || !strings.Contains(s.notes[0].Text, "no other page states them") || s.notes[0].Decimals != 0 || !s.notes[0].HasDecimals {
				t.Errorf("notes = %+v, want the one that says no page states the decimals", s.notes)
			}
		})
	}
}

// A source that already states exactly the decimals of the row satisfies S8;
// any other value is an error.
func TestSupplementDecimalsAcceptASourceThatStatesTheSameDecimals(t *testing.T) {
	rule := decimalRule{recordType: "0900", part: "1", evidence: fieldEvidence{pos: 20, length: 5, name: "Satz"}, decimals: 2}
	for _, tt := range []struct {
		decimals int
		wantErr  bool
	}{{0, false}, {2, false}, {1, true}, {3, true}} {
		p := partAt("0900", "", "", "1", special{pos: 20, length: 5, name: "Satz"})
		for i := range p.Fields {
			if p.Fields[i].Name == "Satz" {
				p.Fields[i].Kind, p.Fields[i].Decimals = catalog.Numeric, tt.decimals
			}
		}
		_, err := build(Description{Parts: []Part{p}}, &supplements{decimals: []decimalRule{rule}})
		var se *SupplementError
		if tt.wantErr != errors.As(err, &se) || (se != nil && se.ID != "S8") {
			t.Errorf("source states %d: err = %v, want an S8 error: %t", tt.decimals, err, tt.wantErr)
		}
	}
}

// A row is written for the releases it names. Release 2018 states the places of
// the three totals of 9999 itself ("(12, 2 Stellen)"), so the row for the pages
// of 2023, which dropped the statement, does not apply and its evidence is not
// looked for.
func TestSupplementDecimalRowOfOtherReleasesDoesNotApply(t *testing.T) {
	rule := decimalRule{recordType: "0900", part: "1", evidence: fieldEvidence{pos: 20, length: 5, name: "Satz"}, decimals: 2, scope: scope{"2023-12-01"}}
	tests := []struct {
		name    string
		part    Part
		release string
		wantErr bool
	}{
		{"field gone, other release", partAt("0900", "", "", "1", special{pos: 21, length: 5, name: "Satz"}), "2018-07-01", false},
		{"field gone, its release", partAt("0900", "", "", "1", special{pos: 21, length: 5, name: "Satz"}), "2023-12-01", true},
		{"field gone, no date reads as 2023", partAt("0900", "", "", "1", special{pos: 21, length: 5, name: "Satz"}), "", true},
		{"part gone, other release", partAt("0901", "", "", "1"), "2018-07-01", false},
		{"part gone, its release", partAt("0901", "", "", "1"), "2023-12-01", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := build(Description{Release: tt.release, Parts: []Part{tt.part}}, &supplements{decimals: []decimalRule{rule}})
			var se *SupplementError
			if tt.wantErr != errors.As(err, &se) || (se != nil && se.ID != "S8") {
				t.Errorf("err = %v, want an S8 error: %t", err, tt.wantErr)
			}
		})
	}
}

// "Anteil an den Bewertungsreserven" (three parts of life) is a field of 2018
// and 2023: the pages of 2015 do not have it, so the rows written for it are not
// looked for there (and are, as before, in 2018 and 2023). The row of
// "KFV-Deckungsart" is written for 2015 as well.
func TestSupplementDecimalRowsAreScopedToTheReleasesThatHaveTheField(t *testing.T) {
	var reserves, kfv []decimalRule
	for _, r := range s8Rules() {
		switch r.evidence.name {
		case "Anteil an den Bewertungsreserven":
			reserves = append(reserves, r)
		case "KFV-Deckungsart":
			kfv = append(kfv, r)
		}
	}
	if len(reserves) != 3 || len(kfv) != 1 {
		t.Fatalf("%d rows of the reserves, %d of KFV-Deckungsart; want 3 and 1", len(reserves), len(kfv))
	}
	for _, r := range reserves {
		e := r.evidence
		r.subtype = "" // the subtype is S1's business, not this test's
		gone := partAt(r.recordType, r.line, "", r.part, special{pos: e.pos + 1, length: e.length, name: "Anderes Feld"})
		for release, wantErr := range map[string]bool{"2015-06-01": false, "2018-07-01": true, "2023-12-01": true} {
			_, err := build(Description{Release: release, Parts: []Part{gone}}, &supplements{decimals: []decimalRule{r}})
			var se *SupplementError
			if wantErr != errors.As(err, &se) {
				t.Errorf("row at %d, release %s: err = %v, want an S8 error: %t", e.pos, release, err, wantErr)
			}
		}
	}
	// KFV-Deckungsart: a page that states 2 decimals is refused in 2015 too
	e := kfv[0].evidence
	p := partAt("0220", "052", "", "1", special{pos: e.pos, length: e.length, name: e.name, remark: strings.Join(e.remark, " ")})
	for i := range p.Fields {
		if p.Fields[i].Pos == e.pos {
			p.Fields[i].Kind, p.Fields[i].Decimals = catalog.Numeric, 1
		}
	}
	_, err := build(Description{Release: "2015-06-01", Parts: []Part{p}}, &supplements{decimals: []decimalRule{kfv[0]}})
	var se *SupplementError
	if !errors.As(err, &se) {
		t.Errorf("KFV-Deckungsart with 1 decimal in 2015: err = %v, want an S8 error", err)
	}
}

// The pages give the two bytes of "KFV-Deckungsart" no decimals, in every
// release; the row keeps that reading, and only in the releases it was written for.
func TestSupplementDecimalConfirmationOfNoDecimalsKeepsThePagesReading(t *testing.T) {
	var rule decimalRule
	for _, r := range s8Rules() {
		if r.evidence.name == "KFV-Deckungsart" {
			rule = r
		}
	}
	if !rule.confirms || rule.decimals != 0 || !slices.Equal(rule.scope, scope{"2005-02-16", "2007-05-15", "2009-11-01", "2013-07-01", "2015-06-01", "2018-07-01"}) {
		t.Fatalf("row = %+v, want a confirmation of 0 decimals for the releases 2005, 2007, 2009, 2013, 2015 and 2018", rule)
	}
	tests := []struct {
		name     string
		decimals int
		wantErr  bool
	}{
		{"pages state none", 0, false},
		{"pages state 2", 2, true},
		{"pages state 1", 1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := rule.evidence
			p := partAt("0220", "052", "", "1", special{pos: e.pos, length: e.length, name: e.name, remark: strings.Join(e.remark, " ")})
			for i := range p.Fields {
				if p.Fields[i].Pos == e.pos {
					p.Fields[i].Kind, p.Fields[i].Decimals = catalog.Numeric, tt.decimals
				}
			}
			data, err := build(Description{Release: "2018-07-01", Parts: []Part{p}}, &supplements{decimals: []decimalRule{rule}})
			var se *SupplementError
			if tt.wantErr != errors.As(err, &se) {
				t.Fatalf("err = %v, want an S8 error: %t", err, tt.wantErr)
			}
			if err == nil {
				if got := fieldsAt(data.Layouts[0], e.pos, e.pos)[0].Decimals; got != 0 {
					t.Errorf("decimals = %d, want 0", got)
				}
			}
		})
	}
}

// S9: release 2018 writes the value table of "Pflegegrad benötigt" with the
// names as keys ("Pflegegrad 1 =") and no meaning; the page has no key, so no
// table is found and the field has none. A page that does have a table makes the
// row an error.
func TestSupplementMalformedTableIsNoTable(t *testing.T) {
	entries := func(keys ...string) []catalog.Entry {
		var out []catalog.Entry
		for _, k := range keys {
			out = append(out, catalog.Entry{Key: k})
		}
		return out
	}
	tests := []struct {
		name    string
		entries []catalog.Entry
		release string
		wantErr bool
	}{
		{"pages without a table", nil, "2018-07-01", false},
		{"pages with a table: the gap is gone", entries("1", "2"), "2018-07-01", true},
		{"another release: the row is not looked for", entries("1", "2"), "2023-12-01", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := partAt("0220", "010", "2", "1",
				subtypeField("010", "2"),
				special{pos: 252, length: 1, name: "Pflegegrad benötigt", remark: "Pflegegrad ab dem der Leistungsbezug beginnt; Auszug aus Anlage 80"})
			for i := range p.Fields {
				if p.Fields[i].Pos == 252 {
					p.Fields[i].Entries = tt.entries
				}
			}
			d := Description{Release: tt.release, Parts: []Part{p}}
			data, err := build(d, &supplements{subtypes: newSupplements().subtypes[:1], tableDrops: newSupplements().tableDrops[:1]})
			var se *SupplementError
			if tt.wantErr != errors.As(err, &se) || (se != nil && se.ID != "S9") {
				t.Fatalf("err = %v, want an S9 error: %t", err, tt.wantErr)
			}
			if err == nil && tt.release == "2018-07-01" && len(data.Tables) != 0 {
				t.Errorf("tables = %+v, want none", data.Tables)
			}
		})
	}
}

func TestSupplementMalformedTableEvidenceRemovedFailsAsS9(t *testing.T) {
	for _, change := range []struct {
		name string
		f    func(f *Field)
	}{
		{"name", func(f *Field) { f.Name = "Anderes" }},
		{"remark", func(f *Field) { f.Remark = "Etwas anderes" }},
	} {
		t.Run(change.name, func(t *testing.T) {
			d := fullDescription()
			d.Release = "2018-07-01"
			found := false
			for i := range d.Parts {
				p := &d.Parts[i]
				if p.RecordType == "0220" && p.Line == "010" && p.Subtype == "2" && p.Number == "1" {
					for j := range p.Fields {
						if p.Fields[j].Pos == 252 {
							change.f(&p.Fields[j])
							found = true
						}
					}
				}
			}
			if !found {
				t.Fatal("the fixture has no such field")
			}
			_, err := Build(d)
			var se *SupplementError
			if !errors.As(err, &se) || se.ID != "S9" {
				t.Errorf("err = %v, want S9", err)
			}
		})
	}
}

// The remark of a field can state two different numbers of decimals (the page
// of 0230.140 in 2013 copies the statement of the row above). The page reader
// marks the field disputed instead of choosing; a field nobody decides is an
// error, never a silent 0 or the first number.
func TestSupplementDisputedDecimalsNeedARowThatDecidesThem(t *testing.T) {
	p := partAt("0900", "", "", "1", special{pos: 20, length: 5, name: "Satz"})
	for i := range p.Fields {
		if p.Fields[i].Name == "Satz" {
			p.Fields[i].Kind, p.Fields[i].DecimalsDisputed = catalog.Numeric, true
		}
	}
	_, err := build(Description{Parts: []Part{p}}, &supplements{})
	var se *SupplementError
	if !errors.As(err, &se) || se.ID != "S8" || !strings.Contains(se.Where, "position 20") {
		t.Errorf("err = %v, want S8 at position 20", err)
	}
}

// A row that decides a dispute: the pages must dispute the field.
func TestSupplementDisputedRowDecidesThePages(t *testing.T) {
	rule := decimalRule{recordType: "0900", part: "1", evidence: fieldEvidence{pos: 20, length: 5, name: "Satz"}, decimals: 2, disputed: true}
	tests := []struct {
		name     string
		disputed bool
		decimals int
		wantErr  bool
	}{
		{"pages dispute it", true, 0, false},
		{"pages no longer dispute it", false, 2, true},
		{"pages state nothing", false, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := partAt("0900", "", "", "1", special{pos: 20, length: 5, name: "Satz"})
			for i := range p.Fields {
				if p.Fields[i].Name == "Satz" {
					p.Fields[i].Kind, p.Fields[i].Decimals, p.Fields[i].DecimalsDisputed = catalog.Numeric, tt.decimals, tt.disputed
				}
			}
			data, err := build(Description{Parts: []Part{p}}, &supplements{decimals: []decimalRule{rule}})
			var se *SupplementError
			if tt.wantErr != errors.As(err, &se) || (se != nil && se.ID != "S8") {
				t.Fatalf("err = %v, want an S8 error: %t", err, tt.wantErr)
			}
			if err == nil {
				if got := fieldsAt(data.Layouts[0], 20, 20)[0].Decimals; got != 2 {
					t.Errorf("decimals = %d, want 2", got)
				}
			}
		})
	}
}

// A dispute is decided by the row of its own field only: a row for another
// field of the part leaves it open, and a plain row never decides one.
func TestSupplementDisputedDecimalsAreNotDecidedByOtherRows(t *testing.T) {
	disputed := func() Part {
		p := partAt("0900", "", "", "1", special{pos: 20, length: 5, name: "Satz"}, special{pos: 30, length: 5, name: "Satz"})
		for i := range p.Fields {
			if f := &p.Fields[i]; f.Name == "Satz" {
				f.Kind = catalog.Numeric
				f.DecimalsDisputed = f.Pos == 20
			}
		}
		return p
	}
	other := decimalRule{recordType: "0900", part: "1", evidence: fieldEvidence{pos: 30, length: 5, name: "Satz"}, decimals: 2, disputed: true}
	plain := decimalRule{recordType: "0900", part: "1", evidence: fieldEvidence{pos: 20, length: 5, name: "Satz"}, decimals: 2}
	for name, rule := range map[string]decimalRule{"a row for another field": other, "a row that decides no dispute": plain} {
		_, err := build(Description{Parts: []Part{disputed()}}, &supplements{decimals: []decimalRule{rule}})
		var se *SupplementError
		if !errors.As(err, &se) || se.ID != "S8" {
			t.Errorf("%s: err = %v, want an S8 error", name, err)
		}
	}
}

// The one row that decides a dispute is for the page of 0230.140 in release
// 2013, whose first statement is the one of the page of 2015.
func TestSupplementTheDisputeOfTheRemarkOfBeitragIn2013IsDecidedForTwoDecimals(t *testing.T) {
	var disputed []decimalRule
	for _, r := range s8Rules() {
		if r.disputed {
			disputed = append(disputed, r)
		}
	}
	if len(disputed) != 1 {
		t.Fatalf("%d rows decide a dispute, want 1", len(disputed))
	}
	r := disputed[0]
	if r.recordType != "0230" || r.line != "140" || r.part != "1" || r.evidence.pos != 96 || r.evidence.length != 12 || r.decimals != 2 || !slices.Equal(r.scope, scope{"2013-07-01"}) {
		t.Errorf("row = %+v, want 0230.140/1 at 96, 12 bytes, 2 decimals, for release 2013 only", r)
	}
	// in 2013 the invented page disputes the field and the row decides it; the other releases never have the dispute
	data, err := Build(withSchutzbrief(inRelease(fullDescription(), "2013-07-01")))
	if err != nil {
		t.Fatal(err)
	}
	l := find(t, data, "0230", "140", "1")
	if got := fieldsAt(l, 96, 96)[0].Decimals; got != 2 {
		t.Errorf("decimals = %d, want 2", got)
	}
}

// The fields that release 2009 does not have (a filler stands where the page of
// 2013 has them: the annual pensions and sums of life, the rates of the
// occupational disability, the "Prozentsatz Vorsorgezuschlag" of 0220.020 part
// 3) have their rows from 2013 on: in 2009 the row's evidence is not looked for
// and does not fail, in 2013 and later it does when the field is gone.
func TestSupplementDecimalRowsOfFieldsThatCame2013AreNotReadIn2009(t *testing.T) {
	n := 0
	for _, r := range s8Rules() {
		if !slices.Equal(r.scope, since2013) {
			continue
		}
		n++
		e := r.evidence
		r.subtype = "" // the subtype is S1's business, not this test's
		gone := partAt(r.recordType, r.line, "", r.part, special{pos: e.pos, length: e.length, name: "Leerstellen"})
		for release, wantErr := range map[string]bool{"2009-11-01": false, "2013-07-01": true, "2015-06-01": true, "2018-07-01": true, "2023-12-01": true} {
			_, err := build(Description{Release: release, Parts: []Part{gone}}, &supplements{decimals: []decimalRule{r}})
			var se *SupplementError
			if wantErr != errors.As(err, &se) || (se != nil && se.ID != "S8") {
				t.Errorf("row at %d of %s.%s/%s, release %s: err = %v, want an S8 error: %t", e.pos, r.recordType, r.line, r.part, release, err, wantErr)
			}
		}
	}
	if n != 9 {
		t.Errorf("%d rows of fields that came in 2013, want 9 (8 of life and the Vorsorgezuschlag)", n)
	}
}

// The pages of releases 2005 and 2007 state no decimals for eight rates and
// provisions that the pages of 2009 and later state ("(3,2 Stellen)"; 0100 part 5 is a
// page of 2007 only); the eight rows are looked for in the releases they are written
// for and fail there when the field is gone, and in no other release.
func TestSupplementDecimalRowsOfFieldsThatThePagesOf2005And2007DoNotStateAreNotReadElsewhere(t *testing.T) {
	n := 0
	for _, r := range s8Rules() {
		if !slices.Equal(r.scope, only2007) && !slices.Equal(r.scope, in2005And2007) {
			continue
		}
		n++
		e := r.evidence
		r.subtype = "" // the subtype is S1's business, not this test's
		gone := partAt(r.recordType, r.line, "", r.part, special{pos: e.pos, length: e.length, name: "Anderes Feld"})
		for _, release := range sevenReleases {
			_, err := build(Description{Release: release, Parts: []Part{gone}}, &supplements{decimals: []decimalRule{r}})
			var se *SupplementError
			if want := r.covers(release); want != errors.As(err, &se) || (se != nil && se.ID != "S8") {
				t.Errorf("row at %d of %s.%s/%s, release %s: err = %v, want an S8 error: %t", e.pos, r.recordType, r.line, r.part, release, err, want)
			}
		}
	}
	if n != 8 {
		t.Errorf("%d rows of 2005 and 2007, want 8 (seven of both, one of 2007)", n)
	}
}

// 0220.684 has no page in releases 2005 and 2007: its row is read from 2009 on.
func TestSupplementDecimalRowOfARecordTypeThat2007LacksIsNotReadIn2007(t *testing.T) {
	var rule decimalRule
	for _, r := range s8Rules() {
		if r.recordType == "0220" && r.line == "684" {
			rule = r
		}
	}
	e := rule.evidence
	gone := partAt("0220", "684", "", "2", special{pos: e.pos, length: e.length, name: "Anderes Feld"})
	for _, release := range sevenReleases {
		_, err := build(Description{Release: release, Parts: []Part{gone}}, &supplements{decimals: []decimalRule{rule}})
		var se *SupplementError
		if want := rule.covers(release); want != errors.As(err, &se) || (se != nil && se.ID != "S8") {
			t.Errorf("release %s: err = %v, want an S8 error: %t", release, err, want)
		}
	}
}

// The generated code shows every place a supplement changed what the page says, so the build reports the place exactly:
// the identity of the layout (record type, part, version, hard discriminators), the field by position and name, the release.
func TestBuildNotedReportsWhereASupplementChangedTheDescription(t *testing.T) {
	rule := decimalRule{recordType: "0900", part: "1", evidence: fieldEvidence{pos: 20, length: 5, name: "Satz"}, decimals: 2}
	p := partAt("0900", "", "", "1", special{pos: 20, length: 5, name: "Satz"}, special{pos: 30, length: 5, name: "Satz"})
	for i := range p.Fields {
		if p.Fields[i].Name == "Satz" {
			p.Fields[i].Kind = catalog.Numeric
		}
	}
	p.Version = "1.2"
	s := &supplements{decimals: []decimalRule{rule}}
	data, err := build(Description{Release: "2013-07-01", Parts: []Part{p}}, s)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.notes) != 1 || s.notes[0].Text == "" {
		t.Fatalf("notes = %+v, want one with a text", s.notes)
	}
	n := s.notes[0]
	if n.Pos != 20 || n.Field != "Satz" || n.Release != "2013" || n.ID != "S8" || !n.HasDecimals || n.Decimals != 2 {
		t.Errorf("note = %+v: only the field the rule names is noted, with its name and decimals", n)
	}
	if want := PartIdentity(data.Layouts[0]); n.Layout != want || want == "" {
		t.Errorf("note belongs to %q, want the layout %q", n.Layout, want)
	}
	if len(s.origins) != 1 || s.origins[0].Layout != n.Layout || s.origins[0].Release != "2013" {
		t.Errorf("origins = %+v, want the layout of release 2013", s.origins)
	}
}

// Two subtypes of one part and two versions of one part are different layouts: a note belongs to exactly one of them.
func TestNotesBelongToTheLayoutOfTheirSubtypeAndVersionOnly(t *testing.T) {
	mk := func(version, subtype string) Part {
		p := partAt("0900", "", subtype, "1", special{pos: 20, length: 1, name: "Art", remark: "1 = x 3 = y"})
		p.Version = version
		return p
	}
	s := &supplements{}
	s.subtypes = []subtypeRule{{line: "", evidence: fieldEvidence{pos: 20, length: 1, name: "Art"}, valueForm: "%s ="}}
	a, b := mk("1.1", "1"), mk("1.2", "3")
	data, err := build(Description{Release: "2018-07-01", Parts: []Part{a, b}}, s)
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Layouts) != 2 {
		t.Fatalf("%d layouts", len(data.Layouts))
	}
	ids := map[string]bool{}
	for _, n := range s.notes {
		ids[n.Layout] = true
		if n.ID != "S1" {
			continue
		}
		for _, l := range data.Layouts {
			if PartIdentity(l) == n.Layout && !strings.Contains(n.Text, "values "+l.Discriminators[0].Values[0]+" of this field (subtype "+l.Discriminators[0].Values[0]+" of the page address)") {
				t.Errorf("the note %q is at the layout of subtype %v", n.Text, l.Discriminators[0].Values)
			}
		}
	}
	if len(ids) != 2 || PartIdentity(data.Layouts[0]) == PartIdentity(data.Layouts[1]) {
		t.Errorf("the notes name %d layouts, want 2 different ones", len(ids))
	}
}

// s8Rules are the rows of S8 that name a part and a field and must find them (every group but Y).
func s8Rules() []decimalRule {
	return slices.DeleteFunc(decimalRules(), func(r decimalRule) bool { return r.amount })
}

// The rows of group Y mark amounts, rates and percentages that no page gives decimals: every one is an unstated amount
// without decimals, names a field of a part, and is looked for, not required. 47 fields in 51 rows of the pages (2 of
// them in two releases only), none of them a count, a year or a key.
func TestAmountRowsMarkAmountsWithoutAnyStatement(t *testing.T) {
	n := 0
	seen := map[string]bool{}
	for _, r := range decimalRules() {
		if !r.amount {
			continue
		}
		n++
		if !r.unstated || r.decimals != 0 {
			t.Errorf("row %s %s: an amount row marks the field and gives no decimals", r.key(), r.evidence.name)
		}
		if k := r.key() + r.evidence.name; seen[k] {
			t.Errorf("row %s %s twice", r.key(), r.evidence.name)
		} else {
			seen[k] = true
		}
	}
	if n != 45 {
		t.Errorf("%d amount rows, want 45", n)
	}
}

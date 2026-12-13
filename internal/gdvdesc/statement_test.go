// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"cmp"
	"errors"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

// statementPart is an invented part of a broker statement: the part number at
// 256 and the given fields; the parts 1 of 3500 and 3550 have a second row named
// like the number at 66 (copyAt66), both saying "konstant <number>".
func statementPart(recordType, number string, specials ...special) Part {
	all := append([]special{{pos: 256, length: 1, name: "Satznummer", remark: "Hier konstant " + number}}, specials...)
	slices.SortFunc(all, func(a, b special) int { return cmp.Compare(a.pos, b.pos) })
	p := Part{RecordType: recordType, Number: number, Version: "1.0", Page: "ds" + recordType + ".htm"}
	next := 1
	for _, s := range all {
		if s.pos > next {
			p.Fields = append(p.Fields, Field{Name: "Daten", Kind: catalog.Alphanumeric, Pos: next, Len: s.pos - next})
		}
		f := Field{Name: s.name, Kind: catalog.Alphanumeric, Pos: s.pos, Len: s.length, Remark: s.remark}
		if s.numeric {
			f.Kind = catalog.Numeric
		}
		p.Fields = append(p.Fields, f)
		next = s.pos + s.length
	}
	return p
}

// copyAt66 is the second row named like the part number of 3500 and 3550.
var copyAt66 = special{pos: 66, length: 1, name: "Satznummer", remark: "Hier konstant 1"}

// amount is a numeric field of a statement that its page leaves without decimals.
func amount(pos, length int, name, remark string) special {
	return special{pos: pos, length: length, name: name, remark: remark, numeric: true}
}

// statementDescription is an invented description of the statements in which
// every supplement of the set finds its evidence.
func statementDescription() Description {
	return Description{
		Set:     Statement,
		Release: "2005-02-01",
		Parts: []Part{
			statementPart("3001", "1", special{pos: 168, length: 3, name: "Inkasso Abrechnungssatz Transport Satzart 3450", remark: "Nummer der gelieferten Version"}),
			statementPart("3010", "1"),
			statementPart("3100", "1"),
			statementPart("3400", "1",
				amount(110, 11, "Gesamtbeitrag Netto in Währungseinheiten", "Versicherungsprämie ohne Steuern und Gebühren gemäß Zahlungsweise."),
				amount(139, 11, "Gesamtbeitrag brutto in Währungseinheiten", "Versicherungsprämie einschließlich Steuern und Gebühren gemäß Zahlungsweise.")),
			statementPart("3400", "2", amount(170, 5, "Anteil in %", "(in Verbindung mit dem Feld A, F, B) Prozentualer Zeichnungsanteil")),
			statementPart("3410", "1",
				amount(117, 11, "Prov-Pflicht-Betrag 2 in Währungseinheiten", "Höhe der Provision in % aus dem Beitrag der als Berechnungsgrundlage dient."),
				amount(134, 11, "Teilsparten-Prov-Betrag 2 in Währungseinheiten", "Provisionsbetrag innerhalb eines Versicherungsvertrages"),
				amount(147, 11, "Prov-Pflicht-Betrag 3 in Währungseinheiten", "Höhe der Provision in % aus dem Beitrag der als Berechnungsgrundlage dient."),
				amount(164, 11, "Teilsparten-Prov-Betrag 3 in Währungseinheiten", "Provisionsbetrag innerhalb eines Versicherungsvertrages")),
			statementPart("3500", "1", copyAt66,
				amount(97, 5, "Anteil in %", "(in Verbindung mit dem Feld A, F, B) Prozentualer Zeichnungsanteil"),
				amount(154, 13, "Schadenbearbeitungskosten in Währungseinheiten", "Grundsätzlich sind dies alle Aufwendungen")),
			statementPart("3500", "2"),
			statementPart("3550", "1", copyAt66, amount(182, 6, "Anteil in %", "Anteil in % (Führungs- und Beteiligungs geschäft)")),
			statementPart("3550", "2"),
			statementPart("3999", "1",
				amount(25, 14, "Gesamtbeitrag-Brutto (Inkasso)", "Addition aller „Gesamtbeiträge Brutto“"),
				amount(40, 14, "Gesamtprovisions-Betrag", "Addition aller „Gesamtprovisions-Beträge“"),
				amount(70, 14, "Schadenbearbeitungskosten", "Addition aller „Schadenbearbeitungskosten“")),
		},
		Appendix: []AppendixTable{{Number: 64, Entries: []catalog.Entry{{Key: "A", Text: "invented"}}}},
	}
}

// statementPartOf returns the part of the description.
func statementPartOf(d *Description, recordType, number string) *Part {
	for i := range d.Parts {
		if p := &d.Parts[i]; p.RecordType == recordType && p.Number == number {
			return p
		}
	}
	panic("no part " + recordType + "/" + number)
}

// statementFieldAt returns the field of the part at the position.
func statementFieldAt(p *Part, pos int) *Field {
	for i := range p.Fields {
		if p.Fields[i].Pos == pos {
			return &p.Fields[i]
		}
	}
	panic("no field at " + strconv.Itoa(pos))
}

func TestStatementPartNumberIsAt256AndTheRowAt66IsAWeakCopy(t *testing.T) {
	data, err := Build(statementDescription())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	for _, rt := range []string{"3500", "3550"} {
		l := find(t, data, rt, "", "1")
		want := []catalog.Discriminator{{Pos: 66, Values: []string{"1"}, Weak: true}}
		if l.PartPos != 256 || !reflect.DeepEqual(l.Discriminators, want) {
			t.Errorf("%s/1: part number at %d, discriminators %+v; want 256 and %+v", rt, l.PartPos, l.Discriminators, want)
		}
		if l2 := find(t, data, rt, "", "2"); l2.PartPos != 256 || len(l2.Discriminators) != 0 {
			t.Errorf("%s/2: part number at %d, discriminators %+v; want 256 and none", rt, l2.PartPos, l2.Discriminators)
		}
	}
	if _, err := catalog.New(data); err != nil {
		t.Errorf("catalog.New: %v", err)
	}
}

// failsWith builds the description and wants a SupplementError of the supplement.
func failsWith(t *testing.T, d Description, id string) {
	t.Helper()
	var se *SupplementError
	if _, err := Build(d); !errors.As(err, &se) || se.ID != id {
		t.Errorf("err = %v, want a SupplementError of %s", err, id)
	}
}

// Without its evidence the row must break: a changed page is not read with an
// old decision.
func TestStatementCopyRowBreaksLoudlyWithItsEvidenceRemoved(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Description)
	}{
		{"the copy says another number", func(d *Description) { statementFieldAt(statementPartOf(d, "3500", "1"), 66).Remark = "Hier konstant 2" }},
		{"the copy has another name", func(d *Description) { statementFieldAt(statementPartOf(d, "3550", "1"), 66).Name = "Zähler" }},
		{"the copy has another length", func(d *Description) {
			p := statementPartOf(d, "3550", "1")
			i := slices.IndexFunc(p.Fields, func(f Field) bool { return f.Pos == 66 })
			p.Fields[i].Len, p.Fields[i+1].Pos, p.Fields[i+1].Len = 2, 68, p.Fields[i+1].Len-1
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := statementDescription()
			tt.change(&d)
			failsWith(t, d, "T1")
		})
	}
}

func TestStatementCopyRowIsLookedForInThePartsItIsWrittenFor(t *testing.T) {
	d := statementDescription()
	d.Parts = slices.DeleteFunc(d.Parts, func(p Part) bool { return p.RecordType == "3550" })
	failsWith(t, d, "T1")
}

// Both directions of the set: the rows of the statements are no rows of the
// portfolio, and the portfolio's rows are looked for in no statement.
func TestSetsDoNotReadEachOthersRows(t *testing.T) {
	d := statementDescription()
	d.Set = Portfolio
	if _, err := Build(d); !errors.Is(err, ErrDescription) {
		t.Errorf("statement parts read as the portfolio: err = %v, want two part number fields (ErrDescription)", err)
	}
	// a part of the portfolio that a row of S2 is written for gets no weak
	// discriminator in the statements
	d = statementDescription()
	d.Parts = append(d.Parts, partAt("0220", "030", "", "3", special{pos: 250, length: 1, name: "Satznummernwiederholung"}))
	data, err := Build(d)
	if err != nil {
		t.Fatalf("statements with a part of the portfolio: %v", err)
	}
	if l := find(t, data, "0220", "030", "3"); len(l.Discriminators) != 0 {
		t.Errorf("0220.030/3 has %+v, want no discriminator: S2 is no row of the statements", l.Discriminators)
	}
}

func TestStatementDescriptionDefaultsToItsRelease(t *testing.T) {
	d := statementDescription()
	d.Release = ""
	if _, err := Build(d); err != nil {
		t.Errorf("no release: %v", err)
	}
}

func TestStatementDataHasNoReleaseNoSlotsNoLinesAndNamesItsTables(t *testing.T) {
	d := statementDescription()
	statementPartOf(&d, "3010", "1").Fields[0] = Field{Name: "Art", Kind: catalog.Alphanumeric, Pos: 1, Len: 255, Appendix: 64}
	data, err := Build(d)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(data.Releases) != 0 || len(data.HeaderSlots) != 0 || len(data.LinesOfBusiness) != 0 {
		t.Errorf("releases %d, slots %d, lines %d; want none (the statements enter no release, header or line directory)", len(data.Releases), len(data.HeaderSlots), len(data.LinesOfBusiness))
	}
	if len(data.Tables) != 1 || data.Tables[0].Name != "abrechnung-anlage-64" {
		t.Errorf("tables %+v, want abrechnung-anlage-64", data.Tables)
	}
	if got := find(t, data, "3010", "", "1").Fields[0].Table; got != "abrechnung-anlage-64" {
		t.Errorf("table of the field = %q, want abrechnung-anlage-64", got)
	}
}

func TestStatementDescriptionRefusesALineDirectoryAndSlots(t *testing.T) {
	d := statementDescription()
	d.Lines = []LineEntry{{Code: "010"}}
	if _, err := Build(d); !errors.Is(err, ErrDescription) {
		t.Errorf("lines: err = %v, want ErrDescription", err)
	}
	d = statementDescription()
	d.Slots = []Slot{{Part: "1", Pos: 144}}
	if _, err := Build(d); !errors.Is(err, ErrDescription) {
		t.Errorf("slots: err = %v, want ErrDescription", err)
	}
}

// T2. The pages of the statements leave the decimals of 13 amounts out; the rows
// give them what the pages of the portfolio state for the same fields.
func TestStatementAmountsGetTheDecimalsOfTheSameFieldsOfThePortfolio(t *testing.T) {
	rows := []struct {
		recordType, part string
		pos, decimals    int
	}{
		{"3400", "1", 110, 2},
		{"3400", "1", 139, 2},
		{"3400", "2", 170, 3},
		{"3410", "1", 117, 2},
		{"3410", "1", 134, 2},
		{"3410", "1", 147, 2},
		{"3410", "1", 164, 2},
		{"3500", "1", 97, 3},
		{"3500", "1", 154, 2},
		{"3550", "1", 182, 3},
		{"3999", "1", 25, 2},
		{"3999", "1", 40, 2},
		{"3999", "1", 70, 2},
	}
	data, err := Build(statementDescription())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	for _, r := range rows {
		got := -1
		for _, f := range find(t, data, r.recordType, "", r.part).Fields {
			if f.Pos == r.pos {
				got = f.Decimals
			}
		}
		if got != r.decimals {
			t.Errorf("%s/%s at %d: decimals %d, want %d", r.recordType, r.part, r.pos, got, r.decimals)
		}
		d := statementDescription()
		statementFieldAt(statementPartOf(&d, r.recordType, r.part), r.pos).Name = "Another name"
		failsWith(t, d, "T2")
	}
	if len(rows) != 13 {
		t.Fatalf("the table has %d rows, want the 13 of the plan", len(rows))
	}
}

func TestStatementAmountsAcceptTheDecimalsOfTheRowAndRefuseOthers(t *testing.T) {
	d := statementDescription()
	f := statementFieldAt(statementPartOf(&d, "3400", "1"), 110)
	f.Decimals = 2 // a page states them
	if _, err := Build(d); err != nil {
		t.Errorf("the source states the decimals of the row: %v", err)
	}
	f.Decimals = 3
	failsWith(t, d, "T2")
}

// T3. 3450 is named by a slot of 3001 and described by no page: if a page of it ever appears, the supplement has to be rewritten.
func TestStatementUnpublishedRecordTypeBreaksWhenItsPageAppearsOrItsSlotMoves(t *testing.T) {
	d := statementDescription()
	d.Parts = append(d.Parts, statementPart("3450", "1"))
	failsWith(t, d, "T3")
	d = statementDescription()
	statementFieldAt(statementPartOf(&d, "3001", "1"), 168).Name = "Inkasso Teilsparte Satzart 3410"
	failsWith(t, d, "T3")
	d = statementDescription()
	d.Parts = slices.DeleteFunc(d.Parts, func(p Part) bool { return p.RecordType == "3001" })
	failsWith(t, d, "T3")
}

// The pages and the index of 3100 say version 1.0, and that is the version of
// its layouts, like every other record type of the statements.
func TestStatementVersionOf3100IsTheOneThePagesState(t *testing.T) {
	data, err := Build(statementDescription())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	for _, rt := range []string{"3100", "3010"} {
		if v := find(t, data, rt, "", "1").Version; v != "1.0" {
			t.Errorf("version of %s = %q, want 1.0 of its page", rt, v)
		}
	}
}

// One rule tells the record types of the statements (3001 to 3999) from every other.
func TestIsStatementRecordTypeIsTheFamily3(t *testing.T) {
	for typ, want := range map[string]bool{"3001": true, "3450": true, "3999": true, "0001": false, "0300": false, "9999": false, "": false} {
		if got := IsStatementRecordType(typ); got != want {
			t.Errorf("IsStatementRecordType(%q) = %t, want %t", typ, got, want)
		}
	}
}

// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

func TestBuildFullInventedDescriptionIsAcceptedByCatalogNew(t *testing.T) {
	data, err := Build(fullDescription())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if _, err := catalog.New(data); err != nil {
		t.Errorf("catalog.New: %v", err)
	}
}

// find returns the layout of the part (record type, line, part number and the
// position of its discriminators identify it in the invented description).
func find(t *testing.T, d catalog.Data, recordType, line, part string) catalog.LayoutData {
	t.Helper()
	for i := range d.Layouts {
		if l := &d.Layouts[i]; l.RecordType == recordType && l.LineOfBusiness == line && l.Part == part {
			return *l
		}
	}
	t.Fatalf("no layout %s.%s/%s", recordType, line, part)
	return catalog.LayoutData{}
}

func TestSupplementWeakRepetitionsAndCopiesBecomeWeakDiscriminators(t *testing.T) {
	data, err := Build(fullDescription())
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		recordType, line, part string
		want                   catalog.Discriminator
	}{
		{"0220", "030", "1", catalog.Discriminator{Pos: 250, Values: []string{"1"}, Weak: true}},
		{"0220", "030", "3", catalog.Discriminator{Pos: 250, Values: []string{"3"}, Weak: true}},
		{"0220", "030", "9", catalog.Discriminator{Pos: 250, Values: []string{"9"}, Weak: true}},
		{"0220", "030", "4", catalog.Discriminator{Pos: 249, Values: []string{"4"}, Weak: true}},
		{"0221", "030", "3", catalog.Discriminator{Pos: 250, Values: []string{"3"}, Weak: true}},
		{"0220", "030", "2", catalog.Discriminator{Pos: 256, Values: []string{"X"}, Weak: true}},
		{"0221", "030", "2", catalog.Discriminator{Pos: 256, Values: []string{"X"}, Weak: true}},
		{"0500", "", "1", catalog.Discriminator{Pos: 256, Values: []string{"1"}, Weak: true}},
		{"0220", "140", "2", catalog.Discriminator{Pos: 256, Values: []string{"2"}, Weak: true}},
	}
	for _, tt := range tests {
		got := find(t, data, tt.recordType, tt.line, tt.part).Discriminators
		if !reflect.DeepEqual(got, []catalog.Discriminator{tt.want}) {
			t.Errorf("%s.%s/%s: discriminators = %+v, want %+v", tt.recordType, tt.line, tt.part, got, tt.want)
		}
	}
}

// The repetition of the part number in 0220.030 part 4 sits at 250 in releases
// 2009, 2013 and 2015 (version 2.3 and before) and at 249 since 2018 (2.4); each
// release is read with the row written for it, and a page that has it at the other
// place fails.
func TestSupplementWeakRepetitionOfPart4IsWhereItsReleaseHasIt(t *testing.T) {
	for _, tt := range []struct {
		release string
		at      int
		wantErr bool
	}{
		{"2009-11-01", 250, false},
		{"2009-11-01", 249, true},
		{"2013-07-01", 250, false},
		{"2013-07-01", 249, true},
		{"2015-06-01", 250, false},
		{"2015-06-01", 249, true},
		{"2023-12-01", 249, false},
		{"2023-12-01", 250, true},
	} {
		d := inRelease(fullDescription(), tt.release)
		// the lines of the release: 2013 to 2018 have the text of the Schutzbrief lines
		if tt.release != "2009-11-01" {
			d.Lines = append(d.Lines, LineEntry{Code: "241", Name: "Schutzbriefversicherung", Group: "müsste als Sparte 510 geliefert werden"})
		}
		if tt.release == "2023-12-01" {
			d.Lines[len(d.Lines)-1].Group = groupPrefix + "nach der Satzdefinition vom allgemeinen Satz"
		}
		for i := range d.Parts {
			if p := &d.Parts[i]; p.RecordType == "0220" && p.Line == "030" && p.Number == "4" {
				d.Parts[i] = partAt("0220", "030", "", "4", special{pos: tt.at, length: 1, name: "Satznummernwiederholung"})
			}
		}
		data, err := Build(d)
		var se *SupplementError
		if tt.wantErr != errors.As(err, &se) || (se != nil && se.ID != "S2") {
			t.Errorf("release %s, repetition at %d: err = %v, want an S2 error: %t", tt.release, tt.at, err, tt.wantErr)
			continue
		}
		if err == nil {
			got := find(t, data, "0220", "030", "4").Discriminators
			if len(got) != 1 || got[0].Pos != tt.at || !got[0].Weak {
				t.Errorf("release %s: discriminators = %+v, want a weak one at %d", tt.release, got, tt.at)
			}
		}
	}
}

func TestSupplementSubtypeBecomesStrongDiscriminatorOfItsLine(t *testing.T) {
	data, err := Build(fullDescription())
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		line string
		want catalog.Discriminator
	}{
		{"010", catalog.Discriminator{Pos: 60, Values: []string{"1", "3"}}},
		{"020", catalog.Discriminator{Pos: 48, Values: []string{"1"}}},
		{"580", catalog.Discriminator{Pos: 44, Values: []string{"0", "1"}}},
	} {
		got := find(t, data, "0220", tt.line, "1").Discriminators
		if len(got) != 1 || got[0].Pos != tt.want.Pos || got[0].Weak || !slices.Equal(got[0].Values, tt.want.Values) {
			t.Errorf("line %s: discriminators = %+v, want %+v", tt.line, got, tt.want)
		}
	}
}

func TestSubtypeValuesAreTheDigitsOfTheSubtype(t *testing.T) {
	tests := []struct {
		part Part
		pos  int
		want []string
	}{
		// The forms of the real pages: life lists "<digit> = <meaning>", health
		// and building savings quote the allowed digits; the health field is
		// written "Folge-Nr. zur …" on one page and "Folgenummer zur …" on others.
		{partAt("0220", "010", "13", "1", special{pos: 60, length: 1, name: "Wagnisart", remark: "1 = Kapital 3 = Risiko"}), 60, []string{"1", "3"}},
		{partAt("0220", "020", "1", "1", special{pos: 48, length: 1, name: "Folge-Nr. zur Person", remark: `Generell mit "1" belegt.`}), 48, []string{"1"}},
		{partAt("0220", "020", "2", "1", special{pos: 48, length: 1, name: "Folgenummer zur Person", remark: `Generell mit "2" belegt.`}), 48, []string{"2"}},
		{partAt("0220", "580", "2", "1", special{pos: 44, length: 1, name: "Art", remark: `Nur "2" zulässig. 0 = Antrag 1 = Sparen 2 = Darlehen`}), 44, []string{"2"}},
		{partAt("0220", "580", "01", "1", special{pos: 44, length: 1, name: "Art", remark: `Nur "0" oder "1".`}), 44, []string{"0", "1"}},
	}
	for _, tt := range tests {
		placed, err := place(tt.part)
		if err != nil {
			t.Fatal(err)
		}
		discs, err := newSupplements().discriminators(tt.part, placed)
		if err != nil {
			t.Fatalf("line %s: %v", tt.part.Line, err)
		}
		if len(discs) != 1 || discs[0].Pos != tt.pos || discs[0].Weak || !slices.Equal(discs[0].Values, tt.want) {
			t.Errorf("line %s: discriminators = %+v, want one at %d with %v", tt.part.Line, discs, tt.pos, tt.want)
		}
	}
}

func TestSupplementEvidenceRemovedFailsWithTheNameOfTheSupplement(t *testing.T) {
	mutate := func(recordType, line, number string, change func(p *Part)) func(d *Description) {
		return func(d *Description) {
			for i := range d.Parts {
				p := &d.Parts[i]
				if p.RecordType == recordType && p.Line == line && p.Number == number {
					change(p)
					return
				}
			}
			panic("no such part in the invented description")
		}
	}
	// field returns the field of the part that starts at pos.
	field := func(p *Part, pos int) *Field {
		for i := range p.Fields {
			if p.Fields[i].Pos == pos {
				return &p.Fields[i]
			}
		}
		panic("no field at the position")
	}
	rename := func(pos int, name string) func(p *Part) {
		return func(p *Part) { field(p, pos).Name = name }
	}
	remark := func(pos int, text string) func(p *Part) {
		return func(p *Part) { field(p, pos).Remark = text }
	}
	drop := func(recordType, line, number string) func(d *Description) {
		return func(d *Description) {
			d.Parts = slices.DeleteFunc(d.Parts, func(p Part) bool {
				return p.RecordType == recordType && p.Line == line && p.Number == number
			})
		}
	}
	replace := func(recordType, line, number string, with Part) func(d *Description) {
		return mutate(recordType, line, number, func(p *Part) { *p = with })
	}
	tests := []struct {
		name   string
		id     string
		change func(d *Description)
	}{
		{"S1 life: name of the field", "S1", mutate("0220", "010", "1", rename(60, "Etwas"))},
		{"S1 life: a digit of the subtype missing from the remark", "S1", mutate("0220", "010", "1", remark(60, "1 = Kapital"))},
		{"S1 life: digit only inside another number", "S1", mutate("0220", "010", "1", remark(60, "1 = Kapital 13 = Risiko"))},
		{"S1 life: digit named, but not as a value", "S1", mutate("0220", "010", "1", remark(60, "1 = Kapital, siehe Wagnisart 3"))},
		{"S1 health: digit only unquoted", "S1", replace("0220", "020", "1", partAt("0220", "020", "2", "1", special{pos: 48, length: 1, name: "Folgenummer", remark: `Generell mit "1" belegt, siehe Anlage 2.`}))},
		{"S1 building savings: digits listed, but another one quoted", "S1", mutate("0220", "580", "1", remark(44, `Nur "2" zulässig. 0 = Antrag 1 = Sparen 2 = Darlehen`))},
		{"S1 life: field moved", "S1", replace("0220", "010", "1", partAt("0220", "010", "13", "1", special{pos: 61, length: 1, name: "Wagnisart", remark: "1 = Kapital 3 = Risiko"}))},
		{"S1 health: name of the field", "S1", mutate("0220", "020", "1", rename(48, "Nummer"))},
		{"S1 building savings: name of the field", "S1", mutate("0220", "580", "1", rename(44, "Artikel"))},
		{"S1: every part of life with a subtype is gone", "S1", func(d *Description) {
			d.Parts = slices.DeleteFunc(d.Parts, func(p Part) bool { return p.Line == "010" && p.Subtype != "" })
		}},
		{"S1: a subtype on a line without rule", "S1", mutate("0220", "140", "2", func(p *Part) { p.Subtype = "7" })},
		{"S2: repetition renamed", "S2", mutate("0220", "030", "1", rename(250, "Wiederholung"))},
		{"S2: repetition of part 4 at 250 instead of 249", "S2", replace("0220", "030", "4", partAt("0220", "030", "", "4", special{pos: 250, length: 1, name: "Satznummernwiederholung"}))},
		{"S2: 0221 part 3 is gone", "S2", drop("0221", "030", "3")},
		{"S3: remark lacks the constant", "S3", mutate("0500", "", "1", remark(256, "Kopie."))},
		{"S3: remark has the part number, but not as the constant", "S3", mutate("0500", "", "1", remark(256, "Es gilt 1."))},
		{"S3: the part number elsewhere, the constant without it", "S3", mutate("0500", "", "1", remark(256, "Wie Feld 10 des Teildatensatzes 1. Es ist konstant der Wert einzugeben."))},
		{"S3: remark names another part number", "S3", mutate("0220", "140", "2", remark(256, "Es gilt konstant der Wert 1."))},
		{"S3: copy renamed", "S3", mutate("0220", "140", "2", rename(256, "Kopie"))},
		{"S3: 0500 is gone", "S3", drop("0500", "", "1")},
		{"S4: remark lacks the X", "S4", mutate("0220", "030", "2", remark(256, "Es gilt konstant."))},
		{"S4: field renamed", "S4", mutate("0221", "030", "2", rename(256, "Kennung"))},
		{"S4: 0221 part 2 is gone", "S4", drop("0221", "030", "2")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := fullDescription()
			tt.change(&d)
			_, err := Build(d)
			var se *SupplementError
			if !errors.As(err, &se) {
				t.Fatalf("err = %v, want a SupplementError", err)
			}
			if se.ID != tt.id || !errors.Is(err, ErrSupplement) {
				t.Errorf("err = %v, want supplement %s", err, tt.id)
			}
			if !strings.HasPrefix(err.Error(), "gdvdesc: supplement "+tt.id) {
				t.Errorf("err = %q, want it to start with the supplement", err)
			}
		})
	}
}

func TestSupplementSubtypeMustBeDigits(t *testing.T) {
	d := fullDescription()
	for _, subtype := range []string{"1a", "1:", "1/", "1 "} { // ':' and '/' sit next to '9' and '0'
		d.Parts[0].Subtype = subtype
		_, err := Build(d)
		var se *SupplementError
		if !errors.As(err, &se) || se.ID != "S1" {
			t.Errorf("subtype %q: err = %v, want S1", subtype, err)
		}
	}
}

func TestSupplementErrorsNameThePageOfTheSource(t *testing.T) {
	tests := []struct {
		name, page, want string
		change           func(d *Description, page string)
	}{
		{"S1 on a part", "ds-a", "page ds-a, part 0220.010.1a/1", func(d *Description, page string) {
			d.Parts[0].Page = page
			d.Parts[0].Subtype = "1a"
		}},
		{"S5 on a line", "anl-b", "page anl-b, line 010", func(d *Description, page string) {
			d.Lines[0].Page = page
			d.Lines[0].Group = "Sonderregel"
		}},
		{"S6 on a slot", "ds-c", "page ds-c, slot at position 171 of part 1", func(d *Description, page string) {
			d.Slots[0].Page = page
			d.Slots[0].Heading = "Rechtsschutz"
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := fullDescription()
			tt.change(&d, tt.page)
			_, err := Build(d)
			var se *SupplementError
			if !errors.As(err, &se) || se.Where != tt.want {
				t.Errorf("err = %v, want it at %q", err, tt.want)
			}
		})
	}
}

// Release 2013 names the copies of the part number at 256 like the number
// itself ("Satznummer", "konstant 2"), where 2015 has "Satznummer38": the
// field at the place of a weak discriminator is a copy, not a second part
// number, and each release is read with the rows written for it.
func TestSupplementCopyOfThePartNumberMayBeNamedLikeItInRelease2013(t *testing.T) {
	d := withSchutzbrief(inRelease(fullDescription(), "2013-07-01"))
	data, err := Build(d)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	for _, tt := range []struct{ recordType, line, part string }{{"0500", "", "1"}, {"0220", "140", "2"}} {
		l := find(t, data, tt.recordType, tt.line, tt.part)
		want := []catalog.Discriminator{{Pos: 256, Values: []string{tt.part}, Weak: true}}
		if !reflect.DeepEqual(l.Discriminators, want) || l.PartPos != 5 {
			t.Errorf("%s.%s/%s: part number at %d, discriminators %+v; want 5 and %+v", tt.recordType, tt.line, tt.part, l.PartPos, l.Discriminators, want)
		}
	}
	if _, err := catalog.New(data); err != nil {
		t.Errorf("catalog.New: %v", err)
	}
}

func TestSupplementCopyOfThePartNumberIsReadWithTheRowOfItsRelease(t *testing.T) {
	// the names and remarks of 2013 in 2015, and of 2015 in 2013
	d := inRelease(fullDescription(), "2015-06-01")
	for i := range d.Parts {
		for j := range d.Parts[i].Fields {
			if f := &d.Parts[i].Fields[j]; f.Pos == 256 && f.Name == "Satznummer38" {
				f.Name = "Satznummer"
			}
		}
	}
	if _, err := Build(d); err == nil {
		t.Error("2015 with the name of 2013: no error")
	}
	d = withSchutzbrief(inRelease(fullDescription(), "2013-07-01"))
	for i := range d.Parts {
		for j := range d.Parts[i].Fields {
			if f := &d.Parts[i].Fields[j]; f.Pos == 256 && f.Name == "Satznummer" && d.Parts[i].RecordType == "0220" {
				f.Name = "Satznummer38"
			}
		}
	}
	var se *SupplementError
	if _, err := Build(d); !errors.As(err, &se) || se.ID != "S3" {
		t.Errorf("2013 with the name of 2015: err = %v, want S3", err)
	}
}

// Two fields named like the part number are two part numbers, unless one is
// the copy a weak discriminator stands on.
func TestBuildRefusesTwoPartNumberFieldsWithoutAWeakDiscriminatorAtTheSecond(t *testing.T) {
	p := partAt("0900", "", "", "1", special{pos: 256, length: 1, name: "Satznummer"})
	_, err := build(Description{Parts: []Part{p}}, &supplements{})
	if !errors.Is(err, ErrDescription) {
		t.Errorf("err = %v, want ErrDescription", err)
	}
}

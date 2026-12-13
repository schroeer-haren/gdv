// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

// partOf returns the first part of the record type and line in the description.
func partOf(d Description, recordType, line string) *Part {
	i := slices.IndexFunc(d.Parts, func(p Part) bool { return p.RecordType == recordType && p.Line == line })
	if i < 0 {
		panic("no such part in the fixture")
	}
	return &d.Parts[i]
}

func TestSupplementSlotsGetTheirRecordTypeAndLine(t *testing.T) {
	d := fullDescription()
	got, err := newSupplements().slots(d.Slots, d.Parts)
	if err != nil {
		t.Fatal(err)
	}
	type typeLine struct{ recordType, line string }
	want := []typeLine{
		{"0210", "080"}, // below "Feuer-Industrie/Gewerbliche Sachversicherung"
		{"0210", "170"},
		{"0210", "190"},
		{"0250", "190"}, // not 021X or 022X, but below a known heading
		{"0220", catalog.Fallback},
		{"0210", "010"}, // names its line itself
		{"0300", ""},    // other headings: the slot keeps no line
		{"9999", ""},
		{"0052", ""},
		{"0212", "050"}, // the heading of the application record names motor
		{"0220", "055"}, // named by the title of a page
		{"0230", "050"},
		{"0230", "140"},
		{"0225", "010"},
		{"0230", "010"}, // the headings of part 3 name the line of a record type with several
		{"0222", "030"},
		{"0230", "030"},
	}
	var lines []typeLine
	for _, s := range got {
		lines = append(lines, typeLine{s.RecordType, s.Line})
	}
	if !slices.Equal(lines, want) {
		t.Errorf("slots = %v\nwant    %v", lines, want)
	}
	if got[0].Part != "1" || got[0].Pos != 171 || got[0].Heading != d.Slots[0].Heading {
		t.Errorf("slot = %+v: everything but the line stays", got[0])
	}
}

func TestSupplementSlotsDoNotChangeTheDescription(t *testing.T) {
	d := fullDescription()
	if _, err := newSupplements().slots(d.Slots, d.Parts); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(d.Slots, fixtureSlots()) {
		t.Errorf("slots = %+v, want them unchanged", d.Slots)
	}
}

func TestSupplementSlotEvidenceRemovedFailsAsS6(t *testing.T) {
	slot := func(d *Description, part string, pos int) *Slot {
		i := slices.IndexFunc(d.Slots, func(s Slot) bool { return s.Part == part && s.Pos == pos })
		if i < 0 {
			panic("no such slot in the fixture")
		}
		return &d.Slots[i]
	}
	tests := []struct {
		name    string
		change  func(d *Description)
		where   string
		unknown bool
	}{
		{"a slot of 0210 below an unknown heading", func(d *Description) { slot(d, "1", 171).Heading = "Rechtsschutz" }, "slot at position 171 of part 1", false},
		{"a slot of 0221 without line and heading", func(d *Description) {
			*slot(d, "1", 171) = Slot{Part: "1", Pos: 171, RecordType: "0221"}
		}, "slot at position 171 of part 1", false},
		{"white space only in the heading of 0220", func(d *Description) { slot(d, "1", 201).Heading = "  " }, "slot at position 201 of part 1", false},
		{"the shortened heading of Anlage 1", func(d *Description) { slot(d, "1", 171).Heading = "Feuer-Industrie/Gewerbl. Sachvers" }, "slot at position 171 of part 1", false},
		{"the heading names a line without a page of the record type", func(d *Description) {
			d.Parts = slices.DeleteFunc(d.Parts, func(p Part) bool { return p.RecordType == "0250" })
		}, "slot at position 195 of part 1", false},
		{"the page of 0212 no longer names motor as its line", func(d *Description) {
			p := partOf(*d, "0212", "050")
			i := slices.IndexFunc(p.Fields, func(f Field) bool { return f.Name == "Sparte" })
			p.Fields[i].Remark = "siehe Anlage 1"
		}, "slot at position 216 of part 2", false},
		{"a heading that no slot has any more", func(d *Description) {
			d.Slots = slices.DeleteFunc(d.Slots, func(s Slot) bool { return s.Heading == "Transport" })
		}, "heading 3 of the supplement", false},
		{"no slots at all", func(d *Description) { d.Slots = nil }, "heading 1 of the supplement", false},
		{"a slot named by an unknown text", func(d *Description) { slot(d, "3", 141).Name = "Verbundene Gebäude" }, "slot at position 141 of part 3", true},
		{"a slot named by nothing", func(d *Description) { slot(d, "3", 141).Name = "" }, "slot at position 141 of part 3", true},
		{"the page a named slot means has another title", func(d *Description) { partOf(*d, "0230", "050").Title = "KFZ - Kennzeichen" }, "slot at position 138 of part 3", false},
		{"the page a named slot means is gone", func(d *Description) {
			d.Parts = slices.DeleteFunc(d.Parts, func(p Part) bool { return p.RecordType == "0225" })
		}, "slot at position 144 of part 3", false},
		{"a named slot that is gone", func(d *Description) {
			d.Slots = slices.DeleteFunc(d.Slots, func(s Slot) bool { return s.Name == "Kfz-Baustein" })
		}, "named slot 1 of the supplement", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := fullDescription()
			tt.change(&d)
			_, err := Build(d)
			var se *SupplementError
			if !errors.As(err, &se) || se.ID != "S6" || se.Where != tt.where {
				t.Fatalf("err = %v, want S6 at %s", err, tt.where)
			}
			if errors.Is(err, ErrUnknownText) != tt.unknown {
				t.Errorf("err = %v: errors.Is(ErrUnknownText) = %t, want %t", err, !tt.unknown, tt.unknown)
			}
		})
	}
}

func TestSupplementSlotTextsAreComparedIgnoringWhiteSpace(t *testing.T) {
	d := fullDescription()
	d.Slots[4].Heading = "Nicht einzeln\n  definierte Sparten"
	d.Slots[10].Name = " Kfz-Baustein "
	partOf(d, "0220", "055").Title = "KFZ  -\nBaustein"
	got, err := newSupplements().slots(d.Slots, d.Parts)
	if err != nil {
		t.Fatal(err)
	}
	if got[4].Line != catalog.Fallback || got[10].RecordType != "0220" || got[10].Line != "055" {
		t.Errorf("slots = %+v, %+v", got[4], got[10])
	}
}

// slots2013 are the slots of the fixture as release 2013 writes them: part 3 has
// no heading above the slots of the fund record and of the accident record
// 0230 and 0222, and no slot for 0225.010; the three slots name their record
// type but not the line, which only their text does.
func slots2013() []Slot {
	var out []Slot
	for _, s := range fixtureSlots() {
		if s.Part == "3" && (s.Heading == "Fondsdatensatz - Leben" || s.Heading == "Unfall" || s.Name == "Leben/Rente-Leistungsarten") {
			continue
		}
		out = append(out, s)
	}
	return append(out,
		Slot{Part: "3", Pos: 99, RecordType: "0230", Name: "Fondsdatensatz - Leben 0230"},
		Slot{Part: "3", Pos: 105, RecordType: "0222", Name: "Unfallspezifische Antragsdaten 0222"},
		Slot{Part: "3", Pos: 108, RecordType: "0230", Name: "Unfall Leistungsarten 0230"},
		// a record type without lines needs no line
		Slot{Part: "3", Pos: 96, RecordType: "0392", Name: "eVB-Nummer 0392"},
	)
}

func supplements2013() *supplements {
	s := newSupplements()
	s.release = "2013-07-01"
	return s
}

func TestSupplementSlotsOfRelease2013NameTheirLineByTheirText(t *testing.T) {
	d := fullDescription()
	got, err := supplements2013().slots(slots2013(), d.Parts)
	if err != nil {
		t.Fatal(err)
	}
	lines := map[int]string{}
	for _, s := range got {
		if s.Part == "3" {
			lines[s.Pos] = s.RecordType + "." + s.Line
		}
	}
	want := map[int]string{
		99: "0230.010", 105: "0222.030", 108: "0230.030", 96: "0392.",
		138: "0230.050", 141: "0230.140", // named by the title of their pages, as in every release
	}
	if !maps.Equal(lines, want) {
		t.Errorf("lines of the slots of part 3 = %v, want %v", lines, want)
	}
}

// The rows of S6 that name headings and slots only later releases have are not
// looked for in 2013, and the rows written for 2013 are not looked for in the
// others.
func TestSupplementSlotRowsAreReadInTheReleasesTheyAreWrittenFor(t *testing.T) {
	d := fullDescription()
	// 2013: no slot sits below the headings "Unfall" and "Fondsdatensatz - Leben" and no slot is named
	// "Leben/Rente-Leistungsarten"
	if _, err := supplements2013().slots(slots2013(), d.Parts); err != nil {
		t.Errorf("slots of 2013: %v", err)
	}
	// 2015: the slots of the fixture have them, and no slot has the text of the rows of 2013
	s := newSupplements()
	s.release = "2015-06-01"
	if _, err := s.slots(fixtureSlots(), d.Parts); err != nil {
		t.Errorf("slots of 2015: %v", err)
	}
	// 2013 slots in 2015 fail: the headless slots are no longer the way the pages write them
	s = newSupplements()
	s.release = "2015-06-01"
	if _, err := s.slots(slots2013(), d.Parts); err == nil {
		t.Error("the slots of 2013 are accepted in 2015, want an error: the rows of 2015 find no slot")
	}
}

func TestSupplementSlotOfRelease2013EvidenceRemovedFailsAsS6(t *testing.T) {
	where := "slot at position 99 of part 3"
	tests := []struct {
		name   string
		change func(parts *[]Part, slots *[]Slot)
		where  string
	}{
		{"a text the supplement does not know", func(_ *[]Part, slots *[]Slot) {
			(*slots)[slices.IndexFunc(*slots, func(s Slot) bool { return s.Pos == 99 })].Name = "Fondsdatensatz 0230"
		}, where},
		{"no text at all", func(_ *[]Part, slots *[]Slot) {
			(*slots)[slices.IndexFunc(*slots, func(s Slot) bool { return s.Pos == 99 })].Name = ""
		}, where},
		{"the page of the line is gone", func(parts *[]Part, _ *[]Slot) {
			*parts = slices.DeleteFunc(*parts, func(p Part) bool { return p.RecordType == "0230" && p.Line == "010" })
		}, where},
		{"the text of another record type", func(_ *[]Part, slots *[]Slot) {
			(*slots)[slices.IndexFunc(*slots, func(s Slot) bool { return s.Pos == 99 })].RecordType = "0222"
		}, where},
		{"a slot that has the text no more", func(_ *[]Part, slots *[]Slot) {
			*slots = slices.DeleteFunc(*slots, func(s Slot) bool { return s.Pos == 99 })
		}, "text 1 of the slots without heading in the supplement"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := fullDescription()
			slots := slots2013()
			tt.change(&d.Parts, &slots)
			_, err := supplements2013().slots(slots, d.Parts)
			var se *SupplementError
			if !errors.As(err, &se) || se.ID != "S6" || se.Where != tt.where {
				t.Errorf("err = %v, want S6 at %s", err, tt.where)
			}
		})
	}
}

// A slot below an unknown heading, or below none, that names a record type
// with lines but not the line must fail in every release, 0230 as much as 0210.
func TestSupplementSlotOfARecordTypeWithLinesNeedsItsLineInEveryRelease(t *testing.T) {
	for _, release := range []string{"2013-07-01", "2015-06-01", "2023-12-01"} {
		base := fixtureSlots()
		if release == "2013-07-01" {
			base = slots2013()
		}
		for _, slot := range []Slot{
			{Part: "3", Pos: 150, RecordType: "0230", Name: "Fondsdatensatz 0230", Heading: "Etwas anderes"},
			{Part: "3", Pos: 150, RecordType: "0230", Name: "Etwas anderes 0230"},
		} {
			d := fullDescription()
			s := newSupplements()
			s.release = release
			_, err := s.slots(append(slices.Clone(base), slot), d.Parts)
			var se *SupplementError
			if !errors.As(err, &se) || se.ID != "S6" || se.Where != "slot at position 150 of part 3" {
				t.Errorf("%s, heading %q: err = %v, want S6 at the slot", release, slot.Heading, err)
			}
		}
	}
}

// The text rows of S6 are written for 2013: the same slot without heading in
// 2015 is an error there.
func TestSupplementTextRowOfRelease2013IsNotReadInOtherReleases(t *testing.T) {
	d := fullDescription()
	s := newSupplements()
	s.release = "2015-06-01"
	slot := Slot{Part: "3", Pos: 150, RecordType: "0230", Name: "Fondsdatensatz - Leben 0230"}
	_, err := s.slots(append(fixtureSlots(), slot), d.Parts)
	var se *SupplementError
	if !errors.As(err, &se) || se.ID != "S6" || se.Where != "slot at position 150 of part 3" {
		t.Errorf("err = %v, want S6 at the slot", err)
	}
}

func supplements2009() *supplements {
	s := newSupplements()
	s.release = "2009-11-01"
	return s
}

// Release 2009 writes the slots of part 3 as plain rows like 2013, but has the
// two slots named by their titles (W-AKZ, the linked buildings) only from 2013 on.
func TestSupplementSlotsOfRelease2009NameTheirLineByTheirText(t *testing.T) {
	d := inRelease(fullDescription(), "2009-11-01")
	got, err := supplements2009().slots(d.Slots, d.Parts)
	if err != nil {
		t.Fatal(err)
	}
	lines := map[int]string{}
	for _, s := range got {
		if s.Part == "3" {
			lines[s.Pos] = s.RecordType + "." + s.Line
		}
	}
	want := map[int]string{99: "0230.010", 105: "0222.030", 108: "0230.030", 96: "0392."}
	if !maps.Equal(lines, want) {
		t.Errorf("lines of the slots of part 3 = %v, want %v", lines, want)
	}
}

// The two slots that 2013 added are looked for in 2013 and later, not in 2009: a
// header of 2013 without them is a changed page.
func TestSupplementSlotsNamedByTheirTitleAreReadFrom2013On(t *testing.T) {
	d := inRelease(fullDescription(), "2013-07-01")
	for _, name := range []string{"KFZ - Wechselkennzeichen W-AKZ", "Verbundene Gebäude - Versicherte Sachen und Kosten"} {
		slots := slices.DeleteFunc(slices.Clone(d.Slots), func(s Slot) bool { return s.Name == name })
		_, err := supplements2013().slots(slots, d.Parts)
		var se *SupplementError
		if !errors.As(err, &se) || se.ID != "S6" {
			t.Errorf("2013 without the slot %q: err = %v, want S6", name, err)
		}
		if _, err := supplements2009().slots(slots, d.Parts); err != nil {
			t.Errorf("2009 without the slot %q: %v", name, err)
		}
	}
}

// The text row of the fund record is a row of 2007, 2009 and 2013, and no later
// release has it.
func TestSupplementTextRowsOfRelease2009AreNotReadInLaterReleases(t *testing.T) {
	d := fullDescription()
	slot := Slot{Part: "3", Pos: 150, RecordType: "0230", Name: "Fondsdatensatz - Leben 0230"}
	for release, wantErr := range map[string]bool{"2007-05-15": false, "2009-11-01": false, "2013-07-01": false, "2015-06-01": true, "2018-07-01": true, "2023-12-01": true} {
		s := newSupplements()
		s.release = release
		base := slots2013()
		switch release {
		case "2007-05-15":
			base = inRelease(fullDescription(), release).Slots
		case "2015-06-01", "2018-07-01", "2023-12-01":
			base = fixtureSlots()
		}
		_, err := s.slots(append(slices.Clone(base), slot), d.Parts)
		if (err != nil) != wantErr {
			t.Errorf("release %s: err = %v, want an error: %t", release, err, wantErr)
		}
	}
}

func supplements2007() *supplements {
	s := newSupplements()
	s.release = "2007-05-15"
	return s
}

// Release 2007 has one plain row of part 3 that names a record type with lines
// ("Fondsdatensatz - Leben 0230"); the other two of 2009 and 2013 name the
// accident records 0222.030 and 0230.030, which have no page yet.
func TestSupplementSlotsOfRelease2007NameTheirLineByTheirText(t *testing.T) {
	d := inRelease(fullDescription(), "2007-05-15")
	got, err := supplements2007().slots(d.Slots, d.Parts)
	if err != nil {
		t.Fatal(err)
	}
	lines := map[int]string{}
	for _, s := range got {
		if s.Part == "3" {
			lines[s.Pos] = s.RecordType + "." + s.Line
		}
	}
	if want := map[int]string{99: "0230.010", 96: "0392."}; !maps.Equal(lines, want) {
		t.Errorf("lines of the slots of part 3 = %v, want %v", lines, want)
	}
}

// The two text rows of 2009 and 2013 for the accident records are not rows of
// 2007: a header of 2007 with such a slot fails, one without passes, and the
// same header fails in 2009 and 2013 for want of the two slots.
func TestSupplementTextRowsOf2009And2013AreNotReadIn2007(t *testing.T) {
	d := inRelease(fullDescription(), "2007-05-15")
	for _, text := range []string{"Unfallspezifische Antragsdaten 0222", "Unfall Leistungsarten 0230"} {
		slot := Slot{Part: "3", Pos: 150, RecordType: text[len(text)-4:], Name: text}
		_, err := supplements2007().slots(append(slices.Clone(d.Slots), slot), d.Parts)
		var se *SupplementError
		if !errors.As(err, &se) || se.ID != "S6" || se.Where != "slot at position 150 of part 3" {
			t.Errorf("the slot %q in 2007: err = %v, want S6 at the slot", text, err)
		}
		for _, release := range []string{"2009-11-01", "2013-07-01"} {
			s := newSupplements()
			s.release = release
			_, err := s.slots(d.Slots, d.Parts)
			if !errors.As(err, &se) || se.ID != "S6" {
				t.Errorf("the header of 2007 in %s: err = %v, want S6 for the missing slots", release, err)
			}
		}
	}
}

// SPDX-License-Identifier: MIT

package gdvhtml

import (
	"slices"
	"testing"

	"github.com/schroeer-haren/gdv/internal/gdvdesc"
)

// headerPage is an invented header page: slots for the version of other
// record types below group headings, in three parts.
func headerPage() recordFx {
	slot := func(nr, pos int, name string) row {
		return row{nr, name, "AN", 3, pos, "Nummer der gelieferten Version"}
	}
	return recordFx{
		file: "ds0001.htm", title: "Vorsatz", satzart: "0001", version: "2.5",
		parts: []partFx{
			{number: "1", rows: []any{
				row{1, "Satzart", "N", 4, 1, "konstant 0001"},
				heading("Vorsatz, Adresssatz"),
				slot(2, 5, "- Satzart 0001"),
				heading("Kraftfahrzeug"),
				slot(3, 8, "- Satzart 0210 050"),
				heading("Nicht einzeln definierte Sparten"),
				slot(4, 11, "- Satzart 0210"),
				heading("Kraftfahrzeug-Baustein"),
				slot(5, 14, "- Kfz-Baustein"),
			}},
			{number: "2", rows: []any{
				row{1, "Satzart", "N", 4, 1, "konstant 0001"},
				slot(2, 5, "- Satzart 0211 050"),
			}},
			{number: "3", rows: []any{
				heading("Fondsdatensatz - Leben"),
				slot(1, 5, "- Fondsdatensatz - Leben 0230"),
			}},
		},
	}
}

func TestReadHeaderSlots(t *testing.T) {
	d := mustRead(t, oneRecord(headerPage()))
	want := []gdvdesc.Slot{
		{Part: "1", Pos: 5, RecordType: "0001", Name: "Satzart 0001", Heading: "Vorsatz, Adresssatz", Page: "ds0001.htm"},
		{Part: "1", Pos: 8, RecordType: "0210", Line: "050", Name: "Satzart 0210 050", Heading: "Kraftfahrzeug", Page: "ds0001.htm"},
		{Part: "1", Pos: 11, RecordType: "0210", Name: "Satzart 0210", Heading: "Nicht einzeln definierte Sparten", Page: "ds0001.htm"},
		{Part: "1", Pos: 14, Name: "Kfz-Baustein", Heading: "Kraftfahrzeug-Baustein", Page: "ds0001.htm"},
		// no heading above the slot of part 2: the heading of part 1 does not carry over
		{Part: "2", Pos: 5, RecordType: "0211", Line: "050", Name: "Satzart 0211 050", Page: "ds0001.htm"},
		{Part: "3", Pos: 5, RecordType: "0230", Name: "Fondsdatensatz - Leben 0230", Heading: "Fondsdatensatz - Leben", Page: "ds0001.htm"},
	}
	if !slices.Equal(d.Slots, want) {
		t.Errorf("slots =\n%+v\nwant\n%+v", d.Slots, want)
	}
}

func TestReadSlotRowsAreAlsoFieldsOfTheirPart(t *testing.T) {
	d := mustRead(t, oneRecord(headerPage()))
	var names []string
	for _, f := range d.Parts[0].Fields {
		names = append(names, f.Name)
	}
	want := []string{"Satzart", "Satzart 0001", "Satzart 0210 050", "Satzart 0210", "Kfz-Baustein"}
	if !slices.Equal(names, want) {
		t.Errorf("fields of part 1 = %q, want %q", names, want)
	}
}

func TestReadOnlyTheHeaderPageHasSlots(t *testing.T) {
	p := page()
	p.parts = []partFx{{number: "1", rows: []any{
		row{1, "Satzart", "N", 4, 1, ""},
		heading("Block 1"),
		row{2, "- Steuerart", "AN", 3, 5, ""},
		row{3, "- Satzart 0210 050", "AN", 3, 8, ""},
	}}}
	if d := mustRead(t, oneRecord(p)); len(d.Slots) != 0 {
		t.Errorf("slots = %+v, want none", d.Slots)
	}
}

// Release 2013 writes ten of its slots as plain rows of three bytes, without
// the "- " of a group and without a heading ("Fondsdatensatz - Leben 0230"); a
// row of the header page that is three bytes long is a slot, marked or not.
func TestReadHeaderSlotsAreRowsOfThreeBytesWithOrWithoutTheMarker(t *testing.T) {
	slot := func(nr, pos int, name string) row {
		return row{nr, name, "AN", 3, pos, "Nummer der gelieferten Version"}
	}
	p := headerPage()
	p.parts = []partFx{{number: "3", rows: []any{
		row{1, "Satzart", "N", 4, 1, "konstant 0001"},
		row{2, "Erstellungsdatum", "N", 8, 5, ""},
		slot(3, 13, "Fondsdatensatz - Leben 0230"),
		slot(4, 16, "KFZ - Wechselkennzeichen W-AKZ"),
		heading("Kapitalanlage"),
		slot(5, 19, "- Satzart 0210 560"),
		slot(6, 22, "Satzart 0220 560"),
	}}}
	d := mustRead(t, oneRecord(p))
	want := []gdvdesc.Slot{
		{Part: "3", Pos: 13, RecordType: "0230", Name: "Fondsdatensatz - Leben 0230", Page: "ds0001.htm"},
		{Part: "3", Pos: 16, Name: "KFZ - Wechselkennzeichen W-AKZ", Page: "ds0001.htm"},
		{Part: "3", Pos: 19, RecordType: "0210", Line: "560", Name: "Satzart 0210 560", Heading: "Kapitalanlage", Page: "ds0001.htm"},
		{Part: "3", Pos: 22, RecordType: "0220", Line: "560", Name: "Satzart 0220 560", Heading: "Kapitalanlage", Page: "ds0001.htm"},
	}
	if !slices.Equal(d.Slots, want) {
		t.Errorf("slots =\n%+v\nwant\n%+v", d.Slots, want)
	}
}

func TestReadAFieldOfThreeBytesOfAnotherPageIsNoSlot(t *testing.T) {
	p := page()
	p.parts = []partFx{{number: "1", rows: []any{
		row{1, "Satzart", "N", 4, 1, ""},
		row{2, "Sparte 0210 050", "AN", 3, 5, ""},
	}}}
	if d := mustRead(t, oneRecord(p)); len(d.Slots) != 0 {
		t.Errorf("slots = %+v, want none", d.Slots)
	}
}

// A placeholder of three bytes on the header page is no slot, marked or not
// (one rule, gdvdesc.IsSlot).
func TestReadAPlaceholderOfThreeBytesOnTheHeaderPageIsNoSlot(t *testing.T) {
	p := headerPage()
	p.parts = []partFx{{number: "3", rows: []any{
		row{1, "Satzart", "N", 4, 1, "konstant 0001"},
		heading("Kapitalanlage"),
		row{2, "- Leerstellen", "AN", 3, 5, "Leerstellen Freie Stellen für weitere Belegung"},
		row{3, "Leerstellen", "AN", 3, 8, "Leerstellen Freie Stellen für weitere Belegung"},
		row{4, "- Satzart 0210 560", "AN", 3, 11, ""},
	}}}
	d := mustRead(t, oneRecord(p))
	if len(d.Slots) != 1 || d.Slots[0].Pos != 11 {
		t.Errorf("slots = %+v, want the one at 11", d.Slots)
	}
}

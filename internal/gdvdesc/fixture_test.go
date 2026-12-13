// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"cmp"
	"slices"
	"strings"

	"github.com/schroeer-haren/gdv/catalog"
)

// special is a field of an invented part at a fixed position.
type special struct {
	pos, length int
	name        string
	remark      string
	numeric     bool
}

// partAt builds an invented part of 256 bytes: the part number at position 5
// and the given fields at their positions; everything between is data.
func partAt(recordType, line, subtype, number string, specials ...special) Part {
	all := append([]special{{pos: 5, length: 1, name: "Satznummer"}}, specials...)
	slices.SortFunc(all, func(a, b special) int { return cmp.Compare(a.pos, b.pos) })
	p := Part{RecordType: recordType, Line: line, Subtype: subtype, Number: number}
	next := 1
	for _, s := range all {
		if s.pos > next {
			p.Fields = append(p.Fields, Field{Name: "Daten", Len: s.pos - next})
		}
		f := Field{Name: s.name, Pos: s.pos, Len: s.length, Remark: s.remark}
		if s.numeric {
			f.Kind = catalog.Numeric
		}
		p.Fields = append(p.Fields, f)
		next = s.pos + s.length
	}
	if next <= 256 {
		p.Fields = append(p.Fields, Field{Name: "Leerstellen", Placeholder: true})
	}
	return p
}

// period is the field of the header 0001 that S12 splits into two dates.
var period = special{
	pos: 70, length: 16, name: "Erstellungs-Datum- Zeitraum vom- Zeitraum bis", numeric: true,
	remark: "Tag/Monat/Jahr (TTMMJJJJ), 2 * 8 Byte",
}

// fullDescription is an invented description in which every supplement finds
// its evidence. Every call returns a fresh one, so tests may change it.
func fullDescription() Description {
	repetition := func(pos int) special {
		return special{pos: pos, length: 1, name: "Satznummernwiederholung"}
	}
	kennung := special{pos: 256, length: 1, name: "Zusätzliche Satzkennung", remark: `Es gilt konstant "X".`}
	d := Description{
		Parts: []Part{
			// S1: subtypes
			partAt("0220", "010", "13", "1", special{pos: 60, length: 1, name: "Wagnisart", remark: "1 = Kapital 3 = Risiko"}),
			partAt("0220", "020", "1", "1", special{pos: 48, length: 1, name: "Folge-Nr.", remark: `Generell mit "1" belegt.`}),
			partAt("0220", "580", "01", "1", special{pos: 44, length: 1, name: "Art", remark: `Nur "0" oder "1".`}),
			// S2: repetition of the part number
			partAt("0220", "030", "", "1", repetition(250)),
			partAt("0220", "030", "", "3", repetition(250)),
			partAt("0220", "030", "", "9", repetition(250)),
			partAt("0220", "030", "", "4", repetition(249)),
			partAt("0221", "030", "", "3", repetition(250)),
			// S4: constant letter
			partAt("0220", "030", "", "2", kennung),
			partAt("0221", "030", "", "2", kennung),
			// S7: collective amounts in one field
			partAt("0220", "051", "", "1", special{pos: 73, length: 27, name: "Sammelbetrag", remark: "Teil 1 = A (9 Stellen), Teil 2 = B (9 Stellen), Teil 3 = C (9 Stellen)"}),
			partAt("0221", "051", "", "1", special{pos: 43, length: 42, name: "Sammelbetrag", remark: "Teil 1 = A (12,2 Stellen), Teil 2 = B (12,2 Stellen), Teil 3 = C (12,2 Stellen)"}),
			// S3: copy of the part number
			partAt("0500", "", "", "1", special{pos: 256, length: 1, name: "Satznummer40", remark: "Es gilt konstant der Wert 1."}),
			partAt("0220", "140", "", "2", special{pos: 256, length: 1, name: "Satznummer38", remark: "Es gilt konstant der Wert 2."}),
			// S6: pages that header slots name by their title
			titled(partAt("0220", "055", "", "1"), "KFZ - Baustein"),
			titled(partAt("0230", "050", "", "1"), "KFZ - Wechselkennzeichen W-AKZ"),
			// 0230.140/1, the page that a slot names by its title, is made in decimalParts: a row of S8 is about it
			titled(partAt("0225", "010", "", "1"), "Leben/Rente-Leistungsarten"),
			// S6: pages of the record types and lines that headings name
			partAt("0210", "080", "", "1"),
			partAt("0210", "170", "", "1"),
			partAt("0210", "190", "", "1"),
			partAt("0250", "190", "", "1"),
			partAt("0220", catalog.Fallback, "", "1"),
			partAt("0212", "050", "", "1", special{pos: 11, length: 3, name: "Sparte", remark: "KFZ = 050 siehe Anlage 1"}),
			partAt("0230", "010", "", "1"),
			partAt("0222", "030", "", "1"),
			partAt("0230", "030", "", "1"),
		},
		Lines: fixtureLines(),
		Slots: fixtureSlots(),
	}
	// a part that a row of S8 is about replaces the plain part of the same page
	rowParts := decimalParts()
	d.Parts = slices.DeleteFunc(d.Parts, func(p Part) bool {
		return slices.ContainsFunc(rowParts, func(q Part) bool { return partKey(p) == partKey(q) })
	})
	d.Parts = append(d.Parts, rowParts...)
	// the header: its version is that of the slots
	d.Parts = append(d.Parts, versioned(partAt("0001", "", "", "1", period), "2.5"))
	return d
}

// inRelease sets the release of the description and what differs in the
// invented pages of that release: in 2009, 2013 and 2015 the repetition of part
// 4 of 0220.030 is at 250 (version 2.3 and before), elsewhere at 249. Releases
// 2013 and 2009 are shaped more: see as2013 and as2009.
func inRelease(d Description, release string) Description {
	d.Release = release
	at := 249
	if release == "2015-06-01" || release == "2013-07-01" || release == "2009-11-01" {
		at = 250
	}
	for i := range d.Parts {
		if p := &d.Parts[i]; p.RecordType == "0220" && p.Line == "030" && p.Number == "4" {
			d.Parts[i] = partAt("0220", "030", "", "4", special{pos: at, length: 1, name: "Satznummernwiederholung"})
		}
	}
	switch release {
	case "2013-07-01":
		as2013(&d)
	case "2009-11-01":
		as2009(&d)
	case "2007-05-15":
		as2007(&d)
	case "2005-02-16":
		as2005(&d)
	}
	return d
}

// as2009 shapes the invented description like the pages of release 2009: where
// 2013 and later have the copy of the part number at 256 the pages have a filler,
// the slots of part 3 sit under no heading and lack the two that 2013 added, and
// the column "Gruppe" of the directory is empty for the lines that use their
// own pages and the lines that only 2009 lists.
func as2009(d *Description) {
	d.Parts = slices.Clone(d.Parts) // the description may be shared with the other releases of a test
	for i := range d.Parts {
		if p := &d.Parts[i]; (p.RecordType == "0500" && p.Number == "1") || (p.RecordType == "0220" && p.Line == "140" && p.Number == "2") {
			*p = partAt(p.RecordType, p.Line, p.Subtype, p.Number)
		}
	}
	d.Slots = slices.DeleteFunc(slots2013(), func(s Slot) bool {
		return s.Name == "KFZ - Wechselkennzeichen W-AKZ" || s.Name == "Verbundene Gebäude - Versicherte Sachen und Kosten"
	})
	d.Lines = lines2009()
}

// as2007 shapes the invented description like the pages of release 2007: as
// 2009, and no part 4 of the accident record 0220.030, no record type 0220.684,
// no slot for the two accident records 0222.030 and 0230.030 (their pages came
// later), and no text in the column "Gruppe" for any line.
func as2007(d *Description) {
	as2009(d)
	d.Parts = slices.DeleteFunc(d.Parts, func(p Part) bool {
		return p.RecordType == "0220" && (p.Line == "030" && p.Number == "4" || p.Line == "684")
	})
	d.Slots = slices.DeleteFunc(slices.Clone(d.Slots), func(s Slot) bool {
		return s.Name == "Unfallspezifische Antragsdaten 0222" || s.Name == "Unfall Leistungsarten 0230"
	})
	d.Lines = lines2007()
	// S13: the page of 0220.070 part 1 links the appendix that explains its two quantities
	quantities := partAt("0220", "070", "", "1",
		special{pos: 185, length: 7, name: "Risikoeinheit-1", remark: "Mengenangabe in Abhängigkeit von Risikogruppe und -art siehe Anlage 34"},
		special{pos: 192, length: 7, name: "Risikoeinheit-2", remark: "Mengenangabe in Abhängigkeit von Risikogruppe und -art siehe Anlage 34"})
	for i := range quantities.Fields {
		if quantities.Fields[i].Pos == 185 || quantities.Fields[i].Pos == 192 {
			quantities.Fields[i].Kind, quantities.Fields[i].Appendix = catalog.Numeric, 34
		}
	}
	d.Parts = append(slices.Clone(d.Parts), quantities)
	d.Appendix = append(slices.Clone(d.Appendix), AppendixTable{Number: 34, Entries: []catalog.Entry{{Key: "03", Text: "121-123"}, {Key: "03", Text: "124-129"}}})
}

// as2005 shapes the invented description like the pages of release 2005: as 2007,
// the slots of part 3 under headings and none of the later ones, the page of 0220.140 part 1 links the appendix of the storm zone that the release
// does not publish, and every line of the directory has a group text.
func as2005(d *Description) {
	as2007(d)
	stormZone := partAt("0220", "140", "", "1", special{pos: 140, length: 1, name: "Sturmzone", remark: "Tarifzonen existieren nur für ED und Sturm. siehe Anlage 22"})
	for i := range stormZone.Fields {
		if stormZone.Fields[i].Pos == 140 {
			stormZone.Fields[i].Kind, stormZone.Fields[i].Appendix = catalog.Numeric, 22
		}
	}
	d.Parts = append(slices.Clone(d.Parts), stormZone)
	// the slots of part 3 are those of later releases: the fund record, the accident
	// records, the two named pages and the plain rows of 2009 to 2013
	d.Slots = slices.DeleteFunc(fixtureSlots(), func(s Slot) bool { return s.Part == "3" })
	d.Lines = lines2005()
}

// lines2005 is a directory as release 2005 writes it: a group text for every line,
// none of them a line or "Nutzung dieser Sparte ...".
func lines2005() []LineEntry {
	return []LineEntry{
		{Code: "051", Name: "Kfz-Haftpflicht", Group: "Kfz"},
		{Code: "060", Name: "Luftfahrtversicherung", Group: "nicht einzeln def. Sparten"},
		{Code: "080", Name: "Feuerversicherung", Group: "Feuer-Industrie/Gewerb. Sachversicherung"},
		{Code: "081", Name: "Feuer-Industrie-Versicherung", Group: "Feuer-Industrie/Gewerb. Sachversicherung"},
		{Code: "172", Name: "Elektronik-Versicherung", Group: "Technische Versicherung"},
		{Code: "550", Name: "Investmentfonds", Group: "Investmentfonds"},
		{Code: "580", Name: "Bausparkassen", Group: "Bausparkassen"},
	}
}

// lines2007 is the directory of lines2009 with the column "Gruppe" empty for
// every line.
func lines2007() []LineEntry {
	out := lines2009()
	for i := range out {
		out[i].Group = ""
	}
	return out
}

// lines2009 is a directory as release 2009 writes it: the texts of three groups
// (the general records, "Feuer-Industrie/Gewerbl. Sachvers", "Technische
// Versicherung"), and no text for the other lines, among them 029 and 041, which
// the later releases do not list, and 180, which has no page.
func lines2009() []LineEntry {
	const by = "Nutzung dieser Sparte nach der Satzdefinition von "
	return []LineEntry{
		{Code: "010", Name: "Lebensversicherung"},
		{Code: "029", Name: "übrige und nicht aufgegliederte Krankenversicherung"},
		{Code: "041", Name: "Privathaftpflichtversicherung"},
		{Code: "060", Name: "Luftfahrt", Group: "Nutzung dieser Sparte nach der Satzdefinition vom allgemeinen Satz"},
		{Code: "080", Name: "Feuerversicherung"},
		{Code: "081", Name: "Feuer-Industrie", Group: by + "Feuer-Industrie/Gewerbl. Sachvers"},
		{Code: "170", Name: "Technische Versicherung"},
		{Code: "172", Name: "Elektronik", Group: by + "Technische Versicherung"},
		{Code: "180", Name: "Einheitsversicherung"},
	}
}

// as2013 shapes the invented description like the pages of release 2013: the
// copies of the part number at 256 are named like the number itself and say
// "konstant" and the number, the slots of part 3 sit under no heading, the
// directory has no lines 560 and 570 but line 290 with two texts, and the one
// field whose remark states two different decimals is disputed.
func as2013(d *Description) {
	d.Parts = slices.Clone(d.Parts) // the description may be shared with the other releases of a test
	for i := range d.Parts {
		p := &d.Parts[i]
		p.Fields = slices.Clone(p.Fields)
		for j := range p.Fields {
			if f := &p.Fields[j]; f.Pos == 256 && (f.Name == "Satznummer40" || f.Name == "Satznummer38") {
				f.Name, f.Remark = "Satznummer", "konstant "+p.Number
			}
		}
		rules := decimalRules()
		for k := range rules {
			r := &rules[k]
			if r.disputed && r.recordType == p.RecordType && r.line == p.Line && r.subtype == p.Subtype && r.part == p.Number {
				for j := range p.Fields {
					if p.Fields[j].Pos == r.evidence.pos {
						p.Fields[j].DecimalsDisputed = true
					}
				}
			}
		}
	}
	d.Lines = slices.DeleteFunc(slices.Clone(d.Lines), func(l LineEntry) bool { return l.Code == "560" || l.Code == "570" })
	d.Lines = append(d.Lines, LineEntry{Code: "290", Name: "sonstige Schadenversicherung", Group: "Nutzung dieser Sparte nach der Satzdefinition vom allgemeinen Satz und Nutzung dieser Sparte nach der Satzdefinition von Technische Versicherung"})
	d.Slots = slots2013()
}

// fixtureLines is a directory of lines of business that uses every group text
// of S5 once, and some twice; the names are those the supplement checks.
func fixtureLines() []LineEntry {
	const by = "Nutzung dieser Sparte nach der Satzdefinition von "
	return []LineEntry{
		{Code: "010", Name: "Lebensversicherung", Group: by + "Leben"},
		{Code: "020", Name: "Krankenversicherung", Group: by + "Kranken"},
		{Code: "030", Name: "Allgemeine Unfallversicherung", Group: by + "Unfall"},
		{Code: "040", Name: "Haftpflichtversicherung", Group: by + "Haftpflicht"},
		{Code: "050", Name: "Kraftfahrtversicherung", Group: by + "Kfz - Fahrzeugdaten"},
		{Code: "051", Name: "Kraftfahrzeug-Haftpflichtversicherung", Group: by + "Kfz - Fahrzeughaftpflicht"},
		{Code: "052", Name: "Fahrzeugvollversicherung", Group: by + "Kfz - Fahrzeugvollkasko"},
		{Code: "053", Name: "Fahrzeugteilversicherung", Group: by + "Kfz - Fahrzeugteil"},
		{Code: "054", Name: "Kraftfahrtunfallversicherung (mit Zusatz)", Group: by + "Kfz - Unfall"},
		{Code: "055", Name: "Kfz-Baustein", Group: by + "Kfz - Baustein"},
		{Code: "059", Name: "Kfz-Gepäck", Group: by + "Kfz - Gepäck"},
		{Code: "060", Name: "Luftfahrt", Group: "Nutzung dieser Sparte nach der Satzdefinition vom allgemeinen Satz"},
		{Code: "070", Name: "Rechtsschutzversicherung", Group: by + "Rechtsschutz"},
		{Code: "080", Name: "Feuerversicherung", Group: by + "Feuer-Industrie/Gewerbl. Sachvers"},
		{Code: "081", Name: "Feuer-Industrie", Group: by + "Feuer-Industrie/Gewerbl. Sachvers"},
		{Code: "110", Name: "Glasversicherung", Group: by + "Glas"},
		{Code: "130", Name: "Verbundene Hausratversicherung", Group: by + "verbundene Hausrat"},
		{Code: "140", Name: "Verbundene Wohngebäudeversicherung", Group: by + "verbundene Gebäude"},
		{Code: "170", Name: "Technische Versicherung", Group: by + "Technische Versicherung"},
		{Code: "172", Name: "Elektronik", Group: "Nutzung dieser\n Sparte nach der  Satzdefinition von Technische Versicherung"},
		{Code: "190", Name: "Transportversicherung", Group: by + "Transport"},
		{Code: "191", Name: "Kasko", Group: by + "Transport"},
		{Code: "200", Name: "Kredit", Group: "Nutzung dieser Sparte ohne Satzarten 021X und 022X"},
		{Code: "510", Name: "Verkehrsservice", Group: by + "Verkehrsservice"},
		{Code: "550", Name: "Investmentfonds", Group: by + "Investmentfonds"},
		{Code: "560", Name: "Kapitalanlagen", Group: by + "Kapitalanlage"},
		{Code: "570", Name: "Baufinanzierungen", Group: by + "Baufinanzierung"},
		{Code: "580", Name: "Bausparkassen", Group: by + "Bausparen"},
		{Code: "600", Name: "Moped", Group: by + "Kfz"},
		{Code: "684", Name: "Tierkranken-Versicherung", Group: by + "Tierkranken"},
	}
}

// decimalParts returns an invented part for every part that a row of S8 is
// about, with the fields of its rows where it says: the rows give position,
// length, name and the phrases of the remark. A part of a line with subtypes
// also needs the field S1 looks for.
func decimalParts() []Part {
	type id struct{ recordType, line, subtype, part string }
	var order []id
	specials := map[id][]special{}
	rules := slices.DeleteFunc(slices.Clone(newSupplements().decimals), func(r decimalRule) bool { return r.amount })
	add := func(k id, e fieldEvidence) {
		if _, ok := specials[k]; !ok {
			order = append(order, k)
			if k.subtype != "" {
				specials[k] = append(specials[k], subtypeField(k.line, k.subtype))
			}
		}
		specials[k] = append(specials[k], special{pos: e.pos, length: e.length, name: e.name, remark: strings.Join(e.remark, " ")})
	}
	for i := range rules {
		add(id{rules[i].recordType, rules[i].line, rules[i].subtype, rules[i].part}, rules[i].evidence)
	}
	// the fields of S9 sit in parts of their own or in those of S8
	drops := newSupplements().tableDrops
	for i := range drops {
		add(id{drops[i].recordType, drops[i].line, drops[i].subtype, drops[i].part}, drops[i].evidence)
	}
	var parts []Part
	for _, k := range order {
		p := partAt(k.recordType, k.line, k.subtype, k.part, specials[k]...)
		for i := range p.Fields {
			if f := &p.Fields[i]; f.Pos != 0 && f.Name != "Satznummer" && f.Name != "Wagnisart" && f.Name != "Folge-Nr." {
				f.Kind = catalog.Numeric
			}
		}
		if k.recordType == "0230" && k.line == "140" {
			p.Title = "Verbundene Gebäude - Versicherte Sachen und Kosten"
		}
		parts = append(parts, p)
	}
	for i := range rules {
		stated := rules[i].decimals
		if rules[i].supersedes {
			stated = rules[i].was
		}
		if (!rules[i].confirms && !rules[i].supersedes) || stated == 0 {
			continue // only the rows that record what a page states
		}
		for j := range parts {
			p := &parts[j]
			if p.RecordType != rules[i].recordType || p.Line != rules[i].line || p.Subtype != rules[i].subtype || p.Number != rules[i].part {
				continue
			}
			for k := range p.Fields {
				if p.Fields[k].Pos == rules[i].evidence.pos {
					p.Fields[k].Decimals = stated
				}
			}
		}
	}
	return parts
}

// subtypeField is the field that S1 looks for in a part of a line with
// subtypes, with the subtype named the way the line names it.
func subtypeField(line, subtype string) special {
	if line == "020" {
		return special{pos: 48, length: 1, name: "Folge-Nr.", remark: `Generell mit "` + subtype + `" belegt.`}
	}
	var remark []string
	for _, digit := range subtype {
		remark = append(remark, string(digit)+" = Wert")
	}
	return special{pos: 60, length: 1, name: "Wagnisart", remark: strings.Join(remark, " ")}
}

// partKey names the page and part of a part.
func partKey(p Part) string { return partID(p) }

func titled(p Part, title string) Part {
	p.Title = title
	return p
}

// versioned sets the version of a part.
func versioned(p Part, version string) Part {
	p.Version = version
	return p
}

// fixtureSlots are header slots of every kind S6 handles. The first is a slot
// of 0210 below a known heading.
func fixtureSlots() []Slot {
	return []Slot{
		{Part: "1", Pos: 171, RecordType: "0210", Heading: "Feuer-Industrie/Gewerbliche Sachversicherung"},
		{Part: "1", Pos: 183, RecordType: "0210", Heading: "Technische Versicherungen"},
		{Part: "1", Pos: 189, RecordType: "0210", Heading: "Transport"},
		{Part: "1", Pos: 195, RecordType: "0250", Heading: "Transport"},
		{Part: "1", Pos: 201, RecordType: "0220", Heading: "Nicht einzeln definierte Sparten"},
		{Part: "1", Pos: 135, RecordType: "0210", Line: "010", Heading: "Leben"},
		{Part: "1", Pos: 210, RecordType: "0300", Heading: "Beteiligungsinformation"},
		{Part: "1", Pos: 225, RecordType: "9999", Heading: "Nachsatz"},
		{Part: "2", Pos: 210, RecordType: "0052"},
		{Part: "2", Pos: 216, RecordType: "0212", Heading: "Allgemeiner Vertragsteil - Antrag"},
		{Part: "1", Pos: 207, Name: "Kfz-Baustein", Heading: "Kraftfahrzeug-Baustein"},
		{Part: "3", Pos: 138, Name: "KFZ - Wechselkennzeichen W-AKZ"},
		{Part: "3", Pos: 141, Name: "Verbundene Gebäude - Versicherte Sachen und Kosten"},
		{Part: "3", Pos: 144, Name: "Leben/Rente-Leistungsarten"},
		{Part: "3", Pos: 99, RecordType: "0230", Heading: "Fondsdatensatz - Leben"},
		{Part: "3", Pos: 105, RecordType: "0222", Heading: "Unfall"},
		{Part: "3", Pos: 108, RecordType: "0230", Heading: "Unfall"},
	}
}

// withSchutzbrief adds the Schutzbrief line 241 with the text of releases 2013
// to 2018, which the description of those releases must carry once.
func withSchutzbrief(d Description) Description {
	d.Lines = append(slices.Clone(d.Lines), LineEntry{Code: "241", Name: "Schutzbriefversicherung", Group: "müsste als Sparte 510 geliefert werden"})
	return d
}

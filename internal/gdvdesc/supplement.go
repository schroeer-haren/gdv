// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv/catalog"
)

// The supplements decide what the sources leave out or get wrong. Each one
// names the page and text it relies on (its evidence), checks that evidence in
// the description, and fails with a SupplementError when it is gone: a changed
// description must not be read with an old decision. Evidence is always a
// position, a length, a field name or a phrase of the remark column; none of
// it is copied into an error.

// ErrSupplement means a supplement did not find the evidence it relies on in
// the description.
var ErrSupplement = errors.New("gdvdesc: supplement does not match the description")

// ErrUnknownText means the description has a text that a supplement maps, but
// not this one: a group text of the line-of-business directory or the name of
// a header slot. It comes wrapped in a SupplementError.
var ErrUnknownText = errors.New("gdvdesc: text unknown to the supplement")

// SupplementError says which supplement failed and where. It never carries
// content of the description.
type SupplementError struct {
	ID     string // "S1" …
	Where  string // part and position, or the table row
	Reason string
	// Err is the more specific cause, such as ErrUnknownText; nil if there is
	// none.
	Err error
}

func (e *SupplementError) Error() string {
	return fmt.Sprintf("gdvdesc: supplement %s (%s): %s", e.ID, e.Where, e.Reason)
}

// onPage names a place for an error: the page first, if the source names one.
func onPage(page, place string) string {
	if page == "" {
		return place
	}
	return "page " + page + ", " + place
}

// inPart names a part, and a position in it unless pos is 0, for an error.
func inPart(p Part, pos int) string {
	place := "part " + partID(p)
	if pos != 0 {
		place += fmt.Sprintf(", position %d", pos)
	}
	return onPage(p.Page, place)
}

// Unwrap makes errors.Is(err, ErrSupplement) true, and errors.Is(err, e.Err).
func (e *SupplementError) Unwrap() []error {
	if e.Err == nil {
		return []error{ErrSupplement}
	}
	return []error{ErrSupplement, e.Err}
}

// fieldEvidence is what a supplement expects to find in the description: a
// field at a position with a length and a name, whose remark says something.
type fieldEvidence struct {
	pos    int
	length int
	name   string
	// prefix accepts a name that merely starts with name.
	prefix bool
	// remark lists phrases the remark column must contain.
	remark []string
}

// check returns "" if the evidence is there, otherwise what is missing, without
// quoting the description.
func (e fieldEvidence) check(fields []placed) string {
	for i := range fields {
		pf := &fields[i]
		if pf.pos != e.pos {
			continue
		}
		switch {
		case pf.length != e.length:
			return "the field has another length"
		case !e.nameMatches(pf.src.Name):
			return "the field has another name"
		}
		for _, phrase := range e.remark {
			if !containsPhrase(pf.src.Remark, phrase) {
				return "the remark no longer says what the supplement relies on"
			}
		}
		return ""
	}
	return "no field starts at the position"
}

func (e fieldEvidence) nameMatches(name string) bool {
	if e.name == "" {
		return true
	}
	name = squash(name)
	if e.prefix {
		return strings.HasPrefix(name, e.name)
	}
	return name == e.name
}

// squash collapses runs of white space; the sources break lines inside words.
func squash(s string) string { return strings.Join(strings.Fields(s), " ") }

// containsPhrase reports whether the text contains the phrase as a whole: a
// phrase that starts or ends with a letter or digit must not be glued to
// another one ("1" is not in "13").
func containsPhrase(text, phrase string) bool {
	text, phrase = squash(text), squash(phrase)
	for from := 0; ; {
		i := strings.Index(text[from:], phrase)
		if i < 0 {
			return false
		}
		start, end := from+i, from+i+len(phrase)
		before, _ := utf8.DecodeLastRuneInString(text[:start])
		after, _ := utf8.DecodeRuneInString(text[end:])
		first, _ := utf8.DecodeRuneInString(phrase)
		last, _ := utf8.DecodeLastRuneInString(phrase)
		if (!isWordRune(first) || !isWordRune(before)) && (!isWordRune(last) || !isWordRune(after)) {
			return true
		}
		from = start + 1
	}
}

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// subtypeRule is S1: the subtype of a part is the set of values of one field.
type subtypeRule struct {
	line     string
	evidence fieldEvidence // the field; its remark must name every digit as a value
	// valueForm is how the remark names a digit as an allowed value (%s is the
	// digit): a bare digit would also be found in a list of every value or in
	// a reference such as "Anlage 2".
	valueForm string
}

// weakRule is S2 to S4: a field that only repeats information is a weak
// discriminator. Its value is the part number, or value if that is set.
type weakRule struct {
	id         string
	recordType string
	line       string
	part       string
	value      string
	// numberAfter, if set, is a phrase the remark must contain followed by the
	// part number.
	numberAfter string
	evidence    fieldEvidence
	scope
}

func (r *weakRule) key() string {
	// rows of one part for different releases are told apart by their releases
	return fmt.Sprintf("%s/%s.%s/%s/%v", r.id, r.recordType, r.line, r.part, []string(r.scope))
}

// defaultRelease is the release the supplements are written for: a description
// without a date of its release is read as this one.
const defaultRelease = "2023-12-01"

// scope lists the releases (ISO dates) a rule is written for; none means all.
type scope []string

// since2013 is the scope of what the releases before 2013 do not have: the
// fields and the texts that 2009 lacks.
var since2013 = scope{"2013-07-01", "2015-06-01", "2018-07-01", "2023-12-01"}

// since2009 is the scope of what release 2007 does not have: the group texts of
// Anlage 1 (its column is empty for every line) and the record type 0220.684.
var since2009 = scope{"2009-11-01", "2013-07-01", "2015-06-01", "2018-07-01", "2023-12-01"}

// from2009to2013 is the scope of the header slots written as plain rows that
// release 2007 lacks.
var from2009to2013 = scope{"2009-11-01", "2013-07-01"}

// from2007to2013 is the scope of the header slot of the fund record, which the
// three oldest releases of the catalog write as a plain row.
var from2007to2013 = scope{"2007-05-15", "2009-11-01", "2013-07-01"}

// before2013 is the scope of the empty column of group texts in Anlage 1.
var before2013 = scope{"2007-05-15", "2009-11-01"}

// only2007 is the scope of what the pages of release 2007 leave out and the
// pages of 2009 state.
var only2007 = scope{"2007-05-15"}

// in2005And2007 is the scope of the eight rows (group V) that the pages of 2005 and
// 2007 leave without decimals and the pages of 2009 state.
var in2005And2007 = scope{"2005-02-16", "2007-05-15"}

// only2005 is the scope of what the pages of release 2005 have and no later
// release: it is the oldest release the catalog reads from pages.
var only2005 = scope{"2005-02-16"}

// covers reports whether the rule applies to the release.
func (sc scope) covers(release string) bool { return len(sc) == 0 || slices.Contains(sc, release) }

// supplements holds the rules and remembers which of them found a part, so that
// a rule without a part is an error too.
type supplements struct {
	subtypes []subtypeRule
	weak     []weakRule
	splits   []splitRule
	decimals []decimalRule
	// tableDrops is S9.
	tableDrops []tableDropRule
	// appendixDrops is S11.
	appendixDrops []appendixDropRule
	groups        []groupRule
	headings      []headingRule
	named         []namedSlotRule
	texts         []textSlotRule
	// unpublished is T3.
	unpublished []unpublishedRule
	used        map[string]bool
	// published holds the numbers of the appendices the description has, and
	// keyLen the length of the longest key of each.
	published map[int]bool
	keyLen    map[int]int
	// measures is S13.
	measures []measureRule
	// pageVersions collects Provenance.PageVersions.
	pageVersions []string
	// release is Description.Release of the build in progress.
	release string
	// notes are the places where a supplement changed what the description says, in the order they were applied; origins say
	// which layout each part of the build became.
	notes   []Note
	origins []Origin
	// cur is the index of the part in the build, which notes made while it is built carry.
	cur int
}

// Note says that a supplement changed or completed what the description says at one place: the generated code
// of package catalog shows it as a comment there, so that the exceptions are documented where they apply.
type Note struct {
	// Layout is the identity (PartIdentity) of the layout the note belongs to: the record type, line, part, version and
	// subtype of the part, so that a note never lands on another version or subtype of the same part.
	Layout string
	// Pos is the position of the field, 0 for the part as a whole; Field is its name in the layout, "" if the
	// supplement makes the fields there (a split).
	Pos   int
	Field string
	// Decimals is what S8 sets, valid if HasDecimals.
	Decimals    int
	HasDecimals bool
	// Release is the year of the release the supplement was applied to.
	Release string
	// ID names the supplement ("S8"); Text says in English what it changed.
	ID, Text string

	index int // the part in the build; the layout is known after the part is built
}

// Origin says that a part of a release became the layout with this identity, and where its page is: the layouts of
// the releases are merged, and the origins keep which releases described a layout.
type Origin struct {
	Layout, Release, Source string
}

// Provenance is what a build knows about where its layouts and their corrections come from.
type Provenance struct {
	Notes   []Note
	Origins []Origin
	// PageVersions is the version of the page each layout of the data was read from, one per layout in order
	// (the version of a layout is that of its record type, the newest of its pages).
	PageVersions []string
}

// note records that the supplement id changed the field at pos of the part being built (pos 0: the part).
func (s *supplements) note(pos int, field, id, text string) {
	s.notes = append(s.notes, Note{Pos: pos, Field: field, Release: s.release[:len("2006")], ID: id, Text: text, index: s.cur})
}

// arrived says that the part i of the build became the layout ld: its notes belong to the layout, and the layout
// has the origin of this release.
func (s *supplements) arrived(i int, ld catalog.LayoutData) {
	id := PartIdentity(ld)
	for k := range s.notes {
		if s.notes[k].index == i {
			s.notes[k].Layout = id
		}
	}
	s.origins = append(s.origins, Origin{Layout: id, Release: s.release[:len("2006")], Source: ld.Source})
}

// nameAt is the name of the field that starts at pos, "" if none does.
func nameAt(fields []placed, pos int) string {
	for i := range fields {
		if fields[i].pos == pos {
			return fields[i].src.Name
		}
	}
	return ""
}

// mark remembers that a rule found a part. The zero value of supplements has
// no rules and is valid.
func (s *supplements) mark(key string) {
	if s.used == nil {
		s.used = map[string]bool{}
	}
	s.used[key] = true
}

// statementRelease is the one release of the broker statements, 01.02.2005; a
// statement description without a date is read as this one.
const statementRelease = "2005-02-01"

// newStatementSupplements returns the supplements of the broker statements. They
// have rows of their own (the T rows) and none of S1 to S11: the rows of the
// portfolio are written for its pages, and one that finds no part of its own is
// an error.
func newStatementSupplements() *supplements {
	s := &supplements{release: statementRelease}
	// T1. The parts 1 of 3500 and 3550 have two rows named "Satznummer", at 66
	// and at 256, both saying "konstant 1"; part 2 of the same pages has its number
	// at 256 only, as has every other numbered part of the statements. The row at
	// 66 is a copy and weak (the portfolio's 0500 has the number at 66 and the copy
	// at 256).
	copyAt66 := func(recordType string) weakRule {
		return weakRule{
			id: "T1", recordType: recordType, part: "1", numberAfter: "konstant",
			evidence: fieldEvidence{pos: 66, length: 1, name: partNumberField},
			scope:    scope{statementRelease},
		}
	}
	s.weak = []weakRule{copyAt66("3500"), copyAt66("3550")}
	// T2. The pages of the statements state no decimals for 13 amounts. Each
	// row rests on the pages of the portfolio of release 2005 (version 1.5 of
	// 0400, 1.1 of 0500), which state them for the same fields:
	//   - 3400 part 1, "Gesamtbeitrag Netto in Währungseinheiten" at 110 and
	//     "Gesamtbeitrag brutto in Währungseinheiten" at 139 (11 bytes): 0400 has the
	//     same names at the same positions and states "(9,2 Stellen)" there, as for its
	//     other amounts of 11 bytes at 122 and 151.
	//   - 3500 part 1, "Schadenbearbeitungskosten in Währungseinheiten" at 154 (13
	//     bytes): 0500 has the same field at the same position and states "(11,2 Stellen)".
	//   - 3999, "Gesamtbeitrag-Brutto (Inkasso)" at 25, "Gesamtprovisions-Betrag" at 40 and
	//     "Schadenbearbeitungskosten" at 70 (14 bytes): the trailer 9999 of release 2005 and
	//     of release 2007 has the same names with 14 bytes (at other positions) and states
	//     "(12, 2 Stellen)" for them.
	//   - "Anteil in %" of 3400 part 2 at 170 and 3500 part 1 at 97 (5 bytes): the same
	//     kind of field of 0200 at 99 and of 0500 at 97 states "(2,3 Stellen)"; 3550 at 182 (6
	//     bytes): 0550 has the field at the same position and states "(3,3 Stellen)".
	//   - the four amounts 2 and 3 of 3410 (11 bytes): the page repeats the definition of the
	//     amounts 1 of the same part, which state "(9,2 Stellen)".
	amount := func(recordType, part string, pos, length, decimals int, name, remark string) decimalRule {
		return decimalRule{
			id: "T2", recordType: recordType, part: part, decimals: decimals, scope: scope{statementRelease},
			evidence: fieldEvidence{pos: pos, length: length, name: name, remark: []string{remark}},
		}
	}
	share := "(in Verbindung mit dem Feld A, F, B)"
	prov, sub := "Höhe der Provision in % aus dem Beitrag", "Provisionsbetrag innerhalb eines Versicherungsvertrages"
	s.decimals = []decimalRule{
		amount("3400", "1", 110, 11, 2, "Gesamtbeitrag Netto in Währungseinheiten", "ohne Steuern und Gebühren"),
		amount("3400", "1", 139, 11, 2, "Gesamtbeitrag brutto in Währungseinheiten", "einschließlich Steuern und Gebühren"),
		amount("3400", "2", 170, 5, 3, "Anteil in %", share),
		amount("3410", "1", 117, 11, 2, "Prov-Pflicht-Betrag 2 in Währungseinheiten", prov),
		amount("3410", "1", 134, 11, 2, "Teilsparten-Prov-Betrag 2 in Währungseinheiten", sub),
		amount("3410", "1", 147, 11, 2, "Prov-Pflicht-Betrag 3 in Währungseinheiten", prov),
		amount("3410", "1", 164, 11, 2, "Teilsparten-Prov-Betrag 3 in Währungseinheiten", sub),
		amount("3500", "1", 97, 5, 3, "Anteil in %", share),
		amount("3500", "1", 154, 13, 2, "Schadenbearbeitungskosten in Währungseinheiten", "Grundsätzlich sind dies alle Aufwendungen"),
		amount("3550", "1", 182, 6, 3, "Anteil in %", "Anteil in % (Führungs- und Beteiligungs geschäft)"),
		amount("3999", "1", 25, 14, 2, "Gesamtbeitrag-Brutto (Inkasso)", "Addition aller „Gesamtbeiträge Brutto“"),
		amount("3999", "1", 40, 14, 2, "Gesamtprovisions-Betrag", "Addition aller „Gesamtprovisions-Beträge“"),
		amount("3999", "1", 70, 14, 2, "Schadenbearbeitungskosten", "Addition aller „Schadenbearbeitungskosten“"),
	}
	// T3. 3001 has a slot for the version of 3450 ("Inkasso Abrechnungssatz
	// Transport"), and no page describes the record. It has no layout, so a 3450
	// record is unknown.
	s.unpublished = []unpublishedRule{{
		recordType: "3450", holder: "3001", part: "1",
		evidence: fieldEvidence{pos: 168, length: 3, name: "Inkasso Abrechnungssatz Transport Satzart 3450", remark: []string{"Nummer der gelieferten Version"}},
	}}
	return s
}

// newSupplements returns the supplements for the release of 2023.
func newSupplements() *supplements {
	s := &supplements{release: defaultRelease}
	// S1. Pages 0220.010.* and 0221.010.* (life, "Wagnisart" at 60),
	// 0220.020.* (health, "Folge-Nr. zur …" or "Folgenummer zur …" at 48) and
	// 0220.580.* (building savings, "Art" at 44) name the subtype in their
	// address; the field at that position holds it. Life lists only the
	// allowed digits ("1 = …"); health ("generell mit "1" belegt") and building
	// savings ("hier nur "0" oder "1" zulässig", followed by a list of every
	// value) quote them.
	s.subtypes = []subtypeRule{
		{line: "010", evidence: fieldEvidence{pos: 60, length: 1, name: "Wagnisart"}, valueForm: "%s ="},
		{line: "020", evidence: fieldEvidence{pos: 48, length: 1, name: "Folge", prefix: true}, valueForm: `"%s"`},
		{line: "580", evidence: fieldEvidence{pos: 44, length: 1, name: "Art"}, valueForm: `"%s"`},
	}
	// S2. Accident parts repeat the part number at the end of the record
	// (remark of 0220.030); part 4 one byte earlier.
	rep := func(rt, part string, pos int) weakRule {
		return weakRule{
			id: "S2", recordType: rt, line: "030", part: part,
			evidence: fieldEvidence{pos: pos, length: 1, name: "Satznummernwiederholung"},
		}
	}
	// part 4 had its repetition at 250 in 2009, 2013 and 2015 (version 2.3 and before) and has it
	// at 249 since 2018 (2.4, which fills the bytes before it with two new fields)
	repAt := func(r weakRule, releases ...string) weakRule { r.scope = releases; return r }
	// S3. Two parts carry a constant copy of their number at 256 ("Es ist
	// konstant der Wert 1 einzugeben").
	copyOf := func(rt, line, part, name string) weakRule {
		return weakRule{
			id: "S3", recordType: rt, line: line, part: part, numberAfter: "konstant der Wert",
			evidence: fieldEvidence{pos: 256, length: 1, name: name},
			scope:    scope{"2015-06-01", "2018-07-01", "2023-12-01"},
		}
	}
	// Release 2013 names the copy "Satznummer" like the number itself and says
	// "konstant 2".
	copy2013 := func(rt, line, part string) weakRule {
		return weakRule{
			id: "S3", recordType: rt, line: line, part: part, numberAfter: "konstant",
			evidence: fieldEvidence{pos: 256, length: 1, name: partNumberField},
			scope:    scope{"2013-07-01"},
		}
	}
	// S4. Part 2 of both accident records ends in a constant "X".
	kennung := func(rt string) weakRule {
		return weakRule{
			id: "S4", recordType: rt, line: "030", part: "2", value: "X",
			evidence: fieldEvidence{pos: 256, length: 1, name: "Zusätzliche Satzkennung", remark: []string{`"X"`}},
		}
	}
	// S7. The page of the motor record 0220.051 part 1 writes the collective
	// amount at 73 as one field of 27 bytes; its remark names "Teil 1" to
	// "Teil 3", each "(9 Stellen)": three whole numbers of 9 digits. The page
	// of 0221.051 part 1 writes 42 bytes at 43, each part "(12,2 Stellen)":
	// three amounts of 14 bytes with 2 decimals. Neither fits an int64 as one
	// number.
	s.splits = []splitRule{
		{recordType: "0220", line: "051", part: "1", pos: 73, count: 3, width: 9, kind: catalog.Numeric, remark: []string{"Teil 3", "(9 Stellen)"}},
		{recordType: "0221", line: "051", part: "1", pos: 43, count: 3, width: 14, decimals: 2, kind: catalog.Numeric, remark: []string{"Teil 3", "(12,2 Stellen)"}},
		// S12. Part 1 of the header 0001 writes the period of the delivery as one
		// numeric field of 16 bytes at 70, named "Erstellungs-Datum- Zeitraum
		// vom- Zeitraum bis", and its remark says "Tag/Monat/Jahr (TTMMJJJJ),
		// 2 * 8 Byte": two dates of 8 bytes, the period from and to. No field
		// starts at 78, so the second date could not be read. Every release has
		// the field the same way.
		{
			id: "S12", recordType: "0001", part: "1", pos: 70, count: 2, width: 8, kind: catalog.Date,
			name:   "Erstellungs-Datum- Zeitraum vom- Zeitraum bis",
			names:  []string{"Zeitraum vom", "Zeitraum bis"},
			remark: []string{"(TTMMJJJJ)", "2 * 8 Byte"},
		},
	}
	s.groups = groupRules()
	// S6. Parts 1 and 2 of the header page 0001 list slots that name only a
	// record type ("- Satzart 0210") below one of four group headings; the
	// heading names the line. Slots below other headings ("Inkasso",
	// "Nachsatz" …) are for record types without line, with one exception:
	// "- Satzart 0212" below "Allgemeiner Vertragsteil - Antrag", whose only
	// page is 0212.050 ("KFZ - Fahrzeugdaten "Antrag""); its field "Sparte" at
	// 11 says "KFZ = 050". The description must have a page of the record
	// type for the line.
	s.headings = []headingRule{
		{heading: "Feuer-Industrie/Gewerbliche Sachversicherung", line: "080"},
		{heading: "Technische Versicherungen", line: "170"},
		{heading: "Transport", line: "190"},
		{heading: "Nicht einzeln definierte Sparten", line: catalog.Fallback},
		{heading: "Allgemeiner Vertragsteil - Antrag", line: "050", evidence: &fieldEvidence{pos: 11, length: 3, name: "Sparte", remark: []string{"KFZ = 050"}}},
		{heading: "Unfall", line: "030", scope: scope{"2015-06-01", "2018-07-01", "2023-12-01"}},
		{heading: "Fondsdatensatz - Leben", line: "010", scope: scope{"2015-06-01", "2018-07-01", "2023-12-01"}},
	}
	// S6. Four slots name no record type, only a text; a page of the
	// description has that text as its title (the motor module as "KFZ -
	// Baustein", line 055 "Kfz-Baustein" in Anlage 1).
	s.named = []namedSlotRule{
		{name: "Kfz-Baustein", recordType: "0220", line: "055", title: "KFZ - Baustein"},
		{name: "KFZ - Wechselkennzeichen W-AKZ", recordType: "0230", line: "050", title: "KFZ - Wechselkennzeichen W-AKZ", scope: since2013},
		{name: "Verbundene Gebäude - Versicherte Sachen und Kosten", recordType: "0230", line: "140", title: "Verbundene Gebäude - Versicherte Sachen und Kosten", scope: since2013},
		{name: "Leben/Rente-Leistungsarten", recordType: "0225", line: "010", title: "Leben/Rente-Leistungsarten", scope: scope{"2015-06-01", "2018-07-01", "2023-12-01"}},
	}
	// S6. Releases 2007 (one slot), 2009 and 2013 (ten) write slots as plain rows
	// under no heading. Three of them name a record type that has lines and no
	// line; the text names it. Release 2007 has the pages of 0230.010 only: no
	// slot for the accident records 0222 and 0230.030, which have no page yet.
	s.texts = []textSlotRule{
		{text: "Fondsdatensatz - Leben 0230", recordType: "0230", line: "010", scope: from2007to2013},
		{text: "Unfallspezifische Antragsdaten 0222", recordType: "0222", line: "030", scope: from2009to2013},
		{text: "Unfall Leistungsarten 0230", recordType: "0230", line: "030", scope: from2009to2013},
	}
	s.decimals = decimalRules()
	// S9. Release 2018 writes the remark of "Pflegegrad benötigt" (the care
	// level a pension needs) in 0220.010.2/1 at 252 and 0220.010.48/1 at 245 as
	// "Pflegegrad 1 =" ... "Pflegegrad 5 =": no key and no meaning follow the
	// "=", so no value table is found and the field has none. Release 2023 writes
	// "1 = Pflegegrad 1".
	s.tableDrops = []tableDropRule{
		tableDrop("2", 252), tableDrop("48", 245),
	}
	// S11. Release 2005 links "siehe Anlage 22" from the field "Sturmzone" of
	// 0220.140/1, and publishes no Anlage 22: the menu does not list it and the page
	// is not on the server. No later release links it.
	s.appendixDrops = []appendixDropRule{{
		recordType: "0220", line: "140", part: "1", appendix: 22,
		evidence: fieldEvidence{pos: 140, length: 1, name: "Sturmzone", remark: []string{"siehe Anlage 22"}}, scope: only2005,
	}}
	// S13. The pages of 2005 and 2007 link "siehe Anlage 34" from the two
	// quantities of 0220.070/1 (legal protection). Anlage 34 lists the risk groups with the ranges
	// of risk types of each: keys of two digits (several rows for one group)
	// for fields of 7 digits whose remark calls them "Mengenangabe in
	// Abhängigkeit von Risikogruppe und -art". The pages of 2009 on have no link.
	measure := func(pos int, name string) measureRule {
		return measureRule{
			recordType: "0220", line: "070", part: "1", appendix: 34, scope: in2005And2007,
			evidence: fieldEvidence{pos: pos, length: 7, name: name, remark: []string{"Mengenangabe in Abhängigkeit von"}},
		}
	}
	s.measures = []measureRule{measure(185, "Risikoeinheit-1"), measure(192, "Risikoeinheit-2")}
	s.weak = []weakRule{
		rep("0220", "1", 250), rep("0220", "3", 250), rep("0220", "9", 250), repAt(rep("0220", "4", 250), "2009-11-01", "2013-07-01", "2015-06-01"), repAt(rep("0220", "4", 249), "2018-07-01", "2023-12-01"), rep("0221", "3", 250),
		copyOf("0500", "", "1", "Satznummer40"), copyOf("0220", "140", "2", "Satznummer38"),
		copy2013("0500", "", "1"), copy2013("0220", "140", "2"),
		kennung("0220"), kennung("0221"),
	}
	return s
}

// tableDropRule is S9: a field whose value table the description writes
// without usable keys has no table.
type tableDropRule struct {
	recordType, line, subtype, part string
	evidence                        fieldEvidence
	scope
}

func (r *tableDropRule) key() string {
	return fmt.Sprintf("S9/%s.%s.%s/%s@%d", r.recordType, r.line, r.subtype, r.part, r.evidence.pos)
}

// tableDrop is the row for "Pflegegrad benötigt" of 0220.010.<subtype>/1.
func tableDrop(subtype string, pos int) tableDropRule {
	return tableDropRule{
		recordType: "0220", line: "010", subtype: subtype, part: "1",
		evidence: fieldEvidence{pos: pos, length: 1, name: "Pflegegrad benötigt", remark: []string{"Auszug aus Anlage 80"}},
		scope:    scope{"2018-07-01"},
	}
}

// discriminators applies S1 to S4 to a placed part.
func (s *supplements) discriminators(p Part, fields []placed) ([]catalog.Discriminator, error) {
	var out []catalog.Discriminator
	if p.Subtype != "" {
		d, err := s.subtype(p, fields)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	for i := range s.weak {
		r := &s.weak[i]
		if !r.covers(s.release) || r.recordType != p.RecordType || r.line != p.Line || r.part != p.Number {
			continue
		}
		d, err := s.applyWeak(r, p, fields)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func (s *supplements) subtype(p Part, fields []placed) (catalog.Discriminator, error) {
	for i := range s.subtypes {
		r := &s.subtypes[i]
		if r.line != p.Line {
			continue
		}
		s.mark("S1/" + r.line)
		e := r.evidence
		values := make([]string, 0, len(p.Subtype))
		for _, digit := range p.Subtype {
			if digit < '0' || digit > '9' {
				return catalog.Discriminator{}, &SupplementError{ID: "S1", Where: inPart(p, 0), Reason: "the subtype is not made of digits"}
			}
			values = append(values, string(digit))
			e.remark = append(e.remark, fmt.Sprintf(r.valueForm, string(digit)))
		}
		if reason := e.check(fields); reason != "" {
			return catalog.Discriminator{}, &SupplementError{ID: "S1", Where: inPart(p, e.pos), Reason: reason}
		}
		s.note(e.pos, nameAt(fields, e.pos), "S1", fmt.Sprintf("values %s of this field (subtype %s of the page address)", strings.Join(values, ", "), p.Subtype))
		return catalog.Discriminator{Pos: e.pos, Values: values}, nil
	}
	return catalog.Discriminator{}, &SupplementError{ID: "S1", Where: inPart(p, 0), Reason: "the part has a subtype, but its line has no supplement"}
}

func (s *supplements) applyWeak(r *weakRule, p Part, fields []placed) (catalog.Discriminator, error) {
	s.mark(r.key())
	e := r.evidence
	if r.numberAfter != "" {
		e.remark = append(e.remark, r.numberAfter+" "+p.Number)
	}
	if reason := e.check(fields); reason != "" {
		return catalog.Discriminator{}, &SupplementError{ID: r.id, Where: inPart(p, e.pos), Reason: reason}
	}
	value := r.value
	if value == "" {
		value = p.Number
	}
	s.note(e.pos, nameAt(fields, e.pos), r.id, fmt.Sprintf("the page describes it as a repetition or constant (%q); used as a weak discriminator to tell parts apart", value))
	return catalog.Discriminator{Pos: e.pos, Values: []string{value}, Weak: true}, nil
}

// fields applies S7 and S8: it returns the fields with the collective amounts
// split and the decimals set. The evidence is checked on the fields as the
// description gives them.
func (s *supplements) fields(p Part, fields []placed) ([]placed, error) {
	out := slices.Clone(fields)
	if err := s.setDecimals(p, fields, out); err != nil {
		return nil, err
	}
	if err := s.dropTables(p, fields, out); err != nil {
		return nil, err
	}
	if err := s.dropAppendices(p, fields, out); err != nil {
		return nil, err
	}
	if err := s.dropMeasureTables(p, fields, out); err != nil {
		return nil, err
	}
	for i := range s.splits {
		r := &s.splits[i]
		if r.recordType != p.RecordType || r.line != p.Line || r.part != p.Number {
			continue
		}
		s.mark(r.key())
		e := fieldEvidence{pos: r.pos, length: r.count * r.width, name: r.name, remark: r.remark}
		if reason := e.check(fields); reason != "" {
			return nil, &SupplementError{ID: r.supplement(), Where: inPart(p, r.pos), Reason: reason}
		}
		out = split(out, r)
		s.note(r.pos, "", r.supplement(), fmt.Sprintf("the page writes %d values of %d bytes as one field; split into %d fields", r.count, r.width, r.count))
	}
	return out, nil
}

// setDecimals applies S8 to the placed fields of a part, in place.
func (s *supplements) setDecimals(p Part, fields, out []placed) error {
	for i := range s.decimals {
		r := &s.decimals[i]
		if !r.covers(s.release) || r.recordType != p.RecordType || r.line != p.Line || r.subtype != p.Subtype || r.part != p.Number {
			continue
		}
		s.mark(r.key())
		if reason := r.evidence.check(fields); reason != "" {
			if r.amount {
				continue // a row of group Y is looked for, not required: a page that lacks the field has nothing to mark
			}
			return &SupplementError{ID: r.supplement(), Where: inPart(p, r.evidence.pos), Reason: reason}
		}
		for j := range out {
			if out[j].pos != r.evidence.pos {
				continue
			}
			if reason := r.gap(out[j].src); reason != "" {
				return &SupplementError{ID: r.supplement(), Where: inPart(p, r.evidence.pos), Reason: reason}
			}
			s.applyDecimals(r, &out[j])
		}
	}
	for j := range out {
		if out[j].src.DecimalsDisputed {
			return &SupplementError{ID: "S8", Where: inPart(p, out[j].pos), Reason: "the remark states different decimals, and no row decides which"}
		}
	}
	return nil
}

// applyDecimals gives the field the decimals of the row and notes it.
func (s *supplements) applyDecimals(r *decimalRule, pf *placed) {
	pf.src.Decimals, pf.src.DecimalsDisputed = r.decimals, false
	text := fmt.Sprintf("decimals set to %d: the page states none in a form the builder reads, or states different numbers", r.decimals)
	if r.unstated {
		pf.src.DecimalsUnstated = true
		text = "the page states no decimal places and no other page states them for this field; DecimalsUnstated"
	}
	s.note(r.evidence.pos, pf.src.Name, r.supplement(), text)
	s.notes[len(s.notes)-1].Decimals, s.notes[len(s.notes)-1].HasDecimals = r.decimals, true
}

// dropTables applies S9 to the placed fields of a part, in place.
func (s *supplements) dropTables(p Part, fields, out []placed) error {
	for i := range s.tableDrops {
		r := &s.tableDrops[i]
		if !r.covers(s.release) || r.recordType != p.RecordType || r.line != p.Line || r.subtype != p.Subtype || r.part != p.Number {
			continue
		}
		s.mark(r.key())
		fail := func(reason string) error {
			return &SupplementError{ID: "S9", Where: inPart(p, r.evidence.pos), Reason: reason}
		}
		if reason := r.evidence.check(fields); reason != "" {
			return fail(reason)
		}
		for j := range out {
			if out[j].pos != r.evidence.pos {
				continue
			}
			// the page has no key, so no table is found
			if len(out[j].src.Entries) != 0 {
				return fail("the page has a value table now")
			}
			s.note(r.evidence.pos, out[j].src.Name, "S9", "no value table: the page writes \"Pflegegrad 1 =\" and so on, with no key and no meaning behind the \"=\"")
		}
	}
	return nil
}

// appendixDropRule is S11: a field of a release links an appendix that the
// release does not publish, so the field has no table. It is read from the
type appendixDropRule struct {
	recordType, line, subtype, part string
	evidence                        fieldEvidence
	appendix                        int
	scope
}

func (r *appendixDropRule) key() string {
	return fmt.Sprintf("S11/%s.%s.%s/%s@%d", r.recordType, r.line, r.subtype, r.part, r.evidence.pos)
}

// dropAppendices applies S11 to the placed fields of a part, in place.
func (s *supplements) dropAppendices(p Part, fields, out []placed) error {
	for i := range s.appendixDrops {
		r := &s.appendixDrops[i]
		if !r.covers(s.release) || r.recordType != p.RecordType || r.line != p.Line || r.subtype != p.Subtype || r.part != p.Number {
			continue
		}
		s.mark(r.key())
		fail := func(reason string) error {
			return &SupplementError{ID: "S11", Where: inPart(p, r.evidence.pos), Reason: reason}
		}
		if reason := r.evidence.check(fields); reason != "" {
			return fail(reason)
		}
		if s.published[r.appendix] {
			return fail("the release publishes the appendix after all")
		}
		for j := range out {
			if out[j].pos != r.evidence.pos {
				continue
			}
			if out[j].src.Appendix != r.appendix {
				return fail("the field does not link the appendix")
			}
			out[j].src.Appendix = 0
			s.note(r.evidence.pos, out[j].src.Name, "S11", fmt.Sprintf("the page links Appendix %d, which this release does not publish; the field has no value table", r.appendix))
		}
	}
	return nil
}

// split replaces the field at the position of the rule by its numbers.
func split(fields []placed, r *splitRule) []placed {
	var out []placed
	for i := range fields {
		pf := fields[i]
		if pf.pos != r.pos {
			out = append(out, pf)
			continue
		}
		for k := range r.count {
			part := pf
			name := fmt.Sprintf("%s Teil %d", pf.src.Name, k+1)
			if len(r.names) > 0 {
				name = r.names[k]
			}
			part.src = Field{Name: name, Kind: r.kind, Decimals: r.decimals}
			part.pos, part.length = pf.pos+k*r.width, r.width
			out = append(out, part)
		}
	}
	return out
}

// unused returns an error for the first rule that found no part: the
// description no longer has what the supplement was written for. A rule is
// looked for only in the releases it was written for.
func (s *supplements) unused() error {
	var rules []expectedRule
	for i := range s.subtypes {
		r := &s.subtypes[i]
		rules = append(rules, expectedRule{"S1", "line " + r.line, "no part of the description has this subtype", "S1/" + r.line, true})
	}
	for i := range s.weak {
		r := &s.weak[i]
		rules = append(rules, expectedRule{r.id, fmt.Sprintf("part %s.%s/%s", r.recordType, r.line, r.part), noPart, r.key(), r.covers(s.release)})
	}
	for i := range s.splits {
		r := &s.splits[i]
		rules = append(rules, expectedRule{r.supplement(), fmt.Sprintf("part %s.%s/%s", r.recordType, r.line, r.part), noPart, r.key(), true})
	}
	for i := range s.decimals {
		r := &s.decimals[i]
		if r.amount {
			continue // looked for, not required
		}
		rules = append(rules, expectedRule{r.supplement(), fmt.Sprintf("part %s.%s.%s/%s", r.recordType, r.line, r.subtype, r.part), noPart, r.key(), r.covers(s.release)})
	}
	for _, r := range append(rules, s.tableRules()...) {
		if r.covered && !s.used[r.key] {
			return &SupplementError{ID: r.id, Where: r.where, Reason: r.reason}
		}
	}
	return nil
}

// expectedRule is a rule that must find its part: the place it names, and whether
// the release and the source of the build look for it.
type expectedRule struct {
	id, where, reason, key string
	covered                bool
}

const noPart = "the description has no such part"

// tableRules lists the rules about value tables (S9, S11 and S13) for unused.
func (s *supplements) tableRules() []expectedRule {
	var rules []expectedRule
	where := func(recordType, line, subtype, part string) string {
		return fmt.Sprintf("part %s.%s.%s/%s", recordType, line, subtype, part)
	}
	for i := range s.tableDrops {
		r := &s.tableDrops[i]
		rules = append(rules, expectedRule{"S9", where(r.recordType, r.line, r.subtype, r.part), noPart, r.key(), r.covers(s.release)})
	}
	for i := range s.appendixDrops {
		r := &s.appendixDrops[i]
		rules = append(rules, expectedRule{"S11", where(r.recordType, r.line, r.subtype, r.part), noPart, r.key(), r.covers(s.release)})
	}
	for i := range s.measures {
		r := &s.measures[i]
		rules = append(rules, expectedRule{"S13", where(r.recordType, r.line, r.subtype, r.part), noPart, r.key(), r.covers(s.release)})
	}
	return rules
}

// splitRule is S7 and S12: a field that the description writes as one holds
// several values of equal width: S7 numbers, S12 dates.
type splitRule struct {
	// id is the supplement, "S7" if empty.
	id                     string
	recordType, line, part string
	pos                    int
	count, width, decimals int
	// kind is the kind of the parts.
	kind catalog.Kind
	// name is the name the field must have (S12 only; the numbers of S7 are told apart by their remark)
	name string
	// names are the names of the parts; without them a part is called "<name> Teil <n>".
	names  []string
	remark []string
}

func (r *splitRule) supplement() string { return cmp.Or(r.id, "S7") }

func (r *splitRule) key() string {
	return fmt.Sprintf("%s/%s.%s/%s", r.supplement(), r.recordType, r.line, r.part)
}

// decimalRules is S8: numeric fields whose decimal places the pages do not
// state in the form "(a,b Stellen)" and whose remark does not send the reader
// to a field that does. Each group names the evidence on the pages.
//
//   - P: the page states them without the word ("(12,2)", "(3,2)"), and the
//     two numbers add up to the length of the field: 8 fields (0220.010.2.1
//     and .9.1: amounts of the annual pension, the capital sum and the
//     pension capital, 14 bytes with 2; 0220.010.48.1: two rates of 5 bytes
//     with 2).
//   - R: the pages of the releases 2005 and 2007 state "(12,2 Stellen)" for
//     the three totals of 9999 (of 14 bytes, as in 2023); the pages of 2023
//     dropped the statement.
//   - S: the three amounts in 0410 sit between fields of the same part that
//     state "(9,2 Stellen)". The amounts 2 and 3 only refer to amount 1.
//   - T: the three sums of 0221.010.7.8 follow the three of the death benefit
//     in the same part, which state "(12,2 Stellen)"; the three of 0211.000
//     are the amounts of the extension record 0221.000, whose page states
//     "(12,2 Stellen)" for the same names.
//   - U (unstated): the page states no decimal places, and no other page
//     states them for the field: 0220.684/2 "Versicherungssumme in WE"
//     (14 bytes at 197, a record type of 2009, in the pages of 2009 to 2023
//     with an empty remark) and the three "Anteil an den Bewertungsreserven"
//     (14 bytes, the pages of 2018 and 2023 only say "Zum Stichtag aus Feld
//     ..."). The builder does not guess two decimals: the field has none and
//     carries catalog.Field.DecimalsUnstated, so that reading its number is
//     an error (gdv.ErrDecimalsUnstated) and Value.Raw gives its digits. The
//     row of 0220.684/2 is read from 2009 on (the record type has no page in
//     2007).
//   - V: the pages of release 2007 state no decimals for eight rates and
//     provisions (0100/5, 0210.510/1, 0220.020.2/1 and the three of life in
//     part 8). The pages of 2009 state "(3,2 Stellen)" for six of them;
//     "Folgeprovision" (0210.510/1 at 98) states it in the pages of 2009 to
//     2023 too, and only "Bestandspflegeprovision" (0220.020.2/1 at 231) says
//     "s. Erläuterung" in every release (the builder takes the 2 from the
//     field it points to). Five rows are evidenced by a page of the same
//     version: 0100 part 5 (2.1 in 2007 and 2009), 0210.510 (1.4) and
//     0220.020.2 (1.3). The three of life (0220.010.13/8 at 77 and 121,
//     0220.010.9/8 at 80; part 8 is version 1.8 in 2007) are evidenced by the
//     same fields (the same name, position and length of 5 bytes) in the pages
//     of 2009, 2013 and 2023, which state "(3,2 Stellen)"; for 0220.010.9/8
//     at 80 the page of 2007 itself states "(3,2 Stellen)" for its sibling
//     "Jahresrentenänderungs-Prozentsatz" at 133.
//   - Z: the three motor deductibles of 0220 (0220.052 at 128 and 151, 0220.053
//     at 116) state no decimals either, but 0221 repeats the amounts with stated
//     decimals, and deliveries agree when the 0220 value is read as whole
//     currency units (docs/edge-cases.md, "Motor deductibles").
//
// The rows of group V record what a page states: the pages must state
// the decimals, and the row fails when they stop saying so. 0220.020.3/1 and
// 0210.020/1 "Prozentsatz Vorsorgezuschlag" both state "(2,1 Stellen)", so
// they have 1 decimal (docs/edge-cases.md).
func decimalRules() []decimalRule {
	// at is a row: where the field sits, its name and the phrases of its remark
	// the decision relies on (none if the remark is empty). The fields have
	// 2 decimals unless a row says otherwise.
	at := func(recordType, line, subtype, part string, pos, length int, name string, remark ...string) decimalRule {
		return decimalRule{
			recordType: recordType, line: line, subtype: subtype, part: part, decimals: 2,
			evidence: fieldEvidence{pos: pos, length: length, name: name, remark: remark},
		}
	}
	// release 2018 states "(12, 2 Stellen)" on the page of 9999 itself
	only2023 := func(r decimalRule) decimalRule { r.scope = scope{"2023-12-01"}; return r }
	unstated := func(r decimalRule) decimalRule { r.decimals, r.unstated = 0, true; return r }
	// amount is a row of group Y: an amount, a rate or a percentage that no page gives decimals
	amount := func(r decimalRule) decimalRule { r = unstated(r); r.amount = true; return r }
	// the field of the reserves exists since 2018 (the pages of 2015 lack it)
	since2018 := func(r decimalRule) decimalRule { r.scope = scope{"2018-07-01", "2023-12-01"}; return r }
	from2013 := func(r decimalRule) decimalRule { r.scope = since2013; return r }
	since2009Only := func(r decimalRule) decimalRule { r.scope = since2009; return r }
	in2007 := func(r decimalRule) decimalRule { r.scope = in2005And2007; return r }
	only2007Row := func(r decimalRule) decimalRule { r.scope = only2007; return r }
	confirm := func(recordType, line, subtype string, pos int) decimalRule {
		r := at(recordType, line, subtype, "1", pos, 3, "Prozentsatz Vorsorgezuschlag", "(2,1 Stellen)")
		r.decimals, r.confirms = 1, true
		return r
	}
	noDecimals := at("0220", "052", "", "1", 71, 2, "KFV-Deckungsart", "Deckungsart für Kraftfahrt-Fahrzeugvoll")
	noDecimals.decimals, noDecimals.confirms, noDecimals.scope = 0, true, scope{"2005-02-16", "2007-05-15", "2009-11-01", "2013-07-01", "2015-06-01", "2018-07-01"}
	// W: the pages of 2005 state the decimals of 21 fields, or point to a field that
	// does; the row confirms what the pages have
	statedIn2005 := func(recordType, line, subtype string, pos, length int, name string, decimals int, remark string) decimalRule {
		r := at(recordType, line, subtype, "1", pos, length, name, remark)
		r.decimals, r.confirms, r.scope = decimals, true, only2005
		return r
	}
	// Z: no page states decimals for these motor deductibles of 0220; they are whole currency units
	// (docs/edge-cases.md, "Motor deductibles"). The row fails when a page starts to state decimals.
	wholeUnits := func(line string, pos int, name string) decimalRule {
		r := at("0220", line, "", "1", pos, 10, name)
		r.decimals, r.confirms = 0, true
		return r
	}
	const afterCommission = "s. Erläuterung für Abschlussprovision"
	// X: the pages of 2005 state "(10,2 Stellen)" for 15 amounts of 12 bytes,
	// the pages of 2007 to 2023 "(12,0 Stellen)" for the same version
	supersededIn2005 := func(recordType, line, part string, pos int, name string) decimalRule {
		r := at(recordType, line, "", part, pos, 12, name, "(10,2 Stellen)")
		r.decimals, r.supersedes, r.was, r.scope = 0, true, 2, only2005
		return r
	}
	// release 2013: the remark of "Beitrag in Währungseinheiten" of 0230.140
	// states "(10,2 Stellen)" and, copied from the row above, "(12,0 Stellen)";
	// the 12 bytes have 2 decimals (the page of 2015 has only the first statement)
	disputed := at("0230", "140", "", "1", 96, 12, "Beitrag in Währungseinheiten", "(10,2 Stellen)")
	disputed.disputed, disputed.scope = true, scope{"2013-07-01"}
	const reserves = `Zum Stichtag aus Feld "Rückkaufswert gültig am"`
	return []decimalRule{
		// P: the fields are there since 2013 (release 2009 has fillers)
		from2013(at("0220", "010", "2", "3", 158, 14, "Jahresrente inkl. Gewinnbeteiligung in WE", "(12,2)")),
		from2013(at("0220", "010", "2", "3", 172, 14, "Kapitalzahlungssumme inkl. Gewinnbeteiligung in WE", "(12,2)")),
		from2013(at("0220", "010", "2", "3", 192, 14, "Altersvorsorgevermögen", "(12,2)")),
		from2013(at("0220", "010", "9", "4", 95, 14, "Jahresrente inkl. Gewinnbeteiligung in WE", "(12,2)")),
		from2013(at("0220", "010", "9", "4", 109, 14, "Kapitalzahlungssumme inkl. Gewinnbeteiligung in WE", "(12,2)")),
		from2013(at("0220", "010", "9", "4", 129, 14, "Altersvorsorgevermögen", "(12,2)")),
		from2013(at("0220", "010", "48", "1", 229, 5, "Garantierter Steigerungssatz bei BU", "(3,2)")),
		from2013(at("0220", "010", "48", "1", 234, 5, "Steigerungssatz für BU-Rente", "(3,2)")),
		// R
		only2023(at("9999", "", "", "1", 40, 14, "Gesamtbeitrag-Brutto(Inkasso)", "Addition aller Beiträge aus Feld 26")),
		only2023(at("9999", "", "", "1", 70, 14, "Versicherungsleistungen", "Addition aller Beiträge aus Feld 25")),
		only2023(at("9999", "", "", "1", 85, 14, "Schadenbearbeitungskosten", "Addition aller Beiträge aus Feld 27")),
		// S
		at("0410", "", "", "1", 87, 11, "Prov-Pflicht-Betrag 1 in Währungseinheiten", `provisionspflichtiger Betrag gemäß "Provisionsart"`),
		at("0410", "", "", "1", 117, 11, "Prov-Pflicht-Betrag 2 in Währungseinheiten", "siehe Erläuterung Prov-Pflicht-Betrag 1"),
		at("0410", "", "", "1", 147, 11, "Prov-Pflicht-Betrag 3 in Währungseinheiten", "siehe Erläuterung Prov-Pflicht-Betrag 1"),
		// T
		at("0221", "010", "7", "8", 106, 14, "Anfängliche Beitragssumme in Währungseinheiten", "Anfängliche bzw. erste Beitragssumme"),
		at("0221", "010", "7", "8", 120, 14, "Absolute Beitragssummenänderungssumme in Währungseinheiten", "Absolute Summe der Steigerung bzw. Reduzierung der Beitragssumme"),
		at("0221", "010", "7", "8", 134, 14, "Nächste Beitragssumme in Währungseinheiten", "Beitragssumme ab dem nächsten Änderungstermin"),
		at("0211", "000", "", "1", 49, 14, "Versicherte Summe 1 in Währungseinheiten", "Versicherte Summe, die dem Vertrag zugrunde liegt"),
		at("0211", "000", "", "1", 63, 14, "Versicherte Summe 2 in Währungseinheiten", "z. B. Versicherungssumme, Deckungssumme"),
		at("0211", "000", "", "1", 77, 14, "Versicherte Summe 3 in Währungseinheiten", "z. B. Versicherungssumme, Deckungssumme"),
		// U
		since2009Only(unstated(at("0220", "684", "", "2", 197, 14, "Versicherungssumme in WE"))),
		since2018(unstated(at("0220", "010", "13", "3", 105, 14, "Anteil an den Bewertungsreserven", reserves))),
		since2018(unstated(at("0220", "010", "2", "3", 210, 14, "Anteil an den Bewertungsreserven", reserves))),
		since2018(unstated(at("0220", "010", "7", "3", 107, 14, "Anteil an den Bewertungsreserven", reserves))),
		// Y: amounts, rates and percentages whose page states no decimal places in any release, and for which no
		// other page states them for the same field (the 2005 and 2007 pages of the life fields that 2009 and later
		// state as "(9,0 Stellen)" are not here: the later page is the evidence, the field keeps 0 decimals). A
		// number that is a count, a year, a key or a date stays a whole number; see TestRealAmountsWithoutStatedDecimalsAreMarked.
		amount(at("0210", "040", "", "1", 72, 9, "Deckungssumme 1 in Tausend Währungseinheiten")),
		amount(at("0210", "040", "", "1", 85, 9, "Deckungssumme 2 in Tausend Währungseinheiten")),
		amount(at("0210", "040", "", "1", 98, 9, "Deckungssumme 3 in Tausend Währungseinheiten")),
		amount(at("0210", "040", "", "1", 111, 9, "Deckungssumme 4 in Tausend Währungseinheiten")),
		amount(at("0220", "040", "", "1", 133, 9, "Deckungssumme 1 in Tausend Währungseinheiten")),
		amount(at("0220", "040", "", "1", 143, 9, "Deckungssumme 2 in Tausend Währungseinheiten")),
		amount(at("0220", "040", "", "1", 153, 9, "Deckungssumme 3 in Tausend Währungseinheiten")),
		amount(at("0220", "040", "", "1", 163, 9, "Deckungssumme 4 in Tausend Währungseinheiten")),
		amount(at("0220", "055", "", "1", 154, 3, "Beitragssatz")),
		amount(at("0220", "051", "", "1", 107, 3, "KH-Beitragssätze")),
		amount(at("0220", "051", "", "1", 170, 10, "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für KH")),
		amount(at("0220", "052", "", "1", 80, 3, "KFV-Beitragssatz")),
		amount(at("0220", "059", "", "1", 67, 4, "Gepäckversicherungssumme in Tausend Währungseinheiten")),
		amount(at("0220", "054", "", "1", 69, 4, "Tod (Risiko 1)")),
		amount(at("0220", "054", "", "1", 73, 4, "Invalidität (Risiko 1)")),
		amount(at("0220", "054", "", "1", 77, 4, "Heilkosten (Risiko 1)")),
		amount(at("0220", "054", "", "1", 81, 4, "Tagegeld (Risiko 1)")),
		amount(at("0220", "054", "", "1", 85, 4, "Krankenhaustagegeld (Risiko 1)")),
		amount(at("0220", "054", "", "1", 92, 4, "Tod (Risiko 2)")),
		amount(at("0220", "054", "", "1", 96, 4, "Invalidität (Risiko 2)")),
		amount(at("0220", "054", "", "1", 100, 4, "Heilkosten (Risiko 2)")),
		amount(at("0220", "054", "", "1", 104, 4, "Tagegeld (Risiko 2)")),
		amount(at("0220", "054", "", "1", 108, 4, "Krankenhaustagegeld (Risiko 2)")),
		amount(at("0220", "020", "3", "1", 50, 3, "Risikozuschlag 1 in Prozent")),
		amount(at("0220", "020", "3", "1", 69, 3, "Risikozuschlag 2 in Prozent")),
		amount(at("0220", "020", "3", "1", 88, 3, "Risikozuschlag 3 in Prozent")),
		amount(at("0220", "010", "7", "8", 108, 9, "Anfängliche Beitragssumme in Währungseinheiten")),
		amount(at("0220", "010", "7", "8", 126, 9, "Absolute Beitragssummenänderungssumme in Währungseinheiten")),
		amount(at("0220", "010", "7", "8", 135, 9, "Nächste Beitragssumme in Währungseinheiten")),
		amount(at("0220", "010", "13", "8", 108, 9, "Anfängliche Erlebensfall VS in Währungseinheiten")),
		amount(at("0220", "010", "13", "8", 126, 9, "Absolute Erlebensfall VS- in Währungseinheiten")),
		amount(at("0220", "010", "13", "8", 135, 9, "Nächste Erlebensfall VS in Währungseinheiten")),
		amount(at("0220", "010", "13", "1", 237, 9, "Guthaben Divid. Ansammlungen in Währungseinheiten")),
		amount(at("0220", "010", "6", "8", 85, 9, "Absolute Unfalländerungssumme in Währungseinheiten")),
		amount(at("0220", "010", "6", "8", 94, 9, "Nächste Unfallsumme in Währungseinheiten")),
		amount(at("0220", "070", "", "1", 176, 9, "Deckungssumme in Tausend Währungseinheiten")),
		amount(at("0220", "030", "", "2", 50, 9, "Tod")),
		amount(at("0220", "030", "", "2", 66, 9, "Invalidität")),
		amount(at("0220", "030", "", "2", 146, 9, "Übergangsentschädigung")),
		amount(at("0220", "030", "", "2", 163, 9, "Heilkosten")),
		amount(at("0220", "030", "", "2", 180, 9, "Feste Rente")),
		amount(at("0220", "030", "", "2", 196, 9, "Kosmetische Operationen")),
		amount(at("0220", "030", "", "2", 212, 9, "Kurkosten")),
		amount(at("0220", "030", "", "2", 228, 9, "Bergungskosten")),
		amount(at("0220", "030", "", "3", 78, 9, "Serviceleistungen")),
		// V
		only2007Row(at("0100", "", "", "5", 145, 5, "Vorsteuerabszugsberechtigung in Prozent")),
		in2007(at("0210", "510", "", "1", 92, 5, "Abschlussprovision", "Für den betreffenden Vertrag vereinbarter Provisionssatz")),
		in2007(at("0210", "510", "", "1", 98, 5, "Folgeprovision", "s. Erläuterung für Abschlussprovision")),
		in2007(at("0220", "020", "2", "1", 225, 5, "Abschlussprovision", "Für den betreffenden Vertrag vereinbarter Provisionssatz")),
		in2007(at("0220", "020", "2", "1", 231, 5, "Bestandspflegeprovision", "s. Erläuterung für Abschlussprovision")),
		in2007(at("0220", "010", "13", "8", 77, 5, "Todesfalländerungs-Prozentsatz", "Konstanter Prozentsatz der Steigerung bzw. Reduzierung")),
		in2007(at("0220", "010", "13", "8", 121, 5, "Erlebensfall VS-Änderungs-Prozentsatz", "Konstanter Prozentsatz der Steigerung bzw. Reduzierung")),
		in2007(at("0220", "010", "9", "8", 80, 5, "Todesfalländerungs-Prozentsatz", "Konstanter Prozentsatz der Steigerung bzw. Reduzierung")),
		// X
		supersededIn2005("0210", "000", "1", 107, "Versicherte Summe 1 in Währungseinheiten"),
		supersededIn2005("0210", "000", "1", 139, "Versicherte Summe 2 in Währungseinheiten"),
		supersededIn2005("0210", "000", "1", 171, "Versicherte Summe 3 in Währungseinheiten"),
		supersededIn2005("0210", "080", "1", 96, "Gesamtversicherungssumme in Währungseinheiten"),
		supersededIn2005("0210", "110", "1", 95, "Gesamtversicherungssumme in Währungseinheiten"),
		supersededIn2005("0210", "140", "1", 95, "Gesamtversicherungssumme in Währungseinheiten"),
		supersededIn2005("0210", "170", "1", 96, "Gesamtversicherungssumme in Währungseinheiten"),
		supersededIn2005("0220", "000", "1", 75, "Versicherte Summe 1 in Währungseinheiten"),
		supersededIn2005("0220", "000", "1", 107, "Versicherte Summe 2 in Währungseinheiten"),
		supersededIn2005("0220", "000", "1", 139, "Versicherte Summe 3 in Währungseinheiten"),
		supersededIn2005("0220", "040", "1", 56, "Wagnismenge"),
		supersededIn2005("0220", "080", "2", 64, "Basiversicherungssumme in Währungseinheiten"),
		supersededIn2005("0220", "080", "2", 83, "Versicherungssumme aktuell in Währungseinheiten"),
		supersededIn2005("0220", "110", "1", 144, "Versicherungssumme in Währungseinheiten"),
		supersededIn2005("0250", "190", "2", 57, "Versicherungssumme in Währungseinheiten"),
		// W
		statedIn2005("0210", "000", "", 233, 5, "Folgeprovision in %", 2, afterCommission),
		statedIn2005("0210", "010", "", 131, 5, "Bestandspflegeprovision", 2, afterCommission),
		statedIn2005("0210", "020", "", 228, 5, "Folgeprovision", 2, afterCommission),
		statedIn2005("0210", "030", "", 137, 5, "Folgeprovision", 2, afterCommission),
		statedIn2005("0210", "040", "", 171, 5, "Folgeprovision", 2, afterCommission),
		statedIn2005("0210", "070", "", 98, 5, "Folgeprovision", 2, afterCommission),
		statedIn2005("0210", "080", "", 130, 5, "Folgeprovision", 2, afterCommission),
		statedIn2005("0210", "110", "", 129, 5, "Folgeprovision", 2, afterCommission),
		statedIn2005("0210", "130", "", 224, 5, "Folgeprovision", 2, afterCommission),
		statedIn2005("0210", "140", "", 129, 5, "Folgeprovision", 2, afterCommission),
		statedIn2005("0210", "170", "", 134, 5, "Folgeprovision", 2, afterCommission),
		statedIn2005("0210", "190", "", 178, 5, "Folgeprovision in %", 2, afterCommission),
		statedIn2005("0210", "550", "", 175, 6, "Bestandspflegeprovision", 3, "s. Erläuterungen für Abschlussprovision"),
		statedIn2005("0220", "000", "", 201, 5, "Folgeprovision in %", 2, afterCommission),
		statedIn2005("0220", "010", "7", 237, 5, "Todesfall-Leistung in %", 2, "3,2 Stellen"),
		statedIn2005("0221", "000", "", 48, 14, "Versicherte Summe 1 in Währungseinheiten", 2, "(12,2 Stellen)"),
		statedIn2005("0221", "000", "", 62, 14, "Versicherte Summe 2 in Währungseinheiten", 2, "(12,2 Stellen)"),
		statedIn2005("0221", "000", "", 76, 14, "Versicherte Summe 3 in Währungseinheiten", 2, "(12,2 Stellen)"),
		statedIn2005("0400", "", "", 151, 11, "Gesamt-Provisionsbetragin Währungseinheiten", 2, "(9,2 Stellen)"),
		statedIn2005("0450", "", "", 138, 11, "Provisions-Betrag 1 in Währungseinheiten", 2, "(9,2 Stellen)"),
		statedIn2005("0450", "", "", 168, 11, "Provisions-Betrag 2 in Währungseinheiten", 2, "(9,2 Stellen)"),
		// confirmations
		confirm("0210", "020", "", 160),
		// release 2009 has a filler at 198 (the field is there since 2013)
		from2013(confirm("0220", "020", "3", 198)),
		// the pages of every release state no decimals for the two bytes of the
		// coverage type: a whole number, and so it stays
		noDecimals,
		disputed,
		// Z
		wholeUnits("052", 128, "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für Vollkasko"),
		wholeUnits("052", 151, "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für Teilkasko im Rahmen der Vollkasko"),
		wholeUnits("053", 116, "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für Teilkasko"),
	}
}

// decimalRule is S8: a numeric field whose decimal places the description does
// not state.
type decimalRule struct {
	// id names the supplement in errors: "S8" if empty, "T2" for the statements.
	id                              string
	recordType, line, subtype, part string
	evidence                        fieldEvidence
	decimals                        int
	// confirms makes the row a confirmation of what the pages state: the
	// field must have exactly decimals.
	confirms bool
	// supersedes makes the row the reading of a field whose release states other
	// decimals (was) than the later releases in the same version of the page: both
	// inputs must state exactly was, and the field has decimals.
	supersedes bool
	was        int
	// unstated marks a row for a number whose decimal places no page states
	// (decimals is 0): the field gets DecimalsUnstated.
	unstated bool
	// amount marks a row of group Y (see decimalRules): an amount, a rate or a percentage without any statement. Such a row is
	// looked for and not required: a page without the field has nothing to mark, and TestRealAmountsWithoutStatedDecimalsAreMarked
	// finds the amounts that no row marks.
	amount bool
	// disputed makes the row the decision of a dispute: the pages state
	// different decimals in the remark of the field, and the row says which is
	// right.
	disputed bool
	scope
}

// gap returns why the field is not what the row was written for, "" if it is.
// A gap row wants a number with no decimals, or with exactly the decimals of
// the row; a row for an unstated number wants no decimals. A confirmation
// wants exactly the decimals of the row from the pages.
func (r *decimalRule) gap(f Field) string {
	switch {
	case f.Kind != catalog.Numeric:
		return "the field is no number"
	case r.disputed && f.DecimalsDisputed:
		return ""
	case r.disputed:
		return "the source no longer has the dispute the row decides"
	case r.supersedes:
		if f.Decimals != r.was {
			return "the source no longer states the decimals the row supersedes"
		}
		return ""
	case f.DecimalsDisputed:
		return "the source disputes the decimals, and only a row for the dispute decides"
	}
	return r.statedGap(f)
}

// statedGap is gap for the rows that read the decimals the page states, or none.
func (r *decimalRule) statedGap(f Field) string {
	switch {
	case r.unstated && f.Decimals != 0:
		return "the source states decimals now, so the row for an unstated number is no longer true"
	case r.confirms && f.Decimals == r.decimals:
		return ""
	case r.confirms:
		return "the source no longer states the decimals the row confirms"
	case f.Decimals != 0 && f.Decimals != r.decimals:
		return "the source states other decimals than the row"
	}
	return ""
}

func (r *decimalRule) key() string {
	return fmt.Sprintf("%s/%s.%s.%s/%s@%d", r.supplement(), r.recordType, r.line, r.subtype, r.part, r.evidence.pos)
}

// supplement is the name of the supplement the row belongs to.
func (r *decimalRule) supplement() string { return cmp.Or(r.id, "S8") }

// groupRule is S5: a text of the column "Gruppe" of Anlage 1, after
// groupPrefix, and what it means for the lines that carry it.
type groupRule struct {
	text string
	// group is the line whose layouts the text names, "" if the line keeps
	// its own.
	group string
	// name is the evidence for group: a phrase of the name of that line in
	// the directory.
	name string
	// note is a phrase of Anlage 1 outside the table that explains the text
	// where the directory itself does not. The description does not carry
	// it; the test against the cached pages checks it.
	note          string
	noLineRecords bool
	// bare says the text of the column is the whole text, without groupPrefix.
	bare bool
	// none says the column is empty: the release states no group for the line.
	// The line then uses the records of its own pages; without any it gets no
	// records at all (never the general ones), because nothing in the release
	// says which it uses (release 2009 lists 041 and 029 so).
	none bool
	scope
}

// fullText is the text as the column "Gruppe" has it.
func (r *groupRule) fullText() string {
	if r.bare {
		return r.text
	}
	return groupPrefix + r.text
}

// groupPrefix starts every text of the column "Gruppe" of Anlage 1.
const groupPrefix = "Nutzung dieser Sparte "

// groupRules are the 27 texts of the column "Gruppe" of Anlage 1 (release
// 2023). A text names the records of a line ("nach der Satzdefinition von
// Transport"); the line that carries the text itself, with that name in the
// directory, is the one whose layouts it means (190 "Transportversicherung").
// "Kfz" alone is carried by no line: the note of Anlage 1 says moped is
// delivered with the motor records, whose general line is 050. The texts are
// not resolved by the names of the directory: only 2 of 25 are a name there.
func groupRules() []groupRule {
	const by = "nach der Satzdefinition von "
	rules := []groupRule{
		{text: by + "Leben", group: "010", name: "Lebensversicherung", scope: since2013},
		{text: by + "Kranken", group: "020", name: "Krankenversicherung", scope: since2013},
		{text: by + "Unfall", group: "030", name: "Allgemeine Unfallversicherung", scope: since2013},
		{text: by + "Haftpflicht", group: "040", name: "Haftpflichtversicherung", scope: since2013},
		{text: by + "Kfz - Fahrzeugdaten", group: "050", name: "Kraftfahrtversicherung", scope: since2013},
		{text: by + "Kfz - Fahrzeughaftpflicht", group: "051", name: "Kraftfahrzeug-Haftpflichtversicherung", scope: since2013},
		{text: by + "Kfz - Fahrzeugvollkasko", group: "052", name: "Fahrzeugvollversicherung", scope: since2013},
		{text: by + "Kfz - Fahrzeugteil", group: "053", name: "Fahrzeugteilversicherung", scope: since2013},
		{text: by + "Kfz - Unfall", group: "054", name: "Kraftfahrtunfallversicherung", scope: since2013},
		{text: by + "Kfz - Baustein", group: "055", name: "Kfz-Baustein", scope: since2013},
		{text: by + "Kfz - Gepäck", group: "059", name: "Kfz-Gepäck", scope: since2013},
		{text: "nach der Satzdefinition vom allgemeinen Satz", note: `"Allgemeinen Sätze" 0210.000 und 0220.000`, scope: since2009},
		{text: by + "Rechtsschutz", group: "070", name: "Rechtsschutzversicherung", scope: since2013},
		{text: by + "Feuer-Industrie/Gewerbl. Sachvers", group: "080", name: "Feuerversicherung", scope: since2009},
		{text: by + "Glas", group: "110", name: "Glasversicherung", scope: since2013},
		{text: by + "verbundene Hausrat", group: "130", name: "Verbundene Hausratversicherung", scope: since2013},
		{text: by + "verbundene Gebäude", group: "140", name: "Verbundene Wohngebäudeversicherung", scope: since2013},
		{text: by + "Technische Versicherung", group: "170", name: "Technische Versicherung", scope: since2009},
		{text: by + "Transport", group: "190", name: "Transportversicherung", scope: since2013},
		{text: "ohne Satzarten 021X und 022X", noLineRecords: true, scope: since2013},
		{text: by + "Verkehrsservice", group: "510", name: "Verkehrsservice", scope: since2013},
		{text: by + "Investmentfonds", group: "550", name: "Investmentfonds", scope: since2013},
		{text: by + "Kapitalanlage", group: "560", name: "Kapitalanlagen", scope: scope{"2015-06-01", "2018-07-01", "2023-12-01"}},
		{text: by + "Baufinanzierung", group: "570", name: "Baufinanzierungen", scope: scope{"2015-06-01", "2018-07-01", "2023-12-01"}},
		{text: by + "Bausparen", group: "580", name: "Bausparkassen", scope: since2013},
		{text: by + "Kfz", group: "050", name: "Kraftfahrtversicherung", note: "im Rahmen der Kraftfahrt-Satzarten geliefert", scope: since2013},
		{text: by + "Tierkranken", group: "684", name: "Tierkranken-Versicherung", scope: since2013},
		// Releases 2013, 2015 and 2018 name no records for the two Schutzbrief lines:
		// they "müssten als Sparte 510 geliefert werden". Release 2023 has the general records for them.
		{text: "müsste als Sparte 510 geliefert werden", bare: true, group: "510", name: "Verkehrsservice", scope: scope{"2013-07-01", "2015-06-01", "2018-07-01"}},
		// Release 2013 gives line 290 a second text, "und Nutzung dieser Sparte
		// nach der Satzdefinition von Technische Versicherung": its pages say so,
		// every later release says only "vom allgemeinen Satz". The line
		// keeps the general records (the catalog has one group per line); that
		// the second text means more is not stated.
		{text: "nach der Satzdefinition vom allgemeinen Satz und Nutzung dieser Sparte nach der Satzdefinition von Technische Versicherung", note: "Technische Versicherung", scope: scope{"2013-07-01"}},
		// Releases 2007 and 2009 leave the column empty: 2007 for all 126 lines, 2009
		// for every line that uses its own records, for the lines of the groups
		// above that 2013 words, and for the sublines 011 to 015, 021 to 029, 031 to
		// 039 and 041 to 049 that 2013 no longer lists. Anlage 1 of 2007 has no
		// Anmerkung 1 (only the glass note and two footnotes on transport and moped)
		// and leaves the group column empty without a note on it; Anmerkung 1 of 2009 and 2013 (the same words) lets a subline
		// without predefined records use the general ones, but no page names the
		// records of 041 or 029.
		{none: true, bare: true, scope: before2013},
	}
	// Release 2005 lists 41 lines (010 to 050, 070, 130, 140, 190 and the rest of its
	// pages' lines are not in its directory) and gives every one a group text, which
	// names a family of records ("Kfz", "Technische Versicherung") and no line. No
	// page says the line uses the records of a line of that name; as for 2007, a
	// line uses its own pages and else has no records at all.
	for _, text := range []string{
		"Kfz", "nicht einzeln def. Sparten", "Feuer-Industrie/Gewerb. Sachversicherung", "Technische Versicherung", "Investmentfonds", "Bausparkassen",
	} {
		rules = append(rules, groupRule{text: text, bare: true, none: true, scope: only2005})
	}
	return rules
}

// headingRule maps a group heading of the header page to the line of the slots
// below it that name none.
type headingRule struct {
	heading string
	line    string
	// evidence, if set, must be on a part of the slot's record type and line:
	// the heading alone does not name the line.
	evidence *fieldEvidence
	scope
}

// textSlotRule is S6 for a slot of release 2013 that sits under no heading and
// names a record type with lines but not the line ("Fondsdatensatz - Leben
// 0230"): its text names the line, and the description must have a page of the
// record type for it.
type textSlotRule struct {
	text             string
	recordType, line string
	scope
}

// namedSlotRule is a header slot that names no record type, only a text: it
// means the record type and line of the page with title as its title.
type namedSlotRule struct {
	name             string
	recordType, line string
	title            string
	scope
}

// hasEvidence reports whether the evidence is in the part.
func hasEvidence(p Part, e fieldEvidence) bool {
	fields, err := place(p)
	return err == nil && e.check(fields) == ""
}

// hasLines reports whether records of the type are per line of business:
// Anlage 1 calls them "Satzarten 021X und 022X".
func hasLines(recordType string) bool {
	return strings.HasPrefix(recordType, "021") || strings.HasPrefix(recordType, "022")
}

// lines turns the directory of lines of business into catalog data (S5).
// Every text must be one of the table, every text of the table must be used,
// and the line a text names must be in the directory under the name the table
// expects.
func (s *supplements) lines(entries []LineEntry, parts []Part) ([]catalog.LineOfBusinessData, error) {
	byCode := make(map[string]LineEntry, len(entries))
	for _, e := range entries {
		byCode[e.Code] = e
	}
	used := make([]bool, len(s.groups))
	out := make([]catalog.LineOfBusinessData, 0, len(entries))
	for _, e := range entries {
		i := slices.IndexFunc(s.groups, func(r groupRule) bool { return r.covers(s.release) && r.fullText() == squash(e.Group) })
		if i < 0 {
			return nil, &SupplementError{ID: "S5", Where: onPage(e.Page, "line "+e.Code), Reason: "the text of the group is not one the supplement knows", Err: ErrUnknownText}
		}
		used[i] = true
		r := &s.groups[i]
		line := catalog.LineOfBusinessData{Code: e.Code, NoLineRecords: r.noLineRecords || r.none && !hasLinePage(parts, e.Code)}
		if r.group != "" {
			target, ok := byCode[r.group]
			switch {
			case !ok:
				return nil, &SupplementError{ID: "S5", Where: onPage(e.Page, "line "+e.Code), Reason: "the line its group text names is not in the directory"}
			case !containsPhrase(target.Name, r.name):
				return nil, &SupplementError{ID: "S5", Where: onPage(target.Page, "line "+target.Code), Reason: "a group text names this line, but the line has another name"}
			}
			if r.group != e.Code {
				line.Group = r.group
			}
		}
		out = append(out, line)
	}
	for i := range s.groups {
		if !used[i] && s.groups[i].covers(s.release) {
			return nil, &SupplementError{ID: "S5", Where: fmt.Sprintf("group text %d of the supplement", i+1), Reason: "no line of the directory carries this text any more"}
		}
	}
	return out, nil
}

// slots returns the version slots of the header with record type and line
// (S6). The catalog does not carry slots yet (they come with the choice by
// header version); Build runs this, so that a changed page breaks the build.
// A rule written for other releases is neither applied nor looked for.
func (s *supplements) slots(slots []Slot, parts []Part) ([]Slot, error) {
	out := slices.Clone(slots)
	usedHeadings := make([]bool, len(s.headings))
	usedNamed := make([]bool, len(s.named))
	usedTexts := make([]bool, len(s.texts))
	for i := range s.headings {
		usedHeadings[i] = !s.headings[i].covers(s.release)
	}
	for i := range s.named {
		usedNamed[i] = !s.named[i].covers(s.release)
	}
	for i := range s.texts {
		usedTexts[i] = !s.texts[i].covers(s.release)
	}
	for i := range out {
		sl := &out[i]
		var reason string
		var err error
		switch {
		case sl.RecordType == "":
			reason, err = s.byName(sl, parts, usedNamed)
		case sl.Line == "":
			reason = s.byHeading(sl, parts, usedHeadings, usedTexts)
		}
		if reason != "" {
			return nil, &SupplementError{ID: "S6", Where: onPage(sl.Page, fmt.Sprintf("slot at position %d of part %s", sl.Pos, sl.Part)), Reason: reason, Err: err}
		}
	}
	for i := range s.headings {
		if !usedHeadings[i] {
			return nil, &SupplementError{ID: "S6", Where: fmt.Sprintf("heading %d of the supplement", i+1), Reason: "no slot sits below this heading any more"}
		}
	}
	for i := range s.named {
		if !usedNamed[i] {
			return nil, &SupplementError{ID: "S6", Where: fmt.Sprintf("named slot %d of the supplement", i+1), Reason: "no slot has this text any more"}
		}
	}
	for i := range s.texts {
		if !usedTexts[i] {
			return nil, &SupplementError{ID: "S6", Where: fmt.Sprintf("text %d of the slots without heading in the supplement", i+1), Reason: "no slot has this text any more"}
		}
	}
	return out, nil
}

// byName sets record type and line of a slot that names neither, from its
// text. It returns why it cannot, or "".
func (s *supplements) byName(sl *Slot, parts []Part, used []bool) (string, error) {
	j := slices.IndexFunc(s.named, func(r namedSlotRule) bool { return r.name == squash(sl.Name) })
	if j < 0 {
		return "the slot names no record type and its text is not one the supplement knows", ErrUnknownText
	}
	r := &s.named[j]
	if !slices.ContainsFunc(parts, func(p Part) bool {
		return p.RecordType == r.recordType && p.Line == r.line && squash(p.Title) == r.title
	}) {
		return "no page of the record type the slot means has the title the supplement relies on", nil
	}
	used[j] = true
	sl.RecordType, sl.Line = r.recordType, r.line
	return "", nil
}

// byHeading sets the line of a slot that names none, from its heading, or from
// its text if it sits under no heading. It returns why it cannot, or "" (also
// for a slot of a record type without lines below another heading, which keeps
// no line).
func (s *supplements) byHeading(sl *Slot, parts []Part, used, usedTexts []bool) string {
	j := slices.IndexFunc(s.headings, func(r headingRule) bool { return r.covers(s.release) && r.heading == squash(sl.Heading) })
	switch {
	case j >= 0:
		r := &s.headings[j]
		used[j] = true
		sl.Line = r.line
		if !slices.ContainsFunc(parts, func(p Part) bool {
			return p.RecordType == sl.RecordType && p.Line == sl.Line && (r.evidence == nil || hasEvidence(p, *r.evidence))
		}) {
			return "the description has no page of the record type for the line the heading names, or it lacks the evidence"
		}
	case sl.Heading == "" && hasLinePages(sl.RecordType, parts):
		return s.byText(sl, parts, usedTexts)
	case hasLinePages(sl.RecordType, parts):
		return "the slot of a record type with lines names no line, and its heading is not one the supplement knows"
	}
	return ""
}

// byText sets the line of a slot below no heading from its text.
func (s *supplements) byText(sl *Slot, parts []Part, used []bool) string {
	k := slices.IndexFunc(s.texts, func(r textSlotRule) bool {
		return r.covers(s.release) && r.recordType == sl.RecordType && r.text == squash(sl.Name)
	})
	if k < 0 {
		return "the slot of a record type with lines names no line, sits below no heading, and its text is not one the supplement knows"
	}
	r := &s.texts[k]
	used[k] = true
	sl.Line = r.line
	if !slices.ContainsFunc(parts, func(p Part) bool { return p.RecordType == sl.RecordType && p.Line == sl.Line }) {
		return "the description has no page of the record type for the line the text names"
	}
	return ""
}

// hasLinePage reports whether the description has a page of the line of
// business in one of the record types that fall back to the general records of
// a line without pages of its own (wire.HasFallback).
func hasLinePage(parts []Part, line string) bool {
	return slices.ContainsFunc(parts, func(p Part) bool {
		return p.Line == line && wire.HasFallback(p.RecordType)
	})
}

// hasLinePages reports whether the record type is per line of business: the
// description has pages of it with a line.
func hasLinePages(recordType string, parts []Part) bool {
	return hasLines(recordType) || slices.ContainsFunc(parts, func(p Part) bool { return p.RecordType == recordType && p.Line != "" })
}

// unpublishedRule is T3: a record type that a field of another record names and
// that no page describes.
type unpublishedRule struct {
	recordType string // the record type that has no page
	holder     string // the record type whose field names it
	part       string // the part of the holder
	evidence   fieldEvidence
}

// checkUnpublished applies T3: the field is where it was, and still no part of
// the record type is described.
func (s *supplements) checkUnpublished(parts []Part) error {
	for i := range s.unpublished {
		r := &s.unpublished[i]
		fail := func(where, reason string) error {
			return &SupplementError{ID: "T3", Where: where, Reason: reason}
		}
		if slices.ContainsFunc(parts, func(p Part) bool { return p.RecordType == r.recordType }) {
			return fail("record type "+r.recordType, "the description has a page of the record type now: the supplement is no longer true")
		}
		h := slices.IndexFunc(parts, func(p Part) bool { return p.RecordType == r.holder && p.Number == r.part })
		if h < 0 {
			return fail("record type "+r.recordType, "the description has no part of the record that names it")
		}
		placed, err := place(parts[h])
		if err != nil {
			return err
		}
		if reason := r.evidence.check(placed); reason != "" {
			return fail(inPart(parts[h], r.evidence.pos), reason)
		}
	}
	return nil
}

// measureRule is S13: a field that holds a quantity links an appendix that
// explains the quantity, and the description takes the appendix for the value
// table of the field. The keys of such an appendix are shorter than the field
// and cannot be its values.
type measureRule struct {
	recordType, line, subtype, part string
	evidence                        fieldEvidence
	appendix                        int
	scope
}

func (r *measureRule) key() string {
	return fmt.Sprintf("S13/%s.%s.%s/%s@%d", r.recordType, r.line, r.subtype, r.part, r.evidence.pos)
}

// dropMeasureTables applies S13 to the placed fields of a part, in place. The
// pages link the appendix, and the field loses it.
func (s *supplements) dropMeasureTables(p Part, fields, out []placed) error {
	for i := range s.measures {
		r := &s.measures[i]
		if !r.covers(s.release) || r.recordType != p.RecordType || r.line != p.Line || r.subtype != p.Subtype || r.part != p.Number {
			continue
		}
		s.mark(r.key())
		reason := r.evidence.check(fields)
		for j := 0; reason == "" && j < len(out); j++ {
			if out[j].pos == r.evidence.pos {
				reason = s.dropMeasureTable(r, &out[j].src)
			}
		}
		if reason != "" {
			return &SupplementError{ID: "S13", Where: inPart(p, r.evidence.pos), Reason: reason}
		}
		s.note(r.evidence.pos, nameAt(fields, r.evidence.pos), "S13", fmt.Sprintf("Appendix %d explains a quantity and is no value table of this field", r.appendix))
	}
	return nil
}

// dropMeasureTable takes the table from the field and returns "" or what is not as the rule expects.
func (s *supplements) dropMeasureTable(r *measureRule, f *Field) string {
	const tooLong = "a key is as long as the field, so it could be a value of it"
	switch {
	case f.Appendix != r.appendix:
		return "the field does not link the appendix"
	case !s.published[r.appendix]:
		return "the release does not publish the appendix"
	case s.keyLen[r.appendix] >= r.evidence.length:
		return tooLong
	default:
		f.Appendix = 0
	}
	return ""
}

// longestKey is the length of the longest key of the entries.
func longestKey(entries []catalog.Entry) int {
	n := 0
	for _, e := range entries {
		n = max(n, len(e.Key))
	}
	return n
}

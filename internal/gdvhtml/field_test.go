// SPDX-License-Identifier: MIT

package gdvhtml

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
)

// spec is a field of a test part; number and address follow from the order.
type spec struct {
	name   string
	kind   string
	length int
	remark string
}

func (s spec) row(nr, pos int) row { return row{nr, s.name, s.kind, s.length, pos, s.remark} }

func partOfSpecs(specs ...spec) partFx {
	p := partFx{number: "1"}
	pos := 1
	for i, s := range specs {
		p.rows = append(p.rows, s.row(i+1, pos))
		pos += s.length
	}
	return p
}

// readFields reads a page whose single part has the given fields.
func readFields(t *testing.T, specs ...spec) []gdvdesc.Field {
	t.Helper()
	p := page()
	p.parts = []partFx{partOfSpecs(specs...)}
	d := mustRead(t, oneRecord(p))
	return d.Parts[0].Fields
}

func TestReadKindOfAFieldIsDateOnlyForEightByteNumbersWithTheDatePattern(t *testing.T) {
	tests := []struct {
		name string
		spec spec
		want catalog.Kind
	}{
		{"a date", spec{"Beginn", "N", 8, "Tag/Monat/Jahr (TTMMJJJJ)<br>"}, catalog.Date},
		{"the pattern in the middle of a remark", spec{"Ende", "N", 8, `Sollten Tag und/oder Monat nicht vorhanden sein, muss "00" geschl&uuml;sselt werden<br>Tag/Monat/Jahr (TTMMJJJJ)<br>`}, catalog.Date},
		{"eight bytes without the pattern", spec{"Nummer", "N", 8, "Laufende Nummer"}, catalog.Numeric},
		{"the pattern, but another length", spec{"Zeitraum", "N", 16, "Tag/Monat/Jahr (TTMMJJJJ), 2 * 8 Byte"}, catalog.Numeric},
		{"the pattern in a text field", spec{"Text", "AN", 8, "Tag/Monat/Jahr (TTMMJJJJ)"}, catalog.Alphanumeric},
		{"a number", spec{"Betrag", "N", 11, ""}, catalog.Numeric},
		{"a text", spec{"Name", "AN", 30, ""}, catalog.Alphanumeric},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := readFields(t, tt.spec)[0].Kind; got != tt.want {
				t.Errorf("kind = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestReadDecimalsComeFromTheRemark(t *testing.T) {
	tests := []struct {
		name   string
		kind   string
		remark string
		want   int
	}{
		{"in brackets", "N", "Beitrag (3,2 Stellen)", 2},
		{"without brackets", "N", "Todesfall in %<br>6,4 Stellen", 4},
		{"counted in bytes", "N", "einmalig in % (3,3 Byte)", 3},
		{"a space after the comma", "N", "Wertzuschlag (5, 2 Stellen)", 2},
		{"glued to the text before", "N", "Anteil in %(2,3 Stellen)", 3},
		{"no decimals", "N", "Summe (9,0 Stellen)", 0},
		{"the same in several places", "N", "Teil 1 = Personen (12,2 Stellen), Teil 2 = Sach (12,2 Stellen)", 2},
		{"no statement", "N", "Beitrag", 0},
		{"two numbers that are no statement", "N", "Schl&uuml;ssel 3,2 oder 1,5", 0},
		{"a text field", "AN", "Text (3,2 Stellen)", 0},
		{"brackets without the word", "N", "Rente (12,2)", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := readFields(t, spec{"Feld", tt.kind, 14, tt.remark})[0].Decimals; got != tt.want {
				t.Errorf("decimals = %d, want %d", got, tt.want)
			}
		})
	}
}

// A remark that states two different numbers of decimals (the page of 0230.140
// in release 2013 copies the statement of the row above) is not read as either:
// the field is disputed, has no decimals, and only a supplement of gdvdesc
// decides it.
func TestReadMarksRemarksWithTwoDifferentDecimalsAsDisputed(t *testing.T) {
	tests := []struct {
		name         string
		remark       string
		wantDisputed bool
		wantDecimals int
	}{
		{"two different statements", "A (12,2 Stellen) B (12,3 Stellen)", true, 0},
		{"the first one is the page's, the second a copy", "(10,2 Stellen) (12,0 Stellen)", true, 0},
		{"the same statement twice", "(10,2 Stellen) (10,2 Stellen)", false, 2},
		{"one statement", "(10,2 Stellen)", false, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := readFields(t, spec{"Feld", "N", 12, tt.remark})[0]
			if f.DecimalsDisputed != tt.wantDisputed || f.Decimals != tt.wantDecimals {
				t.Errorf("disputed %t decimals %d, want %t and %d", f.DecimalsDisputed, f.Decimals, tt.wantDisputed, tt.wantDecimals)
			}
		})
	}
}

func TestReadDecimalsFollowAReferenceToAnotherField(t *testing.T) {
	tests := []struct {
		name   string
		fields []spec
		want   int
	}{
		{"a reference with the word for", []spec{
			{"Abschlussprovision", "N", 5, "(3,2 Stellen)"},
			{"Bestandspflegeprovision", "N", 5, "s. Erl&auml;uterung f&uuml;r Abschlussprovision"},
		}, 2},
		{"the plural and another form", []spec{
			{"Abschlussprovision", "N", 5, "(3,3 Stellen)"},
			{"Bestandspflegeprovision", "N", 5, "s. Erl&auml;uterungen f&uuml;r Abschlussprovision"},
		}, 3},
		{"a name that goes on", []spec{
			{"Deckungssumme 1 in W&auml;hrungseinheiten", "N", 14, "(12,2 Stellen)"},
			{"Deckungssumme 2 in W&auml;hrungseinheiten", "N", 14, "siehe Erl&auml;uterung Deckungssumme 1"},
		}, 2},
		{"a reference with text after the name", []spec{
			{"Deckungssumme 1", "N", 14, "(12,2 Stellen)"},
			{"Deckungssumme 2", "N", 14, "siehe Erl&auml;uterung Deckungssumme 1 es gilt der Schl&uuml;ssel aus Feld 4"},
		}, 2},
		{"a reference to a field without a statement", []spec{
			{"Betrag 1", "N", 11, ""},
			{"Betrag 2", "N", 11, "siehe Erl&auml;uterung Betrag 1"},
		}, 0},
		{"a name that goes on differently after its first words", []spec{
			{"Deckungssumme 1 in Tausend W&auml;hrungseinheiten", "N", 14, "(12,2 Stellen)"},
			{"Deckungssumme 2 in Tausend W&auml;hrungseinheiten", "N", 14, "siehe Erl&auml;uterung Deckungssumme 1 es gilt der W&auml;hrungsschl&uuml;ssel aus Feld 4"},
			{"Deckungssumme 3 in Tausend W&auml;hrungseinheiten", "N", 14, "siehe Erl&auml;uterung Deckungssumme 1 es gilt der W&auml;hrungsschl&uuml;ssel aus Feld 4"},
		}, 2},
		{"a name with a letter missing", []spec{
			{"Abschlusprovision", "N", 5, "(3,2 Stellen)"},
			{"Bestandspflegeprovision", "N", 5, "s. Erl&auml;uterungen f&uuml;r Abschlussprovision"},
		}, 2},
		{"a name with a letter too many", []spec{
			{"Abschlusssprovision", "N", 5, "(3,3 Stellen)"},
			{"Bestandspflegeprovision", "N", 5, "s. Erl&auml;uterungen f&uuml;r Abschlussprovision"},
		}, 3},
		{"a name with a letter changed", []spec{
			{"Abschlussprovisiom", "N", 5, "(3,1 Stellen)"},
			{"Bestandspflegeprovision", "N", 5, "s. Erl&auml;uterungen f&uuml;r Abschlussprovision"},
		}, 1},
		{"a statement of its own wins", []spec{
			{"Abschlussprovision", "N", 5, "(3,2 Stellen)"},
			{"Folgeprovision", "N", 5, "s. Erl&auml;uterung f&uuml;r Abschlussprovision (4,1 Stellen)"},
		}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fields := readFields(t, tt.fields...)
			if got := fields[len(fields)-1].Decimals; got != tt.want {
				t.Errorf("decimals = %d, want %d", got, tt.want)
			}
		})
	}
}

// A remark that sends the reader to a field the reader cannot find would
// silently give 0 places.
func TestReadRefusesAReferenceItCannotResolve(t *testing.T) {
	tests := []struct {
		name   string
		fields []spec
	}{
		{"a reference to nothing", []spec{{"Betrag 2", "N", 11, "siehe Erl&auml;uterung Betrag 1"}}},
		{"a reference to a field of another kind", []spec{
			{"Betrag 1", "AN", 11, "(12,2 Stellen)"},
			{"Betrag 2", "N", 11, "siehe Erl&auml;uterung Betrag 1"},
		}},
		{"a reference to a field after it", []spec{
			{"Betrag 2", "N", 11, "siehe Erl&auml;uterung Betrag 1"},
			{"Betrag 1", "N", 11, "(12,2 Stellen)"},
		}},
		{"two fields that are equally near", []spec{
			{"Summe 1 in Euro", "N", 11, "(12,2 Stellen)"},
			{"Summe 1 in Dollar", "N", 11, "(9,1 Stellen)"},
			{"Summe 2", "N", 11, "siehe Erl&auml;uterung Summe 1 in Pfund"},
		}},
		{"a long name two letters off", []spec{
			{"Abschlusprovisiom", "N", 5, "(3,2 Stellen)"},
			{"Bestandspflegeprovision", "N", 5, "s. Erl&auml;uterungen f&uuml;r Abschlussprovision"},
		}},
		{"short words one letter off", []spec{
			{"Betrag 1", "N", 11, "(12,2 Stellen)"},
			{"Betrag 2", "N", 11, "siehe Erl&auml;uterung Betrag 3"},
		}},
		{"only the first word in common", []spec{
			{"Betrag alt", "N", 11, "(12,2 Stellen)"},
			{"Betrag neu", "N", 11, "siehe Erl&auml;uterung Betrag sonst"},
		}},
		{"a reference to a disputed field", []spec{
			{"Betrag 1", "N", 11, "(9,2 Stellen) (11,0 Stellen)"},
			{"Betrag 2", "N", 11, "siehe Erl&auml;uterung Betrag 1"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := page()
			p.parts = []partFx{partOfSpecs(tt.fields...)}
			_, err := Read(oneRecord(p).fs(t))
			if !errors.Is(err, ErrFormat) || !strings.Contains(err.Error(), "part 1, row") {
				t.Errorf("Read error = %v, want ErrFormat naming the row", err)
			}
		})
	}
}

func TestReadMarksOnlyTheFillerRowsAsPlaceholders(t *testing.T) {
	const filler = "Leerstellen Freie Stellen f&uuml;r weitere Belegung"
	tests := []struct {
		name string
		spec spec
		want bool
	}{
		{"the filler", spec{"Leerstellen", "AN", 10, filler}, true},
		{"filler with more text", spec{"Leerstellen", "AN", 10, filler + " oder mehr"}, true},
		{"a field with that name and no remark", spec{"Leerstellen", "AN", 10, ""}, false},
		{"a field of a group named so", spec{"- Leerstellen", "AN", 10, ""}, false},
		{"another field with that remark", spec{"Reserve", "AN", 10, filler}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := readFields(t, tt.spec)[0].Placeholder; got != tt.want {
				t.Errorf("placeholder = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestReadDropsTheMarkerOfFieldsInAGroup(t *testing.T) {
	fields := readFields(t,
		spec{"Steuerart", "AN", 3, ""},
		spec{"- Steuerkategorie", "AN", 3, ""},
		spec{"- - Vorzeichen", "AN", 1, ""},
		spec{"Ost-West-Zuschlag", "AN", 1, ""},
		spec{"-", "AN", 1, ""},
	)
	var got []string
	for _, f := range fields {
		got = append(got, f.Name)
	}
	want := []string{"Steuerart", "Steuerkategorie", "Vorzeichen", "Ost-West-Zuschlag", "-"}
	if !slices.Equal(got, want) {
		t.Errorf("names = %q, want %q", got, want)
	}
}

func TestReadAppendixReferenceIsTheLinkToTheAppendixPage(t *testing.T) {
	tests := []struct {
		name   string
		remark string
		want   int
	}{
		{"a link", `Status<br><a href="anl24.htm">siehe Anlage 24</a>`, 24},
		{"the same link twice", `<a href="anl2.htm">siehe Anlage 2</a> <a href="anl2.htm">Anlage 2</a>`, 2},
		{"in capitals", `<A HREF="anl7.htm">siehe Anlage 7</A>`, 7},
		{"text without a link", "siehe Anlage 24", 0},
		{"a link elsewhere", `<a href="http://example.invalid/anl24.htm">siehe dort</a>`, 0},
		{"no remark", "", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := readFields(t, spec{"Feld", "AN", 2, tt.remark})[0].Appendix; got != tt.want {
				t.Errorf("appendix = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestReadRefusesAFieldThatLinksTwoAppendices(t *testing.T) {
	p := page()
	p.parts = []partFx{partOfSpecs(spec{"Feld", "AN", 2, `<a href="anl1.htm">1</a> <a href="anl2.htm">2</a>`})}
	_, err := Read(oneRecord(p).fs(t))
	if !errors.Is(err, ErrFormat) || !strings.Contains(err.Error(), "part 1, row") {
		t.Errorf("Read error = %v, want ErrFormat naming the row", err)
	}
}

// Entries of an inline value table are written "key =", a line break and the
// meaning, each ended by a plain <br>; prose that mentions a key ("1 = ja")
// stays on one line.
func TestReadInlineValueTables(t *testing.T) {
	entry := func(key, text string) string { return key + " =\r\n\t\t\t     " + text }
	tests := []struct {
		name   string
		remark string
		want   []catalog.Entry
	}{
		{"two entries", entry("0", "nein") + "<br>" + entry("1", "ja"), []catalog.Entry{{Key: "0", Text: "nein"}, {Key: "1", Text: "ja"}}},
		{"prose before the entries", "Kennzeichen f&uuml;r Vertr&auml;ge<br xmlns:java=\"x\">\r\n<br>" + entry("1", "VU") + "<br>" + entry("2", "Vermittler"), []catalog.Entry{{Key: "1", Text: "VU"}, {Key: "2", Text: "Vermittler"}}},
		{"keys that are signs and letters", entry("-", "Negativ") + "<br>" + entry("+", "Positiv") + "<br>" + entry("blank", "ohne"), []catalog.Entry{{Key: "-", Text: "Negativ"}, {Key: "+", Text: "Positiv"}, {Key: "blank", Text: "ohne"}}},
		{"a meaning with an equals sign and entities", entry("010", "JaNein (0=Nein, 1=Ja) &amp; mehr"), []catalog.Entry{{Key: "010", Text: "JaNein (0=Nein, 1=Ja) & mehr"}}},
		{"white space in the meaning", entry("1", "ein   Text\r\n   &uuml;ber zwei  Zeilen"), []catalog.Entry{{Key: "1", Text: "ein Text über zwei Zeilen"}}},
		{"order of the page, not of the keys", entry("2", "b") + "<br>" + entry("1", "a"), []catalog.Entry{{Key: "2", Text: "b"}, {Key: "1", Text: "a"}}},
		{"the last line without a closing tag", entry("1", "ja"), []catalog.Entry{{Key: "1", Text: "ja"}}},
		{"prose that names keys", "Kennzeichen<br xmlns:java=\"x\">1 = geb&uuml;ndelt<br>", nil},
		{"prose with an equals sign", "KFZ = 050", nil},
		{"no remark", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := readFields(t, spec{"Feld", "AN", 3, tt.remark})[0].Entries
			if !slices.Equal(got, tt.want) {
				t.Errorf("entries = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReadRefusesAnEntryWithoutAMeaning(t *testing.T) {
	p := page()
	p.parts = []partFx{partOfSpecs(spec{"Feld", "AN", 1, "1 =\r\n   <br>2 =\r\n   zwei"})}
	if _, err := Read(oneRecord(p).fs(t)); !errors.Is(err, ErrFormat) {
		t.Errorf("Read error = %v, want ErrFormat", err)
	}
}

func TestReadRefusesNumbersTooLargeToRead(t *testing.T) {
	tests := []struct {
		name   string
		remark string
	}{
		{"decimals", "Betrag (12,99999999999999999999 Stellen)"},
		{"appendix", `<a href="anl99999999999999999999.htm">siehe Anlage</a>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := page()
			p.parts = []partFx{partOfSpecs(spec{"Feld", "N", 14, tt.remark})}
			if _, err := Read(oneRecord(p).fs(t)); !errors.Is(err, ErrFormat) {
				t.Errorf("Read error = %v, want ErrFormat", err)
			}
		})
	}
}

// A word counts as the same with one letter off only from 8 bytes on: at 7
// bytes a difference of one letter is another word.
func TestSameWordTakesALongWordOneLetterOffAndNoShorterOne(t *testing.T) {
	tests := []struct {
		a, b string
		want bool
	}{
		{"Beitrag", "Beitrag", true},
		{"Beitrag", "Beitrage", false},  // 7 and 8 bytes
		{"Beitrag", "Beitrar", false},   // 7 bytes, one changed
		{"Beitrags", "Beitrag", false},  // 8 and 7 bytes
		{"Beitrags", "Beitrage", true},  // 8 bytes, one changed
		{"Beitragsx", "Beitrags", true}, // 9 and 8 bytes, one more
		{"Beitrags", "Beitragsxy", false},
		{"Beitrags", "Zeitrags", true},
		{"Beitrags", "Zeitraum", false},
		{"", "", true},
		{"Beitrags", "", false},
	}
	for _, tt := range tests {
		if got := sameWord(tt.a, tt.b); got != tt.want {
			t.Errorf("sameWord(%q, %q) = %t, want %t", tt.a, tt.b, got, tt.want)
		}
		if got := sameWord(tt.b, tt.a); got != tt.want {
			t.Errorf("sameWord(%q, %q) = %t, want %t", tt.b, tt.a, got, tt.want)
		}
	}
}

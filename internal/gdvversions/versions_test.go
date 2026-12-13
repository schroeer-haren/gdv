// SPDX-License-Identifier: MIT

package gdvversions

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// The invented text has the shape of `pdftotext -layout` on the version
// directory: a header row with the dates of the releases, then one row per
// record type with its versions under the dates, right-aligned columns that
// differ from page to page, a line of business that holds for the rows
// below it, and a page start marked by a "Stand" line.
const sample = `                                                          Stand: 01.12.2023

Satzart Sparte Klartext          Sparten-   Baustein         01.07.2018   01.12.2023
 0001   Vorsatz                                                  2.4         2.5
0210   Unfall                     030                            1.8         1.9
0220                                                             2.4         2.5
0221                                                                         1.2
0210   Leben                      010                            1.8         1.9
0220                                         Bezugsrechte        2.1         2.2
0220                                         Auszahlung          2.2         2.2
                                                    Stand: 01.12.2023

0230   Fonds                      010                                   1.0
0300   Beteiligung                                          1.3         1.4
`

func TestParseReadsDatesAndRowsWithTheirLinesAndColumns(t *testing.T) {
	tab, err := Parse(sample)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(tab.Dates, " "); got != "2018-07-01 2023-12-01" {
		t.Errorf("dates = %q", got)
	}
	type want struct{ rt, line, v18, v23 string }
	wants := []want{
		{"0001", "", "2.4", "2.5"},
		{"0210", "030", "1.8", "1.9"},
		{"0220", "030", "2.4", "2.5"},
		{"0221", "030", "", "1.2"},
		{"0210", "010", "1.8", "1.9"},
		{"0220", "010", "2.1", "2.2"},
		{"0220", "010", "2.2", "2.2"},
		{"0230", "010", "", "1.0"},
		{"0300", "010", "1.3", "1.4"},
	}
	if len(tab.Rows) != len(wants) {
		t.Fatalf("%d rows, want %d: %+v", len(tab.Rows), len(wants), tab.Rows)
	}
	for i, w := range wants {
		r := tab.Rows[i]
		if r.RecordType != w.rt || r.Line != w.line || r.Versions[0] != w.v18 || r.Versions[1] != w.v23 {
			t.Errorf("row %d = %+v, want %+v", i, r, w)
		}
	}
}

func TestParseTakesTheLatestColumnsFromTheRightOnEveryPage(t *testing.T) {
	// the second page has one column less to the left: from the right the
	// columns are the same
	tab, err := Parse(sample)
	if err != nil {
		t.Fatal(err)
	}
	last := tab.Rows[len(tab.Rows)-1]
	if last.Versions[0] != "1.3" || last.Versions[1] != "1.4" {
		t.Errorf("last row = %+v", last)
	}
}

func TestParseRefusesTextThatIsNoDirectory(t *testing.T) {
	for name, text := range map[string]string{
		"empty":               "",
		"no header":           "0001 Vorsatz   2.4  2.5\n",
		"header, no rows":     "Satzart Sparte 01.07.2018 01.12.2023\n",
		"a date that is none": "Satzart Sparte 31.02.2018 01.12.2023\n0001 Vorsatz 2.4 2.5\n",
		"too many columns":    "Satzart Sparte 01.07.2018 01.12.2023\n0001 V 1.0 1.1 1.2\n",
		"too large":           strings.Repeat("x", maxBytes+1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(text); !errors.Is(err, ErrFormat) {
				t.Errorf("err = %v, want ErrFormat", err)
			}
		})
	}
}

// The subtype of life, health and building savings (the "Wagnisart" column) and
// the parts for annuities and payouts (the "Baustein" column) are rows of their
// own below the line; a row that names neither has the subtype of the row above,
// and a new line starts without one.
func lifeSample() string {
	return strings.Join([]string{
		"                      Stand: 01.12.2023",
		"Satzart Sparte Klartext          Sparten-   Wagnisart  Baustein       01.07.2018   01.12.2023",
		at(" 0210   Leben                      010", "1.8", 80, "1.9", 90),
		at(" 0220                                         0", "2.0", 80, "2.1", 90),
		at(" 0220                                         1 und 3", "2.1", 80, "2.2", 90),
		at(" 0221", "1.0", 80, "1.0", 90),
		at(" 0220                                                    Bezugsrechte", "2.1", 80, "2.2", 90),
		"                                                         Zukünftige",
		at(" 0220                                                    Summenänderungen", "2.1", 80, "2.2", 90),
		at(" 0220                                         4 und 8", "2.1", 80, "2.2", 90),
		at(" 0220                                         9", "2.1", 80, "2.2", 90),
		at(" 0225   Leben/Rente-Leistungsarten", "1.0", 80),
		at(" 0210   Investmentfonds", "1.1", 80, "1.2", 90),
		at(" 0270", "1.2", 80, "1.2", 90),
		at("", "1.0", 80, "1.0", 90),
	}, "\n")
}

func TestParseReadsSubtypeAndPartOfLifeRowsAndNothingMoreThanThat(t *testing.T) {
	tab, err := Parse(lifeSample())
	if err != nil {
		t.Fatal(err)
	}
	type want struct{ rt, line, subtype, part, v18 string }
	wants := []want{
		{"0210", "010", "", "", "1.8"},
		{"0220", "010", "0", "", "2.0"},
		{"0220", "010", "13", "", "2.1"},
		{"0221", "010", "13", "", "1.0"}, // the subtype of the row above
		{"0220", "010", "13", "bezugsrechte", "2.1"},
		{"0220", "010", "13", "summenänderungen", "2.1"},
		{"0220", "010", "48", "", "2.1"},
		{"0220", "010", "9", "", "2.1"}, // the digits 0 and 9 are subtypes too, not text
		{"0225", "010", "", "", "1.0"},  // other record types keep no subtype and no part
		{"0210", "", "", "", "1.1"},     // a section without a line code: its line is unknown
		{"0270", "", "", "", "1.2"},
		{"", "", "", "", "1.0"}, // no record type: kept, not dropped
	}
	if len(tab.Rows) != len(wants) {
		t.Fatalf("%d rows, want %d: %+v", len(tab.Rows), len(wants), tab.Rows)
	}
	for i, w := range wants {
		r := tab.Rows[i]
		if r.RecordType != w.rt || r.Line != w.line || r.Subtype != w.subtype || r.Part != w.part || r.Versions[0] != w.v18 {
			t.Errorf("row %d = %+v, want %+v", i, r, w)
		}
	}
}

// at puts versions at the columns that end at the given positions.
func at(head string, cells ...any) string {
	line := head
	for i := 0; i < len(cells); i += 2 {
		v, end := cells[i].(string), cells[i+1].(int)
		line += strings.Repeat(" ", max(1, end-len(v)-len(line))) + v
	}
	return line
}

func TestParseTakesAVersionOnlyAsAWholeWordAndTheSameColumnWithinOneCharacter(t *testing.T) {
	text := strings.Join([]string{
		"Satzart Sparte 01.07.2018 01.12.2023",
		at("0001 Vorsatz v2.4 name1.5", "2.4", 60, "2.5", 70), // tokens inside words are no versions
		at("0100 Adressteil", "2.3", 61, "2.3", 71),           // one character off: the same column
		at("0200 Vertrag", "2.5", 60, "2.5", 69),
		at("0300 Satz", "1.5", 70), // no version in the older column
	}, "\n")
	tab, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range tab.Rows {
		got = append(got, r.RecordType+":"+r.Versions[0]+"/"+r.Versions[1])
	}
	want := []string{"0001:2.4/2.5", "0100:2.3/2.3", "0200:2.5/2.5", "0300:/1.5"}
	if !slices.Equal(got, want) {
		t.Errorf("rows = %v, want %v", got, want)
	}
}

func TestParseRefusesColumnsTwoCharactersApart(t *testing.T) {
	// ends two apart are two columns: with two dates a third one is too many
	text := strings.Join([]string{
		"Satzart Sparte 01.07.2018 01.12.2023",
		at("0001 A", "2.4", 60, "2.5", 70),
		at("0100 B", "2.3", 62, "2.3", 70),
	}, "\n")
	if _, err := Parse(text); !errors.Is(err, ErrFormat) {
		t.Errorf("err = %v, want ErrFormat", err)
	}
}

func TestParseKeepsARowWithoutAVersionAndIgnoresTextThatIsNoRow(t *testing.T) {
	text := strings.Join([]string{
		"Satzart Sparte 01.07.2018 01.12.2023",
		"Ein Hinweis ohne Satzart 1.5 und 2.5",
		"0300 Beteiligung",
		at("0400", "1.7", 70),
	}, "\n")
	tab, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(tab.Rows) != 2 || tab.Rows[0].RecordType != "0300" || tab.Rows[0].Versions[0] != "" || tab.Rows[0].Versions[1] != "" || tab.Rows[1].Versions[1] != "1.7" {
		t.Errorf("rows = %+v, want 0300 without versions and 0400 with one", tab.Rows)
	}
}

func TestParseTakesALineCodeAnywhereBeforeTheVersionsAndAVersionAtTheStartOfALine(t *testing.T) {
	text := strings.Join([]string{
		"Satzart Sparte 01.07.2015 01.07.2018 01.12.2023",
		at("0210 010", "1.8", 70, "1.9", 80), // the code is the first word
		at("0211", "1.0", 70, "1.0", 80),
		"1.0", // a version in the first column of the line, no record type
	}, "\n")
	tab, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(tab.Rows) != 3 || tab.Rows[0].Line != "010" || tab.Rows[1].Line != "010" || tab.Rows[2].RecordType != "" || tab.Rows[2].Versions[0] != "1.0" {
		t.Errorf("rows = %+v", tab.Rows)
	}
}

func TestParseAcceptsTextOfExactlyTheLimit(t *testing.T) {
	head := "Satzart Sparte 01.07.2018 01.12.2023\n0001 Vorsatz 2.4 2.5\n"
	if _, err := Parse(head + strings.Repeat(" ", maxBytes-len(head))); err != nil {
		t.Errorf("text of %d bytes: %v", maxBytes, err)
	}
	if _, err := Parse(head + strings.Repeat(" ", maxBytes-len(head)+1)); !errors.Is(err, ErrFormat) {
		t.Errorf("text of %d bytes: %v, want ErrFormat", maxBytes+1, err)
	}
}

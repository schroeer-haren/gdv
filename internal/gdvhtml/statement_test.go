// SPDX-License-Identifier: MIT

package gdvhtml

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/internal/gdvdesc"
)

// statementRelease is an invented release of the statements, written in the
// markup of release 2005: "Abschnitt:", group rows of six cells, the titles of
// the indexes as paragraphs, Anlage 1 without the directory's meaning.
func statementRelease() releaseFx {
	slot := func(nr, pos int, name string) row {
		return row{nr, name, "AN", 3, pos, "Nummer der gelieferten Version"}
	}
	return releaseFx{
		stand:           "01.02.2005",
		paragraphTitles: true,
		records: []recordFx{
			{
				file: "ds3001.htm", title: "Vorsatz", satzart: "3001", version: "1.0", stand: "01.02.2005", label: "Abschnitt:",
				parts: []partFx{{number: "1", flat: true, rows: []any{
					row{1, "Satzart", "N", 4, 1, "konstant 3001"},
					sixCellHeading("Versionen"),
					slot(2, 5, "- Satzart 3010"),
					slot(3, 8, "- Satzart 3450"),
					row{4, "Leerstellen", "AN", 0, 11, "Leerstellen Freie Stellen für weitere Belegung"},
				}}},
			},
			{
				file: "ds3500.htm", title: "Abrechnung", satzart: "3500", version: "1.0", stand: "01.02.2005", label: "Abschnitt:",
				parts: []partFx{
					{number: "1", flat: true, rows: []any{
						row{1, "Satzart", "N", 4, 1, "konstant 3500"},
						row{2, "Satznummer", "AN", 1, 5, "konstant 1"},
						row{3, "Art", "AN", 1, 6, "siehe Anlage 1"},
						row{4, "Satznummer", "AN", 1, 7, "konstant 1"},
					}},
					{number: "2", flat: true, rows: []any{
						row{1, "Satzart", "N", 4, 1, "konstant 3500"},
					}},
				},
			},
		},
		appendix: []appendixFx{{number: 1, title: "Spartenverzeichnis", plain: true, stand: "01.02.2005", rows: []any{[3]string{"010", "Leben", "Leben"}}}},
	}
}

func mustReadStatement(t *testing.T, rel releaseFx) gdvdesc.Description {
	t.Helper()
	d, err := ReadStatement(rel.fs(t))
	if err != nil {
		t.Fatalf("ReadStatement: %v", err)
	}
	return d
}

func TestReadStatementMakesADescriptionOfTheStatementSet(t *testing.T) {
	d := mustReadStatement(t, statementRelease())
	if d.Set != gdvdesc.Statement || d.Release != "2005-02-01" {
		t.Errorf("set %v, release %q; want the statements of 2005-02-01", d.Set, d.Release)
	}
	var types []string
	for i := range d.Parts {
		types = append(types, d.Parts[i].RecordType+"/"+d.Parts[i].Number)
	}
	if want := []string{"3001/1", "3500/1", "3500/2"}; !slices.Equal(types, want) {
		t.Errorf("parts = %q, want %q", types, want)
	}
}

// The rows of the group "Versionen" in 3001 are ordinary fields: the slot rule
// is the header 0001's alone.
func TestReadStatementGroupRowsAreFieldsNotSlots(t *testing.T) {
	d := mustReadStatement(t, statementRelease())
	if len(d.Slots) != 0 {
		t.Errorf("slots = %+v, want none", d.Slots)
	}
	var names []string
	for _, f := range d.Parts[0].Fields {
		names = append(names, f.Name)
	}
	if want := []string{"Satzart", "Satzart 3010", "Satzart 3450", "Leerstellen"}; !slices.Equal(names, want) {
		t.Errorf("fields of 3001/1 = %q, want %q (without the marker of the group)", names, want)
	}
}

// Anlage 1 of the statements is a value table like the others, never the
// directory of the lines of business.
func TestReadStatementAppendix1IsATableNotTheLineDirectory(t *testing.T) {
	d := mustReadStatement(t, statementRelease())
	if len(d.Lines) != 0 {
		t.Errorf("lines = %+v, want none", d.Lines)
	}
	if len(d.Appendix) != 1 || d.Appendix[0].Number != 1 || len(d.Appendix[0].Entries) != 1 {
		t.Errorf("appendix = %+v, want the table of Anlage 1", d.Appendix)
	}
	// the portfolio reader reads the same appendix as the directory
	appendix := statementRelease().appendix
	appendix[0].stand = ""
	pages := releaseFx{stand: "01.12.2023", records: []recordFx{page()}, appendix: appendix}
	if got, err := Read(pages.fs(t)); err != nil || len(got.Lines) != 1 {
		t.Errorf("Read of Anlage 1: lines %d, err %v; want the directory", len(got.Lines), err)
	}
}

// The two readers each refuse the pages of the other: a statement read as the
// portfolio would put its Anlage 1 into the directory of the lines.
func TestEachReaderRefusesThePagesOfTheOther(t *testing.T) {
	if _, err := Read(statementRelease().fs(t)); !errors.Is(err, ErrFormat) {
		t.Errorf("Read of statement pages: err = %v, want ErrFormat", err)
	}
	_, err := ReadStatement(oneRecord(page()).fs(t))
	if !errors.Is(err, ErrFormat) {
		t.Errorf("ReadStatement of portfolio pages: err = %v, want ErrFormat", err)
	}
	if err != nil && !strings.Contains(err.Error(), "ds") {
		t.Errorf("err = %v, want the name of the page", err)
	}
}

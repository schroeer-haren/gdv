// SPDX-License-Identifier: MIT

package gdvhtml

import (
	"bytes"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
)

// ent is a row of an appendix table: key, meaning, group.
func ent(key, text, group string) [3]string { return [3]string{key, text, group} }

func withAppendix(a ...appendixFx) releaseFx {
	rel := oneRecord(page())
	rel.appendix = a
	return rel
}

func TestReadAppendixTables(t *testing.T) {
	d := mustRead(t, withAppendix(
		appendixFx{number: 5, title: "Abgangsgr&uuml;nde", rows: []any{
			ent("01", "K&uuml;ndigung zum Ablauf", ""),
			ent("02", "K&uuml;ndigung im   Schadenfall", "Sach"),
			ent("02", "Doppelter Schl&uuml;ssel", ""),
			ent("", "(unbekannt)", ""),
		}},
		appendixFx{number: 2, title: "Folgenummer", numText: " <strong>2</strong> Zeitraum der Lieferung: 01.01.04", rows: nil},
	))
	want := []gdvdesc.AppendixTable{
		{Number: 5, Entries: []catalog.Entry{
			{Key: "01", Text: "Kündigung zum Ablauf"},
			{Key: "02", Text: "Kündigung im Schadenfall"},
			{Key: "02", Text: "Doppelter Schlüssel"},
			{Key: "", Text: "(unbekannt)"},
		}},
		{Number: 2},
	}
	if len(d.Appendix) != len(want) {
		t.Fatalf("appendix tables = %+v, want %d", d.Appendix, len(want))
	}
	for i, w := range want {
		if g := d.Appendix[i]; g.Number != w.Number || !slices.Equal(g.Entries, w.Entries) {
			t.Errorf("table %d = %+v, want %+v", i, g, w)
		}
	}
}

func TestReadAppendixSkipsRowsWithoutAnyText(t *testing.T) {
	d := mustRead(t, withAppendix(appendixFx{number: 132, title: "Schaden", rows: []any{
		rawRow("<tr>\n<td bgcolor=\"#C0C0C0\"../../td><td></td><td></td>\n</tr>\n"), // a damaged cell in a row without content
		ent("0000", "Zweitschl&uuml;ssel", "Sach"),
	}}))
	if len(d.Appendix) != 1 || !slices.Equal(d.Appendix[0].Entries, []catalog.Entry{{Key: "0000", Text: "Zweitschlüssel"}}) {
		t.Errorf("appendix = %+v", d.Appendix)
	}
}

func TestReadLineOfBusinessDirectoryIsAppendix1(t *testing.T) {
	d := mustRead(t, withAppendix(appendixFx{number: 1, title: "Spartenverzeichnis", rows: []any{
		ent("010", "Lebensversicherung", "Nutzung dieser Sparte nach der Satzdefinition von Leben"),
		ent("200", "Kreditversicherung", "Nutzung dieser Sparte  ohne\n Satzarten 021X und 022X"),
	}}))
	want := []gdvdesc.LineEntry{
		{Code: "010", Name: "Lebensversicherung", Group: "Nutzung dieser Sparte nach der Satzdefinition von Leben", Page: "anl1.htm"},
		{Code: "200", Name: "Kreditversicherung", Group: "Nutzung dieser Sparte ohne Satzarten 021X und 022X", Page: "anl1.htm"},
	}
	if !slices.Equal(d.Lines, want) {
		t.Errorf("lines = %+v, want %+v", d.Lines, want)
	}
	if len(d.Appendix) != 1 || len(d.Appendix[0].Entries) != 2 {
		t.Errorf("appendix = %+v: the directory is also the table of the fields named Sparte", d.Appendix)
	}
}

func TestReadChecksAppendixPagesAgainstTheMenu(t *testing.T) {
	tests := []struct {
		name   string
		change func(rel *releaseFx)
		want   string
	}{
		{"the page has another number", func(rel *releaseFx) { rel.appendix[0].number = 6; rel.appendxIx = map[int]string{6: "anl5.htm"} }, "anlmenue.html, row 3:"},
		{"the page says another number than the menu", func(rel *releaseFx) { rel.appendix[0].numText = "\n <strong>7</strong>" }, "anl5.htm"},
		{"the page has no number", func(rel *releaseFx) { rel.appendix[0].numText = " ohne Nummer" }, "anl5.htm"},
		{"the page has another title", func(rel *releaseFx) { rel.appendix[0].menuTitle = "Anderer Titel" }, "anl5.htm"},
		{"the page is missing", func(rel *releaseFx) { rel.missing = map[string]bool{"anl5.htm": true} }, "anl5.htm"},
		{"the menu links outside the directory", func(rel *releaseFx) { rel.appendxIx = map[int]string{5: "../anl5.htm"} }, "anlmenue.html, row 3:"},
		{"the menu lists a page twice", func(rel *releaseFx) { rel.appendix = append(rel.appendix, rel.appendix[0]) }, "anlmenue.html, row 4:"},
		{"the table has a row of another shape", func(rel *releaseFx) {
			rel.appendix[0].rows = append(rel.appendix[0].rows, rawRow("<tr><td>03</td><td>x</td></tr>\n"))
		}, "anl5.htm, row 6:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rel := withAppendix(appendixFx{number: 5, title: "Abgangsgr&uuml;nde", rows: []any{ent("01", "Ablauf", "")}})
			tt.change(&rel)
			_, err := Read(rel.fs(t))
			if err == nil || !strings.Contains(err.Error(), tt.want) || strings.Contains(err.Error(), "../") {
				t.Errorf("Read error = %v, want one naming %q and quoting no link of the page", err, tt.want)
			}
			if err != nil && !errors.Is(err, ErrFormat) && !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("Read error = %v, want ErrFormat or a missing file", err)
			}
		})
	}
}

// The menu of release 2007 lists Anlage 30 as "Risikoart" and its page is titled
// "Risikogruppe_Risikoart": the page is the one the menu means when the menu's
// title is what follows an underscore at the end of the page's. A title that only
// ends with the same letters, or that the menu has in front, is another page.
func TestReadAcceptsAMenuTitleThatIsTheEndOfThePageTitleAfterAnUnderscore(t *testing.T) {
	for _, tt := range []struct {
		page, menu string
		ok         bool
	}{
		{"Risikogruppe_Risikoart", "Risikoart", true},
		{"Risikogruppe_Risikoart", "Risikogruppe", false},
		{"Risikogruppe_Risikoart", "gruppe_Risikoart", false},
		{"RisikogruppeRisikoart", "Risikoart", false},
		{"Risikoart_", "Risikoart", false},
		{"Risikoart", "_Risikoart", false},
		{"Risikoart_", " ", false}, // a menu without a title is no end of anything
	} {
		t.Run(tt.page+" in the menu as "+tt.menu, func(t *testing.T) {
			rel := withAppendix(appendixFx{number: 30, title: tt.page, menuTitle: tt.menu, rows: []any{ent("01", "Ablauf", "")}})
			_, err := Read(rel.fs(t))
			if tt.ok && err != nil || !tt.ok && !errors.Is(err, ErrFormat) {
				t.Errorf("Read error = %v, want ok = %t", err, tt.ok)
			}
		})
	}
}

func TestReadRefusesALineDirectoryWithAKeyThatIsNoLine(t *testing.T) {
	rel := withAppendix(appendixFx{number: 1, title: "Spartenverzeichnis", rows: []any{ent("01", "Leben", "")}})
	if _, err := Read(rel.fs(t)); !errors.Is(err, ErrFormat) || !strings.Contains(err.Error(), "anl1.htm, entry 1:") {
		t.Errorf("Read error = %v, want ErrFormat naming anl1.htm and entry 1", err)
	}
}

func TestReadMenuRowsMayHaveOnlyTwoCells(t *testing.T) {
	rel := withAppendix(appendixFx{number: 5, title: "Abgangsgr&uuml;nde", rows: []any{ent("01", "Ablauf", "")}})
	fsys := rel.fs(t)
	fsys["anlmenue.html"].Data = bytes.ReplaceAll(fsys["anlmenue.html"].Data, []byte("</td><td></td>\n</tr>"), []byte("</td>\n</tr>"))
	if d, err := Read(fsys); err != nil || len(d.Appendix) != 1 {
		t.Errorf("Read = %+v, %v, want the appendix", d.Appendix, err)
	}
}

// Release 2005 heads an appendix page with "Anlage:" for the title and writes
// the date in a row of its own, and its menu links the title cell only (the cell
// of the number is plain text); the menu title is a paragraph.
func TestReadAcceptsTheAppendixPagesAndMenuOfRelease2005(t *testing.T) {
	rel := withAppendix(appendixFx{number: 5, title: "Abgangsgr&uuml;nde", plain: true, rows: []any{ent("01", "Ablauf", "")}})
	rel.paragraphTitles = true
	d := mustRead(t, rel)
	if len(d.Appendix) != 1 || d.Appendix[0].Number != 5 || len(d.Appendix[0].Entries) != 1 {
		t.Errorf("appendix = %+v, want table 5 with one entry", d.Appendix)
	}
}

// The number in the menu must be the number of the link, wherever the link is.
func TestReadRefusesAMenuRowWhoseTitleLinksAnotherNumber(t *testing.T) {
	rel := withAppendix(appendixFx{number: 5, title: "Abgangsgr&uuml;nde", plain: true, rows: []any{ent("01", "Ablauf", "")}})
	rel.paragraphTitles = true
	rel.appendxIx = map[int]string{5: "anl6.htm"}
	if _, err := Read(rel.fs(t)); !errors.Is(err, ErrFormat) || !strings.Contains(err.Error(), "anlmenue.html") {
		t.Errorf("Read error = %v, want ErrFormat naming anlmenue.html", err)
	}
}

// A menu row of release 2005 with no link anywhere is refused as before.
func TestReadRefusesAMenuRowWithoutAnyLink(t *testing.T) {
	rel := withAppendix(appendixFx{number: 5, title: "Abgangsgr&uuml;nde", plain: true, rows: []any{ent("01", "Ablauf", "")}})
	rel.paragraphTitles = true
	fsys := rel.fs(t)
	fsys["anlmenue.html"].Data = bytes.ReplaceAll(fsys["anlmenue.html"].Data, []byte(`<a href="anl5.htm">Abgangsgr&uuml;nde</a>`), []byte("Abgangsgr&uuml;nde"))
	if _, err := Read(fsys); !errors.Is(err, ErrFormat) || !strings.Contains(err.Error(), "without a link") {
		t.Errorf("Read error = %v, want ErrFormat: an appendix without a link", err)
	}
}

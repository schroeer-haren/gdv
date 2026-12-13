// SPDX-License-Identifier: MIT

package gdvhtml

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
)

// oneRecord is a release with a single record page.
func oneRecord(r recordFx) releaseFx { return releaseFx{records: []recordFx{r}} }

func mustRead(t *testing.T, rel releaseFx) gdvdesc.Description {
	t.Helper()
	d, err := Read(rel.fs(t))
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	return d
}

func TestReadPartsWithTheirFields(t *testing.T) {
	d := mustRead(t, oneRecord(recordFx{
		file: "ds0210.130.htm", title: "Verbundene Hausrat", satzart: "0210.130", version: "1.8",
		parts: []partFx{
			{number: "1", rows: []any{
				row{1, "Satzart", "N", 4, 1, "konstant 0210"},
				row{2, "Bündelungskennzeichen", "AN", 1, 5, "Kennzeichen f&uuml;r geb&uuml;ndelte Vertr&auml;ge"},
				row{3, "Beitrag", "N", 9, 6, ""},
			}},
			{number: "2", rows: []any{
				row{1, "Satzart", "N", 4, 1, "konstant 0210"},
			}},
		},
	}))
	if len(d.Parts) != 2 {
		t.Fatalf("parts = %d, want 2", len(d.Parts))
	}
	p := d.Parts[0]
	if p.RecordType != "0210" || p.Line != "130" || p.Subtype != "" || p.Number != "1" || p.Version != "1.8" || p.Title != "Verbundene Hausrat" || p.Page != "ds0210.130.htm" {
		t.Errorf("part = %+v", p)
	}
	want := []gdvdesc.Field{
		{Number: 1, Name: "Satzart", Kind: catalog.Numeric, Pos: 1, Len: 4, Remark: "konstant 0210"},
		{Number: 2, Name: "Bündelungskennzeichen", Kind: catalog.Alphanumeric, Pos: 5, Len: 1, Remark: "Kennzeichen für gebündelte Verträge"},
		{Number: 3, Name: "Beitrag", Kind: catalog.Numeric, Pos: 6, Len: 9},
	}
	if len(p.Fields) != len(want) {
		t.Fatalf("fields = %d, want %d", len(p.Fields), len(want))
	}
	for i, w := range want {
		g := p.Fields[i]
		if g.Number != w.Number || g.Name != w.Name || g.Kind != w.Kind || g.Pos != w.Pos || g.Len != w.Len || g.Remark != w.Remark {
			t.Errorf("field %d = %+v, want %+v", i+1, g, w)
		}
	}
	if d.Parts[1].Number != "2" || len(d.Parts[1].Fields) != 1 {
		t.Errorf("second part = %+v", d.Parts[1])
	}
}

// Release 2018 skips a number in seven parts (the row after 25 is 27): the
// numbers still ascend, and the field keeps the number the page gives it,
// because inline value tables are named after it.
func TestReadKeepsTheNumberOfAFieldAfterASkippedOne(t *testing.T) {
	d := mustRead(t, oneRecord(recordFx{
		file: "ds0200.htm", title: "Vertrag", satzart: "0200", version: "1.0",
		parts: []partFx{{number: "1", rows: []any{
			row{1, "Satzart", "N", 4, 1, ""},
			row{3, "Name", "AN", 4, 5, ""},
			row{4, "Ort", "AN", 4, 9, ""},
		}}},
	}))
	var got []int
	for _, f := range d.Parts[0].Fields {
		got = append(got, f.Number)
	}
	if len(got) != 3 || got[0] != 1 || got[1] != 3 || got[2] != 4 {
		t.Errorf("field numbers = %v, want [1 3 4]", got)
	}
}

// Release 2007 lists two rows of 0220.030 part 1 in the wrong order (the filler
// of number 33 at 251 before the repetition of number 32 at 250): the numbers
// and the addresses agree with each other, so the rows are put in the order of
// their numbers, in the last part and in one that another follows.
func TestReadPutsRowsListedOutOfOrderInTheOrderOfTheirNumbers(t *testing.T) {
	swapped := []any{
		row{1, "Satzart", "N", 4, 1, ""},
		row{2, "Name", "AN", 4, 5, ""},
		row{4, "Reserve", "AN", 3, 11, ""},
		row{3, "Wiederholung", "AN", 2, 9, ""},
	}
	for name, parts := range map[string][]partFx{
		"last part":    {{number: "1", rows: swapped}},
		"another part": {{number: "1", rows: swapped}, {number: "2", rows: []any{row{1, "Satzart", "N", 4, 1, ""}}}},
	} {
		t.Run(name, func(t *testing.T) {
			p := page()
			p.parts = parts
			d := mustRead(t, oneRecord(p))
			var got []string
			for _, f := range d.Parts[0].Fields {
				got = append(got, f.Name)
			}
			if want := []string{"Satzart", "Name", "Wiederholung", "Reserve"}; !slices.Equal(got, want) {
				t.Errorf("fields = %v, want %v", got, want)
			}
			if f := d.Parts[0].Fields[2]; f.Number != 3 || f.Pos != 9 {
				t.Errorf("third field = number %d at %d, want 3 at 9 (the number and the address stay)", f.Number, f.Pos)
			}
		})
	}
}

func TestReadAddressOfPageGivesRecordTypeLineAndSubtype(t *testing.T) {
	tests := []struct {
		satzart                string
		recordType, line, subt string
	}{
		{"0001", "0001", "", ""},
		{"0210.000", "0210", "000", ""},
		{"0220.030", "0220", "030", ""},
		{"0220.020.3", "0220", "020", "3"},
		{"0220.010.13.1", "0220", "010", "13"},
		{"0220.580.01", "0220", "580", "01"},
	}
	for _, tt := range tests {
		t.Run(tt.satzart, func(t *testing.T) {
			d := mustRead(t, oneRecord(recordFx{
				file: "ds" + tt.satzart + ".htm", title: "Seite", satzart: tt.satzart, version: "1.0",
				parts: []partFx{{number: "1", rows: []any{row{1, "Satzart", "N", 4, 1, ""}}}},
			}))
			p := d.Parts[0]
			if p.RecordType != tt.recordType || p.Line != tt.line || p.Subtype != tt.subt {
				t.Errorf("part = %s / %s / %s, want %s / %s / %s", p.RecordType, p.Line, p.Subtype, tt.recordType, tt.line, tt.subt)
			}
		})
	}
}

// Release 2018 heads 44 life pages with the address of the subtype
// ("0220.010.13"), while the index and the file name add the group of parts
// ("0220.010.13.1"); release 2023 writes the same on both.
func TestReadAcceptsAPageThatLeavesOutTheGroupOfPartsInItsAddress(t *testing.T) {
	rel := oneRecord(recordFx{
		file: "ds0220.010.13.1.htm", title: "Leben", satzart: "0220.010.13", version: "2.2",
		parts: []partFx{{number: "1", rows: []any{row{1, "Satzart", "N", 4, 1, ""}}}},
	})
	rel.indexOf = map[string][3]string{"ds0220.010.13.1.htm": {"", "", "0220.010.13.1"}}
	d := mustRead(t, rel)
	if p := d.Parts[0]; p.RecordType != "0220" || p.Line != "010" || p.Subtype != "13" {
		t.Errorf("part = %s / %s / %s, want 0220 / 010 / 13", p.RecordType, p.Line, p.Subtype)
	}
}

// Release 2015 heads every part with one cell ("Teildatensatz 1") and has no
// box that links to the other parts; 2018 and 2023 have the box.
func TestReadAcceptsAPartHeadedByOneCell(t *testing.T) {
	d := mustRead(t, oneRecord(recordFx{
		file: "ds0210.130.htm", title: "Hausrat", satzart: "0210.130", version: "1.7",
		parts: []partFx{
			{number: "1", flat: true, rows: []any{row{1, "Satzart", "N", 4, 1, ""}}},
			{number: "2", flat: true, rows: []any{row{1, "Satzart", "N", 4, 1, ""}, row{2, "Beitrag", "N", 9, 5, ""}}},
		},
	}))
	if len(d.Parts) != 2 || d.Parts[0].Number != "1" || d.Parts[1].Number != "2" || len(d.Parts[1].Fields) != 2 {
		t.Errorf("parts = %+v, want parts 1 and 2 with 1 and 2 fields", d.Parts)
	}
}

func TestReadRefusesAPageWhoseShortAddressIsNotThatOfTheIndex(t *testing.T) {
	tests := []struct{ name, satzart, code string }{
		{"another subtype", "0220.010.14", "0220.010.13.1"},
		{"another line", "0220.020.13", "0220.010.13.1"},
		{"two components less", "0220.010", "0220.010.13.1"},
		{"a longer address than the index", "0220.010.13.1", "0220.010.13"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := "ds" + tt.code + ".htm"
			rel := oneRecord(recordFx{
				file: file, title: "Leben", satzart: tt.satzart, version: "2.2",
				parts: []partFx{{number: "1", rows: []any{row{1, "Satzart", "N", 4, 1, ""}}}},
			})
			rel.indexOf = map[string][3]string{file: {"", "", tt.code}}
			if _, err := Read(rel.fs(t)); err == nil || !strings.Contains(err.Error(), file) {
				t.Errorf("Read error = %v, want one naming %s", err, file)
			}
		})
	}
}

func TestReadTakesEmptyCellsAndEntitiesAsTheyAre(t *testing.T) {
	d := mustRead(t, oneRecord(recordFx{
		file: "ds0100.htm", title: "Adressteil", satzart: "0100", version: "2.3",
		parts: []partFx{{number: "1", rows: []any{
			row{1, "Anrede &amp; Titel", "AN", 20, 1, ""},
			row{2, "Straße", "AN", 30, 21, "a&nbsp;&nbsp;b &ndash; c<br>\r\n<br>d"},
		}}},
	}))
	f := d.Parts[0].Fields
	if f[0].Name != "Anrede & Titel" || f[0].Remark != "" {
		t.Errorf("field 1 = %q, %q: the damaged empty cell has no remark", f[0].Name, f[0].Remark)
	}
	if f[1].Name != "Straße" || f[1].Remark != "a b – c d" {
		t.Errorf("field 2 = %q, %q", f[1].Name, f[1].Remark)
	}
}

// page is a record page that passes every check; the tests spoil one thing.
func page() recordFx {
	return recordFx{
		file: "ds0200.htm", title: "Allgemeiner Vertragsteil", satzart: "0200", version: "2.5",
		parts: []partFx{{number: "1", rows: []any{row{1, "Satzart", "N", 4, 1, "konstant 0200"}}}},
	}
}

func TestReadChecksEveryPageAgainstTheIndex(t *testing.T) {
	tests := []struct {
		name   string
		change func(rel *releaseFx)
		want   string // part of the message: the page the error names
	}{
		{"version differs", func(rel *releaseFx) { rel.indexOf = map[string][3]string{"ds0200.htm": {"", "2.6", ""}} }, "ds0200.htm"},
		{"title differs", func(rel *releaseFx) { rel.indexOf = map[string][3]string{"ds0200.htm": {"Anderer Titel", "", ""}} }, "ds0200.htm"},
		{"address differs", func(rel *releaseFx) { rel.indexOf = map[string][3]string{"ds0200.htm": {"", "", "0201"}} }, "ds0200.htm"},
		{"file name differs from the address", func(rel *releaseFx) { rel.records[0].file = "ds0201.htm" }, "ds0201.htm"},
		{"date of release differs", func(rel *releaseFx) { rel.records[0].stand = "01.07.2018" }, "ds0200.htm"},
		{"listed page is missing", func(rel *releaseFx) { rel.missing = map[string]bool{"ds0200.htm": true} }, "ds0200.htm"},
		{"index lists a page twice", func(rel *releaseFx) { rel.records = append(rel.records, rel.records[0]) }, "samenue.html, row 4:"},
		{"index links outside the directory", func(rel *releaseFx) { rel.records[0].file = "../ds0200.htm" }, "samenue.html, row 3:"},
		{"index lists no page", func(rel *releaseFx) { rel.records = nil }, "samenue.html"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rel := oneRecord(page())
			tt.change(&rel)
			_, err := Read(rel.fs(t))
			if err == nil || !strings.Contains(err.Error(), tt.want) || strings.Contains(err.Error(), "../") {
				t.Errorf("Read error = %v, want one naming %q and quoting no link of the page", err, tt.want)
			}
		})
	}
}

func TestReadRefusesPagesThatAreNotBuiltLikeTheOthers(t *testing.T) {
	const secret = "GEHEIMERTEXT"
	rowOf := func(cells ...string) rawRow {
		return rawRow("<tr><td>" + strings.Join(cells, "</td><td>") + "</td></tr>\n")
	}
	tests := []struct {
		name  string
		parts []partFx
		where string // what the message names
	}{
		{"a row of four cells", []partFx{{number: "1", rows: []any{row{1, "Satzart", "N", 4, 1, ""}, rowOf("a", "b", "c", secret)}}}, "part 1, row 7:"},
		{"a part heading in three cells", []partFx{{number: "1", rows: []any{row{1, "Satzart", "N", 4, 1, ""}, rowOf("Teildatensatz 2", "x", secret)}}}, "part 1, row"},
		{"a field with a text as its length", []partFx{{number: "1", rows: []any{rowOf("1", "Satzart", "N", "vier", "1", secret)}}}, "part 1, row"},
		{"a field with another representation", []partFx{{number: "1", rows: []any{rowOf("1", "Satzart", "X", "4", "1", secret)}}}, "part 1, row"},
		{"a part that starts at 2", []partFx{{number: "1", rows: []any{row{2, "Satzart", "N", 4, 1, secret}}}}, "part 1, row"},
		{"a field number that repeats", []partFx{{number: "1", rows: []any{row{1, "Satzart", "N", 4, 1, secret}, row{1, "Name", "AN", 4, 5, ""}}}}, "part 1, row"},
		{"a field number that goes back", []partFx{{number: "1", rows: []any{row{1, "Satzart", "N", 4, 1, secret}, row{3, "Name", "AN", 4, 5, ""}, row{2, "Ort", "AN", 4, 9, ""}}}}, "part 1, row"},
		{"rows out of order whose addresses do not follow their numbers", []partFx{{number: "1", rows: []any{row{1, "Satzart", "N", 4, 1, secret}, row{3, "Name", "AN", 4, 5, ""}, row{2, "Ort", "AN", 4, 9, ""}, row{4, "Rest", "AN", 4, 13, ""}}}}, "part 1, row"},
		{"rows out of order at one address", []partFx{{number: "1", rows: []any{row{1, "Satzart", "N", 4, 1, secret}, row{3, "Name", "AN", 4, 5, ""}, row{2, "Ort", "AN", 4, 5, ""}}}}, "part 1, row"},
		{"a part twice", []partFx{
			{number: "1", rows: []any{row{1, "Satzart", "N", 4, 1, secret}}},
			{number: "1", rows: []any{row{1, "Satzart", "N", 4, 1, ""}}},
		}, "part 1"},
		{"a part without fields", []partFx{{number: "1", rows: nil}}, "part 1"},
		{"a part without fields before another", []partFx{{number: "1", rows: nil}, {number: "2", rows: []any{row{1, "Satzart", "N", 4, 1, ""}}}}, "part 1"},
		{"a field with a text as its address", []partFx{{number: "1", rows: []any{rowOf("1", "Satzart", "N", "4", "eins", secret)}}}, "part 1, row"},
		{"a field number too large for a number", []partFx{{number: "1", rows: []any{rowOf("99999999999999999999", "Satzart", "N", "4", "1", secret)}}}, "part 1, row"},
		{"no part at all", nil, "ds0200.htm"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := page()
			p.parts = tt.parts
			_, err := Read(oneRecord(p).fs(t))
			if !errors.Is(err, ErrFormat) || !strings.Contains(err.Error(), "ds0200.htm") || !strings.Contains(err.Error(), tt.where) {
				t.Fatalf("Read error = %v, want ErrFormat naming the page and %q", err, tt.where)
			}
			if strings.Contains(err.Error(), secret) {
				t.Errorf("the error quotes the remark: %v", err)
			}
		})
	}
}

func TestReadRefusesPagesWithoutWhatTheReaderNeeds(t *testing.T) {
	rel := withAppendix(appendixFx{number: 5, title: "Abgangsgr&uuml;nde", rows: []any{ent("01", "Ablauf", "")}})
	tests := []struct {
		name   string
		file   string
		change func(html string) string
		where  string // more of the message, if the test checks it
	}{
		{"index without a body", "samenue.html", func(h string) string { return strings.Replace(h, "<body", "<main", 1) }, ""},
		{"index without the date of the release", "samenue.html", func(h string) string { return strings.Replace(h, "Satzarten im Release", "Satzarten", 1) }, ""},
		{"index whose release title is in a comment", "samenue.html", func(h string) string {
			return strings.Replace(h, `<td class="titelweiss" colspan="4">Satzarten im Release 01.12.2023</td>`, `<td><!-- <td class="titelweiss">Satzarten im Release 01.12.2023</td> --></td>`, 1)
		}, ""},
		{"appendix page without a date", "anl5.htm", func(h string) string { return strings.Replace(h, "Stand:", "Datum:", 1) }, ""},
		{"index row without a link", "samenue.html", func(h string) string { return strings.Replace(h, `<a href="ds0200.htm">0200</a>`, "0200", 1) }, "row 3:"},
		{"menu without a body", "anlmenue.html", func(h string) string { return strings.Replace(h, "<body", "<main", 1) }, ""},
		{"menu without the date of the release", "anlmenue.html", func(h string) string { return strings.Replace(h, "Anlagen im Release", "Anlagen", 1) }, ""},
		{"menu row without a link", "anlmenue.html", func(h string) string {
			return strings.Replace(strings.Replace(h, `<a href="anl5.htm">5</a>`, "5", 1), `<a href="anl5.htm">Abgangsgr&uuml;nde</a>`, "Abgangsgr&uuml;nde", 1)
		}, "row 3:"},
		{"menu of another release", "anlmenue.html", func(h string) string { return strings.Replace(h, "Release 01.12.2023", "Release 01.07.2018", 1) }, ""},
		{"record page without a body", "ds0200.htm", func(h string) string { return strings.Replace(h, "<body", "<main", 1) }, ""},
		{"record page without a title", "ds0200.htm", func(h string) string { return strings.Replace(h, "Bezeichnung:", "Titel:", 1) }, ""},
		{"record page whose title label is the last cell", "ds0200.htm", func(h string) string {
			return strings.Replace(h, "</td><td width=\"620\"><b>Allgemeiner Vertragsteil</b></td><td width=\"165\">\n\t        Satzart: <b>0200</b></td>", "</td></tr>\n<tr><td>Satzart: <b>0200</b></td>", 1)
		}, ""},
		{"record page without a version", "ds0200.htm", func(h string) string { return strings.Replace(h, "Version:", "Ausgabe:", 1) }, ""},
		{"record page with an address that is none", "ds0200.htm", func(h string) string { return strings.Replace(h, "Satzart: <b>0200", "Satzart: <b>02x0", 1) }, ""},
		{"appendix page without a body", "anl5.htm", func(h string) string { return strings.Replace(h, "<body", "<main", 1) }, ""},
		{"appendix page without a table", "anl5.htm", func(h string) string { return strings.ReplaceAll(h, "Auspr&auml;gung", "Wert") }, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := rel.fs(t)
			fsys[tt.file].Data = []byte(tt.change(string(fsys[tt.file].Data)))
			_, err := Read(fsys)
			if !errors.Is(err, ErrFormat) || !strings.Contains(err.Error(), tt.file) || !strings.Contains(err.Error(), tt.where) {
				t.Errorf("Read error = %v, want ErrFormat naming %s %s", err, tt.file, tt.where)
			}
		})
	}
}

// Release 2009 ends every page with two more rows of its footer inside HTML
// comments (the pages of 2013 and later have none): what is commented out is not
// part of the page, and a rows-and-cells scan that took it for rows would read
// a footer of three cells, or a commented-out field.
func TestReadIgnoresRowsInsideHTMLComments(t *testing.T) {
	const (
		commentedFooter = `<!--tr valign="top">
	<td class="fuss"><a href="http://example.invalid/">Datenschutz</a>(c) 2005</td>
</tr-->`
		commentedField = `<!--tr valign="top">
	<td>9</td><td>Altlast</td><td>AN</td><td>4</td><td>5</td><td>nicht mehr gueltig</td>
</tr-->`
		// a field between two comments: a scan that took the first "<!--" to the
		// last "-->" would drop it with them
		field = `<tr valign="top"><td>2</td><td>Beitrag</td><td>N</td><td>9</td><td>5</td><td></td></tr>`
	)
	p := recordFx{
		file: "ds0210.130.htm", title: "Hausrat", satzart: "0210.130", version: "1.7",
		parts:  []partFx{{number: "1", rows: []any{row{1, "Satzart", "N", 4, 1, ""}}}},
		footer: commentedField + field + commentedFooter + "</table>\n<TABLE><TR vAlign=top><TD class=fuss>Datenschutz</TD></TR></TABLE>\n</body></html>\n",
	}
	d := mustRead(t, oneRecord(p))
	if len(d.Parts) != 1 || len(d.Parts[0].Fields) != 2 || d.Parts[0].Fields[1].Name != "Beitrag" {
		t.Errorf("parts = %+v, want one part with the two fields of the page", d.Parts)
	}
}

func TestReadRefusesAnUnterminatedHTMLComment(t *testing.T) {
	p := recordFx{
		file: "ds0210.130.htm", title: "Hausrat", satzart: "0210.130", version: "1.7",
		parts:  []partFx{{number: "1", rows: []any{row{1, "Satzart", "N", 4, 1, ""}}}},
		footer: "</table><!-- the page ends in a comment that never closes <tr><td>2</td><td>Beitrag</td><td>N</td><td>9</td><td>5</td><td></td></tr></body></html>\n",
	}
	if _, err := Read(oneRecord(p).fs(t)); !errors.Is(err, ErrFormat) || !strings.Contains(err.Error(), "ds0210.130.htm") {
		t.Errorf("Read error = %v, want ErrFormat naming the page", err)
	}
}

// Release 2005 heads the title of a page with "Abschnitt:" where the later
// releases write "Bezeichnung:"; the rest of the header is the same.
func TestReadAcceptsAPageWhoseTitleIsHeadedBySection(t *testing.T) {
	p := page()
	p.label = "Abschnitt:"
	d := mustRead(t, oneRecord(p))
	if got := d.Parts[0].Title; got != p.title {
		t.Errorf("title = %q, want %q", got, p.title)
	}
}

// Release 2005 writes the title of the index as a paragraph between two tables
// ("Satzarten im Release 16.02.2005"); the later releases put it in a row.
func TestReadAcceptsTheReleaseTitleOfTheIndexAsAParagraph(t *testing.T) {
	rel := oneRecord(page())
	rel.stand, rel.paragraphTitles = "16.02.2005", true
	rel.records[0].stand = "16.02.2005"
	d := mustRead(t, rel)
	if d.Release != "2005-02-16" || len(d.Parts) != 1 {
		t.Errorf("release %q with %d parts, want 2005-02-16 with 1", d.Release, len(d.Parts))
	}
}

// Release 2005 writes the group rows of the header page with six cells (the
// later releases with three): the name is the second cell, the three cells of
// the row's numbers are empty.
func TestReadTakesAGroupRowOfSixCellsAsTheHeadingOfTheSlotsBelow(t *testing.T) {
	d := mustRead(t, oneRecord(recordFx{
		file: "ds0001.htm", title: "Vorsatz", satzart: "0001", version: "2.0",
		parts: []partFx{{number: "1", rows: []any{
			row{1, "Satzart", "N", 4, 1, "konstant 0001"},
			sixCellHeading("Nicht einzeln definierte Sparten"),
			row{2, "- Satzart 0210", "AN", 3, 5, "Nummer der gelieferten Version"},
		}}},
	}))
	if len(d.Slots) != 1 || d.Slots[0].Heading != "Nicht einzeln definierte Sparten" || d.Slots[0].RecordType != "0210" {
		t.Errorf("slots = %+v, want one of 0210 below the heading", d.Slots)
	}
}

// A row of six cells is a heading only when the cells of the number, the
// representation, the length and the address are all empty: one of them filled
// makes it a row the reader does not know.
func TestReadRefusesASixCellRowWithAnyCellOfARowThatIsNoHeading(t *testing.T) {
	for name, cells := range map[string][6]string{
		"a text in the first cell": {"A", "Name", "", "", "", "x"},
		"a representation":         {"", "Name", "AN", "", "", "x"},
		"a length":                 {"", "Name", "", "4", "", "x"},
		"an address":               {"", "Name", "", "", "5", "x"},
		"all of them":              {"", "Name", "AN", "4", "5", "x"},
	} {
		t.Run(name, func(t *testing.T) {
			p := page()
			p.parts = []partFx{{number: "1", rows: []any{
				row{1, "Satzart", "N", 4, 1, ""},
				rawRow("<tr>" + strings.Join([]string{
					"<td>" + cells[0] + "</td>", "<td>" + cells[1] + "</td>", "<td>" + cells[2] + "</td>", "<td>" + cells[3] + "</td>", "<td>" + cells[4] + "</td>", "<td>" + cells[5] + "</td>",
				}, "") + "</tr>\n"),
			}}}
			if _, err := Read(oneRecord(p).fs(t)); !errors.Is(err, ErrFormat) {
				t.Errorf("Read error = %v, want ErrFormat", err)
			}
		})
	}
}

// The title of an index may have white space around it in its element.
func TestReadAcceptsWhiteSpaceAroundTheReleaseTitleOfAnIndex(t *testing.T) {
	rel := oneRecord(page())
	fsys := rel.fs(t)
	fsys["samenue.html"].Data = bytes.ReplaceAll(fsys["samenue.html"].Data, []byte(`colspan="4">Satzarten im Release 01.12.2023</td>`), []byte("colspan=\"4\">\n  Satzarten  im\n Release\n 01.12.2023 \n</td>"))
	if _, err := Read(fsys); err != nil {
		t.Errorf("Read: %v", err)
	}
}

// SPDX-License-Identifier: MIT

package gdvhtml

import (
	"cmp"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"golang.org/x/text/encoding/charmap"
)

// The fixtures are invented pages that follow the structure of the official
// ones (tables with a header block, one table of rows per part, cells with
// their own tags, the damaged "../../td>" of an empty cell). No official text
// is copied; names and remarks are made up.

// row is a field row of a part: number, name, AN or N, length, address and the
// remark as HTML (so that tests can use tags and entities).
type row struct {
	nr     int
	name   string
	kind   string
	length int
	pos    int
	remark string
}

// heading is a group row of a part: an empty first cell, then a text.
type heading string

// sixCellHeading is a group row as release 2005 writes it: six cells, of which
// only the name and the hint are filled.
type sixCellHeading string

// rawRow is a row written as HTML by the test, for rows that are not in the
// structure.
type rawRow string

// partFx is a part with its rows (row or heading values).
type partFx struct {
	number string
	rows   []any
	// flat heads the part as release 2015 does: one cell, without the box that
	// links to the other parts
	flat bool
}

// recordFx is a record page.
type recordFx struct {
	file    string // "ds0210.130.htm"
	title   string
	satzart string // "0210.130"
	version string
	stand   string
	parts   []partFx
	// label is what heads the title of the page: "Bezeichnung:", or "Abschnitt:" in
	// release 2005
	label string
	// footer replaces the end of the page (release 2009 hides two more rows of
	// its footer in HTML comments)
	footer string
}

// releaseFx is a directory of pages. indexOf holds what the index lists for a
// page where that differs from the page itself: title, version, address.
type releaseFx struct {
	stand     string
	records   []recordFx
	indexOf   map[string][3]string
	appendix  []appendixFx
	extra     map[string]string // more files, as they are (already HTML)
	missing   map[string]bool   // files the index lists but the directory lacks
	appendxIx map[int]string    // number -> file name in the menu, if it differs
	// paragraphTitles writes the title of the index and of the menu as a
	// paragraph between the tables, and the link of a menu row in the title
	// cell only, as release 2005 does
	paragraphTitles bool
}

// appendixFx is an appendix page: rows are [3]string (key, text, group; HTML)
// or rawRow.
type appendixFx struct {
	number    int
	title     string
	menuTitle string // what the menu says if it differs from the page
	rows      []any
	numText   string // the cell "Nummer: ..." if it differs
	// stand is the date of the release the page says, "01.12.2023" if empty
	stand string
	// plain heads the page as release 2005 does: "Anlage:" for the title and the
	// date in a row of its own
	plain bool
}

// latin1 encodes the page the way the official ones are served.
func latin1(tb testing.TB, s string) []byte {
	tb.Helper()
	b, err := charmap.ISO8859_1.NewEncoder().Bytes([]byte(s))
	if err != nil {
		tb.Fatalf("fixture is not ISO-8859-1: %v", err)
	}
	return b
}

func (r row) html() string {
	remark := r.remark
	if remark == "" {
		remark = `<td WIDTH="47%"../../td>`
	} else {
		remark = `<td WIDTH="47%">` + remark + `</td>`
	}
	return fmt.Sprintf(`<tr>
<td align="center" WIDTH="6%%">%d</td><td WIDTH="30%%">%s</td><td WIDTH="6%%">
<p ALIGN="CENTER">%s</p>
</td><td WIDTH="6%%">
<p ALIGN="CENTER">%d</p>
</td><td WIDTH="6%%">
<p ALIGN="CENTER">%d</p>
</td>%s
</tr>
`, r.nr, r.name, r.kind, r.length, r.pos, remark)
}

func (h heading) html() string {
	return fmt.Sprintf("<tr>\n<td></td><td colspan=\"4\"><b>%s</b></td><td>Hinweis zur Gruppe</td>\n</tr>\n", string(h))
}

func (h sixCellHeading) html() string {
	return fmt.Sprintf("<tr>\n<td></td><td><b>%s</b></td><td></td><td></td><td></td><td>Hinweis zur Gruppe</td>\n</tr>\n", string(h))
}

func (p partFx) html() string {
	var sb strings.Builder
	if p.flat {
		fmt.Fprintf(&sb, "<tr>\n<td colspan=\"6\"><b>Teildatensatz %s</b></td>\n</tr>\n", p.number)
	} else {
		fmt.Fprintf(&sb, `<tr xmlns:java="http://xml.apache.org/xalan/java">
<td colspan="5">
<div id="%s">
<b>Teildatensatz %s</b>
</div>
</td><td>
<div id="ts-box">
			   gehe zu Teildatensatz:  <br>
<a href="#%s">%s</a>  
</div>
</td>
</tr>
`, p.number, p.number, p.number, p.number)
	}
	sb.WriteString(`<tr xmlns:java="http://xml.apache.org/xalan/java">
<td bgcolor="#C0C0C0" width="6%%"><b>Nr.</b></td><td bgcolor="#C0C0C0" width="30%%"><b>Bezeichnung</b></td><td bgcolor="#C0C0C0" width="6%%"><font size="2"><b>
<p align="CENTER">Darst.<br>
     AN/N</p>
</b></font></td><td bgcolor="#C0C0C0" width="6%%"><font size="2"><b>
<p align="CENTER">Anzahl<br>
     Bytes</p>
</b></font></td><td bgcolor="#C0C0C0" width="6%%"><small><b>
<p align="CENTER">Byte-<br>
     Adr.</p>
</b></small></td><td bgcolor="#C0C0C0" width="47%%"><b>Inhalt / Erl&auml;uterung</b></td>
</tr>
`)
	for _, r := range p.rows {
		switch r := r.(type) {
		case row:
			sb.WriteString(r.html())
		case heading:
			sb.WriteString(r.html())
		case sixCellHeading:
			sb.WriteString(r.html())
		case rawRow:
			sb.WriteString(string(r))
		default:
			panic("fixture: unknown row type")
		}
	}
	return sb.String()
}

const pageHead = `<html xmlns:lxslt="http://xml.apache.org/xalan">
<head><META http-equiv="Content-Type" content="text/html; charset=ISO-8859-1"></head>
<body><table bgcolor="#C0C0C0" width="100%%" cellpadding="4" cellspacing="3" border="0">
`

const pageFoot = `</table>
<TABLE cellSpacing=0 cellPadding=0 border=0>
<TR vAlign=top>
<TD class=fuss><a href="http://example.invalid/">Datenschutz&nbsp;&nbsp;</a>(c) 1997 - <script type="text/javascript">var jetzt = new Date();</script></TD></TR></TABLE><BR>
</body></html>
`

func (r recordFx) html() string {
	stand := r.stand
	if stand == "" {
		stand = "01.12.2023"
	}
	label := cmp.Or(r.label, "Bezeichnung:")
	var sb strings.Builder
	sb.WriteString(pageHead)
	fmt.Fprintf(&sb, `<tr>
<td width="63">Kapitel:
	      </td><td width="620"><b>Testkapitel</b></td><td width="165">
        Stand: <b>%s</b></td>
</tr>
<tr>
<td width="63">
        `+label+`
      </td><td width="620"><b>%s</b></td><td width="165">
	        Satzart: <b>%s</b></td>
</tr>
<tr>
<td colspan="2"../../td><td width="165">Version:
        <strong>%s</strong></td>
</tr>
</table>
<table style="border-collapse:collapse" width="100%%" cellpadding="3" cellspacing="3" border="1">
`, stand, r.title, r.satzart, r.version)
	for _, p := range r.parts {
		sb.WriteString(p.html())
	}
	if r.footer != "" {
		sb.WriteString(r.footer)
	} else {
		sb.WriteString(pageFoot)
	}
	return sb.String()
}

func (a appendixFx) html() string {
	num := a.numText
	if num == "" {
		num = fmt.Sprintf("\n          <strong>%d</strong>", a.number)
	}
	head := `<tr>
<td width="63">
        Kapitel:
      </td><td width="620"><b>Anlagen</b></td><td width="165">Stand: <b>STAND</b></td>
</tr>
<tr>
<td width="63">
        Bezeichnung:
      </td><td width="620"><b>%s</b></td><td width="165">
        Nummer:%s</td>
</tr>`
	if a.plain {
		head = `<tr>
<td colspan="2" width="683"><b>Datenkommunikation</b></td><td width="165">Stand: <b>STAND</b></td>
</tr>
<tr>
<td width="63">Kapitel: </td><td width="620"><b>Anlagen</b></td><td width="165"></td>
</tr>
<tr>
<td width="63">Anlage: </td><td width="620"><b>%s</b></td><td width="165">Nummer:%s</td>
</tr>`
	}
	head = strings.ReplaceAll(head, "STAND", cmp.Or(a.stand, "01.12.2023"))
	var sb strings.Builder
	sb.WriteString(pageHead)
	fmt.Fprintf(&sb, head+`
</table>
<table style="border-collapse:collapse" rules="rows" width="100%%" cellpadding="3" cellspacing="3" border="1">
<tr>
<td colspan="3"> </td>
</tr>
<tr>
<td width="15%%" id="innerTabTitel">Auspr&auml;gung</td><td width="45%%" id="innerTabTitel">Bedeutung</td><td width="40%%" id="innerTabTitel">Gruppe</td>
</tr>
`, a.title, num)
	for _, r := range a.rows {
		switch r := r.(type) {
		case [3]string:
			fmt.Fprintf(&sb, "<tr>\n<td>%s</td><td>%s</td><td>%s</td>\n</tr>\n", r[0], r[1], r[2])
		case rawRow:
			sb.WriteString(string(r))
		default:
			panic("fixture: unknown row type")
		}
	}
	sb.WriteString("</table>\n")
	sb.WriteString(pageFoot)
	return sb.String()
}

func (rel releaseFx) indexHTML() string {
	stand := rel.stand
	if stand == "" {
		stand = "01.12.2023"
	}
	var sb strings.Builder
	title := `<tr>
<td class="titelweiss" colspan="4">Satzarten im Release ` + stand + `</td>
</tr>
`
	if rel.paragraphTitles {
		title = "</table>\n" + `<p class="titelweiss">Satzarten im Release ` + stand + "</p>\n<table border=\"0\" width=\"75%\">\n"
	}
	sb.WriteString(`<html><head><META http-equiv="Content-Type" content="text/html; charset=ISO-8859-1"></head><body><table border="0" width="100%">
` + title + `<tr>
<td width="15%" id="innerTabTitel">Satzart</td><td width="50%" id="innerTabTitel">Satzbezeichnung</td><td width="10%" id="innerTabTitel">Versionsnummer</td><td width="25%"../../td>
</tr>
`)
	for i := range rel.records {
		r := &rel.records[i]
		title, version, code := r.title, r.version, r.satzart
		if o, ok := rel.indexOf[r.file]; ok {
			title, version, code = cmp.Or(o[0], title), cmp.Or(o[1], version), cmp.Or(o[2], code)
		}
		fmt.Fprintf(&sb, `<tr>
<td class="rscell"><a href="%s">%s</a></td><td class="rscell"><a href="%s">%s</a></td><td class="rscell">%s</td>
</tr>
`, r.file, code, r.file, title, version)
	}
	sb.WriteString("</table></body></html>\n")
	return sb.String()
}

func (rel releaseFx) menuHTML() string {
	stand := rel.stand
	if stand == "" {
		stand = "01.12.2023"
	}
	var sb strings.Builder
	title := `<tr>
<td class="titelweiss" colspan="3">Anlagen im Release ` + stand + `</td>
</tr>
`
	if rel.paragraphTitles {
		title = "</table>\n" + `<p class="titelweiss">Anlagen im Release ` + stand + "</p>\n<table border=\"0\" width=\"75%\" cellpadding=\"8\">\n"
	}
	sb.WriteString(`<html><head><META http-equiv="Content-Type" content="text/html; charset=ISO-8859-1"></head><body><table border="0" width="100%" cellpadding="8">
` + title + `<tr>
<td id="innerTabTitel" align="center">
          Anlagenummer
        </td><td id="innerTabTitel" width="50%">
          Anlagebezeichnung
        </td><td width="25%"../../td>
</tr>
`)
	for _, a := range rel.appendix {
		file := fmt.Sprintf("anl%d.htm", a.number)
		if f, ok := rel.appendxIx[a.number]; ok {
			file = f
		}
		numberCell := fmt.Sprintf(`<a href=%q>%d</a>`, file, a.number)
		if rel.paragraphTitles {
			numberCell = fmt.Sprintf("%d", a.number)
		}
		fmt.Fprintf(&sb, `<tr>
<td class="rscell">
<div align="right">
%s
</div>
</td><td class="rscell"><a href="%s">%s</a></td><td></td>
</tr>
`, numberCell, file, cmp.Or(a.menuTitle, a.title))
	}
	sb.WriteString("</table></body></html>\n")
	return sb.String()
}

// fs returns the directory of the release as the server serves it: flat, in
// ISO-8859-1.
func (rel releaseFx) fs(tb testing.TB) fstest.MapFS {
	tb.Helper()
	m := fstest.MapFS{
		"samenue.html":  {Data: latin1(tb, rel.indexHTML())},
		"anlmenue.html": {Data: latin1(tb, rel.menuHTML())},
	}
	for i := range rel.records {
		r := &rel.records[i]
		if !rel.missing[r.file] {
			m[r.file] = &fstest.MapFile{Data: latin1(tb, r.html())}
		}
	}
	for _, a := range rel.appendix {
		file := fmt.Sprintf("anl%d.htm", a.number)
		if f, ok := rel.appendxIx[a.number]; ok {
			file = f
		}
		if !rel.missing[file] {
			m[file] = &fstest.MapFile{Data: latin1(tb, a.html())}
		}
	}
	for name, content := range rel.extra {
		m[name] = &fstest.MapFile{Data: latin1(tb, content)}
	}
	return m
}

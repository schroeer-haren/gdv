// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"errors"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

// S13: the pages of 2005 and 2007 link "siehe Anlage 34" from the two quantities of the legal
// protection record 0220.070/1 ("Risikoeinheit"). The appendix lists the risk groups (keys of two digits, several for one group, texts that are
// ranges) for a quantity of 7 digits: it explains the field and holds none of its values.
func TestSupplementAppendixThatExplainsAQuantityIsNoTableOfIt(t *testing.T) {
	const remark = "Mengenangabe in Abhängigkeit von Risikogruppe und -art siehe Anlage 34"
	units := func(appendix int, entries []catalog.Entry, name, remark string) Part {
		p := partAt("0220", "070", "", "1",
			special{pos: 185, length: 7, name: name, remark: remark}, special{pos: 192, length: 7, name: "Risikoeinheit-2", remark: remark})
		for i := range p.Fields {
			if p.Fields[i].Pos == 185 || p.Fields[i].Pos == 192 {
				p.Fields[i].Kind, p.Fields[i].Appendix, p.Fields[i].Entries = catalog.Numeric, appendix, entries
			}
		}
		return p
	}
	groups := []catalog.Entry{{Key: "03", Text: "121-123"}, {Key: "03", Text: "124-129"}, {Key: "08", Text: "101-157"}}
	app := func(entries ...catalog.Entry) []AppendixTable { return []AppendixTable{{Number: 34, Entries: entries}} }
	tests := []struct {
		name     string
		release  string
		part     Part
		appendix []AppendixTable
		want     string // part of the reason of S13, "" for a build without error
	}{
		{name: "pages of 2005", release: "2005-02-16", part: units(34, nil, "Risikoeinheit-1", remark), appendix: app(groups...)},
		{name: "pages of 2007", release: "2007-05-15", part: units(34, nil, "Risikoeinheit-1", remark), appendix: app(groups...)},
		{
			name: "a key as long as the field could be its value", release: "2005-02-16", part: units(34, nil, "Risikoeinheit-1", remark),
			appendix: app(catalog.Entry{Key: "1234567", Text: "x"}), want: "as long as the field",
		},
		{name: "the field links no appendix any more", release: "2005-02-16", part: units(0, nil, "Risikoeinheit-1", remark), want: "does not link the appendix"},
		{
			name: "the field links another one", release: "2005-02-16", part: units(35, nil, "Risikoeinheit-1", remark),
			appendix: []AppendixTable{{Number: 35, Entries: groups}}, want: "does not link the appendix",
		},
		{name: "the release does not publish it", release: "2005-02-16", part: units(34, nil, "Risikoeinheit-1", remark), want: "does not publish"},
		{name: "another name", release: "2005-02-16", part: units(34, nil, "Menge", remark), appendix: app(groups...), want: "another name"},
		{name: "another remark", release: "2005-02-16", part: units(34, nil, "Risikoeinheit-1", "Anzahl"), appendix: app(groups...), want: "no longer says"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Description{Release: tt.release, Parts: []Part{tt.part}, Appendix: tt.appendix}
			data, err := build(d, &supplements{measures: newSupplements().measures})
			var se *SupplementError
			if tt.want != "" {
				if !errors.As(err, &se) || se.ID != "S13" || !strings.Contains(se.Reason, tt.want) {
					t.Errorf("err = %v, want S13 with %q", err, tt.want)
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v, want none", err)
			}
			for _, f := range data.Layouts[0].Fields {
				if f.Table != "" {
					t.Errorf("field at %d has the table %q, want none", f.Pos, f.Table)
				}
			}
		})
	}
}

// Another release is not looked at: 2009 and later pages have no link, and a link there stays what it is.
func TestSupplementAppendixOfAQuantityIsKeptInTheReleasesTheRowIsNotWrittenFor(t *testing.T) {
	p := partAt("0220", "070", "", "1", special{pos: 185, length: 7, name: "Risikoeinheit-1", remark: "Mengenangabe in Abhängigkeit von Risikogruppe"})
	p.Fields[len(p.Fields)-2].Kind, p.Fields[len(p.Fields)-2].Appendix = catalog.Numeric, 34
	d := Description{Release: "2009-11-01", Parts: []Part{p}, Appendix: []AppendixTable{{Number: 34, Entries: []catalog.Entry{{Key: "01", Text: "x"}}}}}
	data, err := build(d, &supplements{measures: newSupplements().measures})
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Tables) != 1 {
		t.Errorf("tables = %+v, want the appendix kept", data.Tables)
	}
}

func TestSupplementAppendixOfAQuantityWithoutItsPartFails(t *testing.T) {
	d := Description{Release: "2005-02-16", Parts: []Part{partAt("0210", "000", "", "1")}}
	_, err := build(d, &supplements{measures: newSupplements().measures})
	var se *SupplementError
	if !errors.As(err, &se) || se.ID != "S13" {
		t.Errorf("err = %v, want S13", err)
	}
}

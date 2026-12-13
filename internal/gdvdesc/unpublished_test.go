// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"errors"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

// S11: release 2005 links "siehe Anlage 22" from the storm zone of 0220.140/1 and
// publishes no Anlage 22 (not in the menu, no page). The field has no table; the
// reference to a table that is nowhere stays an error in every other place and
// release.
func TestSupplementAppendixTheReleaseDoesNotPublishIsNoTable(t *testing.T) {
	stormZone := func(appendix int, name, remark string) Part {
		p := partAt("0220", "140", "", "1", special{pos: 140, length: 1, name: name, remark: remark})
		for i := range p.Fields {
			if p.Fields[i].Pos == 140 {
				p.Fields[i].Kind, p.Fields[i].Appendix = catalog.Numeric, appendix
			}
		}
		return p
	}
	tests := []struct {
		name     string
		release  string
		part     Part
		appendix []AppendixTable
		wantS11  string // part of the reason, "" for a build without error
		wantErr  bool   // another error than S11
	}{
		{name: "the release publishes none", release: "2005-02-16", part: stormZone(22, "Sturmzone", "Tarifzonen siehe Anlage 22")},
		{
			name: "the release publishes it after all", release: "2005-02-16", part: stormZone(22, "Sturmzone", "Tarifzonen siehe Anlage 22"),
			appendix: []AppendixTable{{Number: 22, Entries: []catalog.Entry{{Key: "1", Text: "Zone"}}}}, wantS11: "publishes the appendix after all",
		},
		{name: "the field links no appendix any more", release: "2005-02-16", part: stormZone(0, "Sturmzone", "Tarifzonen siehe Anlage 22"), wantS11: "does not link the appendix"},
		{
			name: "the field links another one", release: "2005-02-16", part: stormZone(23, "Sturmzone", "Tarifzonen siehe Anlage 22"),
			appendix: []AppendixTable{{Number: 23, Entries: []catalog.Entry{{Key: "1", Text: "Zone"}}}}, wantS11: "does not link the appendix",
		},
		{name: "another name", release: "2005-02-16", part: stormZone(22, "Anderes", "Tarifzonen siehe Anlage 22"), wantS11: "another name"},
		{name: "another remark", release: "2005-02-16", part: stormZone(22, "Sturmzone", "Tarifzonen"), wantS11: "no longer says"},
		{name: "another release is not looked at", release: "2007-05-15", part: stormZone(22, "Sturmzone", "Tarifzonen siehe Anlage 22"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Description{Release: tt.release, Parts: []Part{tt.part}, Appendix: tt.appendix}
			data, err := build(d, &supplements{appendixDrops: newSupplements().appendixDrops})
			var se *SupplementError
			switch {
			case tt.wantS11 != "":
				if !errors.As(err, &se) || se.ID != "S11" || !strings.Contains(se.Reason, tt.wantS11) {
					t.Errorf("err = %v, want S11 with %q", err, tt.wantS11)
				}
			case tt.wantErr:
				if !errors.Is(err, ErrDescription) {
					t.Errorf("err = %v, want ErrDescription (the appendix is nowhere)", err)
				}
			case err != nil:
				t.Errorf("err = %v, want none", err)
			default:
				if f := data.Layouts[0].Fields; len(data.Tables) != 0 || f[len(f)-2].Table != "" {
					t.Errorf("tables = %+v, field table %q, want none", data.Tables, f[len(f)-2].Table)
				}
			}
		})
	}
}

// A rule that finds no part of its release is an error: the description has
// changed where the supplement was written for.
func TestSupplementAppendixRuleWithoutItsPartFails(t *testing.T) {
	d := Description{Release: "2005-02-16", Parts: []Part{partAt("0210", "000", "", "1")}}
	_, err := build(d, &supplements{appendixDrops: newSupplements().appendixDrops})
	var se *SupplementError
	if !errors.As(err, &se) || se.ID != "S11" {
		t.Errorf("err = %v, want S11", err)
	}
}

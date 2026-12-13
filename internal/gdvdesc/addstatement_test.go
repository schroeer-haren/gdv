// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

func portfolioData(t *testing.T) catalog.Data {
	t.Helper()
	d := fullDescription()
	data, err := Build(d)
	if err != nil {
		t.Fatalf("Build portfolio: %v", err)
	}
	return data
}

func statementData(t *testing.T) catalog.Data {
	t.Helper()
	d := statementDescription()
	statementPartOf(&d, "3010", "1").Fields[0] = Field{Name: "Art", Kind: catalog.Alphanumeric, Pos: 1, Len: 255, Appendix: 64}
	data, err := Build(d)
	if err != nil {
		t.Fatalf("Build statement: %v", err)
	}
	return data
}

func TestAddStatementAddsLayoutsTablesAndSourcesAndKeepsThePortfolio(t *testing.T) {
	p, s := portfolioData(t), statementData(t)
	p.Sources = []catalog.Source{{Name: "portfolio", SHA256: strings.Repeat("a", 64)}}
	s.Sources = []catalog.Source{{Name: "statement", SHA256: strings.Repeat("b", 64)}}
	before := len(p.Layouts)
	out, err := AddStatement(p, s)
	if err != nil {
		t.Fatalf("AddStatement: %v", err)
	}
	if len(out.Layouts) != before+len(s.Layouts) || len(p.Layouts) != before {
		t.Errorf("layouts %d (portfolio alone %d, statements %d), portfolio argument now %d", len(out.Layouts), before, len(s.Layouts), len(p.Layouts))
	}
	if got := find(t, out, "3500", "", "1"); got.PartPos != 256 {
		t.Errorf("3500/1 part number at %d, want 256", got.PartPos)
	}
	if !slices.ContainsFunc(out.Tables, func(tb catalog.TableData) bool { return tb.Name == "abrechnung-anlage-64" }) {
		t.Error("no table abrechnung-anlage-64")
	}
	if len(out.Sources) != 2 || out.Sources[1].Name != "statement" {
		t.Errorf("sources = %+v, want the portfolio's and then the statements'", out.Sources)
	}
	if !reflect.DeepEqual(out.Releases, p.Releases) || !reflect.DeepEqual(out.HeaderSlots, p.HeaderSlots) || !reflect.DeepEqual(out.LinesOfBusiness, p.LinesOfBusiness) {
		t.Error("releases, header slots or lines of the portfolio changed")
	}
	if _, err := catalog.New(out); err != nil {
		t.Errorf("catalog.New: %v", err)
	}
}

func TestAddStatementRefusesWhatBothSidesHave(t *testing.T) {
	tests := []struct {
		name   string
		change func(p, s *catalog.Data)
	}{
		{"a table both have", func(p, s *catalog.Data) {
			p.Tables = append(p.Tables, catalog.TableData{Name: s.Tables[0].Name, Entries: s.Tables[0].Entries})
		}},
		{"a layout of the statements that is no statement", func(_, s *catalog.Data) { s.Layouts[0].RecordType = "0220" }},
		{"a release in the statements", func(_, s *catalog.Data) { s.Releases = []catalog.ReleaseData{{Date: "2005-02-01"}} }},
		{"a header slot in the statements", func(_, s *catalog.Data) { s.HeaderSlots = []catalog.HeaderSlotData{{HeaderVersion: "2.0"}} }},
		{"a line in the statements", func(_, s *catalog.Data) { s.LinesOfBusiness = []catalog.LineOfBusinessData{{Code: "010"}} }},
		{"a statement in the portfolio", func(p, _ *catalog.Data) { p.Layouts[0].RecordType = "3999" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, s := portfolioData(t), statementData(t)
			tt.change(&p, &s)
			if _, err := AddStatement(p, s); !errors.Is(err, ErrDescription) {
				t.Errorf("err = %v, want ErrDescription", err)
			}
		})
	}
}

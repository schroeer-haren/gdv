// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv/catalog"
)

// layoutOf finds the one layout of a record type, line and part ("" = no line).
func layoutOf(t *testing.T, c *catalog.Catalog, recordType, line, part string) *catalog.Layout {
	t.Helper()
	var found []*catalog.Layout
	for l := range c.Layouts() {
		if l.RecordType() == recordType && l.LineOfBusiness() == line && l.Part() == part {
			found = append(found, l)
		}
	}
	if len(found) != 1 {
		t.Fatalf("%d layouts for %s.%s part %s, want 1", len(found), recordType, line, part)
	}
	return found[0]
}

// dataLayout finds the data of the layouts of a record type, line and part.
func dataLayouts(d catalog.Data, recordType, line, part string) []catalog.LayoutData {
	var out []catalog.LayoutData
	for i := range d.Layouts {
		if l := &d.Layouts[i]; l.RecordType == recordType && l.LineOfBusiness == line && l.Part == part {
			out = append(out, *l)
		}
	}
	return out
}

// Criterion 2: 27 positions that a consumer of portfolio files reads, with their
// lengths and kinds (acceptance_test.go). The names are the consumer's, not the
// GDV's, so they are not compared.
func TestRealCatalogHasTwentySevenConsumerPositions(t *testing.T) {
	o := realOfficial(t)
	const (
		text = catalog.Alphanumeric
		num  = catalog.Numeric
		date = catalog.Date
	)
	type pos struct {
		pos, length int
		kind        catalog.Kind
		decimals    int
		consumer    string
	}
	for _, g := range []struct {
		recordType, line, part string
		partPos                int
		fields                 []pos
	}{
		{"0200", "", "1", 256, []pos{
			{44, 8, date, 0, "StartDate"},
			{52, 8, date, 0, "EndDate"},
			{60, 8, date, 0, "MainDueDate"},
			{68, 1, text, 0, "PaymentMode"},
			{69, 1, text, 0, "Status"},
			{72, 8, date, 0, "TerminationDate"},
			{90, 8, date, 0, "ChangeDate"},
			{113, 3, text, 0, "Currency"},
			{116, 12, num, 2, "NetPremium"},
			{201, 8, date, 0, "ApplicationDate"},
		}},
		{"0200", "", "2", 256, []pos{{72, 12, num, 2, "Premium"}}},
		{"0100", "", "1", 256, []pos{
			{44, 30, text, 0, "Name"},
			{74, 30, text, 0, "Name2"},
			{104, 30, text, 0, "FirstName"},
			{226, 8, date, 0, "BirthDate"},
			{237, 2, text, 0, "Role"},
		}},
		{"0210", "050", "1", 256, []pos{
			{50, 15, text, 0, "Make"},
			{65, 25, text, 0, "Model"},
			{90, 4, text, 0, "HSN"},
			{94, 3, text, 0, "TSN"},
			{97, 17, text, 0, "VIN"},
			{114, 12, text, 0, "Plate"},
			{126, 8, date, 0, "FirstRegistration"},
		}},
		{"0220", "051", "1", 256, []pos{{102, 5, text, 0, "LiabilityClass"}}},
		{"0220", "030", "1", 49, []pos{{86, 30, text, 0, "Name"}, {116, 30, text, 0, "FirstName"}, {146, 8, date, 0, "BirthDate"}}},
		{"0220", "030", "3", 43, nil}, // a consumer recognizes part 3 only to skip it
	} {
		l := layoutOf(t, o.catalog, g.recordType, g.line, g.part)
		if l.PartPos() != g.partPos {
			t.Errorf("%s.%s part %s: part number at %d, the consumer says %d", g.recordType, g.line, g.part, l.PartPos(), g.partPos)
		}
		for _, f := range g.fields {
			got, ok := l.FieldAt(f.pos)
			if !ok || got.Pos != f.pos || got.Len != f.length || got.Kind != f.kind || got.Decimals != f.decimals {
				t.Errorf("%s.%s part %s, the consumer's %s at %d: field = %+v (found %v), want length %d, kind %d, decimals %d",
					g.recordType, g.line, g.part, f.consumer, f.pos, got, ok, f.length, f.kind, f.decimals)
			}
		}
	}
}

// Criterion 4, hand-written from the FAQ, Anlage 1 and docs/architecture.md 1.1
// and 3.1, not read off the parser's output.
func TestRealCatalogHasThePartNumbersTheDocumentationNames(t *testing.T) {
	o := realOfficial(t)
	// 0210.130 (household contents): the part number is at 251, not 256; the
	// object number follows in 252 to 256 (release 1.6 swapped them; the sample
	// of the GDV has a blank at 251 in its one 0210.130 record)
	for _, part := range []string{"1", "2"} {
		l := layoutOf(t, o.catalog, "0210", "130", part)
		if l.PartPos() != 251 {
			t.Errorf("0210.130 part %s: number at %d, want 251", part, l.PartPos())
		}
		if f, ok := l.FieldAt(252); !ok || f.Len != 5 || f.Kind != catalog.Numeric {
			t.Errorf("0210.130 part %s: field at 252 = %+v, want the 5-digit object number", part, f)
		}
	}
	// the distribution of part number positions of docs/architecture.md 1.1:
	// 256 for 141 parts, 43 for 37, none for 18, ten different positions
	at := map[int]int{}
	for _, l := range o.data.Layouts {
		at[l.PartPos]++
	}
	if at[256] != 141 || at[43] != 37 || at[catalog.NoPartNumber] != 18 || len(at) != 11 {
		t.Errorf("part number positions = %v, want 141 at 256, 37 at 43, 18 without, ten positions in all", at)
	}
}

// The five accident parts of 0220.030 and the two of 0221.030, as
// docs/architecture.md 3.1 reads them from the page: number position and the
// weak position (the repetition of the number, or the constant "X" of part 2).
func TestRealCatalogHasTheAccidentPartsWhereThePageSaysTheyAre(t *testing.T) {
	o := realOfficial(t)
	weak := func(pos int, value string) []catalog.Discriminator {
		return []catalog.Discriminator{{Pos: pos, Values: []string{value}, Weak: true}}
	}
	for _, c := range []struct {
		recordType, part string
		partPos          int
		discriminators   []catalog.Discriminator
	}{
		{"0220", "1", 49, weak(250, "1")},
		{"0220", "2", 49, weak(256, "X")}, // no repetition: its byte 250 is data
		{"0220", "3", 43, weak(250, "3")},
		{"0220", "4", 49, weak(249, "4")}, // 249, not 250, since release 2013
		{"0220", "9", 60, weak(250, "9")},
		{"0221", "2", 49, weak(256, "X")},
		{"0221", "3", 43, weak(250, "3")},
	} {
		ls := dataLayouts(o.data, c.recordType, "030", c.part)
		if len(ls) != 1 {
			t.Errorf("%s.030 part %s: %d layouts, want 1", c.recordType, c.part, len(ls))
			continue
		}
		if ls[0].PartPos != c.partPos || !reflect.DeepEqual(ls[0].Discriminators, c.discriminators) {
			t.Errorf("%s.030 part %s: number at %d, discriminators %+v; want %d and %+v",
				c.recordType, c.part, ls[0].PartPos, ls[0].Discriminators, c.partPos, c.discriminators)
		}
	}
}

// 081 uses the records of 080, 600 those of 050, and 200 to 209 are delivered
// without 021X and 022X (Anlage 1 "Spartenverzeichnis" and the FAQ).
func TestRealCatalogChoosesTheRecordsOfTheLinesAnlage1Names(t *testing.T) {
	o := realOfficial(t)
	groups := map[string]string{}
	noRecords := map[string]bool{}
	for _, l := range o.data.LinesOfBusiness {
		groups[l.Code] = l.Group
		noRecords[l.Code] = l.NoLineRecords
	}
	for line, want := range map[string]string{"081": "080", "082": "080", "083": "080", "089": "080", "600": "050", "171": "170", "191": "190"} {
		if groups[line] != want {
			t.Errorf("line %s uses the records of %q, want %q", line, groups[line], want)
		}
	}
	// 200 to 209: the directory lists 200, 201, 202 and 209; 203 to 208 are no lines of business at all
	for code := 200; code <= 209; code++ {
		line := fmt.Sprint(code)
		_, listed := groups[line]
		want := slices.Contains([]string{"200", "201", "202", "209"}, line)
		if listed != want || noRecords[line] != want {
			t.Errorf("line %s: listed %v, without 021X/022X %v; want both %v", line, listed, noRecords[line], want)
		}
	}
	// the choice follows: a household record of 081 is read with the layouts of 080, one of 600 with those of 050
	fire := layoutOf(t, o.catalog, "0210", "080", "1")
	motor := layoutOf(t, o.catalog, "0210", "050", "1")
	for _, c := range []struct {
		line string
		want *catalog.Layout
	}{{"081", fire}, {"080", fire}, {"600", motor}, {"050", motor}} {
		choice := o.catalog.Choose(catalog.Header{}, blankRecord("0210", c.line, "1", c.want.PartPos()))
		if choice.Kind != catalog.Certain || choice.Layout != c.want {
			t.Errorf("0210 line %s: choice %v, layout %v; want the layout of line %s", c.line, choice.Kind, choice.Layout, c.want.LineOfBusiness())
		}
	}
	// a line delivered without 021X and 022X never gets the generic layout
	generic := layoutOf(t, o.catalog, "0210", catalog.Fallback, "1")
	if c := o.catalog.Choose(catalog.Header{}, blankRecord("0210", "200", "1", generic.PartPos())); c.Kind != catalog.Unknown || (c.Origin == catalog.OriginFallback) {
		t.Errorf("0210 line 200: %v, fallback %v; want no layout and no fallback", c.Kind, (c.Origin == catalog.OriginFallback))
	}
	// a line the directory does not list gets no layout either, only the fallback as candidate
	if c := o.catalog.Choose(catalog.Header{}, blankRecord("0210", "999", "1", generic.PartPos())); c.Kind != catalog.Unknown || c.Origin != catalog.OriginFallback || len(c.Candidates) != 1 || c.Candidates[0] != generic {
		t.Errorf("0210 line 999: %v, fallback %v, %d candidates; want Unknown with the fallback layout as candidate", c.Kind, (c.Origin == catalog.OriginFallback), len(c.Candidates))
	}
	for _, line := range []string{"041", "029"} {
		for _, recordType := range []string{"0210", "0211", "0220", "0221"} {
			l := layoutOf(t, o.catalog, recordType, catalog.Fallback, "1")
			if c := o.catalog.Choose(catalog.Header{}, blankRecord(recordType, line, "1", l.PartPos())); c.Kind != catalog.Unknown || c.Layout != nil {
				t.Errorf("%s line %s: %v with layout %v; want Unknown: the directory of 2023 does not list it", recordType, line, c.Kind, c.Layout)
			}
		}
	}
}

// blankRecord is a record of blanks with record type, line of business and
// the part number at its position.
func blankRecord(recordType, line, part string, partPos int) []byte {
	r := []byte(strings.Repeat(" ", catalog.RecordLen))
	copy(r, recordType)
	copy(r[wire.LineOfBusinessPos-1:], line)
	if partPos > 0 {
		copy(r[partPos-1:], part)
	}
	return r
}

// usedTables counts the fields that use each table, by its name.
func usedTables(layouts []catalog.LayoutData) map[string]int {
	out := map[string]int{}
	for i := range layouts {
		for _, f := range layouts[i].Fields {
			if f.Table != "" {
				out[f.Table]++
			}
		}
	}
	return out
}

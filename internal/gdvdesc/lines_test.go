// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

func TestSupplementLineGroupsBecomeTheLineOfBusinessDirectory(t *testing.T) {
	data, err := Build(fullDescription())
	if err != nil {
		t.Fatal(err)
	}
	want := []catalog.LineOfBusinessData{
		{Code: "010"},
		{Code: "020"},
		{Code: "030"},
		{Code: "040"},
		{Code: "050"},
		{Code: "051"},
		{Code: "052"},
		{Code: "053"},
		{Code: "054"},
		{Code: "055"},
		{Code: "059"},
		{Code: "060"}, // the general records: its own layouts, else the fallback
		{Code: "070"},
		{Code: "080"},
		{Code: "081", Group: "080"},
		{Code: "110"},
		{Code: "130"},
		{Code: "140"},
		{Code: "170"},
		{Code: "172", Group: "170"}, // white space inside the text does not matter
		{Code: "190"},
		{Code: "191", Group: "190"},
		{Code: "200", NoLineRecords: true},
		{Code: "510"},
		{Code: "550"},
		{Code: "560"},
		{Code: "570"},
		{Code: "580"},
		{Code: "600", Group: "050"}, // "Kfz" alone is motor, line 050
		{Code: "684"},
	}
	if !slices.Equal(data.LinesOfBusiness, want) {
		t.Errorf("lines = %+v\nwant    %+v", data.LinesOfBusiness, want)
	}
	if _, err := catalog.New(data); err != nil {
		t.Errorf("catalog.New: %v", err)
	}
}

func TestSupplementLineEvidenceRemovedFailsAsS5(t *testing.T) {
	const by = "Nutzung dieser Sparte nach der Satzdefinition von "
	line := func(d *Description, code string) *LineEntry {
		i := slices.IndexFunc(d.Lines, func(e LineEntry) bool { return e.Code == code })
		if i < 0 {
			panic("no such line in the fixture")
		}
		return &d.Lines[i]
	}
	setGroup := func(code, group string) func(d *Description) {
		return func(d *Description) { line(d, code).Group = group }
	}
	drop := func(codes ...string) func(d *Description) {
		return func(d *Description) {
			d.Lines = slices.DeleteFunc(d.Lines, func(e LineEntry) bool { return slices.Contains(codes, e.Code) })
		}
	}
	tests := []struct {
		name    string
		change  func(d *Description)
		where   string
		unknown bool // the error is ErrUnknownText
	}{
		{"a new kind of text", setGroup("010", "Sonderregel"), "line 010", true},
		{"no text at all", setGroup("010", ""), "line 010", true},
		{"a known text without the prefix", setGroup("010", "nach der Satzdefinition von Leben"), "line 010", true},
		{"a text that names a line of the directory, but is not in the table", setGroup("191", by+"Transportversicherung"), "line 191", true},
		{"the line a known text points at is gone", drop("190"), "line 191", false},
		{"the line a known text points at has another name", func(d *Description) { line(d, "190").Name = "Seeversicherung" }, "line 190", false},
		{"the renamed line comes after a line that names it", func(d *Description) {
			l := *line(d, "190")
			l.Name = "Seeversicherung"
			d.Lines = append(slices.DeleteFunc(d.Lines, func(e LineEntry) bool { return e.Code == "190" }), l)
		}, "line 190", false},
		{"the name of the target only inside a word", func(d *Description) { line(d, "050").Name = "Kraftfahrtversicherungen" }, "line 050", false},
		{"a known text is no longer used", drop("600"), "group text 26 of the supplement", false},
		{"no directory at all", func(d *Description) { d.Lines = nil }, "group text 1 of the supplement", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := fullDescription()
			tt.change(&d)
			_, err := Build(d)
			var se *SupplementError
			if !errors.As(err, &se) || se.ID != "S5" || se.Where != tt.where {
				t.Fatalf("err = %v, want S5 at %s", err, tt.where)
			}
			if errors.Is(err, ErrUnknownText) != tt.unknown || !errors.Is(err, ErrSupplement) {
				t.Errorf("err = %v: errors.Is(ErrUnknownText) = %t, want %t", err, !tt.unknown, tt.unknown)
			}
		})
	}
}

// Releases 2013, 2015 and 2018 say of the Schutzbrief lines 241 and 244 that they
// "müssten als Sparte 510 geliefert werden", a text without the usual prefix;
// release 2023 has the general records for them. A text is read only in the
// releases it was written for.
func TestSupplementLineGroupTextOfOneReleaseIsReadOnlyInThatRelease(t *testing.T) {
	const text = "müsste als Sparte 510 geliefert werden"
	d := fullDescription()
	d.Lines = append(d.Lines, LineEntry{Code: "241", Name: "Schutzbriefversicherung", Group: text})
	for _, release := range []string{"2013-07-01", "2015-06-01", "2018-07-01"} {
		data, err := Build(inRelease(d, release))
		if err != nil {
			t.Fatalf("release %s: %v", release, err)
		}
		if i := slices.IndexFunc(data.LinesOfBusiness, func(l catalog.LineOfBusinessData) bool { return l.Code == "241" }); i < 0 || data.LinesOfBusiness[i].Group != "510" {
			t.Errorf("release %s: line 241 = %+v, want group 510", release, data.LinesOfBusiness)
		}
	}
	for _, release := range []string{"", "2023-12-01"} {
		if _, err := Build(inRelease(d, release)); !errors.Is(err, ErrUnknownText) {
			t.Errorf("release %q: err = %v, want the text unknown", release, err)
		}
	}
}

// A rule of releases 2015 and 2018 that no line of such a description carries is
// missed, like any other; in the other releases it is not looked for.
func TestSupplementLineGroupTextOfItsReleaseMustBeUsed(t *testing.T) {
	for _, release := range []string{"2013-07-01", "2015-06-01", "2018-07-01"} {
		_, err := Build(inRelease(fullDescription(), release))
		var se *SupplementError
		if !errors.As(err, &se) || se.ID != "S5" || se.Where != "group text 28 of the supplement" {
			t.Errorf("release %s without a line that has the text: err = %v, want S5 at group text 28", release, err)
		}
	}
	if _, err := Build(inRelease(fullDescription(), "2023-12-01")); err != nil {
		t.Errorf("release 2023: %v", err)
	}
}

// Anlage 1 of release 2013 has no lines 560 and 570 (the record pages of both
// exist) and gives line 290 two texts, "vom allgemeinen Satz" and "von
// Technische Versicherung"; the later releases have the lines and the first
// text. A text is read in the releases it was written for, the lines of 2013
// keep the general records for 290 (line 170 has pages, so the second text is
// not nothing).
func TestSupplementLinesOfRelease2013(t *testing.T) {
	data, err := Build(withSchutzbrief(inRelease(fullDescription(), "2013-07-01")))
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(data.LinesOfBusiness, func(l catalog.LineOfBusinessData) bool { return l.Code == "290" })
	if i < 0 || data.LinesOfBusiness[i] != (catalog.LineOfBusinessData{Code: "290"}) {
		t.Errorf("line 290 of 2013 = %+v, want the general records", data.LinesOfBusiness)
	}
	if slices.ContainsFunc(data.LinesOfBusiness, func(l catalog.LineOfBusinessData) bool { return l.Code == "560" || l.Code == "570" }) {
		t.Error("lines 560 and 570 in the description of 2013")
	}
	// a line 560 in 2013 and the text of 290 in 2015 are unknown texts
	d := withSchutzbrief(inRelease(fullDescription(), "2013-07-01"))
	d.Lines = append(d.Lines, LineEntry{Code: "560", Name: "Kapitalanlagen", Group: groupPrefix + "nach der Satzdefinition von Kapitalanlage"})
	if _, err := Build(d); !errors.Is(err, ErrUnknownText) {
		t.Errorf("line 560 in 2013: err = %v, want the text unknown", err)
	}
	d = fullDescription()
	d.Lines = append(d.Lines, LineEntry{Code: "290", Name: "sonstige Schadenversicherung", Group: groupPrefix + "nach der Satzdefinition vom allgemeinen Satz und Nutzung dieser Sparte nach der Satzdefinition von Technische Versicherung"})
	for _, release := range []string{"2015-06-01", "2023-12-01"} {
		if _, err := Build(inRelease(d, release)); !errors.Is(err, ErrUnknownText) {
			t.Errorf("the text of 290 in %s: err = %v, want the text unknown", release, err)
		}
	}
}

// Release 2009 leaves the column "Gruppe" empty for most lines. A line with pages
// of its own in 0210, 0211, 0220 or 0221 uses them; one without (029 and 041,
// which the later releases do not list, and 180) gets no records at all, and above
// all not the general ones: no source of the release says which it uses.
func TestSupplementLinesOfRelease2009WithoutAGroupTextHaveOnlyTheRecordsOfTheirPages(t *testing.T) {
	data, err := Build(inRelease(fullDescription(), "2009-11-01"))
	if err != nil {
		t.Fatal(err)
	}
	want := []catalog.LineOfBusinessData{
		{Code: "010"},
		{Code: "029", NoLineRecords: true},
		{Code: "041", NoLineRecords: true},
		{Code: "060"}, // the general records say so
		{Code: "080"},
		{Code: "081", Group: "080"},
		{Code: "170"},
		{Code: "172", Group: "170"},
		{Code: "180", NoLineRecords: true},
	}
	if !slices.Equal(data.LinesOfBusiness, want) {
		t.Errorf("lines = %+v\nwant    %+v", data.LinesOfBusiness, want)
	}
	if _, err := catalog.New(data); err != nil {
		t.Errorf("catalog.New: %v", err)
	}
}

// A page of a record type that does not fall back to the general records (0212,
// 0230) does not make a line one that uses its own records: the line still gets
// none.
func TestSupplementLineOfRelease2009WithPagesOfOtherRecordTypesGetsNoRecords(t *testing.T) {
	d := inRelease(fullDescription(), "2009-11-01")
	d.Lines = append(d.Lines, LineEntry{Code: "050", Name: "Kraftfahrtversicherung"}) // the fixture has 0212.050 and no 0210.050
	data, err := Build(d)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(data.LinesOfBusiness, func(l catalog.LineOfBusinessData) bool { return l.Code == "050" })
	if i < 0 || !data.LinesOfBusiness[i].NoLineRecords {
		t.Errorf("line 050 = %+v, want no records: its only page is a 0212", data.LinesOfBusiness)
	}
}

// An empty text is a text of release 2009 alone: every later release words the
// column for every line, and a missing text there is a changed page.
func TestSupplementLineWithoutAGroupTextIsOnlyReadIn2009(t *testing.T) {
	for _, release := range []string{"2013-07-01", "2015-06-01", "2018-07-01", "2023-12-01", ""} {
		d := inRelease(fullDescription(), release)
		d.Lines = append(slices.Clone(d.Lines), LineEntry{Code: "041", Name: "Privathaftpflichtversicherung"})
		if _, err := Build(d); !errors.Is(err, ErrUnknownText) {
			t.Errorf("release %q: err = %v, want the text unknown", release, err)
		}
	}
}

// The row for the empty text is looked for in 2009 like any other: a directory
// where every line has a text is no directory of 2009.
func TestSupplementEmptyGroupTextOf2009MustBeUsed(t *testing.T) {
	d := inRelease(fullDescription(), "2009-11-01")
	// the lines that carry a text, with the lines their texts name (080 and 170),
	// which carry none: they would be the lines of the empty column
	d.Lines = slices.DeleteFunc(slices.Clone(d.Lines), func(l LineEntry) bool { return slices.Contains([]string{"010", "029", "041", "180"}, l.Code) })
	for i := range d.Lines {
		if d.Lines[i].Code == "080" || d.Lines[i].Code == "170" {
			d.Lines[i].Group = groupPrefix + "nach der Satzdefinition vom allgemeinen Satz"
		}
	}
	_, err := Build(d)
	i := slices.IndexFunc(groupRules(), func(r groupRule) bool { return r.none })
	var se *SupplementError
	if !errors.As(err, &se) || se.ID != "S5" || se.Where != fmt.Sprintf("group text %d of the supplement", i+1) {
		t.Errorf("err = %v, want S5 at the group text of the empty column", err)
	}
}

// What release 2009 words by group (the general records, Feuer-Industrie,
// Technische Versicherung), 2013 words for every line: those texts are not looked
// for in 2009, and a directory of 2009 that carries one of them fails.
func TestSupplementGroupTextsOf2013AreNotReadIn2009(t *testing.T) {
	n := 0
	for _, r := range groupRules() {
		if !slices.Equal(r.scope, since2013) {
			continue
		}
		n++
		d := inRelease(fullDescription(), "2009-11-01")
		d.Lines = append(slices.Clone(d.Lines), LineEntry{Code: "999", Name: "Eine Sparte", Group: r.fullText()})
		if _, err := Build(d); !errors.Is(err, ErrUnknownText) {
			t.Errorf("text %q in 2009: err = %v, want the text unknown", r.text, err)
		}
	}
	if n != 22 {
		t.Errorf("%d group texts of 2013 and later, want 22", n)
	}
}

// A page of any of the four record types with general records makes the line one
// with records of its own; a page of another record type does not.
func TestHasLinePageCountsEveryRecordTypeThatFallsBack(t *testing.T) {
	for recordType, want := range map[string]bool{"0210": true, "0211": true, "0220": true, "0221": true, "0212": false, "0230": false} {
		t.Run(recordType, func(t *testing.T) {
			if got := hasLinePage([]Part{partAt(recordType, "041", "", "1")}, "041"); got != want {
				t.Errorf("hasLinePage with a page of %s = %t, want %t", recordType, got, want)
			}
			if hasLinePage([]Part{partAt(recordType, "041", "", "1")}, "042") {
				t.Errorf("hasLinePage for another line with a page of %s = true", recordType)
			}
		})
	}
}

// Release 2007 leaves the column "Gruppe" empty for every line (126 of 126). A line
// with pages of its own in 0210, 0211, 0220 or 0221 uses them; every other gets
// no records, and not the general ones: nothing in the release says which it
// uses, not even for the lines that later releases word ("Luftfahrt" and the
// subline 081 are lines of the general records and of Feuer-Industrie in 2009).
func TestSupplementLinesOfRelease2007HaveNoGroupTextAndOnlyTheRecordsOfTheirPages(t *testing.T) {
	data, err := Build(inRelease(fullDescription(), "2007-05-15"))
	if err != nil {
		t.Fatal(err)
	}
	want := []catalog.LineOfBusinessData{
		{Code: "010"},
		{Code: "029", NoLineRecords: true},
		{Code: "041", NoLineRecords: true},
		{Code: "060", NoLineRecords: true},
		{Code: "080"},
		{Code: "081", NoLineRecords: true},
		{Code: "170"},
		{Code: "172", NoLineRecords: true},
		{Code: "180", NoLineRecords: true},
	}
	if !slices.Equal(data.LinesOfBusiness, want) {
		t.Errorf("lines = %+v\nwant    %+v", data.LinesOfBusiness, want)
	}
	if _, err := catalog.New(data); err != nil {
		t.Errorf("catalog.New: %v", err)
	}
}

// Every text of a later release is an unknown text in 2007: the column is empty,
// and a line that has a text there is a changed page. The texts of 2013 and the
// three of 2009 alike.
func TestSupplementGroupTextsOfLaterReleasesAreNotReadIn2007(t *testing.T) {
	n := 0
	for _, r := range groupRules() {
		if r.none {
			continue
		}
		n++
		d := inRelease(fullDescription(), "2007-05-15")
		d.Lines = append(slices.Clone(d.Lines), LineEntry{Code: "999", Name: "Eine Sparte", Group: r.fullText()})
		if _, err := Build(d); !errors.Is(err, ErrUnknownText) {
			t.Errorf("text %q in 2007: err = %v, want the text unknown", r.text, err)
		}
	}
	if n != 29 {
		t.Errorf("%d group texts of later releases, want 29 (22 of 2013 and later, two of 2015, two of 2013, three of 2009)", n)
	}
}

// The row for the empty text is looked for in 2007 like any other: with no
// directory at all, the row is missed.
func TestSupplementEmptyGroupTextOf2007MustBeUsed(t *testing.T) {
	d := inRelease(fullDescription(), "2007-05-15")
	d.Lines = nil
	_, err := Build(d)
	i := slices.IndexFunc(groupRules(), func(r groupRule) bool { return r.none })
	var se *SupplementError
	if !errors.As(err, &se) || se.ID != "S5" || se.Where != fmt.Sprintf("group text %d of the supplement", i+1) {
		t.Errorf("err = %v, want S5 at the group text of the empty column", err)
	}
}

// Release 2005 has a group text for each of its 41 lines (010 to 050, 070, 130,
// 140 and 190 are not in its directory). A text names a family of records and
// no line: a line with pages of its own uses them, every other gets no records
// and never the general ones, as in 2007.
func TestSupplementLinesOfRelease2005HaveTheirGroupTextAndOnlyTheRecordsOfTheirPages(t *testing.T) {
	d := Description{Release: "2005-02-16", Parts: []Part{partAt("0210", "080", "", "1"), partAt("0210", "051", "", "1")}, Lines: []LineEntry{
		{Code: "051", Name: "Kfz-Haftpflicht", Group: "Kfz"},
		{Code: "060", Name: "Luftfahrtversicherung", Group: "nicht einzeln def. Sparten"},
		{Code: "080", Name: "Feuerversicherung", Group: "Feuer-Industrie/Gewerb. Sachversicherung"},
		{Code: "081", Name: "Feuer-Industrie-Versicherung", Group: "Feuer-Industrie/Gewerb. Sachversicherung"},
		{Code: "171", Name: "Maschinen-Versicherung", Group: "Technische  Versicherung"},
		{Code: "550", Name: "Investmentfonds", Group: "Investmentfonds"},
		{Code: "580", Name: "Bausparkassen", Group: "Bausparkassen"},
	}}
	data, err := build(d, &supplements{groups: groupRules()})
	if err != nil {
		t.Fatal(err)
	}
	want := []catalog.LineOfBusinessData{
		{Code: "051"},
		{Code: "060", NoLineRecords: true},
		{Code: "080"},
		{Code: "081", NoLineRecords: true},
		{Code: "171", NoLineRecords: true},
		{Code: "550", NoLineRecords: true},
		{Code: "580", NoLineRecords: true},
	}
	if !slices.Equal(data.LinesOfBusiness, want) {
		t.Errorf("lines = %+v\nwant    %+v", data.LinesOfBusiness, want)
	}
}

// The six texts of 2005 are texts of no other release: the column of 2007 is
// empty, and 2009 and later word theirs with "Nutzung dieser Sparte".
func TestSupplementGroupTextsOf2005AreNotReadInOtherReleases(t *testing.T) {
	for _, release := range []string{"2007-05-15", "2009-11-01", "2013-07-01", "2023-12-01"} {
		for _, text := range []string{"Kfz", "nicht einzeln def. Sparten", "Feuer-Industrie/Gewerb. Sachversicherung", "Technische Versicherung", "Investmentfonds", "Bausparkassen"} {
			d := inRelease(fullDescription(), release)
			d.Lines = append(slices.Clone(d.Lines), LineEntry{Code: "999", Name: "Eine Sparte", Group: text})
			if _, err := Build(d); !errors.Is(err, ErrUnknownText) {
				t.Errorf("text %q in %s: err = %v, want the text unknown", text, release, err)
			}
		}
	}
}

// A text of 2005 that no line of the directory carries is a changed page.
func TestSupplementGroupTextsOf2005MustBeUsed(t *testing.T) {
	d := Description{Release: "2005-02-16", Lines: []LineEntry{{Code: "051", Name: "Kfz-Haftpflicht", Group: "Kfz"}}}
	_, err := build(d, &supplements{groups: groupRules()})
	var se *SupplementError
	if !errors.As(err, &se) || se.ID != "S5" || !strings.Contains(se.Reason, "no line of the directory carries this text") {
		t.Errorf("err = %v, want S5: a text without a line", err)
	}
}

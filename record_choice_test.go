// SPDX-License-Identifier: MIT

package gdv_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// choiceCatalog has two accident-like parts whose numbers sit at different
// positions and do not repeat, so a record can fit both, a life part of the same
// record type, and one part of another type.
func choiceCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	layout := func(recordType, part string, partPos int, field string, pos int) catalog.LayoutData {
		return catalog.LayoutData{
			RecordType: recordType, LineOfBusiness: "030", Part: part, PartPos: partPos,
			Fields: []catalog.Field{{Name: field, Pos: pos, Len: 4}},
		}
	}
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{
		layout("0220", "1", 49, "Person", 100),
		layout("0220", "3", 43, "Group", 120),
		layout("0221", "1", 256, "Other", 100),
		{RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Life", Pos: 100, Len: 4}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// choiceRecord is an invented record of 256 bytes: the type, the line of business
// 030 and the given text at the 1-based positions.
func choiceRecord(recordType string, at map[int]string) string {
	b := []byte(strings.Repeat(" ", catalog.RecordLen))
	copy(b, recordType)
	copy(b[wire.LineOfBusinessPos-1:], "030")
	for pos, s := range at {
		copy(b[pos-1:], s)
	}
	return string(b)
}

func readChoice(t *testing.T, c *catalog.Catalog, record string) *gdv.Record {
	t.Helper()
	var got []*gdv.Record
	for rec, err := range gdv.NewReader(strings.NewReader(record), gdv.WithCatalog(orZero(c))).Records() {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, rec)
	}
	if len(got) != 1 {
		t.Fatalf("got %d records, want 1", len(got))
	}
	return got[0]
}

func firstFieldName(l *catalog.Layout) string {
	for f := range l.Fields() {
		return f.Name
	}
	return ""
}

func TestRecordCandidatesOfAnAmbiguousRecord(t *testing.T) {
	t.Parallel()
	rec := readChoice(t, choiceCatalog(t), choiceRecord("0220", map[int]string{43: "3", 49: "1"}))
	if rec.Layout() != nil {
		t.Errorf("layout = %v, want none for an ambiguous record", rec.Layout())
	}
	var names []string
	for _, l := range rec.Candidates() {
		names = append(names, firstFieldName(l))
	}
	if !slices.Equal(names, []string{"Person", "Group"}) {
		t.Errorf("candidates = %v, want [Person Group]", names)
	}
}

func TestRecordCandidatesEmptyWhenKnownOrUnknown(t *testing.T) {
	t.Parallel()
	c := choiceCatalog(t)
	for name, record := range map[string]string{
		"known":   choiceRecord("0220", map[int]string{49: "1"}),
		"unknown": choiceRecord("0999", nil),
	} {
		if got := readChoice(t, c, record).Candidates(); len(got) != 0 {
			t.Errorf("%s: %d candidates, want none", name, len(got))
		}
	}
	if got := (&gdv.Record{}).Candidates(); len(got) != 0 {
		t.Errorf("zero record: %d candidates, want none", len(got))
	}
}

func TestRecordChoiceIsTheCatalogsChoice(t *testing.T) {
	t.Parallel()
	rec := readChoice(t, choiceCatalog(t), choiceRecord("0220", map[int]string{43: "3", 49: "1"}))
	if got := rec.Choice(); got.Kind != catalog.Ambiguous || len(got.Candidates) != 2 || got.Layout != nil {
		t.Errorf("choice = kind %v, %d candidates, layout %v; want ambiguous, 2, none", got.Kind, len(got.Candidates), got.Layout)
	}
	known := readChoice(t, choiceCatalog(t), choiceRecord("0220", map[int]string{49: "1"}))
	if got := known.Choice(); got.Kind != catalog.Certain || got.Layout != known.Layout() {
		t.Errorf("choice = kind %v; want certain with the record's layout", got.Kind)
	}
	if got := (&gdv.Record{}).Choice(); got.Kind != catalog.Unknown || got.Layout != nil {
		t.Errorf("zero record: choice kind %v, want unknown", got.Kind)
	}
}

func TestRecordCandidatesAreACopy(t *testing.T) {
	t.Parallel()
	rec := readChoice(t, choiceCatalog(t), choiceRecord("0220", map[int]string{43: "3", 49: "1"}))
	for name, got := range map[string][]*catalog.Layout{"Candidates": rec.Candidates(), "Choice": rec.Choice().Candidates} {
		if len(got) == 0 {
			t.Fatalf("%s: no candidates", name)
		}
		got[0] = nil
		if rec.Candidates()[0] == nil || rec.Choice().Candidates[0] == nil {
			t.Errorf("%s: changing the returned slice changed the record", name)
		}
	}
}

func TestRecordAsReadsWithTheChosenLayout(t *testing.T) {
	t.Parallel()
	c := choiceCatalog(t)
	record := choiceRecord("0220", map[int]string{43: "3", 49: "1", 100: "AAAA", 120: "BBBB"})
	rec := readChoice(t, c, record)
	if len(rec.Candidates()) != 2 {
		t.Fatalf("%d candidates, want 2", len(rec.Candidates()))
	}
	group := rec.Candidates()[1]

	as, err := rec.As(group)
	if err != nil || as == nil {
		t.Fatalf("As = %v, %v", as, err)
	}
	if as.Layout() != group || as.Part() != "3" {
		t.Errorf("layout part %q, want the given layout with part 3", as.Part())
	}
	v, err := as.Field("Group")
	if err != nil || v.Text() != "BBBB" {
		t.Errorf("Group = %q, %v; want BBBB", v.Text(), err)
	}
	if string(as.Raw()) != record || as.Line() != rec.Line() {
		t.Error("As changed bytes or line")
	}
	if as.Choice().Kind != catalog.Ambiguous || len(as.Candidates()) != 2 {
		t.Error("As changed the choice the catalog made")
	}
	if rec.Layout() != nil || len(rec.Candidates()) != 2 {
		t.Error("As changed the original record")
	}
}

func TestRecordAsRefusesALayoutOutsideTheRecordsGroup(t *testing.T) {
	t.Parallel()
	c := choiceCatalog(t)
	rec := readChoice(t, c, choiceRecord("0220", map[int]string{43: "3", 49: "1"}))
	named := map[string]*catalog.Layout{}
	for l := range c.Layouts() {
		named[firstFieldName(l)] = l
	}
	other := named["Other"]
	for name, l := range map[string]*catalog.Layout{"other record type": other, "life for an accident record": named["Life"], "nil": nil} {
		as, err := rec.As(l)
		var fe *gdv.FieldError
		if !errors.Is(err, gdv.ErrLayoutMismatch) || !errors.As(err, &fe) || fe.RecordType != "" || as != nil {
			t.Errorf("%s: record %v, error %v; want no record and ErrLayoutMismatch without content", name, as, err)
		}
	}
	if _, err := (&gdv.Record{}).As(other); !errors.Is(err, gdv.ErrLayoutMismatch) {
		t.Errorf("zero record: error %v, want ErrLayoutMismatch", err)
	}
}

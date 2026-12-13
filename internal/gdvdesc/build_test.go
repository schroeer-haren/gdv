// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

// f is an alphanumeric field of the given length.
func f(name string, length int) Field {
	return Field{Name: name, Len: length}
}

// filler is a placeholder that takes what is left.
func filler() Field { return Field{Name: "Leerstellen", Placeholder: true} }

// simplePart is invented: a record type without line, with number and filler.
func simplePart(fields ...Field) Part {
	return Part{RecordType: "0900", Number: "1", Fields: fields}
}

// buildPlain builds without supplements: the tests of layouts and tables do not
// need the parts that the supplements look for.
func buildPlain(d Description) (catalog.Data, error) { return build(d, &supplements{}) }

func buildOne(t *testing.T, p Part) catalog.Data {
	t.Helper()
	data, err := buildPlain(Description{Parts: []Part{p}})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	return data
}

func TestBuildPositionsFollowFieldOrderAndPlaceholderFillsTo256(t *testing.T) {
	data := buildOne(t, simplePart(
		f("Satzart", 4), f("Satznummer", 1), Field{Name: "Betrag", Len: 11, Kind: catalog.Numeric, Decimals: 2}, filler(),
	))
	if len(data.Layouts) != 1 {
		t.Fatalf("layouts = %d, want 1", len(data.Layouts))
	}
	l := data.Layouts[0]
	want := []catalog.Field{
		{Name: "Satzart", Pos: 1, Len: 4},
		{Name: "Satznummer", Pos: 5, Len: 1},
		{Name: "Betrag", Pos: 6, Len: 11, Kind: catalog.Numeric, Decimals: 2},
		{Name: "Leerstellen", Pos: 17, Len: 240, Filler: true},
	}
	if !slices.Equal(l.Fields, want) {
		t.Errorf("fields = %+v, want %+v", l.Fields, want)
	}
	if l.RecordType != "0900" || l.Part != "1" {
		t.Errorf("record type, part = %q, %q", l.RecordType, l.Part)
	}
}

func TestBuildErrorsNameThePositionNeverContent(t *testing.T) {
	tests := []struct {
		name   string
		part   Part
		want   error
		inText string
	}{
		{"gap: stated position beyond the running sum", simplePart(f("A", 4), Field{Name: "B", Len: 2, Pos: 7}, filler()), ErrGap, "bytes 5 to 6"},
		{"overlap: stated position inside the previous field", simplePart(f("A", 4), Field{Name: "B", Len: 2, Pos: 3}, filler()), ErrOverlap, "position 3"},
		{"no placeholder and short of 256", simplePart(f("A", 255)), ErrLength, "255"},
		{"no placeholder and beyond 256", simplePart(f("A", 200), f("B", 57)), ErrLength, "257"},
		{"placeholder cannot fill a negative rest", simplePart(f("A", 200), f("B", 57), filler()), ErrLength, "257"},
		{"two placeholders", simplePart(f("A", 10), filler(), filler()), ErrPlaceholder, ""},
		{"field without length", simplePart(f("A", 0), filler()), ErrLength, "position 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := buildPlain(Description{Parts: []Part{tt.part}})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if !strings.Contains(err.Error(), tt.inText) {
				t.Errorf("err = %q, want it to contain %q", err, tt.inText)
			}
		})
	}
}

func TestBuildErrorDoesNotRevealFieldNamesOrRemarks(t *testing.T) {
	p := simplePart(f("GEHEIMNAME", 4), Field{Name: "X", Len: 2, Pos: 9, Remark: "GEHEIMBEMERKUNG"}, filler())
	_, err := buildPlain(Description{Parts: []Part{p}})
	if err == nil || strings.Contains(err.Error(), "GEHEIM") {
		t.Errorf("err = %v, want an error without names or remarks", err)
	}
}

func TestBuildPlaceholderOfLengthZeroInTheMiddleEmitsNoField(t *testing.T) {
	// Fields add up to 256 already: the placeholder in the middle has 0 bytes.
	data := buildOne(t, simplePart(f("A", 100), filler(), f("B", 156)))
	got := data.Layouts[0].Fields
	want := []catalog.Field{{Name: "A", Pos: 1, Len: 100}, {Name: "B", Pos: 101, Len: 156}}
	if !slices.Equal(got, want) {
		t.Errorf("fields = %+v, want %+v", got, want)
	}
}

func TestBuildPlaceholderInTheMiddleShiftsTheFieldsAfterIt(t *testing.T) {
	data := buildOne(t, simplePart(f("A", 100), filler(), f("B", 100)))
	got := data.Layouts[0].Fields
	want := []catalog.Field{{Name: "A", Pos: 1, Len: 100}, {Name: "Leerstellen", Pos: 101, Len: 56, Filler: true}, {Name: "B", Pos: 157, Len: 100}}
	if !slices.Equal(got, want) {
		t.Errorf("fields = %+v, want %+v", got, want)
	}
}

func TestBuildPlaceholderWithStatedLengthIsAFieldOfThatLength(t *testing.T) {
	p := simplePart(f("A", 200), Field{Name: "Leerstellen", Placeholder: true, Len: 56, Pos: 201})
	data := buildOne(t, p)
	if got := data.Layouts[0].Fields[1]; got.Pos != 201 || got.Len != 56 {
		t.Errorf("placeholder = %+v, want 201/56", got)
	}
}

func TestBuildStatedPositionsThatAgreeAreAccepted(t *testing.T) {
	buildOne(t, simplePart(Field{Name: "A", Len: 4, Pos: 1}, Field{Name: "B", Len: 252, Pos: 5}))
}

func TestBuildPartNumberPositionIsTheFieldSatznummer(t *testing.T) {
	data := buildOne(t, simplePart(f("Satzart", 4), f("Satznummer", 1), filler()))
	if got := data.Layouts[0].PartPos; got != 5 {
		t.Errorf("PartPos = %d, want 5", got)
	}
	data = buildOne(t, simplePart(f("Satzart", 4), filler()))
	if got := data.Layouts[0].PartPos; got != catalog.NoPartNumber {
		t.Errorf("PartPos = %d, want NoPartNumber", got)
	}
}

func TestBuildTwoFieldsSatznummerIsAnError(t *testing.T) {
	_, err := buildPlain(Description{Parts: []Part{simplePart(f("Satznummer", 1), f("Satznummer", 1), filler())}})
	if !errors.Is(err, ErrDescription) {
		t.Errorf("err = %v, want ErrDescription", err)
	}
}

func TestBuildResultIsAcceptedByCatalogNew(t *testing.T) {
	data := buildOne(t, simplePart(f("Satzart", 4), f("Satznummer", 1), filler()))
	if _, err := catalog.New(data); err != nil {
		t.Errorf("catalog.New: %v", err)
	}
}

func TestBuildCarriesLineVersionAndSources(t *testing.T) {
	src := []catalog.Source{{Name: "x", Date: "2023-12-01", SHA256: "ab"}}
	d := Description{Sources: src, Parts: []Part{{RecordType: "0210", Line: "030", Number: "2", Version: "2.3", Fields: []Field{f("A", 256)}}}}
	data, err := buildPlain(d)
	if err != nil {
		t.Fatal(err)
	}
	l := data.Layouts[0]
	if l.LineOfBusiness != "030" || l.Version != "2.3" || l.Part != "2" {
		t.Errorf("layout = %+v", l)
	}
	if !slices.Equal(data.Sources, src) {
		t.Errorf("sources = %+v", data.Sources)
	}
}

func TestBuildListsTheVersionOfEveryRecordTypeAndLineInTheRelease(t *testing.T) {
	part := func(recordType, line, number, version string) Part {
		return Part{RecordType: recordType, Line: line, Number: number, Version: version, Fields: []Field{f("Satznummer", 1), filler()}}
	}
	d := Description{Release: "2023-12-01", Parts: []Part{
		part("0900", "", "1", "1.2"), part("0900", "", "2", "1.2"), // two parts, one version
		part("0901", "010", "1", "1.0"), part("0901", "020", "1", "1.1"), // a line each
		part("0902", "", "1", ""), // the source names no version
	}}
	data, err := buildPlain(d)
	if err != nil {
		t.Fatal(err)
	}
	want := []catalog.ReleaseData{{Date: "2023-12-01", Versions: []catalog.VersionData{
		{RecordType: "0900", Version: "1.2"},
		{RecordType: "0901", Line: "010", Version: "1.0"},
		{RecordType: "0901", Line: "020", Version: "1.1"},
	}}}
	if !slices.EqualFunc(data.Releases, want, func(a, b catalog.ReleaseData) bool { return a.Date == b.Date && slices.Equal(a.Versions, b.Versions) }) {
		t.Errorf("releases = %+v, want %+v", data.Releases, want)
	}
	if data.Layouts[0].Version != "1.2" || data.Layouts[4].Version != "" {
		t.Errorf("layout versions = %q, %q: they stay as the parts have them", data.Layouts[0].Version, data.Layouts[4].Version)
	}
}

func TestBuildWithoutAReleaseDateListsNoRelease(t *testing.T) {
	p := simplePart(f("Satznummer", 1), filler())
	p.Version = "1.2"
	data, err := buildPlain(Description{Parts: []Part{p}})
	if err != nil || len(data.Releases) != 0 {
		t.Errorf("releases = %+v, %v, want none: the date of the release is unknown", data.Releases, err)
	}
}

func TestBuildGivesTheNewestVersionToAllPagesOfARecordTypeAndLine(t *testing.T) {
	// 0220.580 of the real release has two pages, subtypes 01 (version 1.1) and 2
	// (version 1.2): the header holds one version for the record type and line,
	// and both pages are valid in the release.
	part := func(recordType, line, number, version string) Part {
		return Part{RecordType: recordType, Line: line, Number: number, Version: version, Fields: []Field{f("Satznummer", 1), filler()}}
	}
	d := Description{Release: "2023-12-01", Parts: []Part{
		part("0900", "", "1", "1.9"), part("0900", "", "2", "1.10"), // numbers, not text
		part("0901", "010", "1", "1.2"), part("0901", "010", "2", "1.3"),
		part("0901", "020", "1", "1.1"),                               // another line: its own
		part("0902", "", "1", "1.4"), part("0902", "010", "1", "1.5"), // a line and none are different
	}}
	data, err := buildPlain(d)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, l := range data.Layouts {
		got = append(got, l.RecordType+"/"+l.LineOfBusiness+"/"+l.Part+"="+l.Version)
	}
	want := []string{"0900//1=1.10", "0900//2=1.10", "0901/010/1=1.3", "0901/010/2=1.3", "0901/020/1=1.1", "0902//1=1.4", "0902/010/1=1.5"}
	if !slices.Equal(got, want) {
		t.Errorf("layout versions = %v, want %v", got, want)
	}
	var listed []string
	for _, v := range data.Releases[0].Versions {
		listed = append(listed, v.RecordType+"/"+v.Line+"="+v.Version)
	}
	if want := []string{"0900/=1.10", "0901/010=1.3", "0901/020=1.1", "0902/=1.4", "0902/010=1.5"}; !slices.Equal(listed, want) {
		t.Errorf("release = %v, want %v", listed, want)
	}
}

func TestBuildRefusesAVersionAndNoneForOneRecordTypeAndLine(t *testing.T) {
	part := func(number, version string) Part {
		return Part{RecordType: "0900", Number: number, Version: version, Fields: []Field{f("Satznummer", 1), filler()}}
	}
	onLine := part("1", "1.2")
	onLine.Line = "010"
	for name, parts := range map[string][]Part{
		"first the version": {part("1", "1.2"), part("2", "")},
		"first none":        {part("1", ""), part("2", "1.2")},
		"on a line":         {onLine, func() Part { p := part("2", ""); p.Line = "010"; return p }()},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := buildPlain(Description{Release: "2023-12-01", Parts: parts})
			if !errors.Is(err, ErrDescription) {
				t.Fatalf("err = %v, want ErrDescription", err)
			}
			if want := "0900"; strings.Contains(name, "line") && !strings.Contains(err.Error(), want+".010") || !strings.Contains(err.Error(), want) {
				t.Errorf("err = %q, want it to name %s (and the line)", err, want)
			}
			if strings.Contains(err.Error(), "1.2") {
				t.Errorf("err = %q names a version: errors say where, not what", err)
			}
		})
	}
}

func TestBuildHeaderSlotsCarryTheVersionOfTheHeader(t *testing.T) {
	d := fullDescription()
	data, err := Build(d)
	if err != nil {
		t.Fatal(err)
	}
	if len(data.HeaderSlots) != len(d.Slots) {
		t.Fatalf("%d header slots, want %d", len(data.HeaderSlots), len(d.Slots))
	}
	first := catalog.HeaderSlotData{HeaderVersion: "2.5", Part: "1", Pos: 171, RecordType: "0210", Line: "080"} // the line comes from the heading
	if data.HeaderSlots[0] != first {
		t.Errorf("first slot = %+v, want %+v", data.HeaderSlots[0], first)
	}
	fallback := catalog.HeaderSlotData{HeaderVersion: "2.5", Part: "1", Pos: 201, RecordType: "0220", Line: catalog.Fallback}
	if data.HeaderSlots[4] != fallback {
		t.Errorf("slot %d = %+v, want %+v", 4, data.HeaderSlots[4], fallback)
	}
}

func TestBuildRefusesHeaderSlotsWithoutAVersionOfTheHeader(t *testing.T) {
	tests := map[string]func(*Description){
		"no page 0001": func(d *Description) {
			d.Parts = slices.DeleteFunc(d.Parts, func(p Part) bool { return p.RecordType == "0001" })
		},
		"no version of 0001": func(d *Description) { partOf(*d, "0001", "").Version = "" },
		"two versions of 0001": func(d *Description) {
			d.Parts = append(d.Parts, versioned(partAt("0001", "", "", "2"), "2.6"))
		},
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			d := fullDescription()
			change(&d)
			// without the rule of S12, which needs the page 0001 itself (TestSupplementThePeriodWithoutItsPartFailsAsS12)
			s := newSupplements()
			s.splits = slices.DeleteFunc(s.splits, func(r splitRule) bool { return r.supplement() == "S12" })
			if _, err := build(d, s); !errors.Is(err, ErrDescription) {
				t.Errorf("err = %v, want ErrDescription", err)
			}
		})
	}
}

func TestBuildMarksOnlyPlaceholdersAsFillers(t *testing.T) {
	// A field that is merely called "Leerstellen" (with a
	// length) is a field of the description: only a placeholder gives way.
	data := buildOne(t, simplePart(f("Satznummer", 5), f("Leerstellen", 3), filler()))
	var fillers []string
	for _, fl := range data.Layouts[0].Fields {
		if fl.Filler {
			fillers = append(fillers, fl.Name+"@"+strconv.Itoa(fl.Pos))
		}
	}
	if !slices.Equal(fillers, []string{"Leerstellen@9"}) {
		t.Errorf("fillers = %v, want only the placeholder at 9", fillers)
	}
}

// A remark that says "Immer negativ" on an amount without a sign field is the
// only place the description says which sign the digits have: the catalog
// carries it (catalog.Field.AlwaysNegative). Other remarks, other kinds and the
// words in a text field carry nothing.
func TestBuildMarksAnAmountTheRemarkCallsAlwaysNegative(t *testing.T) {
	amount := func(name, remark string) Field {
		return Field{Name: name, Len: 14, Kind: catalog.Numeric, Decimals: 2, Remark: remark}
	}
	data := buildOne(t, simplePart(
		amount("Rückstand", "Summe aus Kosten. Immer negativ (12,2 Stellen)"),
		amount("Upper", "IMMER NEGATIV"),
		amount("Plain", "(12,2 Stellen)"),
		amount("Mostly", "Meistens negativ"),
		Field{Name: "Text", Len: 10, Remark: "Immer negativ"},
		filler(),
	))
	got := map[string]bool{}
	for _, fl := range data.Layouts[0].Fields {
		got[fl.Name] = fl.AlwaysNegative
	}
	want := map[string]bool{"Rückstand": true, "Upper": true, "Plain": false, "Mostly": false, "Text": false, "Leerstellen": false}
	if !maps.Equal(got, want) {
		t.Errorf("AlwaysNegative = %v, want %v", got, want)
	}
}

// A layout links to the page of its part when the description knows where its pages are; a part without
// a page, or a description without a place for them, gives none.
func TestBuildLinksEveryLayoutToItsPage(t *testing.T) {
	t.Parallel()
	const base = "https://example.org/rel2023/"
	part := func(page string) Part {
		p := simplePart(f("A", 4), filler())
		p.Page = page
		return p
	}
	tests := []struct {
		name string
		desc Description
		want string
	}{
		{"page and base", Description{PageBase: base, Parts: []Part{part("ds0900.htm")}}, base + "ds0900.htm"},
		{"no base", Description{Parts: []Part{part("ds0900.htm")}}, ""},
		{"no page", Description{PageBase: base, Parts: []Part{part("")}}, ""},
	}
	for _, c := range tests {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			data, err := buildPlain(c.desc)
			if err != nil {
				t.Fatal(err)
			}
			if got := data.Layouts[0].Source; got != c.want {
				t.Errorf("Source = %q, want %q", got, c.want)
			}
		})
	}
}

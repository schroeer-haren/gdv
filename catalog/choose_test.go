// SPDX-License-Identifier: MIT

package catalog_test

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

// record builds an invented 256-byte record: blanks, with the given bytes at the given positions.
func record(recordType, lob string, bytesAt map[int]string) []byte {
	b := make([]byte, catalog.RecordLen)
	for i := range b {
		b[i] = ' '
	}
	copy(b, recordType)
	copy(b[10:], lob)
	for pos, s := range bytesAt {
		copy(b[pos-1:], s)
	}
	return b
}

func chooseCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{
		{RecordType: "0200", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Any1", Pos: 44, Len: 8}}},
		{RecordType: "0200", Part: "2", PartPos: 256, Fields: []catalog.Field{{Name: "Any2", Pos: 72, Len: 8}}},
		{RecordType: "0210", LineOfBusiness: "050", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Motor", Pos: 50, Len: 4}}},
		{RecordType: "0210", LineOfBusiness: "130", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Home", Pos: 50, Len: 4}}},
		{RecordType: "0220", LineOfBusiness: "030", Part: "1", PartPos: 49, Fields: []catalog.Field{{Name: "Person", Pos: 86, Len: 4}}},
		{RecordType: "0220", LineOfBusiness: "030", Part: "3", PartPos: 43, Fields: []catalog.Field{{Name: "Three", Pos: 86, Len: 4}}},
		{RecordType: "0211", LineOfBusiness: "050", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Own", Pos: 50, Len: 4}}},
		{RecordType: "0211", LineOfBusiness: "000", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Fallback1", Pos: 50, Len: 4}}},
		{RecordType: "0211", LineOfBusiness: "000", Part: "2", PartPos: 256, Fields: []catalog.Field{{Name: "Fallback2", Pos: 50, Len: 4}}},
		{
			RecordType: "0230", Part: "1", PartPos: 256, Discriminators: []catalog.Discriminator{{Pos: 60, Values: []string{"AB"}}},
			Fields: []catalog.Field{{Name: "KindAB", Pos: 70, Len: 4}},
		},
		{
			RecordType: "0230", Part: "1", PartPos: 256, Discriminators: []catalog.Discriminator{{Pos: 60, Values: []string{"CD"}}},
			Fields: []catalog.Field{{Name: "KindCD", Pos: 70, Len: 4}},
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestChoose(t *testing.T) {
	t.Parallel()
	c := chooseCatalog(t)
	tests := []struct {
		name      string
		record    []byte
		want      catalog.ChoiceKind
		wantField string // a field only the chosen layout has
	}{
		{"part 1 of a generic layout", record("0200", "050", map[int]string{256: "1"}), catalog.Certain, "Any1"},
		{"part 2 of a generic layout", record("0200", "050", map[int]string{256: "2"}), catalog.Certain, "Any2"},
		{"unknown part number", record("0200", "050", map[int]string{256: "9"}), catalog.Unknown, ""},
		{"empty part number", record("0200", "050", nil), catalog.Unknown, ""},
		{"unknown record type", record("0999", "050", map[int]string{256: "1"}), catalog.Unknown, ""},
		{"line of business picks the layout", record("0210", "130", map[int]string{256: "1"}), catalog.Certain, "Home"},
		{"line of business without a layout", record("0210", "999", map[int]string{256: "1"}), catalog.Unknown, ""},
		{"part number at position 49", record("0220", "030", map[int]string{43: "000001", 49: "1"}), catalog.Certain, "Person"},
		{"part number at position 43", record("0220", "030", map[int]string{43: "3"}), catalog.Certain, "Three"},
		{"discriminator picks the layout", record("0230", "", map[int]string{60: "CD", 256: "1"}), catalog.Certain, "KindCD"},
		{"no discriminator matches", record("0230", "", map[int]string{60: "XX", 256: "1"}), catalog.Unknown, ""},
		{"fallback for a line of business without layout", record("0211", "777", map[int]string{256: "2"}), catalog.Certain, "Fallback2"},
		{"own layout beats the fallback", record("0211", "050", map[int]string{256: "1"}), catalog.Certain, "Own"},
		{"no fallback if the line has a layout of its own", record("0211", "050", map[int]string{256: "2"}), catalog.Unknown, ""},
		{"too short", []byte("020"), catalog.Unknown, ""},
		{"empty", nil, catalog.Unknown, ""},
		{"too long", append(record("0200", "050", map[int]string{256: "1"}), ' '), catalog.Unknown, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := c.Choose(catalog.Header{}, tt.record)
			if got.Kind != tt.want || got.NoNumber {
				t.Fatalf("kind = %v, no number %v; want %v, false", got.Kind, got.NoNumber, tt.want)
			}
			if tt.wantField == "" {
				if got.Layout != nil {
					t.Errorf("layout = %s, want none", got.Layout.Part())
				}
				return
			}
			if _, err := got.Layout.Field(tt.wantField); err != nil {
				t.Errorf("chosen layout has no field %s", tt.wantField)
			}
		})
	}
}

func TestChooseAmbiguousListsCandidatesButNoLayout(t *testing.T) {
	t.Parallel()
	got := chooseCatalog(t).Choose(catalog.Header{}, record("0220", "030", map[int]string{43: "3", 49: "1"}))
	if got.Kind != catalog.Ambiguous || got.Layout != nil || len(got.Candidates) != 2 {
		t.Errorf("choice = kind %v, layout %v, %d candidates; want ambiguous, none, 2", got.Kind, got.Layout, len(got.Candidates))
	}
}

// layoutNamed returns the name of the one field a layout of the test catalogs has
// to tell layouts apart, or "" for no layout.
func layoutNamed(l *catalog.Layout) string {
	if l == nil {
		return ""
	}
	for f := range l.Fields() {
		return f.Name
	}
	return ""
}

func mustNew(t *testing.T, layouts ...catalog.LayoutData) *catalog.Catalog {
	t.Helper()
	c, err := catalog.New(catalog.Data{Layouts: layouts})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func part1(recordType, lob, name string) catalog.LayoutData {
	return catalog.LayoutData{
		RecordType: recordType, LineOfBusiness: lob, Part: "1", PartPos: 256,
		Fields: []catalog.Field{{Name: name, Pos: 50, Len: 4}},
	}
}

// testLines is a small line-of-business directory in the shape of the GDV's
// Anlage 1: lines that use the records of another line, and a line without records
// of types 021X and 022X.
var testLines = []catalog.LineOfBusinessData{
	{Code: "080", Group: "080"},
	{Code: "081", Group: "080"},
	{Code: "180", Group: "190"},
	{Code: "232", Group: "170"},
	{Code: "600", Group: "050"},
	{Code: "200", NoLineRecords: true},
	{Code: "296"}, // listed, without layouts of its own: the fallback is for lines like this
}

func mustNewWithLines(t *testing.T, layouts ...catalog.LayoutData) *catalog.Catalog {
	t.Helper()
	c, err := catalog.New(catalog.Data{Layouts: layouts, LinesOfBusiness: testLines})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestChooseLinesOfBusinessFromTheCatalog(t *testing.T) {
	t.Parallel()
	c := mustNewWithLines(t,
		part1("0210", "050", "Motor"), part1("0210", "080", "Fire"), part1("0210", "170", "Engineering"),
		part1("0210", "190", "Transport"), part1("0210", "110", "Glass"), part1("0210", "081", "Own081"),
	)
	tests := []struct {
		name string
		lob  string
		want string
	}{
		{"line that is its own group", "080", "Fire"},
		{"line in the group of another line", "180", "Transport"},
		{"another group", "232", "Engineering"},
		{"moped in the motor group", "600", "Motor"},
		{"line without an entry uses its own layouts", "110", "Glass"},
		{"a layout of the exact line beats the group", "081", "Own081"},
		{"line without an entry and without layouts", "082", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := c.Choose(catalog.Header{}, record("0210", tt.lob, map[int]string{256: "1"}))
			if layoutNamed(got.Layout) != tt.want {
				t.Errorf("layout = %q, want %q", layoutNamed(got.Layout), tt.want)
			}
		})
	}
}

// A record of a line that gets the fallback layouts but carries a part number
// they do not have is Unknown, and still says that the fallback was the group it
// was looked up in: a caller that treats the fallback differently must not
// lose that on the way.
func TestChooseUnknownPartNumberInTheFallbackGroupKeepsTheFallbackOrigin(t *testing.T) {
	t.Parallel()
	c := mustNewWithLines(t, part1("0211", "000", "Fallback211"), part1("0210", "050", "Motor210"))
	for name, tt := range map[string]struct {
		recordType, lob string
		wantFallback    bool
	}{
		"a line with the fallback": {"0211", "296", true},
		"a line with its own part": {"0210", "050", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := c.Choose(catalog.Header{}, record(tt.recordType, tt.lob, map[int]string{256: "9"}))
			if got.Kind != catalog.Unknown || got.Layout != nil || (got.Origin == catalog.OriginFallback) != tt.wantFallback {
				t.Errorf("kind %v, layout %q, fallback %v; want Unknown, none, fallback %v", got.Kind, layoutNamed(got.Layout), (got.Origin == catalog.OriginFallback), tt.wantFallback)
			}
		})
	}
}

// The fallback layouts are for the lines the directory lists and describes no
// records of. A line the directory does not list at all (041 and 029 of real
// files, which only the directories of 2007 and 2009 know) never gets them:
// reading its fields with the general layout would be wrong without a sign. The
// outcome is Unknown with the fallback layouts as candidates, and the reader
// reports it as an unknown record.
func TestChooseNeverGivesTheFallbackToALineTheDirectoryDoesNotList(t *testing.T) {
	t.Parallel()
	layouts := []catalog.LayoutData{part1("0210", "050", "Motor210"), part1("0210", "000", "Fallback210"), part1("0211", "000", "Fallback211"), part1("0220", "000", "Fallback220"), part1("0221", "000", "Fallback221")}
	listed := mustNewWithLines(t, layouts...)
	noDirectory := mustNew(t, layouts...)
	for _, recordType := range []string{"0210", "0211", "0220", "0221"} {
		t.Run(recordType, func(t *testing.T) {
			t.Parallel()
			rec := record(recordType, "041", map[int]string{256: "1"})
			got := listed.Choose(catalog.Header{}, rec)
			if got.Kind != catalog.Unknown || got.Layout != nil || len(got.Candidates) != 1 || got.Origin != catalog.OriginFallback || !got.KnownType {
				t.Errorf("line 041 not in the directory: kind %v, layout %q, %d candidates, fallback %v; want Unknown, none, 1, true", got.Kind, layoutNamed(got.Layout), len(got.Candidates), (got.Origin == catalog.OriginFallback))
			}
			listedLine := listed.Choose(catalog.Header{}, record(recordType, "296", map[int]string{256: "1"}))
			if listedLine.Kind != catalog.Certain || listedLine.Origin != catalog.OriginFallback {
				t.Errorf("line 296 in the directory: kind %v, fallback %v; want Certain through the fallback", listedLine.Kind, (listedLine.Origin == catalog.OriginFallback))
			}
			// a catalog without a directory lists no line, so it cannot say that one is missing
			if g := noDirectory.Choose(catalog.Header{}, rec); g.Kind != catalog.Certain || g.Origin != catalog.OriginFallback {
				t.Errorf("no directory: kind %v, fallback %v; want Certain through the fallback", g.Kind, (g.Origin == catalog.OriginFallback))
			}
		})
	}
}

func TestChooseFallback(t *testing.T) {
	t.Parallel()
	c := mustNewWithLines(t,
		part1("0210", "050", "Motor210"),
		part1("0210", "080", "Fire210"),
		part1("0211", "000", "Fallback211"),
		part1("0220", "000", "Fallback220"),
		part1("0230", "000", "Fallback230"),
	)
	tests := []struct {
		name         string
		recordType   string
		lob          string
		want         string
		wantKind     catalog.ChoiceKind
		wantFallback bool
	}{
		{"line without any layout of its own", "0211", "296", "Fallback211", catalog.Certain, true},
		{"line with a layout of its own", "0210", "050", "Motor210", catalog.Certain, false},
		{"line with a layout in another record type", "0211", "050", "", catalog.Unknown, false},
		{"line whose group has a layout", "0211", "081", "", catalog.Unknown, false},
		{"line without records 021X and 022X", "0211", "200", "", catalog.Unknown, false},
		{"no fallback outside 0210, 0211, 0220 and 0221", "0230", "296", "", catalog.Unknown, false},
		{"fallback in 0220 as well", "0220", "296", "Fallback220", catalog.Certain, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := c.Choose(catalog.Header{}, record(tt.recordType, tt.lob, map[int]string{256: "1"}))
			if got.Kind != tt.wantKind || layoutNamed(got.Layout) != tt.want || (got.Origin == catalog.OriginFallback) != tt.wantFallback {
				t.Errorf("kind %v, layout %q, fallback %v; want kind %v, layout %q, fallback %v",
					got.Kind, layoutNamed(got.Layout), (got.Origin == catalog.OriginFallback), tt.wantKind, tt.want, tt.wantFallback)
			}
		})
	}
}

func TestChoiceAdmitsOnlyLayoutsOfTheRecordsGroup(t *testing.T) {
	t.Parallel()
	c := mustNewWithLines(t,
		part1("0210", "080", "Fire"), part1("0210", "190", "Transport"),
		part1("0211", "000", "Fallback211"), part1("0211", "050", "Motor211"),
		part1("0230", "", "Plain"), partOf("0230", "", "2", 256, "Plain2"),
	)
	layout := map[string]*catalog.Layout{}
	for l := range c.Layouts() {
		layout[layoutNamed(l)] = l
	}
	tests := []struct {
		name       string
		recordType string
		lob        string
		layout     *catalog.Layout
		want       bool
	}{
		{"layout of the line's group", "0210", "180", layout["Transport"], true},
		{"layout of another group", "0210", "180", layout["Fire"], false},
		{"layout of the line itself", "0210", "080", layout["Fire"], true},
		{"fallback for a line without layouts", "0211", "296", layout["Fallback211"], true},
		{"no fallback for a line with layouts", "0211", "050", layout["Fallback211"], false},
		{"layout of another record type", "0211", "296", layout["Fire"], false},
		{"record type without lines of business", "0230", "", layout["Plain2"], true},
		{"no layout", "0230", "", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := c.Choose(catalog.Header{}, record(tt.recordType, tt.lob, nil)).Admits(tt.layout); got != tt.want {
				t.Errorf("Admits = %v, want %v", got, tt.want)
			}
		})
	}
	tooLong := append(record("0230", "", nil), ' ')
	if c.Choose(catalog.Header{}, tooLong).Admits(layout["Plain"]) || (catalog.Choice{}).Admits(layout["Plain"]) {
		t.Error("a record without a group admits a layout")
	}
}

func TestChooseFallbackFlagWithoutChosenLayout(t *testing.T) {
	t.Parallel()
	c := mustNew(t, partOf("0221", catalog.Fallback, "1", 256, "First"), partOf("0221", catalog.Fallback, "2", 43, "Second"))
	for name, at := range map[string]map[int]string{
		"ambiguous":    {43: "2", 256: "1"},
		"empty number": nil,
	} {
		got := c.Choose(catalog.Header{}, record("0221", "296", at))
		if got.Layout != nil || len(got.Candidates) != 2 || got.Origin != catalog.OriginFallback {
			t.Errorf("%s: layout %q, %d candidates, fallback %v; want none, 2, true", name, layoutNamed(got.Layout), len(got.Candidates), (got.Origin == catalog.OriginFallback))
		}
	}
}

// accidentPart models one part of the accident record 0220.030 of release 2023
// (the GDV's HTML page of the record type): where its part number and the weak
// repetition sit, and which bytes carry data. The bytes between data ranges are
// blank fillers.
type accidentPart struct {
	number    string
	numberPos int
	weak      catalog.Discriminator
	data      [][2]int // first and last position of each data range
}

// accidentParts are the five parts of 0220.030. Parts 1, 2 and 4 carry their
// number at 49, part 3 at 43, part 9 at 60; each of these positions is data in
// some other part. Parts 1, 3 and 9 repeat the number at 250, part 4 at 249. Part 2
// has no repetition (its byte 250 is data) but a constant "X" at 256 that exists
// only to tell it from the other parts. All of them are weak: they only repeat
// what the number says, part 4 had its repetition at 250 in older releases, and a
// writer that leaves them blank still writes a valid part.
var accidentParts = []accidentPart{
	{"1", 49, catalog.Discriminator{Pos: 250, Values: []string{"1"}, Weak: true}, [][2]int{{43, 48}, {50, 246}, {251, 251}}},
	{"2", 49, catalog.Discriminator{Pos: 256, Values: []string{"X"}, Weak: true}, [][2]int{{43, 48}, {50, 252}}},
	{"3", 43, catalog.Discriminator{Pos: 250, Values: []string{"3"}, Weak: true}, [][2]int{{44, 249}, {251, 256}}},
	{"4", 49, catalog.Discriminator{Pos: 249, Values: []string{"4"}, Weak: true}, [][2]int{{43, 48}, {50, 196}}},
	{"9", 60, catalog.Discriminator{Pos: 250, Values: []string{"9"}, Weak: true}, [][2]int{{43, 59}, {61, 114}, {251, 256}}},
}

// accidentCatalogLayouts are the layouts of accidentParts; each has one field
// named after its part ("Part1" ...).
func accidentCatalogLayouts() []catalog.LayoutData {
	var layouts []catalog.LayoutData
	for _, p := range accidentParts {
		layouts = append(layouts, partOf("0220", "030", p.number, p.numberPos, "Part"+p.number, p.weak))
	}
	return layouts
}

func accidentCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	return mustNew(t, accidentCatalogLayouts()...)
}

func TestChooseWeakDiscriminators(t *testing.T) {
	t.Parallel()
	c := accidentCatalog(t)
	tests := []struct {
		name         string
		at           map[int]string
		wantKind     catalog.ChoiceKind
		want         string   // the chosen layout
		wantCands    []string // the candidates
		wantMismatch bool
	}{
		{"a different repetition rules out the other part", map[int]string{43: "3", 49: "1", 250: "3"}, catalog.Certain, "Part3", nil, false},
		{"the repetition of part 1 rules out part 3", map[int]string{43: "3", 49: "1", 250: "1"}, catalog.Certain, "Part1", nil, false},
		{"a blank repetition rules out nothing", map[int]string{43: "3", 49: "1"}, catalog.Ambiguous, "", []string{"Part1", "Part3"}, false},
		{"a repetition that holds does not beat a blank one", map[int]string{43: "3", 49: "4", 249: "4"}, catalog.Ambiguous, "", []string{"Part3", "Part4"}, false},
		{"every candidate contradicted", map[int]string{43: "3", 49: "1", 250: "7"}, catalog.Ambiguous, "", []string{"Part1", "Part3"}, false},
		{"the X rules out part 2", map[int]string{43: "3", 49: "2", 250: "3", 256: "7"}, catalog.Certain, "Part3", nil, false},
		{"only layout, repetition blank", map[int]string{43: "3"}, catalog.Certain, "Part3", nil, false},
		{"only layout, repetition holds", map[int]string{43: "3", 250: "3"}, catalog.Certain, "Part3", nil, false},
		{"only layout, repetition different", map[int]string{43: "3", 250: "9"}, catalog.Certain, "Part3", nil, true},
		{"only layout, X different", map[int]string{49: "2", 256: "7"}, catalog.Certain, "Part2", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := c.Choose(catalog.Header{}, record("0220", "030", tt.at))
			var cands []string
			for _, l := range got.Candidates {
				cands = append(cands, layoutNamed(l))
			}
			if got.Kind != tt.wantKind || layoutNamed(got.Layout) != tt.want || !slices.Equal(cands, tt.wantCands) || got.WeakMismatch != tt.wantMismatch {
				t.Errorf("kind %v, layout %q, candidates %v, mismatch %v; want %v, %q, %v, %v",
					got.Kind, layoutNamed(got.Layout), cands, got.WeakMismatch, tt.wantKind, tt.want, tt.wantCands, tt.wantMismatch)
			}
		})
	}
}

// TestChooseNeverPicksAWrongAccidentPart fills the data bytes of every accident
// part with random digits and leaves its weak discriminator blank in a third of
// the records: the choice may be ambiguous, but it never names a wrong part and
// never loses the right one.
func TestChooseNeverPicksAWrongAccidentPart(t *testing.T) {
	t.Parallel()
	c := accidentCatalog(t)
	rnd := rand.New(rand.NewPCG(1, 2))
	const perPart = 3000
	for _, p := range accidentParts {
		certain := 0
		for range perPart {
			at := map[int]string{p.numberPos: p.number}
			for _, r := range p.data {
				for pos := r[0]; pos <= r[1]; pos++ {
					at[pos] = strconv.Itoa(rnd.IntN(10))
				}
			}
			if rnd.IntN(3) > 0 {
				at[p.weak.Pos] = p.weak.Values[0]
			}
			got := c.Choose(catalog.Header{}, record("0220", "030", at))
			want := "Part" + p.number
			switch {
			case got.Kind == catalog.Certain && layoutNamed(got.Layout) == want:
				certain++
			case got.Kind == catalog.Certain:
				t.Fatalf("part %s read as %s; bytes 43, 49, 60, 249, 250, 256: %q %q %q %q %q %q",
					p.number, layoutNamed(got.Layout), at[43], at[49], at[60], at[249], at[250], at[256])
			case !hasLayoutNamed(got.Candidates, want):
				t.Fatalf("part %s: kind %v without it among the candidates", p.number, got.Kind)
			}
		}
		if certain == 0 {
			t.Errorf("part %s was never chosen", p.number)
		}
	}
}

func hasLayoutNamed(layouts []*catalog.Layout, name string) bool {
	return slices.ContainsFunc(layouts, func(l *catalog.Layout) bool { return layoutNamed(l) == name })
}

func partOf(recordType, lob, part string, partPos int, name string, disc ...catalog.Discriminator) catalog.LayoutData {
	return catalog.LayoutData{
		RecordType: recordType, LineOfBusiness: lob, Part: part, PartPos: partPos, Discriminators: disc,
		Fields: []catalog.Field{{Name: name, Pos: 100, Len: 4}},
	}
}

func TestChooseEmptyPartNumber(t *testing.T) {
	t.Parallel()
	layouts := []catalog.LayoutData{
		// a group with a single layout
		partOf("0400", "", "1", 256, "Single"),
		partOf("0410", "", "1", 256, "SingleHard", catalog.Discriminator{Pos: 60, Values: []string{"AB"}}),
		// groups known to deliver the number empty
		partOf("0220", "051", "2", 256, "Motor51Two"),
		partOf("0220", "051", "1", 256, "Motor51One"),
		partOf("0220", "052", "1", 256, "Motor52AB", catalog.Discriminator{Pos: 60, Values: []string{"AB"}}),
		partOf("0220", "052", "1", 256, "Motor52CD", catalog.Discriminator{Pos: 60, Values: []string{"CD"}}),
		partOf("0220", "053", "1", 256, "Motor53A", catalog.Discriminator{Pos: 60, Values: []string{"A"}}),
		partOf("0220", "053", "1", 256, "Motor53B", catalog.Discriminator{Pos: 61, Values: []string{"B"}}),
		partOf("0220", "053", "2", 256, "Motor53Two"),
		partOf("0220", "054", "1", 256, "Motor54One"),
		partOf("0220", "055", "1", 256, "Motor55One"),
		partOf("0220", "055", "2", 256, "Motor55Two"),
		partOf("0210", "130", "1", 256, "Home130One"),
		partOf("0210", "130", "2", 256, "Home130Two"),
		// a group that is neither
		partOf("0100", "", "1", 256, "Address1"),
		partOf("0100", "", "2", 256, "Address2"),
		partOf("0100", "", "4", 256, "Address4"),
		// a known group whose first part has two variants
		partOf("0230", "", "1", 256, "VariantAB", catalog.Discriminator{Pos: 60, Values: []string{"AB"}}),
		partOf("0230", "", "1", 256, "VariantCD", catalog.Discriminator{Pos: 60, Values: []string{"CD"}}),
		partOf("0211", catalog.Fallback, "1", 256, "FallbackOnly"),
	}
	c := mustNew(t, append(layouts, accidentCatalogLayouts()...)...)
	tests := []struct {
		name      string
		record    []byte
		wantKind  catalog.ChoiceKind
		want      string
		wantCands []string
	}{
		{"group with a single layout", record("0400", "", nil), catalog.Certain, "Single", nil},
		{"single layout, hard discriminator fails", record("0410", "", map[int]string{60: "XX"}), catalog.Unknown, "", nil},
		{"single layout, hard discriminator holds", record("0410", "", map[int]string{60: "AB"}), catalog.Certain, "SingleHard", nil},
		{"motor 051 reads the first part", record("0220", "051", nil), catalog.Certain, "Motor51One", nil},
		{"motor 054 reads the first part", record("0220", "054", nil), catalog.Certain, "Motor54One", nil},
		{"household contents 130 reads the first part", record("0210", "130", nil), catalog.Certain, "Home130One", nil},
		{"motor 055 is not known to deliver it empty", record("0220", "055", nil), catalog.Unknown, "", []string{"Motor55One", "Motor55Two"}},
		{"0100 has no first part to assume", record("0100", "", nil), catalog.Unknown, "", []string{"Address1", "Address2", "Address4"}},
		{"candidates are narrowed by hard discriminators", record("0230", "", map[int]string{60: "CD"}), catalog.Unknown, "", []string{"VariantCD"}},
		{"first part with variants, a hard discriminator picks one", record("0220", "052", map[int]string{60: "CD"}), catalog.Certain, "Motor52CD", nil},
		{"first part with two variants that both fit", record("0220", "053", map[int]string{60: "A", 61: "B"}), catalog.Unknown, "", []string{"Motor53A", "Motor53B", "Motor53Two"}},
		{"first part with variants, none holds", record("0220", "052", map[int]string{60: "XX"}), catalog.Unknown, "", nil},
		{"fallback group with a single layout", record("0211", "296", nil), catalog.Certain, "FallbackOnly", nil},
		{"number filled but unknown is not empty", record("0100", "", map[int]string{256: "9"}), catalog.Unknown, "", nil},
		{"accident parts: all positions empty", record("0220", "030", nil), catalog.Unknown, "", []string{"Part1", "Part2", "Part3", "Part4", "Part9"}},
		{"accident parts: one position filled is not empty", record("0220", "030", map[int]string{60: "7"}), catalog.Unknown, "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := c.Choose(catalog.Header{}, tt.record)
			var cands []string
			for _, l := range got.Candidates {
				cands = append(cands, layoutNamed(l))
			}
			wantNoNumber := tt.want != "" // every layout chosen here is assumed without a number
			if got.Kind != tt.wantKind || layoutNamed(got.Layout) != tt.want || !slices.Equal(cands, tt.wantCands) || got.NoNumber != wantNoNumber {
				t.Errorf("kind %v, layout %q, candidates %v, no number %v; want %v, %q, %v, %v",
					got.Kind, layoutNamed(got.Layout), cands, got.NoNumber, tt.wantKind, tt.want, tt.wantCands, wantNoNumber)
			}
		})
	}
}

func TestChooseLayoutsWithoutPartNumber(t *testing.T) {
	t.Parallel()
	// 0410 has one part and no number; the parts of health 0220.020 carry no
	// number either and are told apart by a sequence number at 48.
	c := mustNew(t,
		partOf("0410", "", "1", 0, "Collection"),
		partOf("0220", "020", "1", 0, "Person", catalog.Discriminator{Pos: 48, Values: []string{"1"}}),
		partOf("0220", "020", "2", 0, "Tariff", catalog.Discriminator{Pos: 48, Values: []string{"2"}}),
	)
	tests := []struct {
		name     string
		record   []byte
		wantKind catalog.ChoiceKind
		want     string
	}{
		{"data at byte 256 is no part number", record("0410", "", map[int]string{250: "1234567"}), catalog.Certain, "Collection"},
		{"blank record", record("0410", "", nil), catalog.Certain, "Collection"},
		{"a discriminator picks the part", record("0220", "020", map[int]string{48: "2", 256: "1"}), catalog.Certain, "Tariff"},
		{"no discriminator holds", record("0220", "020", map[int]string{48: "7"}), catalog.Unknown, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := c.Choose(catalog.Header{}, tt.record)
			if got.Kind != tt.wantKind || layoutNamed(got.Layout) != tt.want || got.NoNumber || len(got.Candidates) != 0 {
				t.Errorf("kind %v, layout %q, no number %v, %d candidates; want %v, %q, false, 0",
					got.Kind, layoutNamed(got.Layout), got.NoNumber, len(got.Candidates), tt.wantKind, tt.want)
			}
		})
	}
}

func TestChooseShortRecords(t *testing.T) {
	t.Parallel()
	c := mustNew(t,
		partOf("0400", "", "1", 256, "Single"),
		partOf("0230", "", "1", 256, "NeedsAB", catalog.Discriminator{Pos: 60, Values: []string{"AB"}}),
		part1("0210", "050", "Motor"),
	)
	tests := []struct {
		name     string
		record   string
		wantKind catalog.ChoiceKind
		want     string
	}{
		{"record type only, the rest is blank", "0400", catalog.Certain, "Single"},
		{"24 bytes", "0400" + strings.Repeat(" ", 20), catalog.Certain, "Single"},
		{"line of business cut off", "0210      05", catalog.Unknown, ""},
		{"line of business complete, number missing", "0210      050", catalog.Certain, "Motor"},
		{"discriminator beyond the end does not hold", "0230", catalog.Unknown, ""},
		{"three bytes", "040", catalog.Unknown, ""},
		{"empty", "", catalog.Unknown, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := c.Choose(catalog.Header{}, []byte(tt.record))
			if got.Kind != tt.wantKind || layoutNamed(got.Layout) != tt.want || got.NoNumber != (tt.want != "") {
				t.Errorf("kind %v, layout %q, no number %v; want %v, %q", got.Kind, layoutNamed(got.Layout), got.NoNumber, tt.wantKind, tt.want)
			}
		})
	}
}

func TestChooseZeroCatalog(t *testing.T) {
	t.Parallel()
	var c catalog.Catalog
	if got := c.Choose(catalog.Header{}, record("0400", "", nil)); got.Kind != catalog.Unknown || got.Layout != nil {
		t.Errorf("choice = %+v, want none", got)
	}
}

func TestChoiceKindString(t *testing.T) {
	t.Parallel()
	for kind, want := range map[catalog.ChoiceKind]string{
		catalog.Unknown:        "Unknown",
		catalog.Certain:        "Certain",
		catalog.Ambiguous:      "Ambiguous",
		catalog.Ambiguous + 1:  "ChoiceKind(3)",
		catalog.ChoiceKind(17): "ChoiceKind(17)",
	} {
		if got := kind.String(); got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	}
}

func TestChooseSaysWhetherTheCatalogKnowsTheRecordType(t *testing.T) {
	t.Parallel()
	c := chooseCatalog(t)
	tests := []struct {
		name   string
		record []byte
		want   bool
	}{
		{"known type, certain", record("0200", "050", map[int]string{256: "1"}), true},
		{"known type, unknown part", record("0200", "050", map[int]string{256: "9"}), true},
		{"known type, empty number", record("0200", "050", nil), true},
		{"unknown type", record("0999", "050", map[int]string{256: "1"}), false},
		{"known type, short record", []byte("0200"), true},
		{"fewer than four bytes", []byte("02"), false},
		{"known type, too long", append(record("0200", "050", map[int]string{256: "1"}), 'x'), false},
	}
	for _, tc := range tests {
		if got := c.Choose(catalog.Header{}, tc.record).KnownType; got != tc.want {
			t.Errorf("%s: KnownType = %v, want %v", tc.name, got, tc.want)
		}
	}
	if (&catalog.Catalog{}).Choose(catalog.Header{}, record("0200", "050", nil)).KnownType {
		t.Error("the zero catalog knows a record type")
	}
}

// Wagnisart 13 of a life part allows "1" or "3" at position 60: one layout, not
// two. The values are alternatives of one condition; every other byte pattern
// fails it, also one that only starts like a value.
func TestChooseDiscriminatorWithSeveralValues(t *testing.T) {
	t.Parallel()
	c := mustNew(t,
		partOf("0220", "010", "1", 256, "OneOrThree", catalog.Discriminator{Pos: 60, Values: []string{"1", "3"}}),
		partOf("0220", "010", "1", 256, "Two", catalog.Discriminator{Pos: 60, Values: []string{"2"}}),
		partOf("0230", "", "1", 256, "Pairs", catalog.Discriminator{Pos: 60, Values: []string{"AB", "CD"}}),
	)
	tests := []struct {
		name   string
		record []byte
		want   catalog.ChoiceKind
		layout string
	}{
		{"first value", record("0220", "010", map[int]string{60: "1", 256: "1"}), catalog.Certain, "OneOrThree"},
		{"second value", record("0220", "010", map[int]string{60: "3", 256: "1"}), catalog.Certain, "OneOrThree"},
		{"value of the other layout", record("0220", "010", map[int]string{60: "2", 256: "1"}), catalog.Certain, "Two"},
		{"value of neither", record("0220", "010", map[int]string{60: "4", 256: "1"}), catalog.Unknown, ""},
		{"blank is no value", record("0220", "010", map[int]string{256: "1"}), catalog.Unknown, ""},
		{"second pair", record("0230", "", map[int]string{60: "CD", 256: "1"}), catalog.Certain, "Pairs"},
		{"halves of two values", record("0230", "", map[int]string{60: "AD", 256: "1"}), catalog.Unknown, ""},
		{"value only starts the bytes", record("0230", "", map[int]string{60: "A", 256: "1"}), catalog.Unknown, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := c.Choose(catalog.Header{}, tt.record)
			if got.Kind != tt.want || (tt.layout != "" && layoutNamed(got.Layout) != tt.layout) {
				t.Errorf("Choose = %v %q, want %v %q", got.Kind, layoutNamed(got.Layout), tt.want, tt.layout)
			}
		})
	}
}

// Layouts that share a value are no longer told apart by it: the choice stays
// ambiguous rather than picking one.
func TestChooseSeveralValuesThatOverlapAreAmbiguous(t *testing.T) {
	t.Parallel()
	c := mustNew(t,
		partOf("0220", "010", "1", 256, "OneOrTwo", catalog.Discriminator{Pos: 60, Values: []string{"1", "2"}}),
		partOf("0220", "010", "1", 256, "TwoOrThree", catalog.Discriminator{Pos: 60, Values: []string{"2", "3"}}),
	)
	for value, want := range map[string]catalog.ChoiceKind{"1": catalog.Certain, "2": catalog.Ambiguous, "3": catalog.Certain} {
		if got := c.Choose(catalog.Header{}, record("0220", "010", map[int]string{60: value, 256: "1"})).Kind; got != want {
			t.Errorf("value %q: kind = %v, want %v", value, got, want)
		}
	}
}

// A subline the directory lists without layouts of its own (041 under 040, 029
// under 020; Anmerkung 1 of Anlage 1) is offered the layouts of its main line as
// candidates and never gets one: nothing in the description says the records are
// laid out alike, and the choice says where the candidates come from.
func TestChooseOffersTheMainLineAsCandidatesForASubline(t *testing.T) {
	t.Parallel()
	two := catalog.LayoutData{RecordType: "0210", LineOfBusiness: "040", Part: "2", PartPos: 256, Fields: []catalog.Field{{Name: "Main2", Pos: 50, Len: 4}}}
	layouts := []catalog.LayoutData{part1("0210", "040", "Main1"), two, part1("0210", "000", "Fallback210"), part1("0210", "042", "Own042")}
	lines := []catalog.LineOfBusinessData{
		{Code: "040"}, {Code: "041", NoLineRecords: true, MainLine: "040"}, {Code: "042", MainLine: "040"}, {Code: "043", NoLineRecords: true},
	}
	c, err := catalog.New(catalog.Data{Layouts: layouts, LinesOfBusiness: lines})
	if err != nil {
		t.Fatal(err)
	}
	names := func(ls []*catalog.Layout) []string {
		var out []string
		for _, l := range ls {
			out = append(out, layoutNamed(l))
		}
		return out
	}
	tests := []struct {
		name     string
		lob      string
		bytesAt  map[int]string
		wantKind catalog.ChoiceKind
		want     string // the layout, or the candidates joined
		origin   catalog.Origin
	}{
		{"subline: the layout of the part the record has", "041", map[int]string{256: "1"}, catalog.Unknown, "Main1", catalog.OriginMainLine},
		{"subline: the other part", "041", map[int]string{256: "2"}, catalog.Unknown, "Main2", catalog.OriginMainLine},
		{"subline: a part the main line lacks", "041", map[int]string{256: "9"}, catalog.Unknown, "", catalog.OriginMainLine},
		{"main line itself", "040", map[int]string{256: "1"}, catalog.Certain, "Main1", catalog.OriginOwn},
		{"subline with a layout of its own", "042", map[int]string{256: "1"}, catalog.Certain, "Own042", catalog.OriginOwn},
		{"listed without records and no main line", "043", map[int]string{256: "1"}, catalog.Unknown, "", catalog.OriginNone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := c.Choose(catalog.Header{}, record("0210", tt.lob, tt.bytesAt))
			if got.Kind != tt.wantKind || got.Origin != tt.origin || !got.KnownType {
				t.Fatalf("kind %v, origin %v, known %v; want %v, %v, true", got.Kind, got.Origin, got.KnownType, tt.wantKind, tt.origin)
			}
			have := strings.Join(names(got.Candidates), ",")
			if got.Kind == catalog.Certain {
				have = layoutNamed(got.Layout)
			} else if got.Layout != nil {
				t.Errorf("layout %q chosen, want none", layoutNamed(got.Layout))
			}
			if have != tt.want {
				t.Errorf("layout or candidates %q, want %q", have, tt.want)
			}
			if tt.origin == catalog.OriginMainLine {
				for _, l := range got.Candidates {
					if l.LineOfBusiness() != "040" || !got.Admits(l) {
						t.Errorf("candidate %q of line %q, admitted %v; want a layout of %q the choice admits", layoutNamed(l), l.LineOfBusiness(), got.Admits(l), "040")
					}
				}
			}
		})
	}
}

func TestNewRefusesAMainLineThatIsNoPlainOtherLine(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		lines []catalog.LineOfBusinessData
	}{
		{"itself", []catalog.LineOfBusinessData{{Code: "041", MainLine: "041"}}},
		{"two bytes", []catalog.LineOfBusinessData{{Code: "041", MainLine: "04"}}},
		{"the fallback", []catalog.LineOfBusinessData{{Code: "041", MainLine: catalog.Fallback}, {Code: catalog.Fallback}}},
		{"not in the directory", []catalog.LineOfBusinessData{{Code: "041", MainLine: "040"}}},
		{"member of a group at the same time", []catalog.LineOfBusinessData{{Code: "040"}, {Code: "050"}, {Code: "041", Group: "050", MainLine: "040"}}},
		{"a chain", []catalog.LineOfBusinessData{{Code: "040"}, {Code: "041", MainLine: "040"}, {Code: "042", MainLine: "041"}}},
		{"a main line that is a member of a group", []catalog.LineOfBusinessData{{Code: "050"}, {Code: "040", Group: "050"}, {Code: "041", MainLine: "040"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := catalog.New(catalog.Data{LinesOfBusiness: tt.lines}); err == nil {
				t.Error("New accepted it")
			}
		})
	}
	if _, err := catalog.New(catalog.Data{LinesOfBusiness: []catalog.LineOfBusinessData{{Code: "040"}, {Code: "041", MainLine: "040"}, {Code: "042", MainLine: "040"}}}); err != nil {
		t.Errorf("New refused two sublines of one main line: %v", err)
	}
}

func TestChoiceOriginSaysWhereTheLayoutsCameFrom(t *testing.T) {
	t.Parallel()
	c := mustNewWithLines(t, part1("0210", "190", "Transport"), part1("0210", "000", "Fallback210"), part1("0230", "", "NoLines"))
	for _, tt := range []struct {
		recordType, line string
		want             catalog.Origin
	}{
		{"0210", "190", catalog.OriginOwn},
		{"0210", "180", catalog.OriginGroup},
		{"0210", "296", catalog.OriginFallback},
		{"0210", "200", catalog.OriginNone},
		{"0230", "190", catalog.OriginOwn},
		{"0777", "190", catalog.OriginNone},
	} {
		if got := c.Choose(catalog.Header{}, record(tt.recordType, tt.line, map[int]string{256: "1"})).Origin; got != tt.want {
			t.Errorf("%s of line %s: origin %v, want %v", tt.recordType, tt.line, got, tt.want)
		}
	}
	if s := catalog.OriginMainLine.String(); s != "MainLine" {
		t.Errorf("String = %q", s)
	}
	if s := catalog.Origin(99).String(); s != "Origin(99)" {
		t.Errorf("String of an unknown origin = %q", s)
	}
	if catalog.Origin(0) != catalog.OriginNone {
		t.Error("the zero Origin is not OriginNone")
	}
}

// Without a header the version of a record is not known: a subline whose main line has the same part in two versions
// is offered both, newest first, and the guess is said.
func TestChooseOffersTheCandidatesOfEveryVersionOfTheMainLineWithoutAHeader(t *testing.T) {
	t.Parallel()
	v := func(version, name string) catalog.LayoutData {
		l := part1("0210", "040", name)
		l.Version = version
		return l
	}
	lines := []catalog.LineOfBusinessData{{Code: "040"}, {Code: "041", NoLineRecords: true, MainLine: "040"}}
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{v("1.0", "Old"), v("1.1", "New")}, LinesOfBusiness: lines})
	if err != nil {
		t.Fatal(err)
	}
	got := c.Choose(catalog.Header{}, record("0210", "041", map[int]string{256: "1"}))
	var names []string
	for _, l := range got.Candidates {
		names = append(names, layoutNamed(l))
	}
	if got.Kind != catalog.Unknown || got.Origin != catalog.OriginMainLine || !slices.Equal(names, []string{"New", "Old"}) || !got.VersionGuessed || got.Version != "1.1" {
		t.Errorf("kind %v, origin %v, candidates %v, guessed %v, version %q; want Unknown, MainLine, [New Old], true, 1.1", got.Kind, got.Origin, names, got.VersionGuessed, got.Version)
	}
	// only one version has the part: nothing to guess
	one, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{v("1.0", "Old"), {RecordType: "0210", LineOfBusiness: "040", Part: "2", PartPos: 256, Version: "1.1", Fields: []catalog.Field{{Name: "New2", Pos: 50, Len: 4}}}}, LinesOfBusiness: lines})
	if err != nil {
		t.Fatal(err)
	}
	if got := one.Choose(catalog.Header{}, record("0210", "041", map[int]string{256: "1"})); len(got.Candidates) != 1 || got.VersionGuessed || got.Version != "1.0" {
		t.Errorf("one version fits: %d candidates, guessed %v, version %q; want 1, false, 1.0", len(got.Candidates), got.VersionGuessed, got.Version)
	}
}

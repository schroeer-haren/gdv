// SPDX-License-Identifier: MIT

package gdvgen

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
)

const (
	page    = "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0900.htm"
	oldPage = "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0900.htm"
)

// layout900 is a layout of the invented record type 0900 part 1 in a version, with the subtype as a hard discriminator.
func layout900(version, subtype string) catalog.LayoutData {
	l := catalog.LayoutData{
		RecordType: "0900", Part: "1", PartPos: 256, Version: version, Source: page,
		Discriminators: []catalog.Discriminator{{Pos: 256, Values: []string{"X"}, Weak: true}},
		Fields: []catalog.Field{
			{Name: "Währung \"Ü\"", Pos: 10, Len: 3, Table: "anlage-3"},
			{Name: "Beitrag", Pos: 13, Len: 12, Kind: catalog.Numeric, Decimals: 2},
			{Name: "Datum", Pos: 25, Len: 8, Kind: catalog.Date},
			{Name: "Schuld", Pos: 33, Len: 9, Kind: catalog.Numeric, AlwaysNegative: true},
			{Name: "Art", Pos: 42, Len: 1},
			{Name: "Anteil", Pos: 43, Len: 14, Kind: catalog.Numeric, DecimalsUnstated: true},
			{Name: "Leerstellen", Pos: 57, Len: 199, Filler: true},
		},
	}
	if subtype != "" {
		l.Discriminators = append(l.Discriminators, catalog.Discriminator{Pos: 42, Values: []string{subtype}})
	}
	return l
}

func inventedData() catalog.Data {
	return catalog.Data{
		Layouts: []catalog.LayoutData{
			layout900("1.2", ""),
			{RecordType: "0210", LineOfBusiness: catalog.Fallback, Part: "2", PartPos: catalog.NoPartNumber, Source: page},
			{RecordType: "0900", LineOfBusiness: "013", Part: "1", PartPos: 256, Source: page},
		},
		Tables:   []catalog.TableData{{Name: "anlage-3", Entries: []catalog.Entry{{Key: "EUR", Text: "Euro"}}}, {Name: "0900/1/2"}},
		Releases: []catalog.ReleaseData{{Date: "2023-12-01", Versions: []catalog.VersionData{{RecordType: "0900", Version: "1.2"}}}},
		Sources:  []catalog.Source{{Name: "x", Date: "2023-12-01", SHA256: strings.Repeat("ab", 32), URL: "https://www.gdv-online.de/vuvm/bestand/rel2023/samenue.html"}},
	}
}

// originsOf says that every layout was described by the release of 2023 (and of the years given besides).
func originsOf(d catalog.Data, more ...string) gdvdesc.Provenance {
	var p gdvdesc.Provenance
	for i := range d.Layouts {
		l := &d.Layouts[i]
		id := gdvdesc.PartIdentity(*l)
		p.Origins = append(p.Origins, gdvdesc.Origin{Layout: id, Release: "2023", Source: l.Source})
		for _, y := range more {
			p.Origins = append(p.Origins, gdvdesc.Origin{Layout: id, Release: y, Source: strings.Replace(l.Source, "rel2023", "rel"+y, 1)})
		}
	}
	return p
}

func render(t *testing.T, d catalog.Data, p gdvdesc.Provenance, appendices ...AppendixOrigin) map[string]string {
	t.Helper()
	files, err := Render(d, Options{Date: "2026-12-13", Provenance: p, Appendices: appendices})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for name, src := range files {
		out[name] = string(src)
	}
	return out
}

func TestRenderWritesOneFileForEveryRecordTypeAndTheRest(t *testing.T) {
	t.Parallel()
	d := inventedData()
	got := render(t, d, originsOf(d))
	names := make([]string, 0, len(got))
	for name := range got {
		names = append(names, name)
	}
	slices.Sort(names)
	if want := []string{"data_0210.go", "data_0900.go", "data_index.go", "data_tables.go"}; !slices.Equal(names, want) {
		t.Errorf("files = %v, want %v", names, want)
	}
	for name, src := range got {
		if !strings.HasPrefix(src, "// SPDX-License-Identifier: MIT\n\n"+mark+"2026-12-13 ") || !strings.Contains(src, "maintained by hand since") {
			t.Errorf("%s does not start with the header: %.200s", name, src)
		}
		if strings.Contains(src, "DO NOT EDIT") {
			t.Errorf("%s says DO NOT EDIT; the code is maintained by hand", name)
		}
	}
}

// Everything a reviewer needs is in the code: what the layout is, where its page is, what each field holds.
func TestRenderCommentsLayoutsAndFieldsInEnglish(t *testing.T) {
	t.Parallel()
	d := inventedData()
	files := render(t, d, originsOf(d, "2018"))
	src := files["data_0900.go"]
	for _, want := range []string{
		"// Record type 0900, part 1, version 1.2. Described in the releases 2018, 2023.",
		"// Source (the newest of them): " + page,
		"// Record type 0900, part 1, line of business 013.",
		`{Name: "Währung \"Ü\"", Pos: 10, Len: 3, Table: "anlage-3"}`,
		"// 10-12 text, values in table anlage-3",
		"// 13-24 number, 2 decimals",
		"// 25-32 date DDMMYYYY, unknown parts as 00",
		"// 33-41 number, no decimals, always negative",
		`{Name: "Anteil", Pos: 43, Len: 14, Kind: Numeric, DecimalsUnstated: true}`,
		"// 43-56 number, decimal places not stated",
		"// 57-255 filler, blank",
		"Discriminators: []Discriminator{",
		"{Pos: 256, Values: []string{\"X\"}, Weak: true}",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("data_0900.go lacks %q:\n%s", want, src)
		}
	}
	if src := files["data_0210.go"]; !strings.Contains(src, "LineOfBusiness: Fallback") || !strings.Contains(src, "PartPos: NoPartNumber") ||
		!strings.Contains(src, "fallback layout of the lines of business") {
		t.Errorf("the fallback layout is not written as one:\n%s", src)
	}
}

// The releases and the link of a layout are those that described it, not those that carry its version number: a layout
// that only the release of 2018 has, in a version that 2023 also has, links the page of 2018.
func TestRenderTakesReleasesAndLinkFromTheOrigins(t *testing.T) {
	t.Parallel()
	d := inventedData()
	d.Layouts[0].Source = page // wrong on purpose: the origin of the newest release that described it says rel2018
	prov := originsOf(d)
	prov.Origins = slices.DeleteFunc(prov.Origins, func(o gdvdesc.Origin) bool { return o.Layout == gdvdesc.PartIdentity(d.Layouts[0]) })
	prov.Origins = append(prov.Origins, gdvdesc.Origin{Layout: gdvdesc.PartIdentity(d.Layouts[0]), Release: "2018", Source: oldPage})
	src := render(t, d, prov)["data_0900.go"]
	if !strings.Contains(src, "Described in the releases 2018.") || !strings.Contains(src, `Source: "`+oldPage+`"`) || strings.Contains(src, "Described in the releases 2018, 2023") {
		t.Errorf("the layout is not at the release that described it:\n%.900s", src)
	}
}

// A note belongs to the layout it was made for: of two versions and two subtypes of one part, each correction
// is written at its own layout, once (look-alike layouts: same part, same fields, only the version or subtype differs).
func TestRenderPlacesANoteAtItsLayoutOnly(t *testing.T) {
	t.Parallel()
	d := inventedData()
	d.Layouts = []catalog.LayoutData{layout900("1.1", "1"), layout900("1.1", "3"), layout900("1.2", "1"), layout900("1.2", "3")}
	prov := originsOf(d)
	for i, l := range d.Layouts {
		prov.Notes = append(prov.Notes,
			gdvdesc.Note{Layout: gdvdesc.PartIdentity(l), Pos: 13, Field: "Beitrag", Decimals: 2, HasDecimals: true, Release: "2023", ID: "S8", Text: fmt.Sprintf("decimals of layout %d", i)},
			gdvdesc.Note{Layout: gdvdesc.PartIdentity(l), Pos: 0, Release: "2023", ID: "T4", Text: fmt.Sprintf("version of layout %d", i)})
	}
	src := render(t, d, prov)["data_0900.go"]
	sections := strings.Split(src, "// Record type 0900")[1:]
	if len(sections) != 4 {
		t.Fatalf("%d layouts written, want 4", len(sections))
	}
	for i, section := range sections {
		for j := range 4 {
			for _, what := range []string{"decimals of layout ", "version of layout "} {
				has := strings.Contains(section, fmt.Sprintf("%s%d.", what, j))
				if has != (i == j) {
					t.Errorf("layout %d has %s%d: %v", i, what, j, has)
				}
			}
		}
		field, note := strings.Index(section, `Name: "Beitrag"`), strings.Index(section, "Supplement S8 at position 13")
		if note < 0 || note > field {
			t.Errorf("layout %d: the note of S8 is not above the field Beitrag", i)
		}
	}
}

// A note is written once per layout with all releases it applies to; a note that does not fit stops the transfer.
func TestRenderRefusesANoteThatFitsNoLayoutOrField(t *testing.T) {
	t.Parallel()
	d := inventedData()
	id := gdvdesc.PartIdentity(d.Layouts[0])
	two := originsOf(d)
	two.Notes = []gdvdesc.Note{
		{Layout: id, Pos: 13, Field: "Beitrag", Release: "2023", ID: "S8", Text: "same"},
		{Layout: id, Pos: 13, Field: "Beitrag", Release: "2018", ID: "S8", Text: "same"},
	}
	if src := render(t, d, two)["data_0900.go"]; strings.Count(src, "Supplement S8") != 1 || !strings.Contains(src, "(release 2018, 2023)") || !strings.Contains(src, "docs/edge-cases.md") {
		t.Errorf("the note is not once, with both releases and its evidence:\n%s", src)
	}
	tests := map[string]gdvdesc.Note{
		"another layout":    {Layout: "0900 other", Pos: 13, Field: "Beitrag", Release: "2023", ID: "S8", Text: "x"},
		"no field there":    {Layout: id, Pos: 14, Field: "Beitrag", Release: "2023", ID: "S8", Text: "x"},
		"another name":      {Layout: id, Pos: 13, Field: "Datum", Release: "2023", ID: "S8", Text: "x"},
		"other decimals":    {Layout: id, Pos: 13, Field: "Beitrag", Decimals: 3, HasDecimals: true, Release: "2023", ID: "S8", Text: "x"},
		"a filler for text": {Layout: id, Pos: 43, Field: "Beitrag", Release: "2023", ID: "S8", Text: "x"},
	}
	// a note of an older release may name the field as that release did: the layout has the newer name
	older := originsOf(d, "2013")
	older.Notes = []gdvdesc.Note{{Layout: id, Pos: 13, Field: "Satznummer", Release: "2013", ID: "S3", Text: "x"}}
	if _, err := Render(d, Options{Date: "2026-12-13", Provenance: older}); err != nil {
		t.Errorf("a note of an older release with the name of that release was refused: %v", err)
	}
	for name, n := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := originsOf(d)
			p.Notes = []gdvdesc.Note{n}
			if _, err := Render(d, Options{Date: "2026-12-13", Provenance: p}); err == nil {
				t.Error("Render placed a note that does not fit")
			}
		})
	}
	if _, err := Render(d, Options{Date: "2026-12-13"}); err == nil {
		t.Error("Render of layouts without origin succeeded")
	}
}

func TestRenderIsDeterministicAndNeedsADate(t *testing.T) {
	t.Parallel()
	d := inventedData()
	a, b := render(t, d, originsOf(d)), render(t, d, originsOf(d))
	for name := range a {
		if a[name] != b[name] {
			t.Errorf("%s differs between two runs", name)
		}
	}
	if _, err := Render(d, Options{Provenance: originsOf(d)}); err == nil {
		t.Error("Render without a date succeeded")
	}
}

// The code is maintained by hand once written: a second transfer into the same directory would erase the work.
func TestWriteNeverOverwrites(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	d := inventedData()
	o := Options{Date: "2026-12-13", Provenance: originsOf(d)}
	if err := Write(dir, d, o); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "data_0900.go")
	if err := os.WriteFile(path, []byte("edited by hand"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, d, o); err == nil {
		t.Fatal("Write overwrote existing files")
	}
	if got, _ := os.ReadFile(path); string(got) != "edited by hand" {
		t.Errorf("the file was changed: %q", got)
	}
}

// A table links the page of its appendix in the newest release that has one: Anlage 29 exists in 2007 only.
func TestTablesLinkAnAppendixPageThatExists(t *testing.T) {
	t.Parallel()
	d := inventedData()
	d.Tables = append(d.Tables, catalog.TableData{Name: "anlage-29"}, catalog.TableData{Name: "anlage-77"}, catalog.TableData{Name: "abrechnung-anlage-5"})
	src := render(t, d, originsOf(d),
		AppendixOrigin{Number: 3, Year: "2018"}, AppendixOrigin{Number: 3, Year: "2023"}, AppendixOrigin{Number: 29, Year: "2007"},
		AppendixOrigin{Number: 5, Year: "2005", Statement: true}, AppendixOrigin{Number: 5, Year: "2023"})["data_tables.go"]
	for _, want := range []string{
		"// Appendix 3. Source (newest release that has the page): https://www.gdv-online.de/vuvm/bestand/rel2023/anl3.htm",
		"// Appendix 29. Source (newest release that has the page): https://www.gdv-online.de/vuvm/bestand/rel2007/anl29.htm",
		"// Appendix 77 (no release page is known).",
		"// Appendix 5 of the broker statements. Source: https://www.gdv-online.de/vuvm/vmabrech/rel2005/anl5.htm",
		`{Key: "EUR", Text: "Euro"}`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("data_tables.go lacks %q", want)
		}
	}
}

// The lines of business and the header slots come from supplements S5 and S6: the index says so where they are.
func TestIndexNamesTheSupplementsOfLinesAndSlots(t *testing.T) {
	t.Parallel()
	d := inventedData()
	src := render(t, d, originsOf(d))["data_index.go"]
	for _, want := range []string{"Supplement S5", "Supplement S6", "anl1.htm", "ds0001.htm", "docs/edge-cases.md"} {
		if !strings.Contains(src, want) {
			t.Errorf("data_index.go lacks %q", want)
		}
	}
}

// A subline's main line is part of the directory the code states.
func TestIndexWritesTheMainLineOfASubline(t *testing.T) {
	t.Parallel()
	d := inventedData()
	d.LinesOfBusiness = []catalog.LineOfBusinessData{{Code: "040"}, {Code: "041", NoLineRecords: true, MainLine: "040"}}
	src := render(t, d, originsOf(d))["data_index.go"]
	if want := `{Code: "041", Group: "", NoLineRecords: true, MainLine: "040"}`; !strings.Contains(src, want) {
		t.Errorf("data_index.go lacks %s", want)
	}
	if strings.Contains(src, `{Code: "040", Group: "", MainLine`) {
		t.Error("data_index.go gives the main line itself a main line")
	}
}

// The hook refuses files of 1 MB: a record type that does not fit is written one file per line of business, and the
// index lists the functions of all of them.
func TestRenderSplitsABigRecordTypeByLineOfBusiness(t *testing.T) {
	old := maxFileSize
	maxFileSize = 200
	t.Cleanup(func() { maxFileSize = old })
	d := inventedData()
	files := render(t, d, originsOf(d))
	for _, name := range []string{"data_0900_013.go", "data_0900_none.go"} {
		if _, ok := files[name]; !ok {
			t.Errorf("no file %s", name)
		}
	}
	if _, whole := files["data_0900.go"]; whole {
		t.Error("the record type is also written whole")
	}
	for _, want := range []string{"layouts0900_013,", "layouts0900_none,", "layouts0210,"} {
		if !strings.Contains(files["data_index.go"], want) {
			t.Errorf("the index does not list %s", want)
		}
	}
}

// A line of business that is still too big is halved, so that no file passes the limit however the data grows.
func TestRenderHalvesWhatByLineOfBusinessStillDoesNotFit(t *testing.T) {
	old := maxFileSize
	maxFileSize = 900
	t.Cleanup(func() { maxFileSize = old })
	d := catalog.Data{}
	for part := range 6 {
		d.Layouts = append(d.Layouts, catalog.LayoutData{
			RecordType: "0900", LineOfBusiness: "013", Part: string(rune('1' + part)), PartPos: 256,
			Fields: []catalog.Field{{Name: "A", Pos: 10, Len: 3}},
		})
	}
	files := render(t, d, originsOf(d))
	n := 0
	for name, src := range files {
		if strings.HasPrefix(name, "data_0900_") {
			n++
			if len(src) > 2*maxFileSize {
				t.Errorf("%s has %d bytes", name, len(src))
			}
		}
	}
	if n < 3 {
		t.Errorf("%d halves of the record type, want at least 3", n)
	}
}

func TestWriteIntoAMissingDirectoryFails(t *testing.T) {
	t.Parallel()
	d := inventedData()
	if err := Write(filepath.Join(t.TempDir(), "missing"), d, Options{Date: "2026-12-13", Provenance: originsOf(d)}); err == nil {
		t.Error("Write into a directory that does not exist succeeded")
	}
}

// A table whose name is no appendix number has no page to link, and says so.
func TestTablesWithoutAnAppendixNumberLinkNoPage(t *testing.T) {
	t.Parallel()
	d := inventedData()
	d.Tables = append(d.Tables, catalog.TableData{Name: "anlage-x"}, catalog.TableData{Name: "abrechnung-foo"})
	src := render(t, d, originsOf(d))["data_tables.go"]
	if got := strings.Count(src, "// Value table listed on the page of a record part."); got != 3 {
		t.Errorf("%d tables without a page, want 3 (the two names and the inline one)", got)
	}
}

// A layout of a release whose page is not known (no link) is described without one.
func TestRenderWritesALayoutWithoutALink(t *testing.T) {
	t.Parallel()
	d := catalog.Data{Layouts: []catalog.LayoutData{{RecordType: "0900", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "A", Pos: 10, Len: 3}}}}}
	src := render(t, d, originsOf(d))["data_0900.go"]
	if strings.Contains(src, "Source") || !strings.Contains(src, "Described in the releases 2023.") {
		t.Errorf("a layout without a page is written with a source:\n%s", src)
	}
}

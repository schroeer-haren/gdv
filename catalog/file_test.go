// SPDX-License-Identifier: MIT

package catalog_test

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/check"
)

// miniData is an invented catalog that uses every part of the file format.
func miniData() catalog.Data {
	return catalog.Data{
		Sources: []catalog.Source{{Name: "mini.xml", Date: "2020-01-02", SHA256: strings.Repeat("ab", 32)}},
		Layouts: []catalog.LayoutData{
			{
				RecordType: "0200", Part: "1", PartPos: 256, Version: "1.2",
				Discriminators: []catalog.Discriminator{{Pos: 60, Values: []string{"AB"}}, {Pos: 256, Values: []string{"X"}, Weak: true}},
				Fields: []catalog.Field{
					{Name: "Color", Pos: 44, Len: 1, Table: "colors"},
					{Name: "Amount", Pos: 50, Len: 10, Kind: catalog.Numeric, Decimals: 2},
					{Name: "Start", Pos: 70, Len: 8, Kind: catalog.Date},
					{Pos: 90, Len: 4}, // no name
					{Name: "Leerstellen", Pos: 100, Len: 20, Filler: true},
					{Name: "Debt", Pos: 120, Len: 12, Kind: catalog.Numeric, Decimals: 2, AlwaysNegative: true},
				},
			},
			{RecordType: "0210", LineOfBusiness: catalog.Fallback, Part: "2", PartPos: 43},
			{
				RecordType: "0220", LineOfBusiness: "013", Part: "1", PartPos: 256,
				Discriminators: []catalog.Discriminator{{Pos: 60, Values: []string{"1", "3"}}},
			},
			{RecordType: "0410", Part: "1", PartPos: catalog.NoPartNumber},
		},
		LinesOfBusiness: []catalog.LineOfBusinessData{
			{Code: "081", Group: "080"}, {Code: "080"}, {Code: "201", NoLineRecords: true},
		},
		Tables: []catalog.TableData{{Name: "colors", Entries: slices.Clone(colors.Entries)}, {Name: "empty"}},
		// Given oldest first: the file lists the newest first.
		Releases: []catalog.ReleaseData{
			{Date: "2018-12-01", Versions: []catalog.VersionData{{RecordType: "0220", Line: "013", Version: "1.0"}, {RecordType: "0200", Version: "1.1"}}},
			{Date: "2023-12-01", Versions: []catalog.VersionData{
				{RecordType: "0410", Version: "1.6"}, {RecordType: "0220", Line: "013", Version: "1.0"}, {RecordType: "0200", Version: "1.2"},
			}},
		},
		HeaderSlots: []catalog.HeaderSlotData{
			{HeaderVersion: "2.5", Part: "1", Pos: 96, RecordType: "0001"},
			{HeaderVersion: "2.5", Part: "1", Pos: 99, RecordType: "0200"},
			{HeaderVersion: "2.5", Part: "2", Pos: 99, RecordType: "0220", Line: "013"},
		},
	}
}

func mustNewData(tb testing.TB, d catalog.Data) *catalog.Catalog {
	tb.Helper()
	c, err := catalog.New(d)
	if err != nil {
		tb.Fatal(err)
	}
	return c
}

func save(tb testing.TB, c *catalog.Catalog) []byte {
	tb.Helper()
	var b bytes.Buffer
	if err := c.Save(&b); err != nil {
		tb.Fatalf("Save: %v", err)
	}
	return b.Bytes()
}

// describe renders everything a caller can see of a catalog.
func describe(c *catalog.Catalog) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%+v\n", c.Sources())
	for l := range c.Layouts() {
		fmt.Fprintf(&b, "%s/%s/%s@%d v%s\n", l.RecordType(), l.LineOfBusiness(), l.Part(), l.PartPos(), l.Version())
		for f := range l.Fields() {
			fmt.Fprintf(&b, "  %+v\n", f)
		}
	}
	for _, name := range []string{"colors", "empty", "nope"} {
		for k, v := range c.Table(name) {
			fmt.Fprintf(&b, "%s %s=%s\n", name, k, v)
		}
	}
	return b.String()
}

// unpack returns the JSON inside a catalog file.
func unpack(tb testing.TB, file []byte) []byte {
	tb.Helper()
	zr, err := gzip.NewReader(bytes.NewReader(file))
	if err != nil {
		tb.Fatal(err)
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		tb.Fatal(err)
	}
	return raw
}

// gz packs raw as a catalog file would be packed.
func gz(tb testing.TB, raw string) []byte {
	tb.Helper()
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if _, err := w.Write([]byte(raw)); err != nil {
		tb.Fatal(err)
	}
	if err := w.Close(); err != nil {
		tb.Fatal(err)
	}
	return b.Bytes()
}

func TestSaveThenLoadGivesAnEqualCatalog(t *testing.T) {
	t.Parallel()
	c := mustNewData(t, miniData())
	file := save(t, c)
	loaded, err := catalog.Load(bytes.NewReader(file))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := describe(loaded), describe(c); got != want {
		t.Errorf("loaded catalog differs:\n%s\nwant:\n%s", got, want)
	}
	// discriminators are not visible in the API; saving again shows them
	if !bytes.Equal(save(t, loaded), file) {
		t.Error("the loaded catalog saves to other bytes")
	}
	// the loaded catalog works: the reference of a field to its table
	for l := range loaded.Layouts() {
		if f, err := l.Field("Color"); err == nil {
			if text, ok := l.Meaning(f, "R"); !ok || text != "red" {
				t.Errorf("Meaning after Load = %q, %v", text, ok)
			}
		}
	}
}

// The file format is a contract: this checked-in file is what format number 5
// looks like. A change that breaks either test needs a new format number.
func TestSaveWritesFormat5(t *testing.T) {
	t.Parallel()
	want, err := os.ReadFile("testdata/format5.json")
	if err != nil {
		t.Fatal(err)
	}
	if got := unpack(t, save(t, mustNewData(t, miniData()))); !bytes.Equal(got, want) {
		t.Errorf("Save wrote\n%s\nwant\n%s", got, want)
	}
}

func TestLoadReadsFormat5(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("testdata/format5.json")
	if err != nil {
		t.Fatal(err)
	}
	c, err := catalog.Load(bytes.NewReader(gz(t, string(raw))))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := describe(c), describe(mustNewData(t, miniData())); got != want {
		t.Errorf("loaded catalog differs:\n%s\nwant:\n%s", got, want)
	}
}

// Format 1 had one value per discriminator, format 2 no versions beyond the
// one of a layout, format 3 no flag for amounts that are always negative, format 4 no flag for
// numbers without stated decimals. A reader that took them as format 5 would find no releases or no flags, and
// read an amount with the wrong sign: Load refuses them, whole.
func TestLoadRefusesTheOlderFormats(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"format1.json", "format2.json", "format3.json", "format4.json"} {
		raw, err := os.ReadFile("testdata/" + name)
		if err != nil {
			t.Fatal(err)
		}
		c, err := catalog.Load(bytes.NewReader(gz(t, string(raw))))
		if !errors.Is(err, catalog.ErrFormat) || c != nil {
			t.Errorf("%s: Load = %v, %v; want ErrFormat and no catalog", name, c, err)
		}
	}
}

func TestSaveTheEmptyCatalog(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]*catalog.Catalog{"zero value": {}, "built": mustNewData(t, catalog.Data{})} {
		var b bytes.Buffer
		if err := c.Save(&b); err != nil {
			t.Fatalf("%s: Save: %v", name, err)
		}
		if _, err := catalog.Load(&b); err != nil {
			t.Errorf("%s: Load: %v", name, err)
		}
	}
}

func TestLoadRefusesWhatItDoesNotUnderstand(t *testing.T) {
	t.Parallel()
	valid := save(t, mustNewData(t, miniData()))
	tests := map[string]struct {
		file []byte
		is   error // nil: any error
	}{
		"format number 99":      {gz(t, `{"format":99}`), catalog.ErrFormat},
		"format number missing": {gz(t, `{"layouts":[]}`), catalog.ErrFormat},
		"format number 0":       {gz(t, `{"format":0}`), catalog.ErrFormat},
		"not gzip":              {[]byte(`{"format":5}`), nil},
		"empty input":           {nil, nil},
		"truncated gzip":        {valid[:len(valid)/2], nil},
		"not json":              {gz(t, `format 1`), nil},
		"json then garbage":     {gz(t, `{"format":5} x`), nil},
		"unknown kind":          {gz(t, `{"format":5,"layouts":[{"recordType":"0200","part":"1","partPos":256,"fields":[{"pos":1,"len":1,"kind":"bogus"}]}]}`), nil},
		"overlapping fields": {gz(t, `{"format":5,"layouts":[{"recordType":"0200","part":"1","partPos":256,"fields":[`+
			`{"pos":10,"len":5,"kind":"alphanumeric"},{"pos":12,"len":5,"kind":"alphanumeric"}]}]}`), nil},
		"discriminator without values": {gz(t, `{"format":5,"layouts":[{"recordType":"0200","part":"1","partPos":256,`+
			`"discriminators":[{"pos":60,"value":"AB","weak":false}]}]}`), nil},
		"discriminator values of unequal length": {gz(t, `{"format":5,"layouts":[{"recordType":"0200","part":"1","partPos":256,`+
			`"discriminators":[{"pos":60,"values":["1","23"],"weak":false}]}]}`), nil},
		"weak discriminator with two values": {gz(t, `{"format":5,"layouts":[{"recordType":"0200","part":"1","partPos":256,`+
			`"discriminators":[{"pos":250,"values":["1","3"],"weak":true}]}]}`), nil},
		"missing table": {gz(t, `{"format":5,"layouts":[{"recordType":"0200","part":"1","partPos":256,"fields":[`+
			`{"pos":10,"len":5,"kind":"alphanumeric","table":"nope"}]}]}`), nil},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c, err := catalog.Load(bytes.NewReader(tt.file))
			if err == nil || c != nil {
				t.Fatalf("Load = %v, %v; want an error and no catalog", c, err)
			}
			if tt.is != nil && !errors.Is(err, tt.is) {
				t.Errorf("error = %v, want %v", err, tt.is)
			}
		})
	}
}

func TestLoadErrorsDoNotRepeatTheFile(t *testing.T) {
	t.Parallel()
	raw := `{"format":5,"layouts":[{"recordType":"MARK","part":"1","partPos":256,"fields":[{"name":"MARKNAME","pos":1,"len":1,"kind":"MARKKIND"}]}]}`
	_, err := catalog.Load(bytes.NewReader(gz(t, raw)))
	if err == nil || strings.Contains(err.Error(), "MARK") || len(err.Error()) > 120 {
		t.Errorf("error = %v, want it short and without anything from the file", err)
	}
}

func TestLoadReadsOnlyTheFirstGzipMember(t *testing.T) {
	t.Parallel()
	file := append(gz(t, `{"format":5}`), gz(t, `this is not JSON`)...)
	if _, err := catalog.Load(bytes.NewReader(file)); err != nil {
		t.Errorf("Load: %v", err)
	}
}

func TestNewChecksVersionAndHash(t *testing.T) {
	t.Parallel()
	tests := map[string]func(*catalog.Data){
		"version with text":      func(d *catalog.Data) { d.Layouts[0].Version = "2.x" },
		"version without dot":    func(d *catalog.Data) { d.Layouts[0].Version = "2" },
		"version with 3 numbers": func(d *catalog.Data) { d.Layouts[0].Version = "2.3.1" },
		"version with sign":      func(d *catalog.Data) { d.Layouts[0].Version = "+2.3" },
		// 1.5 and 01.5 are one number: a version has one spelling, so that it can
		// be a map key and a layout key.
		"major with leading zero": func(d *catalog.Data) { d.Layouts[0].Version = "02.3" },
		"minor with leading zero": func(d *catalog.Data) { d.Layouts[0].Version = "2.03" },
		"hash too short":          func(d *catalog.Data) { d.Sources[0].SHA256 = "abcd" },
		"hash in capitals":        func(d *catalog.Data) { d.Sources[0].SHA256 = strings.Repeat("AB", 32) },
		"hash not hex":            func(d *catalog.Data) { d.Sources[0].SHA256 = strings.Repeat("zz", 32) },
		"hash missing":            func(d *catalog.Data) { d.Sources[0].SHA256 = "" },
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := miniData()
			mutate(&d)
			if _, err := catalog.New(d); err == nil {
				t.Error("New accepted it")
			}
		})
	}
	d := miniData()
	d.Layouts[1].Version = "10.29"
	d.Layouts[0].Version = "0.0"
	d.Sources[0].SHA256 = "09af" + strings.Repeat("9f", 30)
	if _, err := catalog.New(d); err != nil {
		t.Errorf("New refused an unknown version and a numeric one: %v", err)
	}
}

func TestLoadIgnoresUnknownFields(t *testing.T) {
	t.Parallel()
	raw := `{"format":5,"future":{"x":1},"layouts":[{"recordType":"0200","part":"1","partPos":256,"newThing":true,` +
		`"fields":[{"name":"A","pos":10,"len":5,"kind":"alphanumeric","extra":1}]}]}`
	c, err := catalog.Load(bytes.NewReader(gz(t, raw)))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if f, ok := onlyLayout(t, c).FieldAt(10); !ok || f.Name != "A" || f.Len != 5 {
		t.Errorf("FieldAt(10) = %v, %v", f, ok)
	}
}

func TestLoadLimitsTheUnpackedSize(t *testing.T) {
	t.Parallel()
	pad := func(n int) []byte { // valid JSON of exactly n bytes, packed very small
		head, tail := `{"format":5,"pad":"`, `"}`
		return gz(t, head+strings.Repeat("x", n-len(head)-len(tail))+tail)
	}
	if _, err := catalog.Load(bytes.NewReader(pad(catalog.MaxFileSize))); err != nil {
		t.Errorf("Load of exactly the limit: %v", err)
	}
	_, err := catalog.Load(bytes.NewReader(pad(catalog.MaxFileSize + 1)))
	if !errors.Is(err, catalog.ErrFileTooLarge) {
		t.Errorf("Load of one byte over the limit: error = %v, want ErrFileTooLarge", err)
	}
	_, err = catalog.Load(bytes.NewReader(pad(9 << 20)))
	if !errors.Is(err, catalog.ErrFileTooLarge) {
		t.Errorf("Load of 9 MiB: error = %v, want ErrFileTooLarge", err)
	}
}

func TestSaveReportsWriteErrors(t *testing.T) {
	t.Parallel()
	c := mustNewData(t, miniData())
	if err := c.Save(failingWriter{}); err == nil {
		t.Error("Save hid a write error")
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func FuzzLoad(f *testing.F) {
	f.Add(save(f, mustNewData(f, miniData())))
	f.Add(gz(f, `{"format":5}`))
	f.Add(gz(f, `{"format":5,"layouts":[{"recordType":"0220","part":"1","partPos":256,"discriminators":[{"pos":60,"values":["1","3"],"weak":false}]}]}`))
	f.Add([]byte("garbage"))
	f.Fuzz(func(t *testing.T, file []byte) {
		c, err := catalog.Load(bytes.NewReader(file))
		if err != nil {
			return
		}
		useLoaded(t, c)
	})
}

// useLoaded does with a loaded catalog what a reader does: it chooses a layout
// for a record built from each layout and cuts every field from it. A catalog
// that Load accepted must not panic here, and must save and load again to the
// same bytes.
func useLoaded(t *testing.T, c *catalog.Catalog) {
	t.Helper()
	var file bytes.Buffer
	for l := range c.Layouts() {
		record := bytes.Repeat([]byte("A"), catalog.RecordLen)
		copy(record, l.RecordType())
		for _, d := range l.Discriminators() {
			copy(record[d.Pos-1:], d.Values[0])
		}
		if l.PartPos() != catalog.NoPartNumber {
			copy(record[l.PartPos()-1:], l.Part())
		}
		file.Write(append(record, '\n'))
		choice := c.Choose(catalog.Header{}, record)
		for f := range l.Fields() {
			_ = record[f.Pos-1 : f.End()]
			_, _ = l.FieldAt(f.Pos)
			_, _ = l.Sign(f)
		}
		_ = choice.Admits(l)
	}
	// the validator reads every field of those records with the catalog: a table without keys, a
	// field of any length
	for _, err := range check.File(&file, gdv.WithCatalog(c)) {
		if err != nil {
			t.Fatal(err)
		}
	}
	saved := save(t, c)
	again, err := catalog.Load(bytes.NewReader(saved))
	if err != nil || !bytes.Equal(unpack(t, save(t, again)), unpack(t, saved)) {
		t.Fatalf("a loaded catalog does not survive Save and Load: %v", err)
	}
}

// Save packs a catalog into one deterministic file; Load reads it back. The file
// is compressed JSON, and Load refuses a format number it does not know.
func ExampleLoad() {
	c, err := catalog.New(catalog.Data{
		Sources: []catalog.Source{{Name: "mini.xml", Date: "2020-01-02", SHA256: strings.Repeat("0f", 32)}},
		Tables:  []catalog.TableData{{Name: "colors", Entries: []catalog.Entry{{Key: "R", Text: "red"}}}},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	var file bytes.Buffer
	if err := c.Save(&file); err != nil {
		fmt.Println(err)
		return
	}
	loaded, err := catalog.Load(&file)
	if err != nil {
		fmt.Println(err)
		return
	}
	for k, v := range loaded.Table("colors") {
		fmt.Println(k, v)
	}
	// Output: R red
}

// JSON cannot hold arbitrary bytes: Save would silently replace them, and the
// catalog read back would differ. New refuses them instead.
func TestNewRefusesTextThatIsNotUTF8(t *testing.T) {
	t.Parallel()
	bad := "caf\xe9"
	tests := map[string]func(*catalog.Data){
		"field name":             func(d *catalog.Data) { d.Layouts[0].Fields[3].Name = bad },
		"discriminator":          func(d *catalog.Data) { d.Layouts[0].Discriminators[0].Values = []string{bad} },
		"version":                func(d *catalog.Data) { d.Layouts[0].Version = bad },
		"table entry":            func(d *catalog.Data) { d.Tables[0].Entries[0].Text = bad },
		"table key":              func(d *catalog.Data) { d.Tables[0].Entries[0].Key = bad },
		"source name":            func(d *catalog.Data) { d.Sources[0].Name = bad },
		"source date":            func(d *catalog.Data) { d.Sources[0].Date = bad },
		"source hash":            func(d *catalog.Data) { d.Sources[0].SHA256 = bad },
		"record type":            func(d *catalog.Data) { d.Layouts[0].RecordType = bad },
		"part":                   func(d *catalog.Data) { d.Layouts[0].Part = "\xe9" },
		"line of business":       func(d *catalog.Data) { d.Layouts[1].LineOfBusiness = "ca\xe9" },
		"line of business code":  func(d *catalog.Data) { d.LinesOfBusiness[0].Code = "ca\xe9" },
		"line of business group": func(d *catalog.Data) { d.LinesOfBusiness[0].Group = "ca\xe9" },
		"table name":             func(d *catalog.Data) { d.Tables[1].Name = bad },
		"field table":            func(d *catalog.Data) { d.Layouts[0].Fields[0].Table = bad },
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := miniData()
			mutate(&d)
			if _, err := catalog.New(d); err == nil || !strings.Contains(err.Error(), "UTF-8") {
				t.Errorf("error = %v, want one about UTF-8", err)
			}
		})
	}
}

// FuzzLoadJSON fuzzes the unpacked content, which a mutated gzip stream almost
// never reaches.
func FuzzLoadJSON(f *testing.F) {
	f.Add(`{"format":5,"layouts":[{"recordType":"0200","part":"1","partPos":256,"fields":[{"name":"A","pos":10,"len":5,"kind":"numeric","decimals":2,"table":"t"}]}],"tables":[{"name":"t","entries":[{"key":"1","text":"x"}]}]}`)
	f.Add(`{"format":5,"layouts":[{"recordType":"0220","lineOfBusiness":"013","part":"1","partPos":256,"discriminators":[{"pos":60,"values":["1","3"],"weak":false},{"pos":250,"values":["1"],"weak":true}]}]}`)
	f.Add(`{"format":5,"layouts":[{"fields":[{"pos":-1,"len":999999999999,"kind":"date"}]}]}`)
	f.Add(`{"format":5,"layouts":[{"recordType":"0200","part":"1","partPos":256,"fields":[{"name":"A","pos":10,"len":4,"kind":"alphanumeric","table":"t"}]}],"tables":[{"name":"t"}]}`)
	f.Add(`{"format":5,"layouts":[{"recordType":"0200","part":"1","partPos":256,"fields":[{"name":"A","pos":9223372036854775804,"len":8,"kind":"alphanumeric"}]}]}`)
	f.Fuzz(func(t *testing.T, raw string) {
		c, err := catalog.Load(bytes.NewReader(gz(t, raw)))
		if err != nil {
			return
		}
		useLoaded(t, c)
	})
}

// What decides the choice of a layout must survive Save and Load: weak
// discriminators, the line-of-business groups and parts without a part number.
func TestLoadedCatalogChoosesLikeTheOriginal(t *testing.T) {
	t.Parallel()
	weak := func(v string) []catalog.Discriminator {
		return []catalog.Discriminator{{Pos: 100, Values: []string{v}, Weak: true}}
	}
	several := func(v ...string) []catalog.Discriminator {
		return []catalog.Discriminator{{Pos: 60, Values: v}}
	}
	original := mustNewData(t, catalog.Data{
		Layouts: []catalog.LayoutData{
			{RecordType: "0210", LineOfBusiness: "080", Part: "1", PartPos: 256, Discriminators: weak("A")},
			{RecordType: "0210", LineOfBusiness: "080", Part: "1", PartPos: 256, Discriminators: weak("B")},
			{RecordType: "0410", Part: "1", PartPos: catalog.NoPartNumber},
			{RecordType: "0220", LineOfBusiness: "013", Part: "1", PartPos: 256, Discriminators: several("1", "3")},
			{RecordType: "0220", LineOfBusiness: "013", Part: "1", PartPos: 256, Discriminators: several("2")},
		},
		LinesOfBusiness: []catalog.LineOfBusinessData{{Code: "081", Group: "080"}, {Code: "080"}},
	})
	loaded, err := catalog.Load(bytes.NewReader(save(t, original)))
	if err != nil {
		t.Fatal(err)
	}
	tests := map[string]struct {
		rec  []byte
		want catalog.ChoiceKind
	}{
		"weak value rules the other layout out": {record("0210", "080", map[int]string{256: "1", 100: "B"}), catalog.Certain},
		"blank at a weak position fits both":    {record("0210", "080", map[int]string{256: "1"}), catalog.Ambiguous},
		"line 081 uses the layouts of 080":      {record("0210", "081", map[int]string{256: "1", 100: "A"}), catalog.Certain},
		"part without a part number":            {record("0410", "", nil), catalog.Certain},
		"second of several values":              {record("0220", "013", map[int]string{256: "1", 60: "3"}), catalog.Certain},
		"value of no layout":                    {record("0220", "013", map[int]string{256: "1", 60: "4"}), catalog.Unknown},
	}
	for name, tt := range tests {
		for which, c := range map[string]*catalog.Catalog{"original": original, "loaded": loaded} {
			if got := c.Choose(catalog.Header{}, tt.rec).Kind; got != tt.want {
				t.Errorf("%s, %s: kind = %v, want %v", name, which, got, tt.want)
			}
		}
	}
}

// The main line of a subline survives Save and Load (the file stays format 5: a file without it is read as before).
func TestSaveAndLoadKeepTheMainLineOfASubline(t *testing.T) {
	t.Parallel()
	d := catalog.Data{
		Layouts:         []catalog.LayoutData{{RecordType: "0210", LineOfBusiness: "040", Part: "1", PartPos: 256}},
		LinesOfBusiness: []catalog.LineOfBusinessData{{Code: "040"}, {Code: "041", NoLineRecords: true, MainLine: "040"}},
	}
	loaded, err := catalog.Load(bytes.NewReader(save(t, mustNewData(t, d))))
	if err != nil {
		t.Fatal(err)
	}
	got := loaded.Choose(catalog.Header{}, record("0210", "041", map[int]string{256: "1"}))
	if got.Origin != catalog.OriginMainLine || len(got.Candidates) != 1 {
		t.Errorf("after Load: origin %v, %d candidates; want MainLine, 1", got.Origin, len(got.Candidates))
	}
}

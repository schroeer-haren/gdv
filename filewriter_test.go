// SPDX-License-Identifier: MIT

package gdv_test

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// A catalog of invented parts for the file writer: a header of version 2.2 that names the versions
// of the other record types, 0210 in two versions (the release names the older), a part whose
// weak discriminator can be set wrong, an accident pair that can fit one record, a trailer and a
// broker statement.
func fwData() catalog.Data {
	slot := func(part string, pos int, recordType, line string) catalog.HeaderSlotData {
		return catalog.HeaderSlotData{HeaderVersion: "2.2", Part: part, Pos: pos, RecordType: recordType, Line: line}
	}
	weak := dataLayout("0230", "050", "1.0", 4)
	weak.Discriminators = []catalog.Discriminator{{Pos: bldPosCopy, Values: []string{"1"}, Weak: true}}
	weak.Fields = append(weak.Fields, catalog.Field{Name: "Copy", Pos: bldPosCopy, Len: 1})
	// part 2 has its number at 49 and an "X" at 256; part 3 has its number at 43: a part-2
	// record whose person number starts with "3" fits both
	two := catalog.LayoutData{
		RecordType: "0221", LineOfBusiness: "030", Part: "2", PartPos: 49, Version: "1.0",
		Discriminators: []catalog.Discriminator{{Pos: bldPosPart, Values: []string{"X"}}},
		Fields:         []catalog.Field{{Name: "Person", Pos: 43, Len: 6}},
	}
	three := catalog.LayoutData{
		RecordType: "0221", LineOfBusiness: "030", Part: "3", PartPos: 43, Version: "1.0",
		Fields: []catalog.Field{{Name: "Other", Pos: 44, Len: 4}},
	}
	return catalog.Data{
		Layouts: []catalog.LayoutData{
			headerLayout("1", "2.2", 105, 108, 111, 114), headerLayout("2", "2.2", 105, 108), headerLayout("1", "2.1", 105),
			dataLayout("0210", "050", "2.6", 4), dataLayout("0210", "050", "2.7", 6), dataLayout("0200", "", "1.3", 4), weak, two, three,
			{RecordType: "9999", Part: "1", PartPos: catalog.NoPartNumber, Version: "1.1", Fields: []catalog.Field{{Name: "Count", Pos: 5, Len: 6, Kind: catalog.Numeric}}},
			dataLayout("3001", "", "1.0", 4), dataLayout("3100", "", "1.0", 4),
			{RecordType: "3999", Part: "1", PartPos: catalog.NoPartNumber, Version: "1.0", Fields: []catalog.Field{{Name: "Count", Pos: 5, Len: 6, Kind: catalog.Numeric}}},
		},
		Releases: []catalog.ReleaseData{{Date: "2023-12-01", Versions: []catalog.VersionData{
			{RecordType: "0001", Version: "2.2"},
			{RecordType: "0210", Line: "050", Version: "2.6"},
			{RecordType: "0200", Version: "1.3"},
			{RecordType: "0230", Line: "050", Version: "1.0"},
			{RecordType: "0221", Line: "030", Version: "1.0"},
			{RecordType: "9999", Version: "1.1"},
		}}},
		HeaderSlots: []catalog.HeaderSlotData{
			slot("1", 105, "0210", "050"), slot("1", 108, "0200", ""), slot("1", 111, "0001", ""), slot("1", 114, "0230", "050"),
			slot("2", 105, "0221", "030"), slot("2", 108, "9999", ""),
		},
	}
}

func fwCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := catalog.New(fwData())
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// fwLayout returns the layout of the catalog by record type, line, part and version.
func fwLayout(t *testing.T, c *catalog.Catalog, recordType, line, part, version string) *catalog.Layout {
	t.Helper()
	for l := range c.Layouts() {
		if l.RecordType() == recordType && l.LineOfBusiness() == line && l.Part() == part && l.Version() == version {
			return l
		}
	}
	t.Fatalf("no layout %s %s %s %s", recordType, line, part, version)
	return nil
}

func fwRecord(t *testing.T, c *catalog.Catalog, recordType, line, part, version string) *gdv.RecordBuilder {
	t.Helper()
	return gdv.NewRecordBuilder(fwLayout(t, c, recordType, line, part, version))
}

// fwOpen returns a writer with a begun portfolio package of the header of the release.
func fwOpen(t *testing.T, end gdv.LineEnding) (*gdv.FileWriter, *bytes.Buffer, *catalog.Catalog) {
	t.Helper()
	return fwOpenWith(t, fwCatalog(t), end)
}

// fwOpenWith is fwOpen for a catalog the caller made its records from.
func fwOpenWith(t *testing.T, c *catalog.Catalog, end gdv.LineEnding) (*gdv.FileWriter, *bytes.Buffer, *catalog.Catalog) {
	t.Helper()
	var out bytes.Buffer
	w := gdv.NewFileWriter(&out, gdv.WithCatalog(c), gdv.WithLineEnding(end))
	header, err := gdv.NewHeader("", gdv.WithCatalog(c))
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Begin(header); err != nil {
		t.Fatal(err)
	}
	return w, &out, c
}

func TestLineEndingString(t *testing.T) {
	t.Parallel()
	for e, want := range map[gdv.LineEnding]string{gdv.CRLF: "CRLF", gdv.LF: "LF", gdv.NoLineEnding: "NoLineEnding", 3: "LineEnding(3)", 9: "LineEnding(9)"} {
		if got := e.String(); got != want {
			t.Errorf("LineEnding(%d).String() = %q, want %q", e, got, want)
		}
	}
	if gdv.LineEnding(0) != gdv.CRLF {
		t.Error("the zero LineEnding must be CRLF, the usual ending of GDV files")
	}
}

func TestFileWriterWritesAPackageInTheLineEnding(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		end    gdv.LineEnding
		ending string
	}{{gdv.CRLF, "\r\n"}, {gdv.LF, "\n"}, {gdv.NoLineEnding, ""}} {
		t.Run(tt.end.String(), func(t *testing.T) {
			t.Parallel()
			w, out, c := fwOpen(t, tt.end)
			data, trailer := fwRecord(t, c, "0210", "050", "1", "2.6"), fwRecord(t, c, "9999", "", "1", "1.1")
			if err := w.Write(data); err != nil {
				t.Fatal(err)
			}
			if err := w.End(trailer); err != nil {
				t.Fatal(err)
			}
			header, _ := gdv.NewHeader("", gdv.WithCatalog(c))
			var want bytes.Buffer
			for _, b := range append(header, data, trailer) {
				want.Write(b.Bytes())
				want.WriteString(tt.ending)
			}
			if !bytes.Equal(out.Bytes(), want.Bytes()) || out.Len() != 4*(catalog.RecordLen+len(tt.ending)) {
				t.Errorf("wrote %d bytes, want the 4 records with %q after each (%d bytes)", out.Len(), tt.ending, want.Len())
			}
		})
	}
}

func TestFileWriterRefusesARecordTheCatalogReadsAnotherWay(t *testing.T) {
	t.Parallel()
	c := fwCatalog(t)
	weakWrong := fwRecord(t, c, "0230", "050", "1", "1.0")
	copyField, _ := weakWrong.Layout().Field("Copy")
	if err := weakWrong.SetRaw(copyField, []byte("2")); err != nil {
		t.Fatal(err)
	}
	pair := fwRecord(t, c, "0221", "030", "2", "1.0")
	person, _ := pair.Layout().Field("Person")
	if err := pair.SetText(person, "3"); err != nil { // the person number starts with "3": part 3 fits as well
		t.Fatal(err)
	}
	otherCatalog := fwCatalog(t) // the same description, other layouts: not the builder's layouts
	tests := []struct {
		name string
		b    *gdv.RecordBuilder
		is   []error
	}{
		{"a layout of another version than the header names", fwRecord(t, c, "0210", "050", "1", "2.7"), []error{gdv.ErrLayoutMismatch}},
		{"a weak discriminator that disagrees", weakWrong, []error{gdv.ErrLayoutMismatch}},
		{"a pair of parts that fit one record: it would read back without a layout", pair, []error{gdv.ErrLayoutMismatch, gdv.ErrLayoutAmbiguous}},
		{"a layout of another catalog", fwRecord(t, otherCatalog, "0210", "050", "1", "2.6"), []error{gdv.ErrLayoutMismatch}},
		{"a builder without layout", &gdv.RecordBuilder{}, []error{gdv.ErrNoLayout}},
		{"no builder", nil, []error{gdv.ErrNoLayout}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w, out, _ := fwOpenWith(t, c, gdv.CRLF)
			before := out.Len()
			err := w.Write(tt.b)
			for _, want := range tt.is {
				if !errors.Is(err, want) {
					t.Errorf("error %v, want %v", err, want)
				}
			}
			if out.Len() != before {
				t.Error("a refused record wrote bytes")
			}
			if err := w.Write(fwRecord(t, c, "0210", "050", "1", "2.6")); err != nil || out.Len() != before+catalog.RecordLen+2 {
				t.Errorf("the writer is not usable after a refusal: %v, %d bytes", err, out.Len()-before)
			}
		})
	}
}

func TestFileWriterErrorNamesTheRecordNotTheContent(t *testing.T) {
	t.Parallel()
	w, _, c := fwOpen(t, gdv.CRLF)
	b := fwRecord(t, c, "0210", "050", "1", "2.7")
	f, _ := b.Layout().Field("Data")
	if err := b.SetText(f, "Zebra1"); err != nil {
		t.Fatal(err)
	}
	err := w.Write(b)
	var fe *gdv.FieldError
	if !errors.As(err, &fe) || fe.RecordType != "0210" || fe.Part != "1" || strings.Contains(err.Error(), "Zebra") {
		t.Errorf("error %v, want a FieldError for record type 0210 part 1 without the content", err)
	}
}

func TestFileWriterAcceptsAGuessedVersion(t *testing.T) {
	t.Parallel()
	c := fwCatalog(t)
	header, err := gdv.NewHeader("", gdv.WithCatalog(c))
	if err != nil {
		t.Fatal(err)
	}
	// a blank slot for 0210 is legal: real files leave slots blank, and the version is inferred
	slot, _ := header[0].Layout().FieldAt(105)
	if err := header[0].SetRaw(slot, []byte("   ")); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	w := gdv.NewFileWriter(&out, gdv.WithCatalog(c))
	if err := w.Begin(header); err != nil {
		t.Fatal(err)
	}
	// the other slots still name the release, which infers 2.6 for 0210
	if err := w.Write(fwRecord(t, c, "0210", "050", "1", "2.6")); err != nil {
		t.Errorf("a record of an inferred version: %v", err)
	}
}

func TestFileWriterBeginRefusesWhatIsNoHeader(t *testing.T) {
	t.Parallel()
	c := fwCatalog(t)
	head := func() *gdv.RecordBuilder { return fwRecord(t, c, "0001", "", "1", "2.2") }
	tests := map[string]struct {
		header []*gdv.RecordBuilder
		want   error
	}{
		"no records":                          {nil, gdv.ErrNoHeader},
		"an empty list":                       {[]*gdv.RecordBuilder{}, gdv.ErrNoHeader},
		"a data record":                       {[]*gdv.RecordBuilder{fwRecord(t, c, "0210", "050", "1", "2.6")}, gdv.ErrNoHeader},
		"a header and a data record":          {[]*gdv.RecordBuilder{head(), fwRecord(t, c, "0210", "050", "1", "2.6")}, gdv.ErrNoHeader},
		"a header and a statement start":      {[]*gdv.RecordBuilder{head(), fwRecord(t, c, "3001", "", "1", "1.0")}, gdv.ErrNoHeader},
		"two statement starts":                {[]*gdv.RecordBuilder{fwRecord(t, c, "3001", "", "1", "1.0"), fwRecord(t, c, "3001", "", "1", "1.0")}, gdv.ErrNoHeader},
		"a nil builder":                       {[]*gdv.RecordBuilder{nil}, gdv.ErrNoHeader},
		"a header record of an older version": {[]*gdv.RecordBuilder{fwRecord(t, c, "0001", "", "1", "2.1")}, gdv.ErrLayoutMismatch},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			w := gdv.NewFileWriter(&out, gdv.WithCatalog(c))
			if err := w.Begin(tt.header); !errors.Is(err, tt.want) || out.Len() != 0 {
				t.Errorf("Begin = %v, %d bytes written; want %v and nothing written", err, out.Len(), tt.want)
			}
			if err := w.Write(fwRecord(t, c, "0210", "050", "1", "2.6")); !errors.Is(err, gdv.ErrOrder) {
				t.Errorf("a refused Begin must leave the writer without a package: Write = %v, want ErrOrder", err)
			}
		})
	}
}

func TestFileWriterWritesAStatementPackageWithoutAHeaderOf0001(t *testing.T) {
	t.Parallel()
	c := fwCatalog(t)
	var out bytes.Buffer
	w := gdv.NewFileWriter(&out, gdv.WithCatalog(c), gdv.WithLineEnding(gdv.LF))
	records := []*gdv.RecordBuilder{fwRecord(t, c, "3001", "", "1", "1.0"), fwRecord(t, c, "3100", "", "1", "1.0"), fwRecord(t, c, "3999", "", "1", "1.0")}
	if err := w.Begin(records[:1]); err != nil {
		t.Fatal(err)
	}
	if err := w.Write(records[1]); err != nil {
		t.Fatal(err)
	}
	if err := w.End(records[2]); err != nil {
		t.Fatal(err)
	}
	var want []byte
	for _, b := range records {
		want = append(append(want, b.Bytes()...), '\n')
	}
	if !bytes.Equal(out.Bytes(), want) {
		t.Errorf("wrote %d bytes, want the 3 records of the statement", out.Len())
	}
}

func TestFileWriterFollowsTheOrderOfAPackage(t *testing.T) {
	t.Parallel()
	c := fwCatalog(t)
	data := func() *gdv.RecordBuilder { return fwRecord(t, c, "0210", "050", "1", "2.6") }
	trailer := func() *gdv.RecordBuilder { return fwRecord(t, c, "9999", "", "1", "1.1") }
	header := func() []*gdv.RecordBuilder {
		h, err := gdv.NewHeader("", gdv.WithCatalog(c))
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	begun := func(w *gdv.FileWriter) *gdv.FileWriter {
		if err := w.Begin(header()); err != nil {
			t.Fatal(err)
		}
		return w
	}
	closed := func(w *gdv.FileWriter) *gdv.FileWriter {
		if err := begun(w).End(trailer()); err != nil {
			t.Fatal(err)
		}
		return w
	}
	tests := map[string]func(*gdv.FileWriter) error{
		"Write before Begin":                func(w *gdv.FileWriter) error { return w.Write(data()) },
		"End before Begin":                  func(w *gdv.FileWriter) error { return w.End(trailer()) },
		"Begin twice":                       func(w *gdv.FileWriter) error { return begun(w).Begin(header()) },
		"Write after End":                   func(w *gdv.FileWriter) error { return closed(w).Write(data()) },
		"End twice":                         func(w *gdv.FileWriter) error { return closed(w).End(trailer()) },
		"a header record through Write":     func(w *gdv.FileWriter) error { return begun(w).Write(header()[0]) },
		"a trailer through Write":           func(w *gdv.FileWriter) error { return begun(w).Write(trailer()) },
		"a statement start through Write":   func(w *gdv.FileWriter) error { return begun(w).Write(fwRecord(t, c, "3001", "", "1", "1.0")) },
		"a statement end through Write":     func(w *gdv.FileWriter) error { return begun(w).Write(fwRecord(t, c, "3999", "", "1", "1.0")) },
		"a data record as the trailer":      func(w *gdv.FileWriter) error { return begun(w).End(data()) },
		"a statement end after a portfolio": func(w *gdv.FileWriter) error { return begun(w).End(fwRecord(t, c, "3999", "", "1", "1.0")) },
		"a portfolio trailer after a statement": func(w *gdv.FileWriter) error {
			w2 := begun2(t, c, w)
			return w2.End(trailer())
		},
	}
	for name, run := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			w := gdv.NewFileWriter(&out, gdv.WithCatalog(c))
			if err := run(w); !errors.Is(err, gdv.ErrOrder) {
				t.Errorf("error %v, want ErrOrder", err)
			}
		})
	}
	t.Run("the zero value", func(t *testing.T) {
		t.Parallel()
		var w gdv.FileWriter
		for name, err := range map[string]error{"Begin": w.Begin(header()), "Write": w.Write(data()), "End": w.End(trailer())} {
			if !errors.Is(err, gdv.ErrInvalidOption) {
				t.Errorf("%s: %v, want ErrInvalidOption", name, err)
			}
		}
	})
	t.Run("a nil catalog or destination", func(t *testing.T) {
		t.Parallel()
		for name, w := range map[string]*gdv.FileWriter{"catalog": gdv.NewFileWriter(io.Discard, gdv.WithCatalog(nil)), "destination": gdv.NewFileWriter(nil, gdv.WithCatalog(c))} {
			if err := w.Begin(header()); !errors.Is(err, gdv.ErrInvalidOption) {
				t.Errorf("nil %s: Begin = %v, want ErrInvalidOption", name, err)
			}
		}
	})
}

// begun2 starts a statement package on the writer.
func begun2(t *testing.T, c *catalog.Catalog, w *gdv.FileWriter) *gdv.FileWriter {
	t.Helper()
	if err := w.Begin([]*gdv.RecordBuilder{fwRecord(t, c, "3001", "", "1", "1.0")}); err != nil {
		t.Fatal(err)
	}
	return w
}

func TestFileWriterMayWriteSeveralPackagesInOneFile(t *testing.T) {
	t.Parallel()
	w, out, c := fwOpen(t, gdv.CRLF)
	if err := w.End(fwRecord(t, c, "9999", "", "1", "1.1")); err != nil {
		t.Fatal(err)
	}
	header, _ := gdv.NewHeader("", gdv.WithCatalog(c))
	if err := w.Begin(header); err != nil {
		t.Fatalf("a second package: %v", err)
	}
	if err := w.End(fwRecord(t, c, "9999", "", "1", "1.1")); err != nil {
		t.Fatal(err)
	}
	if want := (3 + 3) * (catalog.RecordLen + 2); out.Len() != want {
		t.Errorf("wrote %d bytes, want %d (two packages of header and trailer)", out.Len(), want)
	}
}

// failOnceWriter fails its first write only, then works again: a reader of the file must not be
// handed a hole, so the FileWriter keeps the first error.
type failOnceWriter struct {
	calls, failAt int
	written       bytes.Buffer
}

var errDisk = errors.New("disk full")

func (f *failOnceWriter) Write(p []byte) (int, error) {
	f.calls++
	if f.calls == f.failAt {
		return 0, errDisk
	}
	return f.written.Write(p)
}

func TestFileWriterKeepsTheFirstIOError(t *testing.T) {
	t.Parallel()
	for _, failAt := range []int{1, 2, 4, 5} { // the first header record, the second, the data record, the trailer
		fw := &failOnceWriter{failAt: failAt}
		c := fwCatalog(t)
		w := gdv.NewFileWriter(fw, gdv.WithCatalog(c))
		header, _ := gdv.NewHeader("", gdv.WithCatalog(c))
		errs := []error{
			w.Begin(header),
			w.Write(fwRecord(t, c, "0210", "050", "1", "2.6")),
			w.End(fwRecord(t, c, "9999", "", "1", "1.1")),
			w.Write(fwRecord(t, c, "0210", "050", "1", "2.6")),
			w.Begin(header),
		}
		seen := false
		for i, err := range errs {
			if errors.Is(err, errDisk) {
				seen = true
			} else if seen {
				t.Errorf("fail at write %d: call %d returned %v, want the I/O error again", failAt, i, err)
			}
		}
		if !seen {
			t.Errorf("fail at write %d: no call returned the I/O error", failAt)
		}
		if fw.calls != failAt {
			t.Errorf("fail at write %d: %d calls reached the destination; nothing may be written after the failure", failAt, fw.calls)
		}
	}
}

func TestFileWriterWritesNothingForARefusedPackageHeader(t *testing.T) {
	t.Parallel()
	c := fwCatalog(t)
	var out bytes.Buffer
	w := gdv.NewFileWriter(&out, gdv.WithCatalog(c))
	header, _ := gdv.NewHeader("", gdv.WithCatalog(c))
	bad := fwRecord(t, c, "0001", "", "1", "2.1") // reads back as another layout
	if err := w.Begin([]*gdv.RecordBuilder{header[0], bad}); err == nil || out.Len() != 0 {
		t.Errorf("Begin = %v, %d bytes; want a refusal before the first byte is written", err, out.Len())
	}
}

func TestFileWriterWritesCRLFByDefaultAndAnyEndingByOption(t *testing.T) {
	t.Parallel()
	c := fwCatalog(t)
	for name, tt := range map[string]struct {
		opts []gdv.Option
		want string
	}{"default": {nil, "\r\n"}, "LF": {[]gdv.Option{gdv.WithLineEnding(gdv.LF)}, "\n"}, "none": {[]gdv.Option{gdv.WithLineEnding(gdv.NoLineEnding)}, ""}} {
		var out bytes.Buffer
		w := gdv.NewFileWriter(&out, append([]gdv.Option{gdv.WithCatalog(c)}, tt.opts...)...)
		if err := w.Begin([]*gdv.RecordBuilder{fwRecord(t, c, "3001", "", "1", "1.0")}); err != nil {
			t.Fatal(err)
		}
		if got := out.Bytes()[catalog.RecordLen:]; string(got) != tt.want {
			t.Errorf("%s: ending %q, want %q", name, got, tt.want)
		}
	}
}

func TestFileWriterRefusesAnUnknownLineEnding(t *testing.T) {
	t.Parallel()
	c := fwCatalog(t)
	var out bytes.Buffer
	w := gdv.NewFileWriter(&out, gdv.WithCatalog(c), gdv.WithLineEnding(gdv.LineEnding(9)))
	if err := w.Begin([]*gdv.RecordBuilder{fwRecord(t, c, "3001", "", "1", "1.0")}); !errors.Is(err, gdv.ErrInvalidOption) || out.Len() != 0 {
		t.Errorf("Begin = %v, %d bytes; want ErrInvalidOption: an unknown ending must not write CRLF silently", err, out.Len())
	}
}

// The character set of the text belongs to the file: a file never mixes sets.
func TestFileWriterRefusesARecordOfAnotherCharacterSet(t *testing.T) {
	t.Parallel()
	c := fwCatalog(t)
	layout := fwLayout(t, c, "0210", "050", "1", "2.6")
	for name, tt := range map[string]struct {
		file, record gdv.Option
		ok           bool
	}{
		"both default":           {nil, nil, true},
		"both CP850":             {gdv.WithEncoding(gdv.CP850), gdv.WithEncoding(gdv.CP850), true},
		"Latin1 explicitly":      {nil, gdv.WithEncoding(gdv.Latin1), true},
		"CP850 in a Latin1 file": {nil, gdv.WithEncoding(gdv.CP850), false},
		"Latin1 in a CP850 file": {gdv.WithEncoding(gdv.CP850), nil, false},
	} {
		var out bytes.Buffer
		var fileOpts, recOpts []gdv.Option
		if tt.file != nil {
			fileOpts = append(fileOpts, tt.file)
		}
		if tt.record != nil {
			recOpts = append(recOpts, tt.record)
		}
		w := gdv.NewFileWriter(&out, append([]gdv.Option{gdv.WithCatalog(c)}, fileOpts...)...)
		header, err := gdv.NewHeader("", append([]gdv.Option{gdv.WithCatalog(c)}, fileOpts...)...)
		if err != nil || w.Begin(header) != nil {
			t.Fatalf("%s: header: %v", name, err)
		}
		before := out.Len()
		err = w.Write(gdv.NewRecordBuilder(layout, recOpts...))
		if tt.ok != (err == nil) || (!tt.ok && (!errors.Is(err, gdv.ErrEncodingMismatch) || out.Len() != before)) {
			t.Errorf("%s: error %v, %d bytes written; want ok %v", name, err, out.Len()-before, tt.ok)
		}
	}
	// a header of another set is refused as well
	var out bytes.Buffer
	w := gdv.NewFileWriter(&out, gdv.WithCatalog(c))
	header, _ := gdv.NewHeader("", gdv.WithCatalog(c), gdv.WithEncoding(gdv.CP850))
	if err := w.Begin(header); !errors.Is(err, gdv.ErrEncodingMismatch) || out.Len() != 0 {
		t.Errorf("a CP850 header in a Latin1 file: %v, %d bytes", err, out.Len())
	}
}

func TestFileWriterRefusesAnUnknownCharacterSet(t *testing.T) {
	t.Parallel()
	c := fwCatalog(t)
	var out bytes.Buffer
	w := gdv.NewFileWriter(&out, gdv.WithCatalog(c), gdv.WithEncoding(gdv.Encoding(99)))
	if err := w.Begin([]*gdv.RecordBuilder{fwRecord(t, c, "3001", "", "1", "1.0")}); !errors.Is(err, gdv.ErrEncoding) || out.Len() != 0 {
		t.Errorf("Begin = %v, %d bytes; want ErrEncoding", err, out.Len())
	}
}

// SPDX-License-Identifier: MIT

package gdv_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// layoutsOf reads the file and returns how many records of type 0200 have a layout, and the first such record's text of the
// field at 14 (never compared with a value: only that it can be read).
func layoutsOf(t *testing.T, rd *gdv.Reader) (withLayout, total int) {
	t.Helper()
	for rec, err := range rd.Records() {
		if err != nil {
			t.Fatal(err)
		}
		if rec.RecordType() != "0200" {
			continue
		}
		total++
		if rec.Layout() != nil {
			withLayout++
		}
	}
	return withLayout, total
}

// Nobody has to deal with a catalog: a reader made without options knows the description of the GDV.
func TestNewReaderWithoutOptionsReadsWithTheBuiltInDescription(t *testing.T) {
	t.Parallel()
	file, err := os.ReadFile("testdata/fixtures/common.gdv")
	if err != nil {
		t.Fatal(err)
	}
	with, total := layoutsOf(t, gdv.NewReader(bytes.NewReader(file)))
	if total == 0 || with != total {
		t.Fatalf("%d of %d records 0200 have a layout, want all", with, total)
	}
	for rec, err := range gdv.NewReader(bytes.NewReader(file)).Records() {
		if err != nil {
			t.Fatal(err)
		}
		if rec.RecordType() == "0200" && rec.Part() == "1" {
			if _, err := rec.FieldAt(44); err != nil {
				t.Errorf("FieldAt(44): %v", err)
			}
			if _, err := rec.Field("Vertragsbeginn"); err != nil {
				t.Errorf("Field by name: %v", err)
			}
			return
		}
	}
	t.Fatal("no record 0200 part 1 in the fixture")
}

// WithCatalog is the way to a description of your own; the zero catalog describes nothing, so records have no layout.
func TestWithCatalogOverridesTheBuiltInDescription(t *testing.T) {
	t.Parallel()
	file, err := os.ReadFile("testdata/fixtures/common.gdv")
	if err != nil {
		t.Fatal(err)
	}
	if with, total := layoutsOf(t, gdv.NewReader(bytes.NewReader(file), gdv.WithCatalog(new(catalog.Catalog)))); total == 0 || with != 0 {
		t.Errorf("the zero catalog: %d of %d records have a layout, want none", with, total)
	}
	empty, err := catalog.New(catalog.Data{})
	if err != nil {
		t.Fatal(err)
	}
	if with, _ := layoutsOf(t, gdv.NewReader(bytes.NewReader(file), gdv.WithCatalog(empty))); with != 0 {
		t.Errorf("an empty catalog gave %d layouts", with)
	}
	// the options of other kinds leave the description alone
	if with, total := layoutsOf(t, gdv.NewReader(bytes.NewReader(file), gdv.WithEncoding(gdv.CP850))); with != total {
		t.Errorf("WithEncoding alone: %d of %d with a layout", with, total)
	}
}

// A nil catalog is refused the same way everywhere, with ErrInvalidOption: the reader from its first Records, the header
// and the writer at the first call, the builder refuses every field, and the checks report it instead of passing.
func TestWithCatalogNilIsRefusedEverywhere(t *testing.T) {
	t.Parallel()
	nilCat := gdv.WithCatalog(nil)
	for _, err := range gdv.NewReader(strings.NewReader("0001"), nilCat).Records() {
		if !errors.Is(err, gdv.ErrInvalidOption) {
			t.Errorf("Reader: %v, want ErrInvalidOption", err)
		}
		break
	}
	if _, err := gdv.NewHeader("", nilCat); !errors.Is(err, gdv.ErrInvalidOption) {
		t.Errorf("NewHeader: %v", err)
	}
	if err := gdv.NewFileWriter(io.Discard, nilCat).Begin(nil); !errors.Is(err, gdv.ErrInvalidOption) {
		t.Errorf("FileWriter: %v", err)
	}
	c, err := catalog.Default()
	if err != nil {
		t.Fatal(err)
	}
	var layout *catalog.Layout
	for layout = range c.Layouts() {
		break
	}
	b := gdv.NewRecordBuilder(layout, nilCat)
	for f := range layout.Fields() {
		if err := b.SetText(f, "x"); err == nil {
			t.Error("a builder made with WithCatalog(nil) accepted a field")
		}
		break
	}
	if _, err := gdv.NewReader(strings.NewReader(""), nilCat).Catalog(); !errors.Is(err, gdv.ErrInvalidOption) {
		t.Errorf("CatalogFrom: %v", err)
	}
}

func TestNewHeaderAndFileWriterWithoutACatalogUseTheBuiltInDescription(t *testing.T) {
	t.Parallel()
	hs, err := gdv.NewHeader("")
	if err != nil || len(hs) == 0 {
		t.Fatalf("NewHeader: %d builders, %v", len(hs), err)
	}
	var out bytes.Buffer
	fw := gdv.NewFileWriter(&out)
	if err := fw.Begin(hs); err != nil {
		t.Fatalf("Begin: %v", err)
	}
	if _, err := gdv.NewReader(strings.NewReader("")).Catalog(); err != nil {
		t.Errorf("CatalogFrom: %v", err)
	}
}

// WithLineEnding is an option of the FileWriter. Everything else that takes options refuses it with
// ErrInvalidOption instead of ignoring it, so a caller who passes it to a Reader does not think
// the reader obeys.
func TestWithLineEndingIsRefusedWhereItHasNoMeaning(t *testing.T) {
	t.Parallel()
	opt := gdv.WithLineEnding(gdv.LF)
	for _, err := range gdv.NewReader(strings.NewReader(""), opt).Records() {
		if !errors.Is(err, gdv.ErrInvalidOption) {
			t.Errorf("Reader: %v, want ErrInvalidOption", err)
		}
	}
	if _, err := gdv.NewReader(strings.NewReader(""), opt).Catalog(); !errors.Is(err, gdv.ErrInvalidOption) {
		t.Errorf("Reader.Catalog: %v, want ErrInvalidOption", err)
	}
	if _, err := gdv.NewHeader("", opt); !errors.Is(err, gdv.ErrInvalidOption) {
		t.Errorf("NewHeader: %v, want ErrInvalidOption", err)
	}
	c, err := catalog.Default()
	if err != nil {
		t.Fatal(err)
	}
	var layout *catalog.Layout
	for layout = range c.Layouts() {
		break
	}
	b := gdv.NewRecordBuilder(layout, opt)
	for f := range layout.Fields() {
		if err := b.SetText(f, "x"); err == nil {
			t.Error("a builder made with WithLineEnding accepted a field")
		}
		break
	}
	hs, err := gdv.NewHeader("")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := gdv.NewFileWriter(&out, opt).Begin(hs); err != nil {
		t.Errorf("FileWriter with WithLineEnding: %v", err)
	}
}

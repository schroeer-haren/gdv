// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

func miniCat(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := miniCatalog()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// otherCatalog differs from the mini catalog in one field name, nothing else.
func otherCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{
		RecordType: "9999", Part: "1", PartPos: catalog.NoPartNumber,
		Fields: []catalog.Field{{Name: "Count", Pos: 5, Len: 6, Kind: catalog.Numeric}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func fakeFiles(a, b string) func(*catalog.Catalog) ([]File, error) {
	return func(*catalog.Catalog) ([]File, error) {
		return []File{{Name: "lines/010.gdv", Data: []byte(a)}, {Name: "broken/x.gdv", Data: []byte(b)}}, nil
	}
}

// The hash of a catalog is the same for the same content and differs for another, and the
// manifest keeps every name with the hash of its bytes in a form that reads back.
func TestManifestRoundTripsAndHashesTheCatalog(t *testing.T) {
	h1, err := CatalogHash(miniCat(t))
	if err != nil {
		t.Fatal(err)
	}
	h2, _ := CatalogHash(miniCat(t))
	h3, _ := CatalogHash(otherCatalog(t))
	if h1 != h2 || h1 == h3 || len(h1) != 64 {
		t.Errorf("hashes %q %q %q", h1, h2, h3)
	}
	files, _ := fakeFiles("one", "two")(nil)
	text := Manifest(h1, files)
	gotCatalog, hashes, err := ParseManifest(text)
	if err != nil || gotCatalog != h1 || len(hashes) != 2 {
		t.Fatalf("parsed %q, %v, %v", gotCatalog, hashes, err)
	}
	if hashes["lines/010.gdv"] == hashes["broken/x.gdv"] || len(hashes["lines/010.gdv"]) != 64 {
		t.Errorf("hashes %v", hashes)
	}
	if bytes.Index(text, []byte("broken/x.gdv")) > bytes.Index(text, []byte("lines/010.gdv")) {
		t.Error("names are not sorted")
	}
}

// A manifest that is not ours is refused: no catalog line, a hash of the wrong size, a name that
// leaves the folder, twice the same name, or an unknown line.
func TestParseManifestRefusesWhatIsNotAManifest(t *testing.T) {
	good := strings.Repeat("a", 64)
	tests := map[string]string{
		"empty":           "",
		"no catalog line": good + "  lines/a.gdv\n",
		"short hash":      "catalog " + good + "\nabc  lines/a.gdv\n",
		"parent folder":   "catalog " + good + "\n" + good + "  ../a.gdv\n",
		"absolute":        "catalog " + good + "\n" + good + "  /etc/a.gdv\n",
		"no gdv":          "catalog " + good + "\n" + good + "  a.txt\n",
		"double slash":    "catalog " + good + "\n" + good + "  a//b.gdv\n",
		"dot":             "catalog " + good + "\n" + good + "  ./a.gdv\n",
		"duplicate":       "catalog " + good + "\n" + good + "  a.gdv\n" + good + "  a.gdv\n",
		"two catalogs":    "catalog " + good + "\ncatalog " + good + "\n",
		"uppercase hash":  "catalog " + strings.ToUpper(good) + "\n",
	}
	for name, text := range tests {
		if _, _, err := ParseManifest([]byte(text)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func writeFixtures(t *testing.T, cat *catalog.Catalog, a, b string) string {
	t.Helper()
	dir := t.TempDir()
	files, _ := fakeFiles(a, b)(cat)
	h, err := CatalogHash(cat)
	if err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, h, files); err != nil {
		t.Fatal(err)
	}
	return dir
}

// With the catalog present and the same one the files were made from, the files are regenerated
// and found identical.
func TestVerifyCurrentFilesWithTheCatalog(t *testing.T) {
	cat := miniCat(t)
	dir := writeFixtures(t, cat, "one", "two")
	out, err := Verify(dir, cat, fakeFiles("one", "two"))
	if err != nil || out != Regenerated {
		t.Errorf("outcome %v, error %v", out, err)
	}
}

// Without the catalog, regeneration is skipped, and the files are still checked against the
// manifest: a changed, a missing and an extra file fail it.
func TestVerifyWithoutTheCatalogSkipsRegenerationButChecksTheManifest(t *testing.T) {
	cat := miniCat(t)
	dir := writeFixtures(t, cat, "one", "two")
	if out, err := Verify(dir, nil, nil); err != nil || out != Skipped {
		t.Errorf("outcome %v, error %v", out, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lines", "010.gdv"), []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(dir, nil, nil); !errors.Is(err, ErrManifest) || !strings.Contains(err.Error(), "lines/010.gdv") {
		t.Errorf("a changed file: %v", err)
	}
	dir = writeFixtures(t, cat, "one", "two")
	if err := os.Remove(filepath.Join(dir, "broken", "x.gdv")); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(dir, nil, nil); !errors.Is(err, ErrManifest) {
		t.Errorf("a missing file: %v", err)
	}
	dir = writeFixtures(t, cat, "one", "two")
	if err := os.WriteFile(filepath.Join(dir, "extra.gdv"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(dir, nil, nil); !errors.Is(err, ErrManifest) || !strings.Contains(err.Error(), "extra.gdv") {
		t.Errorf("an extra file: %v", err)
	}
}

// Another catalog than the one of the manifest says so and does not regenerate, and files that are
// consistent with their manifest but no longer what the generator makes are stale.
func TestVerifyNamesAnotherCatalogAndStaleFiles(t *testing.T) {
	dir := writeFixtures(t, miniCat(t), "one", "two")
	if _, err := Verify(dir, otherCatalog(t), fakeFiles("one", "two")); !errors.Is(err, ErrCatalogDiffers) {
		t.Errorf("another catalog: %v", err)
	}
	_, err := Verify(dir, miniCat(t), fakeFiles("one", "other"))
	if !errors.Is(err, ErrStale) || !strings.Contains(err.Error(), "broken/x.gdv") || strings.Contains(err.Error(), "lines/010.gdv") {
		t.Errorf("stale files: %v", err)
	}
	fewer := func(*catalog.Catalog) ([]File, error) {
		files, _ := fakeFiles("one", "two")(nil)
		return files[:1], nil
	}
	if _, err := Verify(dir, miniCat(t), fewer); !errors.Is(err, ErrStale) {
		t.Errorf("a generator that makes fewer files: %v", err)
	}
	if _, err := Verify(dir, miniCat(t), func(*catalog.Catalog) ([]File, error) { return nil, errors.New("boom") }); err == nil || errors.Is(err, ErrStale) {
		t.Errorf("a failing generator: %v", err)
	}
}

// Write replaces the files of an earlier run: one the generator no longer makes is removed.
func TestWriteRemovesFilesTheGeneratorNoLongerMakes(t *testing.T) {
	cat := miniCat(t)
	dir := writeFixtures(t, cat, "one", "two")
	h, _ := CatalogHash(cat)
	if err := Write(dir, h, []File{{Name: "lines/010.gdv", Data: []byte("only")}}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "broken", "x.gdv")); !os.IsNotExist(err) {
		t.Errorf("the old file is still there: %v", err)
	}
	if _, err := Verify(dir, nil, nil); err != nil {
		t.Errorf("after the rewrite: %v", err)
	}
}

// What cannot be done is an error, not a panic or a partial set: a folder that is a file, a folder
// without a manifest, and a manifest that is damaged.
func TestWriteAndVerifyReportWhatCannotBeDone(t *testing.T) {
	cat := miniCat(t)
	h, _ := CatalogHash(cat)
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	files, _ := fakeFiles("one", "two")(cat)
	if err := Write(filepath.Join(blocker, "inside"), h, files); err == nil {
		t.Error("a folder below a file")
	}
	if _, err := Verify(t.TempDir(), cat, fakeFiles("one", "two")); err == nil {
		t.Error("a folder without a manifest")
	}
	dir := writeFixtures(t, cat, "one", "two")
	if err := os.WriteFile(filepath.Join(dir, ManifestName), []byte("garbage\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(dir, cat, fakeFiles("one", "two")); err == nil {
		t.Error("a damaged manifest")
	}
	if err := Write(blocker, h, files); err == nil {
		t.Error("a folder that is a file")
	}
}

// A Filler whose builder refuses the text (an unknown character set) reports the refusal and the
// fields it has set so far.
func TestFillReportsARefusalOfTheBuilder(t *testing.T) {
	c, l := miniLayout(t)
	b := gdv.NewRecordBuilder(l, gdv.WithEncoding(gdv.Encoding(99)))
	if _, err := NewFiller(c, 100).Fill(NewStream("refused"), b, tCommon); !errors.Is(err, gdv.ErrEncoding) {
		t.Errorf("%v, want ErrEncoding", err)
	}
	if _, err := NewFiller(c, 100).Fill(NewStream("none"), &gdv.RecordBuilder{}, tCommon); !errors.Is(err, gdv.ErrNoLayout) {
		t.Errorf("a zero builder: %v, want ErrNoLayout", err)
	}
}

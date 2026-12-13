// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

// runCommand runs the command with the real files and returns what it wrote.
func runCommand(t *testing.T, pages string, extra ...string) (to, stdout string) {
	t.Helper()
	to = filepath.Join(t.TempDir(), "catalog.gdv")
	args := append([]string{"-to", to, "-html", pages}, extra...)
	code, out, errOut := invoke(t, nil, args...)
	if code != 0 {
		t.Fatalf("exit status %d; stderr: %s", code, errOut)
	}
	return to, out
}

// unpacked returns the JSON inside a catalog file.
func unpacked(t *testing.T, path string) []byte {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRealRunWritesACatalogThatLoadsAndIsTheSameEveryTime(t *testing.T) {
	o := realOfficial(t)
	first, out := runCommand(t, o.pages)
	second, _ := runCommand(t, o.pages)
	if a, b := unpacked(t, first), unpacked(t, second); !bytes.Equal(a, b) {
		t.Errorf("two runs wrote different catalogs (%d and %d bytes unpacked)", len(a), len(b))
	}
	if st, err := os.Stat(first); err != nil || st.Mode().Perm() != 0o644 {
		t.Errorf("catalog file: %v, %v; want mode 0644 (a temporary file is created 0600)", st, err)
	}
	f, err := os.Open(first)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	c, err := catalog.Load(f)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(slices.Collect(c.Layouts())); n != 232 {
		t.Errorf("the catalog has %d layouts, want 232", n)
	}
	for _, want := range []string{"232 layouts", "5628 fields", "204 tables", "90 lines of business", "1 releases", "115 header slots"} {
		if !strings.Contains(out, want) {
			t.Errorf("stdout = %q, want it to say %q", out, want)
		}
	}
	// the same catalog read back and saved again is the same catalog
	var again bytes.Buffer
	if err := c.Save(&again); err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(&again)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(zr)
	if !bytes.Equal(b, unpacked(t, first)) {
		t.Error("Load then Save changed the catalog")
	}
}

// copyPages copies the pages so that a test can damage one.
func copyPages(t *testing.T, from string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(from)); err != nil {
		t.Fatal(err)
	}
	return dir
}

// edit replaces text in a page of the copy and fails if the old text is not
// there exactly once: an edit that silently did nothing proves nothing.
func edit(t *testing.T, dir, page, old, replacement string) {
	t.Helper()
	path := filepath.Join(dir, page)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if n := bytes.Count(b, []byte(old)); n != 1 {
		t.Fatalf("%s holds %q %d times, want once", page, old, n)
	}
	if err := os.WriteFile(path, bytes.Replace(b, []byte(old), []byte(replacement), 1), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Criterion 6, end to end: a supplement whose evidence is gone from the pages
// stops the build and names the supplement. (The row per supplement is in
// internal/gdvdesc; here the real pages, the command and its exit status.)
func TestRealRunFailsWhenASupplementLosesItsEvidence(t *testing.T) {
	o := realOfficial(t)
	pages := copyPages(t, o.pages)
	// S4: the constant "X" that tells part 2 of 0221.030 from the others
	edit(t, pages, "ds0221.030.htm", `"X"`, `"Y"`)
	to := filepath.Join(t.TempDir(), "catalog.gdv")
	code, _, stderr := invoke(t, nil, "-to", to, "-html", pages)
	if code != 1 || !strings.Contains(stderr, "S4") {
		t.Errorf("exit status %d, stderr %q; want 1 naming S4", code, stderr)
	}
	if _, err := os.Stat(to); err == nil {
		t.Error("a catalog was written")
	}
}

// A catalog that cannot be put in place leaves no file behind, neither the
// target nor the temporary one next to it.
func TestRealRunLeavesNoTemporaryFileWhenTheTargetCannotBeReplaced(t *testing.T) {
	o := realOfficial(t)
	dir := t.TempDir()
	to := filepath.Join(dir, "catalog.gdv")
	if err := os.Mkdir(to, 0o700); err != nil { // a directory cannot be replaced by a file
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(to, "keep"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := invoke(t, nil, "-to", to, "-html", o.pages)
	if code != 1 || !strings.Contains(stderr, to) {
		t.Errorf("exit status %d, stderr %q; want 1 naming the target", code, stderr)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "catalog.gdv" {
		t.Errorf("the directory holds %d entries after the failure, want only the target", len(entries))
	}
}

// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/fixture"
)

func runWith(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

// Wrong usage is 2, help is 0 and prints the usage.
func TestRunUsage(t *testing.T) {
	if code, _, stderr := runWith(t, "-nope"); code != 2 || !strings.Contains(stderr, "Usage") {
		t.Errorf("unknown flag: %d, %q", code, stderr)
	}
	if code, _, stderr := runWith(t, "extra"); code != 2 || !strings.Contains(stderr, "wrong usage") {
		t.Errorf("an argument: %d, %q", code, stderr)
	}
	if code, stdout, _ := runWith(t, "-h"); code != 0 || !strings.Contains(stdout, "-check") {
		t.Errorf("help: %d, %q", code, stdout)
	}
}

// The command writes the fixtures, finds them current, and finds a changed file and a missing manifest.
func TestRunWritesAndChecksTheFixtures(t *testing.T) {
	out := filepath.Join(t.TempDir(), "fixtures")
	code, stdout, stderr := runWith(t, "-out", out)
	if code != 0 || !strings.Contains(stdout, "60 files") {
		t.Fatalf("write: %d, %q, %q", code, stdout, stderr)
	}
	if code, _, stderr := runWith(t, "-out", out, "-check"); code != 0 {
		t.Fatalf("check of fresh files: %d, %q", code, stderr)
	}
	if err := os.WriteFile(filepath.Join(out, "mixed.gdv"), []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := runWith(t, "-out", out, "-check"); code != 1 || !strings.Contains(stderr, "mixed.gdv") {
		t.Errorf("check of a changed file: %d, %q", code, stderr)
	}
	if code, _, _ := runWith(t, "-out", filepath.Join(t.TempDir(), "none"), "-check"); code != 1 {
		t.Errorf("check without a manifest: %d", code)
	}
}

// The fixtures in the repository are what the generator makes from the built-in description, byte for byte.
func TestCommittedFixturesAreCurrent(t *testing.T) {
	cat, err := catalog.Default()
	if err != nil {
		t.Fatal(err)
	}
	committed := filepath.Join("..", "..", "..", "testdata", "fixtures")
	generate := func(c *catalog.Catalog) ([]fixture.File, error) { return (&fixture.Gen{Cat: c}).All() }
	if _, err := fixture.Verify(committed, cat, generate); err != nil {
		t.Fatal(err)
	}
}

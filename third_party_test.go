// SPDX-License-Identifier: MIT

package gdv_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
)

// thirdPartyDir holds the few third-party files that may be in the repository: each below a folder of its source with LICENSE
// and SOURCE (the rules are in docs/edge-cases.md, "Third-party files"). Everything else of other projects is only linked in
// scripts/sources.tsv and read from the cache.
const thirdPartyDir = "testdata/third_party"

// committedThirdParty lists the data files below thirdPartyDir: every file that is not LICENSE or SOURCE.
func committedThirdParty(t *testing.T) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(thirdPartyDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && d.Name() != "LICENSE" && d.Name() != "SOURCE" {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	return files
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// A committed file is read without an error and written back byte for byte, with the small catalog of the tests: it needs no cache.
// The one there is no GDV record and has no layout.
func TestThirdPartyCommittedFilesAreReadWrittenBackAndLeftWithoutLayout(t *testing.T) {
	files := committedThirdParty(t)
	if len(files) == 0 {
		t.Fatalf("no file below %s: the test would prove nothing", thirdPartyDir)
	}
	for _, p := range files {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		w := gdv.NewWriter(&out)
		records := 0
		for r, err := range gdv.NewReader(bytes.NewReader(data), gdv.WithCatalog(choiceCatalog(t))).Records() {
			if err != nil {
				t.Fatalf("%s: %v", p, err)
			}
			records++
			if r.Layout() != nil {
				t.Errorf("%s: record %d has a layout", p, records)
			}
			if err := w.Write(r); err != nil {
				t.Fatalf("%s: %v", p, err)
			}
		}
		if records != 1 {
			t.Errorf("%s: %d records, want 1", p, records)
		}
		if !bytes.Equal(out.Bytes(), data) {
			t.Errorf("%s: written back %d bytes, not the %d bytes read", p, out.Len(), len(data))
		}
	}
}

// Every committed file has the license text of its source and its provenance next to it; the provenance names the file with its
// hash, and the hash is one of the manifest (the same file is fetched by ./dev.sh catalog and read from the cache too).
func TestThirdPartyCommittedFilesCarryLicenseAndProvenance(t *testing.T) {
	inManifest := map[string]bool{}
	for _, r := range thirdPartyRows(t) {
		inManifest[r.sha] = true
	}
	for _, p := range committedThirdParty(t) {
		dir := filepath.Dir(p)
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		license, err := os.ReadFile(filepath.Join(dir, "LICENSE"))
		if err != nil || !strings.Contains(string(license), "Copyright") {
			t.Errorf("%s: no LICENSE with a copyright line in %s (%v)", p, dir, err)
		}
		source, err := os.ReadFile(filepath.Join(dir, "SOURCE"))
		if err != nil {
			t.Errorf("%s: no SOURCE in %s: %v", p, dir, err)
			continue
		}
		for _, want := range []string{filepath.Base(p), "https://", "License:", "SHA-256:   " + sha256Hex(data)} {
			if !strings.Contains(string(source), want) {
				t.Errorf("%s: SOURCE does not say %q", p, want)
			}
		}
		if !inManifest[sha256Hex(data)] {
			t.Errorf("%s: its hash is not in a row of kind third-party of scripts/sources.tsv", p)
		}
	}
}

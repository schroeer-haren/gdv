// SPDX-License-Identifier: MIT

package check_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/check"
	"github.com/schroeer-haren/gdv/internal/leakscan"
)

// The tests that need the official description read the catalog of the cache (./dev.sh catalog-build): they are
// skipped visibly without it, and fail with GDV_REQUIRE=1, which ./dev.sh check sets.

func cacheDir() string {
	if dir := os.Getenv("GDV_DATA"); dir != "" {
		return dir
	}
	return filepath.Join(os.Getenv("HOME"), ".cache", "gdv")
}

func realCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := catalog.Default()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// fixtureFiles returns the committed fixtures below folder (relative to testdata/fixtures), sorted by name.
func fixtureFiles(t *testing.T, folder string) map[string][]byte {
	t.Helper()
	dir := filepath.Join("..", "testdata", "fixtures", folder)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]byte{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".gdv") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		out[e.Name()] = data
	}
	if len(out) == 0 {
		t.Fatalf("no fixture below %s: the test would prove nothing", dir)
	}
	return out
}

// A finding holds no byte of a file: printed with any verb or marshaled, over every fixture, sample and
// third-party file, it quotes no word of them. Counts only are logged.
func TestRealFindingsQuoteNoWordOfAnyFile(t *testing.T) {
	t.Parallel()
	c := realCatalog(t)
	skip := leakscan.CatalogWords(c)
	types := leakscan.CatalogTypes(c)
	for _, w := range leakscan.Vocabulary {
		skip[w] = true
	}
	files := leakscan.Corpus(t, "..", cacheDir())
	words, findings := 0, 0
	for _, p := range files {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		cands := leakscan.Candidates(data, skip)
		for w := range leakscan.TypeCandidates(data, types) {
			cands[w] = true
		}
		words += len(cands)
		var out strings.Builder
		for f, err := range check.File(bytes.NewReader(data), gdv.WithCatalog(orZero(c))) {
			if err != nil {
				t.Fatal(err)
			}
			findings++
			js, err := json.Marshal(f)
			if err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&out, "%v %+v %#v %s\n", f, f, f, js)
		}
		if n := leakscan.Leaked(cands, out.String()); n > 0 {
			t.Errorf("%s: the findings quote %d words of the file", filepath.Base(p), n) // counts only
		}
	}
	t.Logf("%d files, %d words looked for, %d findings", len(files), words, findings)
	if len(files) < 80 || words < 5000 || findings < 1000 {
		t.Errorf("%d files, %d words, %d findings: the scan would prove little", len(files), words, findings)
	}
}

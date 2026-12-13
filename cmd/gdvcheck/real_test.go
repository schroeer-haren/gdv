// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/leakscan"
)

// The tests that need the official description or the files of other projects read the cache (./dev.sh catalog,
// catalog-build): they are skipped visibly without it, and fail with GDV_REQUIRE=1, which ./dev.sh check sets.

func cacheDir() string {
	if dir := os.Getenv("GDV_DATA"); dir != "" {
		return dir
	}
	return filepath.Join(os.Getenv("HOME"), ".cache", "gdv")
}

// No output of the command, over every fixture, sample and third-party file, in both formats with everything
// shown, quotes a word of the file. Counts only are logged.
func TestRealOutputQuotesNoWordOfAnyFile(t *testing.T) {
	t.Parallel()
	leakscan.Need(t, filepath.Join(cacheDir(), "source", "musterdatei_041222.txt"))
	cat, err := catalog.Default()
	if err != nil {
		t.Fatal(err)
	}
	skip := leakscan.CatalogWords(cat)
	types := leakscan.CatalogTypes(cat)
	for _, w := range leakscan.Vocabulary {
		skip[w] = true
	}
	files := leakscan.Corpus(t, filepath.Join("..", ".."), cacheDir())
	words, lines := 0, 0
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
		for _, format := range []string{"text", "json"} {
			opts, err := parseArgs([]string{"-format", format, "-all", "-info", p})
			if err != nil {
				t.Fatal(err)
			}
			var out, errOut strings.Builder
			if code := execute(opts, cat, strings.NewReader(""), &out, &errOut); code == 2 {
				t.Errorf("%s (%s): exit 2, %q", filepath.Base(p), format, errOut.String())
				continue
			}
			lines += strings.Count(out.String(), "\n")
			if n := leakscan.Leaked(cands, out.String()+errOut.String()); n > 0 {
				t.Errorf("%s (%s): the output quotes %d words of the file", filepath.Base(p), format, n) // counts only
			}
		}
	}
	t.Logf("%d files, %d words of 4 or more characters looked for, %d lines of output", len(files), words, lines)
	if len(files) < 80 || words < 5000 {
		t.Errorf("%d files and %d words: the scan would prove little", len(files), words)
	}
}

// The fixture that is a valid file saved as UTF-8 has errors as ISO-8859-1 and none as UTF-8.
func TestUTF8FixtureIsCheckedWithTheEncodingOfTheFile(t *testing.T) {
	t.Parallel()
	p := filepath.Join("..", "..", "testdata", "fixtures", "framing", "utf8.gdv")
	env := func(string) string { return "" }
	if code, _, _ := runWith(t, env, nil, p); code != 1 {
		t.Errorf("as ISO-8859-1: exit %d, want 1", code)
	}
	if code, stdout, _ := runWith(t, env, nil, "-encoding", "utf8", p); code != 0 {
		t.Errorf("as UTF-8: exit %d\n%s", code, stdout)
	}
}

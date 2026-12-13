// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/portfolio"
)

// committedDir is the folder of the fixtures of the repository.
var committedDir = filepath.Join("..", "..", "testdata", "fixtures")

// errSkipped says that the regeneration could not be checked because there is no catalog.
var errSkipped = errors.New("regeneration skipped: no catalog")

// checkCommitted is what `./dev.sh check` runs on the fixtures: the files must match their manifest; with
// the catalog they must be what the generator makes from it; without it the regeneration is
// skipped, and an error if the catalog is required (GDV_REQUIRE=1).
func checkCommitted(dir string, cat *catalog.Catalog, require bool, generate Generate) error {
	out, err := Verify(dir, cat, generate)
	switch {
	case err != nil:
		return err
	case out == Skipped && require:
		return errors.New("the catalog is missing and GDV_REQUIRE=1 (./dev.sh catalog-build)")
	case out == Skipped:
		return errSkipped
	}
	return nil
}

// The three ways check verifies the fixtures: with the catalog the files are regenerated and must
// be identical; without it regeneration is skipped, visibly; with GDV_REQUIRE=1 the skip is an error.
// In every case a file that does not match the manifest fails.
func TestCheckCommittedHasThreePaths(t *testing.T) {
	cat := miniCat(t)
	dir := writeFixtures(t, cat, "one", "two")
	gen := fakeFiles("one", "two")
	if err := checkCommitted(dir, cat, true, gen); err != nil {
		t.Errorf("the catalog is there: %v", err)
	}
	if err := checkCommitted(dir, nil, false, nil); !errors.Is(err, errSkipped) {
		t.Errorf("no catalog, not required: %v, want the skip", err)
	}
	if err := checkCommitted(dir, nil, true, nil); err == nil || errors.Is(err, errSkipped) || !strings.Contains(err.Error(), "GDV_REQUIRE") {
		t.Errorf("no catalog, required: %v, want an error that names the variable", err)
	}
	if err := checkCommitted(dir, cat, true, fakeFiles("one", "changed")); !errors.Is(err, ErrStale) {
		t.Errorf("the generator changed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lines", "010.gdv"), []byte("edited"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, require := range []bool{false, true} {
		if err := checkCommitted(dir, nil, require, nil); !errors.Is(err, ErrManifest) {
			t.Errorf("an edited file without the catalog (required %v): %v", require, err)
		}
	}
}

// What the packages of the committed files are: how many, and how many contracts and transactions in
// all of them. Written by hand, the same for every fixture of a kind; the broken files have theirs in
// brokenWants. It needs no catalog: the grouping reads the bytes every record shares.
type committedWant struct{ packages, contracts, transactions int }

func wantOf(name string) (committedWant, bool) {
	switch {
	case strings.HasPrefix(name, "lines/"):
		return committedWant{1, 3, 0}, true
	case strings.HasPrefix(name, "releases/"):
		return committedWant{1, 2, 0}, true
	case strings.HasPrefix(name, "framing/"), name == "claims-collection.gdv", name == "common.gdv", name == "mime.gdv":
		return committedWant{1, 1, 0}, true
	}
	return map[string]committedWant{
		"mixed.gdv":       {2, 2, 0},
		"application.gdv": {1, 0, 2},
		"statement.gdv":   {1, 0, 0},
		"groups.gdv":      {1, 10, 0},
	}[name], strings.HasSuffix(name, ".gdv")
}

func committedFiles(t *testing.T) map[string][]byte {
	t.Helper()
	names, err := listFixtures(committedDir)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]byte{}
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(committedDir, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		out[name] = data
	}
	return out
}

// Every committed file, with no catalog at all, reads and writes back byte for byte, and groups into
// the packages, contracts and transactions its kind has: the files are the repository's own test
// data on every machine, with or without the description.
func TestCommittedFixturesRoundTripAndGroupWithoutACatalog(t *testing.T) {
	files := committedFiles(t)
	if len(files) != fixtureCount {
		t.Fatalf("%d committed files, want %d (./dev.sh fixtures)", len(files), fixtureCount)
	}
	total := 0
	for name, data := range files {
		total += len(data)
		t.Run(name, func(t *testing.T) {
			var records []*gdv.Record
			for r, err := range gdv.NewReader(bytes.NewReader(data), gdv.WithCatalog(new(catalog.Catalog))).Records() {
				if err != nil {
					t.Fatal(err)
				}
				records = append(records, r)
			}
			var again bytes.Buffer
			w := gdv.NewWriter(&again)
			for _, r := range records {
				if err := w.Write(r); err != nil {
					t.Fatal(err)
				}
			}
			if !bytes.Equal(again.Bytes(), data) {
				t.Error("the Writer does not give the file back")
			}
			var packages []*portfolio.Package
			for p, err := range portfolio.Packages(func(yield func(*gdv.Record, error) bool) {
				for _, r := range records {
					if !yield(r, nil) {
						return
					}
				}
			}) {
				if err != nil {
					t.Fatal(err)
				}
				packages = append(packages, p)
			}
			got, issues := committedWant{packages: len(packages)}, map[string]int{}
			for _, p := range packages {
				got.contracts += len(p.Contracts())
				got.transactions += len(p.Transactions())
				for _, is := range p.Issues() {
					issues[is.Kind.String()]++
				}
			}
			if strings.HasPrefix(name, "broken/") {
				w := brokenWants[strings.TrimSuffix(strings.TrimPrefix(name, "broken/"), ".gdv")]
				if got.packages != w.packages || got.contracts != w.contracts || !maps.Equal(issues, orEmpty(w.packageIssues)) {
					t.Errorf("%d packages, %d contracts, issues %v; want %d, %d, %v", got.packages, got.contracts, issues, w.packages, w.contracts, w.packageIssues)
				}
				return
			}
			want, ok := wantOf(name)
			if !ok || got != want || len(issues) != 0 {
				t.Errorf("%+v, issues %v; want %+v and none", got, issues, want)
			}
		})
	}
	t.Logf("%d files, %d bytes", len(files), total)
	if total >= fixtureMaxBytes {
		t.Errorf("%d bytes, the limit is %d", total, fixtureMaxBytes)
	}
}

// The committed fixtures hold data only: every byte is printable text of ISO-8859-1 or a line
// ending, a byte order mark, an end-of-file character or the NUL of the broken file, and no file has
// a field name or a line of description in it (a word of the catalog's names never appears).
func TestCommittedFixturesHoldNoFieldNames(t *testing.T) {
	cat, err := realCatalog()
	if err != nil {
		t.Skipf("catalog.gdv is missing: %v", err)
	}
	names := map[string]bool{}
	for l := range cat.Layouts() {
		for f := range l.Fields() {
			if len(f.Name) >= 8 && !f.Filler {
				names[f.Name] = true
			}
		}
	}
	for file, data := range committedFiles(t) {
		for name := range names {
			if bytes.Contains(data, []byte(name)) {
				t.Errorf("%s holds a field name of %d characters", file, len(name))
			}
		}
	}
}

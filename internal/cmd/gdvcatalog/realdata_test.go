// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
	"github.com/schroeer-haren/gdv/internal/gdvhtml"
)

// The tests that read the official files ("mandatory tests") need what ./dev.sh catalog keeps in the cache. Without it they are
// skipped visibly; with GDV_REQUIRE=1 (which ./dev.sh check sets when the cache
// is complete) a missing file is a failure. Nothing of the files is copied
// into the repository, and no test prints their content, only counts.

// prerequisite says what a test does when path is missing: "" if it is there,
// "fail" with GDV_REQUIRE=1, else "skip".
func prerequisite(getenv func(string) string, path string) string {
	if _, err := os.Stat(path); err == nil {
		return ""
	}
	if getenv("GDV_REQUIRE") == "1" {
		return "fail"
	}
	return "skip"
}

// dataDir is the data folder of ./dev.sh: GDV_DATA, else ~/.cache/gdv.
func dataDir(getenv func(string) string) string {
	if d := getenv("GDV_DATA"); d != "" {
		return d
	}
	return filepath.Join(getenv("HOME"), ".cache", "gdv")
}

// cached returns a file of the cache, relative to its source folder, or skips
// or fails the test.
func cached(tb testing.TB, rel string) string {
	tb.Helper()
	path := filepath.Join(dataDir(os.Getenv), "source", rel)
	switch prerequisite(os.Getenv, path) {
	case "fail":
		tb.Fatalf("%s is missing (./dev.sh catalog) and GDV_REQUIRE=1", rel)
	case "skip":
		tb.Skipf("%s is missing (./dev.sh catalog)", rel)
	}
	return path
}

func TestAMissingOfficialFileFailsWithRequireAndSkipsWithout(t *testing.T) {
	present := filepath.Join(t.TempDir(), "present")
	if err := os.WriteFile(present, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "missing")
	for _, c := range []struct {
		name    string
		env     map[string]string
		path    string
		want    string
		comment string
	}{
		{"there", map[string]string{"GDV_REQUIRE": "1"}, present, "", "a present file never fails"},
		{"missing, required", map[string]string{"GDV_REQUIRE": "1"}, missing, "fail", "the check run must not pass without the files"},
		{"missing, not required", nil, missing, "skip", "a fresh clone still runs the other tests"},
		{"missing, required with another value", map[string]string{"GDV_REQUIRE": "0"}, missing, "skip", "only 1 requires"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := prerequisite(func(k string) string { return c.env[k] }, c.path); got != c.want {
				t.Errorf("prerequisite = %q, want %q (%s)", got, c.want, c.comment)
			}
		})
	}
	if got := dataDir(func(k string) string { return map[string]string{"GDV_DATA": "/data", "HOME": "/home/x"}[k] }); got != "/data" {
		t.Errorf("dataDir with GDV_DATA = %q", got)
	}
	if got := dataDir(func(k string) string { return map[string]string{"HOME": "/home/x"}[k] }); got != filepath.FromSlash("/home/x/.cache/gdv") {
		t.Errorf("dataDir without GDV_DATA = %q", got)
	}
}

// official is everything built once from the real files: the description of
// the pages, the catalog data and the catalog made of it.
type official struct {
	pages   string // the directory of the pages
	desc    gdvdesc.Description
	data    catalog.Data
	catalog *catalog.Catalog
}

var (
	officialOnce sync.Once
	officialVal  official
	officialErr  error
)

// realOfficial reads the real pages once for all tests; the
// tests do not change what it returns.
func realOfficial(t *testing.T) *official {
	t.Helper()
	pages := filepath.Dir(cached(t, "rel2023/samenue.html"))
	officialOnce.Do(func() {
		o := official{pages: pages}
		if o.desc, officialErr = gdvhtml.Read(os.DirFS(pages)); officialErr != nil {
			return
		}
		if o.data, officialErr = gdvdesc.Build(o.desc); officialErr != nil {
			return
		}
		if o.catalog, officialErr = catalog.New(o.data); officialErr != nil {
			return
		}
		officialVal = o
	})
	if officialErr != nil {
		t.Fatal(officialErr)
	}
	return &officialVal
}

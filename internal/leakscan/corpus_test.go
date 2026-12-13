// SPDX-License-Identifier: MIT

package leakscan_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/internal/leakscan"
)

// fakeTB records how a helper ends a test: Skipf and Fatalf stop the goroutine the way the real ones do.
type fakeTB struct {
	testing.TB
	skipped, failed bool
}

func (f *fakeTB) Helper() {}
func (f *fakeTB) Skipf(string, ...any) {
	f.skipped = true
	runtime.Goexit()
}

func (f *fakeTB) Fatalf(string, ...any) {
	f.failed = true
	runtime.Goexit()
}

func (f *fakeTB) Fatal(...any) {
	f.failed = true
	runtime.Goexit()
}

// run calls fn in a goroutine of its own, so that Goexit ends only that.
func run(fn func()) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()
	<-done
}

func TestNeedSkipsWithoutAFileAndFailsWhenRequired(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "gone")
	for _, row := range []struct {
		require string
		skipped bool
	}{{"", true}, {"1", false}} {
		t.Setenv("GDV_REQUIRE", row.require)
		f := &fakeTB{}
		run(func() { leakscan.Need(f, missing) })
		if f.skipped != row.skipped || f.failed == row.skipped {
			t.Errorf("GDV_REQUIRE=%q: skipped %v, failed %v", row.require, f.skipped, f.failed)
		}
	}
	p := filepath.Join(t.TempDir(), "here")
	if err := os.WriteFile(p, []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := leakscan.Need(t, p); string(got) != "abc" {
		t.Errorf("Need = %q", got)
	}
}

// A repository tree whose manifest names too few third-party files, or whose files are not in the cache, is no
// corpus: the scan would prove little.
func TestCorpusNeedsTheManifestAndTheFiles(t *testing.T) {
	repo, cache := t.TempDir(), t.TempDir()
	mk := func(p, content string) {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	mk(filepath.Join(repo, "testdata", "fixtures", "a.gdv"), "x")
	mk(filepath.Join(repo, "testdata", "fixtures", "note.txt"), "x")
	mk(filepath.Join(cache, "source", "musterdatei_041222.txt"), "x")
	mk(filepath.Join(cache, "source", "musterdatei_kfzantrag.txt"), "x")
	var rows []string
	for i := range 3 {
		target := filepath.Join("extern", "f"+string(rune('a'+i)))
		mk(filepath.Join(cache, target), "x")
		rows = append(rows, "u\tsha\t"+target+"\tthird-party\tlicense")
	}
	rows = append(rows, "# comment", "u\tsha\tother\tcatalog\tx", "short")
	mk(filepath.Join(repo, "scripts", "sources.tsv"), strings.Join(rows, "\n"))
	t.Setenv("GDV_REQUIRE", "1")
	f := &fakeTB{}
	run(func() { leakscan.Corpus(f, repo, cache) })
	if !f.failed {
		t.Error("three third-party files were enough")
	}
}

// Over the real tree the corpus has what the scans need.
func TestRealCorpusHasFixturesSamplesAndThirdPartyFiles(t *testing.T) {
	paths := leakscan.Corpus(t, filepath.Join("..", ".."), filepath.Join(os.Getenv("HOME"), ".cache", "gdv"))
	if len(paths) < 80 {
		t.Errorf("%d files", len(paths))
	}
}

func TestCorpusFailsWithoutTheFixtureFolder(t *testing.T) {
	f := &fakeTB{}
	run(func() { leakscan.Corpus(f, t.TempDir(), t.TempDir()) })
	if !f.failed {
		t.Error("a repository without fixtures was a corpus")
	}
}

// A corpus whose sample files are not in the cache is skipped, and fails when the files are required.
func TestCorpusSkipsWithoutTheSampleFiles(t *testing.T) {
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, "testdata", "fixtures"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GDV_REQUIRE", "")
	f := &fakeTB{}
	run(func() { leakscan.Corpus(f, repo, t.TempDir()) })
	if !f.skipped {
		t.Errorf("skipped %v, failed %v", f.skipped, f.failed)
	}
}

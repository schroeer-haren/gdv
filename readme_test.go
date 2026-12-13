// SPDX-License-Identifier: MIT

package gdv_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
)

// quickStartModule writes the quick start of the README, a whole program between two
// markers, into a module in a new directory that uses this checkout, and returns it.
func quickStartModule(t *testing.T) string {
	t.Helper()
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(readme)
	_, rest, ok := strings.Cut(text, "<!-- quickstart:start -->\n```go\n")
	if !ok {
		t.Fatal("README.md has no quick start between the markers")
	}
	program, _, ok := strings.Cut(rest, "```\n<!-- quickstart:end -->")
	if !ok || !strings.Contains(program, "package main") {
		t.Fatal("the quick start is not a whole program")
	}
	root, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	gomod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	goVersion := ""
	for _, line := range strings.Split(string(gomod), "\n") {
		if v, ok := strings.CutPrefix(line, "go "); ok {
			goVersion = strings.TrimSpace(v)
		}
	}
	gosum, err := os.ReadFile("go.sum")
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	files := map[string]string{
		"main.go": program,
		"go.sum":  string(gosum),
		"go.mod": "module quickstart\n\ngo " + goVersion + "\n\nrequire github.com/schroeer-haren/gdv v0.0.0\n\n" +
			"replace github.com/schroeer-haren/gdv => " + root + "\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func goInQuickStart(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go %s of the README quick start: %v\n%s", args[0], err, out)
	}
}

// The quick start is built against this checkout, so it cannot stop compiling without the
// test failing.
func TestReadmeQuickStartBuilds(t *testing.T) {
	dir := quickStartModule(t)
	goInQuickStart(t, dir, "build", "-o", os.DevNull, ".")
	goInQuickStart(t, dir, "vet", ".")
}

// A program that stops on ordinary data is no quick start: it runs over every invented delivery
// of the repository and must end with status 0 (it once returned the error of a date in part 2
// and of an empty amount). Structure only: the output is counted, never compared.
func TestReadmeQuickStartRunsOnTheFixtures(t *testing.T) {
	dir := quickStartModule(t)
	bin := filepath.Join(dir, "quickstart")
	goInQuickStart(t, dir, "build", "-o", bin, ".")
	deliveries, err := filepath.Glob("testdata/fixtures/*.gdv")
	if err != nil {
		t.Fatal(err)
	}
	more, _ := filepath.Glob("testdata/fixtures/*/*.gdv") // every folder: releases, lines, framing, broken, anon
	deliveries = append(deliveries, more...)
	if len(deliveries) < 8 {
		t.Fatalf("only %d deliveries found", len(deliveries))
	}
	printed := 0
	for _, path := range deliveries {
		abs, err := filepath.Abs(path)
		if err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(dir, "delivery.gdv")
		_ = os.Remove(link)
		if err := os.Symlink(abs, link); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(bin)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Errorf("the quick start ends with an error on %s: %v\n%.200s", path, err, out)
		}
		got := printedRecords(string(out))
		if want := partOneContracts(t, abs); got != want {
			t.Errorf("%s: the quick start accounts for %d records, want the %d records 0200 of part 1 (printed or counted as skipped)", path, got, want)
		}
		printed += strings.Count(string(out), "\n")
	}
	if printed == 0 {
		t.Error("the quick start printed nothing for any delivery")
	}
}

// printedRecords counts the records the quick start accounts for: one line per printed record, and the
// number its last line gives for the skipped ones.
func printedRecords(out string) int {
	n := 0
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		fields := strings.Fields(line)
		switch {
		case len(fields) == 0:
		case strings.HasSuffix(line, "records without a usable start or premium"):
			skipped, _ := strconv.Atoi(fields[0])
			n += skipped
		default:
			n++
		}
	}
	return n
}

// partOneContracts counts the records 0200 of part 1 that have a layout: what the quick start is meant to read,
// and nothing of part 2, which has text where part 1 has a date.
func partOneContracts(t *testing.T, path string) int {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	n := 0
	for rec, err := range gdv.NewReader(f).Records() {
		if err != nil {
			t.Fatal(err)
		}
		if rec.RecordType() == "0200" && rec.Part() == "1" && rec.Layout() != nil {
			n++
		}
	}
	return n
}

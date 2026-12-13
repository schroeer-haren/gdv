// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// invoke runs the command with an environment of its own.
func invoke(t *testing.T, env map[string]string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = run(args, func(k string) string { return env[k] }, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestRunWithWrongUsageSaysHowAndExitsWith2(t *testing.T) {
	dir := t.TempDir()
	// every row names an existing pages directory, so that usage is the only
	// thing wrong: the command must not go on and fail somewhere else
	pages := t.TempDir()
	to := filepath.Join(dir, "c")
	for _, c := range []struct {
		name string
		args []string
	}{
		{"no arguments", nil},
		{"only flags that are no output", []string{"-html", pages}},
		{"unknown flag", []string{"-to", to, "-html", pages, "-verbose"}},
		{"flag without value", []string{"-html", pages, "-to"}},
		{"a file name nobody asked for", []string{"-to", to, "-html", pages, "pages"}},
		{"the output twice", []string{"-to", to, "-html", pages, "-to", filepath.Join(dir, "d")}},
		{"the version directory twice", []string{"-to", to, "-html", pages, "-versions", "a.pdf", "-versions", "b.pdf"}},
		{"the statements twice", []string{"-to", to, "-html", pages, "-statement", pages, "-statement", pages}},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, stdout, stderr := invoke(t, nil, c.args...)
			if code != 2 {
				t.Errorf("exit status = %d, want 2", code)
			}
			if !strings.Contains(stderr, "Usage: gdvcatalog -to <file>") {
				t.Errorf("stderr = %q, want the usage", stderr)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want nothing", stdout)
			}
			if entries, _ := os.ReadDir(dir); len(entries) != 0 {
				t.Errorf("the command left %d files behind", len(entries))
			}
		})
	}
}

func TestRunWithoutPagesFailsWithoutAFile(t *testing.T) {
	dir := t.TempDir()
	to := filepath.Join(dir, "catalog.gdv")
	empty := t.TempDir()
	for _, c := range []struct {
		name string
		env  map[string]string
		args []string
		want string // what the message names
	}{
		{"pages directory without pages", nil, []string{"-to", to, "-html", empty}, empty},
		{"pages directory that is not there", nil, []string{"-to", to, "-html", filepath.Join(dir, "missing")}, "missing"},
		{"default under GDV_DATA", map[string]string{"GDV_DATA": dir}, []string{"-to", to}, filepath.Join(dir, "source", "rel2023")},
		{"default under HOME", map[string]string{"HOME": dir}, []string{"-to", to}, filepath.Join(dir, ".cache", "gdv", "source", "rel2023")},
		{"version directory that is not there", nil, []string{"-to", to, "-html", empty, "-versions", filepath.Join(dir, "directory.pdf")}, "directory.pdf"},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, stdout, stderr := invoke(t, c.env, c.args...)
			if code != 1 {
				t.Errorf("exit status = %d, want 1; stderr %q", code, stderr)
			}
			if !strings.Contains(stderr, c.want) {
				t.Errorf("stderr = %q, want it to name %q", stderr, c.want)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want nothing", stdout)
			}
			if _, err := os.Stat(to); err == nil {
				t.Error("an output file was left behind")
			}
		})
	}
}

func TestRunHelpPrintsTheUsageAndSucceeds(t *testing.T) {
	code, stdout, stderr := invoke(t, nil, "-h")
	if code != 0 || !strings.Contains(stdout, "Usage: gdvcatalog -to <file>") || stderr != "" {
		t.Errorf("exit status %d, stdout %q, stderr %q; want 0 and the usage on stdout", code, stdout, stderr)
	}
}

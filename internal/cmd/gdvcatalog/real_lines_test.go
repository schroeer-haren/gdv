// SPDX-License-Identifier: MIT

package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// pdfText returns the text of the appendices PDF in a handbook package of the
// cache (rel2007_Handbuch_Anl.zip), made with pdftotext -layout.
func appendicesText(t *testing.T, name string) string {
	t.Helper()
	path := cached(t, name)
	if _, err := exec.LookPath("pdftotext"); err != nil {
		if os.Getenv("GDV_REQUIRE") == "1" {
			t.Fatalf("pdftotext is missing (poppler) and GDV_REQUIRE=1: %v", err)
		}
		t.Skipf("pdftotext is missing (poppler): %v", err)
	}
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = zr.Close() }()
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, "Anlagen_") && strings.HasSuffix(f.Name, ".pdf") {
			return pdfToText(t, f)
		}
	}
	t.Fatalf("%s holds no appendices PDF", name)
	return ""
}

// pdfToText converts a PDF of a package, read through a limit.
func pdfToText(t *testing.T, f *zip.File) string {
	t.Helper()
	rc, err := f.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rc.Close() }()
	var out bytes.Buffer
	cmd := exec.Command("pdftotext", "-layout", "-", "-")
	cmd.Stdin, cmd.Stdout = io.LimitReader(rc, 16<<20), &out
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// Real deliveries use the lines 041 (private liability) and 029 (other health
// insurance), which the directories of 2007 and 2009 list and those of 2013 and
// later do not. The older directories give them no group: the column "Gruppe"
// of their Anlage 1 is empty, so no official source says which records they
// use (that 041 means 040 and 029 means 020 is evidenced by real files only).
// The catalog therefore keeps them as lines without records, and never reads
// them with the fallback layouts.
func TestRealOlderDirectoriesListLines041And029WithoutAGroup(t *testing.T) {
	row := func(code, name string) *regexp.Regexp {
		return regexp.MustCompile(`(?m)^\s*` + code + `\s+` + name + `[^\n]*$`)
	}
	for _, rel := range []string{"rel2007_Handbuch_Anl.zip", "rel2009_Handbuch_Anl.zip"} {
		t.Run(rel, func(t *testing.T) {
			text := appendicesText(t, rel)
			for _, c := range []struct{ code, name string }{{"041", "Privathaftpflichtversicherung"}, {"029", "übrige und nicht aufgegliederte Krankenversicherung"}} {
				m := row(c.code, c.name).FindString(text)
				if m == "" {
					t.Fatalf("Anlage 1 of %s has no line %s", rel, c.code)
				}
				if strings.Contains(m, "Nutzung dieser Sparte") {
					t.Errorf("line %s of %s names a group", c.code, rel)
				}
			}
		})
	}
	// the directories of 2018 and 2023 do not list them
	for _, o := range []*official{realRelease2018(t), realOfficial(t)} {
		for _, l := range o.data.LinesOfBusiness {
			if l.Code == "041" || l.Code == "029" {
				t.Errorf("the directory of %s lists line %s", o.data.Releases[0].Date, l.Code)
			}
		}
	}
}

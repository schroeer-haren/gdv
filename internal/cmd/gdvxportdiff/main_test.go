// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

const recordLen = 256

// The records are put together byte by byte from the positions of the layouts below, never by the code under test.
func line(recordType string, at map[int]string, number byte) string {
	b := []byte(strings.Repeat(" ", recordLen))
	copy(b, recordType)
	for pos, s := range at {
		copy(b[pos-1:], s)
	}
	if number != 0 {
		b[recordLen-1] = number
	}
	return string(b)
}

func lines(ls ...string) string { return strings.Join(ls, "\n") + "\n" }

// env writes the toy catalog into a folder and returns the environment that finds it.
func env(t *testing.T) func(string) string {
	t.Helper()
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{
		{RecordType: "0001", Part: "1", PartPos: recordLen, Fields: []catalog.Field{{Name: "Satzart", Pos: 1, Len: 4, Kind: catalog.Numeric}}},
		{RecordType: "9999", Part: "1", PartPos: catalog.NoPartNumber, Fields: []catalog.Field{{Name: "Anzahl", Pos: 5, Len: 10, Kind: catalog.Numeric}}},
		{RecordType: "0200", Part: "1", PartPos: recordLen, Fields: []catalog.Field{
			{Name: "Name", Pos: 14, Len: 8},
			{Name: "Leerstellen", Pos: 22, Len: 235, Filler: true},
		}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var buf bytes.Buffer
	if err := c.Save(&buf); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog.gdv"), buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return func(k string) string {
		if k == "GDV_DATA" {
			return dir
		}
		return ""
	}
}

func write(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func exec(t *testing.T, getenv func(string) string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = run(args, getenv, &out, &errOut)
	return code, out.String(), errOut.String()
}

func sumOf(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// theirsXML is the XML of gdv.xport for a record: the fields as the layouts above cut them, with the bytes of the line.
func theirsXML(records ...string) string {
	var b strings.Builder
	b.WriteString("<datenpaket>\n")
	for _, r := range records {
		b.WriteString("<satz satzart=\"" + r[:4] + "\">\n<teildatensatz nr=\"1\">\n")
		field := func(from, to int) {
			b.WriteString("<feld bytes=\"" + strconv.Itoa(from) + "-" + strconv.Itoa(to) + "\" bezeichnung=\"x\">" + r[from-1:to] + "</feld>\n")
		}
		switch r[:4] {
		case "0200":
			field(1, 13)
			field(14, 21)
			field(22, 256)
		default:
			field(1, 256)
		}
		b.WriteString("</teildatensatz>\n</satz>\n")
	}
	return b.String() + "</datenpaket>\n"
}

func TestSplitPrintsTheFileItselfForOnePackageAndOneFilePerPackageForMore(t *testing.T) {
	getenv := env(t)
	work := t.TempDir()
	head, tail, data := line("0001", nil, '1'), line("9999", nil, 0), line("0200", map[int]string{14: "Smith"}, '1')
	one := write(t, work, "one.gdv", lines(head, data, tail))
	two := write(t, work, "two.gdv", lines(head, data, tail, head, data, data, tail))
	split := t.TempDir()
	code, out, errOut := exec(t, getenv, "-split", split, one, two)
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	rows := strings.Split(strings.TrimSpace(out), "\n")
	if len(rows) != 3 {
		t.Fatalf("rows %q", rows)
	}
	if want := one + "\t" + sumOf(lines(head, data, tail)) + ".1"; rows[0] != want {
		t.Errorf("one package: %q, want %q", rows[0], want)
	}
	for i, wantRecords := range []int{3, 4} {
		path, key, _ := strings.Cut(rows[i+1], "\t")
		if want := sumOf(lines(head, data, tail, head, data, data, tail)) + "." + strconv.Itoa(i+1); key != want || path != filepath.Join(split, key+".gdv") {
			t.Errorf("package %d: %q", i+1, rows[i+1])
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(string(got), "\n") != wantRecords || strings.Contains(string(got), "\r") {
			t.Errorf("package %d: %d lines, want %d joined by line feeds", i+1, strings.Count(string(got), "\n"), wantRecords)
		}
	}
	if entries, _ := os.ReadDir(split); len(entries) != 2 {
		t.Errorf("%d files written, want one per package of the second file only", len(entries))
	}
}

func TestCompareReportsDifferencesByPositionNeverByContent(t *testing.T) {
	getenv := env(t)
	work := t.TempDir()
	head, tail := line("0001", nil, '1'), line("9999", nil, 0)
	data := line("0200", map[int]string{14: "CANARY-1"}, '1')
	content := lines(head, data, tail)
	path := write(t, work, "f.gdv", content)
	xmlDir := t.TempDir()
	same := theirsXML(head, data, tail)
	write(t, xmlDir, sumOf(content)+".1.xml", same)
	code, out, errOut := exec(t, getenv, "-xml", xmlDir, path)
	if code != 0 || errOut != "" || !strings.Contains(out, "fields compared") || strings.Contains(out, "value") {
		t.Fatalf("equal readings: code %d, out %q, err %q", code, out, errOut)
	}
	other := theirsXML(head, strings.Replace(data, "CANARY-1", "CANARY-2", 1), tail)
	write(t, xmlDir, sumOf(content)+".1.xml", other)
	code, out, errOut = exec(t, getenv, "-xml", xmlDir, "-per-file", path)
	if code != 0 || !strings.Contains(out, "value") || !strings.Contains(out, "0200") {
		t.Fatalf("different readings: code %d, out %q", code, out)
	}
	for _, s := range []string{out, errOut} {
		if strings.Contains(s, "CANARY") || strings.Contains(s, path) || strings.Contains(s, sumOf(content)[:16]) {
			t.Errorf("content, path or long hash in the output:\n%s", s)
		}
	}
	if !strings.Contains(out, sumOf(content)[:12]) {
		t.Errorf("a file is named by the start of its hash:\n%s", out)
	}
}

func TestCompareWritesTheNeutralFormsOnRequest(t *testing.T) {
	getenv := env(t)
	work, xmlDir, neutral := t.TempDir(), t.TempDir(), t.TempDir()
	head, tail := line("0001", nil, '1'), line("9999", nil, 0)
	content := lines(head, tail)
	path := write(t, work, "f.gdv", content)
	write(t, xmlDir, sumOf(content)+".1.xml", theirsXML(head, tail))
	if code, _, errOut := exec(t, getenv, "-xml", xmlDir, "-neutral", neutral, path); code != 0 {
		t.Fatalf("code %d: %s", code, errOut)
	}
	for _, side := range []string{".ours.tsv", ".theirs.tsv"} {
		b, err := os.ReadFile(filepath.Join(neutral, sumOf(content)+".1"+side))
		if err != nil || strings.Count(string(b), "R\t") != 2 || strings.Contains(string(b), "9999"+strings.Repeat(" ", 3)) {
			t.Errorf("%s: err %v, content %q", side, err, b)
		}
	}
}

func TestAPackageThatGdvXportFailedOnIsOneDifferenceWithTheClassOfItsError(t *testing.T) {
	getenv := env(t)
	work, xmlDir := t.TempDir(), t.TempDir()
	content := lines(line("0001", nil, '1'), line("0200", nil, '1'))
	path := write(t, work, "f.gdv", content)
	for name, tc := range map[string]struct{ fail, want string }{
		"class":    {"gdv.xport.io.ImportException\n", "gdv.xport.io.ImportException"},
		"no file":  {"", "unknown"},
		"message":  {"ImportException: line 3, found \"Müller\"\n", "unknown"},
		"too long": {strings.Repeat("A", 200) + "\n", "unknown"},
	} {
		_ = os.Remove(filepath.Join(xmlDir, sumOf(content)+".1.xml.fail"))
		if tc.fail != "" {
			write(t, xmlDir, sumOf(content)+".1.xml.fail", tc.fail)
		}
		code, out, _ := exec(t, getenv, "-xml", xmlDir, path)
		if code != 0 || !strings.Contains(out, "theirs-failed") || !strings.Contains(out, tc.want) ||
			!strings.Contains(out, "records ours 2 (2 of them in packages gdv.xport failed on) theirs 0") || strings.Contains(out, "Müller") {
			t.Errorf("%s: code %d\n%s", name, code, out)
		}
	}
}

func TestUsageErrorsAndUnreadableFilesAreExitStatusTwo(t *testing.T) {
	getenv := env(t)
	dir := t.TempDir()
	existing := write(t, dir, "e.gdv", lines(line("0001", nil, '1')))
	for name, args := range map[string][]string{
		"no mode":         {existing},
		"both modes":      {"-split", dir, "-xml", dir, existing},
		"no file":         {"-xml", dir},
		"unknown flag":    {"-nope"},
		"missing file":    {"-xml", dir, filepath.Join(dir, "missing.gdv")},
		"missing catalog": nil,
	} {
		g := getenv
		if name == "missing catalog" {
			g = func(string) string { return t.TempDir() }
			args = []string{"-xml", dir, write(t, dir, "x.gdv", "x\n")}
		}
		if code, _, _ := exec(t, g, args...); code != 2 {
			t.Errorf("%s: code %d, want 2", name, code)
		}
	}
}

func TestAFileThatCannotBeReadOrWrittenToIsExitStatusTwoWithoutContent(t *testing.T) {
	getenv := env(t)
	work, xmlDir := t.TempDir(), t.TempDir()
	head := line("0001", nil, '1')
	content := lines(head, line("9999", nil, 0))
	path := write(t, work, "f.gdv", content)
	write(t, xmlDir, sumOf(content)+".1.xml", theirsXML(head, line("9999", nil, 0)))
	missing := filepath.Join(work, "no", "such", "folder")
	for name, args := range map[string][]string{
		"neutral folder missing": {"-xml", xmlDir, "-neutral", missing, path},
		"split folder missing":   {"-split", missing, path, write(t, work, "two.gdv", lines(head, head))},
	} {
		code, out, errOut := exec(t, getenv, args...)
		if code != 2 || strings.Contains(out+errOut, "CANARY") {
			t.Errorf("%s: code %d\n%s%s", name, code, out, errOut)
		}
	}
}

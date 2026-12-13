// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/internal/gdvdesc"
	"github.com/schroeer-haren/gdv/internal/gdvversions"
)

func dirRow(rt, line string, versions ...string) gdvversions.Row {
	return gdvversions.Row{RecordType: rt, Line: line, Versions: versions}
}

func page(name, rt, line, subtype, title, version string) gdvdesc.Part {
	return gdvdesc.Part{RecordType: rt, Line: line, Subtype: subtype, Title: title, Version: version, Page: name, Number: "1"}
}

func TestCompareWithTheDirectoryComparesEveryPageAndNamesWhatOnlyOneSideHas(t *testing.T) {
	descs := []gdvdesc.Description{
		{Release: "2023-12-01", Parts: []gdvdesc.Part{
			page("ds0001.htm", "0001", "", "", "Vorsatz", "2.5"),                            // equal
			page("ds0210.010.htm", "0210", "010", "", "Leben", "1.9"),                       // differs (directory 1.8)
			page("ds0220.010.13.1.htm", "0220", "010", "13", "Leben", "2.2"),                // equal to its own row, not to the next subtype
			page("ds0220.010.6.1.htm", "0220", "010", "6", "Leben", "2.2"),                  // differs (directory 2.1)
			page("ds0220.010.13.6.htm", "0220", "010", "13", "Leben - Bezugsrechte", "2.2"), // the part is read from the title
			page("ds0300.htm", "0300", "", "", "Beteiligung", "1.5"),                        // only here
			page("ds0392.htm", "0392", "", "", "eVB", "1.1"),                                // the directory names it below a line
		}},
		{Release: "2018-07-01", Parts: []gdvdesc.Part{page("ds0001.htm", "0001", "", "", "Vorsatz", "2.4")}},
		{Release: "2015-06-01", Parts: []gdvdesc.Part{page("ds0001.htm", "0001", "", "", "Vorsatz", "2.4")}}, // not in the directory
	}
	row := func(rt, line, subtype, part, v18, v23 string) gdvversions.Row {
		r := dirRow(rt, line, v18, v23)
		r.Subtype, r.Part = subtype, part
		return r
	}
	tab := gdvversions.Table{
		Dates: []string{"2018-07-01", "2023-12-01"},
		Rows: []gdvversions.Row{
			dirRow("0001", "", "2.4", "2.5"),
			dirRow("0210", "010", "1.8", "1.8"),
			row("0220", "010", "13", "", "2.1", "2.2"),
			row("0221", "010", "13", "", "1.0", "1.0"), // another record type: only in the directory
			row("0220", "010", "6", "", "2.1", "2.1"),
			row("0220", "010", "6", "", "2.0", "1.9"), // two rows of one key: the newest version counts
			row("0220", "010", "13", "bezugsrechte", "2.1", "2.2"),
			dirRow("0392", "050", "1.1", "1.1"),
			dirRow("0500", "", "1.0", "1.8"),
			dirRow("", "570", "1.0", "1.0"), // no record type: not read, and said
		},
	}
	rep := compareWithDirectory(descs, tab)
	if rep.compared["2023-12-01"] != 6 || rep.compared["2018-07-01"] != 1 || len(rep.compared) != 2 {
		t.Errorf("compared = %v, want 6 for 2023 and 1 for 2018", rep.compared)
	}
	want := []string{
		"2023-12-01 ds0210.010.htm: 1.9 here, 1.8 in the directory",
		"2023-12-01 ds0220.010.6.1.htm: 2.2 here, 2.1 in the directory",
		"2023-12-01 ds0300.htm: only here",
		"2023-12-01 0221.010.13: only in the directory",
		"2023-12-01 0500: only in the directory",
		// 2018 has the page of 0001 only: the other rows have no page
		"2018-07-01 0210.010: only in the directory",
		"2018-07-01 0220.010.13: only in the directory",
		"2018-07-01 0220.010.13 bezugsre: only in the directory",
		"2018-07-01 0220.010.6: only in the directory",
		"2018-07-01 0221.010.13: only in the directory",
		"2018-07-01 0392.050: only in the directory",
		"2018-07-01 0500: only in the directory",
	}
	if !slices.Equal(rep.differences, want) {
		t.Errorf("differences =\n%q\nwant\n%q", rep.differences, want)
	}
	if !slices.Equal(rep.releasesWithoutColumn, []string{"2015-06-01"}) {
		t.Errorf("releases not in the directory = %v", rep.releasesWithoutColumn)
	}
	if want := []string{"1 row of the directory has no record type (line 570)"}; !slices.Equal(rep.notes, want) {
		t.Errorf("notes = %q, want %q", rep.notes, want)
	}
}

func TestReadDirectoryWithoutPdftotextSaysSo(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, err := readDirectory(filepath.Join(t.TempDir(), "Versionsverzeichnis.pdf"))
	if err == nil || !strings.Contains(err.Error(), "pdftotext") {
		t.Errorf("err = %v, want one that names pdftotext", err)
	}
	// the text of a conversion needs no tool
	text := filepath.Join(t.TempDir(), "directory.txt")
	if err := os.WriteFile(text, []byte("Satzart Sparte 01.07.2018 01.12.2023\n0001 Vorsatz 2.4 2.5\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if tab, err := readDirectory(text); err != nil || len(tab.Rows) != 1 {
		t.Errorf("rows = %v, err = %v, want the text read without the tool", tab.Rows, err)
	}
}

func TestReadDirectoryRefusesATextOverTheLimit(t *testing.T) {
	head := "Satzart Sparte 01.07.2018 01.12.2023\n0001 Vorsatz 2.4 2.5\n"
	for size, wantErr := range map[int]bool{maxDirectoryBytes: false, maxDirectoryBytes + 1: true} {
		path := filepath.Join(t.TempDir(), "directory.txt")
		if err := os.WriteFile(path, []byte(head+strings.Repeat(" ", size-len(head))), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := readDirectory(path); (err != nil) != wantErr {
			t.Errorf("%d bytes: err = %v, want an error: %t", size, err, wantErr)
		}
	}
}

func TestLimitWriterTakesExactlyWhatItAllows(t *testing.T) {
	var out strings.Builder
	w := &limitWriter{w: &out, left: 5}
	if n, err := w.Write([]byte("abc")); n != 3 || err != nil {
		t.Fatalf("first write: %d, %v", n, err)
	}
	if n, err := w.Write([]byte("de")); n != 2 || err != nil {
		t.Fatalf("a write that reaches the limit: %d, %v", n, err)
	}
	if _, err := w.Write([]byte("f")); err == nil {
		t.Error("a write over the limit was accepted")
	}
	if out.String() != "abcde" {
		t.Errorf("written = %q", out.String())
	}
}

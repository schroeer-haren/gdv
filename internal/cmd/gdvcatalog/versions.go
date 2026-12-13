// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
	"github.com/schroeer-haren/gdv/internal/gdvversions"
)

// versionsReport is what comparing the versions of the pages with the
// official version directory found.
type versionsReport struct {
	// compared counts, per release date, the pages the directory has a row for.
	compared map[string]int
	// differences name the release, the page or the record type, and what differs.
	differences []string
	// releasesWithoutColumn are the releases that the directory has no column for.
	releasesWithoutColumn []string
	// notes say what of the directory was not read.
	notes []string
}

// dirKey names what the directory lists a version for: a record type, a line,
// and for life, health and building savings the subtype and the part.
type dirKey struct{ recordType, line, subtype, part string }

func (k dirKey) String() string {
	name := k.recordType
	if k.line != "" {
		name += "." + k.line
	}
	if k.subtype != "" {
		name += "." + k.subtype
	}
	if k.part != "" {
		name += " " + k.part
	}
	return name
}

func compareDirKeys(a, b dirKey) int {
	return cmp.Or(strings.Compare(a.recordType, b.recordType), strings.Compare(a.line, b.line), strings.Compare(a.subtype, b.subtype), strings.Compare(a.part, b.part))
}

// partStems recognize the parts of life by the stem of their word, in the
// title of a page ("Leben - … Zukünftige Summenänderung") and in the column of
// the directory ("Summenänderungen").
var partStems = []string{"bezugsre", "auszahlu", "summenän", "wertungs"}

func canonicalPart(text string) string {
	text = strings.ToLower(text)
	for _, stem := range partStems {
		if strings.Contains(text, stem) {
			return stem
		}
	}
	return strings.TrimSpace(text)
}

// pageKey is the key of a page: the address of the page and, for the records
// that the directory splits further, the part its title names.
func pageKey(p *gdvdesc.Part) dirKey {
	k := dirKey{recordType: p.RecordType, line: p.Line, subtype: p.Subtype}
	if (p.RecordType == "0220" || p.RecordType == "0221") && slices.Contains(gdvversions.SubtypeLines, p.Line) {
		for _, stem := range partStems {
			if strings.Contains(strings.ToLower(p.Title), stem) {
				k.part = stem
			}
		}
	}
	return k
}

// compareWithDirectory compares the version of every page of every release
// with the column of the same date in the directory, page by page: a row of
// the directory belongs to the page whose record type, line, subtype and part
// it names (a row whose line the pages do not have belongs to the record type
// without one). The version of a record type in the header is the newest of
// its pages, which hides a page that the directory gives another version.
func compareWithDirectory(descs []gdvdesc.Description, tab gdvversions.Table) versionsReport {
	rep := versionsReport{compared: map[string]int{}}
	for i := range descs {
		d := &descs[i]
		col := slices.Index(tab.Dates, d.Release)
		if col < 0 {
			rep.releasesWithoutColumn = append(rep.releasesWithoutColumn, d.Release)
			continue
		}
		rep.compareRelease(d, tab, col)
	}
	rep.notes = untypedRows(tab)
	return rep
}

// untypedRows says how many rows the text layer gave no record type, and where.
func untypedRows(tab gdvversions.Table) []string {
	byLine := map[string]int{}
	for i := range tab.Rows {
		if tab.Rows[i].RecordType == "" {
			byLine[tab.Rows[i].Line]++
		}
	}
	var notes []string
	for _, line := range slices.Sorted(maps.Keys(byLine)) {
		n := byLine[line]
		noun := "rows of the directory have"
		if n == 1 {
			noun = "row of the directory has"
		}
		notes = append(notes, fmt.Sprintf("%d %s no record type (line %s)", n, noun, line))
	}
	return notes
}

func (rep *versionsReport) compareRelease(d *gdvdesc.Description, tab gdvversions.Table, col int) {
	ours := map[dirKey]bool{}
	var pages []*gdvdesc.Part
	seen := map[string]bool{}
	for i := range d.Parts {
		p := &d.Parts[i]
		if !seen[p.Page] {
			seen[p.Page] = true
			pages = append(pages, p)
			ours[pageKey(p)] = true
		}
	}
	theirs := directoryVersions(tab, col, ours)
	rep.compared[d.Release] = 0
	used := map[dirKey]bool{}
	for _, p := range pages {
		k := pageKey(p)
		v, ok := theirs[k]
		switch {
		case !ok:
			rep.differences = append(rep.differences, fmt.Sprintf("%s %s: only here", d.Release, p.Page))
			continue
		case v != p.Version:
			rep.differences = append(rep.differences, fmt.Sprintf("%s %s: %s here, %s in the directory", d.Release, p.Page, p.Version, v))
		}
		used[k] = true
		rep.compared[d.Release]++
	}
	for _, k := range slices.SortedFunc(maps.Keys(theirs), compareDirKeys) {
		if !used[k] {
			rep.differences = append(rep.differences, fmt.Sprintf("%s %s: only in the directory", d.Release, k))
		}
	}
}

// directoryVersions gives the version the directory has in a column for each
// key, the newest where several rows have one key. A row whose line the pages do
// not have belongs to the record type without one (0392 is listed below line 050).
func directoryVersions(tab gdvversions.Table, col int, ours map[dirKey]bool) map[dirKey]string {
	theirs := map[dirKey]string{}
	for i := range tab.Rows {
		r := &tab.Rows[i]
		v := r.Versions[col]
		if v == "" || r.RecordType == "" {
			continue
		}
		k := dirKey{r.RecordType, r.Line, r.Subtype, canonicalPart(r.Part)}
		if plain := (dirKey{recordType: r.RecordType}); !ours[k] && ours[plain] {
			k = plain
		}
		if cur, ok := theirs[k]; !ok || catalog.CompareVersions(v, cur) > 0 {
			theirs[k] = v
		}
	}
	return theirs
}

// maxDirectoryBytes bounds the text of the directory that is read (the real one
// has 20 KB).
const maxDirectoryBytes = 1 << 20

// readDirectory reads the version directory: a PDF is converted with pdftotext,
// anything else is taken as the text of such a conversion.
func readDirectory(path string) (gdvversions.Table, error) {
	var text []byte
	var err error
	if strings.EqualFold(filepath.Ext(path), ".pdf") {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		var out bytes.Buffer
		cmd := exec.CommandContext(ctx, "pdftotext", "-layout", path, "-") //nolint:gosec // the path is the command line argument
		cmd.Stdout = &limitWriter{w: &out, left: maxDirectoryBytes}
		if err = cmd.Run(); err != nil {
			return gdvversions.Table{}, fmt.Errorf("version directory %s: pdftotext: %w", path, err)
		}
		text = out.Bytes()
	} else {
		f, openErr := os.Open(path) //nolint:gosec // the path is the command line argument
		if openErr != nil {
			return gdvversions.Table{}, fmt.Errorf("version directory: %w", openErr)
		}
		defer func() { _ = f.Close() }()
		if text, err = io.ReadAll(io.LimitReader(f, maxDirectoryBytes+1)); err != nil {
			return gdvversions.Table{}, fmt.Errorf("version directory %s: %w", path, err)
		}
	}
	tab, err := gdvversions.Parse(string(text))
	if err != nil {
		return gdvversions.Table{}, fmt.Errorf("version directory %s: %w", path, err)
	}
	return tab, nil
}

// limitWriter fails once more than left bytes are written.
type limitWriter struct {
	w    io.Writer
	left int
}

func (l *limitWriter) Write(p []byte) (int, error) {
	if len(p) > l.left {
		return 0, errors.New("output over the limit")
	}
	l.left -= len(p)
	return l.w.Write(p)
}

// reportVersions prints the result of the comparison.
func reportVersions(rep versionsReport, descs []gdvdesc.Description, stdout io.Writer) {
	for i := range descs {
		if n, ok := rep.compared[descs[i].Release]; ok {
			_, _ = fmt.Fprintf(stdout, "gdvcatalog: versions of %s against the directory: %d pages compared\n", descs[i].Release, n)
		}
	}
	for _, d := range rep.releasesWithoutColumn {
		_, _ = fmt.Fprintf(stdout, "gdvcatalog: the directory has no column for release %s\n", d)
	}
	for _, n := range rep.notes {
		_, _ = fmt.Fprintf(stdout, "gdvcatalog: %s\n", n)
	}
	for _, d := range rep.differences {
		_, _ = fmt.Fprintf(stdout, "versions: %s\n", d)
	}
}

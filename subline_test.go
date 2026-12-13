// SPDX-License-Identifier: MIT

package gdv_test

// Offering the layouts of the main line to the sublines 041 and 029 (catalog.LineOfBusinessData.MainLine) must change
// nothing for any other line. This test reads every file under testdata (invented) and, if the cache is there, the sample
// files and the third-party files (the files that start with a header record 0001) twice, with the built-in description and with the same description without its main
// lines, and compares the choice of every record: equal everywhere except for the records of the two sublines, which
// were Unknown and stay Unknown. The test reads counts only, never a value of a file.

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// choiceKey names the choice of a record without pointers: the layouts by their identity.
func choiceKey(r *gdv.Record) string {
	id := func(l *catalog.Layout) string {
		if l == nil {
			return "-"
		}
		return fmt.Sprintf("%s/%s/%s/%s", l.RecordType(), l.LineOfBusiness(), l.Part(), l.Version())
	}
	c := r.Choice()
	s := fmt.Sprintf("%v %s origin=%v number=%v weak=%v known=%v version=%q guessed=%v unknown=%v", c.Kind, id(r.Layout()), c.Origin, c.NoNumber, c.WeakMismatch, c.KnownType, c.Version, c.VersionGuessed, c.VersionUnknown)
	for _, l := range c.Candidates {
		s += " " + id(l)
	}
	return s
}

func isSubline(r *gdv.Record) bool {
	raw := r.Raw()
	if len(raw) < 13 {
		return false
	}
	line := string(raw[10:13])
	return line == "041" || line == "029"
}

func TestMainLinesOfTheSublinesChangeNoOtherChoice(t *testing.T) {
	t.Parallel()
	with, err := catalog.Default()
	if err != nil {
		t.Fatal(err)
	}
	d := with.Data()
	stripped := 0
	for i := range d.LinesOfBusiness {
		if d.LinesOfBusiness[i].MainLine != "" {
			d.LinesOfBusiness[i].MainLine = ""
			stripped++
		}
	}
	if stripped != 2 {
		t.Fatalf("%d lines with a main line in the built-in description, want 041 and 029", stripped)
	}
	without, err := catalog.New(d)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	roots := []string{"testdata"}
	if home, err := os.UserHomeDir(); err == nil {
		roots = append(roots, filepath.Join(home, ".cache", "gdv", "extern"))
		if m, _ := filepath.Glob(filepath.Join(home, ".cache", "gdv", "source", "musterdatei*")); len(m) > 0 {
			files = append(files, m...)
		}
	}
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
			if err == nil && e.Type().IsRegular() {
				files = append(files, path)
			}
			return nil
		})
	}
	var records, sublines, candidates, gdvFiles int
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.HasPrefix(data, []byte("0001")) { // a GDV file starts with its header record; the cache also holds PDFs, ZIPs and git packs
			continue
		}
		gdvFiles++
		a := recordsOf(with, data)
		b := recordsOf(without, data)
		if len(a) != len(b) {
			t.Fatalf("%s: %d records with main lines, %d without", f, len(a), len(b))
		}
		for i := range a {
			records++
			if isSubline(a[i]) {
				sublines++
				if a[i].Layout() != nil || b[i].Layout() != nil || a[i].Choice().Kind != b[i].Choice().Kind {
					t.Errorf("%s: record %d of a subline: a layout was chosen", f, i+1)
				}
				candidates += len(a[i].Choice().Candidates)
				continue
			}
			if x, y := choiceKey(a[i]), choiceKey(b[i]); x != y || a[i].Choice().Origin == catalog.OriginMainLine {
				t.Errorf("%s: record %d (line of business of another line) chooses %q with main lines, %q without", f, i+1, x, y)
			}
		}
	}
	if records == 0 {
		t.Fatal("no record was read")
	}
	t.Logf("%d of %d files are GDV files, %d records, %d of the sublines, %d candidates offered", gdvFiles, len(files), records, sublines, candidates)
}

func recordsOf(c *catalog.Catalog, data []byte) []*gdv.Record {
	var out []*gdv.Record
	for r, err := range gdv.NewReader(bytes.NewReader(data), gdv.WithCatalog(c)).Records() {
		if err != nil {
			break
		}
		out = append(out, r)
	}
	return out
}

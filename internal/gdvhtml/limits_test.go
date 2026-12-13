// SPDX-License-Identifier: MIT

package gdvhtml

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"sort"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestReadAcceptsAPageUpToTheLimitAndRefusesOneByteMore(t *testing.T) {
	for _, tt := range []struct {
		extra   int // bytes beyond the limit
		wantErr bool
	}{{0, false}, {1, true}} {
		fsys := oneRecord(page()).fs(t)
		data := fsys["ds0200.htm"].Data
		padded := append(slices.Clone(data), bytes.Repeat([]byte(" "), maxPageBytes+tt.extra-len(data))...)
		fsys["ds0200.htm"] = &fstest.MapFile{Data: padded}
		_, err := Read(fsys)
		if tt.wantErr != errors.Is(err, ErrLimit) || (!tt.wantErr && err != nil) || (tt.wantErr && !strings.Contains(err.Error(), "ds0200.htm")) {
			t.Errorf("%d bytes over the limit: Read error = %v, want ErrLimit naming the page: %t", tt.extra, err, tt.wantErr)
		}
	}
}

// manyPages is a release of n record pages and m appendices.
func manyPages(n, m int) releaseFx {
	rel := releaseFx{}
	for i := range n {
		p := page()
		p.satzart = fmt.Sprintf("0%03d", i)
		p.file = "ds" + p.satzart + ".htm"
		rel.records = append(rel.records, p)
	}
	for i := 2; i <= m+1; i++ { // not 1, the directory of the lines
		rel.appendix = append(rel.appendix, appendixFx{number: i, title: "Tabelle", rows: []any{ent("1", "eins", "")}})
	}
	return rel
}

func TestReadAcceptsFourHundredPagesAndRefusesOneMore(t *testing.T) {
	tests := []struct {
		name           string
		records, apdcs int
		wantErr        bool
	}{
		{"400 record pages", 400, 0, false},
		{"401 record pages", 401, 0, true},
		{"399 record pages and 1 appendix", 399, 1, false},
		{"399 record pages and 2 appendices", 399, 2, true},
		{"1 record page and 400 appendices", 1, 400, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Read(manyPages(tt.records, tt.apdcs).fs(t))
			if tt.wantErr != errors.Is(err, ErrLimit) || (!tt.wantErr && err != nil) {
				t.Errorf("Read error = %v, want ErrLimit: %t", err, tt.wantErr)
			}
		})
	}
}

// sourceHash is the digest the package documents: over the pages read, sorted
// by name, each as its name, a NUL byte, the SHA-256 of the file in hex and a
// line feed.
func sourceHash(fsys fstest.MapFS) string {
	var names []string
	for name := range fsys {
		names = append(names, name)
	}
	sort.Strings(names)
	var sb strings.Builder
	for _, name := range names {
		sum := sha256.Sum256(fsys[name].Data)
		sb.WriteString(name + "\x00" + hex.EncodeToString(sum[:]) + "\n")
	}
	sum := sha256.Sum256([]byte(sb.String()))
	return hex.EncodeToString(sum[:])
}

func TestReadNamesItsSourceByTheHashOfThePages(t *testing.T) {
	rel := withAppendix(appendixFx{number: 5, title: "Abgangsgr&uuml;nde", rows: []any{ent("01", "Ablauf", "")}})
	fsys := rel.fs(t)
	fsys["unrelated.txt"] = &fstest.MapFile{Data: []byte("not a page of the release")}
	d, err := Read(fsys)
	if err != nil {
		t.Fatal(err)
	}
	delete(fsys, "unrelated.txt")
	if len(d.Sources) != 1 || d.Sources[0].Date != "01.12.2023" || d.Sources[0].SHA256 != sourceHash(fsys) || d.Sources[0].Name == "" {
		t.Fatalf("sources = %+v, want one of 01.12.2023 with the hash %s", d.Sources, sourceHash(fsys))
	}
	if d.Release != "2023-12-01" {
		t.Errorf("release = %q, want the date of the release as an ISO date", d.Release)
	}
	// a changed page is another source
	fsys["anl5.htm"] = &fstest.MapFile{Data: append(fsys["anl5.htm"].Data, ' ')}
	d2, err := Read(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if d2.Sources[0].SHA256 == d.Sources[0].SHA256 {
		t.Error("a changed page gives the same hash")
	}
}

// referencingSpecs is a part of n numeric fields of one byte; each refers to
// the first, which is what makes a naive search quadratic.
func referencingSpecs(n int) []spec {
	specs := []spec{{"Betrag 1", "N", 1, "(1,0 Stellen)"}}
	for i := 2; i <= n; i++ {
		specs = append(specs, spec{fmt.Sprintf("Betrag %d", i), "N", 1, "siehe Erl&auml;uterung Betrag 1"})
	}
	return specs
}

func TestReadRefusesAPartOfMoreThan256Fields(t *testing.T) {
	for _, tt := range []struct {
		n       int
		wantErr bool
	}{{256, false}, {257, true}} {
		p := page()
		p.parts = []partFx{partOfSpecs(referencingSpecs(tt.n)...)}
		_, err := Read(oneRecord(p).fs(t))
		if tt.wantErr != errors.Is(err, ErrFormat) || (!tt.wantErr && err != nil) || (tt.wantErr && !strings.Contains(err.Error(), "part 1, row")) {
			t.Errorf("%d fields: Read error = %v, want ErrFormat naming the row: %t", tt.n, err, tt.wantErr)
		}
	}
}

// referenceWork is how many fields Read compares while it resolves the
// references of a release of n pages with a part of the given size each.
func referenceWork(t *testing.T, pages, rows int) (work int64, err error) {
	t.Helper()
	rel := releaseFx{}
	for i := range pages {
		p := page()
		p.satzart = fmt.Sprintf("0%03d", i)
		p.file = "ds" + p.satzart + ".htm"
		p.parts = []partFx{partOfSpecs(referencingSpecs(rows)...)}
		rel.records = append(rel.records, p)
	}
	fsys := rel.fs(t)
	before := referenceComparisons.Load()
	_, err = Read(fsys)
	return referenceComparisons.Load() - before, err
}

// A record has 256 bytes, so no part has more fields; parts of 256 fields that
// all refer to the first must not make the reader search quadratically (before
// the cap, 40,000 such rows in one part took 19 seconds). The work is counted,
// not timed: it grows with the number of parts, and one part of 40,000 rows
// stops at the cap. (Not parallel: the counter is shared.)
func TestReadResolvesReferencesInWorkThatGrowsLinearly(t *testing.T) {
	const part = maxFields * maxFields / 2 // the nearest-first search of one part
	w50, err := referenceWork(t, 50, maxFields)
	if err != nil {
		t.Fatal(err)
	}
	w100, err := referenceWork(t, 100, maxFields)
	if err != nil {
		t.Fatal(err)
	}
	if w50 > 50*part || w50 == 0 {
		t.Errorf("12,800 rows took %d comparisons, want at most %d", w50, 50*part)
	}
	if w100 > 100*part {
		t.Errorf("25,600 rows took %d comparisons, want at most %d", w100, 100*part)
	}
	if float64(w100) > 2.2*float64(w50) {
		t.Errorf("100 pages took %d comparisons, 50 pages %d: more than twice", w100, w50)
	}
	w, err := referenceWork(t, 1, 2000)
	if !errors.Is(err, ErrFormat) {
		t.Fatalf("a part of 2,000 rows: error %v, want ErrFormat", err)
	}
	if w > part {
		t.Errorf("a part of 2,000 rows took %d comparisons, want at most %d (the cap stops it)", w, part)
	}
}

// endless is a directory whose page never ends; reading it whole would not
// return.
type endless struct{}

type endlessFile struct{}

func (endless) Open(string) (fs.File, error)   { return endlessFile{}, nil }
func (endlessFile) Read(p []byte) (int, error) { return len(p), nil }
func (endlessFile) Close() error               { return nil }
func (endlessFile) Stat() (fs.FileInfo, error) { return nil, errors.New("no size") }

func TestReadStopsAtTheLimitWhileReading(t *testing.T) {
	done := make(chan error, 1)
	go func() { _, err := Read(endless{}); done <- err }()
	select {
	case err := <-done:
		if !errors.Is(err, ErrLimit) {
			t.Errorf("Read error = %v, want ErrLimit", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("Read does not stop at the limit")
	}
}

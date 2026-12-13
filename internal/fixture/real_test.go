// SPDX-License-Identifier: MIT

package fixture

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

// The tests that need the catalog file read it from the cache (never committed). Without it they
// are skipped visibly; with GDV_REQUIRE=1, which ./dev.sh check sets when the cache is there, a
// missing file fails them. They check structure and counts, never a value of the description.

// dataDir is the folder of the cache.
func dataDir() string {
	if dir := os.Getenv("GDV_DATA"); dir != "" {
		return dir
	}
	return filepath.Join(os.Getenv("HOME"), ".cache", "gdv")
}

var realCatalog = sync.OnceValues(catalog.Default)

func needRealCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := realCatalog()
	switch {
	case err == nil:
	case !errors.Is(err, fs.ErrNotExist):
		t.Fatalf("catalog.gdv cannot be read: %v", err) // a broken catalog is a failure, never a skip
	case os.Getenv("GDV_REQUIRE") == "1":
		t.Fatalf("catalog.gdv is missing (./dev.sh catalog-build) and GDV_REQUIRE=1: %v", err)
	default:
		t.Skipf("catalog.gdv is missing (./dev.sh catalog-build): %v", err)
	}
	return c
}

// Every row of the class table names a field of the kind and length the row states in the
// newest layout of its record type and part, and in no layout of any version does another field
// start at the same byte (a version that lacks the field is fine: the row does not apply there,
// the field has not been added yet).
func TestRealClassTableRowsMatchTheCatalogInEveryVersion(t *testing.T) {
	c := needRealCatalog(t)
	for _, row := range classTable {
		matched := 0
		for l := range c.Layouts() {
			if l.RecordType() != row.recordType || l.Part() != row.part {
				continue
			}
			f, ok := l.FieldAt(row.pos)
			switch {
			case !ok || f.Pos != row.pos:
			case f.Len != row.length || f.Kind != row.kind:
				t.Errorf("%s part %s version %s: another field at %d: %d bytes, kind %v", row.recordType, row.part, l.Version(), row.pos, f.Len, f.Kind)
			default:
				matched++
			}
		}
		if matched == 0 {
			t.Errorf("row %s part %s at %d matches no layout", row.recordType, row.part, row.pos)
		}
	}
}

// The common start has the same size wherever a layout has a field at its position, so one
// Common fits every record of every release.
func TestRealCommonStartHasOneSizeInEveryLayout(t *testing.T) {
	c := needRealCatalog(t)
	sizes := map[int]int{posInsurer: lenInsurer, posLine: lenLine, posPolicy: lenPolicy, posSequence: lenSequence}
	seen := map[int]int{}
	for l := range c.Layouts() {
		if l.RecordType() == "0001" || l.RecordType() == "9999" || l.RecordType()[0] != '0' {
			continue
		}
		for pos, n := range sizes {
			if f, ok := l.FieldAt(pos); ok && f.Pos == pos {
				seen[pos]++
				if f.Len != n {
					t.Errorf("%s %s part %s: field at %d has %d bytes, want %d", l.RecordType(), l.LineOfBusiness(), l.Part(), pos, f.Len, n)
				}
			}
		}
	}
	for pos := range sizes {
		if seen[pos] == 0 {
			t.Errorf("no layout has a field at %d", pos)
		}
	}
}

// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"
	"strings"
	"testing"
)

// The fixtures are many but small: 60 files, about 600 records of every release and framing, and far
// below the limit of a megabyte the repository allows for them (the plan said 60 files and 400 KB;
// the figures are measured).
const (
	fixtureCount    = 60
	fixtureMaxBytes = 1 << 20
)

// Two runs make the same bytes, a second seed makes other values (the copy guard needs both), and
// the set of files and its size are what the plan says.
func TestRealAllFixturesAreDeterministicAndSmall(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	first, err := g.All()
	if err != nil {
		t.Fatal(err)
	}
	second, err := g.All()
	if err != nil {
		t.Fatal(err)
	}
	other, err := (&Gen{Cat: g.Cat, Salt: "second seed/"}).All()
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != fixtureCount || len(second) != fixtureCount || len(other) != fixtureCount {
		t.Fatalf("%d, %d and %d files, want %d", len(first), len(second), len(other), fixtureCount)
	}
	total, differ := 0, 0
	for i, f := range first {
		if f.Name != second[i].Name || !bytes.Equal(f.Data, second[i].Data) {
			t.Errorf("%s differs between two runs", f.Name)
		}
		if f.Name != other[i].Name {
			t.Errorf("the second seed made %s for %s", other[i].Name, f.Name)
		}
		if !bytes.Equal(f.Data, other[i].Data) {
			differ++
		}
		if !strings.HasSuffix(f.Name, ".gdv") {
			t.Errorf("%s is no .gdv file", f.Name)
		}
		total += len(f.Data)
	}
	t.Logf("%d files, %d bytes, %d files differ with the second seed", len(first), total, differ)
	if total >= fixtureMaxBytes {
		t.Errorf("%d bytes, the limit is %d", total, fixtureMaxBytes)
	}
	if differ < len(first)-1 {
		t.Errorf("only %d of %d files differ with the second seed", differ, len(first))
	}
}

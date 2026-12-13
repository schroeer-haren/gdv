// SPDX-License-Identifier: MIT

package fixture

import "testing"

// Reference values of SplitMix64 for the seed 0, computed independently of this package (the
// published algorithm: add the golden gamma, then two xor-shift-multiply rounds). A change of
// these values would move every fixture.
func TestStreamGoldenValues(t *testing.T) {
	s := &Stream{}
	for i, want := range []uint64{0xe220a8397b1dcdaf, 0x6e789e6aa1b965f4, 0x06c45d188009454f} {
		if got := s.Uint64(); got != want {
			t.Errorf("value %d is %#x, want %#x", i, got, want)
		}
	}
}

// The seed of a stream is the FNV-1a hash of its name: the first values below were computed
// independently for three names, so a fixture keeps its bytes when another fixture is added.
func TestNewStreamSeedsByName(t *testing.T) {
	tests := []struct {
		name  string
		first uint64
	}{
		{"a", 0x5f29c2aadd9b8527},
		{"lines/010", 0x1738ec9d5641f9f1},
		{"broken/truncated", 0x960beb734aa34196},
	}
	for _, tt := range tests {
		if got := NewStream(tt.name).Uint64(); got != tt.first {
			t.Errorf("stream %q starts with %#x, want %#x", tt.name, got, tt.first)
		}
	}
	if NewStream("x").Uint64() == NewStream("y").Uint64() {
		t.Error("two names give the same stream")
	}
}

// Intn is uniform on [0, n): every value of a small range turns up, none outside it, and a range of
// one or less is the zero value instead of a panic.
func TestStreamIntnStaysInRange(t *testing.T) {
	s := NewStream("intn")
	seen := map[int]int{}
	for range 6000 {
		v := s.Intn(6)
		if v < 0 || v > 5 {
			t.Fatalf("Intn(6) = %d", v)
		}
		seen[v]++
	}
	for v := range 6 {
		if seen[v] < 800 || seen[v] > 1200 {
			t.Errorf("value %d seen %d times in 6000 draws", v, seen[v])
		}
	}
	for _, n := range []int{0, 1, -3} {
		if got := s.Intn(n); got != 0 {
			t.Errorf("Intn(%d) = %d, want 0", n, got)
		}
	}
}

// Range is inclusive at both ends.
func TestStreamRangeIsInclusive(t *testing.T) {
	s := NewStream("range")
	lo, hi := false, false
	for range 400 {
		switch s.Range(3, 5) {
		case 3:
			lo = true
		case 5:
			hi = true
		case 4:
		default:
			t.Fatal("value outside 3..5")
		}
	}
	if !lo || !hi {
		t.Errorf("ends seen: low %v, high %v", lo, hi)
	}
	if got := s.Range(7, 7); got != 7 {
		t.Errorf("Range(7, 7) = %d", got)
	}
}

// The same name gives the same sequence, and Pick takes from the slice only.
func TestStreamIsRepeatableAndPickTakesFromTheSlice(t *testing.T) {
	a, b := NewStream("same"), NewStream("same")
	for range 50 {
		if a.Uint64() != b.Uint64() {
			t.Fatal("streams of one name differ")
		}
	}
	words := []string{"x", "y", "z"}
	for range 30 {
		got := Pick(a, words)
		if got != "x" && got != "y" && got != "z" {
			t.Fatalf("Pick gave %q", got)
		}
	}
}

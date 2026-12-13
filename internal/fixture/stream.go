// SPDX-License-Identifier: MIT

// Package fixture generates the invented GDV files of testdata/fixtures from the catalog.
//
// Everything in it is ours: word lists, patterns, number ranges. Nothing is copied from the
// official description, sample files, third-party files or real data. The files are written
// through the public builder, so they are as valid as the builder allows, and they carry data
// only: no field names, no descriptions.
package fixture

import "hash/fnv"

// Stream is a deterministic sequence of numbers: SplitMix64, ten lines of integers instead of
// math/rand/v2, whose helper methods may change between Go versions. The zero Stream is the
// stream of seed 0.
type Stream struct{ state uint64 }

// NewStream returns the stream of one fixture: its seed is the FNV-1a hash of the name, so
// adding a fixture moves no other file.
func NewStream(name string) *Stream {
	h := fnv.New64a()
	_, _ = h.Write([]byte(name))
	return &Stream{state: h.Sum64()}
}

// Uint64 returns the next number.
func (s *Stream) Uint64() uint64 {
	s.state += 0x9e3779b97f4a7c15
	z := s.state
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return z ^ z>>31
}

// Intn returns a number in [0, n) without modulo bias; 0 if n is not positive.
func (s *Stream) Intn(n int) int {
	if n <= 1 {
		return 0
	}
	un := uint64(n)
	limit := ^uint64(0) - ^uint64(0)%un // the largest multiple of n below 2^64
	for {
		if v := s.Uint64(); v < limit {
			return int(v % un)
		}
	}
}

// Range returns a number in [lo, hi], both ends included.
func (s *Stream) Range(lo, hi int) int { return lo + s.Intn(hi-lo+1) }

// Pick returns one element of a non-empty slice.
func Pick[T any](s *Stream, xs []T) T { return xs[s.Intn(len(xs))] }

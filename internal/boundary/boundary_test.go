// SPDX-License-Identifier: MIT

package boundary_test

import (
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/internal/boundary"
)

// boundaryRecord is an invented record of the type with the given byte at 256,
// or shorter than that if part is empty and short is set.
func boundaryRecord(recordType, part string) []byte {
	return []byte(recordType + strings.Repeat(" ", 251) + part)
}

func TestPackageBoundaryIsOneRuleForEveryReader(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		record []byte
		want   boundary.Kind
	}{
		{"header part 1 opens a package", boundaryRecord("0001", "1"), boundary.Start},
		{"header with a blank part opens one too", boundaryRecord("0001", " "), boundary.Start},
		{"header cut short: the part is blank", []byte("0001"), boundary.Start},
		{"header part 2 joins the header", boundaryRecord("0001", "2"), boundary.HeaderPart},
		{"header part 3 joins the header", boundaryRecord("0001", "3"), boundary.HeaderPart},
		{"another part number is no header part", boundaryRecord("0001", "4"), boundary.Inside},
		{"a letter as part number is none either", boundaryRecord("0001", "X"), boundary.Inside},
		{"the trailer closes the package", boundaryRecord("9999", "1"), boundary.End},
		{"the first statement record opens a package", boundaryRecord("3001", "1"), boundary.Start},
		{"the last statement record closes it", boundaryRecord("3999", "1"), boundary.End},
		{"another statement record is inside", boundaryRecord("3002", "1"), boundary.Inside},
		{"a data record is inside", boundaryRecord("0200", "1"), boundary.Inside},
		{"3 bytes are no record type", []byte("999"), boundary.Inside},
		{"nothing is inside", nil, boundary.Inside},
		// A record over 256 bytes (UTF-8 deliveries): the type decides, and the part
		// number is the last byte.
		{"a UTF-8 header of 257 bytes", boundaryRecord("0001", "x1"), boundary.Start},
		{"a UTF-8 header part 2", boundaryRecord("0001", "x2"), boundary.HeaderPart},
		{"a UTF-8 header part 3 of 258 bytes", boundaryRecord("0001", "xx3"), boundary.HeaderPart},
		{"the part number of a long header is the last byte, not byte 256", boundaryRecord("0001", "1x"), boundary.Inside},
		{"a UTF-8 trailer of 257 bytes", boundaryRecord("9999", "x1"), boundary.End},
		{"a long data record is inside", boundaryRecord("0200", "x1"), boundary.Inside},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := boundary.Of(tt.record); got != tt.want {
				t.Errorf("PackageBoundary = %v, want %v", got, tt.want)
			}
		})
	}
	for b, want := range map[boundary.Kind]string{
		boundary.Inside: "Inside", boundary.Start: "Start", boundary.HeaderPart: "HeaderPart", boundary.End: "End", boundary.Kind(4): "Kind(4)", boundary.Kind(9): "Kind(9)",
	} {
		if b.String() != want {
			t.Errorf("String = %q, want %q", b.String(), want)
		}
	}
}

func TestPackageBoundaryAfterLetsAHeaderPartJoinOnlyDirectlyBehindHeaderRecords(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		prev   boundary.Kind
		record []byte
		want   boundary.Kind
	}{
		{"part 2 behind the start", boundary.Start, boundaryRecord("0001", "2"), boundary.HeaderPart},
		{"part 3 behind a header part", boundary.HeaderPart, boundaryRecord("0001", "3"), boundary.HeaderPart},
		{"part 2 behind data starts a package", boundary.Inside, boundaryRecord("0001", "2"), boundary.Start},
		{"part 2 behind a trailer starts a package", boundary.End, boundaryRecord("0001", "2"), boundary.Start},
		{"part 3 at the start of a file", boundary.Inside, boundaryRecord("0001", "3"), boundary.Start},
		{"part 1 always starts", boundary.Start, boundaryRecord("0001", "1"), boundary.Start},
		{"a data record behind the start", boundary.Start, boundaryRecord("0200", "1"), boundary.Inside},
		{"the trailer behind a header part", boundary.HeaderPart, boundaryRecord("9999", "1"), boundary.End},
		{"a 3001 behind a header part", boundary.HeaderPart, boundaryRecord("3001", "1"), boundary.Start},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := boundary.After(tt.prev, tt.record); got != tt.want {
				t.Errorf("PackageBoundaryAfter(%v) = %v, want %v", tt.prev, got, tt.want)
			}
		})
	}
}

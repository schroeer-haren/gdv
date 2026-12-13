// SPDX-License-Identifier: MIT

package wire_test

import (
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/internal/wire"
)

func TestPartNumberByte(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		record string
		want   byte
	}{
		{"the byte at 256", strings.Repeat(" ", 255) + "2", '2'},
		{"a short record has a blank part", "0001 short", ' '},
		{"a record of 255 bytes has a blank part", strings.Repeat("1", 255), ' '},
		{"an empty record has a blank part", "", ' '},
		{"a longer record (UTF-8) has it in its last byte", strings.Repeat(" ", 255) + "1x3", '3'},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := wire.PartNumberByte([]byte(tt.record)); got != tt.want {
				t.Errorf("PartNumberByte = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHasFallbackIsTrueForTheFourRecordTypesWithLines(t *testing.T) {
	t.Parallel()
	for recordType, want := range map[string]bool{
		"0210": true, "0211": true, "0220": true, "0221": true,
		"0200": false, "0212": false, "0222": false, "": false, "021": false, "02100": false,
	} {
		if got := wire.HasFallback(recordType); got != want {
			t.Errorf("HasFallback(%q) = %v, want %v", recordType, got, want)
		}
	}
}

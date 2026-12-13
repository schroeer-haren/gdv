// SPDX-License-Identifier: MIT

package latin1_test

import (
	"testing"

	"github.com/schroeer-haren/gdv/internal/latin1"
)

func TestFromUTF8WritesEveryCharacterBelowU0100AsOneByte(t *testing.T) {
	t.Parallel()
	for _, row := range []struct{ in, want string }{
		{"abc", "abc"},
		{"Müller ß", "M\xfcller \xdf"},
		{"a€b", "a€b"}, // above U+00FF stays
		{"", ""},
		{"\xff", "ÿ"}, // a byte that is no UTF-8 is read as U+FFFD, which stays
	} {
		got := string(latin1.FromUTF8([]byte(row.in)))
		if row.in == "\xff" {
			if got != "�" {
				t.Errorf("%q: %q, want U+FFFD", row.in, got)
			}
			continue
		}
		if got != row.want {
			t.Errorf("%q: %q, want %q", row.in, got, row.want)
		}
	}
}

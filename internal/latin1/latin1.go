// SPDX-License-Identifier: MIT

// Package latin1 turns a file that a program saved as UTF-8 back into the bytes of ISO-8859-1 it was before, so
// that its records have the 256 bytes they had.
package latin1

import "unicode/utf8"

// FromUTF8 reads UTF-8 and writes every character below U+0100 as one byte, so the records are the 256 bytes they
// were before a program saved the file as UTF-8. Characters above stay as they are; bytes that are no UTF-8 become
// U+FFFD and stay UTF-8 too.
func FromUTF8(data []byte) []byte {
	out := make([]byte, 0, len(data))
	for _, r := range string(data) {
		if r < 0x100 {
			out = append(out, byte(r))
		} else {
			out = utf8.AppendRune(out, r)
		}
	}
	return out
}

// SPDX-License-Identifier: MIT

package gdv

// framing is what a record carries besides its payload, so that writing it back
// gives the bytes that were read.
type framing struct {
	// bom is the byte order mark in front of the first record, which is not part of its payload.
	bom []byte
	// ending is what followed the payload: CRLF, LF or nothing.
	ending []byte
	// cut is set for a record that continues a line over 4 KiB that was cut.
	cut bool
}

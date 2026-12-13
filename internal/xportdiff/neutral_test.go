// SPDX-License-Identifier: MIT

package xportdiff

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestHashIsStableAndTellsBytesApart(t *testing.T) {
	a1, a2 := Hash([]byte("a")), Hash([]byte("a"))
	if a1 != a2 || a1 == Hash([]byte("b")) || Hash(nil) == Hash([]byte(" ")) {
		t.Error("hash")
	}
	if got := Hash([]byte("abc")); got != "ba7816bf8f01cfea" { // SHA-256 of "abc" begins ba7816bf 8f01cfea 414140de
		t.Errorf("Hash(abc) = %s, want the first 8 bytes of SHA-256", got)
	}
}

func TestNeutralFormRoundTrips(t *testing.T) {
	in := []Record{
		{Type: "0200", Sparte: "030", HasSparte: true, Part: "2", Line: "abcd", Fields: []Field{{Pos: 1, Len: 4, Hash: "h1"}, {Pos: 5, Len: 9, Filler: true, Hash: "h2"}}},
		{Type: "????", Part: "", NoLayout: true},
		{Type: "9999", Part: "1", Fields: []Field{{Pos: 5, Len: 1, Hash: "h3"}}},
	}
	var b bytes.Buffer
	if err := WriteNeutral(&b, in); err != nil {
		t.Fatal(err)
	}
	out, err := ReadNeutral(&b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(in, out) {
		t.Errorf("round trip:\n in %+v\nout %+v", in, out)
	}
}

func TestReadNeutralRefusesWhatWriteNeutralDoesNotWrite(t *testing.T) {
	for name, in := range map[string]string{
		"field before record": "F\t1\t4\t-\th\n",
		"unknown line":        "X\t1\n",
		"short record":        "R\t0200\n",
		"position no number":  "R\t0200\t-\tp1\tlayout\t-\nF\tx\t4\t-\th\n",
	} {
		if _, err := ReadNeutral(strings.NewReader(in)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// failAfter is a writer that fails once n bytes were written.
type failAfter struct{ n int }

func (w *failAfter) Write(p []byte) (int, error) {
	if len(p) > w.n {
		return 0, errors.New("disk full")
	}
	w.n -= len(p)
	return len(p), nil
}

func TestWriteNeutralReturnsTheErrorOfTheWriter(t *testing.T) {
	in := []Record{{Type: "0200", Part: "1", Fields: []Field{{Pos: 1, Len: 4, Hash: "h"}}}}
	for _, n := range []int{0, 25} { // fails at the record line, and at the field line
		if err := WriteNeutral(&failAfter{n: n}, in); err == nil {
			t.Errorf("a writer that fails after %d bytes: no error", n)
		}
	}
}

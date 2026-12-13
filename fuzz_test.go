// SPDX-License-Identifier: MIT

package gdv_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
)

// fuzzSeeds are the framings of the tests.
func fuzzSeeds() []string {
	crlf := rec("0001") + "\r\n" + rec("9999") + "\r\n"
	valid := put("0100", map[int]string{256: "1"})
	return []string{
		"", "\n", "\r", "\x1a", bom, bom + crlf, crlf,
		rec("0001") + "\n" + rec("9999"),
		rec("0001") + rec("9999"), rec("0001") + rec("9999") + "\r\n\x1a",
		rec("0001") + "\r\n\r\n\r\n\x1a", rec("0001") + "\x1a\r\n",
		"short\r\n" + rec("0200") + "ü\n",
		rec("0001") + "\n" + mime("9951", map[int]string{100: "\r\n"}) + "\n" + rec("9999"),
		rec("0001") + mime("9951", map[int]string{100: "\n"}) + rec("9999"),
		rec("0001") + "\n" + strings.Repeat("A", 9000) + "\r\n" + rec("9999"),
		rec("0001") + "\n" + strings.Repeat("A", 4096) + valid + "\n" + valid + "\n",
		put("0100", map[int]string{256: "1", 44: "M\xfcller", 60: "0012", 70: "01012024"}) + "\r\n",
		"9951 abc\n" + rec("9950"), "AB\rCD\n\r\n", rec("0001") + "\r" + rec("9999"),
	}
}

// FuzzInvariants checks what the records of any input promise: lines never go
// backwards, no record is longer than a piece of 4096 bytes, and a record that
// is too long or continues a cut line has no layout, because it does not start at a
// record boundary or its positions are wrong.
func FuzzInvariants(f *testing.F) {
	for _, s := range fuzzSeeds() {
		f.Add([]byte(s))
	}
	c := miniCatalog(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		last := 1
		for r, err := range gdv.NewReader(bytes.NewReader(data), gdv.WithCatalog(orZero(c))).Records() {
			if err != nil {
				t.Fatal(err)
			}
			if r.Line() < last {
				t.Fatalf("line %d after line %d", r.Line(), last)
			}
			last = r.Line()
			n := len(r.Raw())
			cut := slices.Contains(kinds(r), gdv.LineCut)
			if n > 4096 || (n > 256 || cut) && r.Layout() != nil {
				t.Fatalf("record of %d bytes, cut %v, layout %v", n, cut, r.Layout())
			}
		}
	})
}

// FuzzRoundTrip checks the main guarantee: for any input, whatever it is, reading
// and writing gives the same bytes, nothing panics, and every record can be asked
// for its type, issues and fields. The seeds are the framings of the tests.
func FuzzRoundTrip(f *testing.F) {
	for _, s := range fuzzSeeds() {
		f.Add([]byte(s))
	}
	c := miniCatalog(f)
	encodings := []gdv.Encoding{gdv.Latin1, gdv.Latin9, gdv.CP850, gdv.CP437, gdv.Windows1252}
	f.Fuzz(func(t *testing.T, data []byte) {
		var out bytes.Buffer
		w := gdv.NewWriter(&out)
		rd := gdv.NewReader(bytes.NewReader(data), gdv.WithCatalog(orZero(c)), gdv.WithEncoding(encodings[len(data)%len(encodings)]))
		for r, err := range rd.Records() {
			if err != nil {
				t.Fatalf("reading from memory failed: %v", err)
			}
			_ = r.RecordType()
			_ = r.Issues()
			if v, err := r.Field("Name"); err == nil {
				_ = v.Text()
			}
			if err := w.Write(r); err != nil {
				t.Fatal(err)
			}
		}
		if !bytes.Equal(out.Bytes(), data) {
			t.Fatalf("wrote %d bytes that differ from the %d bytes read", out.Len(), len(data))
		}
	})
}

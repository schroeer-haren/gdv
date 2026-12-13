// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

func framing(t *testing.T, g *Gen) map[string][]byte {
	t.Helper()
	files, err := g.framingFiles()
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]byte{}
	for _, f := range files {
		out[f.Name] = f.Data
	}
	return out
}

func rewrite(t *testing.T, records []*gdv.Record) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := gdv.NewWriter(&buf)
	for _, r := range records {
		if err := w.Write(r); err != nil {
			t.Fatal(err)
		}
	}
	return buf.Bytes()
}

// Every framing file reads as the same package of records, the Writer gives it back byte for byte, and
// each one has what it stands for: line feeds only, no line endings at all (blocks of 256 bytes), a
// byte order mark in front, the end-of-file character behind.
func TestRealFramingFilesReadAndWriteBackAsTheirKind(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	files := framing(t, g)
	base, err := g.framingBase("framing/crlf", gdv.CRLF)
	if err != nil {
		t.Fatal(err)
	}
	baseRecords, _ := readPackages(t, g.Cat, base)
	want := len(baseRecords)
	checks := map[string]func(d []byte) string{
		"framing/lf.gdv": func(d []byte) string {
			if bytes.Contains(d, []byte("\r")) || bytes.Count(d, []byte("\n")) != want {
				return fmt.Sprintf("not %d line feeds alone", want)
			}
			return ""
		},
		"framing/block.gdv": func(d []byte) string {
			if len(d) != want*catalog.RecordLen || bytes.ContainsAny(d, "\r\n") {
				return fmt.Sprintf("%d bytes with line endings %v, want %d bytes of blocks", len(d), bytes.ContainsAny(d, "\r\n"), want*catalog.RecordLen)
			}
			return ""
		},
		"framing/bom.gdv": func(d []byte) string {
			if !bytes.HasPrefix(d, byteOrderMark) || bytes.Contains(d[3:], byteOrderMark) {
				return "no byte order mark in front, or one inside"
			}
			return ""
		},
		"framing/eof.gdv": func(d []byte) string {
			if !bytes.HasSuffix(d, endOfFile) || bytes.Count(d, endOfFile) != 1 {
				return "no end-of-file character at the end, or more than one"
			}
			return ""
		},
	}
	for name, check := range checks {
		t.Run(name, func(t *testing.T) {
			d := files[name]
			if msg := check(d); msg != "" {
				t.Error(msg)
			}
			records, packages := readPackages(t, g.Cat, d)
			if len(records) != want || len(packages) != 1 || len(packages[0].Issues()) != 0 {
				t.Fatalf("%d records, %d packages, issues %v; want %d records in one package", len(records), len(packages), packages[0].Issues(), want)
			}
			for _, r := range records {
				if r.Choice().Kind != catalog.Certain || len(r.Issues()) != 0 {
					t.Fatalf("record %d: kind %v, issues %v", r.Line(), r.Choice().Kind, r.Issues())
				}
			}
			if !bytes.Equal(rewrite(t, records), d) {
				t.Error("the Writer does not give the file back")
			}
		})
	}
}

// The CP850 file reads right with the character set it is in: the umlauts are the ones that were
// written, nothing is suspect. Read as ISO-8859-1 the same bytes are flagged, because the umlauts
// of CP850 sit in the control range of ISO-8859-1.
func TestRealCP850FileHoldsUmlautsOnlyItsCharacterSetReadsRight(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	d := framing(t, g)["framing/cp850.gdv"]
	high := 0
	for _, b := range d {
		if b >= 0x80 {
			high++
		}
	}
	if high == 0 {
		t.Fatal("no byte beyond ASCII: the file proves nothing")
	}
	records, _ := readPackages(t, g.Cat, d, gdv.WithEncoding(gdv.CP850))
	suspect, umlauts := 0, 0
	for _, r := range records {
		for _, is := range r.Issues() {
			if is.Kind == gdv.SuspectCharacters {
				suspect++
			}
		}
		if r.Layout() == nil {
			continue
		}
		for f := range r.Layout().Fields() {
			if v, err := r.FieldAt(f.Pos); err == nil && f.Kind == catalog.Alphanumeric {
				for _, c := range v.Text() {
					if c >= 0x80 {
						umlauts++
					}
				}
			}
		}
	}
	if suspect != 0 || umlauts == 0 {
		t.Errorf("read as CP850: %d records suspect, %d umlauts in the text, want none suspect and some umlauts", suspect, umlauts)
	}
	asLatin1, _ := readPackages(t, g.Cat, d)
	flagged := 0
	for _, r := range asLatin1 {
		for _, is := range r.Issues() {
			if is.Kind == gdv.SuspectCharacters {
				flagged++
			}
		}
	}
	if flagged == 0 {
		t.Error("read as ISO-8859-1 nothing is flagged: the file does not tell the two apart")
	}
}

// The UTF-8 file has records over 256 bytes: exactly those with an umlaut in the ISO-8859-1
// original, each reported as too long and without a layout.
func TestRealUTF8FileHasTooLongRecordsWhereTheUmlautsAre(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	d := framing(t, g)["framing/utf8.gdv"]
	base, err := g.framingBase("framing/utf8", gdv.CRLF)
	if err != nil {
		t.Fatal(err)
	}
	want := 0
	for _, line := range bytes.Split(base, []byte("\r\n")) {
		if bytes.ContainsFunc(line, func(r rune) bool { return r >= 0x80 }) {
			want++
		}
	}
	got := 0
	records, _ := readPackages(t, g.Cat, d)
	for _, r := range records {
		for _, is := range r.Issues() {
			if is.Kind == gdv.RecordTooLong {
				got++
				if r.Layout() != nil {
					t.Errorf("record %d is too long and has a layout", r.Line())
				}
			}
		}
	}
	if got != want || want == 0 {
		t.Errorf("%d records too long, want %d (one for each record with an umlaut, and at least one)", got, want)
	}
}

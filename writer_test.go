// SPDX-License-Identifier: MIT

package gdv_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// roundTrip reads the input and writes the records back.
func roundTrip(t *testing.T, input string) string {
	t.Helper()
	var out bytes.Buffer
	w := gdv.NewWriter(&out)
	for r, err := range gdv.NewReader(strings.NewReader(input), gdv.WithCatalog(new(catalog.Catalog))).Records() {
		if err != nil {
			t.Fatal(err)
		}
		if err := w.Write(r); err != nil {
			t.Fatal(err)
		}
	}
	return out.String()
}

func TestWriterGivesBackTheBytesThatWereRead(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"CRLF":                rec("0001") + "\r\n" + rec("9999") + "\r\n",
		"LF":                  rec("0001") + "\n" + rec("9999") + "\n",
		"mixed endings":       rec("0001") + "\n" + rec("0200") + "\r\n" + rec("9999"),
		"no final ending":     rec("0001") + "\r\n" + rec("9999"),
		"short and long":      rec("0001") + "\r\n" + "9999 short\r\n" + rec("0200") + "ü\n",
		"empty lines":         rec("0001") + "\r\n\r\n\n" + rec("9999") + "\n",
		"line over 4 KiB":     rec("0001") + "\n" + strings.Repeat("A", 9000) + "\r\n" + rec("9999"),
		"lone CR in a record": rec("0001") + "\n" + "AB\rCD\n" + rec("9999"),
		"empty file":          "",
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := roundTrip(t, input); got != input {
				t.Errorf("wrote %d bytes that differ from the %d bytes read", len(got), len(input))
			}
		})
	}
}

func TestWriterReportsNilRecordAndWriteErrors(t *testing.T) {
	t.Parallel()
	if err := gdv.NewWriter(&bytes.Buffer{}).Write(nil); err == nil {
		t.Error("writing a nil record gave no error")
	}
	boom := errors.New("disk full")
	var rd *gdv.Record
	for r, err := range gdv.NewReader(strings.NewReader(rec("0001")), gdv.WithCatalog(new(catalog.Catalog))).Records() {
		rd = r
		_ = err
	}
	err := gdv.NewWriter(failingWriter{boom}).Write(rd)
	if !errors.Is(err, boom) || !strings.Contains(err.Error(), "line 1") {
		t.Errorf("error = %v, want the write error naming line 1", err)
	}
}

type failingWriter struct{ err error }

func (f failingWriter) Write([]byte) (int, error) { return 0, f.err }

// A zero Writer and a Writer of a nil destination write nothing and say why, like a FileWriter without a
// destination: a panic of a library on a value that Go lets a caller make is no error message.
func TestWriterWithoutADestinationIsAnInvalidOption(t *testing.T) {
	t.Parallel()
	var records []*gdv.Record
	for r, err := range gdv.NewReader(strings.NewReader(rec("0001")+"\n"), gdv.WithCatalog(new(catalog.Catalog))).Records() {
		if err != nil {
			t.Fatal(err)
		}
		records = append(records, r)
	}
	for name, w := range map[string]*gdv.Writer{"zero value": {}, "nil destination": gdv.NewWriter(nil)} {
		if err := w.Write(records[0]); !errors.Is(err, gdv.ErrInvalidOption) {
			t.Errorf("%s: Write = %v, want ErrInvalidOption", name, err)
		}
	}
}

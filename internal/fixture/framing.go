// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"

	"github.com/schroeer-haren/gdv"
)

// File is one fixture: its path below testdata/fixtures and its bytes. Defects names what a
// broken file has injected, in the words of the expected-results table of the tests.
type File struct {
	Name    string
	Data    []byte
	Defects []string
}

// Marks of a byte order mark and of the end-of-file character some systems append.
var (
	byteOrderMark = []byte{0xEF, 0xBB, 0xBF}
	endOfFile     = []byte{0x1A}
)

// framingBase writes the small package all framing files are made from: one contract of a line,
// one record of every part, the line ending and character set as given.
func (g *Gen) framingBase(name string, ending gdv.LineEnding, opts ...gdv.Option) ([]byte, error) {
	rel, err := g.release("")
	if err != nil {
		return nil, err
	}
	_, data, err := g.portfolioFileEnding(name, rel, []contractSpec{plans(rel, lineA)[1]}, ending, opts...)
	return data, err
}

// utf8Of reads every byte of a file as ISO-8859-1 and writes it as UTF-8: a record with an umlaut
// grows beyond 256 bytes, as a file saved by a program that thinks in UTF-8 does.
func utf8Of(file []byte) []byte {
	out := make([]byte, 0, len(file)+len(file)/8)
	for _, b := range file {
		out = append(out, string(rune(b))...)
	}
	return out
}

// framingFiles makes the files of every framing and character set: line feed, block mode, byte
// order mark, end-of-file character, CP850 and UTF-8. Only the first three of them are whole files
// the writer can write; the others are made from its output.
func (g *Gen) framingFiles() ([]File, error) {
	var out []File
	for _, f := range []struct {
		name   string
		ending gdv.LineEnding
		opts   []gdv.Option
		post   func([]byte) []byte
	}{
		{"framing/lf", gdv.LF, nil, nil},
		{"framing/block", gdv.NoLineEnding, nil, nil},
		{"framing/bom", gdv.CRLF, nil, func(d []byte) []byte { return append(bytes.Clone(byteOrderMark), d...) }},
		{"framing/eof", gdv.CRLF, nil, func(d []byte) []byte { return append(bytes.Clone(d), endOfFile...) }},
		{"framing/cp850", gdv.CRLF, []gdv.Option{gdv.WithEncoding(gdv.CP850)}, nil},
		{"framing/utf8", gdv.CRLF, nil, utf8Of},
	} {
		data, err := g.framingBase(f.name, f.ending, f.opts...)
		if err != nil {
			return nil, err
		}
		if f.post != nil {
			data = f.post(data)
		}
		out = append(out, File{Name: f.name + ".gdv", Data: data})
	}
	return out, nil
}

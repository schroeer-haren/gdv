// SPDX-License-Identifier: MIT

package gdvhtml

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestReadRefusesPagesThatAreNotIso88591(t *testing.T) {
	tests := []struct {
		name   string
		change func(data []byte) []byte
	}{
		{"a byte that only windows-1252 uses", func(d []byte) []byte { return bytes.Replace(d, []byte("Testkapitel"), []byte("Test\x80kapitel"), 1) }},
		{"the highest byte of the control range", func(d []byte) []byte { return bytes.Replace(d, []byte("Testkapitel"), []byte("Test\x9fkapitel"), 1) }},
		{"another encoding declared", func(d []byte) []byte { return bytes.Replace(d, []byte("ISO-8859-1"), []byte("UTF-8"), 1) }},
		{"no encoding declared", func(d []byte) []byte { return bytes.Replace(d, []byte("charset=ISO-8859-1"), []byte("charset="), 1) }},
		{"UTF-8 under the declaration of ISO-8859-1", func(d []byte) []byte {
			return bytes.Replace(d, []byte("Testkapitel"), []byte("Testkapitel \xc3\xa4"), 1)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := oneRecord(page()).fs(t)
			fsys["ds0200.htm"].Data = tt.change(fsys["ds0200.htm"].Data)
			_, err := Read(fsys)
			if !errors.Is(err, ErrFormat) || !strings.Contains(err.Error(), "ds0200.htm") {
				t.Errorf("Read error = %v, want ErrFormat naming the page", err)
			}
		})
	}
}

func TestReadDecodesLatin1Letters(t *testing.T) {
	p := page()
	p.parts = []partFx{partOfSpecs(spec{"Äußerer Übergrößenzuschlag", "AN", 1, "n&auml;chstes Mal"})}
	f := mustRead(t, oneRecord(p)).Parts[0].Fields[0]
	if f.Name != "Äußerer Übergrößenzuschlag" || f.Remark != "nächstes Mal" {
		t.Errorf("name, remark = %q, %q", f.Name, f.Remark)
	}
}

func TestReadAcceptsTheNoBreakSpaceOfIso88591(t *testing.T) {
	fsys := oneRecord(page()).fs(t)
	fsys["ds0200.htm"].Data = bytes.Replace(fsys["ds0200.htm"].Data, []byte("konstant 0200"), []byte("konstant\xa00200"), 1)
	d, err := Read(fsys)
	if err != nil || d.Parts[0].Fields[0].Remark != "konstant 0200" {
		t.Errorf("Read = %+v, %v: the byte 0xA0 is a space", d.Parts, err)
	}
}

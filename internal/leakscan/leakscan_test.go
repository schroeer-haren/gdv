// SPDX-License-Identifier: MIT

package leakscan_test

import (
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/leakscan"
)

func TestCandidatesAreTheWordsWorthLookingFor(t *testing.T) {
	t.Parallel()
	skip := map[string]bool{"Betrag": true}
	data := []byte("0200 Betrag Mustermann Ab 1234 12345678 AAAAAA   M\xfcller\r\nx\x1aMustermann\x00Nonne\n")
	got := leakscan.Candidates(data, skip)
	for _, w := range []string{"Mustermann", "12345678", "Nonne", "M\xfcller", "Müller"} {
		if !got[w] {
			t.Errorf("%q is not a candidate", w)
		}
	}
	for _, w := range []string{"0200", "Betrag", "Ab", "1234", "AAAAAA", "x"} {
		if got[w] {
			t.Errorf("%q is a candidate", w)
		}
	}
}

func TestLeakedFindsAWordInTheFormatsOfTheOutput(t *testing.T) {
	t.Parallel()
	cands := map[string]bool{"Mustermann": true, "Nonne": true}
	for _, out := range []string{
		"f.gdv:2: error KeyUnknown Mustermann",
		`{"file":"f.gdv","field":"Mustermann"}`,
		"(Mustermann)",
		"a,Mustermann;b",
	} {
		if n := leakscan.Leaked(cands, out); n != 1 {
			t.Errorf("%q: %d leaked, want 1", out, n)
		}
	}
	if n := leakscan.Leaked(cands, "f.gdv:2: error KeyUnknown pos 5 len 8 MustermannX"); n != 0 {
		t.Errorf("a longer word is not the word: %d", n)
	}
}

func TestCatalogWordsHaveNamesAndTableTexts(t *testing.T) {
	t.Parallel()
	c, err := catalog.New(catalog.Data{
		Tables:  []catalog.TableData{{Name: "keys", Entries: []catalog.Entry{{Key: "AB", Text: "Eigener Text"}}}},
		Layouts: []catalog.LayoutData{{RecordType: "0200", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Der Betrag", Pos: 50, Len: 2, Table: "keys"}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	words := leakscan.CatalogWords(c)
	for _, w := range []string{"Der", "Betrag", "keys", "AB", "Eigener", "Text"} {
		if !words[w] {
			t.Errorf("%q is no word of the catalog", w)
		}
	}
}

func TestTypeCandidatesAreTheFourDigitsOfLinesThatNoLayoutHas(t *testing.T) {
	t.Parallel()
	data := []byte("4971;x 12\r\n0200 known\n1985\n198\nabcd text\n\n4971 again")
	got := leakscan.TypeCandidates(data, map[string]bool{"0200": true})
	if len(got) != 2 || !got["4971"] || !got["1985"] {
		t.Errorf("candidates %v, want 4971 and 1985", got)
	}
}

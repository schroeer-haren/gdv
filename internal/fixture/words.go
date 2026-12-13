// SPDX-License-Identifier: MIT

package fixture

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The word lists are ours and artificial by construction: every stem, given name and text word holds
// a "q" that is not followed by "u". German "q" is always "qu", so no German surname, place or street
// has one, and no combination of our parts, whatever the endings, can be a real name (stems made of
// ordinary syllables once came out as real surnames: "ordinary but unusual" is not a safe rule).
// Umlauts and the sharp s are in the lists so that the character sets are exercised; every letter is
// in ISO-8859-1 and CP850. Words() lists every combination: tests look for each in the
// sample files, third-party files and name lists.
var (
	stems        = []string{"Zqil", "Xqarn", "Qjel", "Jöqp", "Klüqz", "Gnöqt", "Pföqk", "Trüqv", "Skqor", "Wqey", "Äqbl", "Öqhr", "Übqx", "Hürqn", "Blöqt", "Drqx", "Päqk", "Gräqb"}
	nameEnds     = []string{"huser", "büttel", "ner", "ing", "ler", "stein", "rieder", "wald", "hoff", "meier", "sen", "ow"}
	givenNames   = []string{"Zilqke", "Qxenta", "Ybqo", "Hürqla", "Vqrenn", "Klöqthe", "Jqopa", "Tqross", "Eqwlin", "Gqnita", "Ößqa", "Bqlenke", "Dqramo", "Uqwil", "Xqenda", "Fröqna"}
	middles      = []string{"el", "en", "er", "ing", "le", "ner", "mar", "au"}
	placeEnds    = []string{"hausen", "dorf", "bach", "stedt", "feld", "brück", "weiler", "reuth", "wiese", "tal", "hagen", "höfen", "büttel", "scheid"}
	streetEnds   = []string{"weg", "straße", "gasse", "allee", "platz", "ring", "damm"}
	textWords    = []string{"Zorqbel", "Qxinte", "Vqrelko", "Jöqpke", "Klümqpa", "Gnöqtel", "Pfölqke", "Trüqbes", "Skorqna", "Wqreylo", "Äbqlen", "Öhrqlis", "Übqling", "Hürqnek", "Blöqtza", "Drqamek", "Xqandor", "Größqli", "Fußqlek", "Gräqbis"}
	fallbackWord = "Zqil"
)

// Words returns every word the generators can make, sorted and without duplicates: the surnames,
// given names, places, streets and text words of four or more characters (a name or street also gets
// a given name or a house number; the words checked are the parts).
func Words() []string {
	seen := map[string]bool{}
	add := func(w string) {
		if utf8.RuneCountInString(w) >= 4 {
			seen[w] = true
		}
	}
	for _, st := range stems {
		for _, e := range nameEnds {
			add(st + e)
		}
		for _, m := range middles {
			for _, e := range placeEnds {
				add(st + m + e)
			}
			for _, e := range streetEnds {
				add(st + m + e)
			}
		}
	}
	for _, list := range [][]string{givenNames, textWords} {
		for _, w := range list {
			add(w)
		}
	}
	add(fallbackWord)
	return slices.Sorted(maps.Keys(seen))
}

// join puts parts together; fit makes a text that has at most limit runes by drawing again, and takes
// a short fallback (cut at a letter, never in the middle of a multi-byte rune) if nothing fits.
func fit(limit int, gen func() string, fallback string) string {
	for range 40 {
		if t := gen(); t != "" && utf8.RuneCountInString(t) <= limit {
			return t
		}
	}
	return string([]rune(fallback)[:min(limit, utf8.RuneCountInString(fallback))])
}

// PersonName returns an invented surname and given name, at most limit characters.
func PersonName(s *Stream, limit int) string {
	return fit(limit, func() string {
		if s.Intn(4) == 0 {
			return Pick(s, stems) + Pick(s, nameEnds)
		}
		return Pick(s, stems) + Pick(s, nameEnds) + " " + Pick(s, givenNames)
	}, fallbackWord)
}

// Place returns an invented place name, at most limit characters.
func Place(s *Stream, limit int) string {
	return fit(limit, func() string { return Pick(s, stems) + Pick(s, middles) + Pick(s, placeEnds) }, fallbackWord)
}

// Street returns an invented street with a house number, at most limit characters.
func Street(s *Stream, limit int) string {
	return fit(limit, func() string {
		return Pick(s, stems) + Pick(s, middles) + Pick(s, streetEnds) + " " + strconv.Itoa(s.Range(1, 199))
	}, fallbackWord)
}

// Text returns a few common words, at most limit characters.
func Text(s *Stream, limit int) string {
	return fit(limit, func() string {
		var b strings.Builder
		for range s.Range(1, 3) {
			if b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(Pick(s, textWords))
		}
		return b.String()
	}, fallbackWord)
}

// PostalCode returns a code of the unassigned range 00xxx, which no real place has.
func PostalCode(s *Stream) string { return "00" + pad(s.Intn(1000), 3) }

// InsurerNumber returns an invented insurer number of five digits, always starting with 9.
func InsurerNumber(s *Stream) string { return "9" + pad(s.Intn(10000), 4) }

// IBAN returns a German IBAN with the invented bank code 00000000 and valid check digits.
func IBAN(s *Stream) string {
	bban := "00000000" + pad(s.Intn(1_000_000_000), 9) + strconv.Itoa(s.Intn(10))
	return "DE" + pad(98-mod97(bban+"131400"), 2) + bban // "DE00" with the letters as numbers: D=13, E=14
}

// mod97 is the remainder of a digit string divided by 97, digit by digit (no big numbers).
func mod97(digits string) int {
	rem := 0
	for _, c := range digits {
		rem = (rem*10 + int(c-'0')) % 97
	}
	return rem
}

// PolicyNumber returns an invented policy number in one of several patterns (plain digits, leading
// zeros, slashes, hyphens, letters), at most limit characters.
func PolicyNumber(s *Stream, limit int) string {
	return fit(limit, func() string {
		letters := string(rune('A'+s.Intn(26))) + string(rune('A'+s.Intn(26)))
		switch s.Intn(6) {
		case 0:
			return strconv.Itoa(s.Range(1_000_000, 999_999_999))
		case 1:
			return "00" + pad(s.Intn(10_000_000), 7)
		case 2:
			return letters + pad(s.Intn(1_000_000), 6)
		case 3:
			return pad(s.Intn(10_000), 4) + "/" + pad(s.Intn(1_000_000), 6)
		case 4:
			return pad(s.Intn(100), 2) + "-" + pad(s.Intn(10_000_000), 7)
		default:
			return letters + pad(s.Intn(1000), 3) + "/" + pad(s.Intn(100_000), 5)
		}
	}, "1")
}

// pad writes n with leading zeros to width digits.
func pad(n, width int) string {
	t := strconv.Itoa(n)
	if len(t) >= width {
		return t
	}
	return strings.Repeat("0", width-len(t)) + t
}

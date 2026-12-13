// SPDX-License-Identifier: MIT

package fixture

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// encodable reports whether a text fits ISO-8859-1 and CP850, the two character sets the fixtures
// are written in: every rune is below U+0100 and no control character.
func encodable(s string) bool {
	for _, r := range s {
		if r > 0xFF || r < 0x20 || (r >= 0x7F && r < 0xA0) {
			return false
		}
	}
	return true
}

// Every generator keeps to the length it is given, never returns an empty text, and stays in the
// character sets of the fixtures, for every length a field can have.
func TestWordGeneratorsFitTheirFieldAndTheCharacterSets(t *testing.T) {
	gens := map[string]func(*Stream, int) string{
		"person": PersonName, "street": Street, "place": Place, "policy": PolicyNumber, "text": Text,
	}
	for name, gen := range gens {
		s := NewStream("fit/" + name)
		for limit := 1; limit <= 40; limit++ {
			for range 40 {
				got := gen(s, limit)
				if got == "" || utf8.RuneCountInString(got) > limit || !encodable(got) || got != strings.TrimSpace(got) {
					t.Fatalf("%s(limit %d) = %q", name, limit, got)
				}
			}
		}
	}
}

// Umlauts and the sharp s turn up in the lists, so that the character sets are exercised: every
// one of the seven letters occurs in a sample of each generator that has room for them.
func TestWordListsHoldUmlautsAndSharpS(t *testing.T) {
	s := NewStream("umlauts")
	var all strings.Builder
	for range 3000 {
		all.WriteString(PersonName(s, 30) + Street(s, 30) + Place(s, 25) + Text(s, 30))
	}
	for _, r := range "äöüÄÖÜß" {
		if !strings.ContainsRune(all.String(), r) {
			t.Errorf("%q never occurs", r)
		}
	}
}

// Postal codes come from the unassigned range 00xxx, which no real place has.
func TestPostalCodesAreFromTheUnassignedRange(t *testing.T) {
	s := NewStream("plz")
	re := regexp.MustCompile(`^00\d{3}$`)
	seen := map[string]bool{}
	for range 200 {
		p := PostalCode(s)
		if !re.MatchString(p) {
			t.Fatalf("postal code %q", p)
		}
		seen[p] = true
	}
	if len(seen) < 50 {
		t.Errorf("only %d different postal codes in 200", len(seen))
	}
}

// An IBAN has 22 characters, the invented bank code 00000000, and valid check digits: moving the
// first four characters to the end and reading the letters as 10..35 leaves the remainder 1 when
// divided by 97 (the published rule, computed here with its own loop).
func TestIBANsHaveValidCheckDigits(t *testing.T) {
	s := NewStream("iban")
	for range 100 {
		iban := IBAN(s)
		if len(iban) != 22 || !strings.HasPrefix(iban, "DE") || iban[4:12] != "00000000" {
			t.Fatalf("IBAN %q has the wrong shape", iban)
		}
		rem := 0
		for _, r := range iban[4:] + iban[:4] {
			n := int(r - '0')
			if r >= 'A' {
				n = int(r-'A') + 10
			}
			for _, d := range strconv.Itoa(n) {
				rem = (rem*10 + int(d-'0')) % 97
			}
		}
		if rem != 1 {
			t.Fatalf("IBAN %q: remainder %d, want 1", iban, rem)
		}
	}
}

// Policy numbers come in several invented patterns (digits, slashes, letters, leading zeros), and
// the insurer number has the five characters of its field.
func TestPolicyNumbersVaryInPattern(t *testing.T) {
	s := NewStream("policy")
	shapes := map[string]bool{}
	for range 400 {
		p := PolicyNumber(s, 17)
		shape := regexp.MustCompile(`\d+`).ReplaceAllString(p, "9")
		shape = regexp.MustCompile(`[A-Z]+`).ReplaceAllString(shape, "A")
		shapes[shape] = true
		if n := InsurerNumber(s); len(n) != 5 {
			t.Fatalf("insurer number %q", n)
		}
	}
	for _, want := range []string{"9", "A9", "9/9", "9-9", "A9/9"} {
		if !shapes[want] {
			t.Errorf("pattern %q never occurs, got %v", want, shapes)
		}
	}
}

func TestPolicyNumbersIncludeLeadingZeros(t *testing.T) {
	s := NewStream("policy-zeros")
	for range 400 {
		if strings.HasPrefix(PolicyNumber(s, 17), "00") {
			return
		}
	}
	t.Error("no policy number with leading zeros in 400")
}

// Every word is artificial by construction: it holds a "q" that is not followed by "u", which no
// German name, place or street has (German "q" is always "qu"), so no combination of our parts can be
// a real surname or place, whatever the parts are.
func TestEveryWordIsArtificialByConstruction(t *testing.T) {
	re := regexp.MustCompile(`(?i)q[^u]`)
	words := Words()
	if len(words) < 3000 {
		t.Fatalf("%d words", len(words))
	}
	for _, w := range words {
		if !re.MatchString(w) {
			t.Fatalf("a word of %d characters has no q without u", len(w))
		}
	}
	s := NewStream("artificial")
	for range 500 {
		for _, w := range strings.Fields(PersonName(s, 30) + " " + Street(s, 30) + " " + Place(s, 25)) {
			if len(w) >= 4 && !re.MatchString(w) && !isNumber(w) {
				t.Fatalf("a generated word of %d characters is not artificial", len(w))
			}
		}
	}
}

func isNumber(s string) bool { _, err := strconv.Atoi(s); return err == nil }

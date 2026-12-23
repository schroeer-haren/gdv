// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// minGuarded is the length from which a value counts: shorter ones (a year, a code, a word like
// "Haus") coincide with foreign files by chance.
const minGuarded = 6

// foreignExtensions are files of the cache that are no GDV files.
var foreignExtensions = []string{".zip", ".pdf", ".md", ".xml", ".html", ".htm", ".json", ".tsv", ".sh", ".git", ".sample", ".pack", ".idx"}

// foreignFiles lists the official sample files and the third-party files of the cache, in a fixed
// order: the files ./dev.sh catalog put there, read from disk only, never from the network.
func foreignFiles(t *testing.T) [][]byte {
	t.Helper()
	dir := dataDir()
	var out [][]byte
	roots := []string{filepath.Join(dir, "source"), filepath.Join(dir, "extern")}
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if d.Name() == "_clones" || d.Name() == ".git" || d.Name() == "praxis_tmp" {
					return fs.SkipDir
				}
				return nil
			}
			info, err := d.Info()
			if err != nil || !info.Mode().IsRegular() || info.Size() > 8<<20 || info.Size() < catalog.RecordLen {
				return nil
			}
			if slices.Contains(foreignExtensions, strings.ToLower(filepath.Ext(p))) || !strings.Contains(p, "usterdatei") && root == roots[0] {
				return nil
			}
			data, err := os.ReadFile(p)
			if err == nil {
				out = append(out, data)
			}
			return nil
		})
	}
	return out
}

// valueClass tells apart what a copy would show from what turns up by chance: a text is the first,
// a number of at least six significant digits and a date are the second, and a value of one repeated
// character or a small number padded with zeros is in every file and says nothing.
type valueClass int

const (
	valueText valueClass = iota
	valueNumber
	valueDate
	valueRepeated
)

// guarded is a value of a fixture or of a foreign file, with where it sits (for the generated side).
type guarded struct {
	text  string
	class valueClass
	where string
}

// valuesOf reads a file with the catalog and returns the values of its fields of minGuarded or
// more characters, trimmed; blank ones are none.
func valuesOf(c *catalog.Catalog, name string, data []byte) []guarded {
	var out []guarded
	for r, err := range gdv.NewReader(bytes.NewReader(data), gdv.WithCatalog(c)).Records() {
		if err != nil || r.Layout() == nil {
			continue
		}
		for f := range r.Layout().Fields() {
			v, err := r.FieldAt(f.Pos)
			if err != nil || f.Filler {
				continue
			}
			s := strings.TrimSpace(string(v.Raw()))
			if len(s) < minGuarded {
				continue
			}
			out = append(out, guarded{s, classify(s, f.Kind), name + " line " + strconv.Itoa(r.Line()) + " at " + strconv.Itoa(f.Pos)})
		}
	}
	return out
}

// classify puts a value into its class.
func classify(s string, kind catalog.Kind) valueClass {
	digits, distinct, seen := true, 0, map[byte]bool{}
	for i := range len(s) {
		digits = digits && s[i] >= '0' && s[i] <= '9'
		if !seen[s[i]] {
			seen[s[i]] = true
			distinct++
		}
	}
	switch {
	case distinct == 1 || (digits && len(strings.TrimLeft(s, "0")) < minGuarded):
		return valueRepeated
	case kind == catalog.Date:
		return valueDate
	case digits:
		return valueNumber
	}
	return valueText
}

// foreignValues collects every value of minGuarded or more characters of the given files, read with
// the catalog. The set is kept in memory; nothing of it is ever printed.
func foreignValues(c *catalog.Catalog, files [][]byte) map[string]bool {
	out := map[string]bool{}
	for _, d := range files {
		for _, v := range valuesOf(c, "", d) {
			out[v.text] = true
		}
	}
	return out
}

// copyHits counts, by class, the distinct values per fixture that a foreign file also has, and says
// where the texts are in the fixtures (the generated side: file, line and position, never the value).
func copyHits(c *catalog.Catalog, foreign map[string]bool, fixtures []File) (hits map[valueClass]int, texts []string) {
	hits = map[valueClass]int{}
	for _, f := range fixtures {
		seen := map[string]bool{}
		for _, v := range valuesOf(c, f.Name, f.Data) {
			if !foreign[v.text] || seen[v.text] {
				continue
			}
			seen[v.text] = true
			hits[v.class]++
			if v.class == valueText {
				texts = append(texts, v.where)
			}
		}
	}
	return hits, texts
}

// The fixtures copy nothing from the official sample files and the third-party files of the cache:
// no text of six or more characters is in both (a copied name, place or policy number would be), and
// the numbers and dates that are, which turn up by chance, are not more than two other seeds give
// (dates are compared with twice that and a margin: the window of the generator is a few years, and
// common days fall into it). Only counts are reported, and the foreign values never leave memory. It
// reads the cache, never the network, and is skipped visibly without it (an error with GDV_REQUIRE=1).
func TestRealFixturesCopyNothingFromTheOfficialAndThirdPartyFiles(t *testing.T) {
	c := needRealCatalog(t)
	files := foreignFiles(t)
	gdvLike := 0
	for _, d := range files {
		if bytes.HasPrefix(d, []byte("0001")) {
			gdvLike++
		}
	}
	if len(files) < 20 || gdvLike < 2 {
		if os.Getenv("GDV_REQUIRE") == "1" {
			t.Fatalf("%d foreign files of which %d start like a GDV file, want at least 20 and 2 (./dev.sh catalog): GDV_REQUIRE=1", len(files), gdvLike)
		}
		t.Skipf("only %d foreign files in the cache (./dev.sh catalog): nothing to compare with", len(files))
	}
	foreign := foreignValues(c, files)
	// The files of scripts/sources.tsv give 602 values. A higher bound can only be met with files a cache
	// happens to hold besides them.
	if len(foreign) < 500 {
		t.Fatalf("only %d foreign values: the comparison would prove nothing", len(foreign))
	}
	var primary map[valueClass]int
	other := map[valueClass]int{}
	for _, salt := range []string{"", "second seed/", "third seed/"} {
		fixtures, err := (&Gen{Cat: c, Salt: salt}).All()
		if err != nil {
			t.Fatal(err)
		}
		hits, texts := copyHits(c, foreign, fixtures)
		if salt == "" {
			primary = hits
			if len(texts) > 0 {
				t.Errorf("%d texts of the fixtures are in a foreign file: %v", len(texts), texts)
			}
			continue
		}
		for class, n := range hits {
			other[class] = max(other[class], n)
		}
	}
	t.Logf("%d foreign files (%d start like GDV), %d values; hits of the fixtures: %d texts, %d numbers, %d dates; the most of two other seeds: %d numbers, %d dates",
		len(files), gdvLike, len(foreign), primary[valueText], primary[valueNumber], primary[valueDate], other[valueNumber], other[valueDate])
	if primary[valueNumber] > other[valueNumber] {
		t.Errorf("%d numbers are in a foreign file, other seeds have at most %d", primary[valueNumber], other[valueNumber])
	}
	if primary[valueDate] > 2*other[valueDate]+5 {
		t.Errorf("%d dates are in a foreign file, other seeds have at most %d", primary[valueDate], other[valueDate])
	}
}

// The guard has power: a fixture that is a copy of a foreign file is caught as texts and numbers, and
// the foreign file itself is not changed by looking at it.
func TestRealCopyGuardFindsAForeignFileCopiedAsAFixture(t *testing.T) {
	c := needRealCatalog(t)
	files := foreignFiles(t)
	if len(files) == 0 {
		if os.Getenv("GDV_REQUIRE") == "1" {
			t.Fatal("no foreign files and GDV_REQUIRE=1")
		}
		t.Skip("no foreign files in the cache")
	}
	foreign := foreignValues(c, files)
	best := 0
	var most []byte
	for _, d := range files {
		if n := len(valuesOf(c, "", d)); n > best {
			best, most = n, d
		}
	}
	hits, texts := copyHits(c, foreign, []File{{Name: "copy.gdv", Data: most}})
	if hits[valueText] == 0 || len(texts) != hits[valueText] {
		t.Errorf("a copied file has %d text hits and %d places, want some", hits[valueText], len(texts))
	}
	for _, where := range texts {
		if !strings.HasPrefix(where, "copy.gdv line ") {
			t.Errorf("the report %q does not name the generated side", where)
		}
	}
	blank, _ := copyHits(c, foreign, []File{{Name: "blank.gdv", Data: bytes.Repeat([]byte(" "), 256)}})
	if len(blank) != 0 {
		t.Errorf("a blank file has hits %v", blank)
	}
}

// Short and repeated values are not guarded, long different ones are, and a date is a date.
func TestClassifyValues(t *testing.T) {
	tests := []struct {
		value string
		kind  catalog.Kind
		want  valueClass
	}{
		{"Wendhuser Alwin", catalog.Alphanumeric, valueText},
		{"AB/123456", catalog.Alphanumeric, valueText},
		{"000000", catalog.Alphanumeric, valueRepeated},
		{"AAAAAAAA", catalog.Alphanumeric, valueRepeated},
		{"4711120815", catalog.Alphanumeric, valueNumber},
		{"0000123456", catalog.Numeric, valueNumber},
		{"0000012345", catalog.Numeric, valueRepeated}, // five significant digits: a small amount
		{"15032024", catalog.Date, valueDate},
		{"00000000", catalog.Date, valueRepeated},
	}
	for _, tt := range tests {
		if got := classify(tt.value, tt.kind); got != tt.want {
			t.Errorf("classify(%q, %v) = %v, want %v", tt.value, tt.kind, got, tt.want)
		}
	}
}

// tokens cuts a file into its words: runs of ASCII letters and of bytes from 0x80 up (so the
// umlauts of ISO-8859-1, CP850 and UTF-8 stay inside a word), ASCII letters folded to lower case.
func tokens(data []byte) map[string]int {
	out := map[string]int{}
	start := -1
	for i := 0; i <= len(data); i++ {
		letter := i < len(data) && (data[i] >= 0x80 || data[i]|0x20 >= 'a' && data[i]|0x20 <= 'z')
		switch {
		case letter && start < 0:
			start = i
		case !letter && start >= 0:
			out[foldASCII(data[start:i])]++
			start = -1
		}
	}
	return out
}

func foldASCII(b []byte) string {
	out := bytes.Clone(b)
	for i, c := range out {
		if c >= 'A' && c <= 'Z' {
			out[i] = c + 'a' - 'A'
		}
	}
	return string(out)
}

// encodedWords returns every word of Words() in UTF-8, ISO-8859-1 and CP850, folded as tokens are.
func encodedWords(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, w := range Words() {
		out[foldASCII([]byte(w))] = w
		for _, cm := range []*charmap.Charmap{charmap.ISO8859_1, charmap.CodePage850} {
			enc, err := cm.NewEncoder().String(w)
			if err != nil {
				t.Fatalf("%q is not in %v", w, cm)
			}
			out[foldASCII([]byte(enc))] = w
		}
	}
	return out
}

// No word the generators can make is a word of a sample file or a third-party file of the cache: not a
// name, a place, a street or a text word, in any of the three character sets. A combination of
// ordinary syllables once was a real surname; the rule is checked here for every combination
// (counts only).
func TestRealNoInventedWordIsAWordOfAForeignFile(t *testing.T) {
	needRealCatalog(t)
	files := foreignFiles(t)
	if len(files) < 20 {
		if os.Getenv("GDV_REQUIRE") == "1" {
			t.Fatalf("only %d foreign files and GDV_REQUIRE=1", len(files))
		}
		t.Skipf("only %d foreign files in the cache", len(files))
	}
	words := encodedWords(t)
	hit := map[string]bool{}
	for _, d := range files {
		for tok := range tokens(d) {
			if w, ok := words[tok]; ok {
				hit[w] = true
			}
		}
	}
	if len(hit) != 0 {
		t.Errorf("%d of %d invented words are words of a foreign file", len(hit), len(Words()))
	}
}

// The tokens of a file are cut and folded as the script does, and the check finds a planted word in
// every character set.
func TestTokensAndEncodedWords(t *testing.T) {
	got := tokens([]byte("Abc,DEF 12 gr\xfc\xdfe\r\nxy"))
	for _, want := range []string{"abc", "def", "gr\xfc\xdfe", "xy"} {
		if got[want] != 1 {
			t.Errorf("token %q missing in %v", want, got)
		}
	}
	words := encodedWords(t)
	for _, planted := range [][]byte{[]byte("Größqli"), []byte("Gr\xf6\xdfqli"), []byte("Gr\x94\xe1qli")} {
		found := false
		for tok := range tokens(append([]byte("x "), planted...)) {
			_, ok := words[tok]
			found = found || ok
		}
		if !found {
			t.Errorf("the word %q is not found", planted)
		}
	}
}

// The committed word list is the list of the generators.
func TestWordListIsTheListOfTheGenerators(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "scripts", "fixture-words.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(Words(), "\n") + "\n"; string(data) != got {
		t.Error("scripts/fixture-words.txt is not the list of Words(): ./dev.sh fixtures -words > scripts/fixture-words.txt")
	}
}

// readNameList reads one of the lists ./dev.sh names fetched (public lists of German surnames and
// places, never committed) into a set of folded words. Without the file the test is skipped visibly,
// with GDV_REQUIRE=1 it fails; a file that cannot be read is a failure.
func readNameList(t *testing.T, name string) map[string]bool {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dataDir(), "extern", "names", name))
	switch {
	case err == nil:
	case !errors.Is(err, fs.ErrNotExist):
		t.Fatalf("%s cannot be read: %v", name, err)
	case os.Getenv("GDV_REQUIRE") == "1":
		t.Fatalf("%s is missing (./dev.sh names) and GDV_REQUIRE=1", name)
	default:
		t.Skipf("%s is missing (./dev.sh names): no list of real names to compare with", name)
	}
	out := map[string]bool{}
	for line := range strings.SplitSeq(string(data), "\n") {
		for _, w := range strings.FieldsFunc(line, func(r rune) bool { return r == ' ' || r == '-' || r == ',' || r == '"' }) {
			out[foldASCII([]byte(w))] = true
		}
	}
	return out
}

// No invented word is a real German surname or place: none of the 7,000 surnames of the category of
// Wiktionary and none of the 11,000 municipalities of Wikidata (counts only; the words are artificial
// by construction, this is the check from outside). The lists are partial, so this proves the absence
// of what they hold, not of every name.
func TestRealNoInventedWordIsARealSurnameOrPlace(t *testing.T) {
	surnames, places := readNameList(t, "surnames.txt"), readNameList(t, "places.txt")
	if len(surnames) < 5000 || len(places) < 10000 {
		t.Fatalf("%d surnames and %d places: the lists are incomplete (./dev.sh names)", len(surnames), len(places))
	}
	hitSurnames, hitPlaces := 0, 0
	for _, w := range Words() {
		f := foldASCII([]byte(w))
		if surnames[f] {
			hitSurnames++
		}
		if places[f] {
			hitPlaces++
		}
	}
	t.Logf("%d words against %d surnames and %d places: %d and %d hits", len(Words()), len(surnames), len(places), hitSurnames, hitPlaces)
	if hitSurnames+hitPlaces != 0 {
		t.Errorf("%d invented words are real surnames and %d real places", hitSurnames, hitPlaces)
	}
}

// The check has power: the old stems, written as real names, are found in a list that holds them.
func TestNameListCheckFindsAWordThatIsInTheList(t *testing.T) {
	list := map[string]bool{foldASCII([]byte(Words()[0])): true}
	hits := 0
	for _, w := range Words() {
		if list[foldASCII([]byte(w))] {
			hits++
		}
	}
	if hits != 1 {
		t.Errorf("%d hits, want 1", hits)
	}
}

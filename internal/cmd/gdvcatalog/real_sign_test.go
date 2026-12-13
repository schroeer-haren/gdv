// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
)

// The sign rule (docs/architecture.md): the counts that the rule
// of catalog.Layout.Sign rests on. The pages are counted by their own rows (a
// field is called "Vorzeichen"), the catalog by the rule; the two must agree
// except for the one counted field. Only counts are checked, never values of the
// files.

// signCounts are the fields of a description whose name starts with
// "Vorzeichen": all of them, those with the keys "+" and "-" of their inline
// table, and those directly behind a numeric field (the byte before the sign is
// the last byte of that field: no gap).
type signCounts struct{ named, plusMinus, behindANumber int }

func countSigns(d gdvdesc.Description, data catalog.Data) signCounts {
	var n signCounts
	for pi := range d.Parts {
		for _, f := range d.Parts[pi].Fields {
			if !strings.HasPrefix(f.Name, "Vorzeichen") {
				continue
			}
			n.named++
			var keys []string
			for _, e := range f.Entries {
				keys = append(keys, e.Key)
			}
			slices.Sort(keys)
			if slices.Equal(keys, []string{"+", "-"}) && f.Appendix == 0 {
				n.plusMinus++
			}
		}
	}
	for li := range data.Layouts {
		l := &data.Layouts[li]
		for i, f := range l.Fields {
			if i > 0 && strings.HasPrefix(f.Name, "Vorzeichen") && l.Fields[i-1].Kind == catalog.Numeric && l.Fields[i-1].End()+1 == f.Pos {
				n.behindANumber++
			}
		}
	}
	return n
}

// alwaysNegativeLayouts counts the layouts of the data with an amount marked
// always negative, and the amounts themselves.
func alwaysNegativeLayouts(data catalog.Data) (layouts, amounts int) {
	for li := range data.Layouts {
		l := &data.Layouts[li]
		before := amounts
		for _, f := range l.Fields {
			if f.AlwaysNegative {
				amounts++
			}
		}
		if amounts > before {
			layouts++
		}
	}
	return layouts, amounts
}

// remarksNamingASign counts the numeric fields whose remark speaks of a sign
// ("negativ", "positiv", "Vorzeichen", "Minus", "Plus") although no sign field
// follows them: the reverse direction of the pairing rule. Fields marked
// always negative are counted apart.
func remarksNamingASign(d gdvdesc.Description) (unpaired int) {
	words := regexp.MustCompile(`(?i)negativ|positiv|vorzeichen|minus|plus`)
	for pi := range d.Parts {
		p := &d.Parts[pi]
		for i, f := range p.Fields {
			if f.Kind != catalog.Numeric || !words.MatchString(f.Remark) {
				continue
			}
			if i+1 < len(p.Fields) && strings.HasPrefix(p.Fields[i+1].Name, "Vorzeichen") {
				continue
			}
			unpaired++
		}
	}
	return unpaired
}

// signsFound counts the amounts of the catalog that have a sign field.
func signsFound(c *catalog.Catalog) int {
	n := 0
	for l := range c.Layouts() {
		for f := range l.Fields() {
			if _, ok := l.Sign(f); ok {
				n++
			}
		}
	}
	return n
}

// 52 sign fields in 2005 and 2007, 62 from 2009 on (the 62 of the plan are 2023
// only), 37 in the statements: every one sits directly behind a numeric field.
// All have the keys "+" and "-" except one field of 0410 named "Vorzeichen"
// with "0 = nein 1 = ja" (in every release but the statements). Layout.Sign finds exactly the others:
// the rule by position and table agrees with the count by name, so no sign
// is missed and no flag is taken for one. The "55 fields with the table of
// signs" of docs/edge-cases.md are 54 in 2023.
func TestRealSignFieldsSitDirectlyBehindTheirAmountInEveryRelease(t *testing.T) {
	for _, tt := range []struct {
		name  string
		of    func(*testing.T) *official
		named int
		flags int
		// negative is the count of layouts, and of amounts, whose remark says "Immer negativ"
		negativeLayouts int
	}{
		{"2005", realRelease2005, 52, 1, 0},
		{"2007", realRelease2007, 52, 1, 0},
		{"2009", realRelease2009, 62, 1, 2},
		{"2013", realRelease2013, 62, 1, 2},
		{"2015", realRelease2015, 62, 1, 2},
		{"2018", realRelease2018, 62, 1, 2},
		{"2023", realOfficial, 62, 1, 2},
		{"statements", realStatement, 37, 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o := tt.of(t)
			n := countSigns(o.desc, o.data)
			if n.named != tt.named || n.behindANumber != tt.named || n.plusMinus != tt.named-tt.flags {
				t.Errorf("%d fields named Vorzeichen, %d behind a numeric field, %d with the keys + and -; want %d, %d, %d",
					n.named, n.behindANumber, n.plusMinus, tt.named, tt.named, tt.named-tt.flags)
			}
			if got := signsFound(o.catalog); got != tt.named-tt.flags {
				t.Errorf("Layout.Sign finds %d signs, want %d", got, tt.named-tt.flags)
			}
			// the reverse direction: a remark that names a sign, an amount without a sign
			// field: only the amounts of 0220.580 parts 3 and 4 (from 2009), all marked
			layouts, amounts := alwaysNegativeLayouts(o.data)
			if unpaired := remarksNamingASign(o.desc); unpaired != amounts || layouts != tt.negativeLayouts || amounts != tt.negativeLayouts {
				t.Errorf("%d amounts with a remark about a sign and no sign field, %d marked always negative in %d layouts; want %d of each",
					unpaired, amounts, layouts, tt.negativeLayouts)
			}
		})
	}
}

// Every sign of the sample files and of the third-party files reads: the byte is
// "+", "-" or blank, blank stands only with a zero or blank amount, and "-" only
// with a zero amount (asserted below, counts only). Decimal reads every one
// of them except those whose amount is blank (no number). The same counts were seen
// in files in practice (docs/edge-cases.md); they are not in the cache.
func TestRealSignBytesInTheFilesAreReadableByTheRule(t *testing.T) {
	_, c := mergedAll(t)
	home := dataDir(os.Getenv)
	var files []string
	for _, p := range []string{"source/musterdatei_041222.txt", "source/musterdatei_kfzantrag.txt"} {
		files = append(files, cached(t, strings.TrimPrefix(p, "source/")))
	}
	seen := map[[32]byte]bool{}
	for _, pat := range []string{"extern/gdv.xport/*", "extern/opengdv/*", "extern/github-csanders194/*"} {
		dir := filepath.Join(home, filepath.Dir(pat))
		switch prerequisite(os.Getenv, dir) {
		case "fail":
			t.Fatalf("%s is missing (./dev.sh catalog) and GDV_REQUIRE=1", dir)
		case "skip":
			t.Skipf("%s is missing (./dev.sh catalog)", dir)
		}
		m, err := filepath.Glob(filepath.Join(home, pat))
		if err != nil {
			t.Fatal(err)
		}
		slices.Sort(m)
		for _, p := range m {
			b, err := os.ReadFile(p)
			if err != nil || len(b) == 0 {
				continue
			}
			if h := sha256.Sum256(b); !seen[h] {
				seen[h] = true
				files = append(files, p)
			}
		}
	}
	instances, blankAmounts := 0, 0
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for rec, err := range gdv.NewReader(bytes.NewReader(b), gdv.WithCatalog(c)).Records() {
			if err != nil {
				t.Fatal(err)
			}
			l := rec.Layout()
			if l == nil {
				continue
			}
			for f := range l.Fields() {
				sign, ok := l.Sign(f)
				if !ok {
					continue
				}
				instances++
				amount, errA := rec.FieldAt(f.Pos)
				signValue, errS := rec.FieldAt(sign.Pos)
				if errA != nil || errS != nil {
					t.Fatalf("line %d: fields of the rule are not readable: %v %v", rec.Line(), errA, errS)
				}
				raw := signValue.Raw()
				_, err := amount.Decimal()
				blank := len(bytes.Trim(amount.Raw(), " ")) == 0
				zero := len(bytes.Trim(amount.Raw(), " 0")) == 0
				if len(raw) != 1 || !slices.Contains([]string{"+", "-", " "}, string(raw)) {
					t.Errorf("line %d: %s at %d: a sign byte that is neither +, - nor blank", rec.Line(), rec.RecordType(), sign.Pos)
				}
				if string(raw) == "-" && !zero {
					t.Errorf("line %d: %s at %d: a negative amount that is not zero", rec.Line(), rec.RecordType(), f.Pos)
				}
				if string(raw) == " " && !zero {
					t.Errorf("line %d: %s at %d: a blank sign with an amount that is not zero", rec.Line(), rec.RecordType(), f.Pos)
				}
				switch {
				case blank:
					blankAmounts++
					if err == nil {
						t.Errorf("line %d: a blank amount read as a number", rec.Line())
					}
				case err != nil:
					t.Errorf("line %d: %s at %d: sign byte %q with an amount that is no blank: %v", rec.Line(), rec.RecordType(), f.Pos, raw, err)
				}
			}
		}
	}
	t.Logf("%d sign fields in %d files, %d with a blank amount", instances, len(files), blankAmounts)
	if instances == 0 {
		t.Error("no sign field in any file")
	}
}

// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

// The rule for a number whose page states no decimal places. A value that is 100 times too large is the worst mistake
// a reader can make, so no scale is ever guessed:
//
//	(a) the same field in another release, or a field of the same name and length in another record type, states decimals
//	    (also "(9,0 Stellen)"): the catalog reads the field with them, and that page is the evidence;
//	(b) otherwise, if the field is an amount, a rate or a percentage: Field.DecimalsUnstated;
//	(c) counts, years, keys, dates and measures stay whole numbers.
//
// amountLike is the independent judgement of (b) and (c) by the name of the field.
var (
	moneyName = regexp.MustCompile(`(?i)währung|\bWE\b|prozent|beitragss|summe|kosten|tagegeld|heilkosten|^tod\b|invalid|operation|entschädig|rente|selbstbeteilig|leistungen|guthaben|zuschlag|kaufswert|betrag|bewertungsreserve`)
	wholeName = regexp.MustCompile(`(?i)lfd|laufende|anzahl|art der|art des|kategorie|bezug|nummer|jahr|alter|termin|dauer|zeitraum|abstand|tage\b|rhythm|fälligkeit|schlüssel|kennziffer|laufzeit|klasse|status|schäden aus rückstufung|erstattung op|erhöhung|gültig|beginn`)
	stated    = regexp.MustCompile(`Stellen|Ganzzahlig|\(\s*\d+\s*,\s*\d+\s*\)`)
)

func amountLike(name string) bool { return moneyName.MatchString(name) && !wholeName.MatchString(name) }

// statesDecimals reports whether the remark of a row states decimal places.
func statesDecimals(remark string) bool { return stated.MatchString(remark) }

func TestAmountLikeNames(t *testing.T) {
	for name, want := range map[string]bool{
		"Versicherungssumme in Währungseinheiten":                        true,
		"Deckungssumme 1 in Tausend Währungseinheiten":                   true,
		"Risikozuschlag 1 in Prozent":                                    true,
		"KH-Beitragssätze":                                               true,
		"Frei vereinbarte Selbstbeteiligung in Währungseinheiten für KH": true,
		"Tagegeld (Risiko 1)":                                            true,
		"Feste Rente":                                                    true,
		"Prämienrichtzahl":                                               false,
		"Schäden aus Rückstufung":                                        false,
		"Anzahl der Schäden im Vorjahr":                                  false,
		"Laufzeit in Jahren":                                             false,
		"Eintrittsalter":                                                 false,
		"Rückkaufswert gültig am":                                        false,
		"Erstattung OP":                                                  false,
		"Sparte":                                                         false,
		"Lfd. Nummer der Deklaration":                                    false,
		"Nächste Erhöhung":                                               false,
		"Kilometerstand bei Erwerb":                                      false,
	} {
		if got := amountLike(name); got != want {
			t.Errorf("amountLike(%q) = %t, want %t", name, got, want)
		}
	}
	for remark, want := range map[string]bool{
		"(9,0 Stellen)": true, "Ganzzahlig": true, "Betrag (12,2)": true, "(3,2 Stellen)": true, "Zum Stichtag aus Feld": false, "": false,
	} {
		if got := statesDecimals(remark); got != want {
			t.Errorf("statesDecimals(%q) = %t, want %t", remark, got, want)
		}
	}
}

// Every amount, rate and percentage of every release whose own page states no decimal places is read with decimals that
// another page states for it, or is marked DecimalsUnstated; and a field is marked only if no page states decimals for it.
func TestRealAmountsWithoutStatedDecimalsAreMarked(t *testing.T) {
	releases := map[string]*official{
		"2005": realRelease2005(t), "2007": realRelease2007(t), "2009": realRelease2009(t), "2013": realRelease2013(t),
		"2015": realRelease2015(t), "2018": realRelease2018(t), "2023": realOfficial(t),
	}
	// the evidence of rule (a): the same field by name in the part, the same name and length in another record type, and
	// the same place (position and length) in the part, which finds a field that a release renamed
	statedID, statedNameLen, statedPlace := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, o := range releases {
		for _, p := range o.desc.Parts {
			pos := 1
			for _, f := range p.Fields {
				at := pos
				if f.Pos != 0 {
					at = f.Pos
				}
				pos = at + f.Len
				if f.Kind == catalog.Numeric && !f.Placeholder && (f.Decimals != 0 || statesDecimals(f.Remark)) {
					id := partID(p.RecordType, p.Line, p.Subtype, p.Number)
					statedID[id+"|"+squash(f.Name)] = true
					statedNameLen[squash(f.Name)+fmt.Sprint(f.Len)] = true
					statedPlace[fmt.Sprintf("%s|%d|%d", id, at, f.Len)] = true
				}
			}
		}
	}
	// no page states these, but the comparison with their repetition in 0221 does: whole currency units
	// (docs/edge-cases.md, "Motor deductibles")
	wholeUnits := map[string]bool{"0220.052./1@128": true, "0220.052./1@151": true, "0220.053./1@116": true}
	marked, whole := 0, 0
	for year, o := range releases {
		for pi, p := range o.desc.Parts {
			byPos := map[int]catalog.Field{}
			for _, cf := range o.data.Layouts[pi].Fields {
				byPos[cf.Pos] = cf
			}
			pos := 1
			for _, f := range p.Fields {
				at := pos
				if f.Pos != 0 {
					at = f.Pos
				}
				pos = at + f.Len
				if f.Kind != catalog.Numeric || f.Placeholder || f.Decimals != 0 || statesDecimals(f.Remark) {
					continue
				}
				cf := byPos[at]
				evidence := statedID[partID(p.RecordType, p.Line, p.Subtype, p.Number)+"|"+squash(f.Name)] || statedNameLen[squash(f.Name)+fmt.Sprint(f.Len)] ||
					statedPlace[fmt.Sprintf("%s|%d|%d", partID(p.RecordType, p.Line, p.Subtype, p.Number), at, f.Len)]
				where := fmt.Sprintf("release %s %s at %d %q", year, partID(p.RecordType, p.Line, p.Subtype, p.Number), at, f.Name)
				switch {
				case wholeUnits[fmt.Sprintf("%s@%d", partID(p.RecordType, p.Line, p.Subtype, p.Number), at)]:
					if cf.DecimalsUnstated || cf.Decimals != 0 {
						t.Errorf("%s: a motor deductible of whole currency units must have 0 decimals", where)
					}
					whole++
				case cf.DecimalsUnstated && evidence:
					t.Errorf("%s: marked DecimalsUnstated, but another page states decimals for the field", where)
				case cf.DecimalsUnstated && !amountLike(f.Name):
					t.Errorf("%s: marked DecimalsUnstated, but it is no amount, rate or percentage", where)
				case cf.DecimalsUnstated:
					marked++
				case amountLike(f.Name) && !evidence && cf.Decimals == 0:
					t.Errorf("%s: an amount without any stated decimals must be DecimalsUnstated", where)
				default:
					whole++
				}
			}
		}
	}
	t.Logf("%d fields marked over all releases, %d whole numbers", marked, whole)
	if marked == 0 {
		t.Error("no field is marked: the test saw nothing")
	}
}

func partID(recordType, line, subtype, part string) string {
	return recordType + "." + line + "." + subtype + "/" + part
}

func squash(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), " ") }

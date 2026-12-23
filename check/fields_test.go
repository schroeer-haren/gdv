// SPDX-License-Identifier: MIT

package check_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/check"
)

// The fields of the toy layout 0200 part 1 (helper_test.go), as the catalog describes them.
var (
	fieldAmount = catalog.Field{Name: "Betrag", Pos: 50, Len: 8, Kind: catalog.Numeric, Decimals: 2}
	fieldDate   = catalog.Field{Name: "Beginn", Pos: 60, Len: 8, Kind: catalog.Date}
	fieldKey    = catalog.Field{Name: "Schlüssel", Pos: 70, Len: 2, Table: "keys"}
	fieldNumKey = catalog.Field{Name: "Zahlschlüssel", Pos: 72, Len: 2, Kind: catalog.Numeric, Table: "keys"}

	fieldPerils   = catalog.Field{Name: "Gefahren", Pos: 120, Len: 10, Table: "perils"}
	fieldDiseases = catalog.Field{Name: "Erkrankungen", Pos: 130, Len: 6, Table: "diseases"}
	fieldBranch   = catalog.Field{Name: "Wagnisart", Pos: 150, Len: 6, Table: "branches"}
	fieldEmpty    = catalog.Field{Name: "Leer", Pos: 160, Len: 4, Table: "empty"}
	fieldBlank    = catalog.Field{Name: "Nurleer", Pos: 170, Len: 4, Table: "blank"}
)

// with returns valid() with the given bytes replaced.
func with(at map[int]string) map[int]string {
	out := valid()
	for pos, s := range at {
		out[pos] = s
	}
	return out
}

// fieldFindings checks one contract record in a package of its own and returns the findings of its line.
func fieldFindings(t *testing.T, c *catalog.Catalog, record string) []check.Finding {
	t.Helper()
	var out []check.Finding
	all := check.Package(onePackage(t, c, file(header(), record, trailer("1"))), gdv.WithCatalog(orZero(c)))
	for i := range all {
		if all[i].Line == 2 {
			out = append(out, all[i])
		}
	}
	return out
}

func fieldFinding(rule check.Rule, sev check.Severity, f catalog.Field) check.Finding {
	return check.Finding{Rule: rule, Severity: sev, Line: 2, RecordType: "0200", Part: "1", Field: f}
}

func TestFieldRulesOfNumbersDatesSignsAndKeys(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	for _, row := range []struct {
		name string
		at   map[int]string
		want []check.Finding
	}{
		{"everything valid", nil, nil},
		{"a number with a letter", map[int]string{50: "0000x234"}, []check.Finding{fieldFinding(check.NumberInvalid, check.Error, fieldAmount)}},
		{"a number with a blank between digits", map[int]string{50: "0000 234"}, []check.Finding{fieldFinding(check.NumberInvalid, check.Error, fieldAmount)}},
		{"a number with a blank behind its digits", map[int]string{50: "1234    "}, []check.Finding{fieldFinding(check.NumberLeftAligned, check.Warning, fieldAmount)}},
		{"zeros with blanks behind them are left aligned too", map[int]string{50: "000000  "}, []check.Finding{fieldFinding(check.NumberLeftAligned, check.Warning, fieldAmount)}},
		{"a number with blanks in front", map[int]string{50: "    1234"}, []check.Finding{fieldFinding(check.NumberBlankPadded, check.Warning, fieldAmount)}},
		{"a number of blanks", map[int]string{50: "        ", 58: " "}, []check.Finding{fieldFinding(check.NumberBlank, check.Info, fieldAmount)}},
		{"a number of 20 digits is valid", map[int]string{90: "12345678901234567890"}, nil},
		{"an impossible day", map[int]string{60: "31022024"}, []check.Finding{fieldFinding(check.DateInvalid, check.Error, fieldDate)}},
		{"a date of letters", map[int]string{60: "TTMMJJJJ"}, []check.Finding{fieldFinding(check.DateInvalid, check.Error, fieldDate)}},
		{"a date of zeros is valid", map[int]string{60: "00000000"}, nil},
		{"a date of blanks", map[int]string{60: "        "}, []check.Finding{fieldFinding(check.DateBlank, check.Info, fieldDate)}},
		{"a date with the year blank", map[int]string{60: "0101    "}, []check.Finding{fieldFinding(check.DateBlankPadded, check.Warning, fieldDate)}},
		{"a sign that is none", map[int]string{58: "x"}, []check.Finding{fieldFinding(check.SignInvalid, check.Warning, fieldAmount)}},
		{"a blank sign behind an amount", map[int]string{58: " "}, []check.Finding{fieldFinding(check.SignInvalid, check.Warning, fieldAmount)}},
		{"a blank sign behind a zero amount", map[int]string{50: "00000000", 58: " "}, nil},
		{"a minus sign", map[int]string{58: "-"}, nil},
		{"an amount that is always negative has no sign to check", map[int]string{80: "000100", 86: " "}, nil},
		{"a key that is not in the table", map[int]string{70: "Z "}, []check.Finding{fieldFinding(check.KeyUnknown, check.Warning, fieldKey)}},
		{"a key the table lists twice", map[int]string{70: "C "}, nil},
		{"an empty key is no key", map[int]string{70: "  "}, nil},
		{"a numeric key of blanks is no key", map[int]string{72: "  "}, []check.Finding{fieldFinding(check.NumberBlank, check.Info, fieldNumKey)}},
		{"a numeric key with a blank in front is the key with a zero", map[int]string{72: " 7"}, []check.Finding{fieldFinding(check.NumberBlankPadded, check.Warning, fieldNumKey)}},
		{"a numeric key that is not listed", map[int]string{72: "99"}, []check.Finding{fieldFinding(check.KeyUnknown, check.Warning, fieldNumKey)}},
		{"a key of zeros that the table does not list", map[int]string{70: "00"}, []check.Finding{fieldFinding(check.KeyZero, check.Info, fieldKey)}},
		{"a zero with a blank behind it", map[int]string{70: "0 "}, []check.Finding{fieldFinding(check.KeyZero, check.Info, fieldKey)}},
		{"a number of zeros is no value, so no key is asked", map[int]string{72: "00"}, nil},
		{"a zero that the table lists is a key like any other", map[int]string{180: "0"}, nil},
		{"a sign that is no key is reported once, as a sign", map[int]string{58: "x", 50: "00000001"}, []check.Finding{fieldFinding(check.SignInvalid, check.Warning, fieldAmount)}},
		{
			"two findings in the order of the positions",
			map[int]string{72: "99", 50: "0000x234"},
			[]check.Finding{fieldFinding(check.NumberInvalid, check.Error, fieldAmount), fieldFinding(check.KeyUnknown, check.Warning, fieldNumKey)},
		},
		{"a filler is not read", map[int]string{115: "ab  "}, nil},
	} {
		got := fieldFindings(t, c, line("0200", '1', with(row.at)))
		if !slices.Equal(got, row.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", row.name, got, row.want)
		}
	}
}

// A field finding on a record whose layout is a guess is at most a warning and says so; an info stays an info.
func TestFieldFindingsOnAGuessedLayoutAreAtMostWarnings(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	// the part number is blank: the first part is assumed (NumberEmpty), which makes the layout a guess
	record := line("0200", 0, with(map[int]string{50: "0000x234", 60: "        "}))
	var got []check.Finding
	all := fieldFindings(t, c, record)
	for i := range all {
		if all[i].Rule != check.NumberEmpty {
			got = append(got, all[i])
		}
	}
	want := []check.Finding{fieldFinding(check.NumberInvalid, check.Warning, fieldAmount), fieldFinding(check.DateBlank, check.Info, fieldDate)}
	for i := range want {
		want[i].Guessed = true
	}
	if !slices.Equal(got, want) {
		t.Errorf("\n got %+v\nwant %+v", got, want)
	}
}

// Bytes behind the end of a short record are not blanks the writer put there, so no field that reaches over the
// end is read; a record that is too long has no layout and no fields (after a multi-byte character every position
// is wrong).
func TestFieldsBehindTheEndOfARecordAreNotChecked(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	cut := line("0200", '1', with(map[int]string{50: "0000x234"}))[:65] // the date at 60 to 67 is cut
	got := rules(fieldFindings(t, c, cut))
	if !slices.Equal(got, []check.Rule{check.NumberEmpty, check.RecordTooShort, check.NumberInvalid}) {
		t.Errorf("short record (its part number is cut off, so the layout is assumed): %v", got)
	}
	long := line("0200", '1', with(map[int]string{50: "0000x234"})) + strings.Repeat("y", 10)
	got = rules(fieldFindings(t, c, long))
	if !slices.Equal(got, []check.Rule{check.RecordTooLong}) {
		t.Errorf("long record: %v", got)
	}
}

// A count that is no number is a finding of the field, once, and nothing to compare.
func TestTrailerCountThatIsNoNumberIsANumberFinding(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	got := check.Package(onePackage(t, c, file(header(), contractRecord(), trailer("ABCDEFGHIJ"))), gdv.WithCatalog(orZero(c)))
	want := check.Finding{
		Rule: check.NumberInvalid, Severity: check.Error, Line: 3, RecordType: "9999", Part: "1",
		Field: catalog.Field{Name: "Anzahl", Pos: 5, Len: 10, Kind: catalog.Numeric},
	}
	var onTrailer []check.Finding
	for i := range got {
		if got[i].Line == 3 {
			onTrailer = append(onTrailer, got[i])
		}
	}
	if len(onTrailer) != 1 || onTrailer[0] != want {
		t.Errorf("findings of the trailer %+v, want [%+v]", onTrailer, want)
	}
}

// A field that holds several keys of one width ("10 x 1 Stelle", "15 x 2 Stellen" in the remarks of
// the description) is checked key by key: the whole content is no key, and each key that is there
// must be listed. A field that no key can fill, because every key is longer, is not checked: the
// table is not one of its values. A field that is longer than its keys but no whole number of them
// is checked as one key as before.
func TestKeyRulesOfAFieldThatHoldsSeveralKeys(t *testing.T) {
	t.Parallel()
	c := toyCatalog(t)
	unknown := func(f catalog.Field) []check.Finding {
		return []check.Finding{fieldFinding(check.KeyUnknown, check.Warning, f)}
	}
	zero := func(f catalog.Field) []check.Finding {
		return []check.Finding{fieldFinding(check.KeyZero, check.Info, f)}
	}
	for _, row := range []struct {
		name string
		at   map[int]string
		want []check.Finding
	}{
		{"keys of one byte, all listed", map[int]string{120: "BEFGH     "}, nil},
		{"keys of one byte with blanks between them", map[int]string{120: "B E  H    "}, nil},
		{"keys of one byte, the last one unknown", map[int]string{120: "BEFGX     "}, unknown(fieldPerils)},
		{"keys of one byte, one unknown among five", map[int]string{120: "BXFXH     "}, unknown(fieldPerils)},
		{"keys of two bytes, all listed", map[int]string{130: "010203"}, nil},
		{"keys of two bytes, one listed", map[int]string{130: "02    "}, nil},
		{"keys of two bytes, the second unknown", map[int]string{130: "0109  "}, unknown(fieldDiseases)},
		{"a blank field is no key", map[int]string{130: "      "}, nil},
		{"only zeros where keys are expected", map[int]string{130: "000000"}, zero(fieldDiseases)},
		{"listed keys and zeros", map[int]string{130: "0100  "}, zero(fieldDiseases)},
		{"a zero among keys of one byte", map[int]string{120: "B0E       "}, zero(fieldPerils)},
		{"an unknown key after zeros is still unknown", map[int]string{130: "000009"}, unknown(fieldDiseases)},
		{"every key is longer than the field: not checked", map[int]string{140: "999"}, nil},
		{"longer than the keys but no whole number of them: one key as before, listed", map[int]string{150: "1234  "}, nil},
		{"a table without any key lists nothing: the content is no listed key", map[int]string{160: "AB  "}, unknown(fieldEmpty)},
		{"a table of the empty key only lists no key either", map[int]string{170: "AB  "}, unknown(fieldBlank)},
		{"longer than the keys but no whole number of them: one key as before, unknown", map[int]string{150: "999999"}, unknown(fieldBranch)},
	} {
		got := fieldFindings(t, c, line("0200", '1', with(row.at)))
		if !slices.Equal(got, row.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", row.name, got, row.want)
		}
	}
}

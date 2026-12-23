// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// sevenReleases are the releases the supplements are written for, oldest first.
var sevenReleases = []string{"2005-02-16", "2007-05-15", "2009-11-01", "2013-07-01", "2015-06-01", "2018-07-01", "2023-12-01"}

// yearsOf names the releases of sevenReleases a scope covers by their years.
func yearsOf(sc scope) string {
	var years []string
	for _, r := range sevenReleases {
		if sc.covers(r) {
			years = append(years, r[:4])
		}
	}
	return strings.Join(years, " ")
}

// rowsByScope lists every row of every supplement, by the releases it covers.
func rowsByScope() map[string][]string {
	s := newSupplements()
	out := map[string][]string{}
	add := func(sc scope, label string) {
		k := yearsOf(sc)
		out[k] = append(out[k], label)
	}
	for _, r := range s.subtypes {
		add(nil, "S1 line "+r.line)
	}
	for i := range s.weak {
		r := &s.weak[i]
		add(r.scope, fmt.Sprintf("%s %s.%s/%s @%d", r.id, r.recordType, r.line, r.part, r.evidence.pos))
	}
	for i := range s.splits {
		add(nil, s.splits[i].key())
	}
	for i := range s.decimals {
		if s.decimals[i].amount {
			continue // group Y is looked for in every release, not required, and has its own test
		}
		add(s.decimals[i].scope, s.decimals[i].key())
	}
	for i := range s.tableDrops {
		add(s.tableDrops[i].scope, s.tableDrops[i].key())
	}
	for i := range s.groups {
		add(s.groups[i].scope, "S5 "+s.groups[i].text)
	}
	for i := range s.headings {
		add(s.headings[i].scope, "S6 heading "+s.headings[i].heading)
	}
	for i := range s.named {
		add(s.named[i].scope, "S6 named "+s.named[i].name)
	}
	for i := range s.texts {
		add(s.texts[i].scope, "S6 text "+s.texts[i].text)
	}
	for i := range s.appendixDrops {
		add(s.appendixDrops[i].scope, "S11 "+s.appendixDrops[i].key())
	}
	for i := range s.measures {
		add(s.measures[i].scope, s.measures[i].key())
	}
	for _, labels := range out {
		slices.Sort(labels)
	}
	return out
}

// The scope of every row of every supplement, as a list per set of releases:
// what a release must carry is what the rows of its set say. A row written for
// one release is not read in another, and a row that misses a release it is
// needed in is silently skipped there (a row of 2015 once skipped 2013 and 2009),
// so every row is listed here with the releases that cover it. The measured
// counts per release are those of internal/cmd/gdvcatalog.
func TestSupplementRowsCoverTheReleasesTheyAreWrittenFor(t *testing.T) {
	const (
		all   = "2005 2007 2009 2013 2015 2018 2023"
		since = "2009 2013 2015 2018 2023"
	)
	want := map[string][]string{
		all: {
			"S1 line 010", "S1 line 020", "S1 line 580",
			"S2 0220.030/1 @250", "S2 0220.030/3 @250", "S2 0220.030/9 @250", "S2 0221.030/3 @250",
			"S4 0220.030/2 @256", "S4 0221.030/2 @256",
			"S6 heading Allgemeiner Vertragsteil - Antrag", "S6 heading Feuer-Industrie/Gewerbliche Sachversicherung",
			"S6 heading Nicht einzeln definierte Sparten", "S6 heading Technische Versicherungen", "S6 heading Transport",
			"S6 named Kfz-Baustein",
			"S7/0220.051/1", "S7/0221.051/1", "S12/0001./1",
			"S8/0210.020./1@160", "S8/0211.000./1@49", "S8/0211.000./1@63", "S8/0211.000./1@77", "S8/0220.052./1@128", "S8/0220.052./1@151", "S8/0220.053./1@116",
			"S8/0221.010.7/8@106", "S8/0221.010.7/8@120", "S8/0221.010.7/8@134",
			"S8/0410../1@87", "S8/0410../1@117", "S8/0410../1@147",
		},
		"2005 2007 2009 2013 2015 2018": {"S8/0220.052./1@71"},
		"2007 2009":                     {"S5 "},
		"2007 2009 2013":                {"S6 text Fondsdatensatz - Leben 0230"},
		// the pages of 2005 and 2007 state no decimals for these rates, the pages of 2009 "(3,2 Stellen)".
		// 0100 part 5 is a page of 2007 only.
		"2005 2007": {
			"S8/0210.510./1@92", "S8/0210.510./1@98", "S8/0220.020.2/1@225", "S8/0220.020.2/1@231",
			"S13/0220.070./1@185", "S13/0220.070./1@192",
			"S8/0220.010.13/8@77", "S8/0220.010.13/8@121", "S8/0220.010.9/8@80",
		},
		"2007": {"S8/0100../5@145"},
		// release 2005: the six texts of its directory, the appendix it links and does not publish,
		// the 21 fields whose decimals its pages state and the 15 amounts that its pages state with two decimals where 2007 to 2023 state none
		"2005": {
			"S5 Bausparkassen", "S5 Feuer-Industrie/Gewerb. Sachversicherung", "S5 Investmentfonds", "S5 Kfz", "S5 Technische Versicherung",
			"S5 nicht einzeln def. Sparten", "S11 S11/0220.140./1@140",
			"S8/0210.000./1@107", "S8/0210.000./1@139", "S8/0210.000./1@171", "S8/0210.080./1@96", "S8/0210.110./1@95", "S8/0210.140./1@95",
			"S8/0210.170./1@96", "S8/0220.000./1@75", "S8/0220.000./1@107", "S8/0220.000./1@139", "S8/0220.040./1@56", "S8/0220.080./2@64",
			"S8/0220.080./2@83", "S8/0220.110./1@144", "S8/0250.190./2@57",
			"S8/0210.000./1@233", "S8/0210.010./1@131", "S8/0210.020./1@228", "S8/0210.030./1@137", "S8/0210.040./1@171", "S8/0210.070./1@98",
			"S8/0210.080./1@130", "S8/0210.110./1@129", "S8/0210.130./1@224", "S8/0210.140./1@129", "S8/0210.170./1@134", "S8/0210.190./1@178",
			"S8/0210.550./1@175", "S8/0220.000./1@201", "S8/0220.010.7/1@237", "S8/0221.000./1@48", "S8/0221.000./1@62", "S8/0221.000./1@76",
			"S8/0400../1@151", "S8/0450../1@138", "S8/0450../1@168",
		},
		since: {
			"S5 nach der Satzdefinition vom allgemeinen Satz", "S5 nach der Satzdefinition von Feuer-Industrie/Gewerbl. Sachvers",
			"S5 nach der Satzdefinition von Technische Versicherung",
			"S8/0220.684./2@197",
		},
		"2009 2013":      {"S6 text Unfall Leistungsarten 0230", "S6 text Unfallspezifische Antragsdaten 0222"},
		"2009 2013 2015": {"S2 0220.030/4 @250"},
		"2013 2015 2018 2023": {
			"S5 nach der Satzdefinition von Bausparen", "S5 nach der Satzdefinition von Glas", "S5 nach der Satzdefinition von Haftpflicht",
			"S5 nach der Satzdefinition von Investmentfonds", "S5 nach der Satzdefinition von Kfz", "S5 nach der Satzdefinition von Kfz - Baustein",
			"S5 nach der Satzdefinition von Kfz - Fahrzeugdaten", "S5 nach der Satzdefinition von Kfz - Fahrzeughaftpflicht",
			"S5 nach der Satzdefinition von Kfz - Fahrzeugteil", "S5 nach der Satzdefinition von Kfz - Fahrzeugvollkasko",
			"S5 nach der Satzdefinition von Kfz - Gepäck", "S5 nach der Satzdefinition von Kfz - Unfall", "S5 nach der Satzdefinition von Kranken",
			"S5 nach der Satzdefinition von Leben", "S5 nach der Satzdefinition von Rechtsschutz", "S5 nach der Satzdefinition von Tierkranken",
			"S5 nach der Satzdefinition von Transport", "S5 nach der Satzdefinition von Unfall", "S5 nach der Satzdefinition von Verkehrsservice",
			"S5 nach der Satzdefinition von verbundene Gebäude", "S5 nach der Satzdefinition von verbundene Hausrat", "S5 ohne Satzarten 021X und 022X",
			"S6 named KFZ - Wechselkennzeichen W-AKZ", "S6 named Verbundene Gebäude - Versicherte Sachen und Kosten",
			"S8/0220.010.2/3@158", "S8/0220.010.2/3@172", "S8/0220.010.2/3@192", "S8/0220.010.48/1@229", "S8/0220.010.48/1@234",
			"S8/0220.010.9/4@109", "S8/0220.010.9/4@129", "S8/0220.010.9/4@95", "S8/0220.020.3/1@198",
		},
		"2013 2015 2018": {"S5 müsste als Sparte 510 geliefert werden"},
		"2018 2023":      {"S2 0220.030/4 @249", "S8/0220.010.13/3@105", "S8/0220.010.2/3@210", "S8/0220.010.7/3@107"},
		"2015 2018 2023": {
			"S3 0220.140/2 @256", "S3 0500./1 @256", "S5 nach der Satzdefinition von Baufinanzierung", "S5 nach der Satzdefinition von Kapitalanlage",
			"S6 heading Fondsdatensatz - Leben", "S6 heading Unfall", "S6 named Leben/Rente-Leistungsarten",
		},
		"2023": {"S8/9999../1@40", "S8/9999../1@70", "S8/9999../1@85"},
		"2018": {"S9/0220.010.2/1@252", "S9/0220.010.48/1@245"},
		"2013": {
			"S3 0220.140/2 @256", "S3 0500./1 @256", "S8/0230.140./1@96",
			"S5 nach der Satzdefinition vom allgemeinen Satz und Nutzung dieser Sparte nach der Satzdefinition von Technische Versicherung",
		},
	}
	got := rowsByScope()
	for k := range want {
		slices.Sort(want[k])
	}
	for k, labels := range got {
		if !slices.Equal(labels, want[k]) {
			t.Errorf("rows of %q:\n  got  %q\n  want %q", k, labels, want[k])
		}
	}
	for k := range want {
		if _, ok := got[k]; !ok {
			t.Errorf("no row of %q, want %q", k, want[k])
		}
	}
}

// The rows of the statements are written for their one release, and none of
// them is among the rows of the portfolio (each set has its own supplements).
func TestStatementRowsAreWrittenForTheStatementReleaseOnly(t *testing.T) {
	s := newStatementSupplements()
	var got []string
	check := func(label string, sc scope) {
		got = append(got, label)
		if !sc.covers(statementRelease) {
			t.Errorf("%s does not cover the release of the statements", label)
		}
		for _, rel := range sevenReleases {
			if sc.covers(rel) {
				t.Errorf("%s covers the portfolio release %s", label, rel)
			}
		}
	}
	for i := range s.weak {
		r := &s.weak[i]
		check(fmt.Sprintf("%s %s/%s @%d", r.id, r.recordType, r.part, r.evidence.pos), r.scope)
	}
	for i := range s.decimals {
		if s.decimals[i].amount {
			continue
		}
		check(s.decimals[i].key(), s.decimals[i].scope)
	}
	slices.Sort(got)
	want := []string{"T1 3500/1 @66", "T1 3550/1 @66"}
	for _, r := range []struct {
		rt, part string
		pos      int
	}{
		{"3400", "1", 110},
		{"3400", "1", 139},
		{"3400", "2", 170},
		{"3410", "1", 117},
		{"3410", "1", 134},
		{"3410", "1", 147},
		{"3410", "1", 164},
		{"3500", "1", 97},
		{"3500", "1", 154},
		{"3550", "1", 182},
		{"3999", "1", 25},
		{"3999", "1", 40},
		{"3999", "1", 70},
	} {
		want = append(want, fmt.Sprintf("T2/%s../%s@%d", r.rt, r.part, r.pos))
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("rows of the statements =\n  %q\nwant\n  %q", got, want)
	}
	if len(s.unpublished) != 1 || len(s.subtypes) != 0 || len(s.splits) != 0 {
		t.Errorf("T3 rows %d, S1 rows %d, S7 rows %d; want 1, 0, 0", len(s.unpublished), len(s.subtypes), len(s.splits))
	}
	for _, rows := range rowsByScope() {
		for _, label := range rows {
			if strings.HasPrefix(label, "T") {
				t.Errorf("row %q of the statements is in the portfolio's supplements", label)
			}
		}
	}
}

// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

// brokenWant is what a broken file must make of the reader and the package: how many records it
// has, how many of them have no layout, the issues of the records and of the package by kind, and
// how many packages and contracts there are. The table is written by hand from the descriptions
// (architecture sections 3.1 to 3.3, edge cases); the generator only says which defect it injected.
type brokenWant struct {
	defect              string
	records, noLayout   int
	recordIssues        map[string]int
	packageIssues       map[string]int
	packages, contracts int
}

var brokenWants = map[string]brokenWant{
	"truncated-last-record": {defectTruncated, 7, 0, map[string]int{"RecordTooShort": 1}, nil, 1, 1},
	"record-too-long":       {defectTooLong, 7, 1, map[string]int{"RecordTooLong": 1}, nil, 1, 1},
	// 0220 of line 051 is a group that real files deliver with the part number empty (edge cases):
	// the first part is assumed
	"empty-part-number-listed": {defectNumberListed, 7, 0, map[string]int{"NumberEmpty": 1}, nil, 1, 1},
	// 0200 has two parts and is on no list: an empty number settles nothing
	"empty-part-number-unlisted": {defectNumberUnlisted, 6, 1, map[string]int{"RecordUnknown": 1}, nil, 1, 1},
	"unknown-part":               {defectUnknownPart, 6, 1, map[string]int{"RecordUnknown": 1}, nil, 1, 1},
	"missing-trailer":            {defectNoTrailer, 6, 0, nil, map[string]int{"MissingTrailer": 1}, 1, 1},
	"records-before-header":      {defectBeforeHeader, 7, 0, nil, map[string]int{"MissingHeader": 1, "MissingTrailer": 1}, 2, 1},
	// the slots of the line sit in two of the three header parts, and each says it once
	"version-unknown": {defectVersionUnknown, 5, 0, map[string]int{"VersionUnknown": 2}, nil, 1, 1},
	// the record is fine as a record; the two fields are read with an error (see the test)
	"invalid-date-and-number": {defectInvalidValues, 5, 0, nil, nil, 1, 1},
	"ambiguous-accident-pair": {defectAccidentPair, 7, 1, map[string]int{"LayoutAmbiguous": 1}, nil, 1, 1},
	// a line the directory does not list: the record gets no layout, not the fallback one
	"old-line-041": {defectOldLine, 7, 1, map[string]int{"RecordUnknown": 1}, nil, 1, 1},
	// our reading: a NUL is no end-of-file character (only 0x1A is), so it is a one-byte record
	// without a header and trailer of its own; unproven against real files. It has no type
	"nul-at-end":        {defectNUL, 8, 1, map[string]int{"RecordTooShort": 1, "SuspectCharacters": 1, "RecordTypeInvalid": 1}, map[string]int{"MissingHeader": 1, "MissingTrailer": 1}, 2, 1},
	"type-sorted":       {defectSortedByType, 18, 0, nil, nil, 1, 2},
	"0221-between-0220": {defectBetweenParts, 9, 0, nil, nil, 1, 1},
	"insurer-change":    {defectInsurerChange, 7, 0, nil, map[string]int{"InsurerMismatch": 1}, 1, 1},
	// 0800 to 0899 are extension records; the catalog has no layout for them, and a record type it does
	// not describe is reported by nothing (a partial catalog is normal): the record stays in its contract
	"extension-0800": {defectExtensionRecord, 7, 1, nil, nil, 1, 1},
}

// Every broken file has exactly the issues the table says, and its generator names the defect the
// table names: a change of the reader that moves one of them is looked at, not adjusted.
func TestRealBrokenFilesHaveTheirDefectAndNothingElse(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	files, err := g.brokenFiles()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range files {
		names = append(names, f.Name)
	}
	var want []string
	for _, name := range slices.Sorted(maps.Keys(brokenWants)) {
		want = append(want, "broken/"+name+".gdv")
	}
	slices.Sort(names)
	if !slices.Equal(names, want) {
		t.Fatalf("files %v, want %v", names, want)
	}
	for _, f := range files {
		name := f.Name[len("broken/") : len(f.Name)-len(".gdv")]
		w := brokenWants[name]
		t.Run(name, func(t *testing.T) {
			if !slices.Equal(f.Defects, []string{w.defect}) {
				t.Errorf("the generator injected %v, the table says %q", f.Defects, w.defect)
			}
			records, packages := readPackages(t, g.Cat, f.Data)
			recordIssues, noLayout := map[string]int{}, 0
			for _, r := range records {
				for _, is := range r.Issues() {
					recordIssues[is.Kind.String()]++
				}
				if r.Layout() == nil {
					noLayout++
				}
			}
			packageIssues, contracts := map[string]int{}, 0
			for _, p := range packages {
				for _, is := range p.Issues() {
					packageIssues[is.Kind.String()]++
				}
				contracts += len(p.Contracts())
			}
			if len(records) != w.records || noLayout != w.noLayout || len(packages) != w.packages || contracts != w.contracts {
				t.Errorf("%d records, %d without layout, %d packages, %d contracts; want %d, %d, %d, %d",
					len(records), noLayout, len(packages), contracts, w.records, w.noLayout, w.packages, w.contracts)
			}
			if !maps.Equal(recordIssues, orEmpty(w.recordIssues)) {
				t.Errorf("record issues %v, want %v", recordIssues, w.recordIssues)
			}
			if !maps.Equal(packageIssues, orEmpty(w.packageIssues)) {
				t.Errorf("package issues %v, want %v", packageIssues, w.packageIssues)
			}
		})
	}
}

func orEmpty(m map[string]int) map[string]int {
	if m == nil {
		return map[string]int{}
	}
	return m
}

// The file with a date and a number that are none: the record is fine, and exactly those two filled
// fields give an error when read as what their layout says they are.
func TestRealInvalidValuesFileHasExactlyTwoFieldsThatCannotBeRead(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	files, err := g.brokenFiles()
	if err != nil {
		t.Fatal(err)
	}
	var data []byte
	for _, f := range files {
		if f.Name == "broken/invalid-date-and-number.gdv" {
			data = f.Data
		}
	}
	records, _ := readPackages(t, g.Cat, data)
	bad := map[catalog.Kind]int{}
	for _, r := range records {
		if r.Layout() == nil || r.RecordType() != typeContract {
			continue
		}
		for f := range r.Layout().Fields() {
			v, err := r.FieldAt(f.Pos)
			if err != nil || len(bytesTrim(v.Raw())) == 0 {
				continue
			}
			var readErr error
			switch f.Kind {
			case catalog.Date:
				_, readErr = v.Date()
			case catalog.Numeric:
				_, readErr = v.Magnitude()
			case catalog.Alphanumeric:
			}
			if readErr != nil {
				bad[f.Kind]++
			}
		}
	}
	if bad[catalog.Date] != 1 || bad[catalog.Numeric] != 1 || len(bad) != 2 {
		t.Errorf("fields that cannot be read, by kind: %v, want one date and one number", bad)
	}
}

func bytesTrim(b []byte) []byte {
	for len(b) > 0 && b[len(b)-1] == ' ' {
		b = b[:len(b)-1]
	}
	return b
}

// A broken file has the one defect it names, not a wrong total as well: the count in its trailer is
// the number of records between header and trailer, except where the defect is the order or the
// frame itself (records before the header, no or a cut trailer).
func TestRealBrokenFilesKeepTheTrailerCountExceptWhereTheFrameIsTheDefect(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	files, err := g.brokenFiles()
	if err != nil {
		t.Fatal(err)
	}
	frame := map[string]bool{"broken/records-before-header.gdv": true, "broken/missing-trailer.gdv": true, "broken/truncated-last-record.gdv": true, "broken/nul-at-end.gdv": true}
	for _, f := range files {
		if frame[f.Name] {
			continue
		}
		recs := splitRecords(f.Data)
		first, last := 0, indexOf(recs, typeTrailer)
		for first < len(recs) && bytes.HasPrefix(recs[first], []byte("0001")) {
			first++
		}
		if last < 0 {
			t.Fatalf("%s has no trailer", f.Name)
		}
		field := string(recs[last][posTrailerCount-1 : posTrailerCount-1+lenTrailerCount])
		if want := fmt.Sprintf("%0*d", lenTrailerCount, last-first); field != want {
			t.Errorf("%s: trailer count %s, records between header and trailer %s", f.Name, field, want)
		}
	}
}

// No broken file damages more than its one defect: every record has the insurer number of the
// header (the file of the changed insurer excepted), and the file of the invalid date and number
// keeps the common start of its contract (line and sequence number) while SetRaw breaks the two fields.
func TestRealBrokenFilesDamageNoCommonStartButTheirOwnDefect(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	files, err := g.brokenFiles()
	if err != nil {
		t.Fatal(err)
	}
	insurer := func(r []byte) string { return string(r[posInsurer-1 : posInsurer-1+lenInsurer]) }
	for _, f := range files {
		if f.Name == "broken/insurer-change.gdv" {
			continue
		}
		recs := splitRecords(f.Data)
		want := insurer(recs[0])
		for i, r := range recs {
			if len(r) >= posInsurer+lenInsurer && !bytes.HasPrefix(r, []byte(typeTrailer)) && insurer(r) != want {
				t.Errorf("%s: record %d has another insurer number than the header", f.Name, i+1)
			}
		}
		if f.Name != "broken/invalid-date-and-number.gdv" {
			continue
		}
		c := recs[indexOf(recs, typeContract)]
		if string(c[posLine-1:posLine-1+lenLine]) != lineA || string(c[posSequence-1:posSequence-1+lenSequence]) != "01" {
			t.Errorf("%s: the contract record lost its line or sequence number", f.Name)
		}
	}
}

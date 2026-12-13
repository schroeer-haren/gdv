// SPDX-License-Identifier: MIT

package gdv_test

// Every third-party GDV file of the manifest (kind third-party: the test files of gdv.xport, opengdv and gdv_splitter) is read
// with the catalog of the cache: without an error or a panic, written back byte for byte, and with a layout for every record
// the catalog knows. The expectations are a hand-written table of record counts and of the records without a layout, with
// the reason; each of them is explained in docs/edge-cases.md ("Third-party files"). The record counts were checked against
// a count of the lines of each file made by a script of its own. The tests read counts only, never a value of a file.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// noLayout counts the records of a file that have no layout, by the reason.
type noLayout struct {
	tooLong     int // more than 256 bytes: no position is right after the first multi-byte character
	unknownType int // the catalog has no layout for the record type (or the line is no record at all)
	unknownPart int // the catalog knows the record type, but the part number fits none of its layouts
	ambiguous   int // several layouts fit and none was chosen
}

// thirdPartyFiles is the table of what the third-party files must give: the target of the manifest (below the cache), the number
// of records, and the records without a layout. Everything else of a file has a layout, so a record that loses its layout
// (or a layout that is wrongly found for a record that has none) moves a count here.
var thirdPartyFiles = []struct {
	file    string
	records int
	none    noLayout
}{
	{"extern/gdv.xport/Leben_Wagnis2_Riester.GDV", 15, noLayout{}},
	{"extern/gdv.xport/Leben_Wagnis3_Risikoversicherung.GDV", 15, noLayout{}},
	{"extern/gdv.xport/Leben_Wagnis4_BU.GDV", 14, noLayout{}},
	{"extern/gdv.xport/datenpakete_musterdatei_2009.txt", 165, noLayout{}},
	{"extern/gdv.xport/datenpakete_test0820satzregistry.txt", 12, noLayout{tooLong: 4, unknownType: 2}},
	{"extern/gdv.xport/datenpakete_zwei_datenpakete_strict.txt", 197, noLayout{}},
	{"extern/gdv.xport/drei_datenpakete.txt", 18, noLayout{}},
	{"extern/gdv.xport/gdv_xport_satz_Satz0100030.txt", 6, noLayout{}},
	{"extern/gdv.xport/gdv_xport_satz_Satz0123.txt", 1, noLayout{unknownType: 1}},
	{"extern/gdv.xport/gdv_xport_satz_Satz0220051.txt", 4, noLayout{unknownPart: 1}},
	{"extern/gdv.xport/gdv_xport_satz_Satz0221030.txt", 4, noLayout{}},
	{"extern/gdv.xport/gdv_xport_satz_Test_import_0220_020_1-satz-kaput.txt", 5, noLayout{unknownPart: 1}},
	{"extern/gdv.xport/gdv_xport_satz_testcase_0220_010_13.txt", 21, noLayout{}},
	{"extern/gdv.xport/gdv_xport_satz_testcase_0220_010_48_v2_1.txt", 18, noLayout{}},
	{"extern/gdv.xport/gdv_xport_satz_testcase_0220_010_48_v2_2_error.txt", 18, noLayout{}},
	{"extern/gdv.xport/gdv_xport_satz_testcase_0220_mit_0221_versetzt.txt", 45, noLayout{}},
	{"extern/gdv.xport/gdv_xport_test-export.txt", 4, noLayout{}},
	{"extern/gdv.xport/musterdatei_041222.txt", 165, noLayout{}},
	{"extern/gdv.xport/satz220.020.txt", 6, noLayout{}},
	{"extern/gdv.xport/satz220.030.txt", 7, noLayout{}},
	{"extern/gdv.xport/satz220.20.fehlerhaft.txt", 6, noLayout{unknownPart: 3}},
	{"extern/gdv.xport/teildatensatz_wechsel.gdv", 4, noLayout{}},
	{"extern/gdv.xport/test_issue13.txt", 9, noLayout{}},
	{"extern/gdv.xport/testdatei_leben_mixed_teildatensaetze.txt", 20, noLayout{}},
	{"extern/gdv.xport/zwei_datenpakete.txt", 200, noLayout{unknownType: 3, unknownPart: 11}},
	{"extern/github-csanders194/gdv_example.txt", 165, noLayout{tooLong: 16}},
	{"extern/opengdv/garbage.gdv", 1, noLayout{unknownType: 1}},
	{"extern/opengdv/kranken.gdv", 11, noLayout{unknownType: 1}},
	{"extern/opengdv/missing_nachsatz.gdv", 8, noLayout{unknownType: 1}},
	{"extern/opengdv/multi_package.gdv", 183, noLayout{unknownType: 2}},
	{"extern/opengdv/multiple_addresses.gdv", 9, noLayout{unknownType: 1}},
	{"extern/opengdv/muster_bestand.gdv", 165, noLayout{}},
	{"extern/opengdv/muster_kfzantrag.gdv", 38, noLayout{}},
	{"extern/opengdv/unfall.gdv", 17, noLayout{}},
}

// whyNoLayout says why a record has no layout: "" if it has one, else the field of noLayout that counts it.
func whyNoLayout(r *gdv.Record) string {
	switch c := r.Choice(); {
	case r.Layout() != nil:
		return ""
	case len(r.Raw()) > catalog.RecordLen:
		return "tooLong"
	case c.Kind == catalog.Ambiguous:
		return "ambiguous"
	case c.KnownType:
		return "unknownPart"
	default:
		return "unknownType"
	}
}

// manifestRow is a row of scripts/sources.tsv.
type manifestRow struct{ url, sha, target, kind string }

// thirdPartyRows reads the rows of kind third-party of the committed manifest.
func thirdPartyRows(t *testing.T) []manifestRow {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("scripts", "sources.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	var rows []manifestRow
	for line := range strings.SplitSeq(string(data), "\n") {
		f := strings.Split(line, "\t")
		if strings.HasPrefix(line, "#") || len(f) != 5 || f[3] != "third-party" {
			continue
		}
		rows = append(rows, manifestRow{f[0], f[1], f[2], f[3]})
	}
	return rows
}

// needThirdParty returns the folder of the cache: a skip visible in the output without the files, an error with GDV_REQUIRE=1.
func needThirdParty(t *testing.T, rows []manifestRow) string {
	t.Helper()
	dir := os.Getenv("GDV_DATA")
	if dir == "" {
		dir = filepath.Join(os.Getenv("HOME"), ".cache", "gdv")
	}
	for _, r := range rows {
		b, err := os.ReadFile(filepath.Join(dir, r.target))
		if err == nil {
			if sum := sha256.Sum256(b); hex.EncodeToString(sum[:]) == r.sha {
				continue
			}
			err = fmt.Errorf("the file differs from the manifest (./dev.sh catalog says which)")
		}
		if os.Getenv("GDV_REQUIRE") == "1" {
			t.Fatalf("%s: %v, and GDV_REQUIRE=1", r.target, err)
		}
		t.Skipf("%s: %v (./dev.sh catalog)", r.target, err)
	}
	return dir
}

func TestRealThirdPartyTableAndManifestListTheSameFiles(t *testing.T) {
	rows := thirdPartyRows(t)
	var inManifest, inTable []string
	for _, r := range rows {
		inManifest = append(inManifest, r.target)
	}
	for _, f := range thirdPartyFiles {
		inTable = append(inTable, f.file)
	}
	slices.Sort(inManifest)
	slices.Sort(inTable)
	for _, f := range inManifest {
		if !slices.Contains(inTable, f) {
			t.Errorf("%s is in the manifest but has no row in the table of expectations", f)
		}
	}
	for _, f := range inTable {
		if !slices.Contains(inManifest, f) {
			t.Errorf("%s has a row in the table of expectations but is not in the manifest", f)
		}
	}
	if len(slices.Compact(slices.Clone(inTable))) != len(inTable) {
		t.Errorf("a file is in the table twice")
	}
}

// Read, written back and counted: the three claims for every file.
func TestRealThirdPartyFilesAreReadWrittenBackAndGetTheirLayouts(t *testing.T) {
	c := needRealCatalog(t)
	dir := needThirdParty(t, thirdPartyRows(t))
	for _, want := range thirdPartyFiles {
		t.Run(want.file, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(dir, want.file))
			if err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			w := gdv.NewWriter(&out)
			records, got := 0, map[string]int{}
			for r, err := range gdv.NewReader(bytes.NewReader(data), gdv.WithCatalog(orZero(c))).Records() {
				if err != nil {
					t.Fatalf("reading failed after %d records: %v", records, err)
				}
				records++
				if err := w.Write(r); err != nil {
					t.Fatalf("writing record %d: %v", records, err)
				}
				if why := whyNoLayout(r); why != "" {
					got[why]++
				}
			}
			if records != want.records {
				t.Errorf("%d records, want %d", records, want.records)
			}
			if !bytes.Equal(out.Bytes(), data) {
				t.Errorf("written back: %d bytes, not the %d bytes read", out.Len(), len(data))
			}
			have := noLayout{got["tooLong"], got["unknownType"], got["unknownPart"], got["ambiguous"]}
			if have != want.none {
				t.Errorf("records without a layout %+v, want %+v", have, want.none)
			}
		})
	}
}

// The reasons are told apart on invented records, against the catalog of the cache.
func TestWhyNoLayoutNamesTheReason(t *testing.T) {
	c := needRealCatalog(t)
	record := func(typ string, size int) string {
		b := []byte(strings.Repeat(" ", size))
		copy(b, typ)
		return string(b)
	}
	// a record over 256 bytes: the reader finds lines only in a file of more than one (a single long line is cut into blocks of 256)
	long := record("0100", 300) + "\n"
	known := readChoice(t, c, record("0100", catalog.RecordLen)) // a known type with a blank part number: no part fits
	if known.Layout() != nil {
		t.Fatalf("0100 without a part number has the layout %v: the case of the test is gone", known.Layout())
	}
	tests := []struct {
		name string
		rec  *gdv.Record
		want string
	}{
		{"a known record", readChoice(t, c, record("0100", catalog.RecordLen-1)[:255]+"1"), ""},
		{"a known type, no part fits", known, "unknownPart"},
		{"a type the catalog lacks", readChoice(t, c, record("0123", catalog.RecordLen)), "unknownType"},
		{"over 256 bytes", firstRecordWith(t, c, long+long), "tooLong"},
		{"several layouts fit", readChoice(t, choiceCatalog(t), choiceRecord("0220", map[int]string{43: "3", 49: "1"})), "ambiguous"},
	}
	for _, tt := range tests {
		if got := whyNoLayout(tt.rec); got != tt.want {
			t.Errorf("%s: reason %q, want %q", tt.name, got, tt.want)
		}
	}
}

// firstRecordWith reads the input with the catalog and returns its first record.
func firstRecordWith(t *testing.T, c *catalog.Catalog, input string) *gdv.Record {
	t.Helper()
	for r, err := range gdv.NewReader(strings.NewReader(input), gdv.WithCatalog(orZero(c))).Records() {
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	t.Fatal("no record")
	return nil
}

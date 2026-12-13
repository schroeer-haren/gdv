// SPDX-License-Identifier: MIT

package portfolio

import (
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// workOfLines is the steps Packages and Contracts take for one contract whose records have n different lines of business.
func workOfLines(t *testing.T, n int) int64 {
	t.Helper()
	const digits = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz-_"
	record := func(typ, line string) string {
		b := []byte(strings.Repeat(" ", 256))
		copy(b, typ)
		copy(b[4:], "8001")
		copy(b[10:], line)
		copy(b[13:], "A1")
		copy(b[30:], "01")
		b[255] = '1'
		return string(b)
	}
	header := []byte(strings.Repeat(" ", 256))
	copy(header, "0001")
	header[255] = '1'
	trailer := []byte(strings.Repeat(" ", 256))
	copy(trailer, "9999")
	lines := []string{string(header), record("0200", "000")}
	for i := range n {
		lines = append(lines, record("0210", string([]byte{digits[i>>12&63], digits[i>>6&63], digits[i&63]})))
	}
	lines = append(lines, string(trailer))
	before := work.Load()
	got := 0
	for p, err := range Packages(gdv.NewReader(strings.NewReader(strings.Join(lines, "\n")+"\n"), gdv.WithCatalog(new(catalog.Catalog))).Records()) {
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range p.Contracts() {
			got += len(c.LinesOfBusiness())
		}
	}
	if got < n {
		t.Fatalf("%d lines listed, want at least %d", got, n)
	}
	return work.Load() - before
}

// A contract lists each line of business once. A check "seen this line" that walks a list takes sixteen times the steps
// for four times the lines; the map takes four times. The test is serial: the counter is shared.
func TestWorkGrowsLinearlyWithTheLinesOfAContract(t *testing.T) {
	const n = 10_000
	small, large := workOfLines(t, n), workOfLines(t, 4*n)
	if small < n {
		t.Fatalf("%d steps for %d lines: the counter does not count", small, n)
	}
	if large > 5*small || large > 10*4*n {
		t.Errorf("%d lines took %d steps, %d took %d: more than linear", n, small, 4*n, large)
	}
}

// workOfWaiting is the steps for n records of 0100 that wait for a 0200 that comes after them, each of another contract.
func workOfWaiting(t *testing.T, n int) int64 {
	t.Helper()
	const digits = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz-_"
	record := func(typ string, i int) string {
		b := []byte(strings.Repeat(" ", 256))
		copy(b, typ)
		copy(b[4:], "8001")
		copy(b[10:], string([]byte{digits[i>>12&31], digits[i>>6&63], digits[i&63]}))
		copy(b[13:], "A1")
		copy(b[30:], "01")
		b[255] = '1'
		return string(b)
	}
	header := []byte(strings.Repeat(" ", 256))
	copy(header, "0001")
	header[255] = '1'
	trailer := []byte(strings.Repeat(" ", 256))
	copy(trailer, "9999")
	lines := []string{string(header)}
	for i := range n {
		lines = append(lines, record("0100", i))
	}
	for i := range n {
		lines = append(lines, record("0200", i))
	}
	lines = append(lines, string(trailer))
	before := work.Load()
	for _, err := range Packages(gdv.NewReader(strings.NewReader(strings.Join(lines, "\n")+"\n"), gdv.WithCatalog(new(catalog.Catalog))).Records()) {
		if err != nil {
			t.Fatal(err)
		}
	}
	return work.Load() - before
}

// Records that wait for their 0200 are put into the contract by a search, not by a walk along the contracts: four times the
// records take about four times the comparisons (a little more for the logarithm), not sixteen.
func TestWorkGrowsLinearlyWithTheWaitingRecords(t *testing.T) {
	const n = 1_000
	small, large := workOfWaiting(t, n), workOfWaiting(t, 4*n)
	if small < n {
		t.Fatalf("%d steps for %d waiting records: the counter does not count", small, n)
	}
	if large > 5*small || large > 40*4*n {
		t.Errorf("%d waiting records took %d steps, %d took %d: more than linear", n, small, 4*n, large)
	}
}

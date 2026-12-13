// SPDX-License-Identifier: MIT

package portfolio_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/portfolio"
)

// The two sample files of the GDV (./dev.sh catalog keeps them in the cache, they
// are never committed). Without the cache the tests are skipped visibly; with
// GDV_REQUIRE=1, which ./dev.sh check sets when the cache is there, a missing file
// fails them. The expected numbers are counts, made with a separate script before this package
// existed. No value of the files (policy numbers, names) is in this repository.

func sample(t *testing.T, name string) []*gdv.Record {
	t.Helper()
	dir := os.Getenv("GDV_DATA")
	if dir == "" {
		dir = filepath.Join(os.Getenv("HOME"), ".cache", "gdv")
	}
	path := filepath.Join(dir, "source", "official", name)
	in, err := os.Open(path)
	if err != nil {
		if os.Getenv("GDV_REQUIRE") == "1" {
			t.Fatalf("%s is missing (./dev.sh catalog) and GDV_REQUIRE=1", name)
		}
		t.Skipf("%s is missing (./dev.sh catalog)", name)
	}
	defer func() { _ = in.Close() }()
	var out []*gdv.Record
	for r, err := range gdv.NewReader(in, gdv.WithCatalog(new(catalog.Catalog))).Records() {
		if err != nil {
			t.Fatalf("reading %s: %v", name, err)
		}
		out = append(out, r)
	}
	return out
}

func TestPortfolioSampleFileIsOnePackageOfFourteenContracts(t *testing.T) {
	in := sample(t, "musterdatei_bestand_musterdatei_041222.txt")
	var ps []*portfolio.Package
	for p, err := range portfolio.Packages(seqOf(in)) {
		if err != nil {
			t.Fatal(err)
		}
		ps = append(ps, p)
	}
	if len(in) != 165 || len(ps) != 1 {
		t.Fatalf("%d records in %d packages, want 165 in 1", len(in), len(ps))
	}
	p := ps[0]
	if len(p.Header()) != 2 || p.Trailer() == nil || len(p.Issues()) != 0 || len(p.Transactions()) != 0 {
		t.Errorf("header %d records, trailer %v, issues %v, %d transactions; want 2 records, a trailer, no issue, no transaction",
			len(p.Header()), p.Trailer(), p.Issues(), len(p.Transactions()))
	}
	// per contract in file order: its records and its distinct lines of business
	wantRecords := []int{10, 11, 23, 11, 9, 12, 9, 9, 9, 12, 10, 10, 12, 15}
	wantLines := []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 4, 3, 3, 4, 3}
	var gotRecords, gotLines []int
	keys := map[portfolio.Key]bool{}
	for _, c := range p.Contracts() {
		gotRecords = append(gotRecords, len(c.Records()))
		gotLines = append(gotLines, len(c.LinesOfBusiness()))
		keys[c.Key()] = true
	}
	if !slices.Equal(gotRecords, wantRecords) || !slices.Equal(gotLines, wantLines) || len(keys) != 14 {
		t.Errorf("records per contract %v, lines per contract %v, %d keys; want %v, %v, 14", gotRecords, gotLines, len(keys), wantRecords, wantLines)
	}
}

func TestApplicationSampleFileIsOnePackageOfFourTransactions(t *testing.T) {
	in := sample(t, "musterdatei_antrag_kfz_musterdatei_kfzantrag.txt")
	var got []*portfolio.Package
	for p, err := range portfolio.Packages(seqOf(in)) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, p)
	}
	if len(in) != 38 || len(got) != 1 {
		t.Fatalf("%d records in %d packages, want 38 in 1", len(in), len(got))
	}
	p := got[0]
	if len(p.Header()) != 2 || p.Trailer() == nil || len(p.Issues()) != 0 || len(p.Contracts()) != 0 {
		t.Errorf("header %d records, issues %v, %d contracts outside transactions; want 2 records, no issue, none", len(p.Header()), p.Issues(), len(p.Contracts()))
	}
	// per transaction: its records (0052 and 9952 included) and the records of each contract.
	// The persons of the last three transactions carry the policy number of the first transaction.
	want := []struct {
		records   int
		contracts []int
	}{{9, []int{7}}, {8, []int{2, 4}}, {9, []int{2, 5}}, {9, []int{2, 5}}}
	ts := p.Transactions()
	if len(ts) != len(want) {
		t.Fatalf("got %d transactions, want %d", len(ts), len(want))
	}
	first := ts[0].Contracts()[0].Key()
	for i, w := range want {
		var counts []int
		for _, c := range ts[i].Contracts() {
			counts = append(counts, len(c.Records()))
		}
		if len(ts[i].Records()) != w.records || !slices.Equal(counts, w.contracts) || ts[i].Tail() == nil {
			t.Errorf("transaction %d: %d records, contracts of %v records; want %d and %v", i, len(ts[i].Records()), counts, w.records, w.contracts)
		}
		if i > 0 && ts[i].Contracts()[0].Key() != first {
			t.Errorf("transaction %d: the persons do not carry the key of the first transaction", i)
		}
	}
	// the motor policy of the first transaction has three lines of business in one contract
	if got := len(ts[0].Contracts()[0].LinesOfBusiness()); got != 3 {
		t.Errorf("the first contract has %d lines of business, want 3", got)
	}
}

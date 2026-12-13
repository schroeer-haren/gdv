// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

func newest(t *testing.T, g *Gen) release {
	t.Helper()
	rel, err := g.release("")
	if err != nil {
		t.Fatal(err)
	}
	return rel
}

// The statement is one package from 3001 to 3999 with all 20 layouts and a negative amount.
func TestRealStatementFileHasEveryLayoutAndANegativeAmount(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	fb, file, err := g.statementFile()
	if err != nil {
		t.Fatal(err)
	}
	records, _ := readPackages(t, g.Cat, file)
	if len(records) != 20 {
		t.Errorf("%d records, want 20 (every layout of the statements once)", len(records))
	}
	negative := 0
	for _, r := range records {
		if r.Layout() == nil {
			t.Fatalf("record %d has no layout", r.Line())
		}
		for f := range r.Layout().Fields() {
			if _, ok := r.Layout().Sign(f); !ok {
				continue
			}
			v, _ := r.FieldAt(f.Pos)
			if d, err := v.Decimal(); err == nil && d.Unscaled() < 0 {
				negative++
			}
		}
	}
	if negative == 0 {
		t.Error("no negative amount in the statement")
	}
	compare(t, g.Cat, file, fb.Written)
}

// The application has two transactions from 0052 to 9952, the first with both parts of 0052. The person with the policy number of another transaction forms a contract of
// its own inside the second transaction, and nothing is reported.
func TestRealApplicationHasTwoTransactionsAndKeepsTheForeignKeyInside(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	fb, file, err := g.applicationFile(newest(t, g))
	if err != nil {
		t.Fatal(err)
	}
	_, packages := readPackages(t, g.Cat, file)
	txs := packages[0].Transactions()
	if len(txs) != 2 || len(packages[0].Issues()) != 0 {
		t.Fatalf("%d transactions, issues %v", len(txs), packages[0].Issues())
	}
	if got := countTypes(txs[0].Records())["0052"]; got != 2 {
		t.Errorf("the first transaction has %d records of 0052, want both parts", got)
	}
	if n := len(txs[0].Contracts()); n != 1 {
		t.Errorf("the first transaction has %d contracts, want 1", n)
	}
	if n := len(txs[1].Contracts()); n != 2 {
		t.Errorf("the second transaction has %d contracts, want 2: its own and the one of the foreign policy number", n)
	}
	if len(packages[0].Contracts()) != 0 {
		t.Errorf("%d contracts outside the transactions, want none", len(packages[0].Contracts()))
	}
	for i, tx := range txs {
		if tx.Head() == nil || tx.Tail() == nil {
			t.Errorf("transaction %d has no head or no tail", i+1)
		}
	}
	compare(t, g.Cat, file, fb.Written)
}

// layoutsIn counts the records of a contract by record type.
func countTypes(records []*gdv.Record) map[string]int {
	out := map[string]int{}
	for _, r := range records {
		out[r.RecordType()]++
	}
	return out
}

// The claims and collection records (04xx and 05xx) are in one contract, one record per layout.
func TestRealClaimsFileHoldsEveryCollectionAndClaimsLayout(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	rel := newest(t, g)
	fb, file, err := g.claimsFile(rel)
	if err != nil {
		t.Fatal(err)
	}
	_, packages := readPackages(t, g.Cat, file)
	if len(packages) != 1 || len(packages[0].Issues()) != 0 || len(packages[0].Contracts()) != 1 {
		t.Fatalf("%d packages, issues %v", len(packages), packages[0].Issues())
	}
	want := 0
	for _, l := range rel.layouts {
		if l.RecordType()[:2] == "04" || l.RecordType()[:2] == "05" {
			want++
		}
	}
	got := 0
	for typ, n := range countTypes(packages[0].Contracts()[0].Records()) {
		if typ[:2] == "04" || typ[:2] == "05" {
			got += n
		}
	}
	if got != want || want != 9 {
		t.Errorf("%d records of 04xx and 05xx, want %d (every layout)", got, want)
	}
	compare(t, g.Cat, file, fb.Written)
}

// The common file holds one record of every layout of the types that no line file has.
func TestRealCommonFileHoldsTheTypesWithoutALine(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	rel := newest(t, g)
	fb, file, err := g.commonFile(rel)
	if err != nil {
		t.Fatal(err)
	}
	_, packages := readPackages(t, g.Cat, file)
	if len(packages) != 1 || len(packages[0].Issues()) != 0 {
		t.Fatalf("%d packages, issues %v", len(packages), packages[0].Issues())
	}
	if want := len(ofTypes(rel.layouts, commonTypes...)); want != 18 {
		t.Errorf("%d layouts of the common types, want 18: the catalog changed, look at why", want)
	}
	compare(t, g.Cat, file, fb.Written)
}

// The MIME file has a message record with a line break inside, which the reader joins into one
// record again: the record has its layout, its 256 bytes hold the break, the Writer gives the file
// back, and nothing is reported (a line break in 9951 is no suspect character).
func TestRealMimeFileJoinsTheLineBreakInsideTheMessage(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	rel := newest(t, g)
	fb, file, err := g.mimeFile(rel)
	if err != nil {
		t.Fatal(err)
	}
	records, packages := readPackages(t, g.Cat, file)
	if len(packages) != 1 || len(packages[0].Issues()) != 0 {
		t.Fatalf("%d packages, issues %v", len(packages), packages[0].Issues())
	}
	found := false
	for _, r := range records {
		if len(r.Issues()) != 0 {
			t.Errorf("record %d: issues %v", r.Line(), r.Issues())
		}
		if r.RecordType() == typeMimeMessage {
			found = true
			if string(r.Raw()[posMimeSequence-1:posMimeSequence-1+lenMimeSequence]) != "00000001" {
				t.Error("the sequence number of the message is not the one the generator sets")
			}
			if len(r.Raw()) != catalog.RecordLen || !bytes.Contains(r.Raw(), []byte("\r\n")) || r.Choice().Kind != catalog.Certain {
				t.Errorf("message record: %d bytes, break inside %v, kind %v", len(r.Raw()), bytes.Contains(r.Raw(), []byte("\r\n")), r.Choice().Kind)
			}
		}
	}
	if !found {
		t.Fatal("no message record")
	}
	var again bytes.Buffer
	w := gdv.NewWriter(&again)
	for _, r := range records {
		if err := w.Write(r); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(again.Bytes(), file) {
		t.Error("the Writer does not give the file back")
	}
	compare(t, g.Cat, file, fb.Written)
}

// Between the files of lines, the application, the claims, the common file and the MIME file, every
// layout of the newest release is in a fixture but the headers and the trailers, which every file has.
func TestRealTheFixturesCoverEveryLayoutOfTheNewestRelease(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	rel := newest(t, g)
	covered := map[*catalog.Layout]bool{}
	mark := func(fb *fileBuilder, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range fb.Written {
			covered[w.Layout] = true
		}
	}
	for _, line := range lineCodes(rel) {
		fb, _, err := g.linesFile(rel, line)
		mark(fb, err)
	}
	for _, f := range []func(release) (*fileBuilder, []byte, error){g.applicationFile, g.claimsFile, g.commonFile, g.mimeFile} {
		fb, _, err := f(rel)
		mark(fb, err)
	}
	missing := 0
	for _, l := range rel.layouts {
		if l.RecordType() == "0001" || l.RecordType() == typeTrailer {
			continue
		}
		if !covered[l] {
			missing++
			t.Errorf("no fixture holds %s %s part %s", l.RecordType(), l.LineOfBusiness(), l.Part())
		}
	}
	t.Logf("%d layouts covered, %d missing", len(covered), missing)
}

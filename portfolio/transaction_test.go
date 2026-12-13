// SPDX-License-Identifier: MIT

package portfolio_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/portfolio"
)

func tx(typ, policy string) rec { return data(typ, "8001", "050", policy) }

func keysOf(cs []portfolio.Contract) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.Key().PolicyNumber)
	}
	return out
}

func TestATransactionRunsFromItsHeadToItsTrailer(t *testing.T) {
	p := packages(t, wrap(
		tx("0100", "OUT"),
		tx("0052", "A1"), tx("0100", "A1"), tx("0200", "A1"), tx("0220", "A1"), tx("9952", "A1"),
		tx("0052", "B1"), tx("0200", "B1"), tx("9952", "B1"),
		tx("0200", "OUT"),
	))[0]
	ts := p.Transactions()
	if len(ts) != 2 {
		t.Fatalf("got %d transactions, want 2", len(ts))
	}
	if got, want := types(ts[0].Records()), []string{"0052", "0100", "0200", "0220", "9952"}; !slices.Equal(got, want) {
		t.Errorf("first transaction: records %v, want %v", got, want)
	}
	if ts[0].Head().RecordType() != "0052" || ts[0].Tail().RecordType() != "9952" {
		t.Errorf("head %s, tail %s; want 0052 and 9952", ts[0].Head().RecordType(), ts[0].Tail().RecordType())
	}
	if got := keysOf(ts[1].Contracts()); !slices.Equal(got, []string{"B1"}) {
		t.Errorf("contracts of the second transaction %v, want [B1]: the frame is no contract", got)
	}
	if got := keysOf(p.Contracts()); !slices.Equal(got, []string{"OUT"}) {
		t.Errorf("contracts of the package %v, want [OUT]: records of a transaction are in the transaction", got)
	}
	if n := len(p.Records()); n != 12 {
		t.Errorf("package has %d records, want all 12", n)
	}
	if len(p.Issues()) != 0 {
		t.Errorf("Issues = %v, want none", p.Issues())
	}
}

func TestAForeignPolicyNumberInATransactionStaysInTheTransaction(t *testing.T) {
	// in the sample file of the GDV the persons of the second transaction carry the
	// policy number of the first: the transaction counts, not the key
	p := packages(t, wrap(
		tx("0052", "A1"), tx("0100", "A1"), tx("0200", "A1"), tx("9952", "A1"),
		tx("0052", "B1"), tx("0100", "A1"), tx("0200", "B1"), tx("9952", "B1"),
	))[0]
	ts := p.Transactions()
	if got := keysOf(ts[1].Contracts()); !slices.Equal(got, []string{"A1", "B1"}) {
		t.Errorf("contracts of the second transaction %v, want [A1 B1]", got)
	}
	if got := keysOf(ts[0].Contracts()); !slices.Equal(got, []string{"A1"}) {
		t.Errorf("contracts of the first transaction %v, want [A1]: the second one adds nothing", got)
	}
	if len(p.Contracts()) != 0 {
		t.Errorf("the package has %d contracts of its own, want 0", len(p.Contracts()))
	}
}

func TestRecordsWithoutKeyStayInTheTransactionOnly(t *testing.T) {
	mime := rec{typ: "XY12", insurer: "8001", policy: "A1"}
	ts := packages(t, wrap(tx("0052", "A1"), tx("0200", "A1"), mime, tx("9952", "A1")))[0].Transactions()
	if got := types(ts[0].Records()); !slices.Equal(got, []string{"0052", "0200", "XY12", "9952"}) {
		t.Errorf("records %v, want all four", got)
	}
	if got := types(ts[0].Contracts()[0].Records()); !slices.Equal(got, []string{"0200"}) {
		t.Errorf("records of the contract %v, want [0200]", got)
	}
}

func TestIssuesInATransactionAreIssuesOfThePackage(t *testing.T) {
	p := packages(t, wrap(
		tx("0052", "A1"), tx("0100", ""), data("0200", "8001", "030", "A1"), data("0200", "8001", "040", "A1"), data("0210", "8001", "", "A1"), tx("9952", "A1"),
	))[0]
	if got := kinds(p.Issues()); !slices.Equal(got, []portfolio.IssueKind{portfolio.PolicyNumberEmpty, portfolio.ContractAmbiguous}) {
		t.Errorf("issues %v, want PolicyNumberEmpty and ContractAmbiguous", got)
	}
}

func TestATransactionHeadInsideATransactionEndsTheFirstOne(t *testing.T) {
	p := packagesWith(t, knownTypes(t), wrap(tx("0052", "A1"), tx("0200", "A1"), tx("0052", "B1"), tx("0200", "B1"), tx("9952", "B1")))[0]
	ts := p.Transactions()
	if len(ts) != 2 || ts[0].Tail() != nil || ts[1].Tail() == nil {
		t.Fatalf("got %d transactions; want two, the first without a tail", len(ts))
	}
	if got := p.Issues(); len(got) != 1 || got[0].Kind != portfolio.TransactionUnclosed || got[0].Line != 3 || got[0].RecordType != "0200" {
		t.Errorf("issues %+v, want TransactionUnclosed at line 3, the last record of the first transaction", got)
	}
}

func TestATransactionThatMeetsTheEndOfThePackageIsUnclosed(t *testing.T) {
	for name, content := range map[string]string{
		"trailer":     wrap(tx("0052", "A1"), tx("0200", "A1")),
		"no trailer":  file(header("8001", '1'), tx("0052", "A1"), tx("0200", "A1")),
		"next header": file(header("8001", '1'), tx("0052", "A1"), tx("0200", "A1"), header("8001", '1'), trailer()),
	} {
		t.Run(name, func(t *testing.T) {
			p := packages(t, content)[0]
			ts := p.Transactions()
			if len(ts) != 1 || ts[0].Tail() != nil || len(ts[0].Records()) != 2 {
				t.Fatalf("transactions %d; want one without tail and with 2 records", len(ts))
			}
			if is := p.Issues(); len(is) == 0 || is[0].Kind != portfolio.TransactionUnclosed || is[0].Line != 3 {
				t.Errorf("issues %+v, want TransactionUnclosed at line 3 first", is)
			}
		})
	}
}

func TestATransactionTrailerWithoutHeadBelongsToNoTransaction(t *testing.T) {
	p := packages(t, wrap(tx("0200", "A1"), tx("9952", "A1")))[0]
	if len(p.Transactions()) != 0 {
		t.Errorf("got %d transactions, want 0", len(p.Transactions()))
	}
	if got := p.Issues(); len(got) != 1 || got[0].Kind != portfolio.TransactionTrailerWithoutHead || got[0].Line != 3 {
		t.Errorf("issues %+v, want TransactionTrailerWithoutHead at line 3", got)
	}
	if got := keysOf(p.Contracts()); !slices.Equal(got, []string{"A1"}) || len(p.Contracts()[0].Records()) != 1 {
		t.Errorf("contracts %v; the frame must not become part of one", got)
	}
}

func TestTheSlicesOfATransactionAreCopies(t *testing.T) {
	p := packages(t, wrap(tx("0052", "A1"), tx("0200", "A1"), tx("9952", "A1")))[0]
	p.Transactions()[0] = portfolio.Transaction{}
	ts := p.Transactions()
	ts[0].Records()[0] = nil
	ts[0].Contracts()[0] = portfolio.Contract{}
	if ts[0].Records()[0] == nil || ts[0].Contracts()[0].Key().PolicyNumber != "A1" {
		t.Error("changing a returned slice changed the transaction")
	}
	if p.Transactions()[0].Head() == nil {
		t.Error("changing the slice of Transactions changed the package")
	}
}

func TestTheZeroTransactionIsEmpty(t *testing.T) {
	var x portfolio.Transaction
	if x.Head() != nil || x.Tail() != nil || len(x.Records()) != 0 || len(x.Contracts()) != 0 {
		t.Error("the zero Transaction is not empty")
	}
}

func TestPackagesAndTransactionsNeverPrintPolicyNumbers(t *testing.T) {
	p := packages(t, wrap(data("0100", "8001", "050", "Zebra1"), tx("0052", "Zebra2"), tx("0200", "Zebra2"), tx("9952", "Zebra2")))[0]
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
		for name, subject := range map[string]any{"*Package": p, "Package": *p, "Transaction": p.Transactions()[0]} {
			if got := fmt.Sprintf(verb, subject); strings.Contains(got, "Zebra") {
				t.Errorf("%s with %s reveals a policy number: %q", name, verb, got)
			}
		}
	}
}

// The second part of 0052 belongs to the transaction of the first (ds0052: the category and kind of
// the transaction stand in part 1 only), so it opens none of its own and no transaction is unclosed.
func TestThePartTwoOfTheTransactionHeadStaysInTheTransaction(t *testing.T) {
	part2 := tx("0052", "A1")
	part2.number = '2'
	p := packages(t, wrap(tx("0052", "A1"), part2, tx("0200", "A1"), tx("9952", "A1")))[0]
	ts := p.Transactions()
	if len(ts) != 1 || len(p.Issues()) != 0 {
		t.Fatalf("%d transactions, issues %+v; want one and none", len(ts), p.Issues())
	}
	if got, want := types(ts[0].Records()), []string{"0052", "0052", "0200", "9952"}; !slices.Equal(got, want) {
		t.Errorf("records %v, want %v", got, want)
	}
	if ts[0].Head().Raw()[255] != '1' {
		t.Error("the head is not part 1")
	}
}

// A part 2 without an open transaction is a head like any other, and a second part 1 still ends the first.
func TestAPartTwoWithoutAnOpenTransactionOpensOne(t *testing.T) {
	part2 := tx("0052", "A1")
	part2.number = '2'
	p := packages(t, wrap(part2, tx("0200", "A1"), tx("9952", "A1")))[0]
	if ts := p.Transactions(); len(ts) != 1 || ts[0].Tail() == nil {
		t.Errorf("%d transactions, want one with a tail", len(ts))
	}
}

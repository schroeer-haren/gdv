// SPDX-License-Identifier: MIT

package portfolio_test

import (
	"slices"
	"testing"

	"github.com/schroeer-haren/gdv/portfolio"
)

func statement(typ string, number byte) rec { return rec{typ: typ, insurer: "8001", number: number} }

func TestACommissionStatementIsAPackageFrom3001To3999(t *testing.T) {
	ps := packages(t, file(
		statement("3001", '1'), statement("3100", '1'), statement("3200", '1'), statement("3999", 0),
	))
	if len(ps) != 1 {
		t.Fatalf("got %d packages, want 1", len(ps))
	}
	p := ps[0]
	if got, want := types(p.Records()), []string{"3001", "3100", "3200", "3999"}; !slices.Equal(got, want) {
		t.Errorf("Records = %v, want %v", got, want)
	}
	if len(p.Header()) != 1 || p.Trailer() == nil || p.Trailer().RecordType() != "3999" {
		t.Errorf("header of %d records, trailer %v; want 2 and the 3999", len(p.Header()), p.Trailer())
	}
	if p.Kind() != portfolio.Statement {
		t.Errorf("Kind = %v, want Statement", p.Kind())
	}
	if len(p.Issues()) != 0 || len(p.Contracts()) != 0 {
		t.Errorf("issues %v, %d contracts; want none: the bytes 5 to 42 of a statement record are no key", p.Issues(), len(p.Contracts()))
	}
}

func TestEvery3001BeginsAPackage(t *testing.T) {
	// the 3001 has only part 1 in the XML of 2005: a second one is no part of the first
	ps := packages(t, file(statement("3001", '1'), statement("3001", '2'), statement("3999", 0)))
	if len(ps) != 2 || len(ps[0].Header()) != 1 || len(ps[1].Header()) != 1 {
		t.Fatalf("got %d packages, want 2 with one header record each", len(ps))
	}
}

func TestAPortfolioAndAStatementInOneFileAreTwoPackagesOfTheirKind(t *testing.T) {
	ps := packages(t, file(
		header("8001", '1'), data("0100", "8001", "050", "A1"), trailer(),
		statement("3001", '1'), statement("3999", 0),
	))
	if len(ps) != 2 || ps[0].Kind() != portfolio.Portfolio || ps[1].Kind() != portfolio.Statement {
		t.Fatalf("got %d packages; want a portfolio, then a statement", len(ps))
	}
}

func TestAStatementHeaderWithoutTrailerBeforeItEndsThePackage(t *testing.T) {
	ps := packages(t, file(header("8001", '1'), data("0100", "8001", "050", "A1"), statement("3001", '1'), statement("3999", 0)))
	if len(ps) != 2 {
		t.Fatalf("got %d packages, want 2", len(ps))
	}
	if got := kinds(ps[0].Issues()); !slices.Equal(got, []portfolio.IssueKind{portfolio.MissingTrailer}) {
		t.Errorf("first package: issues %v, want MissingTrailer", got)
	}
}

func TestThePackageKindFollowsTheHeaderThenTheTrailerThenTheFirstRecord(t *testing.T) {
	for name, c := range map[string]struct {
		content string
		want    portfolio.Kind
	}{
		"statement header":   {file(statement("3001", '1')), portfolio.Statement},
		"portfolio header":   {file(header("8001", '1')), portfolio.Portfolio},
		"statement trailer":  {file(statement("3100", '1'), statement("3999", 0)), portfolio.Statement},
		"portfolio trailer":  {file(data("0100", "8001", "050", "A1"), trailer()), portfolio.Portfolio},
		"statement record":   {file(statement("3100", '1')), portfolio.Statement},
		"portfolio record":   {file(data("0100", "8001", "050", "A1")), portfolio.Portfolio},
		"MIME as first":      {file(rec{typ: "9951"}), portfolio.Portfolio},
		"0001 with a 3999":   {file(header("8001", '1'), statement("3999", 0)), portfolio.Portfolio},
		"3001 with a 9999":   {file(statement("3001", '1'), trailer()), portfolio.Statement},
		"header wins":        {file(header("8001", '1'), statement("3100", '1'), trailer()), portfolio.Portfolio},
		"trailer beats data": {file(data("0100", "8001", "050", "A1"), statement("3999", 0)), portfolio.Statement},
	} {
		t.Run(name, func(t *testing.T) {
			if got := packages(t, c.content)[0].Kind(); got != c.want {
				t.Errorf("Kind = %v, want %v", got, c.want)
			}
		})
	}
}

func TestKindHasAName(t *testing.T) {
	for k, want := range map[portfolio.Kind]string{portfolio.Portfolio: "Portfolio", portfolio.Statement: "Statement", portfolio.Kind(9): "Kind(9)"} {
		if got := k.String(); got != want {
			t.Errorf("Kind(%d).String() = %q, want %q", int(k), got, want)
		}
	}
}

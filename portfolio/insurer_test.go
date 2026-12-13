// SPDX-License-Identifier: MIT

package portfolio_test

import (
	"slices"
	"testing"

	"github.com/schroeer-haren/gdv/portfolio"
)

func TestARecordOfAnotherInsurerThanTheHeaderIsReportedOncePerInsurer(t *testing.T) {
	// real files change the insurer number inside a bundle: the records stay
	p := packages(t, wrap(
		data("0100", "8001", "050", "A1"),
		data("0100", "8002", "050", "A2"), data("0200", "8002", "050", "A2"),
		data("0100", "8003", "050", "A3"),
	))[0]
	got := p.Issues()
	if len(got) != 2 || got[0].Kind != portfolio.InsurerMismatch || got[0].Line != 3 || got[1].Kind != portfolio.InsurerMismatch || got[1].Line != 5 {
		t.Errorf("issues %+v, want InsurerMismatch at lines 3 and 5, the first record of each other insurer", got)
	}
	if n := len(p.Contracts()); n != 3 {
		t.Errorf("got %d contracts, want 3: the insurer is part of the key", n)
	}
}

func TestTheInsurerOfAHeaderPartIsCheckedToo(t *testing.T) {
	p := packagesWith(t, knownTypes(t), file(header("8001", '1'), header("8002", '2'), trailer()))[0]
	if got := p.Issues(); len(got) != 1 || got[0].Kind != portfolio.InsurerMismatch || got[0].Line != 2 || got[0].RecordType != "0001" {
		t.Errorf("issues %+v, want InsurerMismatch at line 2", got)
	}
}

func TestWithoutHeaderTheFirstInsurerIsTheReference(t *testing.T) {
	p := packages(t, file(data("0100", "8001", "050", "A1"), data("0100", "8001", "050", "A2"), data("0100", "8002", "050", "A3"), trailer()))[0]
	if got := kinds(p.Issues()); !slices.Equal(got, []portfolio.IssueKind{portfolio.MissingHeader, portfolio.InsurerMismatch}) {
		t.Errorf("issues %v, want MissingHeader and one InsurerMismatch", got)
	}
}

func TestBlankInsurersAndOtherFramesAreNoMismatch(t *testing.T) {
	blank := data("0100", "", "050", "A1")
	p := packages(t, wrap(blank, data("0100", "8001", "050", "A1"), rec{typ: "XY12", insurer: "9999"}, statement("3100", '1')))[0]
	if got := p.Issues(); len(got) != 0 {
		t.Errorf("issues %v, want none: a blank insurer is unknown, and garbled and statement records carry no insurer there", got)
	}
}

func TestATransactionFrameCarriesTheInsurerLikeAnyRecord(t *testing.T) {
	p := packagesWith(t, knownTypes(t), wrap(data("0052", "8002", "050", "A1"), data("0200", "8001", "050", "A1"), data("9952", "8002", "050", "A1")))[0]
	if got := p.Issues(); len(got) != 1 || got[0].Line != 2 || got[0].RecordType != "0052" {
		t.Errorf("issues %+v, want one InsurerMismatch at the 0052 in line 2", got)
	}
}

func TestEveryPackageHasItsOwnInsurerReference(t *testing.T) {
	ps := packages(t, file(header("8001", '1'), trailer(), header("8002", '1'), data("0100", "8002", "050", "A1"), trailer()))
	for i, p := range ps {
		if len(p.Issues()) != 0 {
			t.Errorf("package %d: issues %v, want none", i, p.Issues())
		}
	}
}

func TestAnInsurerReportedInOnePackageIsReportedAgainInTheNext(t *testing.T) {
	ps := packages(t, file(
		header("8001", '1'), data("0100", "8002", "050", "A1"), trailer(),
		header("8001", '1'), data("0100", "8002", "050", "A1"), trailer(),
	))
	for i, p := range ps {
		if got := kinds(p.Issues()); !slices.Equal(got, []portfolio.IssueKind{portfolio.InsurerMismatch}) {
			t.Errorf("package %d: issues %v, want InsurerMismatch", i, got)
		}
	}
}

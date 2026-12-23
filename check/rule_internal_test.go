// SPDX-License-Identifier: MIT

package check

import (
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/portfolio"
)

// wantSeverity is the table of docs/check.md, written by hand.
var wantSeverity = map[Rule]Severity{
	RecordTooShort: Error, RecordTooLong: Error, LineCut: Error, RecordTypeInvalid: Error,
	RecordUnknown: Error, TypeUndescribed: Warning,
	SuspectCharacters: Warning, NumberEmpty: Warning, DiscriminatorMismatch: Warning, VersionUnknown: Warning,
	LayoutAmbiguous: Info, ContractAmbiguous: Info, FallbackUsed: Info,
	MissingHeader: Error, MissingTrailer: Error, HeaderPartWithoutHeader: Error,
	TransactionUnclosed: Error, TransactionTrailerWithoutHead: Error,
	InsurerMismatch: Warning, PolicyNumberEmpty: Warning,
	TrailerCountMismatch: Error, FileEmpty: Warning,
	NumberInvalid: Error, NumberLeftAligned: Warning, NumberBlank: Info, NumberBlankPadded: Warning,
	DateInvalid: Error, DateBlank: Info, DateBlankPadded: Warning,
	SignInvalid: Warning, KeyUnknown: Warning, KeyZero: Info, CatalogUnusable: Error,
}

func TestEverySeverityOfTheTableIsTheOneTheDocumentNames(t *testing.T) {
	t.Parallel()
	for rule, want := range wantSeverity {
		if got, ok := severities[rule]; !ok || got != want {
			t.Errorf("%s: severity %v (in table %v), want %v", rule, got, ok, want)
		}
	}
	for rule := range severities {
		if _, ok := wantSeverity[rule]; !ok {
			t.Errorf("%s is in the table but not in the document", rule)
		}
	}
}

// A new issue kind in gdv or portfolio without a rule would pass silently as a
// finding of no rule: walk the kinds up to the fallback text of String.
func TestEveryIssueKindHasARuleOfTheSameName(t *testing.T) {
	t.Parallel()
	seen := map[string]string{}
	walk := func(pkg string, name func(int) string) {
		n := 0
		for k := 1; !strings.Contains(name(k), "("); k++ {
			n++
			if _, ok := severities[Rule(name(k))]; !ok {
				t.Errorf("%s kind %q has no rule of that name", pkg, name(k))
			}
			if other, dup := seen[name(k)]; dup {
				t.Errorf("%s kind %q is also a kind of %s", pkg, name(k), other)
			}
			seen[name(k)] = pkg
		}
		if n == 0 {
			t.Errorf("%s: no kinds walked", pkg)
		}
	}
	walk("gdv", func(k int) string { return gdv.IssueKind(k).String() })
	walk("portfolio", func(k int) string { return portfolio.IssueKind(k).String() })
}

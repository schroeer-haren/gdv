// SPDX-License-Identifier: MIT

package portfolio_test

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/portfolio"
)

// wrap puts records into a package with header and trailer.
func wrap(rs ...rec) string {
	return file(append(append([]rec{header("8001", '1')}, rs...), trailer())...)
}

func TestContractsAreKeyedByPolicyNumberAndSequenceNumber(t *testing.T) {
	other := func(r rec, insurer, policy, seq string) rec {
		r.insurer, r.policy, r.seq = insurer, policy, seq
		return r
	}
	base := data("0100", "8001", "050", "A1")
	p := packages(t, wrap(
		base,
		other(base, "8002", "A1", "01"), // other insurer: the same contract
		other(base, "8001", "A2", "01"), // other policy number
		other(base, "8001", "A1", "02"), // other sequence number
		data("0200", "8001", "050", "A1"),
	))[0]
	want := []portfolio.Key{
		{PolicyNumber: "A1", SequenceNumber: "01"},
		{PolicyNumber: "A2", SequenceNumber: "01"},
		{PolicyNumber: "A1", SequenceNumber: "02"},
	}
	var got []portfolio.Key
	for _, c := range p.Contracts() {
		got = append(got, c.Key())
	}
	if !slices.Equal(got, want) {
		t.Fatalf("keys %v, want %v in the order of first appearance", got, want)
	}
	if n := len(p.Contracts()[0].Records()); n != 3 {
		t.Errorf("the first contract has %d records, want 3 (two 0100 of two insurers and the 0200)", n)
	}
	if got := kinds(p.Issues()); !slices.Equal(got, []portfolio.IssueKind{portfolio.InsurerMismatch}) {
		t.Errorf("issues %v, want the insurer change reported", got)
	}
}

func TestThePolicyNumberLosesSurroundingBlanksButKeepsLeadingZeros(t *testing.T) {
	r := data("0100", "8001", "050", "")
	r.policy = "  00012 3 "
	p := packages(t, wrap(r))[0]
	if got, want := p.Contracts()[0].Key().PolicyNumber, "00012 3"; got != want {
		t.Errorf("PolicyNumber = %q, want %q", got, want)
	}
}

func TestAnEmptyPolicyNumberIsNoContractButAnIssue(t *testing.T) {
	p := packagesWith(t, knownTypes(t), wrap(data("0100", "8001", "050", ""), data("0200", "8001", "050", "A1")))[0]
	if len(p.Contracts()) != 1 {
		t.Errorf("got %d contracts, want 1: the record without policy number is none", len(p.Contracts()))
	}
	if got := kinds(p.Issues()); !slices.Equal(got, []portfolio.IssueKind{portfolio.PolicyNumberEmpty}) {
		t.Fatalf("issues %v, want PolicyNumberEmpty", got)
	}
	if is := p.Issues()[0]; is.Line != 2 || is.RecordType != "0100" {
		t.Errorf("issue %+v, want line 2, record type 0100", is)
	}
	if got := types(p.Records()); !slices.Equal(got, []string{"0001", "0100", "0200", "9999"}) {
		t.Errorf("Records = %v: the record of the issue must stay in the package", got)
	}
}

func TestARecordTooShortForTheKeyHasAnEmptyPolicyNumber(t *testing.T) {
	// 4 bytes: reads as blanks from there on, like everywhere in the library
	content := header("8001", '1').String() + "\n0100\n" + trailer().String() + "\n"
	p := packages(t, content)[0]
	if got := kinds(p.Issues()); !slices.Equal(got, []portfolio.IssueKind{portfolio.PolicyNumberEmpty}) {
		t.Errorf("issues %v, want PolicyNumberEmpty", got)
	}
}

func TestMotorWithSeveralLinesOfBusinessIsOneContract(t *testing.T) {
	p := packages(t, wrap(
		data("0200", "8001", "050", "A1"), data("0210", "8001", "050", "A1"),
		data("0220", "8001", "051", "A1"), data("0220", "8001", "053", "A1"), data("0220", "8001", "051", "A1"),
	))[0]
	cs := p.Contracts()
	if len(cs) != 1 {
		t.Fatalf("got %d contracts, want 1", len(cs))
	}
	if got, want := cs[0].LinesOfBusiness(), []string{"050", "051", "053"}; !slices.Equal(got, want) {
		t.Errorf("LinesOfBusiness = %v, want %v, each once in the order of first appearance", got, want)
	}
	if len(p.Issues()) != 0 {
		t.Errorf("Issues = %v, want none: only the 0200 part 1 decides the line of the contract", p.Issues())
	}
}

func TestRecordsWithoutLineOfBusinessAddNoLine(t *testing.T) {
	// the description itself has 0212 and 0222 without a line of business
	p := packages(t, wrap(data("0200", "8001", "050", "A1"), data("0222", "8001", "", "A1")))[0]
	if got := p.Contracts()[0].LinesOfBusiness(); !slices.Equal(got, []string{"050"}) {
		t.Errorf("LinesOfBusiness = %v, want [050]", got)
	}
}

func TestTwoContractRecordsWithDifferentLinesUnderOnePolicyNumberAreTwoContracts(t *testing.T) {
	// FAQ: "Für eindeutige Zuordnung eines Vertrages ist immer die Kombination aus VSNR und Sparte auf der 200er Ebene bereitzustellen"
	p := packages(t, wrap(
		data("0200", "8001", "030", "A1"), data("0100", "8001", "030", "A1"),
		data("0200", "8001", "040", "A1"), data("0210", "8001", "040", "A1"), data("0210", "8001", "030", "A1"),
	))[0]
	cs := p.Contracts()
	if len(cs) != 2 {
		t.Fatalf("got %d contracts, want 2", len(cs))
	}
	if cs[0].LineOfBusiness() != "030" || cs[1].LineOfBusiness() != "040" || cs[0].Key() != cs[1].Key() {
		t.Errorf("lines %q and %q, keys %v and %v; want 030 and 040 under one key", cs[0].LineOfBusiness(), cs[1].LineOfBusiness(), cs[0].Key(), cs[1].Key())
	}
	if got := []int{len(cs[0].Records()), len(cs[1].Records())}; !slices.Equal(got, []int{3, 2}) {
		t.Errorf("records per contract %v, want [3 2]: each record joins the contract of its line", got)
	}
	if len(p.Issues()) != 0 {
		t.Errorf("issues %v, want none", p.Issues())
	}
}

func TestARecordThatFitsNoContractJoinsTheLatest0200AndIsReportedIfAmbiguous(t *testing.T) {
	for name, line := range map[string]string{"blank line": "", "bundle line without 0200 of its own": "000", "unknown line": "999"} {
		t.Run(name, func(t *testing.T) {
			p := packages(t, wrap(
				data("0200", "8001", "030", "A1"), data("0200", "8001", "040", "A1"), data("0210", "8001", line, "A1"),
			))[0]
			cs := p.Contracts()
			if len(cs[0].Records()) != 1 || len(cs[1].Records()) != 2 {
				t.Errorf("records per contract %d and %d, want 1 and 2: the latest 0200 takes it", len(cs[0].Records()), len(cs[1].Records()))
			}
			if got := p.Issues(); len(got) != 1 || got[0].Kind != portfolio.ContractAmbiguous || got[0].Line != 4 {
				t.Errorf("issues %+v, want ContractAmbiguous at line 4", got)
			}
		})
	}
}

func TestRecordsBeforeTheir0200WaitForTheFirstOne(t *testing.T) {
	// a file sorted by record type: 0100 before 0200; the first 0200 takes them whatever its line
	p := packages(t, wrap(data("0100", "8001", "030", "A1"), data("0200", "8001", "040", "A1"), data("0210", "8001", "040", "A1")))[0]
	cs := p.Contracts()
	if len(cs) != 1 || len(cs[0].Records()) != 3 || cs[0].LineOfBusiness() != "040" || len(p.Issues()) != 0 {
		t.Errorf("%d contracts, issues %v; want one contract of line 040 with 3 records and no issue", len(cs), p.Issues())
	}
}

func TestAContractWithoutA0200HasNoLine(t *testing.T) {
	p := packages(t, wrap(data("0100", "8001", "030", "A1")))[0]
	if got := p.Contracts()[0].LineOfBusiness(); got != "" {
		t.Errorf("LineOfBusiness = %q, want none", got)
	}
}

// Records that wait for a 0200 are collected from a map by line of business; the
// issues of the ones that fit no contract still come in the order of the file (many
// lines, so that a map order cannot give it by chance).
func TestAmbiguousWaitingRecordsAreReportedInFileOrder(t *testing.T) {
	var rs []rec
	for _, line := range []string{"071", "013", "090", "042", "066", "008", "055", "031", "084", "027"} {
		rs = append(rs, data("0100", "8001", line, "A1")) // no 0200 has these lines
	}
	rs = append(rs, data("0200", "8001", "030", "A1"), data("0200", "8001", "040", "A1"))
	issues := packages(t, wrap(rs...))[0].Issues()
	if len(issues) != 10 {
		t.Fatalf("%d issues, want ContractAmbiguous for each of the 10 records: %v", len(issues), issues)
	}
	for i, is := range issues {
		if is.Kind != portfolio.ContractAmbiguous || is.Line != i+2 { // line 1 is the header
			t.Fatalf("issue %d is %v at line %d, want ContractAmbiguous at line %d: the file order", i, is.Kind, is.Line, i+2)
		}
	}
}

// manyLines is a package of one contract whose records have n different lines of
// business.
func manyLines(n int) string {
	const digits = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz-_"
	rs := []rec{data("0200", "8001", "000", "A1")}
	for i := range n {
		rs = append(rs, data("0210", "8001", string([]byte{digits[i>>12&63], digits[i>>6&63], digits[i&63]}), "A1"))
	}
	return wrap(rs...)
}

func TestManyLinesOfBusinessAreListedInOrderOfFirstAppearance(t *testing.T) {
	const n = 25_000
	lines := packages(t, manyLines(n))[0].Contracts()[0].LinesOfBusiness()
	if len(lines) != n || lines[0] != "000" || lines[1] != "001" {
		t.Errorf("%d lines, first %v; want %d in order of first appearance", len(lines), lines[:2], n)
	}
}

func TestRecordsBeforeTheir0200JoinTheNextOneOfTheirLine(t *testing.T) {
	front := func(typ, line string) rec { return data(typ, "8001", line, "A1") }
	for name, rs := range map[string][]rec{
		"one contract after the other": {
			front("0100", "030"), front("0200", "030"), front("0210", "030"),
			front("0100", "040"), front("0200", "040"), front("0210", "040"),
		},
		"sorted by record type": {
			front("0100", "030"), front("0100", "040"), front("0200", "030"), front("0200", "040"),
			front("0210", "030"), front("0210", "040"),
		},
		"sorted, lines the other way round": {
			front("0100", "040"), front("0100", "030"), front("0200", "030"), front("0200", "040"),
			front("0210", "040"), front("0210", "030"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := packages(t, wrap(rs...))[0]
			cs := p.Contracts()
			if len(cs) != 2 || len(p.Issues()) != 0 {
				t.Fatalf("%d contracts, issues %v; want two and no issue", len(cs), p.Issues())
			}
			for _, c := range cs {
				if got := types(c.Records()); !slices.Equal(got, []string{"0100", "0200", "0210"}) {
					t.Errorf("contract %s: records %v, want 0100, 0200, 0210", c.LineOfBusiness(), got)
				}
				for _, r := range c.Records() {
					if v := string(r.Raw()[10:13]); v != c.LineOfBusiness() {
						t.Errorf("contract %s holds a record of line %s", c.LineOfBusiness(), v)
					}
				}
			}
		})
	}
}

func TestAWaitingRecordWithNoMatchingLineJoinsTheNextContractAndIsReported(t *testing.T) {
	p := packagesWith(t, knownTypes(t), wrap(
		data("0100", "8001", "999", "A1"), data("0200", "8001", "030", "A1"), data("0200", "8001", "040", "A1"),
	))[0]
	cs := p.Contracts()
	if got := types(cs[0].Records()); len(cs) != 2 || !slices.Equal(got, []string{"0100", "0200"}) {
		t.Fatalf("%d contracts, first with %v; want two, the first with the 0100 and its 0200", len(cs), got)
	}
	if got := p.Issues(); len(got) != 1 || got[0].Kind != portfolio.ContractAmbiguous || got[0].Line != 2 || got[0].RecordType != "0100" {
		t.Errorf("issues %+v, want ContractAmbiguous at the 0100 in line 2", got)
	}
}

func TestAWaitingRecordAfterTheLast0200JoinsTheLatestOne(t *testing.T) {
	p := packages(t, wrap(data("0200", "8001", "030", "A1"), data("0200", "8001", "040", "A1"), data("0100", "8001", "999", "A1")))[0]
	cs := p.Contracts()
	if len(cs[0].Records()) != 1 || len(cs[1].Records()) != 2 || len(p.Issues()) != 1 {
		t.Errorf("records per contract %d and %d, issues %v; want 1 and 2 and one issue", len(cs[0].Records()), len(cs[1].Records()), p.Issues())
	}
}

func TestContractRecordsThatFitTheirContractAreNoIssue(t *testing.T) {
	part2 := data("0200", "8001", "040", "A1")
	part2.number = '2'
	blank := data("0200", "8001", "", "A1")
	sequel := data("0200", "8001", "040", "A1")
	sequel.seq = "02"
	for name, rs := range map[string][]rec{
		"same line twice":            {data("0200", "8001", "030", "A1"), data("0200", "8001", "030", "A1")},
		"part 2 with another line":   {data("0200", "8001", "030", "A1"), part2},
		"second without line":        {data("0200", "8001", "030", "A1"), blank},
		"first without line":         {blank, data("0200", "8001", "030", "A1")},
		"same lines, two contracts":  {data("0200", "8001", "030", "A1"), data("0200", "8001", "040", "A2")},
		"other record types differ":  {data("0200", "8001", "030", "A1"), data("0210", "8001", "040", "A1")},
		"other sequence, other line": {data("0200", "8001", "030", "A1"), sequel},
	} {
		t.Run(name, func(t *testing.T) {
			if is := packages(t, wrap(rs...))[0].Issues(); len(is) != 0 {
				t.Errorf("issues %v, want none", is)
			}
		})
	}
}

func TestRecordsOfUnknownAndExtensionTypesStayWithTheirContract(t *testing.T) {
	p := packages(t, wrap(
		data("0200", "8001", "050", "A1"), data("0800", "8001", "050", "A1"), data("0899", "8001", "", "A1"),
		data("0777", "8001", "050", "A1"), data("0200", "8001", "050", "B1"),
	))[0]
	cs := p.Contracts()
	if len(cs) != 2 {
		t.Fatalf("got %d contracts, want 2", len(cs))
	}
	if got := types(cs[0].Records()); !slices.Equal(got, []string{"0200", "0800", "0899", "0777"}) {
		t.Errorf("records of the first contract %v, want 0200, 0800, 0899, 0777 in file order", got)
	}
}

func TestRecordsWithoutRecordStartBelongToNoContract(t *testing.T) {
	garbled := rec{typ: "XY12", insurer: "8001", policy: "A1", seq: "01"}
	statement := rec{typ: "3100", insurer: "8001", policy: "A1", seq: "01"}
	p := packages(t, wrap(data("0100", "8001", "050", "A1"), garbled, statement))[0]
	if got := types(p.Contracts()[0].Records()); !slices.Equal(got, []string{"0100"}) {
		t.Errorf("records of the contract %v, want only the 0100", got)
	}
	if len(p.Contracts()) != 1 || len(p.Issues()) != 0 {
		t.Errorf("%d contracts, issues %v; want one contract and no issue", len(p.Contracts()), p.Issues())
	}
	if n := len(p.Records()); n != 5 {
		t.Errorf("package has %d records, want all 5", n)
	}
}

func TestDocumentsStayWithTheirContract(t *testing.T) {
	// the pages of 2002 to 2023 give 9950 and 9951 the record start: insurer 5, line 11, policy number 14, sequence number 31
	p := packages(t, wrap(
		data("0200", "8001", "050", "A1"), data("9950", "8001", "050", "A1"), data("9951", "8001", "050", "A1"), data("0200", "8001", "050", "B1"),
	))[0]
	cs := p.Contracts()
	if len(cs) != 2 || !slices.Equal(types(cs[0].Records()), []string{"0200", "9950", "9951"}) {
		t.Errorf("%d contracts; want the first to hold 0200, 9950, 9951", len(cs))
	}
}

func TestAPieceOfACutLineHasNoKey(t *testing.T) {
	// a line over 4 KiB is cut; the second piece does not start at a record
	// boundary, so its bytes must not be read as a key, even if they look like one
	long := data("0100", "8001", "050", "A1").String() + strings.Repeat("x", 4096-recordLen)
	piece := data("0200", "8001", "050", "ZZ").String()
	content := header("8001", '1').String() + "\n" + long + piece + "\n" + trailer().String() + "\n"
	p := packages(t, content)[0]
	if len(p.Contracts()) != 1 || p.Contracts()[0].Key().PolicyNumber != "A1" {
		t.Errorf("contracts %d; want only the one of the first piece", len(p.Contracts()))
	}
}

func TestTheSlicesOfAContractAreCopies(t *testing.T) {
	c := packages(t, wrap(data("0100", "8001", "050", "A1")))[0].Contracts()[0]
	c.Records()[0] = nil
	c.LinesOfBusiness()[0] = "x"
	if c.Records()[0] == nil || c.LinesOfBusiness()[0] != "050" {
		t.Error("changing a returned slice changed the contract")
	}
}

const secretPolicy = "Zebra8001"

func secretContract(t *testing.T) portfolio.Contract {
	t.Helper()
	return packages(t, wrap(data("0100", "8001", "050", secretPolicy)))[0].Contracts()[0]
}

func TestAContractNeverPrintsItsPolicyNumber(t *testing.T) {
	c := secretContract(t)
	type holder struct {
		c  portfolio.Contract
		cs []portfolio.Contract
	}
	h := holder{c, []portfolio.Contract{c}}
	var outputs []string
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
		outputs = append(outputs, fmt.Sprintf(verb, c), fmt.Sprintf(verb, &c))
	}
	for _, verb := range []string{"%v", "%+v", "%#v"} { // nested in unexported fields fmt cannot call Format
		outputs = append(outputs, fmt.Sprintf(verb, h), fmt.Sprintf(verb, []holder{h}))
	}
	for _, got := range outputs {
		for _, leak := range []string{"Zebra", fmt.Sprintf("%x", secretPolicy), "90 101 98"} {
			if strings.Contains(got, leak) {
				t.Errorf("output %q reveals the policy number", got)
			}
		}
	}
	if got := fmt.Sprintf("%v", c); !strings.Contains(got, "redacted") {
		t.Errorf("%%v = %q, want it to say that it is redacted", got)
	}
}

func TestSlogNeverRevealsAContract(t *testing.T) {
	c := secretContract(t)
	for name, h := range map[string]func(*bytes.Buffer) slog.Handler{
		"text": func(b *bytes.Buffer) slog.Handler { return slog.NewTextHandler(b, nil) },
		"json": func(b *bytes.Buffer) slog.Handler { return slog.NewJSONHandler(b, nil) },
	} {
		var buf bytes.Buffer
		slog.New(h(&buf)).Info("read", "contract", c)
		if out := buf.String(); strings.Contains(out, "Zebra") || !strings.Contains(out, "portfolio.Contract{redacted}") {
			t.Errorf("%s handler: %q", name, out)
		}
	}
}

func TestSerializingAContractIsAnError(t *testing.T) {
	c := secretContract(t)
	for name, subject := range map[string]any{"value": c, "in a slice": []portfolio.Contract{c}} {
		for encoder, marshal := range map[string]func(any) ([]byte, error){"json": json.Marshal, "xml": xml.Marshal} {
			out, err := marshal(subject)
			if err == nil {
				t.Errorf("%s with %s gave %s, want an error", name, encoder, out)
			} else if strings.Contains(err.Error(), "Zebra") {
				t.Errorf("%s with %s: the error reveals the policy number: %v", name, encoder, err)
			}
		}
	}
}

// The key holds the policy number: a canary in it must stay out of every output, whether the key
// is printed alone, behind a pointer, nested in unexported fields, as a map key, logged or serialized.
func TestAKeyNeverRevealsItsPolicyNumber(t *testing.T) {
	k := secretContract(t).Key()
	if k.PolicyNumber != secretPolicy {
		t.Fatalf("PolicyNumber = %q: the caller must still be able to read it", k.PolicyNumber)
	}
	// the fields are exported: fmt calls no method on an unexported field (see the doc of Key)
	type holder struct {
		K  portfolio.Key
		P  *portfolio.Key
		Ks map[portfolio.Key]int
	}
	pk := &k
	h := holder{k, pk, map[portfolio.Key]int{k: 1}}
	var outputs []string
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
		outputs = append(outputs, fmt.Sprintf(verb, k), fmt.Sprintf(verb, pk), fmt.Sprintf(verb, []portfolio.Key{k}),
			fmt.Sprintf(verb, map[portfolio.Key]int{k: 1}), fmt.Sprintf(verb, h), fmt.Sprintf(verb, &h))
	}
	outputs = append(outputs, fmt.Errorf("key %v: %w", k, errors.New("x")).Error())
	for _, out := range outputs {
		for _, leak := range []string{"Zebra", fmt.Sprintf("%x", secretPolicy), "90 101 98"} {
			if strings.Contains(out, leak) {
				t.Errorf("output %q reveals the policy number", out)
			}
		}
	}
	if got := fmt.Sprintf("%v", k); !strings.Contains(got, "redacted") {
		t.Errorf("%%v = %q, want it to say that it is redacted", got)
	}
}

func TestSlogNeverRevealsAKey(t *testing.T) {
	k := secretContract(t).Key()
	for name, h := range map[string]func(*bytes.Buffer) slog.Handler{
		"text": func(b *bytes.Buffer) slog.Handler { return slog.NewTextHandler(b, nil) },
		"json": func(b *bytes.Buffer) slog.Handler { return slog.NewJSONHandler(b, nil) },
	} {
		var buf bytes.Buffer
		slog.New(h(&buf)).Info("read", "key", k)
		if out := buf.String(); strings.Contains(out, "Zebra") || !strings.Contains(out, "portfolio.Key{redacted}") {
			t.Errorf("%s handler: %q", name, out)
		}
	}
}

func TestSerializingAKeyIsAnError(t *testing.T) {
	k := secretContract(t).Key()
	subjects := map[string]any{"value": k, "in a slice": []portfolio.Key{k}, "as a map key": map[portfolio.Key]int{k: 1}}
	for name, subject := range subjects {
		for encoder, marshal := range map[string]func(any) ([]byte, error){"json": json.Marshal, "xml": xml.Marshal} {
			if encoder == "xml" && name == "as a map key" {
				continue // encoding/xml cannot encode a map at all
			}
			out, err := marshal(subject)
			if err == nil {
				t.Errorf("%s with %s gave %s, want an error", name, encoder, out)
			} else if strings.Contains(err.Error(), "Zebra") {
				t.Errorf("%s with %s: the error reveals the policy number: %v", name, encoder, err)
			}
		}
	}
}

func TestTheZeroContractIsEmpty(t *testing.T) {
	var c portfolio.Contract
	if c.Key() != (portfolio.Key{}) || len(c.Records()) != 0 || len(c.LinesOfBusiness()) != 0 {
		t.Error("the zero Contract is not empty")
	}
}

func part(r rec, number byte) rec {
	r.number = number
	return r
}

func TestRealFilesThatSortByRecordTypeStillGroupByContract(t *testing.T) {
	// some insurers write all 0100, then all 0200 and so on instead of one contract after the other
	p := packages(t, wrap(
		data("0100", "8001", "050", "A1"), data("0100", "8001", "050", "A2"),
		data("0200", "8001", "050", "A1"), data("0200", "8001", "050", "A2"),
		data("0210", "8001", "050", "A1"), data("0210", "8001", "050", "A2"),
	))[0]
	cs := p.Contracts()
	if len(cs) != 2 || !slices.Equal(types(cs[0].Records()), []string{"0100", "0200", "0210"}) || !slices.Equal(types(cs[1].Records()), []string{"0100", "0200", "0210"}) {
		t.Fatalf("got %d contracts; want two of 0100, 0200, 0210 each", len(cs))
	}
	if got := cs[1].Records()[0].Line(); got != 3 {
		t.Errorf("the second contract starts at line %d, want 3: records keep their file order", got)
	}
}

func TestAnExtensionRecordBetweenTheTwoPartsOfARecordStaysInTheContract(t *testing.T) {
	// practice puts 0221 between part 1 and part 2 of 0220 (gdv.xport #62)
	p := packages(t, wrap(
		part(data("0220", "8001", "050", "A1"), '1'), data("0221", "8001", "050", "A1"), part(data("0220", "8001", "050", "A1"), '2'),
	))[0]
	if len(p.Contracts()) != 1 || !slices.Equal(types(p.Contracts()[0].Records()), []string{"0220", "0221", "0220"}) {
		t.Errorf("contracts %d; want one holding 0220, 0221, 0220", len(p.Contracts()))
	}
}

func TestGapsInPartNumbersDoNotSplitAContract(t *testing.T) {
	// the FAQ allows parts 1, 2 and 4: the grouping never asks "number greater than the last"
	p := packages(t, wrap(
		part(data("0100", "8001", "050", "A1"), '1'), part(data("0100", "8001", "050", "A1"), '2'),
		part(data("0100", "8001", "050", "A1"), '4'), part(data("0100", "8001", "050", "A1"), '1'),
	))[0]
	if len(p.Contracts()) != 1 || len(p.Contracts()[0].Records()) != 4 || len(p.Issues()) != 0 {
		t.Errorf("contracts %d, issues %v; want one contract of 4 records and no issue", len(p.Contracts()), p.Issues())
	}
}

func TestOnlySpacesAreBlanksOfAPolicyNumber(t *testing.T) {
	// a tab or a NUL byte is data, not padding
	for name, policy := range map[string]string{"tab": "\tA1\t", "NUL": "\x00A1\x00"} {
		r := data("0100", "8001", "050", "")
		r.policy = policy
		if got := packages(t, wrap(r))[0].Contracts()[0].Key().PolicyNumber; got != policy {
			t.Errorf("%s: PolicyNumber = %q, want %q", name, got, policy)
		}
	}
}

func TestAKeyIsReadAsISO88591(t *testing.T) {
	// 0xC4 is "Ä" in ISO-8859-1; the key is a Go string, so it must be UTF-8 text
	r := data("0100", "8001", "050", "")
	r.policy = "\xc4X1"
	p := packages(t, wrap(r))[0]
	if got := p.Contracts()[0].Key().PolicyNumber; got != "ÄX1" {
		t.Errorf("PolicyNumber = %q, want %q", got, "ÄX1")
	}
}

func TestAWaitingRecordJoinsTheNext0200NotTheLastOne(t *testing.T) {
	p := packages(t, wrap(
		data("0200", "8001", "030", "A1"), data("0100", "8001", "999", "A1"), data("0200", "8001", "040", "A1"), data("0200", "8001", "050", "A1"),
	))[0]
	for _, c := range p.Contracts() {
		if has := slices.Contains(types(c.Records()), "0100"); has != (c.LineOfBusiness() == "040") {
			t.Errorf("contract %s: has the 0100 %t; want it in 040, the 0200 after it, not in the last one", c.LineOfBusiness(), has)
		}
	}
}

func TestTheBundleLine000IsALineOfA0200LikeAnyOther(t *testing.T) {
	// FAQ: the 0200 of a bundle carries 000; its records join it
	p := packages(t, wrap(data("0200", "8001", "030", "A1"), data("0200", "8001", "000", "A1"), data("0210", "8001", "000", "A1")))[0]
	cs := p.Contracts()
	if len(cs) != 2 || cs[1].LineOfBusiness() != "000" || len(cs[1].Records()) != 2 || len(p.Issues()) != 0 {
		t.Errorf("%d contracts, issues %v; want a contract of line 000 with 2 records and no issue", len(cs), p.Issues())
	}
}

// manyWaiting is a package whose key has n records that wait for a 0200 of their
// line and n 0200 of other lines: every 0200 must find that none of the waiting
// records is its own without looking at all of them.
func manyWaiting(n int) string {
	const digits = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz-_"
	line := func(i, shift int) string { // 64 x 64 x 32 lines of each kind
		return string([]byte{digits[shift+i>>12&31], digits[i>>6&63], digits[i&63]})
	}
	rs := make([]rec, 0, 2*n)
	for i := range n {
		rs = append(rs, data("0100", "8001", line(i, 0), "A1"))
	}
	for i := range n {
		rs = append(rs, data("0200", "8001", line(i, 32), "A1"))
	}
	return wrap(rs...)
}

func TestManyWaitingRecordsEndUpInTheirOwnContracts(t *testing.T) {
	const n = 3_000
	p := packages(t, manyWaiting(n))[0]
	if len(p.Contracts()) != n || len(p.Issues()) != n {
		t.Errorf("%d contracts, %d issues; want %d of each: no waiting record fits a 0200", len(p.Contracts()), len(p.Issues()), n)
	}
}

func TestA0200ThatIsNoFirstPartOpensNoContract(t *testing.T) {
	// part 2 of a 0200 with a line of its own, before the 0200 part 1: it waits
	// like any record and joins the one contract
	p := packages(t, wrap(part(data("0200", "8001", "030", "A1"), '2'), data("0200", "8001", "040", "A1")))[0]
	cs := p.Contracts()
	if len(cs) != 1 || cs[0].LineOfBusiness() != "040" || len(cs[0].Records()) != 2 || len(p.Issues()) != 0 {
		t.Errorf("%d contracts, issues %v; want one contract of line 040 with both records", len(cs), p.Issues())
	}
}

func TestA0200WithoutLineOpensNoContract(t *testing.T) {
	p := packages(t, wrap(data("0200", "8001", "", "A1"), data("0200", "8001", "040", "A1")))[0]
	if cs := p.Contracts(); len(cs) != 1 || cs[0].LineOfBusiness() != "040" || len(cs[0].Records()) != 2 {
		t.Errorf("%d contracts; want one of line 040 with both records", len(p.Contracts()))
	}
}

func TestARecordOfAnotherTypeWithTheLineOfA0200OpensNoContract(t *testing.T) {
	p := packages(t, wrap(data("0210", "8001", "030", "A1"), data("0200", "8001", "040", "A1")))[0]
	if cs := p.Contracts(); len(cs) != 1 || cs[0].LineOfBusiness() != "040" {
		t.Errorf("%d contracts; want one of line 040", len(p.Contracts()))
	}
}

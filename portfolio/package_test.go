// SPDX-License-Identifier: MIT

package portfolio_test

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/portfolio"
)

func TestAPackageHoldsAllRecordsInFileOrderWithHeaderAndTrailer(t *testing.T) {
	ps := packages(t, file(
		header("8001", '1'), header("8001", '2'),
		data("0100", "8001", "050", "A1"), data("0200", "8001", "050", "A1"), data("0210", "8001", "050", "A1"),
		trailer(),
	))
	if len(ps) != 1 {
		t.Fatalf("got %d packages, want 1", len(ps))
	}
	got, want := types(ps[0].Records()), []string{"0001", "0001", "0100", "0200", "0210", "9999"}
	if !slices.Equal(got, want) {
		t.Errorf("Records = %v, want %v", got, want)
	}
}

func TestHeaderPartsTwoAndThreeBelongToTheCurrentHeader(t *testing.T) {
	ps := packages(t, file(header("8001", '1'), header("8001", '2'), header("8001", '3'), data("0100", "8001", "050", "A1"), trailer()))
	if len(ps) != 1 {
		t.Fatalf("got %d packages, want 1", len(ps))
	}
	p := ps[0]
	if got := types(p.Header()); !slices.Equal(got, []string{"0001", "0001", "0001"}) {
		t.Errorf("Header = %v, want three 0001", got)
	}
	if p.Trailer() == nil || p.Trailer().RecordType() != "9999" {
		t.Errorf("Trailer = %v, want the 9999", p.Trailer())
	}
	if len(p.Issues()) != 0 {
		t.Errorf("Issues = %v, want none", p.Issues())
	}
}

func TestHeaderPartsMayBeMissing(t *testing.T) {
	// the FAQ allows gaps in part numbers: a header of only part 2 is a header
	ps := packages(t, file(header("8001", '2'), data("0100", "8001", "050", "A1"), trailer()))
	if len(ps) != 1 || len(ps[0].Header()) != 1 {
		t.Fatalf("got %d packages; want one with one header record", len(ps))
	}
	if got := kinds(ps[0].Issues()); !slices.Equal(got, []portfolio.IssueKind{portfolio.HeaderPartWithoutHeader}) {
		t.Errorf("issues %v, want HeaderPartWithoutHeader: the part 1 is missing", got)
	}
}

func TestEveryPackageHasItsOwnHeaderAndTrailer(t *testing.T) {
	ps := packages(t, file(
		header("8001", '1'), data("0100", "8001", "050", "A1"), trailer(),
		header("8002", '1'), header("8002", '2'), data("0100", "8002", "030", "B1"), data("0200", "8002", "030", "B1"), trailer(),
	))
	if len(ps) != 2 {
		t.Fatalf("got %d packages, want 2", len(ps))
	}
	if got, want := len(ps[0].Records()), 3; got != want {
		t.Errorf("first package has %d records, want %d", got, want)
	}
	if got, want := len(ps[1].Records()), 5; got != want {
		t.Errorf("second package has %d records, want %d", got, want)
	}
	for i, p := range ps {
		if len(p.Issues()) != 0 {
			t.Errorf("package %d: Issues = %v, want none", i, p.Issues())
		}
	}
}

func TestHeaderWithoutTrailerBeforeItEndsThePackageWithAnIssue(t *testing.T) {
	// 0001 part 1 without a 9999 before it begins a new package
	ps := packages(t, file(
		header("8001", '1'), data("0100", "8001", "050", "A1"),
		header("8002", '1'), data("0100", "8002", "030", "B1"), trailer(),
	))
	if len(ps) != 2 {
		t.Fatalf("got %d packages, want 2", len(ps))
	}
	if got := kinds(ps[0].Issues()); !slices.Equal(got, []portfolio.IssueKind{portfolio.MissingTrailer}) {
		t.Errorf("first package: issues %v, want MissingTrailer", got)
	}
	if ps[0].Trailer() != nil {
		t.Error("first package has a trailer")
	}
	if got := ps[0].Issues()[0].Line; got != 2 {
		t.Errorf("MissingTrailer is at line %d, want 2, the last record of the package", got)
	}
	if len(ps[1].Issues()) != 0 {
		t.Errorf("second package: Issues = %v, want none", ps[1].Issues())
	}
}

func TestAnEmptyPartNumberOfTheHeaderBeginsANewPackage(t *testing.T) {
	ps := packages(t, file(header("8001", '1'), header("8001", 0), trailer()))
	if len(ps) != 2 {
		t.Fatalf("got %d packages, want 2: a blank part number is part 1, not part 2 or 3", len(ps))
	}
}

func TestAHeaderPartTwoAfterRecordsBeginsANewPackage(t *testing.T) {
	// only directly behind the header part 2 is a part of it; later it is a header without trailer before it
	ps := packages(t, file(header("8001", '1'), data("0100", "8001", "050", "A1"), header("8001", '2'), trailer()))
	if len(ps) != 2 {
		t.Fatalf("got %d packages, want 2", len(ps))
	}
	if got := kinds(ps[0].Issues()); !slices.Equal(got, []portfolio.IssueKind{portfolio.MissingTrailer}) {
		t.Errorf("first package: issues %v, want MissingTrailer", got)
	}
	if got := kinds(ps[1].Issues()); !slices.Equal(got, []portfolio.IssueKind{portfolio.HeaderPartWithoutHeader}) {
		t.Errorf("second package: issues %v, want HeaderPartWithoutHeader", got)
	}
}

func TestAHeaderPartRightBehindATrailerBeginsANewPackage(t *testing.T) {
	ps := packages(t, file(header("8001", '1'), trailer(), header("8001", '3'), trailer()))
	if len(ps) != 2 || len(ps[1].Header()) != 1 {
		t.Fatalf("got %d packages; want 2, the second with the part 3 as its header", len(ps))
	}
}

func TestAnotherPartNumberIsNoHeaderRecord(t *testing.T) {
	// the same rule as the reader's: only parts 1, 2, 3 and blank make a header
	ps := packages(t, file(header("8001", '1'), header("8001", '4'), data("0100", "8001", "050", "A1"), header("8001", 'X'), trailer()))
	if len(ps) != 1 || len(ps[0].Header()) != 1 || len(ps[0].Records()) != 5 {
		t.Fatalf("got %d packages; want one with a header of 1 record and 5 records", len(ps))
	}
}

func TestAFileThatEndsWithoutTrailerKeepsItsPackage(t *testing.T) {
	ps := packages(t, file(header("8001", '1'), data("0100", "8001", "050", "A1")))
	if len(ps) != 1 || len(ps[0].Records()) != 2 {
		t.Fatalf("got %d packages, want one with the 2 records", len(ps))
	}
	if got := kinds(ps[0].Issues()); !slices.Equal(got, []portfolio.IssueKind{portfolio.MissingTrailer}) {
		t.Errorf("issues %v, want MissingTrailer", got)
	}
}

func TestRecordsBeforeTheFirstHeaderFormAPackageWithoutHeader(t *testing.T) {
	ps := packages(t, file(
		data("0100", "8001", "050", "A1"), data("0200", "8001", "050", "A1"), trailer(),
		header("8001", '1'), data("0100", "8001", "050", "B1"), trailer(),
	))
	if len(ps) != 2 {
		t.Fatalf("got %d packages, want 2", len(ps))
	}
	if got := kinds(ps[0].Issues()); !slices.Equal(got, []portfolio.IssueKind{portfolio.MissingHeader}) {
		t.Errorf("issues %v, want MissingHeader", got)
	}
	if got := ps[0].Issues()[0].Line; got != 1 {
		t.Errorf("MissingHeader is at line %d, want 1", got)
	}
	if len(ps[0].Header()) != 0 || len(ps[0].Records()) != 3 {
		t.Errorf("header %d records, package %d records; want 0 and 3", len(ps[0].Header()), len(ps[0].Records()))
	}
}

func TestRecordsAfterATrailerBeginAPackageWithoutHeader(t *testing.T) {
	ps := packages(t, file(header("8001", '1'), trailer(), data("0100", "8001", "050", "A1")))
	if len(ps) != 2 {
		t.Fatalf("got %d packages, want 2", len(ps))
	}
	if got := kinds(ps[1].Issues()); !slices.Equal(got, []portfolio.IssueKind{portfolio.MissingHeader, portfolio.MissingTrailer}) {
		t.Errorf("second package: issues %v, want MissingHeader and MissingTrailer", got)
	}
}

func TestATrailerWithoutAnythingBeforeIsAPackageOfItsOwn(t *testing.T) {
	ps := packages(t, file(trailer(), trailer()))
	if len(ps) != 2 {
		t.Fatalf("got %d packages, want 2", len(ps))
	}
	for i, p := range ps {
		if got := kinds(p.Issues()); !slices.Equal(got, []portfolio.IssueKind{portfolio.MissingHeader}) {
			t.Errorf("package %d: issues %v, want MissingHeader", i, got)
		}
		if p.Trailer() == nil {
			t.Errorf("package %d has no trailer", i)
		}
	}
}

func TestNoRecordsNoPackages(t *testing.T) {
	if ps := packages(t, ""); len(ps) != 0 {
		t.Errorf("got %d packages from an empty file, want 0", len(ps))
	}
}

func TestAReadErrorEndsTheSequenceAfterThePackageSoFar(t *testing.T) {
	recs := read(t, file(header("8001", '1'), data("0100", "8001", "050", "A1")))
	boom := errors.New("boom")
	seq := func(yield func(*gdv.Record, error) bool) {
		for _, r := range recs {
			if !yield(r, nil) {
				return
			}
		}
		if yield(nil, boom) {
			t.Error("the sequence is asked to go on after its error")
		}
	}
	var packages []*portfolio.Package
	var errs []error
	for p, err := range portfolio.Packages(seq) {
		if err != nil {
			errs = append(errs, err)
			continue
		}
		packages = append(packages, p)
	}
	if len(packages) != 1 || len(packages[0].Records()) != 2 {
		t.Fatalf("got %d packages, want the one with the records read so far", len(packages))
	}
	if got := kinds(packages[0].Issues()); !slices.Equal(got, []portfolio.IssueKind{portfolio.MissingTrailer}) {
		t.Errorf("issues %v, want MissingTrailer: the trailer was not read", got)
	}
	if len(errs) != 1 || !errors.Is(errs[0], boom) {
		t.Errorf("errors %v, want exactly the read error", errs)
	}
}

func TestStoppingEarlyStopsTheReading(t *testing.T) {
	recs := read(t, file(header("8001", '1'), trailer(), header("8001", '1'), trailer()))
	pulled := 0
	seq := func(yield func(*gdv.Record, error) bool) {
		for _, r := range recs {
			pulled++
			if !yield(r, nil) {
				return
			}
		}
	}
	for _, err := range portfolio.Packages(seq) {
		if err != nil {
			t.Fatal(err)
		}
		break
	}
	if pulled != 2 {
		t.Errorf("read %d records for one package of two, want 2", pulled)
	}
}

func TestNilRecordsAreSkipped(t *testing.T) {
	recs := read(t, file(header("8001", '1'), trailer()))
	seq := func(yield func(*gdv.Record, error) bool) {
		for _, r := range []*gdv.Record{nil, recs[0], nil, recs[1]} {
			if !yield(r, nil) {
				return
			}
		}
	}
	n := 0
	for p, err := range portfolio.Packages(seq) {
		if err != nil || len(p.Records()) != 2 {
			t.Fatalf("package of %d records, error %v; want 2 records", len(p.Records()), err)
		}
		n++
	}
	if n != 1 {
		t.Errorf("got %d packages, want 1", n)
	}
}

func TestTheZeroPackageIsEmpty(t *testing.T) {
	var p portfolio.Package
	if len(p.Records()) != 0 || len(p.Header()) != 0 || p.Trailer() != nil || len(p.Issues()) != 0 {
		t.Error("the zero Package is not empty")
	}
}

func TestTheSlicesOfAPackageAreCopies(t *testing.T) {
	p := packages(t, file(header("8001", '1'), data("0100", "8001", "050", "A1"), trailer()))[0]
	p.Records()[0] = nil
	p.Header()[0] = nil
	if p.Records()[0] == nil || p.Header()[0] == nil {
		t.Error("changing a returned slice changed the package")
	}
}

func TestStoppingAtThePackageBeforeAReadErrorDoesNotYieldTheError(t *testing.T) {
	recs := read(t, file(header("8001", '1')))
	seq := func(yield func(*gdv.Record, error) bool) {
		if yield(recs[0], nil) {
			yield(nil, errors.New("boom"))
		}
	}
	var got []error
	for p, err := range portfolio.Packages(seq) {
		got = append(got, err)
		if p != nil {
			break
		}
	}
	if len(got) != 1 || got[0] != nil {
		t.Errorf("got %v, want only the package", got)
	}
}

func TestIssueKindsHaveNames(t *testing.T) {
	for k, want := range map[portfolio.IssueKind]string{
		portfolio.MissingHeader:                 "MissingHeader",
		portfolio.MissingTrailer:                "MissingTrailer",
		portfolio.PolicyNumberEmpty:             "PolicyNumberEmpty",
		portfolio.ContractAmbiguous:             "ContractAmbiguous",
		portfolio.TransactionUnclosed:           "TransactionUnclosed",
		portfolio.TransactionTrailerWithoutHead: "TransactionTrailerWithoutHead",
		portfolio.InsurerMismatch:               "InsurerMismatch",
		portfolio.HeaderPartWithoutHeader:       "HeaderPartWithoutHeader",
		portfolio.IssueKind(99):                 "IssueKind(99)",
	} {
		if got := k.String(); got != want {
			t.Errorf("IssueKind(%d).String() = %q, want %q", int(k), got, want)
		}
	}
}

func TestForeignZeroValuesAsInputAreNoRecordsOfAnyKind(t *testing.T) {
	// gdv.Record{} has an empty record type; neither it nor a nil record may panic
	recs := read(t, file(header("8001", '1'), trailer()))
	seq := func(yield func(*gdv.Record, error) bool) {
		for _, r := range []*gdv.Record{{}, recs[0], {}, recs[1], {}} {
			if !yield(r, nil) {
				return
			}
		}
	}
	var got []*portfolio.Package
	for p, err := range portfolio.Packages(seq) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, p)
	}
	if len(got) != 3 || len(got[0].Records()) != 1 || len(got[1].Records()) != 3 || len(got[2].Records()) != 1 {
		t.Fatalf("got %d packages; want 3 holding 1, 3 and 1 records", len(got))
	}
	if kinds(got[0].Issues())[0] != portfolio.MissingHeader {
		t.Errorf("first package: issues %v, want MissingHeader first", got[0].Issues())
	}
}

func TestSerializingAPackageOrATransactionIsAnError(t *testing.T) {
	p := packages(t, wrap(tx("0052", "Zebra1"), tx("0200", "Zebra1"), tx("9952", "Zebra1")))[0]
	for name, subject := range map[string]any{
		"Package": *p, "*Package": p, "Transaction": p.Transactions()[0], "in a slice": p.Transactions(),
	} {
		for encoder, marshal := range map[string]func(any) ([]byte, error){"json": json.Marshal, "xml": xml.Marshal} {
			out, err := marshal(subject)
			if err == nil {
				t.Errorf("%s with %s gave %s, want an error", name, encoder, out)
			} else if strings.Contains(err.Error(), "Zebra") {
				t.Errorf("%s with %s: the error reveals a policy number: %v", name, encoder, err)
			}
		}
	}
}

func TestSlogNeverRevealsAPackageOrATransaction(t *testing.T) {
	p := packages(t, wrap(tx("0052", "Zebra1"), tx("0200", "Zebra1"), tx("9952", "Zebra1")))[0]
	for name, h := range map[string]func(*bytes.Buffer) slog.Handler{
		"text": func(b *bytes.Buffer) slog.Handler { return slog.NewTextHandler(b, nil) },
		"json": func(b *bytes.Buffer) slog.Handler { return slog.NewJSONHandler(b, nil) },
	} {
		var buf bytes.Buffer
		slog.New(h(&buf)).Info("read", "package", p, "transaction", p.Transactions()[0])
		out := buf.String()
		if strings.Contains(out, "Zebra") || !strings.Contains(out, "portfolio.Package{redacted}") || !strings.Contains(out, "portfolio.Transaction{redacted}") {
			t.Errorf("%s handler: %q", name, out)
		}
	}
}

// utf8 makes a record of 257 bytes from a record of 256: the two bytes of "ä"
// replace one blank at byte 10, so the part number is the last byte, at 257.
func utf8(r rec) string {
	s := r.String()
	return s[:9] + "ä" + s[10:]
}

func utf8File(lines ...string) string { return strings.Join(lines, "\n") + "\n" }

func TestUTF8RecordsOf257BytesAreRecognisedAsFrames(t *testing.T) {
	// real deliveries are UTF-8: the umlaut makes the record longer than 256 bytes
	for name, content := range map[string]string{
		"one package": utf8File(utf8(header("8001", '1')), utf8(header("8001", '2')), utf8(data("0100", "8001", "050", "A1")), utf8(trailer())),
		"two packages": utf8File(
			utf8(header("8001", '1')), utf8(data("0100", "8001", "050", "A1")), utf8(trailer()),
			utf8(header("8002", '1')), utf8(data("0100", "8002", "050", "B1")), utf8(trailer()),
		),
	} {
		t.Run(name, func(t *testing.T) {
			ps := packages(t, content)
			want := map[string]int{"one package": 1, "two packages": 2}[name]
			if len(ps) != want {
				t.Fatalf("got %d packages, want %d", len(ps), want)
			}
			for i, p := range ps {
				if len(p.Header()) == 0 || p.Trailer() == nil || len(p.Issues()) != 0 {
					t.Errorf("package %d: header %d records, trailer %v, issues %v; want a header, a trailer, no issue", i, len(p.Header()), p.Trailer(), p.Issues())
				}
			}
			if name == "one package" && len(ps[0].Header()) != 2 {
				t.Errorf("header has %d records, want 2: the part 2 of 257 bytes joins it", len(ps[0].Header()))
			}
		})
	}
}

func TestUTF8ContractRecordsTakeTheirPartNumberFromTheLastByte(t *testing.T) {
	p := packages(t, utf8File(
		utf8(header("8001", '1')), utf8(data("0200", "8001", "030", "A1")), utf8(data("0200", "8001", "040", "A1")), utf8(trailer()),
	))[0]
	if n := len(p.Contracts()); n != 2 {
		t.Errorf("got %d contracts, want 2: both 0200 are part 1", n)
	}
}

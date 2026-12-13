// SPDX-License-Identifier: MIT

package portfolio_test

import (
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/portfolio"
)

// The records of these tests are put together byte by byte from the positions of
// the description (record type 1-4, insurer 5-9, line of business 11-13, policy
// number 14-30, sequence number 31-32, part number 256), never produced by the
// code under test.

const recordLen = 256

// rec is one record of 256 bytes with the given part number at byte 256.
type rec struct {
	typ, insurer, line, policy, seq string
	number                          byte
	filler                          string // starts at byte 43
}

func (r rec) String() string {
	b := []byte(strings.Repeat(" ", recordLen))
	copy(b[0:], r.typ)
	copy(b[4:], r.insurer)
	copy(b[10:], r.line)
	copy(b[13:], r.policy)
	copy(b[30:], r.seq)
	copy(b[42:], r.filler)
	if r.number != 0 {
		b[recordLen-1] = r.number
	}
	return string(b)
}

// header and trailer: the frame has no policy number; the trailer has no insurer.
func header(insurer string, number byte) rec {
	return rec{typ: "0001", insurer: insurer, number: number}
}
func trailer() rec { return rec{typ: "9999"} }

// data is a portfolio record of a contract.
func data(typ, insurer, line, policy string) rec {
	return rec{typ: typ, insurer: insurer, line: line, policy: policy, seq: "01", number: '1'}
}

// file joins records with LF into the bytes of a file.
func file(rs ...rec) string {
	lines := make([]string, len(rs))
	for i, r := range rs {
		lines[i] = r.String()
	}
	return strings.Join(lines, "\n") + "\n"
}

// read reads the records of a file without a catalog.
func read(t *testing.T, content string) []*gdv.Record {
	t.Helper()
	var out []*gdv.Record
	for r, err := range gdv.NewReader(strings.NewReader(content), gdv.WithCatalog(new(catalog.Catalog))).Records() {
		if err != nil {
			t.Fatalf("reading the test file: %v", err)
		}
		out = append(out, r)
	}
	return out
}

// knownTypes is a catalog that knows the record types of these tests and nothing else:
// an issue names the type of a record only if the catalog has layouts for it.
func knownTypes(t *testing.T) *catalog.Catalog {
	t.Helper()
	var layouts []catalog.LayoutData
	for _, typ := range []string{"0001", "0052", "0100", "0200", "9952", "9999"} {
		layouts = append(layouts, catalog.LayoutData{RecordType: typ, Part: "1", PartPos: catalog.NoPartNumber})
	}
	c, err := catalog.New(catalog.Data{Layouts: layouts})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// packages splits the records of a file read without a catalog and fails the test on an error.
func packages(t *testing.T, content string) []*portfolio.Package {
	t.Helper()
	return packagesWith(t, nil, content)
}

// packagesWith is packages for a file read with the catalog.
func packagesWith(t *testing.T, c *catalog.Catalog, content string) []*portfolio.Package {
	t.Helper()
	var out []*portfolio.Package
	for p, err := range portfolio.Packages(gdv.NewReader(strings.NewReader(content), gdv.WithCatalog(orZero(c))).Records()) {
		if err != nil {
			t.Fatalf("Packages: %v", err)
		}
		out = append(out, p)
	}
	return out
}

// types lists the record types of records.
func types(rs []*gdv.Record) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.RecordType()
	}
	return out
}

// kinds lists the kinds of the issues, in order.
func kinds(is []portfolio.Issue) []portfolio.IssueKind {
	out := make([]portfolio.IssueKind, len(is))
	for i, is := range is {
		out[i] = is.Kind
	}
	return out
}

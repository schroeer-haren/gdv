// SPDX-License-Identifier: MIT

package portfolio_test

import (
	"errors"
	"iter"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/portfolio"
)

// randomFile writes a file of up to 60 records drawn from everything the
// grouping has a rule for and some it has none for: all frames in any order,
// part numbers, empty and foreign policy numbers, other insurers, unknown and
// garbled types, MIME and records shorter than 256 bytes.
func randomFile(rnd *rand.Rand) string {
	pick := func(xs ...string) string { return xs[rnd.IntN(len(xs))] }
	var lines []string
	for range rnd.IntN(61) {
		r := rec{
			typ:     pick("0001", "0001", "9999", "3001", "3999", "0052", "9952", "0100", "0200", "0200", "0210", "0220", "0221", "0800", "0777", "9950", "9951", "3100", "XY12"),
			insurer: pick("8001", "8001", "8002", ""),
			line:    pick("030", "050", "051", "053", ""),
			policy:  pick("A1", "A1", "A2", "A3", ""),
			seq:     pick("01", "01", "02"),
			number:  pick("1", "2", "3", " ")[0],
		}
		if line := r.String(); rnd.IntN(12) == 0 {
			lines = append(lines, line[:rnd.IntN(recordLen)]) // too short
		} else {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

// positions maps every record to its place in the input.
func positions(rs []*gdv.Record) map[*gdv.Record]int {
	m := make(map[*gdv.Record]int, len(rs))
	for i, r := range rs {
		m[r] = i
	}
	return m
}

// increasing reports whether the records are in file order, without repeats.
func increasing(pos map[*gdv.Record]int, rs []*gdv.Record) bool {
	return slices.IsSortedFunc(rs, func(a, b *gdv.Record) int { return pos[a] - pos[b] }) &&
		len(slices.Compact(slices.Clone(rs))) == len(rs)
}

// contiguous reports whether the records are a run of neighbors of all.
func contiguous(pos map[*gdv.Record]int, rs []*gdv.Record) bool {
	for i := 1; i < len(rs); i++ {
		if pos[rs[i]] != pos[rs[i-1]]+1 {
			return false
		}
	}
	return true
}

func TestForAnySequenceThePackagesHoldExactlyTheInputInOrder(t *testing.T) {
	for seed := range uint64(500) {
		rnd := rand.New(rand.NewPCG(seed, 7))
		in := read(t, randomFile(rnd))
		var out []*gdv.Record
		var all []*portfolio.Package
		for p, err := range portfolio.Packages(seqOf(in)) {
			if err != nil {
				t.Fatalf("seed %d: %v", seed, err)
			}
			out = append(out, p.Records()...)
			all = append(all, p)
		}
		if !slices.Equal(out, in) {
			t.Fatalf("seed %d: the records of %d packages are %d, the input has %d, or they differ in order", seed, len(all), len(out), len(in))
		}
		checkStructure(t, seed, in, all)
	}
}

// checkStructure checks what every package promises about its parts.
func checkStructure(t *testing.T, seed uint64, in []*gdv.Record, ps []*portfolio.Package) {
	t.Helper()
	pos := positions(in)
	for i, p := range ps {
		rs := p.Records()
		fail := func(msg string) { t.Errorf("seed %d, package %d: %s", seed, i, msg) }
		if len(rs) == 0 {
			fail("empty package")
			continue
		}
		if h := p.Header(); !slices.Equal(h, rs[:len(h)]) {
			fail("the header is not the start of the records")
		}
		if tr := p.Trailer(); (tr == nil) != slices.ContainsFunc(p.Issues(), func(is portfolio.Issue) bool { return is.Kind == portfolio.MissingTrailer }) {
			fail("a trailer is missing exactly when MissingTrailer is reported")
		} else if tr != nil && tr != rs[len(rs)-1] {
			fail("the trailer is not the last record")
		}
		if (len(p.Header()) == 0) != slices.ContainsFunc(p.Issues(), func(is portfolio.Issue) bool { return is.Kind == portfolio.MissingHeader }) {
			fail("a header is missing exactly when MissingHeader is reported")
		}
		lines := map[int]bool{}
		for _, r := range rs {
			lines[r.Line()] = true
		}
		for _, is := range p.Issues() {
			if !lines[is.Line] {
				fail("an issue names a line outside the package")
			}
		}
		checkGrouping(fail, pos, p)
	}
}

// checkGrouping checks transactions and contracts: each record is in at most one
// contract, in file order, under its own key; transactions are runs of the package.
func checkGrouping(fail func(string), pos map[*gdv.Record]int, p *portfolio.Package) {
	member := map[*gdv.Record]bool{}
	for _, r := range p.Records() {
		member[r] = true
	}
	inContract := map[*gdv.Record]bool{}
	checkContracts := func(cs []portfolio.Contract) {
		for _, c := range cs {
			if !increasing(pos, c.Records()) {
				fail("the records of a contract are not in file order")
			}
			for _, r := range c.Records() {
				raw := r.Raw()
				raw = append(raw, []byte(strings.Repeat(" ", recordLen))...)
				got := portfolio.Key{
					PolicyNumber:   strings.TrimSpace(string(raw[13:30])),
					SequenceNumber: strings.TrimSpace(string(raw[30:32])),
				}
				switch {
				case !member[r]:
					fail("a contract holds a record of another package")
				case inContract[r]:
					fail("a record is in two contracts")
				case got != c.Key():
					fail("a record is in a contract of another key")
				case got.PolicyNumber == "":
					fail("a record without policy number is in a contract")
				}
				inContract[r] = true
			}
		}
	}
	checkContracts(p.Contracts())
	end := -1
	for _, x := range p.Transactions() {
		rs := x.Records()
		if !contiguous(pos, rs) || pos[rs[0]] <= end {
			fail("a transaction is no run of the package or overlaps the one before")
		}
		end = pos[rs[len(rs)-1]]
		if rs[0] != x.Head() || (x.Tail() != nil) != (rs[len(rs)-1] == x.Tail()) {
			fail("head or tail of a transaction is not its first or last record")
		}
		checkContracts(x.Contracts())
	}
}

func TestAnErrorInTheMiddleLeavesTheRecordsReadSoFarInTheLastPackage(t *testing.T) {
	boom := errors.New("boom")
	for seed := range uint64(200) {
		rnd := rand.New(rand.NewPCG(seed, 9))
		in := read(t, randomFile(rnd))
		cut := 0
		if len(in) > 0 {
			cut = rnd.IntN(len(in) + 1)
		}
		seq := func(yield func(*gdv.Record, error) bool) {
			for _, r := range in[:cut] {
				if !yield(r, nil) {
					return
				}
			}
			yield(nil, boom)
		}
		var out []*gdv.Record
		var failed error
		for p, err := range portfolio.Packages(seq) {
			if err != nil {
				failed = err
				continue
			}
			out = append(out, p.Records()...)
		}
		if !errors.Is(failed, boom) || !slices.Equal(out, in[:cut]) {
			t.Fatalf("seed %d: error %v, %d records out, want the error and the first %d", seed, failed, len(out), cut)
		}
	}
}

// seqOf is a sequence of records without errors.
func seqOf(rs []*gdv.Record) iter.Seq2[*gdv.Record, error] {
	return func(yield func(*gdv.Record, error) bool) {
		for _, r := range rs {
			if !yield(r, nil) {
				return
			}
		}
	}
}

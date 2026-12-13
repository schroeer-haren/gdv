// SPDX-License-Identifier: MIT

package portfolio

import (
	"cmp"
	"slices"

	"github.com/schroeer-haren/gdv"
)

// Key identifies the contracts of one policy number: policy number and sequence
// number. The insurer is no part of it, because real files change the insurer
// number inside a bundle (InsurerMismatch reports it).
//
// The GDV FAQ says: "Für eindeutige Zuordnung eines Vertrages ist immer die
// Kombination aus VSNR und Sparte auf der 200er Ebene bereitzustellen". So one
// Key can have several contracts, told apart by the line of business of their 0200
// (LineOfBusiness). Records of other types carry the line of their own part: motor
// has 050, 051 and 053 under one 0200 of line 050.
//
// Pitfall: the policy number is text, without surrounding blanks, with leading
// zeros; never convert it to a number. Its form differs between insurers. The
// line "000" is the line of the 0200 of a bundle (FAQ), so a bundle is a contract of
// its own; records of line "000" under a key with other contracts and no bundle
// 0200 fit no contract (ContractAmbiguous).
//
// The policy number is personal data: printing, logging or serializing a Key
// shows "redacted" (the fields stay readable). Pitfall: fmt calls no method on an
// unexported field, so a Key inside an unexported field of your own struct is
// still printed in full; keep it out of such fields or print its fields.
type Key struct {
	PolicyNumber, SequenceNumber string
}

// Contract is the records of one contract, in file order: the 0200 and what
// belongs to it (persons, objects, coverages, claims, documents and the records
// that are unknown or meant for extensions, 0800 to 0899, alike).
//
// A record joins the contract of its key whose 0200 part 1 has the record's line of
// business. If none has it, it joins the latest 0200 before it, and with several
// contracts under the key that is reported (ContractAmbiguous). Records of a type
// before 0200 (0100, 0102 ...) and records before the first 0200 of their key wait
// for the next 0200 of their line, so files sorted by record type work; one that
// no 0200 takes joins the next 0200 of its key (the latest if none follows), and
// that is reported if the key has several contracts.
//
// The content sits behind a pointer, so printing a Contract (fmt reads unexported
// fields) shows no policy number. The zero Contract is empty.
type Contract struct {
	d *contractData
}

type contractData struct {
	key     Key
	records []placed
	// lines lists the lines of business of the records in order of first
	// appearance; seen is the same as a set.
	lines []string
	seen  map[string]struct{}
	// line is the line of business of the 0200 part 1, "" if there is none;
	// first is its place in the package.
	line  string
	first int
}

// placed is a record with its place in the package and its line of business.
type placed struct {
	r    *gdv.Record
	n    int
	line string
}

// Key returns the key of the contract.
func (c Contract) Key() Key {
	if c.d == nil {
		return Key{}
	}
	return c.d.key
}

// Records returns the records of the contract in file order.
func (c Contract) Records() []*gdv.Record {
	if c.d == nil {
		return nil
	}
	out := make([]*gdv.Record, len(c.d.records))
	for i, p := range c.d.records {
		out[i] = p.r
	}
	return out
}

// LinesOfBusiness returns the lines of business of the records, each once, in the
// order of first appearance. Records without one (the description has 0212 and
// 0222 without) add none.
func (c Contract) LinesOfBusiness() []string {
	if c.d == nil {
		return nil
	}
	return slices.Clone(c.d.lines)
}

// LineOfBusiness returns the line of business of the contract's 0200 part 1, or
// "" if the contract has none (its records came without a 0200, or the 0200 has no
// line).
func (c Contract) LineOfBusiness() string {
	if c.d == nil {
		return ""
	}
	return c.d.line
}

// policy holds the contracts of one key while a package is read.
type policy struct {
	key    Key
	byLine map[string]*contractData // the contracts by the line of their 0200
	list   []*contractData          // the contracts in the order of their 0200
	last   *contractData            // the contract of the latest 0200
	// waiting are the records that come before their 0200: a record of a type
	// before 0200 (0100, 0102 ...) whose line no contract has yet, or any record
	// before the first 0200. They wait for the next 0200 of their line, kept by
	// line so that a 0200 finds its own at once.
	waiting map[string][]placed
}

// group collects contracts by key. A record that waits for its 0200 is put into a
// contract when the 0200 comes, or in finish.
type group struct {
	byKey    map[Key]*policy
	policies []*policy
	list     []*contractData
	n        int // the number of records added
}

// add puts the record into its contract and reports whether the choice was
// ambiguous: the key has several contracts and none has the line of the record.
// A record that waits is no choice yet; finish reports it if it is ambiguous.
func (g *group) add(r *gdv.Record, s start) (ambiguous bool) {
	k := Key{PolicyNumber: s.policy, SequenceNumber: s.sequence}
	if g.byKey == nil {
		g.byKey = map[Key]*policy{}
	}
	p := g.byKey[k]
	if p == nil {
		p = &policy{key: k, byLine: map[string]*contractData{}}
		g.byKey[k] = p
		g.policies = append(g.policies, p)
	}
	rec := placed{r: r, n: g.n, line: s.line}
	g.n++
	if s.recordType == typeContract && s.part == '1' && s.line != "" {
		p.open(g, rec)
		return false
	}
	if c := p.byLine[s.line]; c != nil {
		c.put(rec)
		return false
	}
	if s.recordType < typeContract || len(p.list) == 0 {
		if p.waiting == nil {
			p.waiting = map[string][]placed{}
		}
		p.waiting[s.line] = append(p.waiting[s.line], rec)
		return false
	}
	p.last.put(rec)
	return len(p.list) > 1
}

// open adds a 0200 part 1: to the contract of its line, or to a new one that takes
// the waiting records of that line.
func (p *policy) open(g *group, rec placed) {
	c := p.byLine[rec.line]
	if c == nil {
		c = &contractData{key: p.key, line: rec.line, first: rec.n}
		g.list = append(g.list, c)
		p.list = append(p.list, c)
		p.byLine[rec.line] = c
		for _, w := range p.waiting[rec.line] {
			c.put(w)
		}
		delete(p.waiting, rec.line)
	}
	c.put(rec)
	p.last = c
}

func (c *contractData) put(rec placed) {
	c.records = append(c.records, rec)
	c.note(rec.line)
}

// note remembers a line of business.
func (c *contractData) note(line string) {
	if line == "" {
		return
	}
	tick(1)
	if _, ok := c.seen[line]; ok {
		return
	}
	if c.seen == nil {
		c.seen = map[string]struct{}{}
	}
	c.seen[line] = struct{}{}
	c.lines = append(c.lines, line)
}

// finish puts the records that still wait into the contract of the next 0200 of
// their key (the latest one if none follows), or into a contract without 0200 if
// the key has none. It returns the records for which that was a choice between
// several contracts, and the contracts in the order of their first record.
func (g *group) finish() (contracts []Contract, ambiguous []*gdv.Record) {
	for _, p := range g.policies {
		if len(p.waiting) == 0 {
			continue
		}
		var rest []placed // what no 0200 took, in file order
		for _, ws := range p.waiting {
			rest = append(rest, ws...)
		}
		slices.SortFunc(rest, func(a, b placed) int { return a.n - b.n })
		if len(p.list) == 0 {
			c := &contractData{key: p.key}
			g.list = append(g.list, c)
			p.list = append(p.list, c)
		}
		for _, w := range rest {
			// the contracts are in the order of their 0200; the first one after the record, else the latest
			i, _ := slices.BinarySearchFunc(p.list, w.n, func(c *contractData, n int) int {
				tick(1) // a comparison of the search
				return cmp.Compare(c.first, n)
			})
			p.list[min(i, len(p.list)-1)].put(w)
			if len(p.list) > 1 {
				ambiguous = append(ambiguous, w.r)
			}
		}
		for _, c := range p.list {
			c.sortRecords()
		}
	}
	slices.SortStableFunc(g.list, func(a, b *contractData) int { return a.records[0].n - b.records[0].n })
	contracts = make([]Contract, len(g.list))
	for i, d := range g.list {
		contracts[i] = Contract{d: d}
	}
	return contracts, ambiguous
}

// sortRecords puts the records back in file order and the lines in the order of
// their first appearance in it, after records were added late.
func (c *contractData) sortRecords() {
	slices.SortStableFunc(c.records, func(a, b placed) int { return a.n - b.n })
	c.lines, c.seen = nil, nil
	for _, rec := range c.records {
		c.note(rec.line)
	}
}

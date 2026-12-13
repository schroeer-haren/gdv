// SPDX-License-Identifier: MIT

package portfolio

import (
	"iter"
	"slices"
	"strconv"

	"github.com/schroeer-haren/gdv/internal/boundary"

	"github.com/schroeer-haren/gdv"
)

// Package is the stretch of a file from a header to its trailer. A file may hold
// several, and each is read into memory whole.
//
// The zero Package is empty. A Package holds contract keys, which are personal
// data, so printing it shows a placeholder.
type Package struct {
	records      []*gdv.Record
	header       []*gdv.Record
	trailer      *gdv.Record
	issues       []Issue
	contracts    []Contract
	transactions []Transaction
	kind         Kind
}

// Kind says what a package holds.
type Kind uint8

const (
	// Portfolio is a package of contract data, framed by 0001 and 9999. It is the
	// zero value.
	Portfolio Kind = iota
	// Statement is a commission statement, framed by 3001 and 3999. Its records
	// are not grouped into contracts, and the insurer is not checked. The catalog
	// has their layouts (release 2005, unverified against real files: no file of
	// them was ever seen).
	Statement
)

// String returns the name of the kind.
func (k Kind) String() string {
	switch k {
	case Portfolio:
		return "Portfolio"
	case Statement:
		return "Statement"
	}
	return "Kind(" + strconv.Itoa(int(k)) + ")"
}

// Kind returns what the package holds: decided by the header, else by the
// trailer, else by the first record.
func (p *Package) Kind() Kind { return p.kind }

// Records returns all records of the package in file order, header and trailer
// included.
func (p *Package) Records() []*gdv.Record { return slices.Clone(p.records) }

// Header returns the records of the header: 0001 with the part numbers 1 to 3.
// It is empty if the package has none (MissingHeader).
func (p *Package) Header() []*gdv.Record { return slices.Clone(p.header) }

// Trailer returns the trailer (9999), or nil if the package has none
// (MissingTrailer).
func (p *Package) Trailer() *gdv.Record { return p.trailer }

// Transactions returns the transactions (0052 to 9952) in file order.
func (p *Package) Transactions() []Transaction { return slices.Clone(p.transactions) }

// Contracts returns the contracts of the package in the order of their first
// record. Records of a transaction are not among them: they are in the contracts
// of the Transaction.
func (p *Package) Contracts() []Contract { return slices.Clone(p.contracts) }

// Issues returns what is remarkable about the package, in the order found.
func (p *Package) Issues() []Issue { return slices.Clone(p.issues) }

// Packages splits the records of a file into packages, in file order.
//
// Where a package starts and ends is the rule the Reader follows too: a header (0001) with part number 2 or 3 directly behind
// header records belongs to them; part 1 or a blank part number begins a package;
// a header part anywhere else begins one too, with HeaderPartWithoutHeader. A
// package that has no trailer yet is then ended with MissingTrailer. A trailer
// (9999) ends its package; a 0001 of any other part number is a record inside it.
// Records outside a header and trailer form a package with MissingHeader. After
// an error of seq the package so far is yielded, then the error, and the sequence
// ends. A nil record is skipped.
//
// Pitfall: a package is read into memory whole. A file may consist of only one,
// at least 256 bytes per record; whoever cannot afford that uses the Reader
// alone.
func Packages(seq iter.Seq2[*gdv.Record, error]) iter.Seq2[*Package, error] {
	return func(yield func(*Package, error) bool) {
		var b builder
		for r, err := range seq {
			if err != nil {
				if p := b.finish(); p != nil && !yield(p, nil) {
					return
				}
				yield(nil, err)
				return
			}
			if r == nil {
				continue
			}
			if p := b.add(r); p != nil && !yield(p, nil) {
				return
			}
		}
		if p := b.finish(); p != nil {
			yield(p, nil)
		}
	}
}

// builder collects the records of the package that is open.
type builder struct {
	cur *Package
	// prev is the boundary of the last record.
	prev boundary.Kind
	// contracts holds the contracts outside transactions; tx the open transaction.
	contracts group
	tx        *openTransaction
	// insurer is the insurer of the first record that has one; mismatched are the
	// other insurers already reported.
	insurer    string
	mismatched map[string]bool
}

// openTransaction is a transaction that has not seen its trailer yet.
type openTransaction struct {
	data     transactionData
	contract group
}

// add takes the next record and returns the package it completed, if any.
func (b *builder) add(r *gdv.Record) *Package {
	// where a package starts and ends is the rule of the gdv package, the same the
	// reader follows
	s := startOf(r, b.prev)
	b.prev = s.boundary
	if s.boundary == boundary.HeaderPart {
		b.addHeader(r, s)
		return nil
	}
	if s.boundary == boundary.Start {
		done := b.finish()
		b.cur = &Package{}
		b.addHeader(r, s)
		if s.misplaced {
			b.issue(HeaderPartWithoutHeader, r)
		}
		return done
	}
	b.open(r)
	b.cur.records = append(b.cur.records, r)
	b.checkInsurer(r, s)
	if s.boundary == boundary.End {
		b.cur.trailer = r
		b.closeTransaction()
		return b.close()
	}
	b.place(r, s)
	return nil
}

// addHeader adds a header record to the open package.
func (b *builder) addHeader(r *gdv.Record, s start) {
	b.cur.records = append(b.cur.records, r)
	b.cur.header = append(b.cur.header, r)
	b.checkInsurer(r, s)
}

// open begins a package without header if none is open.
func (b *builder) open(r *gdv.Record) {
	if b.cur != nil {
		return
	}
	b.cur = &Package{}
	b.issue(MissingHeader, r)
}

// checkInsurer reports a record whose insurer differs from the first one of the
// package, once per insurer. A blank insurer is unknown, not different.
func (b *builder) checkInsurer(r *gdv.Record, s start) {
	switch {
	case s.insurer == "":
	case b.insurer == "":
		b.insurer = s.insurer
	case s.insurer != b.insurer && !b.mismatched[s.insurer]:
		if b.mismatched == nil {
			b.mismatched = map[string]bool{}
		}
		b.mismatched[s.insurer] = true
		b.issue(InsurerMismatch, r)
	}
}

// place puts a record that is no frame of the package where it belongs.
func (b *builder) place(r *gdv.Record, s start) {
	switch {
	case s.recordType == typeTransactionHead && s.part == '2' && b.tx != nil:
		// the second part belongs to the transaction of the first: it opens none (ds0052)
	case s.recordType == typeTransactionHead:
		b.closeTransaction()
		b.tx = &openTransaction{data: transactionData{head: r, records: []*gdv.Record{r}}}
		return
	case s.recordType == typeTransactionTrailer:
		if b.tx == nil {
			b.issue(TransactionTrailerWithoutHead, r)
			return
		}
		b.tx.data.records = append(b.tx.data.records, r)
		b.tx.data.tail = r
		b.closeTransaction()
		return
	}
	g := &b.contracts
	if b.tx != nil {
		b.tx.data.records = append(b.tx.data.records, r)
		g = &b.tx.contract
	}
	if !s.hasKey {
		return
	}
	if s.policy == "" {
		b.issue(PolicyNumberEmpty, r)
		return
	}
	if g.add(r, s) {
		b.issue(ContractAmbiguous, r)
	}
}

// closeTransaction ends the open transaction, if there is one. A transaction
// without its trailer is unclosed.
func (b *builder) closeTransaction() {
	if b.tx == nil {
		return
	}
	if b.tx.data.tail == nil {
		b.issue(TransactionUnclosed, b.tx.data.records[len(b.tx.data.records)-1])
	}
	var ambiguous []*gdv.Record
	b.tx.data.contracts, ambiguous = b.tx.contract.finish()
	b.issues(ContractAmbiguous, ambiguous)
	b.cur.transactions = append(b.cur.transactions, Transaction{d: &b.tx.data})
	b.tx = nil
}

// finish ends the open package for lack of a trailer and returns it.
func (b *builder) finish() *Package {
	if b.cur == nil {
		return nil
	}
	b.closeTransaction()
	b.issue(MissingTrailer, b.cur.records[len(b.cur.records)-1])
	return b.close()
}

// close returns the open package and forgets it.
func (b *builder) close() *Package {
	p := b.cur
	var ambiguous []*gdv.Record
	p.contracts, ambiguous = b.contracts.finish()
	b.issues(ContractAmbiguous, ambiguous)
	p.kind = kindOf(p)
	b.cur, b.contracts, b.insurer, b.mismatched = nil, group{}, "", nil
	return p
}

// issue adds an issue about record r to the open package.
func (b *builder) issue(k IssueKind, r *gdv.Record) {
	recordType := r.RecordType()
	// Foreign bytes (EBCDIC, text), a type cut off, content of a cut line, or four digits at the start of a
	// content line (a policy number can start a line) are not for a report: only a type the catalog has layouts
	// for is named, as in package check.
	if !r.HasRecordType() || !r.Choice().KnownType {
		recordType = ""
	}
	b.cur.issues = append(b.cur.issues, Issue{Kind: k, Line: r.Line(), RecordType: recordType})
}

// kindOf decides what a package holds.
func kindOf(p *Package) Kind {
	var first *gdv.Record
	switch {
	case len(p.header) > 0:
		first = p.header[0]
	case p.trailer != nil:
		first = p.trailer
	default:
		first = p.records[0]
	}
	if startOf(first, boundary.Inside).isStatement() {
		return Statement
	}
	return Portfolio
}

// issues adds an issue of the kind about each of the records.
func (b *builder) issues(k IssueKind, rs []*gdv.Record) {
	for _, r := range rs {
		b.issue(k, r)
	}
}

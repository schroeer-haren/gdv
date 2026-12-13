// SPDX-License-Identifier: MIT

package portfolio

import (
	"slices"

	"github.com/schroeer-haren/gdv"
)

// Transaction is an application or another business transaction: the records from
// a 0052 to the 9952 that closes it. Its records are split by key like the
// package's, but only among themselves: a transaction counts, not the key.
//
// Pitfall: inside a transaction records may carry the policy number of another
// transaction (the sample file of the GDV does so with the persons of its second
// application). They stay in the transaction, under their own key, and are not
// merged into a contract outside it.
//
// The content sits behind a pointer, so the zero Transaction is empty and printing
// one shows a placeholder.
type Transaction struct {
	d *transactionData
}

type transactionData struct {
	head, tail *gdv.Record
	records    []*gdv.Record
	contracts  []Contract
}

// Head returns the 0052 that opens the transaction. A 0052 of part 2 inside an open transaction belongs
// to it and opens no new one (ds0052: the category and kind stand in part 1 only).
func (x Transaction) Head() *gdv.Record {
	if x.d == nil {
		return nil
	}
	return x.d.head
}

// Tail returns the 9952 that closes the transaction, or nil if it is missing
// (TransactionUnclosed).
func (x Transaction) Tail() *gdv.Record {
	if x.d == nil {
		return nil
	}
	return x.d.tail
}

// Records returns all records of the transaction in file order, head and tail
// included.
func (x Transaction) Records() []*gdv.Record {
	if x.d == nil {
		return nil
	}
	return slices.Clone(x.d.records)
}

// Contracts returns the contracts of the transaction in the order of their first
// record. Head and tail are none of them.
func (x Transaction) Contracts() []Contract {
	if x.d == nil {
		return nil
	}
	return slices.Clone(x.d.contracts)
}

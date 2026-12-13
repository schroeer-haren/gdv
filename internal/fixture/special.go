// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"
	"errors"
	"slices"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// Record types of the files that are no contracts of a line.
const (
	posMimeSequence, lenMimeSequence = 248, 8
	typeTransactionStart             = "0052"
	typeTransactionEnd               = "9952"
	typeMimeText                     = "9950"
	typeMimeMessage                  = "9951"
)

// commonTypes are the record types without a line of business that no other file holds: the
// extra person and contract records, the participation and the clause records, the commission
// and the generic documents.
var commonTypes = []string{"0102", "0202", "0300", "0342", "0350", "0352", "0362", "0372", "0382", "0390", "0392", "0600"}

func ofTypes(layouts []*catalog.Layout, types ...string) []*catalog.Layout {
	return pick(layouts, func(l *catalog.Layout) bool { return slices.Contains(types, l.RecordType()) })
}

func firstOf(layouts []*catalog.Layout) []*catalog.Layout { return layouts[:min(1, len(layouts))] }

// applicationFile writes two transactions (0052 to 9952) in one package. The second holds a record
// with the policy number of another transaction, as the sample file of the GDV does. The head of
// the first has both parts of 0052 (the second belongs to the transaction of the first, ds0052).
func (g *Gen) applicationFile(rel release) (*fileBuilder, []byte, error) {
	fb := g.newFile("application", defaultShare, gdv.CRLF)
	insurer := InsurerNumber(fb.s)
	fb.beginPortfolio(rel, insurer)
	heads, ends := ofType(rel.layouts, typeTransactionStart), ofType(rel.layouts, typeTransactionEnd)
	persons, contracts := firstOf(ofType(rel.layouts, typePerson)), firstOf(ofType(rel.layouts, typeContract))
	own := firstPerPart(ofLine(rel.layouts, lineA))
	policy := func() string { return PolicyNumber(fb.s, lenPolicy) }
	foreign := policy()
	for _, tx := range []struct {
		policy, person string // the policy number of the person record, if another
		head           []*catalog.Layout
		body           []*catalog.Layout
	}{
		{policy(), "", heads, slices.Concat(persons, contracts, own)},
		{policy(), foreign, firstOf(heads), slices.Concat(persons, contracts)},
	} {
		c := Common{Insurer: insurer, Line: lineA, Policy: tx.policy, Sequence: 1}
		fb.contract(c, tx.head)
		for _, l := range tx.body {
			rc := c
			if tx.person != "" && l.RecordType() == typePerson {
				rc.Policy = tx.person
			}
			fb.record(l, rc)
		}
		fb.contract(c, ends)
	}
	data, err := fb.end()
	return fb, data, err
}

// statementFile writes a broker statement: 3001, one record of every other layout of the
// statements, 3999. Amounts are negative now and then, with the sign field.
func (g *Gen) statementFile() (*fileBuilder, []byte, error) {
	fb := g.newFile("statement", 80, gdv.CRLF)
	fb.fill.Negative = true
	insurer := InsurerNumber(fb.s)
	fb.beginStatement(insurer)
	fb.contract(Common{Insurer: insurer}, pick(g.statementLayouts(), func(l *catalog.Layout) bool {
		return l.RecordType() != typeStatementStart && l.RecordType() != typeStatementTrailer
	}))
	data, err := fb.end()
	return fb, data, err
}

// claimsFile writes the collection records (04xx) and the claims (05xx), which no public file
// covers, under one contract.
func (g *Gen) claimsFile(rel release) (*fileBuilder, []byte, error) {
	layouts := slices.Concat(firstOf(ofType(rel.layouts, typePerson)), firstOf(ofType(rel.layouts, typeContract)),
		pick(rel.layouts, func(l *catalog.Layout) bool { return l.RecordType()[:2] == "04" || l.RecordType()[:2] == "05" }))
	return g.portfolioFile("claims-collection", rel, []contractSpec{{lineA, layouts}})
}

// commonFile writes the records without a line of business that no other file holds.
func (g *Gen) commonFile(rel release) (*fileBuilder, []byte, error) {
	layouts := slices.Concat(firstOf(ofType(rel.layouts, typePerson)), firstOf(ofType(rel.layouts, typeContract)), ofTypes(rel.layouts, commonTypes...))
	return g.portfolioFile("common", rel, []contractSpec{{lineA, layouts}})
}

// mimeFile writes a text record (9950) and a message record (9951) whose text holds a line break:
// the line break of the mail is part of the 256 bytes, so a reader that splits at line ends sees
// two short lines. Our reading of the description (unproven, see the edge cases) is that they are
// one record.
func (g *Gen) mimeFile(rel release) (*fileBuilder, []byte, error) {
	fb := g.newFile("mime", defaultShare, gdv.CRLF)
	insurer := InsurerNumber(fb.s)
	fb.beginPortfolio(rel, insurer)
	c := Common{Insurer: insurer, Line: lineA, Policy: PolicyNumber(fb.s, lenPolicy), Sequence: 1}
	fb.contract(c, slices.Concat(firstOf(ofType(rel.layouts, typePerson)), firstOf(ofType(rel.layouts, typeContract))))
	texts, messages := ofType(rel.layouts, typeMimeText), ofType(rel.layouts, typeMimeMessage)
	if len(texts) == 0 || len(messages) == 0 {
		fb.fail(errors.New("fixture: the release has no layout of 9950 or 9951"))
	}
	fb.contract(c, texts)
	for _, l := range messages {
		fb.message(l, c)
	}
	data, err := fb.end()
	return fb, data, err
}

// message writes a record of 9951 with a line break inside its text, which the typed setters refuse
// and SetRaw writes as it is.
func (fb *fileBuilder) message(l *catalog.Layout, c Common) {
	if fb.err != nil {
		return
	}
	b, sets, err := fb.build(l, c)
	if fb.fail(err) {
		return
	}
	// the sequence number (bytes 248 to 255) is what the reader joins on: set it, never leave it to chance
	if seq, ok := l.FieldAt(posMimeSequence); ok && seq.Kind == catalog.Numeric && seq.Len == lenMimeSequence {
		if fb.fail(b.SetDecimal(seq, gdv.NewDecimal(1, 0))) {
			return
		}
	}
	f := longestText(l)
	raw := bytes.Repeat([]byte{' '}, f.Len)
	copy(raw, latin1(Text(fb.s, 40)+"\r\n"+Text(fb.s, 40)))
	if fb.fail(b.SetRaw(f, raw)) || fb.fail(fb.w.Write(b)) {
		return
	}
	fb.count++
	fb.Written = append(fb.Written, Written{l, sets[:0]}) // the text was overwritten as raw bytes
}

// latin1 returns the bytes of a text in ISO-8859-1, the default character set of the files; every
// word list stays below U+0100.
func latin1(s string) []byte {
	out := make([]byte, 0, len(s))
	for _, r := range s {
		out = append(out, byte(r))
	}
	return out
}

// longestText returns the longest alphanumeric field of a layout: the text of the message.
func longestText(l *catalog.Layout) catalog.Field {
	var best catalog.Field
	for f := range l.Fields() {
		if f.Kind == catalog.Alphanumeric && f.Len > best.Len {
			best = f
		}
	}
	return best
}

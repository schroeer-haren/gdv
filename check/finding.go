// SPDX-License-Identifier: MIT

package check

import "github.com/schroeer-haren/gdv/catalog"

// Finding is one deviation of a file from the description. It names where and
// what, never the content: it holds no byte of the file, so it needs no
// redaction. Everything in it is a number or a string of the catalog.
type Finding struct {
	// Rule is the kind of the finding.
	Rule Rule
	// Severity is how sure and how serious it is.
	Severity Severity
	// Line is the line of the record, 0 for a finding about a package that has no
	// record to point at.
	Line int
	// RecordType and Part are those of the layout the record was read with, or a
	// type the catalog has layouts for; both are empty otherwise: the first bytes
	// of an EBCDIC or text record, or four digits no layout names (they may be a
	// policy number), are foreign and stay out of a report.
	RecordType, Part string
	// Field is the field of a field finding; the zero Field for a finding about
	// the record or the package.
	Field catalog.Field
	// Guessed is set when the layout behind a field finding is not certain (a
	// guessed version, an assumed part number, the fallback layouts, a weak
	// discriminator that disagrees): such a finding is at most a warning.
	Guessed bool
}

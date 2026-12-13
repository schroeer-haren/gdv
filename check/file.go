// SPDX-License-Identifier: MIT

package check

import (
	"io"
	"iter"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/portfolio"
)

// File reads a GDV file and yields its findings, package by package, in the order
// Package gives them. The error is only an I/O error of r, given once, after the
// findings of the records read so far (the package that was open is reported as
// without trailer), and it ends the sequence. The records have the layouts of the built-in description; gdv.WithCatalog names another,
// and the zero catalog, new(catalog.Catalog), reads records without layouts: only the findings of the framing and of the packages remain. A nil catalog (gdv.WithCatalog(nil)) cannot check anything: the sequence ends at once with gdv.ErrInvalidOption as its error, not as a finding.
//
// A file without a record reports FileEmpty: a transfer that was cut at the start must not pass.
//
// Pitfall: the reader holds one package in memory, and a file may be a single
// package, so memory is that of the largest package; whoever cannot afford that
// reads with gdv.Reader and checks smaller parts.
func File(r io.Reader, opt ...gdv.Option) iter.Seq2[Finding, error] {
	return func(yield func(Finding, error) bool) {
		rd := gdv.NewReader(r, opt...)
		c, err := rd.Catalog()
		if err != nil {
			_ = yield(Finding{}, err)
			return
		}
		empty := true
		for p, err := range portfolio.Packages(rd.Records()) {
			if err != nil {
				_ = yield(Finding{}, err) // the sequence ends here either way
				return
			}
			empty = false
			findings := packageWith(p, c)
			for i := range findings {
				if !yield(findings[i], nil) {
					return
				}
			}
		}
		if empty {
			_ = yield(Finding{Rule: FileEmpty, Severity: severities[FileEmpty]}, nil)
		}
	}
}

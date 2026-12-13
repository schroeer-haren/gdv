// SPDX-License-Identifier: MIT

package main

import (
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
	"github.com/schroeer-haren/gdv/internal/gdvgen"
)

// linkPages tells the description where its pages are published, so that Build links every
// layout and the catalog to them. The folder of a release is named by the year it takes effect.
func linkPages(d *gdvdesc.Description) {
	switch {
	case d.Set == gdvdesc.Statement:
		d.PageBase = gdvdesc.StatementPages
	case len(d.Release) >= len("2006"):
		d.PageBase = gdvdesc.PortfolioPages(d.Release[:len("2006")])
	default:
		return
	}
	for i := range d.Sources {
		d.Sources[i].URL = d.PageBase + gdvdesc.IndexPage
	}
}

// goSource collects what the Go output needs of every description built: the provenance of the layouts and the
// appendices each release has a page for.
type goSource struct {
	provenance gdvdesc.Provenance
	appendices []gdvgen.AppendixOrigin
}

func (g *goSource) add(d gdvdesc.Description, p gdvdesc.Provenance) {
	g.provenance.Notes = append(g.provenance.Notes, p.Notes...)
	g.provenance.Origins = append(g.provenance.Origins, p.Origins...)
	year := d.Release
	if d.Set == gdvdesc.Statement || len(year) < len("2006") {
		year = "2005"
	}
	for _, t := range d.Appendix {
		g.appendices = append(g.appendices, gdvgen.AppendixOrigin{Number: t.Number, Year: year[:len("2006")], Statement: d.Set == gdvdesc.Statement})
	}
}

// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
)

// The description built into the library (catalog.Default) is what the pages of the GDV give when they are built the way
// ./dev.sh catalog-gen builds them: every layout, field, discriminator, value table, release, header slot and line of
// business. Only what is maintained by hand differs and is named here (MainLine of a subline). Without the cache the
// test is skipped visibly, and it fails with GDV_REQUIRE=1.
func TestRealDefaultCatalogIsWhatThePagesGive(t *testing.T) {
	var releases []gdvdesc.Release
	for _, year := range []string{"2023", "2018", "2015", "2013", "2009", "2007", "2005"} {
		dir := filepath.Dir(cached(t, "rel"+year+"/samenue.html"))
		_, data, prov, err := buildRelease(dir)
		if err != nil {
			t.Fatalf("release %s: %v", year, err)
		}
		releases = append(releases, gdvdesc.Release{Data: data, PageVersions: prov.PageVersions})
	}
	merged, err := gdvdesc.MergeReleases(releases...)
	if err != nil {
		t.Fatal(err)
	}
	merged, _, _, err = addStatement(options{statement: filepath.Dir(cached(t, "vmabrech/rel2005/samenue.html"))}, merged)
	if err != nil {
		t.Fatal(err)
	}
	built, err := catalog.New(merged)
	if err != nil {
		t.Fatal(err)
	}
	def, err := catalog.Default()
	if err != nil {
		t.Fatal(err)
	}
	got, want := describeData(def.Data()), describeData(built.Data())
	if !slices.Equal(got, want) {
		lines := diffLines(got, want)
		for _, l := range lines[:min(len(lines), 20)] {
			t.Error(l)
		}
		t.Fatalf("catalog.Default differs from the pages in %d lines", len(lines))
	}
}

// describeData lists the data as sorted lines, without what is maintained by hand (the main line of a subline) and without
// the comments of the source.
func describeData(d catalog.Data) []string {
	var out []string
	for i := range d.Layouts {
		l := &d.Layouts[i]
		out = append(out, fmt.Sprintf("layout %s.%s/%s partpos %d version %q source %q discriminators %v fields %v",
			l.RecordType, l.LineOfBusiness, l.Part, l.PartPos, l.Version, l.Source, l.Discriminators, l.Fields))
	}
	for _, l := range d.LinesOfBusiness {
		l.MainLine = ""
		out = append(out, fmt.Sprintf("line %+v", l))
	}
	for _, tb := range d.Tables {
		out = append(out, fmt.Sprintf("table %+v", tb))
	}
	for _, r := range d.Releases {
		out = append(out, fmt.Sprintf("release %+v", r))
	}
	for _, s := range d.HeaderSlots {
		out = append(out, fmt.Sprintf("slot %+v", s))
	}
	slices.Sort(out)
	return out
}

func diffLines(got, want []string) []string {
	in := func(list []string, s string) bool { _, found := slices.BinarySearch(list, s); return found }
	var out []string
	for _, g := range got {
		if !in(want, g) {
			out = append(out, "only in catalog.Default: "+truncate(g))
		}
	}
	for _, w := range want {
		if !in(got, w) {
			out = append(out, "only in the pages: "+truncate(w))
		}
	}
	return out
}

func truncate(s string) string {
	if len(s) > 160 {
		return strings.TrimSpace(s[:160]) + "..."
	}
	return s
}

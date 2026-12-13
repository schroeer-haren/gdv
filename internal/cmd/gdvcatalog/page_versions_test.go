// SPDX-License-Identifier: MIT

package main

import (
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
)

// checkPageVersions builds a description and checks that every layout has the version of its own page
// (Provenance.PageVersions), none empty and none newer than the version of the layout's record type.
func checkPageVersions(t *testing.T, desc gdvdesc.Description) {
	t.Helper()
	data, prov, err := gdvdesc.BuildNoted(desc)
	if err != nil {
		t.Fatal(err)
	}
	if len(prov.PageVersions) != len(data.Layouts) {
		t.Fatalf("%d page versions for %d layouts", len(prov.PageVersions), len(data.Layouts))
	}
	for i := range data.Layouts {
		l := &data.Layouts[i]
		page := prov.PageVersions[i]
		if page == "" || page != desc.Parts[i].Version || catalog.CompareVersions(page, l.Version) > 0 {
			t.Errorf("layout %s.%s/%s of version %s has the page version %q", l.RecordType, l.LineOfBusiness, l.Part, l.Version, page)
		}
	}
}

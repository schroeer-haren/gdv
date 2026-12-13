// SPDX-License-Identifier: MIT

package main

import (
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
)

func TestLinkPagesNamesTheFolderOfTheRelease(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		desc gdvdesc.Description
		want string
	}{
		{"portfolio", gdvdesc.Description{Release: "2023-12-01"}, "https://www.gdv-online.de/vuvm/bestand/rel2023/"},
		{"older release", gdvdesc.Description{Release: "2013-01-01"}, "https://www.gdv-online.de/vuvm/bestand/rel2013/"},
		{"statements", gdvdesc.Description{Set: gdvdesc.Statement, Release: "2005-12-01"}, "https://www.gdv-online.de/vuvm/vmabrech/rel2005/"},
		{"no release", gdvdesc.Description{}, ""},
	}
	for _, c := range tests {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			c.desc.Sources = []catalog.Source{{}}
			linkPages(&c.desc)
			if c.desc.PageBase != c.want {
				t.Errorf("PageBase = %q, want %q", c.desc.PageBase, c.want)
			}
			wantIndex := ""
			if c.want != "" {
				wantIndex = c.want + "samenue.html"
			}
			if got := c.desc.Sources[0].URL; got != wantIndex {
				t.Errorf("source URL = %q, want %q", got, wantIndex)
			}
		})
	}
}

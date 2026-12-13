// SPDX-License-Identifier: MIT

package catalog_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

const (
	pageURL  = "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0200.htm"
	indexURL = "https://www.gdv-online.de/vuvm/bestand/rel2023/samenue.html"
)

func sourcedData() catalog.Data {
	d := miniData()
	d.Sources[0].URL = indexURL
	d.Layouts[0].Source = pageURL
	return d
}

// A layout names the page it was described from, and so does the catalog: a program shows the link
// next to a value it read.
func TestSourcesSurviveNewSaveAndLoad(t *testing.T) {
	t.Parallel()
	c := mustNewData(t, sourcedData())
	loaded, err := catalog.Load(bytes.NewReader(save(t, c)))
	if err != nil {
		t.Fatal(err)
	}
	for name, cat := range map[string]*catalog.Catalog{"built": c, "loaded": loaded} {
		if got := cat.Sources()[0].URL; got != indexURL {
			t.Errorf("%s: Sources()[0].URL = %q, want %q", name, got, indexURL)
		}
		var withSource, without int
		for l := range cat.Layouts() {
			switch {
			case l.Source() == pageURL && l.RecordType() == "0200":
				withSource++
			case l.Source() == "":
				without++
			default:
				t.Errorf("%s: layout %s has source %q", name, l.RecordType(), l.Source())
			}
		}
		if withSource != 1 || without != 3 {
			t.Errorf("%s: %d layouts with and %d without a source, want 1 and 3", name, withSource, without)
		}
	}
}

func TestANilLayoutHasNoSource(t *testing.T) {
	t.Parallel()
	var l *catalog.Layout
	if got := l.Source(); got != "" {
		t.Errorf("Source of a nil layout = %q", got)
	}
}

// Two descriptions of one part, as two releases give them, are one layout: it keeps the link of the first,
// which is the newest release.
func TestMergedLayoutsKeepTheFirstSource(t *testing.T) {
	t.Parallel()
	d := catalog.Data{Layouts: []catalog.LayoutData{
		{RecordType: "0200", Part: "1", PartPos: 256, Version: "1.2", Source: pageURL, Fields: []catalog.Field{{Name: "A", Pos: 44, Len: 4}}},
		{RecordType: "0200", Part: "1", PartPos: 256, Version: "1.2", Source: strings.Replace(pageURL, "rel2023", "rel2018", 1), Fields: []catalog.Field{{Name: "A", Pos: 44, Len: 4}}},
	}}
	c := mustNewData(t, d)
	n := 0
	for l := range c.Layouts() {
		n++
		if l.Source() != pageURL {
			t.Errorf("Source = %q, want the first one", l.Source())
		}
	}
	if n != 1 {
		t.Fatalf("%d layouts, want 1", n)
	}
}

func TestNewRefusesASourceThatIsNoLink(t *testing.T) {
	t.Parallel()
	tests := map[string]func(*catalog.Data){
		"layout, no scheme":     func(d *catalog.Data) { d.Layouts[0].Source = "www.gdv-online.de/x.htm" },
		"layout, http":          func(d *catalog.Data) { d.Layouts[0].Source = "http://www.gdv-online.de/x.htm" },
		"layout, blank":         func(d *catalog.Data) { d.Layouts[0].Source = "https://www.gdv-online.de/a b.htm" },
		"layout, control":       func(d *catalog.Data) { d.Layouts[0].Source = "https://www.gdv-online.de/a\nb.htm" },
		"layout, too long":      func(d *catalog.Data) { d.Layouts[0].Source = "https://www.gdv-online.de/" + strings.Repeat("a", 300) },
		"layout, not UTF-8":     func(d *catalog.Data) { d.Layouts[0].Source = "https://www.gdv-online.de/\xe9" },
		"catalog, no scheme":    func(d *catalog.Data) { d.Sources[0].URL = "samenue.html" },
		"catalog, javascript":   func(d *catalog.Data) { d.Sources[0].URL = "javascript:alert(1)" },
		"catalog, not UTF-8":    func(d *catalog.Data) { d.Sources[0].URL = "https://www.gdv-online.de/\xe9" },
		"catalog, only scheme":  func(d *catalog.Data) { d.Sources[0].URL = "https://" },
		"layout, only scheme":   func(d *catalog.Data) { d.Layouts[0].Source = "https://" },
		"catalog, with newline": func(d *catalog.Data) { d.Sources[0].URL = indexURL + "\n" },
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := sourcedData()
			mutate(&d)
			if _, err := catalog.New(d); err == nil {
				t.Error("New accepted it")
			}
		})
	}
}

// Data hands out what a catalog holds, so that a catalog can be made again from it: this is how the generated
// code is written, and a loss would be a loss in the library.
func TestDataBuildsTheSameCatalogAgain(t *testing.T) {
	t.Parallel()
	c := mustNewData(t, sourcedData())
	again := mustNewData(t, c.Data())
	if !bytes.Equal(save(t, c), save(t, again)) {
		t.Error("New(c.Data()) saves to other bytes than c")
	}
	var l *catalog.Layout
	for l = range c.Layouts() {
		break
	}
	d := c.Data()
	d.Layouts[0].Fields[0].Name = "changed"
	d.Sources[0].URL = "changed"
	if f, _ := l.Field("Color"); f.Name != "Color" || c.Sources()[0].URL != indexURL {
		t.Error("changing the data changed the catalog")
	}
	if got := new(catalog.Catalog).Data(); len(got.Layouts) != 0 {
		t.Errorf("the zero catalog has %d layouts", len(got.Layouts))
	}
}

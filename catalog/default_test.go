// SPDX-License-Identifier: MIT

package catalog_test

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

// Every call gives the one catalog, also from many goroutines at once (run with -race).
func TestDefaultIsOneSharedCatalog(t *testing.T) {
	t.Parallel()
	const callers = 16
	got := make([]*catalog.Catalog, callers)
	var wg sync.WaitGroup
	for i := range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, err := catalog.Default()
			if err != nil {
				t.Error(err)
			}
			got[i] = c
		}()
	}
	wg.Wait()
	for i, c := range got {
		if c == nil || c != got[0] {
			t.Fatalf("call %d returned another catalog", i)
		}
	}
}

// The catalog is the whole description: seven portfolio releases and the broker statements, every record type with a
// layout and every layout with the link to the page it was described from.
func TestDefaultHoldsAllReleasesAndLinksEveryLayoutToItsPage(t *testing.T) {
	t.Parallel()
	c, err := catalog.Default()
	if err != nil {
		t.Fatal(err)
	}
	index := regexp.MustCompile(`^https://www\.gdv-online\.de/vuvm/(bestand/rel(2005|2007|2009|2013|2015|2018|2023)|vmabrech/rel2005)/samenue\.html$`)
	years := map[string]bool{}
	for _, s := range c.Sources() {
		m := index.FindStringSubmatch(s.URL)
		if m == nil {
			t.Fatalf("source %q has the index page %q", s.Name, s.URL)
		}
		years[strings.TrimPrefix(strings.TrimPrefix(m[1], "bestand/"), "vmabrech/")] = true
	}
	for _, want := range []string{"rel2005", "rel2007", "rel2009", "rel2013", "rel2015", "rel2018", "rel2023"} {
		if !years[want] {
			t.Errorf("no source for release %s", want)
		}
	}
	page := regexp.MustCompile(`^https://www\.gdv-online\.de/vuvm/(bestand/rel(?:2005|2007|2009|2013|2015|2018|2023)|vmabrech/rel2005)/ds([0-9]{4})(?:\.[0-9.]+)?\.htm$`)
	layouts, statements := 0, 0
	for l := range c.Layouts() {
		layouts++
		m := page.FindStringSubmatch(l.Source())
		switch {
		case m == nil:
			t.Fatalf("layout %s/%s/%s has the source %q", l.RecordType(), l.LineOfBusiness(), l.Part(), l.Source())
		case m[2] != l.RecordType():
			t.Errorf("layout %s has the page of record type %s: %s", l.RecordType(), m[2], l.Source())
		case strings.HasPrefix(m[1], "vmabrech") != (l.RecordType() >= "3001" && l.RecordType() <= "3999"):
			t.Errorf("layout %s has the source %s: statements and portfolio are told apart by the folder", l.RecordType(), l.Source())
		}
		if strings.HasPrefix(m[1], "vmabrech") {
			statements++
		}
	}
	if layouts < 600 || statements == 0 {
		t.Errorf("%d layouts, %d of the statements: the description is incomplete", layouts, statements)
	}
	if got := len(c.Data().Releases); got != 7 {
		t.Errorf("%d releases, want 7", got)
	}
}

// The catalog needs no file: it is ready to use.
func ExampleDefault() {
	c, err := catalog.Default()
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, s := range c.Sources() {
		fmt.Println(s.URL)
	}
	// Output:
	// https://www.gdv-online.de/vuvm/bestand/rel2023/samenue.html
	// https://www.gdv-online.de/vuvm/bestand/rel2018/samenue.html
	// https://www.gdv-online.de/vuvm/bestand/rel2015/samenue.html
	// https://www.gdv-online.de/vuvm/bestand/rel2013/samenue.html
	// https://www.gdv-online.de/vuvm/bestand/rel2009/samenue.html
	// https://www.gdv-online.de/vuvm/bestand/rel2007/samenue.html
	// https://www.gdv-online.de/vuvm/bestand/rel2005/samenue.html
	// https://www.gdv-online.de/vuvm/vmabrech/rel2005/samenue.html
}

// The lines 041 and 029 of real files have no page of their own: the built-in description offers the layouts of
// 040 and 020 as candidates and never chooses one of them. Every other line chooses as before (the tests of the
// real files and fixtures prove it).
func TestDefaultOffersTheLayoutsOfTheMainLineForTheSublines041And029(t *testing.T) {
	t.Parallel()
	c, err := catalog.Default()
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ recordType, line, main string }{
		{"0210", "041", "040"}, {"0220", "041", "040"}, {"0210", "029", "020"}, {"0220", "029", "020"},
	} {
		found := false
		for l := range c.Layouts() {
			if l.RecordType() != tt.recordType || l.LineOfBusiness() != tt.main || l.Part() != "1" {
				continue
			}
			rec := record(tt.recordType, tt.line, nil)
			if l.PartPos() != catalog.NoPartNumber {
				copy(rec[l.PartPos()-1:], l.Part())
			}
			for _, d := range l.Discriminators() {
				copy(rec[d.Pos-1:], d.Values[0])
			}
			got := c.Choose(catalog.Header{}, rec)
			if got.Kind == catalog.Certain || got.Layout != nil || got.Origin != catalog.OriginMainLine || !got.Admits(l) {
				t.Errorf("%s of line %s: kind %v, origin %v, admits %v; want Unknown, MainLine, admitted, candidates of %s", tt.recordType, tt.line, got.Kind, got.Origin, got.Admits(l), tt.main)
			}
			for _, cand := range got.Candidates {
				if cand.LineOfBusiness() != tt.main {
					t.Errorf("%s of line %s: candidate of line %s", tt.recordType, tt.line, cand.LineOfBusiness())
				}
			}
			found = true
			break
		}
		if !found {
			t.Errorf("no part 1 of %s for line %s", tt.recordType, tt.main)
		}
	}
}

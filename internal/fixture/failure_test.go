// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// without returns the catalog with the layouts removed that the predicate names: the catalog file is
// JSON in gzip, so the layouts of a saved file are filtered and the result loaded again.
func without(t *testing.T, c *catalog.Catalog, drop func(recordType, line, part string) bool) *catalog.Catalog {
	t.Helper()
	var saved bytes.Buffer
	if err := c.Save(&saved); err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(&saved)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	var kept []any
	for _, l := range doc["layouts"].([]any) {
		m := l.(map[string]any)
		line, _ := m["lineOfBusiness"].(string)
		if !drop(m["recordType"].(string), line, m["part"].(string)) {
			kept = append(kept, l)
		}
	}
	doc["layouts"] = kept
	raw, err = json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	var packed bytes.Buffer
	zw := gzip.NewWriter(&packed)
	if _, err := zw.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	out, err := catalog.Load(&packed)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A catalog that lacks what a fixture is made of makes the generator fail with a message that says
// which fixture, and never writes a partial set: a record type, a part or a line that is gone is an
// error, not a smaller file.
func TestRealGeneratorsFailOnACatalogThatLacksWhatTheyNeed(t *testing.T) {
	t.Parallel()
	full := needRealCatalog(t)
	tests := []struct {
		name string
		drop func(recordType, line, part string) bool
		// failing lists the fixtures that must fail (the others need nothing that is gone)
		failing func(name string) bool
	}{
		{"no header", func(rt, _, _ string) bool { return rt == "0001" }, func(n string) bool { return n != "statement" }},
		{"no trailer", func(rt, _, _ string) bool { return rt == "9999" }, func(n string) bool { return n != "statement" }},
		{"no statement start", func(rt, _, _ string) bool { return rt == "3001" }, func(n string) bool { return n == "statement" }},
		{"no statement end", func(rt, _, _ string) bool { return rt == "3999" }, func(n string) bool { return n == "statement" }},
		{"no contract", func(rt, _, _ string) bool { return rt == "0200" }, func(n string) bool { return n != "statement" }},
		{"no person", func(rt, _, _ string) bool { return rt == "0100" }, func(n string) bool { return n != "statement" }},
		{"no fallback 0210", func(rt, line, _ string) bool { return rt == "0210" && line == "000" }, func(n string) bool { return n == "groups" || n == "broken" }},
		{"no 0210 of the first line", func(rt, line, _ string) bool { return rt == "0210" && line == lineA }, func(n string) bool { return n == "broken" }},
		{"no 0221 of the accident line", func(rt, line, _ string) bool { return rt == "0221" && line == "030" }, func(n string) bool { return n == "broken" }},
		{"no 9951", func(rt, _, _ string) bool { return rt == typeMimeMessage }, func(n string) bool { return n == "mime" }},
		{"no 9950", func(rt, _, _ string) bool { return rt == typeMimeText }, func(n string) bool { return n == "mime" }},
		{"no line records", func(rt, _, _ string) bool { return rt == "0210" || rt == "0220" }, func(n string) bool { return n == "groups" || n == "broken" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			g := &Gen{Cat: without(t, full, tt.drop)}
			rel, err := g.release("")
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range g.makers(rel) {
				want := tt.failing(m.name)
				if !want && m.name != "statement" && m.name != "lines/010" && m.name != "mixed" { // two or three controls are enough
					continue
				}
				files, err := m.make()
				switch {
				case want && err == nil:
					t.Errorf("%s was made without what it needs (%d files)", m.name, len(files))
				case !want && err != nil:
					t.Errorf("%s failed on a catalog that has all it needs: %v", m.name, err)
				}
			}
		})
	}
}

// Every broken file fails on its own, not only the first one of the run: a catalog without the
// header, the trailer, the person or the contract, or without the layouts the defect is made of.
func TestRealEveryBrokenFileFailsWhenItsLayoutsAreGone(t *testing.T) {
	full := needRealCatalog(t)
	for _, drop := range []struct {
		name string
		f    func(recordType, line, part string) bool
	}{
		{"header", func(rt, _, _ string) bool { return rt == "0001" }},
		{"contract", func(rt, _, _ string) bool { return rt == "0200" }},
		{"line 0210 and 0221", func(rt, _, _ string) bool { return rt == "0210" || rt == "0221" || rt == "0220" }},
	} {
		g := &Gen{Cat: without(t, full, drop.f)}
		rel, err := g.release("")
		if err != nil {
			t.Fatal(err)
		}
		failed := 0
		for _, f := range brokenDefects {
			_, err := f.make(&brokenCtx{g: g, rel: rel, name: "broken/" + f.name})
			if err != nil {
				failed++
			}
		}
		if drop.name != "line 0210 and 0221" && failed != len(brokenDefects) {
			t.Errorf("without the %s only %d of %d broken files failed", drop.name, failed, len(brokenDefects))
		}
		if failed == 0 {
			t.Errorf("without the %s no broken file failed", drop.name)
		}
	}
}

// A record that never reads back as its layout is an error that names the layout, not a loop: with no
// draws allowed the first record fails, and a builder that refuses its values fails with its error.
func TestRealBuildFailsWhenNoDrawReadsBack(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	rel := newest(t, g)
	fb := g.newFile("rerolls", 60, gdv.CRLF)
	fb.rerolls = 0
	fb.record(ofType(rel.layouts, typeContract)[0], Common{})
	if _, err := fb.end(); err == nil || !strings.Contains(err.Error(), "never read back") {
		t.Errorf("no draws: %v", err)
	}
	bad := g.newFile("encoding", 60, gdv.CRLF, gdv.WithEncoding(gdv.Encoding(99)))
	bad.record(ofType(rel.layouts, typeContract)[0], Common{})
	if _, err := bad.end(); !errors.Is(err, gdv.ErrEncoding) {
		t.Errorf("a builder that refuses its text: %v", err)
	}
	// after the first error the file does nothing more and keeps that error
	bad.record(ofType(rel.layouts, typeContract)[0], Common{})
	bad.contract(Common{}, ofType(rel.layouts, typePerson))
	if _, err := bad.end(); !errors.Is(err, gdv.ErrEncoding) || len(bad.Written) != 0 {
		t.Errorf("after an error: %v, %d records written", err, len(bad.Written))
	}
}

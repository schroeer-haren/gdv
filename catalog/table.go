// SPDX-License-Identifier: MIT

package catalog

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
)

// Entry is one row of a value table: a key as it stands in the record and its
// text.
type Entry struct {
	Key  string
	Text string
}

// TableData is a value table: the keys a field may hold and what they mean. The
// order of the entries is kept.
type TableData struct {
	Name    string
	Entries []Entry
}

// Source says which description a catalog was built from. Several releases of the
// GDV description circulate under one name, so the hash identifies the file.
type Source struct {
	Name   string // the file, for people
	Date   string // date of the description, as the file states it
	SHA256 string // hex SHA-256 of the description file
	// URL is the index page of the description on the website of the GDV, "" if there is none; the
	// pages of its record types are linked by Layout.Source.
	URL string
}

// tables holds the value tables of a catalog; the layouts share it.
type tables map[string]*table

type table struct {
	name    string
	entries []Entry
	byKey   map[string]meaning
	// shortest and longest are the lengths of the keys, the empty key left out; 0 if there is none.
	shortest, longest int
}

// meaning is what a key stands for; the official tables repeat keys, and a key
// whose entries disagree stands for nothing.
type meaning struct {
	text     string
	conflict bool
}

func newTables(data []TableData) (tables, []*table, error) {
	ts := make(tables, len(data))
	var order []*table
	for i, td := range data {
		if td.Name == "" {
			return nil, nil, fmt.Errorf("catalog: table %d has no name", i)
		}
		if ts.has(td.Name) {
			return nil, nil, fmt.Errorf("catalog: table %d repeats the name of an earlier table", i)
		}
		t := &table{name: td.Name, entries: slices.Clone(td.Entries), byKey: make(map[string]meaning, len(td.Entries))}
		for _, e := range td.Entries {
			m, seen := t.byKey[e.Key]
			t.byKey[e.Key] = meaning{text: e.Text, conflict: seen && (m.conflict || m.text != e.Text)}
			if e.Key != "" {
				t.shortest = min(cmp.Or(t.shortest, len(e.Key)), len(e.Key))
				t.longest = max(t.longest, len(e.Key))
			}
		}
		ts[td.Name] = t
		order = append(order, t)
	}
	return ts, order, nil
}

// isSigns reports whether the table has exactly the keys "+" and "-": the table
// of signs that the sign field behind an amount holds.
func (ts tables) isSigns(name string) bool {
	t := ts[name]
	return t != nil && len(t.byKey) == 2 && t.hasKey("+") && t.hasKey("-")
}

func (t *table) hasKey(key string) bool {
	_, ok := t.byKey[key]
	return ok
}

// KeyLengths returns the length of the shortest and of the longest key of the value
// table of f, the empty key left out. Both are 0 if f is not a field of the layout, has
// no table, or its table has no key but the empty one. It tells a field that holds one
// key from one that holds several (a field of 10 bytes and keys of 1), and a field that
// no key can fill (keys of 4 for a field of 3).
func (l *Layout) KeyLengths(f Field) (shortest, longest int) {
	t := l.tableOf(f)
	if t == nil {
		return 0, 0
	}
	return t.shortest, t.longest
}

func (ts tables) has(name string) bool {
	_, ok := ts[name]
	return ok
}

// Table returns the entries of the value table in the order of the description,
// as key and text. An unknown name yields nothing.
//
// The texts are those of the description the catalog was built from (release of
// 2023 for the official one). Keys changed their meaning between releases, so
// the text of an older file's key may be wrong; see Value.Meaning in package gdv.
func (c *Catalog) Table(name string) iter.Seq2[string, string] {
	t := c.tables[name]
	return func(yield func(string, string) bool) {
		if t == nil {
			return
		}
		for _, e := range t.entries {
			if !yield(e.Key, e.Text) {
				return
			}
		}
	}
}

// Meaning returns the text of key in the value table of f. ok is false if f is
// not a field of the layout, has no table, the table lacks the key, or the table
// gives the key several different texts. The key is compared exactly: "1" and
// "01" are different keys.
//
// The official tables repeat some keys (a country table, for instance). Table
// shows every entry; Meaning answers only if all entries for the key agree,
// because picking one would be a guess.
func (l *Layout) Meaning(f Field, key string) (text string, ok bool) {
	t := l.tableOf(f)
	if t == nil {
		return "", false
	}
	m, found := t.byKey[key]
	if !found || m.conflict {
		return "", false
	}
	return m.text, true
}

// HasKey reports whether the value table of f lists key. Unlike Meaning it also
// says true for a key whose entries give different texts: the key is in the table,
// only its meaning is not one text. It is false if f is not a field of the layout
// or has no table. The key is compared exactly, as in Meaning.
func (l *Layout) HasKey(f Field, key string) bool {
	t := l.tableOf(f)
	return t != nil && t.hasKey(key)
}

// tableOf returns the value table of f, or nil if f is not a field of the layout
// or has no table.
func (l *Layout) tableOf(f Field) *table {
	if own, found := l.FieldAt(f.Pos); !found || own != f {
		return nil // also a nil layout: it has no fields
	}
	return l.tables[f.Table]
}

// Sources returns where the description comes from, in the order given.
func (c *Catalog) Sources() []Source { return slices.Clone(c.sources) }

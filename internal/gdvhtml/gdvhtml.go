// SPDX-License-Identifier: MIT

// Package gdvhtml reads the official HTML pages of the GDV description into a
// gdvdesc.Description, from which gdvdesc.Build makes the catalog.
//
// The pages are those of one release (gdv-online.de/vuvm/bestand/rel2023/):
// the index of the record types (samenue.html), one page per record type or
// subtype (ds0220.010.13.1.htm), the menu of the appendices (anlmenue.html)
// and one page per appendix (anl5.htm), all in one directory. They are
// generated, regular and partly damaged; the reader checks every page against
// the index and refuses what it does not know instead of guessing: a page that
// is not built like the others has changed, and the supplements of gdvdesc
// were written for the pages as they were.
//
// The pages of the broker statements (vmabrech/rel2005, record types 3001 to
// 3999) are built the same way and are read by ReadStatement; each reader
// refuses the pages of the other.
//
// Pitfalls the pages hold, and what the reader does with them:
//
//   - An empty cell is written `<td WIDTH="47%"../../td>`; it is a cell without
//     text.
//   - A field of a group has "- " in front of its name, once per level. The reader
//     drops it.
//   - The filler at the end of a part is named "Leerstellen" with a remark that
//     says so; fields of the same name in the middle of a part are not fillers.
//   - Decimals are written in the remark ("(3,2 Stellen)", "6,4 Stellen",
//     "(3,3 Byte)"), or the remark sends the reader to another field ("s.
//     Erläuterung für Abschlussprovision"). A few fields state none; gdvdesc
//     decides them.
//   - Date fields are the 8-byte numbers whose remark names the pattern
//     TTMMJJJJ.
//   - A value table in a remark is written "key =", a line break and the
//     meaning; prose that mentions a key ("1 = gebündelt") is on one line and
//     is no table. A table of an appendix is linked ("siehe Anlage 24").
package gdvhtml

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
)

// ErrLimit means the directory holds more than the reader accepts.
var ErrLimit = errors.New("gdvhtml: input over the limit")

const (
	// maxPageBytes bounds the size of a page (the largest of release 2023 has
	// 182 KiB) and maxPages the number of record and appendix pages the two
	// indexes list (231 in release 2023).
	maxPageBytes = 16 << 20
	maxPages     = 400
)

const (
	indexPage = "samenue.html"
	menuPage  = "anlmenue.html"
)

// reader reads the pages of a directory and remembers their hashes.
type reader struct {
	fsys   fs.FS
	hashes map[string]string // page -> SHA-256 in hex
	listed int               // record and appendix pages the indexes list
	set    gdvdesc.Set       // the description the directory must hold
}

// Read reads a release from the directory fsys. The description carries one
// source: the date of the release and a digest over the pages it was made of,
// which is the SHA-256 over the lines "name NUL hash LF" of the pages read,
// sorted by name, so that any change to any page gives another source.
func Read(fsys fs.FS) (gdvdesc.Description, error) {
	return read(fsys, gdvdesc.Portfolio)
}

func read(fsys fs.FS, set gdvdesc.Set) (gdvdesc.Description, error) {
	r := &reader{fsys: fsys, hashes: map[string]string{}, set: set}
	d := gdvdesc.Description{Set: set}
	stand, err := r.records(&d)
	if err != nil {
		return d, err
	}
	if err := r.appendices(&d, stand); err != nil {
		return d, err
	}
	if d.Release, err = gdvdesc.ReleaseDate(stand); err != nil {
		return d, fmt.Errorf("pages: %w", err)
	}
	d.Sources = []catalog.Source{{Name: "GDV VU-Vermittler, HTML pages of the release", Date: stand, SHA256: r.digest()}}
	return d, nil
}

// ReadStatement reads the pages of the broker statements (3001 to 3999) from
// the directory fsys. The pages are built like those of the portfolio, but they
// are a description of their own: Anlage 1 is a value table like the others, not
// the directory of the lines of business, and no record type is the header, so
// no row is a version slot.
func ReadStatement(fsys fs.FS) (gdvdesc.Description, error) {
	return read(fsys, gdvdesc.Statement)
}

// records reads the index and the record pages and returns the date of the
// release.
func (r *reader) records(d *gdvdesc.Description) (string, error) {
	src, err := r.page(indexPage)
	if err != nil {
		return "", err
	}
	stand, entries, err := parseIndex(indexPage, src)
	if err != nil {
		return "", err
	}
	if r.listed += len(entries); r.listed > maxPages {
		return "", fmt.Errorf("%w: page %s lists %d pages, at most %d", ErrLimit, indexPage, len(entries), maxPages)
	}
	for _, e := range entries {
		if gdvdesc.IsStatementRecordType(e.code) != (r.set == gdvdesc.Statement) {
			return "", fmt.Errorf("%w: page %s: a record type of the other description (the statements are the types 3001 to 3999)", ErrFormat, e.file)
		}
		src, err := r.page(e.file)
		if err != nil {
			return "", err
		}
		rp, err := parseRecordPage(e.file, src)
		if err != nil {
			return "", err
		}
		if err := rp.agreesWith(e, stand); err != nil {
			return "", err
		}
		d.Parts = append(d.Parts, rp.parts...)
		d.Slots = append(d.Slots, rp.slots...)
	}
	return stand, nil
}

// appendices reads the menu and the appendix pages.
func (r *reader) appendices(d *gdvdesc.Description, recordsStand string) error {
	src, err := r.page(menuPage)
	if err != nil {
		return err
	}
	stand, files, err := parseMenu(menuPage, src)
	if err != nil {
		return err
	}
	if stand != recordsStand {
		return fmt.Errorf("%w: page %s: the date of its release differs from the index", ErrFormat, menuPage)
	}
	if r.listed += len(files); r.listed > maxPages {
		return fmt.Errorf("%w: the indexes list more than %d pages", ErrLimit, maxPages)
	}
	for _, e := range files {
		src, err := r.page(e.file)
		if err != nil {
			return err
		}
		ap, err := parseAppendixPage(e.file, src)
		if err != nil {
			return err
		}
		if ap.number != e.number || !menuNames(e.title, ap.title) || ap.stand != stand {
			return fmt.Errorf("%w: page %s: its number, title or date differs from the menu", ErrFormat, e.file)
		}
		d.Appendix = append(d.Appendix, ap.table())
		if ap.number == linesAppendix && r.set == gdvdesc.Portfolio {
			if d.Lines, err = ap.lines(e.file); err != nil {
				return err
			}
		}
	}
	return nil
}

// page reads and decodes a page of the directory.
func (r *reader) page(name string) (string, error) {
	f, err := r.fsys.Open(name)
	if err != nil {
		return "", fmt.Errorf("gdvhtml: page %s: %w", name, err)
	}
	defer func() { _ = f.Close() }()
	// one byte more than allowed shows that the page is too large, without
	// reading all of it
	raw, err := io.ReadAll(io.LimitReader(f, maxPageBytes+1))
	if err != nil {
		return "", fmt.Errorf("gdvhtml: page %s: %w", name, err)
	}
	if len(raw) > maxPageBytes {
		return "", fmt.Errorf("%w: page %s has more than %d bytes", ErrLimit, name, maxPageBytes)
	}
	sum := sha256.Sum256(raw)
	r.hashes[name] = hex.EncodeToString(sum[:])
	return decode(name, raw)
}

// digest is the hash of the pages read.
func (r *reader) digest() string {
	names := make([]string, 0, len(r.hashes))
	for name := range r.hashes {
		names = append(names, name)
	}
	slices.Sort(names)
	var sb strings.Builder
	for _, name := range names {
		sb.WriteString(name + "\x00" + r.hashes[name] + "\n")
	}
	sum := sha256.Sum256([]byte(sb.String()))
	return hex.EncodeToString(sum[:])
}

// menuNames reports whether the menu's title names the page: it is the page's
// title, or the end of it after an underscore (the menu of release 2007 lists
// Anlage 30 as "Risikoart" and its page is titled "Risikogruppe_Risikoart").
func menuNames(menu, page string) bool {
	return menu == page || menu != "" && strings.HasSuffix(page, "_"+menu)
}

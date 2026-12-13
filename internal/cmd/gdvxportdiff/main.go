// SPDX-License-Identifier: MIT

// Command gdvxportdiff compares the reading of GDV files by this library with the reading of gdv.xport.
//
//	gdvxportdiff [-catalog file] -split dir file...
//	gdvxportdiff [-catalog file] -xml dir [-neutral dir] [-per-file] file...
//
// gdv.xport reads one data package per file, so the files are compared per package. -split prints, for every package of
// every file, a line "<path>\t<key>": the path of what gdv.xport must read (the file itself if it holds one package, else a
// file of that package in dir) and the key <sha256 of the file>.<n>. The caller runs `gdv.xport.Main -import <path> -xml` and
// saves the output as <xml dir>/<key>.xml (nothing if it failed). The second form compares and prints one report: kinds,
// record types, parts and positions with counts, never a byte of a file, and no file name (a file is named by the first 12
// digits of its hash). With -neutral both sides are also written as <dir>/<key>.ours.tsv and .theirs.tsv: positions and
// hashes of field bytes. Exit status: 0, or 2 for wrong usage or a file that cannot be read.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/xportdiff"
)

func main() { os.Exit(run(os.Args[1:], os.Getenv, os.Stdout, os.Stderr)) }

const usage = "usage: gdvxportdiff [-catalog file] -split dir file...  |  gdvxportdiff [-catalog file] -xml dir [-neutral dir] [-per-file] file..."

func run(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gdvxportdiff", flag.ContinueOnError)
	fs.SetOutput(stderr)
	catalogPath := fs.String("catalog", "", "the catalog file (default ${GDV_DATA:-~/.cache/gdv}/catalog.gdv)")
	splitDir := fs.String("split", "", "folder for the files of the packages of files with several packages; prints what gdv.xport must read")
	xmlDir := fs.String("xml", "", "folder with the XML of gdv.xport, <key>.xml per package")
	neutralDir := fs.String("neutral", "", "folder to write the neutral forms to")
	perFile := fs.Bool("per-file", false, "also print the report of every file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if (*splitDir == "") == (*xmlDir == "") || fs.NArg() == 0 {
		_, _ = fmt.Fprintln(stderr, "gdvxportdiff:", usage)
		return 2
	}
	cat, err := loadCatalog(*catalogPath, getenv)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gdvxportdiff: %v\n", err)
		return 2
	}
	total := xportdiff.NewReport()
	for _, name := range fs.Args() {
		f, err := readFile(name, cat)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "gdvxportdiff: %v\n", err)
			return 2
		}
		if *splitDir != "" {
			if err := f.split(*splitDir, stdout); err != nil {
				_, _ = fmt.Fprintf(stderr, "gdvxportdiff: %v\n", err)
				return 2
			}
			continue
		}
		rep, err := f.compare(*xmlDir, *neutralDir)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "gdvxportdiff: %v\n", err)
			return 2
		}
		if *perFile {
			_, _ = fmt.Fprintf(stdout, "== %s\n", f.sum[:12])
			_ = rep.Write(stdout)
		}
		total.Add(rep)
	}
	if *splitDir != "" {
		return 0
	}
	_, _ = fmt.Fprintln(stdout, "== all files")
	if err := total.Write(stdout); err != nil {
		return 2
	}
	return 0
}

// file is a file read with the catalog and cut into packages.
type file struct {
	path string
	sum  string // SHA-256, hex
	pkgs []xportdiff.Package
}

func (f *file) key(n int) string { return fmt.Sprintf("%s.%d", f.sum, n+1) }

func readFile(name string, cat *catalog.Catalog) (*file, error) {
	data, err := os.ReadFile(name) //nolint:gosec // the path is the command line argument
	if err != nil {
		return nil, fmt.Errorf("cannot read %s: %w", name, errors.Unwrap(err))
	}
	sum := sha256.Sum256(data)
	pkgs, err := xportdiff.Packages(gdv.NewReader(bytes.NewReader(data), gdv.WithCatalog(cat)))
	if err != nil {
		return nil, fmt.Errorf("%s: reading failed", name)
	}
	return &file{path: name, sum: hex.EncodeToString(sum[:]), pkgs: pkgs}, nil
}

// split prints what gdv.xport must read: the file itself if it holds one package (so that its framing is part of the test),
// else one file per package, the records joined by line feeds.
func (f *file) split(dir string, out io.Writer) error {
	if len(f.pkgs) == 1 {
		_, err := fmt.Fprintf(out, "%s\t%s\n", f.path, f.key(0))
		return err
	}
	for i, p := range f.pkgs {
		path := filepath.Join(dir, f.key(i)+".gdv")
		if err := os.WriteFile(path, append(bytes.Join(p.Lines, []byte("\n")), '\n'), 0o600); err != nil {
			return fmt.Errorf("cannot write a package file: %w", errors.Unwrap(err))
		}
		if _, err := fmt.Fprintf(out, "%s\t%s\n", path, f.key(i)); err != nil {
			return err
		}
	}
	return nil
}

// compare reads the XML of gdv.xport of every package and compares.
func (f *file) compare(xmlDir, neutralDir string) (*xportdiff.Report, error) {
	rep := xportdiff.NewReport()
	rep.Files = 1
	if len(f.pkgs) == 0 { // an empty file: nothing to read for either side
		return rep, nil
	}
	for i, p := range f.pkgs {
		theirs, perr := readTheirs(filepath.Join(xmlDir, f.key(i)+".xml"))
		pr := xportdiff.Compare(p.Records, theirs)
		pr.Files = 0
		pr.Packages = 1
		if perr != nil { // nothing of theirs: the records are not compared, one difference says why
			pr = xportdiff.Unread(len(p.Records))
			pr.Failed = 1
			pr.Diffs[xportdiff.Category{Kind: xportdiff.TheirsFailed, Other: failClass(filepath.Join(xmlDir, f.key(i)+".xml.fail"))}]++
		}
		rep.Add(pr)
		if neutralDir != "" {
			if err := writeNeutral(filepath.Join(neutralDir, f.key(i)+".ours.tsv"), p.Records); err != nil {
				return nil, err
			}
			if err := writeNeutral(filepath.Join(neutralDir, f.key(i)+".theirs.tsv"), theirs); err != nil {
				return nil, err
			}
		}
	}
	return rep, nil
}

// failClass is the class of the exception that stopped gdv.xport, as the caller saved it; "unknown" if there is none, or if it
// holds anything but the characters of a class name, so that nothing of a file can get into the report this way.
func failClass(path string) string {
	b, err := os.ReadFile(path) //nolint:gosec // built from the folder argument and a hash
	if err != nil {
		return "unknown"
	}
	class := strings.TrimSpace(string(b))
	if class == "" || len(class) > maxClassLen || strings.Trim(class, classChars) != "" {
		return "unknown"
	}
	return class
}

const (
	maxClassLen = 100
	classChars  = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_.$-"
)

func readTheirs(path string) ([]xportdiff.Record, error) {
	xml, err := os.ReadFile(path) //nolint:gosec // built from the folder argument and a hash
	if err != nil {
		return nil, err
	}
	return xportdiff.ParseTheirs(xml)
}

func writeNeutral(path string, recs []xportdiff.Record) (err error) {
	f, err := os.Create(path) //nolint:gosec // built from the folder argument and a hash
	if err != nil {
		return fmt.Errorf("cannot write a neutral form: %w", errors.Unwrap(err))
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	return xportdiff.WriteNeutral(f, recs)
}

// loadCatalog loads the catalog of the data folder, as gdvcheck does.
func loadCatalog(path string, getenv func(string) string) (*catalog.Catalog, error) {
	if path == "" {
		dir := getenv("GDV_DATA")
		if dir == "" {
			dir = filepath.Join(getenv("HOME"), ".cache", "gdv")
		}
		path = filepath.Join(dir, "catalog.gdv")
	}
	f, err := os.Open(path) //nolint:gosec // the path is the command line argument
	if err != nil {
		return nil, fmt.Errorf("no catalog (./dev.sh catalog-build): %w", err)
	}
	defer func() { _ = f.Close() }()
	c, err := catalog.Load(f)
	if err != nil {
		return nil, fmt.Errorf("%s is no catalog of this version (./dev.sh catalog-build)", path)
	}
	return c, nil
}

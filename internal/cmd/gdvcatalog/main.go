// SPDX-License-Identifier: MIT

// Command gdvcatalog builds the catalog file of the GDV library (format 3) from
// the official HTML pages of the description: the layouts of the release, the
// versions of its record types and the version slots of its header.
//
//	gdvcatalog -to catalog.gdv [-html dir]... [-versions file] [-statement dir]
//
// The pages are those ./dev.sh catalog keeps in ${GDV_DATA:-~/.cache/gdv}/source/rel2023;
// -html names another directory. Several -html give several releases, which
// become one catalog (gdvdesc.Merge). With -versions (the official version
// directory as PDF, which needs pdftotext, or as the text of `pdftotext -layout`)
// the version of every record type in every release is compared with the
// directory and the differences are reported (they do not stop the command:
// docs/edge-cases.md lists the known ones). With -statement the pages of the
// broker statements (release 2005, record types 3001 to 3999) are read as a
// description of their own and added to the data of the portfolio
// (gdvdesc.AddStatement): they are no release and have no header slots. Nothing
// is downloaded.
//
// Exit status: 0 success, 1 failure (unreadable input, a supplement whose
// evidence is gone, output not writable), 2 wrong
// usage. Messages name files, pages, parts and rows, never the text of the
// description; no output file is left behind after a failure.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/gdvdesc"
	"github.com/schroeer-haren/gdv/internal/gdvgen"
	"github.com/schroeer-haren/gdv/internal/gdvhtml"
	"github.com/schroeer-haren/gdv/internal/gdvversions"
)

const usage = `Usage: gdvcatalog -to <file> [-html <dir>]... [-versions <file>] [-statement <dir>] [-go-dir <dir> -go-date <date>]

  -to <file>    the catalog file to write (required)
  -html <dir>   the HTML pages of a release; once for each release
                (default ${GDV_DATA:-~/.cache/gdv}/source/rel2023, see ./dev.sh catalog)
  -versions <file>
                the official version directory (PDF, read with pdftotext, or its
                text): the versions of every release are compared with it and
                the differences reported, not treated as errors
  -statement <dir>
                the HTML pages of the broker statements (3001 to 3999, release
                2005; ${GDV_DATA:-~/.cache/gdv}/source/vmabrech/rel2005); they
                are added to the catalog as a description of their own
  -go-dir <dir> also write the description as Go source for package catalog into
                this directory, which must not hold the files yet (once written,
                the code is maintained by hand; a new release is generated into a
                directory of its own and merged by hand), and -go-date <YYYY-MM-DD>
                the day of the transfer for the header of the files (needs both)
`

func main() { os.Exit(run(os.Args[1:], os.Getenv, os.Stdout, os.Stderr)) }

// run is main with its environment passed in, so that tests can call it.
func run(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args, getenv)
	switch {
	case errors.Is(err, flag.ErrHelp):
		_, _ = io.WriteString(stdout, usage)
		return 0
	case err != nil:
		_, _ = fmt.Fprintf(stderr, "gdvcatalog: %v\n%s", err, usage)
		return 2
	}
	if err := generate(opts, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "gdvcatalog: %v\n", err)
		return 1
	}
	return 0
}

// options are the arguments of the command.
type options struct {
	html     []string
	to       string
	versions string
	// statement is the directory of the pages of the broker statements, "" without statements.
	statement string
	// goDir is the empty directory the description is written to as Go source (internal/gdvgen), goDate the
	// day of the transfer that goes into the files; both "" without Go output.
	goDir, goDate string
}

// list is a flag that may be given several times.
type list struct{ dst *[]string }

func (l list) String() string { return "" }

func (l list) Set(v string) error {
	*l.dst = append(*l.dst, v)
	return nil
}

// once is a flag that may be given a single time: a repeated one would silently
// win over the first, which is how a wrong output file gets written.
type once struct {
	name string
	dst  *string
}

func (o once) String() string { return "" }

func (o once) Set(v string) error {
	if *o.dst != "" {
		return fmt.Errorf("-%s given twice", o.name)
	}
	*o.dst = v
	return nil
}

func parseArgs(args []string, getenv func(string) string) (options, error) {
	var o options
	fs := flag.NewFlagSet("gdvcatalog", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // run prints the usage itself, once
	fs.Var(once{"to", &o.to}, "to", "")
	fs.Var(once{"versions", &o.versions}, "versions", "")
	fs.Var(once{"statement", &o.statement}, "statement", "")
	fs.Var(once{"go-dir", &o.goDir}, "go-dir", "")
	fs.Var(once{"go-date", &o.goDate}, "go-date", "")
	fs.Var(list{&o.html}, "html", "")
	if err := fs.Parse(args); err != nil {
		return options{}, err
	}
	switch {
	case fs.NArg() > 0:
		return options{}, errors.New("unexpected argument; every input is a flag")
	case o.to == "":
		return options{}, errors.New("-to is required")
	case (o.goDir == "") != (o.goDate == ""):
		return options{}, errors.New("-go-dir and -go-date go together")
	}
	if len(o.html) == 0 {
		data := getenv("GDV_DATA")
		if data == "" {
			home := getenv("HOME")
			if home == "" {
				return options{}, errors.New("no pages directory: give -html, or set GDV_DATA or HOME")
			}
			data = filepath.Join(home, ".cache", "gdv")
		}
		o.html = []string{filepath.Join(data, "source", "rel2023")}
	}
	return o, nil
}

// generate builds the catalog of every release from its pages, merges the
// releases and writes the file. The summary goes to stdout.
func generate(o options, stdout io.Writer) error {
	var dir *gdvversions.Table
	if o.versions != "" {
		tab, err := readDirectory(o.versions)
		if err != nil {
			return err
		}
		dir = &tab
	}
	var releases []gdvdesc.Release
	var descs []gdvdesc.Description
	var prov goSource
	for _, dir := range o.html {
		desc, data, n, err := buildRelease(dir)
		if err != nil {
			return err
		}
		releases, descs = append(releases, gdvdesc.Release{Data: data, PageVersions: n.PageVersions}), append(descs, desc)
		prov.add(desc, n)
	}
	data, err := gdvdesc.MergeReleases(releases...)
	if err != nil {
		return fmt.Errorf("releases: %w", err)
	}
	data, statementDesc, statementProv, err := addStatement(o, data)
	if err != nil {
		return err
	}
	if o.statement != "" {
		prov.add(statementDesc, statementProv)
	}
	c, err := catalog.New(data)
	if err != nil {
		return fmt.Errorf("catalog of the releases: %w", err)
	}
	if dir != nil {
		reportVersions(compareWithDirectory(descs, *dir), descs, stdout)
	}
	if err := writeCatalog(o.to, c); err != nil {
		return err
	}
	if o.goDir != "" {
		if err := gdvgen.Write(o.goDir, c.Data(), gdvgen.Options{Date: o.goDate, Provenance: prov.provenance, Appendices: prov.appendices}); err != nil {
			return err
		}
	}
	layouts, fields := countLayouts(c)
	_, err = fmt.Fprintf(stdout, "gdvcatalog: wrote %s: %d layouts, %d fields, %d tables, %d lines of business, %d releases, %d header slots\n",
		o.to, layouts, fields, len(data.Tables), len(data.LinesOfBusiness), len(data.Releases), len(data.HeaderSlots))
	return err
}

// addStatement adds the broker statements to the data of the portfolio, if the
// command was given their pages.
func addStatement(o options, data catalog.Data) (catalog.Data, gdvdesc.Description, gdvdesc.Provenance, error) {
	if o.statement == "" {
		return data, gdvdesc.Description{}, gdvdesc.Provenance{}, nil
	}
	desc, err := gdvhtml.ReadStatement(os.DirFS(o.statement))
	if err != nil {
		return catalog.Data{}, gdvdesc.Description{}, gdvdesc.Provenance{}, fmt.Errorf("statement pages in %s: %w", o.statement, err)
	}
	linkPages(&desc)
	sdata, notes, err := gdvdesc.BuildNoted(desc)
	if err != nil {
		return catalog.Data{}, gdvdesc.Description{}, gdvdesc.Provenance{}, fmt.Errorf("statement pages in %s: %w", o.statement, err)
	}
	out, err := gdvdesc.AddStatement(data, sdata)
	if err != nil {
		return catalog.Data{}, gdvdesc.Description{}, gdvdesc.Provenance{}, fmt.Errorf("statements: %w", err)
	}
	return out, desc, notes, nil
}

// buildRelease reads the pages of one release and builds its catalog data.
func buildRelease(dir string) (gdvdesc.Description, catalog.Data, gdvdesc.Provenance, error) {
	desc, err := gdvhtml.Read(os.DirFS(dir))
	if err != nil {
		return gdvdesc.Description{}, catalog.Data{}, gdvdesc.Provenance{}, fmt.Errorf("pages in %s: %w", dir, err)
	}
	linkPages(&desc)
	data, notes, err := gdvdesc.BuildNoted(desc)
	if err != nil {
		return gdvdesc.Description{}, catalog.Data{}, gdvdesc.Provenance{}, fmt.Errorf("pages in %s: %w", dir, err)
	}
	if _, err := catalog.New(data); err != nil {
		return gdvdesc.Description{}, catalog.Data{}, gdvdesc.Provenance{}, fmt.Errorf("catalog from the pages in %s: %w", dir, err)
	}
	return desc, data, notes, nil
}

// countLayouts counts the layouts and fields the catalog holds, which is what
// Save writes: catalog.New makes one layout of the descriptions of one part that
// two releases give (0220.140 part 2 in 1.5), so the data has more.
func countLayouts(c *catalog.Catalog) (layouts, fields int) {
	for l := range c.Layouts() {
		layouts++
		fields += len(slices.Collect(l.Fields()))
	}
	return layouts, fields
}

// writeCatalog writes the catalog file through a temporary file in the same
// directory, so that a failure leaves neither a partial file nor an old one
// replaced.
func writeCatalog(path string, c *catalog.Catalog) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return fmt.Errorf("output: %w", err)
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tmp.Name())
		}
	}()
	if err = c.Save(tmp); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("writing %s: %w", path, err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	if err = os.Chmod(tmp.Name(), 0o644); err != nil { //nolint:gosec // a catalog file is no secret
		return fmt.Errorf("writing %s: %w", path, err)
	}
	if err = os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}

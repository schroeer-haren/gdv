// SPDX-License-Identifier: MIT

// Command gdvfixtures makes the invented GDV files of testdata/fixtures from the built-in description.
//
//	gdvfixtures [-out dir] [-check | -words]
//
// Without -check it replaces the fixtures in the folder and writes their manifest. With -check it
// changes nothing: it compares the files with the manifest and with what the generator makes from
// the description, and says which files differ. Everything in the files is invented by
// internal/fixture; the command reads nothing and downloads nothing.
//
// Exit status: 0 success, 1 failure (files that differ, output not writable), 2 wrong usage.
// Messages name files, never their content.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/internal/fixture"
)

const usage = `Usage: gdvfixtures [-out <dir>] [-check | -words]

  -out <dir>  the folder of the fixtures (default testdata/fixtures)
  -check      compare, change nothing; exit status 1 if the files are not what the generator makes
  -words      print every word the generator can make, one per line (scripts/fixture-words.txt)
`

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// run is main with its streams passed in, so that tests can call it.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gdvfixtures", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	out := fs.String("out", filepath.Join("testdata", "fixtures"), "")
	check := fs.Bool("check", false, "")
	words := fs.Bool("words", false, "")
	switch err := fs.Parse(args); {
	case errors.Is(err, flag.ErrHelp):
		_, _ = io.WriteString(stdout, usage)
		return 0
	case err != nil || fs.NArg() != 0:
		_, _ = fmt.Fprintf(stderr, "gdvfixtures: wrong usage\n%s", usage)
		return 2
	}
	if *words {
		_, _ = io.WriteString(stdout, strings.Join(fixture.Words(), "\n")+"\n")
		return 0
	}
	cat, err := catalog.Default()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gdvfixtures: %v\n", err)
		return 1
	}
	generate := func(c *catalog.Catalog) ([]fixture.File, error) { return (&fixture.Gen{Cat: c}).All() }
	if *check {
		if _, err := fixture.Verify(*out, cat, generate); err != nil {
			_, _ = fmt.Fprintf(stderr, "gdvfixtures: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintln(stdout, "gdvfixtures: the fixtures are what the generator makes")
		return 0
	}
	files, err := generate(cat)
	if err == nil {
		var hash string
		if hash, err = fixture.CatalogHash(cat); err == nil {
			err = fixture.Write(*out, hash, files)
		}
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gdvfixtures: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "gdvfixtures: %d files written to %s\n", len(files), *out)
	return 0
}

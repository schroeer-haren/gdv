// SPDX-License-Identifier: MIT

// Command gdvcheck checks GDV files and reports every deviation without showing content.
//
//	gdvcheck [-catalog file] [-encoding latin1|latin9|cp850|cp437|windows1252|utf8] [-format text|json] [-strict] [-info] [-all] [file|-]...
//
// A finding names the file, the line, the severity, the rule, the record type, the part and the field (a name of
// the catalog), never a byte of the file. Without a file, or with "-", it reads standard input. The character set
// is never guessed: the default is ISO-8859-1; utf8 reads a file that a program saved as UTF-8 back as the ISO-8859-1 bytes it was (the whole file is read into memory).
//
// Exit status: 0 if no finding is an error (with -strict: no warning either), 1 if there is one, 2 for wrong
// usage or if the catalog or a file cannot be read (also in the middle of a file, after the findings read so
// far are printed); 2 wins over 1. One unreadable file does not stop the others. Messages name paths, never
// content.
//
// Findings are printed per file in the order of the lines; at most 100 of a rule per file are printed (an EBCDIC
// file has one finding per record), -all prints every one. Findings of severity info are printed only with
// -info. The summary counts every finding, also those not printed.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/check"
	"github.com/schroeer-haren/gdv/internal/latin1"
)

const usage = `Usage:
  gdvcheck [-catalog <file>] [-encoding <set>] [-format text|json] [-strict] [-info] [-all] [<file>|-]...

  -catalog <file>  a catalog file of your own (advanced; without it the description built into the library is used)
  -encoding <set>  latin1 (default), latin9, cp850, cp437, windows1252 or utf8: the file's character set, never guessed;
                   utf8 is a file that was saved as UTF-8 and is read back as the bytes it was (all of it in memory)
  -format <f>      text (default) or json (one object per finding, then one summary object)
  -strict          warnings fail too (exit 1)
  -info            print findings of severity info too
  -all             print every finding, not at most 100 per rule and file
  Without a file, or with -, standard input is read.
`

// maxPerRule is how many findings of one rule are printed per file, unless -all.
const maxPerRule = 100

const stdinName = "<stdin>"

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }

// options is what the command line says.
type options struct {
	catalogPath string
	encoding    gdv.Encoding
	utf8        bool // the file is UTF-8: read it back as the ISO-8859-1 bytes it was
	json        bool
	strict      bool
	info        bool
	all         bool
	files       []string
}

// run is main with its environment passed in, so that tests can call it.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		_, _ = io.WriteString(stdout, usage)
		return 0
	case err != nil:
		_, _ = fmt.Fprintf(stderr, "gdvcheck: wrong usage: %v\n%s", err, usage)
		return 2
	}
	cat, err := loadCatalog(opts.catalogPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gdvcheck: %v\n", err)
		return 2
	}
	return execute(opts, cat, stdin, stdout, stderr)
}

// execute checks the files of the options with a catalog that is loaded.
func execute(opts options, cat *catalog.Catalog, stdin io.Reader, stdout, stderr io.Writer) int {
	rep := newReport(opts, stdout)
	unreadable := false
	for _, name := range opts.files {
		rep.files++
		if err := checkOne(name, opts, cat, stdin, rep); err != nil {
			rep.unreadable++
			_, _ = fmt.Fprintf(stderr, "gdvcheck: %s: %v\n", displayName(name), err)
			unreadable = true
		}
	}
	if err := rep.summary(); err != nil {
		_, _ = fmt.Fprintf(stderr, "gdvcheck: %v\n", err)
		return 2
	}
	switch {
	case unreadable:
		return 2
	case rep.counts[check.Error] > 0 || (opts.strict && rep.counts[check.Warning] > 0):
		return 1
	}
	return 0
}

var encodings = map[string]gdv.Encoding{
	"latin1": gdv.Latin1, "latin9": gdv.Latin9, "cp850": gdv.CP850, "cp437": gdv.CP437, "windows1252": gdv.Windows1252,
}

func parseArgs(args []string) (options, error) {
	var o options
	var format, encoding string
	fs := flag.NewFlagSet("gdvcheck", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&o.catalogPath, "catalog", "", "")
	fs.StringVar(&encoding, "encoding", "latin1", "")
	fs.StringVar(&format, "format", "text", "")
	fs.BoolVar(&o.strict, "strict", false, "")
	fs.BoolVar(&o.info, "info", false, "")
	fs.BoolVar(&o.all, "all", false, "")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	enc, ok := encodings[encoding]
	switch {
	case encoding == "utf8":
		o.utf8 = true
	case !ok:
		return o, errors.New("unknown -encoding")
	}
	o.encoding = enc
	if !slices.Contains([]string{"text", "json"}, format) {
		return o, errors.New("unknown -format")
	}
	o.json = format == "json"
	o.files = fs.Args()
	if len(o.files) == 0 {
		o.files = []string{"-"}
	}
	return o, nil
}

// loadCatalog returns the description to check against: the one built into the library, or the catalog file
// at path (an advanced option). An error names the path and, for a file that is no catalog, nothing of what it holds.
func loadCatalog(path string) (*catalog.Catalog, error) {
	if path == "" {
		return catalog.Default()
	}
	f, err := os.Open(path) //nolint:gosec // the path is the command line argument
	if err != nil {
		return nil, fmt.Errorf("no catalog (-catalog): %w", err)
	}
	defer func() { _ = f.Close() }()
	c, err := catalog.Load(f)
	if err != nil {
		return nil, fmt.Errorf("%s is no catalog of this version", path)
	}
	return c, nil
}

func displayName(name string) string {
	if name == "-" {
		return stdinName
	}
	return name
}

// checkOne checks one file or standard input and hands its findings to the report. The error is that of opening
// or reading it.
func checkOne(name string, o options, cat *catalog.Catalog, stdin io.Reader, rep *report) error {
	r := stdin
	if name != "-" {
		f, err := os.Open(name) //nolint:gosec // the path is the command line argument
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		r = f
	}
	rep.startFile(displayName(name))
	if o.utf8 {
		data, err := io.ReadAll(r)
		if err != nil {
			return err
		}
		r = bytes.NewReader(latin1.FromUTF8(data))
	}
	for f, err := range check.File(r, gdv.WithCatalog(cat), gdv.WithEncoding(o.encoding)) {
		if err != nil {
			return err
		}
		if err := rep.add(f); err != nil {
			return err
		}
	}
	return nil
}

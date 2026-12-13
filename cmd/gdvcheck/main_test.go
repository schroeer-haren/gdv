// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/schroeer-haren/gdv/catalog"
)

const recordLen = 256

// The records are put together byte by byte from the positions of the description, never by the code under test.
func line(recordType string, number byte, at map[int]string) string {
	b := []byte(strings.Repeat(" ", recordLen))
	copy(b, recordType)
	if recordType != "0001" && recordType != "9999" {
		copy(b[13:], "POLICY1")
	}
	for pos, s := range at {
		copy(b[pos-1:], s)
	}
	if number != 0 {
		b[recordLen-1] = number
	}
	return string(b)
}

func file(lines ...string) string { return strings.Join(lines, "\n") + "\n" }

func good() string {
	return line("0200", '1', map[int]string{50: "00001234", 58: "+", 60: "01012024", 70: "A "})
}

// bad has a number that is none (an error), a date with blanks inside (a warning) and a key the table lacks (a warning).
func bad() string {
	return line("0200", '1', map[int]string{50: "0000x234", 60: "0101    ", 70: "Z "})
}

func trailer(n int) string { return line("9999", 0, map[int]string{5: fmt.Sprintf("%010d", n)}) }

// pkg is a package of the records.
func pkg(records ...string) string {
	return file(append(append([]string{line("0001", '1', nil)}, records...), trailer(len(records)))...)
}

// dataDir writes the toy catalog into a folder and returns the environment that finds it.
func dataDir(t *testing.T) func(string) string {
	t.Helper()
	signs := catalog.TableData{Name: "signs", Entries: []catalog.Entry{{Key: "+", Text: "plus"}, {Key: "-", Text: "minus"}}}
	keys := catalog.TableData{Name: "keys", Entries: []catalog.Entry{{Key: "A", Text: "a"}, {Key: "B", Text: "b"}}}
	c, err := catalog.New(catalog.Data{
		Tables: []catalog.TableData{signs, keys},
		Layouts: []catalog.LayoutData{
			{RecordType: "0001", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Satzart", Pos: 1, Len: 4, Kind: catalog.Numeric}}},
			{RecordType: "9999", Part: "1", PartPos: catalog.NoPartNumber, Fields: []catalog.Field{{Name: "Anzahl", Pos: 5, Len: 10, Kind: catalog.Numeric}}},
			{RecordType: "0200", Part: "1", PartPos: 256, Fields: []catalog.Field{
				{Name: "Betrag", Pos: 50, Len: 8, Kind: catalog.Numeric, Decimals: 2},
				{Name: "Vorzeichen", Pos: 58, Len: 1, Table: "signs"},
				{Name: "Beginn", Pos: 60, Len: 8, Kind: catalog.Date},
				{Name: "Schlüssel", Pos: 70, Len: 2, Table: "keys"},
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var buf bytes.Buffer
	if err := c.Save(&buf); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog.gdv"), buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return func(k string) string {
		if k == "GDV_DATA" {
			return dir
		}
		return ""
	}
}

func write(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func runWith(t *testing.T, getenv func(string) string, stdin io.Reader, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	if stdin == nil {
		stdin = strings.NewReader("")
	}
	if dir := getenv("GDV_DATA"); dir != "" { // the tests keep a toy catalog in a folder: it is the -catalog of the run
		args = append([]string{"-catalog", filepath.Join(dir, "catalog.gdv")}, args...)
	}
	code = run(args, stdin, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestRunWrongUsageIsExitTwo(t *testing.T) {
	t.Parallel()
	env := dataDir(t)
	if code, stdout, _ := runWith(t, env, nil, "-h"); code != 0 || !strings.Contains(stdout, "Usage") {
		t.Errorf("-h: %d, %q", code, stdout)
	}
	for _, args := range [][]string{{"-nope"}, {"-format", "xml"}, {"-encoding", "ebcdic"}, {"-catalog"}} {
		if code, _, stderr := runWith(t, env, nil, args...); code != 2 || !strings.Contains(stderr, "wrong usage") {
			t.Errorf("%v: %d, %q", args, code, stderr)
		}
	}
}

func TestRunExitCodes(t *testing.T) {
	t.Parallel()
	env := dataDir(t)
	okFile := write(t, "ok.gdv", pkg(good()))
	warnFile := write(t, "warn.gdv", pkg(line("0200", '1', map[int]string{50: "00001234", 58: "+", 60: "0101    ", 70: "A "})))
	errFile := write(t, "err.gdv", pkg(bad()))
	for _, row := range []struct {
		name string
		args []string
		want int
	}{
		{"nothing wrong", []string{okFile}, 0},
		{"warnings only", []string{warnFile}, 0},
		{"warnings only, strict", []string{"-strict", warnFile}, 1},
		{"an error", []string{errFile}, 1},
		{"a file that is not there", []string{filepath.Join(t.TempDir(), "gone.gdv")}, 2},
		{"2 wins over 1, and the other files are checked", []string{errFile, filepath.Join(t.TempDir(), "gone.gdv"), okFile}, 2},
		{"info is no failure, even strict", []string{"-strict", "-info", okFile}, 0},
	} {
		code, _, stderr := runWith(t, env, nil, row.args...)
		if code != row.want {
			t.Errorf("%s: exit %d, want %d (stderr %q)", row.name, code, row.want, stderr)
		}
	}
	// the message of an unreadable file names the path and nothing else
	gone := filepath.Join(t.TempDir(), "gone.gdv")
	_, stdout, stderr := runWith(t, env, nil, errFile, gone)
	if !strings.Contains(stderr, gone) || !strings.Contains(stdout, "NumberInvalid") {
		t.Errorf("stderr %q does not name %s, or the other file was not checked (stdout %q)", stderr, gone, stdout)
	}
}

func TestRunWithoutAUsableCatalogIsExitTwo(t *testing.T) {
	t.Parallel()
	empty := t.TempDir()
	envOf := func(dir string) func(string) string {
		return func(k string) string {
			if k == "GDV_DATA" {
				return dir
			}
			return ""
		}
	}
	f := write(t, "f.gdv", pkg(good()))
	code, _, stderr := runWith(t, envOf(empty), nil, f)
	if code != 2 || !strings.Contains(stderr, filepath.Join(empty, "catalog.gdv")) {
		t.Errorf("no catalog: %d, %q", code, stderr)
	}
	broken := t.TempDir()
	if err := os.WriteFile(filepath.Join(broken, "catalog.gdv"), []byte("not a catalog"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := runWith(t, envOf(broken), nil, f); code != 2 || strings.Contains(stderr, "not a catalog") {
		t.Errorf("broken catalog: %d, %q", code, stderr)
	}
	// -catalog names a file of its own
	envWith := dataDir(t)
	path := filepath.Join(envWith("GDV_DATA"), "catalog.gdv")
	if code, _, stderr := runWith(t, envOf(empty), nil, "-catalog", path, f); code != 0 {
		t.Errorf("-catalog: %d, %q", code, stderr)
	}
}

func TestRunTextOutput(t *testing.T) {
	t.Parallel()
	env := dataDir(t)
	p := write(t, "err.gdv", pkg(bad()))
	code, stdout, stderr := runWith(t, env, nil, p)
	if code != 1 || stderr != "" {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	want := p + `:2: error NumberInvalid 0200 part 1 field "Betrag" pos 50 len 8
` + p + `:2: warning DateBlankPadded 0200 part 1 field "Beginn" pos 60 len 8
` + p + `:2: warning KeyUnknown 0200 part 1 field "Schlüssel" pos 70 len 2
summary: 1 files, 3 findings (1 errors, 2 warnings, 0 infos)
  NumberInvalid error 1
  DateBlankPadded warning 1
  KeyUnknown warning 1
`
	if stdout != want {
		t.Errorf("text output\n got %q\nwant %q", stdout, want)
	}
}

func TestRunJSONOutput(t *testing.T) {
	t.Parallel()
	env := dataDir(t)
	p := write(t, "err.gdv", pkg(bad()))
	code, stdout, _ := runWith(t, env, nil, "-format", "json", p)
	if code != 1 {
		t.Fatalf("exit %d", code)
	}
	q := fmt.Sprintf("%q", p)
	want := `{"file":` + q + `,"line":2,"severity":"error","rule":"NumberInvalid","recordType":"0200","part":"1","field":"Betrag","pos":50,"len":8,"guessed":false}
{"file":` + q + `,"line":2,"severity":"warning","rule":"DateBlankPadded","recordType":"0200","part":"1","field":"Beginn","pos":60,"len":8,"guessed":false}
{"file":` + q + `,"line":2,"severity":"warning","rule":"KeyUnknown","recordType":"0200","part":"1","field":"Schlüssel","pos":70,"len":2,"guessed":false}
{"summary":{"files":1,"unreadable":0,"findings":3,"errors":1,"warnings":2,"infos":0,"rules":[{"rule":"NumberInvalid","severity":"error","count":1,"shown":1},{"rule":"DateBlankPadded","severity":"warning","count":1,"shown":1},{"rule":"KeyUnknown","severity":"warning","count":1,"shown":1}]}}
`
	if stdout != want {
		t.Errorf("json output\n got %s\nwant %s", stdout, want)
	}
}

// Info findings are counted, and shown only with -info; a finding without a record has no line and no type.
func TestRunInfoAndPackageFindings(t *testing.T) {
	t.Parallel()
	env := dataDir(t)
	blank := line("0200", '1', map[int]string{50: "        ", 60: "01012024", 70: "A "}) // a number of blanks: info
	p := write(t, "info.gdv", file(line("0001", '1', nil), blank))                       // no trailer: error without a line of its own... at the last record
	_, stdout, _ := runWith(t, env, nil, p)
	if strings.Contains(stdout, "NumberBlank") && !strings.Contains(stdout, "(not shown") {
		t.Errorf("info shown without -info:\n%s", stdout)
	}
	if !strings.Contains(stdout, "NumberBlank info 1 (not shown, use -info)") || !strings.Contains(stdout, "MissingTrailer error 1") {
		t.Errorf("summary lacks the hidden info or the package finding:\n%s", stdout)
	}
	_, stdout, _ = runWith(t, env, nil, "-info", p)
	if !strings.Contains(stdout, p+`:2: info NumberBlank 0200 part 1 field "Betrag" pos 50 len 8`+"\n") {
		t.Errorf("-info does not show the info:\n%s", stdout)
	}
	// a package finding with no record to point at has no line
	_, stdout, _ = runWith(t, env, nil, write(t, "empty.gdv", file(trailer(0))))
	if !strings.Contains(stdout, " error MissingHeader") || strings.Contains(stdout, ":0:") {
		t.Errorf("a finding without a line:\n%s", stdout)
	}
}

// At most 100 findings of a rule are printed for a file, the summary counts all; -all prints all.
func TestRunCapsFindingsPerRuleAndFile(t *testing.T) {
	t.Parallel()
	env := dataDir(t)
	var records []string
	for range 130 {
		records = append(records, line("0200", '1', map[int]string{50: "0000x234", 60: "01012024", 70: "A "}))
	}
	p := write(t, "many.gdv", pkg(records...))
	count := func(out string) int { return strings.Count(out, "error NumberInvalid 0200") }
	_, stdout, _ := runWith(t, env, nil, p)
	if n := count(stdout); n != 100 || !strings.Contains(stdout, "NumberInvalid error 130 (100 shown, use -all)") {
		t.Errorf("capped: %d printed\n%s", n, stdout[max(0, len(stdout)-200):])
	}
	_, stdout, _ = runWith(t, env, nil, "-all", p)
	if n := count(stdout); n != 130 || strings.Contains(stdout, "use -all") {
		t.Errorf("-all: %d printed", n)
	}
	// the cap is per file: two files print 100 each
	_, stdout, _ = runWith(t, env, nil, p, p)
	if n := count(stdout); n != 200 {
		t.Errorf("two files: %d printed, want 200", n)
	}
	_, stdout, _ = runWith(t, env, nil, "-format", "json", p)
	if n := strings.Count(stdout, `"rule":"NumberInvalid"`) - 1; n != 100 || !strings.Contains(stdout, `"count":130,"shown":100`) {
		t.Errorf("json capped: %d", n)
	}
}

func TestRunReadsStandardInputWithoutFilesOrWithADash(t *testing.T) {
	t.Parallel()
	env := dataDir(t)
	content := pkg(bad())
	for _, args := range [][]string{nil, {"-"}, {"-strict", "-"}} {
		code, stdout, _ := runWith(t, env, strings.NewReader(content), args...)
		if code != 1 || !strings.Contains(stdout, "<stdin>:2: error NumberInvalid") {
			t.Errorf("%v: %d\n%s", args, code, stdout)
		}
	}
}

// A read error in the middle is exit 2 after the findings so far are printed, and its message names the file.
func TestRunReadErrorInTheMiddleIsExitTwoAfterTheFindings(t *testing.T) {
	t.Parallel()
	env := dataDir(t)
	boom := errors.New("disk gone")
	r := io.MultiReader(strings.NewReader(file(line("0001", '1', nil), bad())), iotest.ErrReader(boom))
	code, stdout, stderr := runWith(t, env, r)
	if code != 2 || !strings.Contains(stdout, "NumberInvalid") || !strings.Contains(stderr, "<stdin>") || !strings.Contains(stderr, "disk gone") {
		t.Errorf("exit %d\nstdout %q\nstderr %q", code, stdout, stderr)
	}
}

// Relative and absolute paths are printed as given.
func TestRunPrintsPathsAsGiven(t *testing.T) {
	env := dataDir(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "x.gdv"), []byte(pkg(bad())), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	for _, name := range []string{"x.gdv", "./x.gdv", filepath.Join(dir, "x.gdv"), "."} {
		_, stdout, stderr := runWith(t, env, nil, name)
		if name == "." {
			if !strings.Contains(stderr, ".") { // a folder cannot be read
				t.Errorf("a folder: stderr %q", stderr)
			}
			continue
		}
		if !strings.HasPrefix(stdout, name+":2: error NumberInvalid") {
			t.Errorf("%s: %q", name, stdout)
		}
	}
}

func TestRunTakesTheEncoding(t *testing.T) {
	t.Parallel()
	env := dataDir(t)
	cp850 := line("0200", '1', map[int]string{50: "00001234", 58: "+", 60: "01012024", 70: "A ", 100: "M\x81ller"})
	p := write(t, "cp.gdv", pkg(cp850))
	_, stdout, _ := runWith(t, env, nil, p)
	if !strings.Contains(stdout, "warning SuspectCharacters") {
		t.Errorf("as ISO-8859-1:\n%s", stdout)
	}
	for _, name := range []string{"cp850", "cp437", "latin9", "windows1252", "latin1"} {
		if code, _, stderr := runWith(t, env, nil, "-encoding", name, p); code == 2 {
			t.Errorf("-encoding %s: %q", name, stderr)
		}
	}
	_, stdout, _ = runWith(t, env, nil, "-encoding", "cp850", p)
	if strings.Contains(stdout, "SuspectCharacters") {
		t.Errorf("as CP850:\n%s", stdout)
	}
}

// A file that a program saved as UTF-8 has records longer than 256 bytes; -encoding utf8 reads it as the bytes it
// was before, so it is checked like any other.
func TestRunTakesUTF8Files(t *testing.T) {
	t.Parallel()
	env := dataDir(t)
	latin := line("0200", '1', map[int]string{50: "00001234", 58: "+", 60: "01012024", 70: "A ", 100: "M\xfcller"}) // 256 bytes
	var utf strings.Builder
	for _, c := range []byte(latin) { // the same text saved as UTF-8: the umlaut takes two bytes
		utf.WriteRune(rune(c))
	}
	p := write(t, "utf8.gdv", pkg(utf.String()))
	code, stdout, _ := runWith(t, env, nil, p)
	if code != 1 || !strings.Contains(stdout, "error RecordTooLong") {
		t.Errorf("as ISO-8859-1: exit %d\n%s", code, stdout)
	}
	code, stdout, stderr := runWith(t, env, nil, "-strict", "-encoding", "utf8", p)
	if code != 0 || strings.Contains(stdout, "RecordTooLong") {
		t.Errorf("as UTF-8: exit %d\n%s%s", code, stdout, stderr)
	}
	if code, _, stderr := runWith(t, env, nil, "-encoding", "utf8", "-"); code != 0 {
		t.Errorf("empty input as UTF-8: %d, %q", code, stderr)
	}
}

// The summary says how many files could not be read: a run that skipped one must not look complete.
func TestRunSummaryCountsUnreadableFiles(t *testing.T) {
	t.Parallel()
	env := dataDir(t)
	ok := write(t, "ok.gdv", pkg(good()))
	gone := filepath.Join(t.TempDir(), "gone.gdv")
	_, stdout, _ := runWith(t, env, nil, ok, gone)
	if !strings.Contains(stdout, "summary: 2 files, 1 unreadable, 0 findings") {
		t.Errorf("text summary:\n%s", stdout)
	}
	_, stdout, _ = runWith(t, env, nil, "-format", "json", ok, gone)
	if !strings.Contains(stdout, `"files":2,"unreadable":1,"findings":0`) {
		t.Errorf("json summary:\n%s", stdout)
	}
}

// An empty file is a finding of its own: a transfer that was cut before the first byte must not pass.
func TestRunEmptyFileIsAWarning(t *testing.T) {
	t.Parallel()
	env := dataDir(t)
	empty := write(t, "empty.gdv", "")
	code, stdout, _ := runWith(t, env, nil, empty)
	if code != 0 || !strings.Contains(stdout, empty+": warning FileEmpty\n") {
		t.Errorf("exit %d\n%s", code, stdout)
	}
	if code, _, _ := runWith(t, env, nil, "-strict", empty); code != 1 {
		t.Errorf("-strict: exit %d, want 1", code)
	}
}

// Nobody has to name a catalog: without -catalog the description built into the library is used, so a file
// of the repository is checked against all of it (the fields of its records are known, the exit status says no error).
func TestRunWithoutACatalogUsesTheBuiltInDescription(t *testing.T) {
	t.Parallel()
	none := func(string) string { return "" }
	code, stdout, stderr := runWith(t, none, nil, "-strict", "../../testdata/fixtures/common.gdv")
	if code != 0 || stderr != "" || !strings.Contains(stdout, "summary: 1 files") {
		t.Errorf("exit %d, stderr %q, stdout %q", code, stderr, stdout)
	}
}

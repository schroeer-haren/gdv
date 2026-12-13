// SPDX-License-Identifier: MIT

package main

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/schroeer-haren/gdv/internal/leakscan"
)

// canary is a text that occurs nowhere else: not in the catalog, not in the output vocabulary, not in a path.
const canary = "ZQXJ"

// canaryRecord fills every byte of a record of 0200 part 1 with the canary, except the type and the part number,
// so every field of the layout holds it: the numbers and the date are invalid, the key is not in the table.
func canaryRecord() string {
	b := []byte(strings.Repeat(canary, recordLen/len(canary)+1)[:recordLen])
	copy(b, "0200")
	b[recordLen-1] = '1'
	return string(b)
}

// Whatever a file holds, no output of the command contains it: the findings of both formats, the summary, and
// the messages of every error path.
func TestRunNeverPrintsWhatTheFileHolds(t *testing.T) {
	t.Parallel()
	env := dataDir(t)
	foreign := strings.Repeat(canary, recordLen/len(canary)+1)[:recordLen] // no record type: the bytes are foreign
	content := file(line("0001", '1', nil), canaryRecord(), canaryRecord()[:100], foreign, trailer(2), canaryRecord()+canaryRecord())
	p := write(t, "canary.gdv", content)
	broken := io.MultiReader(strings.NewReader(content), iotest.ErrReader(errors.New("disk gone")))
	for _, args := range [][]string{
		{p},
		{"-all", "-info", p},
		{"-format", "json", "-all", "-info", p},
		{"-strict", p},
		{"-encoding", "cp850", "-all", "-info", p},
		{"-all", "-info", "-"},
	} {
		var stdin io.Reader
		if args[len(args)-1] == "-" {
			stdin = broken
		}
		code, stdout, stderr := runWith(t, env, stdin, args...)
		if strings.Contains(stdout+stderr, canary) {
			t.Errorf("%v: the output holds the canary:\n%s\n%s", args, stdout, stderr)
		}
		if stdout == "" || code == 0 {
			t.Errorf("%v: exit %d, stdout %q: the canary file must have findings", args, code, stdout)
		}
	}
	// the broken stdin ends in an error: its message is printed and holds no content either
	_, _, stderr := runWith(t, env, io.MultiReader(strings.NewReader(content), iotest.ErrReader(errors.New("disk gone"))))
	if !strings.Contains(stderr, "disk gone") || strings.Contains(stderr, canary) {
		t.Errorf("error path: %q", stderr)
	}
}

// Digits at bytes 1 to 4 are as private as letters: a line that starts with a number is no record type, and no
// output of any format names it.
func TestRunNeverPrintsTheFirstFourDigitsOfAForeignRecord(t *testing.T) {
	t.Parallel()
	env := dataDir(t)
	for _, digits := range []string{"4971", "1985", "0800", "0000"} {
		foreign := digits + strings.Repeat(";x ", recordLen)[:recordLen-4]
		p := write(t, "foreign.gdv", file(foreign, foreign, foreign))
		for _, args := range [][]string{{p}, {"-all", "-info", p}, {"-format", "json", "-all", "-info", p}} {
			code, stdout, stderr := runWith(t, env, nil, args...)
			if code != 1 || stdout == "" {
				t.Errorf("%s %v: exit %d, the file must have errors", digits, args, code)
			}
			if leakscan.Leaked(map[string]bool{digits: true}, stdout+stderr) != 0 {
				t.Errorf("%s %v: the output names the first four bytes:\n%s", digits, args, stdout)
			}
		}
	}
}

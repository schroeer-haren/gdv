// SPDX-License-Identifier: MIT

package catalog_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The description is 3.9 MB of source, and a program that only uses the types of this package (to describe a catalog of
// its own) must not carry it: the data is reachable from Default alone. A program that imports the package and does not
// call Default has none of the generated symbols; one that does has them.
func TestTheDataIsLinkedOnlyIntoProgramsThatCallDefault(t *testing.T) {
	t.Parallel()
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	gomod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	goVersion := ""
	for _, line := range strings.Split(string(gomod), "\n") {
		if v, ok := strings.CutPrefix(line, "go "); ok {
			goVersion = strings.TrimSpace(v)
		}
	}
	gosum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	programs := map[string]struct {
		body    string
		hasData bool
	}{
		"types only": {`package main

import "github.com/schroeer-haren/gdv/catalog"

func main() {
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{RecordType: "0200", Part: "1", PartPos: 256}}})
	if err != nil || c == nil {
		panic("no catalog")
	}
}
`, false},
		// the root package refers to Default from NewReader, NewHeader and NewFileWriter only: a program that uses its other
		// parts (a builder of its own layout, a writer of records it holds, decimals) must not link the description
		"gdv without a reader": {`package main

import (
	"io"

	"github.com/schroeer-haren/gdv"
)

func main() {
	_ = gdv.NewDecimal(12, 2)
	_ = gdv.NewRecordBuilder(nil, gdv.WithEncoding(gdv.CP850))
	_ = gdv.NewWriter(io.Discard)
}
`, false},
		"calls Default": {`package main

import "github.com/schroeer-haren/gdv/catalog"

func main() {
	if c, err := catalog.Default(); err != nil || c == nil {
		panic("no catalog")
	}
}
`, true},
	}
	for name, p := range programs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			files := map[string]string{
				"main.go": p.body, "go.sum": string(gosum),
				"go.mod": "module sizecheck\n\ngo " + goVersion + "\n\nrequire github.com/schroeer-haren/gdv v0.0.0\n\nreplace github.com/schroeer-haren/gdv => " + root + "\n",
			}
			for file, content := range files {
				if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			env := append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")
			bin := filepath.Join(dir, "prog")
			build := exec.Command("go", "build", "-o", bin, ".")
			build.Dir, build.Env = dir, env
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("go build: %v\n%s", err, out)
			}
			nm := exec.Command("go", "tool", "nm", bin)
			nm.Dir, nm.Env = dir, env
			out, err := nm.Output()
			if err != nil {
				t.Fatalf("go tool nm: %v", err)
			}
			// a function of the generated code that only Default reaches
			if has := strings.Contains(string(out), "catalog.layouts0200"); has != p.hasData {
				t.Errorf("symbols of the generated layouts in the binary: %v, want %v", has, p.hasData)
			}
			if info, err := os.Stat(bin); err != nil {
				t.Fatal(err)
			} else if size := info.Size(); !p.hasData && size > 4<<20 {
				t.Errorf("a program of the types only is %d bytes: the data is linked in", size)
			}
		})
	}
}

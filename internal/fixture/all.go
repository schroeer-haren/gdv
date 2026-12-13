// SPDX-License-Identifier: MIT

package fixture

import (
	"cmp"
	"fmt"
	"slices"
)

// maker makes one or more fixtures.
type maker struct {
	name string
	make func() ([]File, error)
}

// makers lists what All makes, in a fixed order: the files of every line, of every older release,
// the single files, the framing files and the broken files.
func (g *Gen) makers(rel release) []maker {
	single := func(name string, f func() (*fileBuilder, []byte, error)) maker {
		return maker{name, func() ([]File, error) {
			_, data, err := f()
			return []File{{Name: name + ".gdv", Data: data}}, err
		}}
	}
	var out []maker
	for _, line := range lineCodes(rel) {
		out = append(out, single("lines/"+line, func() (*fileBuilder, []byte, error) { return g.linesFile(rel, line) }))
	}
	for _, date := range olderReleases {
		out = append(out, single("releases/"+date[:4], func() (*fileBuilder, []byte, error) {
			older, err := g.release(date)
			if err != nil {
				return nil, nil, err
			}
			return g.releaseFile("releases/"+date[:4], older)
		}))
	}
	return append(out,
		single("mixed", g.mixedFile),
		single("application", func() (*fileBuilder, []byte, error) { return g.applicationFile(rel) }),
		single("statement", g.statementFile),
		single("claims-collection", func() (*fileBuilder, []byte, error) { return g.claimsFile(rel) }),
		single("common", func() (*fileBuilder, []byte, error) { return g.commonFile(rel) }),
		single("mime", func() (*fileBuilder, []byte, error) { return g.mimeFile(rel) }),
		single("groups", func() (*fileBuilder, []byte, error) {
			fb, data, _, err := g.groupsFile(rel)
			return fb, data, err
		}),
		maker{"framing", g.framingFiles},
		maker{"broken", g.brokenFiles},
	)
}

// All makes every fixture, sorted by name. The same catalog and salt give the same bytes.
func (g *Gen) All() ([]File, error) {
	rel, err := g.release("")
	if err != nil {
		return nil, err
	}
	var out []File
	for _, m := range g.makers(rel) {
		files, err := m.make()
		if err != nil {
			return nil, fmt.Errorf("fixture: %s: %w", m.name, err)
		}
		out = append(out, files...)
	}
	slices.SortFunc(out, func(a, z File) int { return cmp.Compare(a.Name, z.Name) })
	return out, nil
}

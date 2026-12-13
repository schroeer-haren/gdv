// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/schroeer-haren/gdv/catalog"
)

// ManifestName is the file of hashes next to the fixtures.
const ManifestName = "MANIFEST"

// Errors of Verify; each message names the files that differ, never their content.
var (
	// ErrManifest means the files and the manifest disagree: a file changed, is missing or is extra.
	ErrManifest = errors.New("fixture: the files do not match the manifest")
	// ErrCatalogDiffers means the catalog is not the one the fixtures were made from.
	ErrCatalogDiffers = errors.New("fixture: your catalog differs from the one the fixtures were made from: rebuild it or regenerate")
	// ErrStale means the generator no longer makes these files: run ./dev.sh fixtures and commit.
	ErrStale = errors.New("fixture: the generator makes other files: run ./dev.sh fixtures and commit")
)

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// CatalogHash is the SHA-256 of the catalog saved in its canonical form, unpacked: the compressed bytes depend on the
// version of Go that compressed them, the JSON does not.
func CatalogHash(c *catalog.Catalog) (string, error) {
	var buf bytes.Buffer
	if err := c.Save(&buf); err != nil {
		return "", err
	}
	zr, err := gzip.NewReader(&buf)
	if err != nil {
		return "", err
	}
	raw, err := io.ReadAll(io.LimitReader(zr, catalog.MaxFileSize+1))
	if err != nil {
		return "", err
	}
	return sum(raw), nil
}

// Manifest lists the hash of the catalog and of every file, sorted by name: no content, only hashes.
func Manifest(catalogHash string, files []File) []byte {
	var b strings.Builder
	b.WriteString("catalog " + catalogHash + "\n")
	for _, f := range slices.SortedFunc(slices.Values(files), func(a, z File) int { return strings.Compare(a.Name, z.Name) }) {
		b.WriteString(sum(f.Data) + "  " + f.Name + "\n")
	}
	return []byte(b.String())
}

func isHash(s string) bool {
	if len(s) != sha256.Size*2 {
		return false
	}
	for _, c := range s {
		if !strings.ContainsRune("0123456789abcdef", c) {
			return false
		}
	}
	return true
}

// ParseManifest reads a manifest: the hash of the catalog and the hash of every file by name. It
// refuses what Manifest does not write.
func ParseManifest(text []byte) (catalogHash string, hashes map[string]string, err error) {
	hashes = map[string]string{}
	for line := range strings.SplitSeq(strings.TrimSuffix(string(text), "\n"), "\n") {
		switch hash, name, found := strings.Cut(line, "  "); {
		case strings.HasPrefix(line, "catalog "):
			if catalogHash != "" || !isHash(line[len("catalog "):]) {
				return "", nil, errors.New("fixture: bad catalog line in the manifest")
			}
			catalogHash = line[len("catalog "):]
		case !found || !isHash(hash) || !validName(name) || hashes[name] != "":
			return "", nil, errors.New("fixture: bad line in the manifest")
		default:
			hashes[name] = hash
		}
	}
	if catalogHash == "" {
		return "", nil, errors.New("fixture: no catalog line in the manifest")
	}
	return catalogHash, hashes, nil
}

// validName says whether a name is a relative path of a .gdv file inside the folder.
func validName(name string) bool {
	return strings.HasSuffix(name, ".gdv") && fs.ValidPath(name)
}

// Write replaces the fixtures in a folder: every .gdv file below it that is not in the list is
// removed, the files and the manifest are written.
func Write(dir, catalogHash string, files []File) error {
	if err := removeFixtures(dir); err != nil {
		return err
	}
	for _, f := range files {
		p := filepath.Join(dir, filepath.FromSlash(f.Name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			return err
		}
		if err := os.WriteFile(p, f.Data, 0o600); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(dir, ManifestName), Manifest(catalogHash, files), 0o600)
}

// removeFixtures deletes the .gdv files below a folder.
func removeFixtures(dir string) error {
	names, err := listFixtures(dir)
	if err != nil {
		return err
	}
	for _, name := range names {
		if err := os.Remove(filepath.Join(dir, filepath.FromSlash(name))); err != nil {
			return err
		}
	}
	return nil
}

// listFixtures returns the slash-separated names of the .gdv files below a folder, sorted.
func listFixtures(dir string) ([]string, error) {
	var names []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && p == dir {
				return nil
			}
			return err
		}
		if !d.IsDir() && strings.HasSuffix(p, ".gdv") {
			rel, err := filepath.Rel(dir, p)
			if err != nil {
				return err
			}
			names = append(names, filepath.ToSlash(rel))
		}
		return nil
	})
	slices.Sort(names)
	return names, err
}

// Outcome says how far Verify could check.
type Outcome int

const (
	// Regenerated means the catalog was present and the same, and the generator made the same bytes.
	Regenerated Outcome = iota + 1
	// Skipped means there was no catalog: only the files and the manifest were compared.
	Skipped
)

// Generate makes the fixtures of a catalog.
type Generate func(*catalog.Catalog) ([]File, error)

// Verify checks a folder of fixtures. The files must match the manifest. With a catalog (nil if
// there is none), its hash must be the manifest's, and the generator must make the same bytes; a
// failure says which files differ. Without one, regeneration is skipped, and the caller decides
// whether that is an error.
func Verify(dir string, cat *catalog.Catalog, generate Generate) (Outcome, error) {
	text, err := os.ReadFile(filepath.Join(dir, ManifestName)) //nolint:gosec // the folder is the caller's
	if err != nil {
		return 0, err
	}
	want, hashes, err := ParseManifest(text)
	if err != nil {
		return 0, err
	}
	if err := checkAgainstManifest(dir, hashes); err != nil {
		return 0, err
	}
	if cat == nil {
		return Skipped, nil
	}
	got, err := CatalogHash(cat)
	if err != nil {
		return 0, err
	}
	if got != want {
		return 0, ErrCatalogDiffers
	}
	files, err := generate(cat)
	if err != nil {
		return 0, err
	}
	var stale []string
	for _, f := range files {
		if hashes[f.Name] != sum(f.Data) {
			stale = append(stale, f.Name)
		}
	}
	if len(files) != len(hashes) && len(stale) == 0 {
		stale = append(stale, fmt.Sprintf("(%d files made, %d in the manifest)", len(files), len(hashes)))
	}
	if len(stale) > 0 {
		return 0, fmt.Errorf("%w: %s", ErrStale, strings.Join(stale, ", "))
	}
	return Regenerated, nil
}

// checkAgainstManifest compares the files of the folder with the manifest.
func checkAgainstManifest(dir string, hashes map[string]string) error {
	names, err := listFixtures(dir)
	if err != nil {
		return err
	}
	var bad []string
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name))) //nolint:gosec // a file of the folder the caller named
		if err != nil {
			return err
		}
		if hashes[name] != sum(data) {
			bad = append(bad, name)
		}
	}
	for name := range hashes {
		if !slices.Contains(names, name) {
			bad = append(bad, name+" (missing)")
		}
	}
	slices.Sort(bad)
	if len(bad) > 0 {
		return fmt.Errorf("%w: %s", ErrManifest, strings.Join(bad, ", "))
	}
	return nil
}

// SPDX-License-Identifier: MIT

package leakscan

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Vocabulary is every word the checker's own output uses: severities, rules and the words of its lines.
var Vocabulary = strings.Fields(`error warning info summary files findings errors warnings infos rules count shown guessed
	recordType part field pos len line file severity rule use layout not shown
	RecordTooShort RecordTooLong SuspectCharacters LineCut LayoutAmbiguous NumberEmpty DiscriminatorMismatch FallbackUsed
	RecordUnknown VersionUnknown RecordTypeInvalid MissingHeader MissingTrailer PolicyNumberEmpty ContractAmbiguous
	TransactionUnclosed TransactionTrailerWithoutHead HeaderPartWithoutHeader InsurerMismatch TypeUndescribed
	TrailerCountMismatch NumberInvalid NumberLeftAligned NumberBlank NumberBlankPadded DateInvalid DateBlank
	DateBlankPadded SignInvalid KeyUnknown KeyZero`)

// Need reads a file of the cache or of the repository: a visible skip without it, a failure with GDV_REQUIRE=1.
func Need(tb testing.TB, path string) []byte {
	tb.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // a path of the cache or of the repository
	if err != nil {
		if os.Getenv("GDV_REQUIRE") == "1" {
			tb.Fatalf("%v, and GDV_REQUIRE=1", err)
		}
		tb.Skipf("%v (./dev.sh catalog, catalog-build)", err)
	}
	return data
}

// minThirdParty is how many third-party files the manifest must name: fewer would make a scan prove little.
const minThirdParty = 30

// Corpus returns the paths of the files that no output may quote: the fixtures below repo/testdata/fixtures, the
// two sample files of the GDV and the third-party files of the manifest repo/scripts/sources.tsv, the last two
// from the cache folder.
func Corpus(tb testing.TB, repo, cache string) []string {
	tb.Helper()
	var paths []string
	err := filepath.WalkDir(filepath.Join(repo, "testdata", "fixtures"), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".gdv") {
			paths = append(paths, p)
		}
		return err
	})
	if err != nil {
		tb.Fatal(err)
	}
	for _, name := range []string{"musterdatei_041222.txt", "musterdatei_kfzantrag.txt"} {
		p := filepath.Join(cache, "source", name)
		Need(tb, p)
		paths = append(paths, p)
	}
	third := 0
	for row := range strings.SplitSeq(string(Need(tb, filepath.Join(repo, "scripts", "sources.tsv"))), "\n") {
		f := strings.Split(row, "\t")
		if strings.HasPrefix(row, "#") || len(f) != 5 || f[3] != "third-party" {
			continue
		}
		p := filepath.Join(cache, f[2])
		Need(tb, p)
		paths = append(paths, p)
		third++
	}
	if third < minThirdParty {
		tb.Fatalf("%d third-party files in the manifest: the scan would prove little", third)
	}
	return paths
}

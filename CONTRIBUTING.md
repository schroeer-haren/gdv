# Contributing

Thank you for helping. Questions, bug reports (with an invented file, never real data) and pull requests are welcome. This
document is also the full version of what [CLAUDE.md](CLAUDE.md) says in short for AI coding tools.

## Setup

```bash
./dev.sh install   # Go, golangci-lint, govulncheck, gremlins, shellcheck into ~/.local/gdv-tools (no sudo); enables the git hooks
./dev.sh catalog   # downloads the public GDV pages and the test files of other projects into ~/.cache/gdv (never into the repo)
./dev.sh help      # all commands
```

The versions of the tools are in `scripts/tools.env`. The library itself needs Go 1.26 (`go.mod`); the tools of `./dev.sh` pin
the Go version of their runs. Only the tests that read the cache need `./dev.sh catalog`; the rest runs on a fresh clone, and
tests that need the cache say so when they are skipped.

## Working method

- **Test first:** a failing test for one behavior, then the least code that passes, then refactor. Every change comes with tests; a
  bug fix with a test that fails without the fix. Tests use the public API, are deterministic, check behavior, and derive
  expected values independently of the code under test. A test must fail when the behavior it protects breaks; no tests of
  getters, no near-duplicates (use table rows).
- **Coverage** is a floor, not a goal: per package at least the value of `scripts/coverage-threshold.txt`. `./dev.sh mutation
  [package]` shows whether paths are really checked.
- **Fuzzing:** parsers and readers get a fuzz target (`FuzzXxx`); `./dev.sh fuzz` runs all of them.
- **Clean Go:** [Effective Go](https://go.dev/doc/effective_go), [Code Review Comments](https://go.dev/wiki/CodeReviewComments),
  small public API, `internal/` for the rest, errors wrapped with `%w`, no global state, no panics on foreign input, no
  unexplained numbers (name byte positions), every exported name documented, public behavior with a runnable `Example`. Every Go
  file starts with `// SPDX-License-Identifier: MIT`. New dependencies need a stated reason.
- **Lossless and private:** no byte and no record disappears (what is not understood becomes an issue); amounts are exact, never
  `float64`; errors, issues and findings name line, record type and field, never content.
- **Edge cases are the point:** every oddity of the format that you find gets an entry in `docs/edge-cases.md` with its public
  evidence and a test, in the same change. A claim about the format needs an independent source (the public pages, a second
  release, a real file you may talk about in counts only), never just your own reading of one source.
- **Public API:** from v1 an exported name does not change or disappear within the major version. Put new things in `internal/`
  until they are needed by users.

## Checking

```bash
./dev.sh check            # format, go mod tidy, no internal words, tests named in the docs, vet, lint, race tests, coverage, fuzz seeds, shell tests
./dev.sh check --wait=60  # waits up to 60 minutes for another run to finish (one full run at a time)
```

`./dev.sh check` must be green before a change is merged. `./dev.sh test ./... -run <name>` runs single tests; the tests that read the
cache (names starting with Real) run without `-race`. `GDV_OFFLINE=1` never downloads. Never skip, loosen or retry a red test until it passes.

## Commits

Conventional Commits, English, imperative, lower case, no period, first line at most 72 characters:

```
<type>(<scope>): <description>

Refs #<issue>
```

Types: `feat fix test refactor docs chore build ci perf style`. A hook (`.githooks/commit-msg`) checks the format. Small commits
that build on their own; no force-push on shared branches.

## No real data

Real GDV files and any personal data never belong in the repository, not even partial, redacted or obfuscated. The official
pages, PDFs and sample files of the GDV are linked, not committed (see [NOTICE](NOTICE)). Under `testdata/` there are only small
files made by `./dev.sh fixtures` (invented, `*.gdv`, at most 1 MB) and the reviewed third-party files below `testdata/third_party/`.
The hook `.githooks/pre-commit` blocks the rest: it recognises the official files by what only they have (identifiers, the
info block, the SHA-256 of a file of `scripts/sources.tsv`, any file over 1 MB). `./dev.sh check` also fails when internal
words of the maintainers' own systems come into the tree; the list of them is a file outside the tree (`GDV_INTERNAL_WORDS`, default `~/.cache/gdv/internal-words.txt`) and the check is skipped, visibly, without it.

Tests that read the official sample files or the files of other projects check counts and structure only, never values taken from
them. Every invented word of the fixture generator is artificial by construction (a "q" not followed by "u"), because a
combination of ordinary syllables can be a real name; `./dev.sh names` fetches public name lists that a test compares with.

## The description

The description of the GDV is Go source (`catalog/data_*.go`, one file per record type), derived from the public pages and
maintained by hand: old releases are frozen, a change needs a comment with its public evidence and a test.

- `./dev.sh catalog` downloads the pages that `scripts/sources.tsv` lists (URL and SHA-256 per file; the files are only
  linked, never committed). A page that changed is reported with both hashes and not used; decide, then regenerate the manifest
  with `./dev.sh catalog-manifest`.
- **Adding a future GDV release:** add its pages to the manifest, add its year to `CATALOG_BUILD_RELEASES` in
  `scripts/catalog.sh`, run `./dev.sh catalog-gen`, which writes the Go source of all releases into an empty directory (it never
  overwrites), review the difference against `catalog/` and merge it by hand, with the evidence of every supplement in
  `docs/edge-cases.md`.
- `./dev.sh fixtures` regenerates `testdata/fixtures/` (invented files and their `MANIFEST`); `-check` only compares, and
  `check` runs the same comparison. After a change of the generator, the word lists or the description, regenerate and commit.
- `./dev.sh xport-diff` compares this library with the released jar of [gdv.xport](https://github.com/oboehm/gdv.xport) on the same
  files (counts of differences only; needs Java).

## Third-party files

The test files of other projects (gdv.xport, opengdv, gdv_splitter) are fetched into the cache and read by tests that count
records and records without a layout per file; every exception is in `docs/edge-cases.md`. A third-party file may be
**committed** only below `testdata/third_party/<source>/` and only if all of this holds: its license is compatible with MIT and a
copy of it lies beside the file, it was not written by the GDV, it is clearly invented, none of its words is a name of the public
lists, the project it comes from is credited in the README, and its provenance is in a `SOURCE` file (URL at a commit, author,
license, hash, date, why it may be committed). In doubt the file stays a link.

## Release

`./dev.sh release` derives the version from the Conventional Commits since the last tag (breaking change: major; `feat`: minor;
`fix` and `perf`: patch; without a tag the first release is `v0.1.0`, or `v1.0.0` when you ask for it) and refuses a version that
does not match.

1. `./dev.sh release` prints the version and a draft of the `CHANGELOG.md` section; nothing changes.
2. `./dev.sh release --draft` writes the draft into `CHANGELOG.md`. It lists commits, so edit it until it says what a user notices.
3. `./dev.sh release --tag` checks that the tree is clean, on `main` and has a changelog section, runs `check` and creates the tag
   locally; `--dry-run` shows the steps.

Nothing here pushes: publishing the tag is a decision of its own (`git push origin vX.Y.Z`), and a tag is never moved or reused.

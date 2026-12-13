# gdv

A Go library for the GDV file format (German insurance industry): records of 256 bytes, read and written without loss. This file is for AI coding tools; people read [CONTRIBUTING.md](CONTRIBUTING.md), which has everything below in full. The design is in `docs/architecture.md`, every oddity of the format in `docs/edge-cases.md`.

- **Commands:** `./dev.sh test ./...`, `./dev.sh check` (format, lint, race tests, coverage, fuzz seeds, shell tests), `./dev.sh help`. `check` must be green before a change is done. Never skip, loosen or retry a red test until it passes.
- **Language:** English everywhere (code, comments, errors, docs, commits). German appears only as data (official field names).
- **Test first:** a failing test for one behavior, then the least code that passes. A bug fix starts with the test that shows the bug. Tests use the public API, are deterministic, check behavior, and derive expected values independently of the code under test.
- **Never commit real data** (not even partial or redacted) and never the official GDV files (HTML, XML, PDF, sample files): link to them. Test data is invented (`./dev.sh fixtures`). The pre-commit hook and `./dev.sh check` refuse the rest.
- **Privacy:** errors, issues and findings name line, record type and field, never content. Printing a `Record` or `Value` shows "redacted".
- **Lossless:** no byte and no record disappears; what the library does not understand becomes an `Issue`, not an abort. Amounts are exact, never `float64`.
- **Public API:** small, documented, with a runnable `Example`. From v1 an exported name does not change or disappear within the major version. Put the rest in `internal/`. New dependencies need a stated reason.
- **The description** (`catalog/data_*.go`) is derived from the public pages of the GDV and maintained by hand: a change needs a comment with its public evidence and a test (see `NOTICE`, `docs/edge-cases.md`).
- **Style:** idiomatic Go ([Effective Go](https://go.dev/doc/effective_go), [Code Review Comments](https://go.dev/wiki/CodeReviewComments)); comments say why, not what; every Go file starts with `// SPDX-License-Identifier: MIT`.
- **Commits:** Conventional Commits, `type(scope): description` (imperative, lower case, at most 72 characters) with the footer `Refs #<issue>`; small commits that build on their own; no force-push, no stash.

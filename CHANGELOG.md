# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), the versions follow
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.1.0] - 2026-12-23

### Added

- `check`: the rule `KeyZero` (info) for a field with a value table that holds only zeros which the table does not list. These findings were `KeyUnknown` warnings before; `gdvcheck` shows them with `-info` only.
- An example of reading a record of the sublines 041 and 029 with the layout of its main line (`Record.Candidates`, `Record.As`).

### Changed

- The deductibles of comprehensive and partial cover (0220.052 positions 128 and 151, 0220.053 position 116) are read as whole currency units in every release, so `Value.Decimal` and `Value.Magnitude` no longer return `ErrDecimalsUnstated` for them. No page states this scale; the evidence is the comparison with the repetition in 0221 in deliveries of one group of insurers (see `docs/edge-cases.md`, "Motor deductibles").

### Fixed

- `./dev.sh names` ends on the last page of the surname list instead of stopping there without a message, and an aborted download goes on where it stopped.
- The tests that compare with the official files find them under the names of `scripts/sources.tsv`, so `./dev.sh check` is green with a fresh cache.

## [1.0.0] - 2026-12-13

First public release. From here on the exported API does not break within `v1` (the file format of `Catalog.Save` is not part of that promise).

### Added

- **Reading** (`gdv.Reader`, `Record`, `Value`): every framing (CRLF, LF, block mode, byte order mark, end-of-file character), the character sets ISO-8859-1, ISO-8859-15, Windows-1252, CP850 and CP437, records of any length; what is odd becomes an `Issue` of the record, and nothing is dropped. Exact numbers (`Decimal`, never a float), dates, value tables (`Meaning`).
- **The GDV description is built in** (`catalog.Default`): the portfolio releases 2005, 2007, 2009, 2013, 2015, 2018 and 2023 and the commission statements of 2005, with the choice of the layout per record (release, line of business, part, discriminating bytes). Every layout names the public page it was derived from. See `NOTICE` for the rights.
- **Writing**: `Writer` writes the records read back byte for byte; `RecordBuilder`, `NewHeader` and `FileWriter` make new records and files and read every record back before writing it.
- `portfolio`: packages, transactions and contracts.
- `check` and the command `gdvcheck`: the framing, the packages, the count of the trailer and every field of a record (numbers, dates, signs, value tables) as findings that name line, record type and field and never show content. See `docs/check.md`.
- **Privacy**: printing, logging or serializing a `Record`, `Value` or `RecordBuilder` shows "redacted" or fails; errors, issues and findings never hold content.
- `Field.DecimalsUnstated` and `ErrDecimalsUnstated`: about 50 amounts, rates and percentages have no decimal places on any page of the description; the library refuses to invent a scale for them.
- Documentation: `docs/architecture.md` (design), `docs/edge-cases.md` (every oddity of the format with its evidence), `docs/check.md`.

### Not supported

Releases before 2005, EBCDIC, detection of the character set, BiPRO transport, the application data for life insurance, the check of the order and multiplicity of records and of the sums of the trailer. The commission statement is unverified against real files.

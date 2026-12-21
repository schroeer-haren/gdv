# gdv

[![Go Reference](https://pkg.go.dev/badge/github.com/schroeer-haren/gdv.svg)](https://pkg.go.dev/github.com/schroeer-haren/gdv)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A Go library that reads and writes GDV files completely and without loss.

**What is GDV?** It is the exchange format of the German insurance industry between insurers and intermediaries (brokers, agents), maintained by the Gesamtverband der Deutschen Versicherungswirtschaft (GDV): a text file of records of 256 bytes each, with customers, contracts, claims, premium collection, applications and the commission statements. Every record starts with a four digit record type (`0100` customer, `0200` contract, `9999` trailer) and ends with a part number, and its fields sit at fixed positions. The GDV publishes the description of every record on its website. This library reads every record and every field by that description, keeps what it does not understand instead of stopping, writes records back byte for byte, builds new records, groups records into packages and contracts, and checks files without ever showing their content. You do not need to know the format to start: the quick start below reads a contract file in a dozen lines.

## Installation

```bash
go get github.com/schroeer-haren/gdv@latest
```

Go 1.26 or newer (the API uses iterators). The command that checks files:

```bash
go install github.com/schroeer-haren/gdv/cmd/gdvcheck@latest
```

## Quick start

The library knows the GDV description itself (every record type and field of the releases 2005 to 2023): nothing to download, load or configure. Reading is two steps: read records, read fields.

<!-- quickstart:start -->
```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/schroeer-haren/gdv"
)

func main() {
	if err := run("delivery.gdv"); err != nil {
		log.Fatal(err)
	}
}

func run(deliveryPath string) error {
	file, err := os.Open(deliveryPath)
	if err != nil {
		return err
	}
	defer file.Close()
	skipped := 0
	for rec, err := range gdv.NewReader(file).Records() {
		if err != nil {
			return err // only an I/O error ends the file
		}
		// A record nobody described is still there as bytes; the positions below
		// are those of part 1, part 2 has other fields at the same places.
		if rec.RecordType() != "0200" || rec.Part() != "1" || rec.Layout() == nil {
			continue
		}
		date, amount, err := startAndPremium(rec)
		if err != nil {
			skipped++ // an empty amount or a date that is no date: count it, go on
			continue
		}
		fmt.Println(rec.Line(), date, amount)
	}
	if skipped > 0 {
		fmt.Println(skipped, "records without a usable start or premium")
	}
	return nil
}

// startAndPremium reads two fields by position: names change between releases,
// positions do not.
func startAndPremium(rec *gdv.Record) (gdv.Date, gdv.Decimal, error) {
	start, err := rec.FieldAt(44)
	if err != nil {
		return gdv.Date{}, gdv.Decimal{}, err
	}
	date, err := start.Date()
	if err != nil {
		return gdv.Date{}, gdv.Decimal{}, err
	}
	premium, err := rec.FieldAt(116)
	if err != nil {
		return gdv.Date{}, gdv.Decimal{}, err
	}
	amount, err := premium.Decimal() // exact and signed, never a float64
	return date, amount, err
}
```
<!-- quickstart:end -->

A runnable version is `Example` in the package documentation on [pkg.go.dev](https://pkg.go.dev/github.com/schroeer-haren/gdv); the documentation also explains the pitfalls (character set, signs, empty versus zero, privacy). The design and its reasons are in [docs/architecture.md](docs/architecture.md), every oddity of the format that was found in [docs/edge-cases.md](docs/edge-cases.md), the checks in [docs/check.md](docs/check.md).

## What is supported

- **Releases 2005, 2007, 2009, 2013, 2015, 2018 and 2023** of the portfolio data ("VU-Vermittler", the newest of 2023-12-01), and the commission statements (records 3001 to 3999, release 2005). Which release a file follows is read from its header records, per record type.
- **Releases before 2005 are out of scope for good.** Insurers deliver old contracts in the format of their current delivery; a file that really is older is read, but its records have no layout.
- Reading: every framing (CRLF, LF, no line endings, byte order mark, end-of-file character), the character sets ISO-8859-1 (default), ISO-8859-15, Windows-1252, CP850 and CP437, records of any length (what is odd becomes an `Issue` of the record), lossless. Writing: `Writer` writes the records back byte for byte, `RecordBuilder` and `FileWriter` make new records and files and read every record back before writing it.
- `portfolio` groups records into packages, transactions and contracts; `check` and the command `gdvcheck` validate a file (see "Checking files").

## Limits

- The character set is never guessed: you name it (`WithEncoding`). EBCDIC and UTF-8 files are not read as such; a file a program saved as UTF-8 has records longer than 256 bytes and no layout (`gdvcheck -encoding utf8` reads it back).
- About 50 amounts, rates and percentages have no decimal places on any page of the description, and some of them are common: the sums of the accident insurance (0220.030 part 2, 0220.054), the cover sums of the liability insurance (0210.040, 0220.040), the motor rates and the third-party deductible (0220.051 to 0220.055, 0220.059; the deductibles of comprehensive and partial cover are read as whole currency units, see "Motor deductibles" there) and the sums of life insurance part 8 (the full list is in [docs/edge-cases.md](docs/edge-cases.md), group Y of the supplement S8). `Value.Magnitude` and `Value.Decimal` refuse them with `ErrDecimalsUnstated` instead of guessing a scale, because a value read 100 times too large is worse than an error. A number whose page states nothing but another release states it keeps that statement. The way out: clarify the scale with the insurer, read the digits with `Value.Raw`, and apply the scale yourself with `gdv.NewDecimal(unscaled, scale)` (see `ExampleNewDecimal` in the package documentation).
- The commission statement is **unverified against real files**: no real file was available.
- Not built: BiPRO transport, mapping to domain objects, Go structs per record type, detection of the character set, the application data for life insurance (a separate XML format of the GDV).
- `check` does not check the order and multiplicity of the records and the sums of the trailer.
- Memory: a `Reader` holds one record, but `portfolio` holds a whole package, and a file may be a single package.

## Privacy of the data you read

GDV files hold personal data. The library is built to keep it out of places you did not mean: printing, logging (`log/slog`) or serializing a `Record`, `Value` or `RecordBuilder` shows "redacted" or fails; errors, issues and `gdvcheck` findings name the line, the record type and the field, never content. Whoever needs the content asks for it explicitly (`Text`, `Raw`, `Decimal`). The library makes no network request and writes no file by itself. The repository holds no real data: its test files (`testdata/fixtures/`) are invented, made by `./dev.sh fixtures`.

## Checking files

`gdvcheck` reports every deviation of a file from the description and never shows content: a finding names the file, the line, the severity, the rule, the record type, the part and the field, not a byte of the file.

```bash
gdvcheck file.gdv                      # findings of errors and warnings, then a summary per rule
gdvcheck -format json -info file.gdv   # one JSON object per finding, also the infos
gdvcheck -strict -encoding cp850 a.gdv b.gdv
```

Exit status: 0 if no finding is an error (with `-strict`: no warning either), 1 if there is one, 2 for wrong usage or a file that cannot be read. Files from insurers carry habits that are no corruption, so most findings are warnings on purpose. In Go the same checks are `check.File` and `check.Package`. Details: [docs/check.md](docs/check.md).

## The description and the rights

The record and field lists are built into the library (`catalog.Default()`): the releases listed above, made on the first call from Go source in `catalog/data_*.go`, one file per record type. Every layout names the public page of the GDV it was derived from (`Layout.Source()`), and `Catalog.Sources()` names the index page of each release:

| Release | Index page of the description |
|---|---|
| 2023 (2023-12-01) | https://www.gdv-online.de/vuvm/bestand/rel2023/samenue.html |
| 2018 | https://www.gdv-online.de/vuvm/bestand/rel2018/samenue.html |
| 2015 | https://www.gdv-online.de/vuvm/bestand/rel2015/samenue.html |
| 2013 | https://www.gdv-online.de/vuvm/bestand/rel2013/samenue.html |
| 2009 | https://www.gdv-online.de/vuvm/bestand/rel2009/samenue.html |
| 2007 | https://www.gdv-online.de/vuvm/bestand/rel2007/samenue.html |
| 2005 | https://www.gdv-online.de/vuvm/bestand/rel2005/samenue.html |
| Commission statements (2005) | https://www.gdv-online.de/vuvm/vmabrech/rel2005/samenue.html |

**The description in `catalog/data_*.go` is derived from the public pages of the GDV, whose rights stay with the GDV; the MIT license covers only our code. This project is not affiliated with and not endorsed by the GDV.** See [NOTICE](NOTICE). The official files themselves (HTML, PDF, sample files) and any real data are not in the repository. Where the description was wrong or incomplete, a comment in the code says what was corrected and why; [docs/edge-cases.md](docs/edge-cases.md) has the evidence.

Advanced: `gdv.WithCatalog(c)` (an option of `NewReader`, `NewFileWriter`, `NewHeader`, `check.File` and `check.Package`) uses a description of your own: for a release the library does not know yet, for an insurer's extension, or a small description in a test. Make one with `catalog.New`, keep it in a file with `Catalog.Save` and `catalog.Load`. `WithCatalog(new(catalog.Catalog))` (the zero catalog) reads records without layouts; a nil catalog is `ErrInvalidOption`.

## Versioning

[Semantic versioning](https://semver.org/): from `v1.0.0` the exported API does not break within `v1`. The file format of `Catalog.Save` (its format number) is not part of that promise. See [CHANGELOG.md](CHANGELOG.md). Security reports: [SECURITY.md](SECURITY.md). Contributing: [CONTRIBUTING.md](CONTRIBUTING.md).

## Credits and third-party files

The library is checked against the test files of other projects, which `./dev.sh catalog` fetches into a local cache (`scripts/sources.tsv`: links and hashes, nothing of them is in this repository except the one named here): [gdv.xport](https://github.com/oboehm/gdv.xport) by oboehm (Apache-2.0; its way of reading the format is the prior art we compare with: `./dev.sh xport-diff` runs its released jar next to this library on the same files and counts the differences; nothing is copied), [opengdv](https://github.com/vendis/opengdv) by David Lutterkort (MIT) and [gdv_splitter](https://github.com/CSanders194/gdv_splitter). One file is committed: `testdata/third_party/opengdv/garbage.gdv`, a line that is no GDV record, MIT, with its `LICENSE` and `SOURCE`.

## License

[MIT License](LICENSE) for this library's code and its invented test data. The GDV description stays the GDV's (see above and [NOTICE](NOTICE)).

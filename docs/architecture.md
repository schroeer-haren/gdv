# Architecture

Design of the library: what the format looks like, which decisions follow from it, and why. Whoever deviates from this document changes it first.

**Goal:** read and write all records and fields of the GDV data set "VU-Vermittler" (256 bytes per record) without loss, plus the commission statement (3001 … 3999).

**Supported standard:** the latest GDV release, 2023-12-01 (description file of 2024-08-06), complete. Older files, back to 2005, are read as well.

**Core idea:** the rules of the format (framing, records, fields, signs, choice of the layout) are code; the record and field lists are data, a catalog. The catalog of the GDV description is built into the library (`catalog.Default`, Go source derived from the public pages of the GDV, see `NOTICE`), so nothing has to be downloaded or generated; a description of your own can replace it (`gdv.WithCatalog`).

**Basis of measurement:** the official HTML pages of the GDV (release 2023-12-01); older releases from gdv.xport; 3,228 records of 256 bytes from local third-party files (partly duplicated, 91 of the 232 parts, hardly any collection or claims, no commission statement).

Official field names, table texts and the GDV terms in the glossary (section 2) stay German: they are data, not identifiers.

## 1. What the measurement showed

### 1.1 Layouts

- 161 record types, 232 parts, 5,400 field references.
- **Positions** follow from the order of the lengths. One placeholder per part pads to 256; "all add up to 256" is therefore no proof.
- **Evidence:** the 161 HTML pages of the GDV state the byte addresses explicitly. Position and length derived from the order of the fields match the stated addresses and representation in **5,400 of 5,400** fields, the part number in all 214 cases in which it appears there (rows named exactly "Satznummer"; the copies "Satznummer38"/"Satznummer40" and five repetitions come on top). The 27 field positions that a typical consumer reads match as well.
- **Part number:** at ten different positions, mostly 256 (141 parts) or 43 (37). 18 parts have none.

### 1.2 Choosing the layout

The identification of a page names subtypes such as `010.13` but not where they sit in the record:

| Case | Distinction | Unambiguous? |
|---|---|---|
| Life 0220/0221.010 | type of risk at 60 and number at 256 | yes |
| Health 0220.020 | sequence number at 48 (only in the remark text) | yes |
| Building-society savings 0220.580 | kind at 44 and number at 43 | yes |
| Lines of business without a layout of their own | fallback 0210/0211/0220/0221.000 | yes |
| Lines that use the records of another line | column "Gruppe" of the line-of-business directory (Anlage 1): fire/commercial 080, engineering 170, transport 190, motor for moped 600; 200, 201, 202 and 209 without 021X/022X | yes |
| **Accident 0220/0221.030** | number at 49, 43 or 60 depending on the part, repetition at 250 or 249, "X" at 256 | **no:** 7 pairs of parts can fit the same record; the weak discriminators settle 3 of them, see section 3.1 |

No ambiguity occurred in the third-party files. But **87 records have an empty number**, including 11 of the 165 records of the GDV sample. A corrected version of the sample sets it to 1 every time; this concerns only motor 0220.051–054 and household contents 0210.130.

### 1.3 Fields

- Fields are alphanumeric (AN) or numeric (N) by their representation; 398 numeric fields of 8 bytes are dates (the remark says TTMMJJJJ) and one is a time. Even "numeric" fields can have decimal places.
- 62 sign fields in 2009 to 2023 (52 in 2005 and 2007, 37 in the statements), all **directly after** a numeric amount; 61 of the 62 hold the keys "+" and "-", one (0410) is a flag "0"/"1" named alike (`Layout.Sign`, `TestRealSignFieldsSitDirectlyBehindTheirAmountInEveryRelease`).
- Value tables are appendices or inline lists in a remark. 3 % of the filled keys in the third-party files were not in their table.
- Field names are duplicated in some parts, and many have changed since 2009. **Only the position is stable.**
- Two collective fields of the motor coverage sums (27 and 42 digits) do not fit into `int64`.

### 1.4 Versions

**Positions:** from 2009 to 2023, 107 fields were added, all in free positions. Essentially one place is not backward compatible: the repetition in 0220.030 part 4 (250 → 249). One catalog is enough, but it holds the versions side by side (3.1): a layout is keyed by record type, line, subtypes, part **and version**, and the header of a package says which version a record has (`Catalog.Header`, `Choose`).

**Meanings:** individual keys changed their meaning: 0220.051 coverage type 13, 0220.053 coverage type 76, 0220.170 type of sum 03. In 0220.052 the texts merely became more precise. "CHF = WIR Franc" is an error in the 2023 table. Value texts are therefore valid only as "as of 2023".

### 1.5 Files and groups

- CRLF, LF, missing final line ending, truncated 9999, UTF-8 with 257 bytes. 9951 (MIME) may contain line breaks.
- **Character set:** according to the FAQ CP850, ISO-8859-1 or ISO-8859-15 by agreement; the file does not say. Five third-party files point to CP437/CP850. An insurer also delivers EBCDIC by file transfer (kept whole, not decoded; every record reports `RecordTypeInvalid`, the other reports depend on the character set: `docs/edge-cases.md`, "Framing and encodings").
- **Two or three 0001 before one 9999** are parts of one header.
- **Sequence number:** according to the FAQ it counts several deliveries of the same contract in one package.
- **Key** (measured on insurer + policy number + sequence number; the package model drops the insurer, see 3.3): it yielded exactly one 0200 in 236 of 250 groups, otherwise none, never two. The FAQ requires policy number + line of business only for level 0200; below that, motor and bundles carry lines of business of their own. In two groups the insurer number changes.
- **Application (0052 … 9952):** in the GDV sample, the 0100 records of the second transaction carry the policy number of the first. There, the transaction counts.

### 1.6 Commission statement

One release only (01.02.2005): 11 record types, 20 parts, **501 rows** on the pages; position, length and representation are consistent in every row (`TestRealStatementPagesHaveWhatWasMeasured`). **No part has a gap**: the two that were counted as gaps are field groups (3001 "Versionen", 3420 "Versicherungsteuer Block 1 bis 3"), which the readers walk. Bytes 1–42 are the portfolio's record start in 3010 to 3550 but **not** in 3001 (a header) and 3999 (totals); the statements have no line of business and no contract, and are framed by 3001 and 3999 (`boundary.Of`). The part number is at 256 (none in 3410, 3420, 3430 and 3999); 3500 and 3550 part 1 have a second row named like it at 66, a weak copy (T1). 3001 holds 12 version slots (an ordinary field each, not read); 3450 "Abrechnung Transport" is named there and in the logical structure but only a draft in the handbook: no layout, so a 3450 record is `Unknown` without an issue. **A statement is no release of the portfolio**: it is a description of its own (`gdvdesc.Statement`, supplements T1 to T3) that `gdvdesc.AddStatement` adds to the merged data of the portfolio, with appendices named `abrechnung-anlage-<n>` (8 of the 14 appendices that the portfolio also has differ from its newest table of that number, which a merge keeps, so a merge would silently read a statement with the wrong table), without `ReleaseData` and header slots; `gdvcatalog -statement` builds it. One catalog holds both. **No real file of the statements was available: unverified against real files.** `docs/edge-cases.md` lists every oddity.

## 2. Packages

```
gdv/                    Reader, Writer, Record, Value, Issue, Decimal, Date; RecordBuilder, NewHeader, FileWriter
gdv/catalog/            build, load, save a catalog; layout choice
gdv/portfolio/          Package, Transaction, Contract
gdv/check/              validator: File, Package, Finding, Rule, Severity
gdv/internal/gdvdesc/   neutral description of the official layouts → catalog data; supplements S1–S9 and S11–S13 (per release) and T1–T3 (the statements); Merge of several releases, AddStatement for the statements
gdv/internal/gdvhtml/   official HTML pages → gdvdesc (main input), also the pages of the statements (ReadStatement)
gdv/internal/fixture/   invented portfolios, writes every record through the public builder
gdv/internal/gdvversions/ official version directory (text of the PDF) → versions per release
gdv/internal/cmd/gdvcatalog/     HTML pages of one or more releases → catalog file; with -versions, checked against the version directory; with -statement the broker statements
gdv/internal/cmd/gdvfixtures/ makes the invented files of testdata/fixtures (workflow tool, not public)
gdv/internal/cmd/gdvxportdiff/ differential test against gdv.xport (workflow tool, not public)
gdv/cmd/gdvcheck/       checks files and prints findings without content
gdv/internal/leakscan/  what the privacy tests of the checker use: the words of a file, the words of an output
```

`check → portfolio → gdv → catalog` (`check` is a package of its own because package findings need `portfolio`, which imports `gdv`). The only third-party dependency is `golang.org/x/text`. Identifiers are English with idiomatic Go forms (`ErrX`, `String()`), constructors are `NewX`.

**Glossary** (German GDV term → identifier):

| GDV term | Identifier |
|---|---|
| Satz | Record |
| Satzart | RecordType |
| Teilsatz | Part |
| Teilsatznummer | part number (`Part`) |
| Satzanfang (bytes 1–42, common to all portfolio records) | RecordStart |
| Sparte | LineOfBusiness |
| Gruppe (column 3 of Anlage 1 "Spartenverzeichnis") | `LineOfBusinessData.Group` |
| Vorsatz | Header |
| Nachsatz | Trailer |
| VU (Versicherungsunternehmen) | Insurer |
| VSNR (Versicherungsscheinnummer) | PolicyNumber |
| Folgenummer | SequenceNumber |
| Bestand | Portfolio |
| Paket | Package |
| Vorgang | Transaction |
| Antrag | Application |
| Vertrag | Contract |
| Vermittlerabrechnung | commission statement |
| Kennung | Discriminator |
| Wertetabelle | Table |
| Hinweis | Issue |
| Auffang (000) | Fallback |
| Wiederholung | repetition |

## 3. Public API

**Iterator or slice.** A call returns an `iter.Seq` (or `Seq2`) when the sequence is produced lazily from input (`Reader.Records`, `portfolio.Packages`, `check.File`: an error ends it) or is a read-only view of what the catalog owns and may be large (`Catalog.Layouts`, `Layout.Fields`, `Catalog.Table`): nothing is copied and the caller stops when it has enough. It returns a slice, always a copy the caller may keep, sort or change, when the set is small, already in memory and usually indexed or counted (`Package.Records`, `Contracts`, `Issues`, `Record.Candidates`, `Layout.Discriminators`, `Catalog.Sources`). The two meet in `slices.Collect` and `slices.Values`, so neither choice locks a caller in. Options: one `Option` type serves the reader and the writers, and each constructor's comment says which options it uses (`WithEncoding` everywhere, `WithLineEnding` only `NewFileWriter`; a constructor that does not use an option refuses it with `ErrInvalidOption`). Receivers: `Record`, `Value` and `RecordBuilder` have redacting methods with value receivers (so a copy prints nothing) and reading methods with pointer receivers where the reader hands out pointers (`*Record`).

### 3.1 Catalog

```go
func New(d Data) (*Catalog, error)                // checks overlap, length, discriminators, table references
func Default() (*Catalog, error)                  // the description built into the library (data_*.go), once, shared, read-only
func Load(r io.Reader) (*Catalog, error)          // catalog file, at most 8 MiB unpacked
func (c *Catalog) Data() Data                     // the open data: New(c.Data()) is the same catalog
func (l *Layout) Source() string                  // link to the page of the GDV description of the layout
func (c *Catalog) Save(w io.Writer) error         // deterministic
func (c *Catalog) Layouts() iter.Seq[*Layout]
func (c *Catalog) Table(name string) iter.Seq2[string, string]   // key, text, in the order of the description
func (c *Catalog) Sources() []Source
func (l *Layout) Meaning(f Field, key string) (string, bool)       // what Value.Meaning uses
func (l *Layout) HasKey(f Field, key string) bool                  // the table lists the key, also one with two texts (Meaning says false for it); what Value.KeyListed uses
func (l *Layout) KeyLengths(f Field) (shortest, longest int)       // lengths of the shortest and the longest key of the table of f, the empty key left out; 0, 0 without a table; check reads a field of several one-width keys key by key
func (l *Layout) Sign(f Field) (Field, bool)                      // the sign field behind an amount: one rule, see "Sign rule" in §3.2
func (c *Catalog) Header(records [][]byte) Header // the version slots of the 0001 records of one package; the zero Header knows nothing
func (c *Catalog) Choose(h Header, record []byte) Choice
func (c Choice) Admits(l *Layout) bool            // l belongs to the group the choice was made from (all versions): the escape hatch As uses it
func CompareVersions(a, b string) int             // as numbers: 1.10 is newer than 1.9; "" is older than any

type Choice struct {
	Layout *Layout; Kind ChoiceKind; Candidates []*Layout; NoNumber, WeakMismatch, KnownType bool; Origin Origin
	Version string; VersionGuessed, VersionUnknown bool // 3.1 "Versions"
}
// ChoiceKind: Unknown (zero value), Certain, Ambiguous; the assumptions behind a choice are the flags, not kinds
// Origin (which layouts were considered): OriginNone (zero value), OriginOwn, OriginGroup, OriginFallback, OriginMainLine (a subline's candidates, never chosen)
```

`Data` is the open description (layouts, fields, discriminators, tables) and at the same time the file format.:

```go
type Data struct { Sources []Source; Layouts []LayoutData; LinesOfBusiness []LineOfBusinessData; Tables []TableData; Releases []ReleaseData; HeaderSlots []HeaderSlotData } // Source: { Name, Date, SHA256 }; TableData: { Name; Entries []Entry{Key, Text} }
type ReleaseData struct { Date string; Versions []VersionData{RecordType, Line, Version string} } // Date YYYY-MM-DD; the version of every record type and line in that release
type HeaderSlotData struct { HeaderVersion, Part string; Pos int; RecordType, Line string }  // the 3 bytes at Pos of part Part of 0001 hold the version of RecordType and Line
type LineOfBusinessData struct { Code, Group string; NoLineRecords bool } // Anlage 1: Group "" = own layouts; never Fallback, never a group's group
type LayoutData struct {
	RecordType, LineOfBusiness, Part string // line of business "" = the record type has none; catalog.Fallback ("000") = lines without a layout of their own
	PartPos        int                      // where the part number sits; catalog.NoPartNumber (0) if the part carries none
	Version        string                   // header version the layout is described for, "" = unknown
	Discriminators []Discriminator          // { Pos int; Values []string; Weak bool }: the bytes at Pos must equal one of Values; weak ones (exactly one value) only rule out with a non-blank other value
	Fields         []Field
}
type Field struct { Name string; Pos, Len int; Kind Kind; Decimals int; Table string; Filler bool; AlwaysNegative bool } // Kind: Alphanumeric, Numeric, Date; Table: name of the value table, "" = none; Filler: bytes the description leaves empty ("Leerstellen"), which give way to a field when releases of one part are merged; AlwaysNegative: the remark says "Immer negativ" and no sign field exists (0220.580 "Rückstand"), see "Sign rule"
```

`*Layout` has methods only (`RecordType`, `LineOfBusiness`, `Part`, `PartPos`, `Field(name) (Field, error)` with `ErrNoField` (an empty name is never found) or `ErrAmbiguous`, `FieldAt(pos)`, `Fields`; `Version`, `Meaning`, `Sign`): it is shared without copying and cannot be changed, `New` copies its input. `Field` is a small value. `New` also rejects dates that are not 8 bytes long and layouts no record can tell apart (same type, line of business, part, part position, **version**, discriminators in any order, the values of each as a set: order and repeated values change nothing), discriminators without a value, with an empty value or with values of unequal length (the condition looks at that many bytes), weak ones with other than one value, and a record type that has layouts both with and without a line of business; repeated field names are allowed. Layouts that need no field, such as a part that is only to be recognized, are allowed.

**Layout choice**, the only place with this logic (`catalog/choose.go`). Rules, in this order:

1. **Group** = the layouts of the record type; if the type has lines of business, of the record's line of business, else of the line whose records it uses (`LineOfBusinessData.Group`, from the column "Gruppe" of Anlage 1 "Spartenverzeichnis": "Nutzung dieser Sparte nach der Satzdefinition von …"). A layout of the exact line beats the group's. The directory is catalog data, not code; the FAQ's list of "sub-lines" differs from Anlage 1 and is not used (`docs/edge-cases.md`).
2. **No group: fallback `000`**, only in 0210/0211/0220/0221, never for a line delivered without 021X/022X (`NoLineRecords`: 200, 201, 202, 209), and only if the line (or its group) has a layout of its own in none of these four types. Motor 050, for instance, has 0210 and 0211 but no 0220: a 0220 record of line 050 gets no layout and not the generic one. Once the line has any layout in a type, no fallback applies there either, not even for a part it lacks. The choice says so in `Choice.UsedFallback`.
3. **Part number**: a layout fits if its part number sits at its own position (ten different positions) and its hard discriminators hold (the bytes at the position equal **one of** the values: a part that allows "1" or "3" is one layout, not two; layouts whose value sets overlap stay `Ambiguous` for a shared value). A part without a number (`PartPos` 0: 18 parts, among them 0210.040, 0211/0220/0221.130, the health parts 0220.020.1–3, 0410 and 9999; list in `docs/edge-cases.md`) fits by record type, line of business and discriminators alone; whatever stands at byte 256 is data, never "number empty". `New` rejects a record type and line of business that mixes parts with and without a number: the unnumbered part would fit every record of the group. None of the 115 groups of the 2023 pages does (`docs/edge-cases.md`). Weak discriminators (`Discriminator.Weak`: the repetition of the part number, the "X" at the end of accident part 2) only rule out: a layout whose weak position holds another, **non-blank** value drops out. A blank weak position is "unknown" and rules out nothing, and a weak discriminator that holds does not beat a blank one, because writers leave repetitions blank and the blank one may be the right part. One layout fits → `Certain`, with `WeakMismatch` if its own weak discriminator is contradicted (the reader reports it as the `DiscriminatorMismatch` issue); several fit and exactly one is not ruled out → `Certain`; otherwise `Ambiguous` with every layout that fits as candidate.
4. **Number empty** (blank at the number position of every layout of the group; a filled but unknown number is not empty and gives `Unknown` without candidates): if the group has only one layout or is on the list of occupied groups (0220.051–054, 0210.130; the proven cases, see 1.2), and exactly one layout with the lowest part number satisfies its hard discriminators → that first part, `Certain` with `NoNumber` set.
5. Otherwise `Unknown`; for an empty number, with the layouts whose hard discriminators hold as `Candidates` (the record type is known, the part is not).

**Versions** (`catalog/version.go`). `New` accepts one part in several versions; layouts of one version that describe a part alike are merged (a second description of the same part, from another release, is handed over as another `LayoutData`), and if they differ only by a `Filler` against fields the union is kept (the fillers keep the bytes no field takes: a blank field reads as empty). Different fields that overlap are an error naming both layouts and the first byte (`layouts 0 and 1: different fields overlap at position 12`). Without a version two equal layouts stay an error: nothing says they come from different releases. A version is `digits.digits` without leading zeros, so it has one spelling and compares as a number. `Choose` takes the layouts of **one version** of the group (all rules above apply inside it), found like this:

1. The header records 0001 themselves, a record type without versions (`Version` empty) and a group of one version without a claim of the header: the version of the layouts, or none. The 0001 records are always read without a header (their slots are assumed to sit where release 2023 has them in every release; each release step checks it).
2. **Filled slot** (`Catalog.Header` read the 3 bytes of the slot of the record's type and line, in the slot list of the header's version): those layouts, and only those. The part another version has is not read with the fields of this one, so a part the version lacks is `Unknown`. A version the catalog does not describe takes the newest version below it, else the newest: `VersionGuessed`, also for a group of one version (a 2023 catalog reading a file of 2009: every record says so). The noise is reported once: the header record 0001 carries `Choice.VersionUnknown` (and the issue) if one of its slots holds a version the catalog lacks for the record type and line, or bytes that are no version.
3. **Blank slot** (or the type has none, or the part is missing from the header, or the bytes are no version): of the releases the catalog lists, the ones that agree with the most filled slots of the same header are ranked, the newest first on a tie, and the first that has the record type and line gives the version; `VersionGuessed` (an inferred version the catalog lacks too). With every slot filled and consistent this is "the releases that agree with all, newest". A release is a map from record type and line to version, so an empty intersection (mixed headers are normal) falls back to "agrees with most". If no release agrees with any filled slot there is no evidence: rule 4.
4. No header (the zero `Header`), or no release knows the record type: the newest version in which a layout fits; `VersionGuessed` if more than one version fits.

`Header(records)` takes the 0001 records of one package in file order (`boundary.Of` says which they are), chooses each one's layout (without header) for its part, keeps the first of each part, finds the version of the header itself in the slot of 0001 (the position the newest known header keeps; a version below all known ones, a blank one or no version: the newest, an unknown one above: the newest below it) and reads the slots of that header version. **Pitfalls:** a slot holds 3 bytes ("2.5"), so the header cannot name 1.10; two slots of one record type and line: the first filled one counts; the reader keeps the first 16 header records of a package (`maxHeaderRecords`); a `Header` belongs to the catalog that made it; `Meaning` and value tables stay those of the newest release.

A record longer than 256 bytes has no layout; a shorter one is read as if blanks followed (positions behind its end are blank), so `0400` alone is an empty-number record, and fewer than four bytes never match a type. The zero `Catalog` knows no layout.

**Positions of the accident parts** (0220.030, release 2023, read from the GDV's HTML page `ds0220.030.htm`, which also explains the repetition): part 1 number at 49, repetition at 250; part 2 number at 49, **no repetition** (its byte 250 is data) but a constant "X" at 256 "to tell it from the other parts"; part 3 number at 43, repetition at 250; part 4 number at 49, repetition at 249; part 9 number at 60, repetition at 250. Each number position is data in some other part, so **7 pairs** of parts can fit the same record: {1,3}, {2,3}, {3,4}, {1,9}, {2,9}, {4,9}, {3,9} (1, 2 and 4 share position 49 and never fit together). Whether the weak discriminators settle a pair depends on the direction: a record of part A whose data happens to carry B's number at B's position is ruled out of B only if A has a non-blank byte other than B's weak value at B's weak position. With the repetitions filled:

| Pair | Record of the first part, fitting the second | Record of the second part, fitting the first |
|---|---|---|
| {1,3} | always settled (250: "1" ≠ "3") | always settled (250: "3" ≠ "1") |
| {1,9}, {3,9} | always settled (both repeat at 250) | always settled |
| {2,3} | part 2, byte 43 "3": settled unless its data at 250 is "3" or blank | part 3, byte 49 "2": settled unless its data at 256 is blank |
| {2,9} | part 2, byte 60 "9": settled unless its data at 250 is "9" or blank | part 9, byte 49 "2": settled unless its data at 256 is blank |
| {3,4} | part 3, byte 49 "4": settled unless its data at 249 is "4" or blank | part 4, byte 43 "3": **never** (its byte 250 is filler) |
| {4,9} | part 4, byte 60 "9": **never** (its byte 250 is filler) | part 9, byte 49 "4": **never** (its byte 249 is filler) |

**0221.030** has the same problem with two parts (page `ds0221.030.htm`): part 2 has its number at 49 and the "X" at 256, part 3 its number at 43 and the repetition at 250. A part-3 record whose byte 49 is "2" is settled unless its byte 256 is blank; a part-2 record whose byte 43 (the first digit of the insured person's number) is "3" never is, because its byte 250 is filler. Such records are `Ambiguous`. The repetition and the "X" are weak: they only repeat the number, part 4 had its repetition at 250 in older releases, and a blank one must not cost a record its layout. `TestChooseNeverPicksAWrongAccidentPart` fills the data of all five parts at random and checks that no part is read as another.

**Differences to gdv.xport** (read via `gh api` on 2026-12-11, only the paths named, so "no special handling" means none found there; nothing copied; its logic is in `Importer.readSatzTyp`, `SatzRegistry.getSatz`, `Datenpaket.importDatensatz`):

| gdv.xport | here | why |
|---|---|---|
| Reads 14 bytes, takes record type and line of business as the key (`SatzTyp.of(type, line)`), and only for 0220/0221.010, 0220.020 and 0220.580 reads further bytes (risk type, sequence number, kind) to refine it | The description names subtypes by discriminators with positions; the choice tests all layouts of the group | one rule for all, driven by the catalog instead of code per line |
| Picks the part by the number read **while importing a part**; no step in the files read guards against a number that sits at the wrong position | Each layout names where its number sits; layouts that both fit make the record ambiguous | the accident parts 1, 2, 4 share position 49 |
| No notion of weak discriminators: the repetition is a field that is filled in on writing and checked only by `isValid()` | Weak discriminators rule out a layout only with a non-blank other value, are reported, never required | repetition is redundant; writers may leave it blank (unproven) |
| Unknown or unregistered type: generates a generic `Datensatz` from type and line and reads it | No layout, candidates listed | reading wrong fields is worse than none |
| Lines 081, 082, 083 and 089 map to the 080 records in the Javadoc of `SatzTyp`; others by registered classes | The line-of-business directory from the catalog (Anlage 1), no table in code | the description is the source; the FAQ and the Javadoc name fewer or other lines |
| Wagnisart and sequence numbers are read as part of the type: `satznr > 5 ? satznr : 1` | A normal discriminator at its position | no special rule for one line |
| Empty number: no special handling found | First part only for single-layout groups and the proven motor/household groups, else no layout | 87 of 3,228 records have it; 0100 shows what a wrong guess does |
| Short record: not looked at in the files read | Read as if blanks followed; longer than 256: no layout | consistent with section 4 |

For `Ambiguous` and for an empty number in other groups **the layout is nil**; the candidates are in the choice. Wrong fields are worse than none: 0100 has five parts, and reading part 4 as part 1 turned bank data into names.

### 3.2 Reading and writing

```go
func NewReader(r io.Reader, opt ...Option) *Reader                       // the built-in description; WithCatalog(c) another, WithCatalog(new(catalog.Catalog)): raw records only
func WithCatalog(c *catalog.Catalog) Option                              // also for NewFileWriter, NewHeader, check.File, check.Package
func (r *Reader) Catalog() (*catalog.Catalog, error)                         // the description the reader uses (ErrInvalidOption for a nil one)
func (r *Reader) Records() iter.Seq2[*Record, error]                     // error only on I/O, then the end
func NewWriter(w io.Writer) *Writer
func (w *Writer) Write(*Record) error                                    // the bytes read, with BOM and line ending

func (r *Record) Raw() []byte                          // copy of the payload bytes
func (r *Record) Line() int
func (r *Record) RecordType() string
func (r *Record) Part() string                         // from the layout, otherwise empty
func (r *Record) Layout() *catalog.Layout              // nil = unknown
func (r *Record) Choice() catalog.Choice               // the catalog's choice when the record was read; As does not change it
func (r *Record) Candidates() []*catalog.Layout        // copy of Choice().Candidates
func (r *Record) As(l *catalog.Layout) (*Record, error) // same bytes, another layout of the record's group (Choice.Admits); otherwise ErrLayoutMismatch
func (r *Record) FieldAt(pos int) (Value, error)       // start of the field, 1-based
func (r *Record) Field(name string) (Value, error)
// no Record.Fields: for f := range r.Layout().Fields() { v, err := r.FieldAt(f.Pos) } (Layout is nil-safe)
func (r *Record) Issues() []Issue

func (v Value) Text() string                           // decoded, without surrounding blanks
func (v Value) Raw() []byte
func (v Value) IsEmpty() bool                          // for numbers and dates also only zeros
func (v Value) Decimal() (Decimal, error)              // the amount with the sign field behind it ("Sign rule" below)
func (v Value) Magnitude() (Decimal, error)            // the digits alone: ignores the sign field
func (v Value) Date() (Date, error)
func (v Value) Meaning() (string, bool)                // text of the value table, as of 2023
func (v Value) KeyListed() bool                        // the table lists the key (read as Meaning reads it); false without a table
```

```go
const (
	recordTypeContractCore = "0200"
	partFirst              = "1"
	posStartDate           = 44 // start of the start-date field in 0200 part 1
)

for rec, err := range gdv.NewReader(file).Records() {
	if err != nil { return err }
	if rec.RecordType() != recordTypeContractCore || rec.Part() != partFirst { continue }
	start, err := rec.FieldAt(posStartDate)
	if err != nil { return err } // programming error: the layout has no such field
	d, err := start.Date()
	…
}
```

- **Errors:** all errors of a field or record are a `*FieldError` (line, record type only if a layout knows it, field name or position as asked, never content); `errors.Is` finds the sentinel. `ErrNoLayout` (record unknown) and `ErrNoField` (typo) are different; `ErrNoField` and `ErrAmbiguous` are the ones of `catalog`. Duplicate name: `ErrAmbiguous` (several fields have the name), then `FieldAt`. `ErrLayoutAmbiguous` says that several layouts fit a record (the `FileWriter` returns it together with `ErrLayoutMismatch`). A number whose decimals no page states (`Field.DecimalsUnstated`) is `ErrDecimalsUnstated` for `Value.Magnitude` and `Value.Decimal`; `Value.Raw` gives the digits. Unreadable value: `ErrValue`. A layout outside the record's group (`As`: another record type, another line of business such as life for an accident record): `ErrLayoutMismatch`.
- **`FieldAt` is the recommended way** for lasting code, `Field` for tools and display.
- **`Decimal`** = `int64` + decimal places (`Unscaled()`, `Scale()`), `String()` "1234.50"; more than 18 significant digits `ErrTooLarge`; blanks or other characters `ErrValue`; `Value.Decimal` reads the amount with its sign field, `Value.Magnitude` only the digits. **`Date`** = year, month, day (`String()` "2024-01-31"); each part is digits or, if unknown, zeros or blanks, so "0101    " is 1 January of an unknown year and zeros or blanks give the zero date (`IsEmpty` tells "no value"); any calendar year is valid (a range is the caller's policy), a month above 12, an impossible day (29 February 1900) or a half-filled part are `ErrValue`. **`Text`** replaces control characters (C0, DEL, C1) by blanks and trims; `Raw` keeps every byte.
- **Sign rule:** an amount's sign is the field directly behind it that is one byte long and has the table of signs (exactly the keys "+" and "-"): `Layout.Sign(amount)`. The pairing is by position and table, never by name, because every sign field is called "Vorzeichen" (a field of that name in 0410 has the keys "0" and "1" and is no sign). The reverse is counted too: of all numeric fields whose remark names a sign without a sign field following, only these two. Measured over all releases and the statements: every one of them sits directly behind a numeric amount.
  **`Value.Decimal`** reads the amount with its sign: "-" negates (minus zero is 0), "+" is positive, a blank sign counts only for a zero amount (insurers leave it blank, seen in third-party files), a blank sign with another amount, any other byte and an amount that does not read as `Magnitude` are `ErrValue`; a field without a sign field reads as `Magnitude`, **except an amount the description calls always negative** (`Field.AlwaysNegative`, from the remark "Immer negativ": 0220.580 parts 3 and 4 "Rückstand", 2009 to 2023, 2 of 2 in every release, no sign field): its digits carry no sign byte, so `Decimal` returns `ErrValue` and the caller decides (negating by the rule of the description would be a guess no file confirms; a positive number would be wrong). **`Magnitude` is unsigned**: a negative amount read with `Magnitude` is positive, so the obvious name, `Decimal`, gives the right number (pitfall: it refuses what has no readable sign, `Magnitude` does not). That a negative non-zero amount exists in real files is not proven by any file available to the project (see `docs/edge-cases.md`); the meaning of "-" comes from the table of the description.
- **Pitfalls:** (1) Blank padding: dates may have unknown parts written as blanks and numbers may have blanks in front (insurers often pad with blanks); trailing blanks after a number are an error because a left-aligned number has an unclear scale, and so are blanks between digits. A caller that trims both sides and reads a main due date from its first four digits can do so with `Raw`; the library reads the whole value. (2) Zeros in a text field are text, not "no value"; in numbers and dates `IsEmpty` is true for zeros and blanks, and `Decimal` of zeros is the number 0. (3) A record without layout is normal (unknown type, ambiguous accident part): check `Layout()` or handle `ErrNoLayout`. (4) Redaction holds for `fmt`, `slog`, `json` and `xml`; tools that read everything by reflection (spew, go-cmp) still see the bytes behind the pointer. (5) Framing is guessed from the first 4 KiB (section 4): block mode only if no LF sits where a record of 254 to 257 bytes would end; a short file with a single record over 256 bytes and one line ending is cut into blocks, and a lone CR is no line ending, it is content. (6) `Line()` is the line the record starts on; the pieces of a line over 4 KiB share it, and in block mode it is the number of the record. (7) A file that ends in line endings or 0x1A has them in the `ending` of its last record, not as records of their own, unless they are more than 1 KiB; then the rest become records without payload (`RecordTooShort`). (8) **Ambiguous and unknown differ from "empty number"**: `Layout()` is nil for both, `Candidates()` tells them apart from a foreign record type or a filled but unknown part number (both empty), and a caller that knows better picks one with `As`; never fall back to "the first candidate". (9) A short record is read as if blanks followed, so a truncated record can get its first part (`Choice.NoNumber`) where the group allows it; the reader's `RecordTooShort` issue is the warning. (10) Weak discriminators are not validation: a record whose repetition is wrong still gets its layout if no other layout fits, and says so in `Choice.WeakMismatch`; a blank repetition is no mismatch. (11) `RecordUnknown` is reported only for a record type the catalog knows; a type it does not know at all raises no issue, since a catalog may be partial. Records over 256 bytes and pieces of a cut line were never offered to the choice and report their length or `LineCut` instead. `As` keeps the bytes: writing the record gives the original bytes, BOM and line ending included.
- **Redaction:** `Value` and `Record` implement `fmt.Formatter` (every verb, also inside other values), `slog.LogValuer`, `MarshalJSON` and `MarshalText` (both an error).
- **Writing** has two parts. `Writer` outputs the records read, unchanged. The **builder** makes new records: `NewRecordBuilder(layout)` gives 256 blanks with record type, line of business, part number and the first value of every discriminator; `SetText`, `SetDecimal`, `SetDate` set a field by its `catalog.Field` and check kind, length, characters, decimals and calendar (errors are a `*FieldError` with record type, part and field, never the value); `SetRaw` writes exact bytes of the field's length without a kind check, for values that files in practice carry and the typed setters refuse. Record type, line and part number are locked; a position of a hard discriminator accepts only the values the layout lists for it (a life part allows "1" or "3", 394 values at 308 positions of the seven releases; the first is the default), counted over the real catalog (`TestRealEveryValueOfEveryHardDiscriminatorIsBuildable`). The character set belongs to the file: `FileWriter` refuses a record whose builder used another one, and an unknown set, with `ErrEncoding`, never writing Latin1 silently. `NewHeader` makes the 0001 records of a release, one per layout part of the header version (also one without slots), with every version slot filled (`Catalog.Release`, `Catalog.HeaderSlots`). `NewDecimal` with a negative scale multiplies exactly (5, -1 is 50); invalid input never becomes the zero value. `FileWriter` (`NewFileWriter(w, c, opt...)`, options `WithLineEnding`, default CRLF, and `WithEncoding`, default Latin1) writes a package (`Begin` with the header or one 3001, `Write`, `End` with the trailer) and **reads every record back** with `Catalog.Choose` and the header written so far: a record that is not `Certain` with exactly its own layout, or has `WeakMismatch`, is refused with `ErrLayoutMismatch` (an `Ambiguous` one also matches `ErrLayoutAmbiguous`: it would read back without a layout); `VersionGuessed` and the fallback layout are accepted. Value tables are not checked (they are those of the newest release, files in practice use other keys: `gdvcheck` level (b)). The caller sets the totals of 9999 and 3999: which records a count includes is prose of the description, not catalog data. `RecordBuilder` is no `Record`: a `Record` stays what a reader produced.
- **Builder sign rule:** `SetDecimal` of a negative number needs the sign field of the amount (`Layout.Sign`) and writes "-" there, "+" for zero and positive numbers (the FAQ names "+" as the default filling); the rule lives in `Layout.Sign` and `Value.Decimal` only. An amount marked `AlwaysNegative` has no sign byte: the builder writes the magnitude of a negative number and refuses a positive one with `ErrValue` (the file could not say it).
- **Option:** `WithEncoding(gdv.Latin1 | Latin9 | CP850 | CP437 | Windows1252)`, default `Latin1` (ISO-8859-1), also for an unknown value. It decodes only in `Value.Text`; `Raw`, positions and layout choice are bytes. Pitfall per set: a CP850 file read as Latin1 shows its umlauts as C1 controls (blanks in `Text`, `SuspectCharacters`); an ISO-8859-1 file read as CP850 or CP437 is never flagged, since they map every byte from 0x80 on; Windows-1252 leaves 0x81, 0x8D, 0x8F, 0x90, 0x9D unassigned (U+FFFD, suspect). The report is a hint, never proof.

### 3.3 Portfolio

```go
func Packages(seq iter.Seq2[*gdv.Record, error]) iter.Seq2[*Package, error]
func (p *Package) Records() []*gdv.Record       // all, in original order, with header and trailer
func (p *Package) Header() []*gdv.Record        // and Trailer() *gdv.Record, nil if missing
func (p *Package) Transactions() []Transaction  // application: Head(), Tail(), Records(), Contracts()
func (p *Package) Contracts() []Contract        // outside transactions, order of first appearance
func (p *Package) Issues() []Issue              // Kind, Line, RecordType
func (p *Package) Kind() Kind                   // Portfolio (0001/9999) or Statement (3001/3999)

type Key struct { PolicyNumber, SequenceNumber string }  // several contracts per key: told apart by their 0200 line
func (c Contract) Key() Key
func (c Contract) LineOfBusiness() string       // of the 0200 part 1, "" if none
func (c Contract) Records() []*gdv.Record
func (c Contract) LinesOfBusiness() []string
```

- `Packages` keeps a whole package in memory, and a file can consist of just one: at least 256 bytes per record. Whoever does not want that uses the reader.
- The package reads only bytes that every portfolio record shares (type 1-4, insurer 5-9, line of business 11-13, policy number 14-30, sequence number 31-32, part number 256), so it needs no catalog and no layout. Records of the header, trailer and commission statement (3xxx), records whose type is not four digits and pieces of a cut line have no key. 9950 and 9951 have it (pages of 2002 to 2023), so a document stays with its contract.
- The policy number is without surrounding blanks (spaces only); leading zeros stay. Empty policy number: no contract, an issue.
- **Contract identity.** The GDV FAQ says: "Für eindeutige Zuordnung eines Vertrages ist immer die Kombination aus VSNR und Sparte auf der 200er Ebene bereitzustellen". So a contract is policy number + sequence number + the line of business of its 0200 part 1; the insurer is no part of the key (it changes inside bundles; `InsurerMismatch` reports it). Two 0200 part 1 with different lines under one policy number are two contracts. Every other record joins the contract of its key whose 0200 has the record's line, else the latest 0200 before it, with `ContractAmbiguous` if the key has several contracts. Records of a type before 0200 (0100, 0102 ...) and records before the first 0200 wait for the next 0200 of their line, so interleaved and type-sorted files both work; what no 0200 takes joins the next 0200 of its key (the latest if none follows), reported if the key has several contracts. Motor therefore stays one contract: 051 and 053 join the one 0200 of line 050. Pitfall: "000" is the line of the 0200 of a bundle (FAQ), so a bundle is a contract of its own; a record with "000" under a key with other contracts and no bundle 0200 is ambiguous.
- In an application, records are split first by 0052/9952, then by key: a transaction has its own contracts, and the package's `Contracts` are only those outside transactions. 0052 and 9952 are in no contract.
- Where a package starts is the rule `boundary.After` that the reader uses too: 0001 with number 2 or 3 directly behind header records belongs to that header; with 1 or empty a package begins (a 3001 always does: the pages of 2005 describe only its part 1); a part 2 or 3 anywhere else begins one with `HeaderPartWithoutHeader`; a 0001 with another part number is an ordinary record. A package without 9999 gets `MissingTrailer`. Records before the first header or after a trailer form a package with `MissingHeader`. A 9999 and a 3999 both end a package, whichever header it began with.
- 0800–0899 and unknown records stay with the contract of their key.
- A `Contract`, `Transaction` and `Package` print a placeholder and refuse serialization (the key is personal data). After a read error the package so far is yielded with `MissingTrailer`, then the error.

### 3.4 Issues

An error means "it cannot continue" or "the call failed". Everything else is an issue on the record or package.

```go
type Issue struct { Kind IssueKind; Line int; RecordType, Part, Field string }  // portfolio.Issue has no Part and no Field: it works without layouts; its RecordType is set only for a type the catalog knows
// Record:  RecordUnknown, LayoutAmbiguous, NumberEmpty, DiscriminatorMismatch, FallbackUsed, RecordTooShort, RecordTooLong,
//          SuspectCharacters (control characters or unassigned bytes in the set the file is read with), LineCut, VersionUnknown, RecordTypeInvalid
// Package: MissingHeader, MissingTrailer, InsurerMismatch, PolicyNumberEmpty, ContractAmbiguous,
//          HeaderPartWithoutHeader, TransactionUnclosed, TransactionTrailerWithoutHead
```

`VersionUnknown` is a **record** issue on the header record 0001 (`Choice.VersionUnknown`): one of its slots names a version of a record type and line that the catalog does not describe, newer or older, or holds bytes that are no version. It is the evidence for the whole package and reported once; the records after it are read with the layouts of the newest version below the one named, else the newest, and are only `VersionGuessed`. With the catalog of release 2023 alone, files of older releases report it on their header: a field may have moved, nothing more. A blank slot is no claim and no issue. **Package boundaries** are one rule in `internal/boundary` (not public API), `boundary.Of`: a 0001 of part 1 or a blank part number starts a package, 0001 of another part joins the header, 9999 ends, 3001 starts and 3999 ends a broker statement; the reader and the portfolio use it.

`RecordTypeInvalid` is a **record** issue: the first four bytes of the record, blank-padded like `Record.RecordType`, are not four digits. It needs no catalog and no encoding (the digits are the same bytes in every set), so EBCDIC cannot pass silently. It covers text lines, blank lines and records cut off before their type (those also report `RecordTooShort`); it does not cover the remainder of a cut line (`LineCut`; not at a record boundary), but its first piece. An empty record (a file of only a line ending, 0x1A or a byte order mark) reports it like an empty line. One issue per record, with no `RecordType` or `Part` (foreign bytes). **One rule hides foreign bytes: `Record.HasRecordType`** (four digits at a record boundary); `portfolio.Issue.RecordType` is "" unless it holds, so the content of a cut remainder that starts with digits is never quoted.

### 3.5 Check

What the check showed on real files is in `docs/edge-cases.md`, "gdvcheck".

```go
package check // github.com/schroeer-haren/gdv/check

func File(r io.Reader, opt ...gdv.Option) iter.Seq2[Finding, error]                       // error only on I/O, once, then the end; the built-in description unless gdv.WithCatalog
func Package(p *portfolio.Package, opt ...gdv.Option) []Finding                           // for callers that already read packages

type Finding struct {
	Rule             Rule          // type Rule string: the name is the value
	Severity         Severity      // Info < Warning < Error (the zero value is no level)
	Line             int           // the record's line; 0 for a finding of a package that has no record to point at
	RecordType, Part string        // only from a layout, or a type the catalog has layouts for: four digits that no layout names may be a policy number
	Field            catalog.Field // zero for a finding about a record or package
	Guessed          bool          // the layout behind a field finding is a guess: then at most a warning
}
```

- **A finding holds no byte of the file**, so it needs no redaction and has no JSON tags; the command writes its own object. The order is: the findings of the records by line, field position and rule name, then those of the package. `File` yields them package by package. A nil catalog reads records without layouts: framing and package findings only; `Package(nil, c)` and the zero package give none.
- **Composition, not duplication.** Every `gdv.IssueKind` and `portfolio.IssueKind` is the rule of the same name (a test walks them all up to the fallback of `String()`); a new kind without a rule fails. Rules of `check` itself: `FileEmpty` (a file of no byte: a cut transfer must not pass, a warning), `CatalogUnusable` (a check asked to use a nil catalog, `gdv.WithCatalog(nil)`: nothing was checked, an error), `TypeUndescribed` (four digits the catalog has no layout type for; the finding does not name them), `TrailerCountMismatch`, `NumberInvalid`, `NumberLeftAligned`, `NumberBlank`, `NumberBlankPadded`, `DateInvalid`, `DateBlank`, `DateBlankPadded`, `SignInvalid`, `KeyUnknown`. The severities are in `rule.go`; rule names and JSON keys are renamed only with an entry in `CHANGELOG.md`.
- **One rule per fact.** Whether a value is a number, a date or a sign is decided by `Value.Magnitude` (the form of a number), `Value.Date` and `Value.Decimal` (the sign); the check only classifies: a number that is too large for `Magnitude` is valid (27 and 42 digit motor sums), blanks only is `NumberBlank`, digits followed by blanks `NumberLeftAligned` (a habit seen in practice, a warning), other characters or blanks between digits `NumberInvalid`. A sign field is checked once, as `SignInvalid` of its amount (not as a key); an amount that is always negative has no sign to check. A key is checked only in a filled field with a table (`Value.KeyListed`).
- **A field finding on a guessed layout** (`VersionGuessed`, an assumed part number, the fallback layouts, a weak discriminator that disagrees) is at most a warning and has `Guessed`. A field that reaches over the end of a short record is not read; a record that is too long has no layout.
- **`RecordUnknown`** is an error where the catalog has layouts for the record's type and line of business and none fits, and a warning where it has none for that type and line (an old line the catalog lacks). **`TrailerCountMismatch`** compares the count of the 9999 (bytes 5 to 14, read from the layout) with the records strictly between the last header record and the trailer, of every type, a piece of a cut line not; it is an info in a package with transactions, is not compared for statements, and an unreadable count is a number finding only.
- **Pitfall.** Files in practice carry habits that are no corruption (0362 "Tagegeld" left aligned, keys that no table lists), so a normal delivery has no error but many warnings; `-strict` would fail it. The sums of the trailer are measured and not checked (edge cases).

`cmd/gdvcheck`: `gdvcheck [-catalog file] [-encoding latin1|latin9|cp850|cp437|windows1252|utf8] [-format text|json] [-strict] [-info] [-all] [file|-]...`. Exit 0: no error (with `-strict` no warning either); 1: there is one; 2: wrong usage or a file or the catalog cannot be read (also in the middle of a file, after its findings are printed; 2 wins over 1, and an unreadable file does not stop the others). Text: `name:line: error NumberInvalid 0200 part 1 field "Betrag" pos 98 len 12`, then a summary with the count of every rule; JSON: one object per finding, then `{"summary": …}`. `-encoding utf8` is for a file that a program saved as UTF-8: it is read back as the ISO-8859-1 bytes it was (`internal/latin1`, the whole file in memory). The summary counts the files and those that could not be read ("2 files, 1 unreadable"). At most 100 findings of a rule are printed per file (an EBCDIC file has one per record), `-all` prints every one; info findings only with `-info`; the summary counts all of them. Messages name paths, never content.

## 4. Guarantees

**Lossless.** A `Record` holds payload bytes and line ending. For every input, even garbage: read and written gives the same bytes.

**Framing.** After an optional BOM (kept, not part of the payload; a file of only a BOM is one record without payload) the first 4 KiB decide; line endings and 0x1A at the very end of the file do not count. No LF: block mode (records of 256 bytes). An LF at the last or last but one byte of a 256-byte stretch (offset 256·k−1 or 256·k−2: lines of 254 or 255 bytes with LF, 254 with CRLF) is a line ending: line mode. Any other LF is a short or long line or a line break inside a MIME record: block mode only if the bytes at offsets 0, 256, 512 … of the window all begin with four digits, otherwise line mode (lines of 256 or 257 bytes are found this way, since the byte at offset 256 is then a line ending or the start of a line that does not begin with four digits). Lines of another length made only of digits cannot be told from blocks. LF or CRLF end a line, a lone CR is content (a CR-only file is therefore cut as blocks, wrongly; a short file with a single record over 256 bytes is cut into blocks, too). Line endings and 0x1A that close the file (up to 1 KiB) belong to the `ending` of the last record, so the Writer gives them back; a last record of exactly 256 bytes keeps its last byte. Lines over 4 KiB are cut into records of 4096 bytes; the first reports `RecordTooLong`, each later one `LineCut`, none gets a layout (they do not start at a record boundary). **9950/9951:** the original wording was "an earlier line ending counts as content if another follows after byte 256". The reader joins a shorter line of these types with the following lines, endings included as content, if the sum is exactly 256 bytes and bytes 248–255 are digits and byte 256 is a digit (sequence and part number). This is our reading of the record description (`ds9951.htm` on gdv-online.de/vuvm, not re-checked here) and **not proven against real MIME records**. Shorter records are read as if padded with blanks (a field beyond the end reads as blanks, `Raw` of it too); **longer ones get no layout**, because after the first UTF-8 umlaut all positions are wrong. An I/O error is kept until the records before it are delivered, then yielded once.

**Character set** is never guessed, only reported. Cutting happens on bytes.

**Data protection.** Errors and issues never contain contents; the record type only if the catalog knows it. `Value`, `Record` and `Contract` hide themselves under `%v`, `%#v` and `slog`; `json.Marshal` returns an error instead of silently `{}`.

**Limits.** Lines above 4 KiB are split without loss, catalog at most 8 MiB, no panic. The reader needs the same amount of memory for every file size.

**Concurrency.** Catalog and layouts are shareable; reader, writer and package belong to one goroutine.

## 5. Catalog

JSON, gzip: format number, sources (date, SHA-256 of the pages), layouts, tables; measured at 136 KB for the portfolio. The hash is needed because "release 2023" circulates in several versions.

**File format.** One JSON object in one gzip stream: `format` (number, now 5), `sources` (`name`, `date`, `sha256`, optional `url`), `layouts` (`recordType`, `lineOfBusiness`, `part`, `partPos` (0 = the part carries no part number), `version`, `discriminators` (`pos`, `values` as a list, `weak`), `fields` with `name`, `pos`, `len`, `kind` as the words `alphanumeric`, `numeric`, `date`, `decimals`, `table`) `linesOfBusiness` (`code`, `group`, `noLineRecords`, sorted by code), `tables` (`name`, `entries` with `key`, `text`, in the order of the description), `releases` (`date`, newest first, `versions` with `recordType`, `line`, `version`, sorted by record type and line) and `headerSlots` (`headerVersion`, `part`, `pos`, `recordType`, `line`; by header version, then as given); a field has `filler` if it is one (format 3) and `alwaysNegative` if it is (format 4, because a reader without it would read the amount positive) and `decimalsUnstated` if no page states its decimals (format 5, because a reader without it would read the digits as a whole number). The file structs are separate from the Go types, so renaming a Go field never changes a file.

- `Load` reads at most 8 MiB unpacked (`ErrFileTooLarge`; the limit cuts the reading, so a gzip bomb costs at most that much memory), then builds the catalog with `New`, so a file is checked like hand-made data. A format number other than the one written (also a missing one) is `ErrFormat`; **unknown JSON fields are ignored**, so a newer catalog can add information without breaking older readers, and every incompatible change raises the number.
- `Save` is deterministic: lists keep their order, no map is written, gzip has no time or name. That holds for one version of Go, since the compressor is not promised to stay the same: compare the unpacked JSON, not the file. `catalog/testdata/format3.json` (invented) is the contract of format 3: a test unpacks what `Save` writes and compares it with that file, another loads it. Format 1 (one `value` per discriminator) and format 2 (no releases, no header slots) are refused with `ErrFormat`: read as format 3 they would choose by the newest version alone; `format1.json` and `format2.json` stay as the input of that test, so files written by earlier builds must be created again. `Load` reads the first gzip member only.
- **What may change without a new number:** fields that only inform (a source, a comment) may be added: the optional `source` of a layout and `url` of a source (a link, checked by `New`: `https://`, at most 256 bytes, no blank) came that way, and a file with them stays at its format number. A field that changes how a record is read or a layout is chosen (`weak`, `partPos`, the lines of business, `decimals`, `kind`, `table`); format 3 carries all of them and always writes them (`releases` and `headerSlots` too, as lists that are left out when empty), without a default to omit is part of the contract of its format number: it needs a new one, because an older reader would ignore it and read wrongly without noticing.
- Text in a catalog must be valid UTF-8 (`New` refuses anything else), because JSON would replace the bytes and save then load would give another catalog. A table key is compared exactly: "1" is not "01". A layout version is `digits.digits` without leading zeros (or empty), so versions compare as numbers (2.10 is newer than 2.9) and have one spelling; a release date is `YYYY-MM-DD`, given once; every source needs its SHA-256 as 64 lowercase hex digits. Errors of `New` and `Load` name layout, field and table by number and never repeat a string of the file.
- References are checked: a field naming a table that does not exist is an error in `New`; so are two tables of one name and a table without a name. **A key may appear twice in one table** (the official 2023 description has this, e.g. a country table): `Table` yields every entry in order, `Meaning` answers only if all entries for the key agree and says false otherwise. Duplicate **field** names stay allowed (the GDV repeats them): `Field(name)` says `ErrAmbiguous`.
- `Value.Meaning` is the table text of the field's text; for numbers, blanks in front read as zeros (" 1" is "01"), as in `Decimal`. An empty or all-zero key is a real key if the table lists it: ask `IsEmpty` first when "not filled" must not count. `Layout.Meaning` says false for a field that is not part of the layout. **Pitfall:** the table is as of release 2023; some keys changed meaning since 2009 and the 2023 table has errors ("CHF = WIR Franc"), and files in practice hold keys that are in no table (3 % in the third-party files), so `false` is normal.

```
gdvcatalog -to catalog.gdv [-html <dir>]... [-versions Versionsverzeichnis.pdf] [-statement <dir>]
```

**Several releases.** `-html` may be given once per release; every release is built on its own, then `gdvdesc.Merge` makes one catalog of them (`./dev.sh catalog-build` gives 2005, 2007, 2009, 2013, 2015, 2018 and 2023: 657 layouts, 7 releases, 654 header slots; with the statements of `-statement`, which `catalog-build` adds, the file has 677 layouts, 18,078 fields and 269 tables)). Merge keeps the layouts of every version of every part: a layout that a newer release already has in the same version, and that differs at most in names and value tables of its fields (a later release corrects typos within a version), gives way to the newer one; any other difference stays, and `catalog.New` merges a filler with a field or refuses overlapping fields. `gdvdesc.MergeReleases` knows the page version of each layout and refuses pages of different versions that have different fields; `catalog.New` knows no page versions. Before that, `Merge` gives every layout the weak discriminators (the copy of the part number) of the layouts of the same part and version that sit on a filler of it: a later release may add the copy to a version (0220.140 part 2 in 1.5, since 2013), and `catalog.New` can only merge two descriptions whose discriminators agree; with the copy on one only, every record of the part would fit both and be `Ambiguous`. Lines of business and value tables are those of the newest release (**`Meaning` is the text of the newest release that describes the table**); a table that only an older release has, and a line that only an older directory lists (041 and 029 of 2007 and 2009, listed without a group; 2007 lists no line that 2009 does not), are kept, the line as `NoLineRecords`: nothing says which records it uses, so it never gets the fallback layouts. The directory of 2009 itself leaves the column of group texts empty for 92 of its 129 lines; S5 reads the empty text for that release alone and gives a line `NoLineRecords` unless it has pages of its own in 0210, 0211, 0220 or 0221. The page reader ignores HTML comments (2009 hides two footer rows in every page), puts rows that a page lists out of order (2007: one page) in the order of their numbers when the addresses follow them, and takes a menu title that ends the title of its page for the page (2007: Anlage 30). A table of the pages that no field uses (Anlage 29 of 2007) is kept. Supplements are written for releases: a row names the releases it was written for (`scope`), is not looked for in another, and a description without a date is read as 2023. **With `-versions`** (the official version directory, as PDF through `pdftotext`, or its text) the version of every **page** in every release is compared with the directory column of the same date (subtype and part of life from its columns; `catalog-build` passes it when the PDF is in the cache) and the differences, the rows it could not read and the pages without a row are reported (not fatal; `docs/edge-cases.md` lists the known ones). **Release 2005** has pages like the later ones (read with four relaxations that only 2005 needs: "Abschnitt:" and "Anlage:" as the label of a title, the title of the indexes as a paragraph, the menu link in the title cell, group rows of six cells). Its one appendix that it links and no release publishes (Anlage 22) and 15 amounts that it states with two decimals where 2007 to 2023 state none are settled by S11 and S8 rows (`docs/edge-cases.md`).

`gdvcatalog` (`internal/cmd/gdvcatalog`) loads nothing from the network. It reads the HTML pages (`-html`, default `${GDV_DATA:-~/.cache/gdv}/source/rel2023`, the directory `./dev.sh catalog` fills), builds the catalog with `gdvdesc.Build`, checks it with `catalog.New` and writes it through a temporary file next to the target, so that a failure leaves no file (exit 1; 2 for wrong usage, 0 for success; a repeated flag, an unknown flag or a file name without flag is wrong usage).  `./dev.sh catalog-build` runs the command on the cache. `./dev.sh catalog` fetches into `~/.cache/gdv` (the samples, the 161 record pages and 70 appendix pages with their two indexes, from the manifest `scripts/sources.tsv` with a SHA-256 per file; `GDV_OFFLINE=1` only checks them). **Supplements** (subtype positions, the line code behind each group text of Anlage 1 such as "Transport" → 190, split collective fields, header versions) are in `internal/gdvdesc`, in our own words; each names its evidence (position, length, field name, phrase of the remark), checks it in the description, and `Build` fails with a `SupplementError` naming the supplement (`S1` … `S13`) and the source page when the evidence is gone, or when a supplement finds no part to apply to; a text a supplement does not know (group text of Anlage 1, header slot) is `ErrUnknownText`. Tests check every evidence phrase and every mapping row against the cached official pages (skipped without them, an error with `GDV_REQUIRE=1`). **Pitfalls of `internal/gdvdesc`:** positions follow the order and lengths of the fields (a stated position that disagrees is a gap or overlap error naming the position); a placeholder of length 0 takes the rest up to 256, in the middle too, and is dropped if the rest is 0; the part number is the field named exactly "Satznummer"; tables are named `anlage-<n>` or `<page>/<part>/<field number>` and equal inline entries share the first; the header slots (S6) are resolved by `Build` and become `Data.HeaderSlots` of the header version the page of 0001 states (several versions of 0001, or none, is `ErrDescription`); `Description.Release` (the date of the release as an ISO date, from `gdvdesc.ReleaseDate` of the date the source states; a date that is not `DD.MM.YYYY` is an error) turns the versions of the parts into `Data.Releases`; **the version of a record type and line is that of its newest page**, and every layout of it gets that version: 0220.580 has pages of 1.1 (subtype 01) and 1.2 (subtype 2), and the header can hold only one of them (unproven: that files in practice say 1.2; no sample file has building savings), while a reading by page version would lose the 1.1 page for a header that says 1.2; a page without a version next to one with is `ErrDescription`; a `Placeholder` becomes a `Filler` field (a field only named "Leerstellen" does not); the decimals supplement (S8) has 20 gap rows with the evidence per group (P: the page states "(12,2)" or "(3,2)" without the word; R: the 9999 pages of 2002, 2005 and 2007 state "(12,2 Stellen)"; S: the siblings of 0410 state "(9,2 Stellen)"; T: sibling amounts of the same part and of the extension record state it; V: the eight rates of 2007, five evidenced by the page of the same version and three by the same fields in later pages), one row that decides a dispute (the remark of 0230.140/1 "Beitrag in Währungseinheiten" states two different decimals in 2013, the page reader marks the field `Field.DecimalsDisputed` instead of choosing, and only that row decides it) and four fields that no page states (0220.684 part 2 "Versicherungssumme in WE" and the three "Anteil an den Bewertungsreserven"), which are marked `Field.DecimalsUnstated`; a source that states other decimals breaks the build; the copy of the part number at 256 (S3) is named like the number itself in 2013, so a field named "Satznummer" at the place of a weak discriminator is that copy and no second part number; the header slots (S6) are every row of three bytes of the header page, with or without the "- " of a group (release 2013 has ten without it, under no heading, three of which name a record type with lines and no line: their text names it), every slot keeps its text in `Slot.Name`, and a slot of a record type with lines that names no line and has no known heading or text is an error in every release; S9 drops the value table of "Pflegegrad benötigt" in 2018, whose page has names without keys; a subtype of two digits (life 13, building savings 01) becomes one discriminator with two `Values`.  **Pitfalls of `internal/gdvhtml`** (the pages as main input; details and numbers in `docs/edge-cases.md`): `Read(fsys)` takes the flat directory of the pages, follows the two indexes (`samenue.html`, `anlmenue.html`) and checks every page against its row (address, title, version, date); the rows are scanned with patterns, not parsed as HTML, because empty cells are written `<td …../../td>`; a page must declare ISO-8859-1 and hold no byte from 0x80 to 0x9F; the rows of a part keep the order of the page, except that rows listed out of order are put in the order of their numbers when their addresses follow the numbers (release 2007, one page); a row of a shape the reader does not know is an `ErrFormat` naming page, part and row, never the text; the filler is the row "Leerstellen" with its remark, the rows named "- …" are group members (marker dropped), and on the header page the rows of three bytes are the version slots, marked or not; a value table in a remark is told from prose by the line break after "="; decimals come from the remark (five forms), from the field an "s. Erläuterung" names, or from S8; the source of the catalog is the date of the release and a SHA-256 over the names and hashes of all pages read.

**The built-in catalog.** `catalog.Default()` is made once (`sync.Once` inside the function, so that a program that only imports the types does not link the data: a test builds one and looks at its symbols; measured 9 ms, 2.7 MB of heap) by `New` from Go values in `catalog/data_*.go`: one file per record type (a type that does not fit 700 KB after gofmt is split by line of business, then halved: `data_0220_010_a.go`), `data_tables.go` (the value tables, each with the page of its appendix in the newest release that has one), `data_index.go` (sources with their index pages, lines of business, releases, header slots, the list of the layout functions). Each layout has a doc comment (record type, part, line, version, **the releases that described it and the link of the newest of them**, taken from the origins of the build, not from the version number) and `Layout.Source()` returns that link; `Source.URL` is the index page of a release (`rel<year>/samenue.html`, statements `vmabrech/rel2005/`). **Where a supplement of `internal/gdvdesc` changed or completed the description** (S1, S2 to S4, S7, S8 and T2, S9, S11, S12, S13), the build records a `gdvdesc.Note` with the exact identity of the layout (`PartIdentity`: record type, line, part, version, hard discriminators), the position and name of the field and the release; the generator writes it as a comment above that field (or the layout), with the supplement, the releases and the pointer to the evidence in `docs/edge-cases.md`, and **fails** if a note finds no layout, no field at its position, another name (for a note of the newest release that described the layout; older releases' names are replaced by later corrections) or, for S8, other decimals. S5 (lines of business) and S6 (header slots) are commented once each in `data_index.go`. **The code is the source of truth after the transfer**: `gdvcatalog -go-dir <empty dir> -go-date <day>` (`./dev.sh catalog-gen`) writes it and never overwrites a file; a future release is generated into a directory of its own and merged by hand. The generator reads `Catalog.Data()` (the merged catalog), so the files hold 677 layouts. Equality with the build was proven once (the layouts, tables, sources, lines, releases and slots of `Default()` equal those of the catalog file of the same pages, links included). The pre-commit hook needs no exemption for these files: they hold German field names and value texts, none of the markers of the official files, and stay below 1 MB each. **The readers use it by default:** `NewReader`, `NewFileWriter`, `NewHeader`, `check.File` and `check.Package` take no catalog; `gdv.WithCatalog(c)` names another (nil is `ErrInvalidOption`; the zero catalog `new(catalog.Catalog)` gives no layouts), `gdv.CatalogFrom(opt...)` says which one options select, so the checks read the description of the reader.

## 6. What is not built

BiPRO transport; mapping to the fields of an application and domain interpretation; Go structs per record type; detecting the character set; switching by release; sums of the trailer 9999 (measured, no rule: section 3.5; the caller sets the totals of the builder); order and multiplicity of the records by the logical structures (level (c) of the check, not built); application data for life insurance (a separate XML format of the GDV from 2005, XSD version 1.0, not a 256-byte record: not built as long as no insurer delivers it).

## 7. Tests

Everything runs locally; nothing depends on remote runs.

| Level | Content | Runs |
|---|---|---|
| Unit, examples | public API against mini catalogs from `catalog.New` | always |
| Fuzz | round trip byte-identical, no panic, `Load` with garbage | seeds always, long runs via `./dev.sh fuzz` |
| Positions | all 5,400 fields and 214 part numbers against the HTML pages, **mandatory** | local `check`, with catalog |
| Completeness | fill and read every field of every part; every generated record finds its layout, except the accident pairs | local `check`, with catalog |
| Consumer positions | the 27 field positions that a typical consumer reads, as a table (`TestRealCatalogHasTwentySevenConsumerPositions`) | local `check`, with catalog |
| Catalog checks | both sample files get a layout for every record; a record made from each of the 232 layouts finds it; supplements break loudly (`internal/cmd/gdvcatalog`, `internal/gdvdesc`) | local `check`, with catalog |
| Third-party files | 37 files linked in `scripts/sources.tsv`: read without error, round trip byte-identical, 3,202 records of which 3,154 have a layout and 48 are explained one by one (`docs/edge-cases.md`, "Third-party files"); a hand-written table of counts per file | local `check`, with catalog |
| Mutation | 85 % in `gdv`, `catalog`, `portfolio` | before release |

**Mandatory tests with the catalog:** the tests that need the catalog run in the local `./dev.sh check`. If the catalog is present, they run; if it is missing, they are visibly skipped, and `GDV_REQUIRE=1` turns the skip into an error. `check` sets `GDV_REQUIRE=1` when the catalog is there. The completeness test uses the catalog as its specification and therefore partly checks itself; independent are the HTML pages and the positions of the consumer table. gdv.xport is dropped as a comparison of positions: it is built from the same description.

**Coverage:** `gdv`, `catalog`, `portfolio` and `internal/*` 95 %, `cmd/*` and `internal/cmd/*` 70 % (`scripts/coverage-threshold.txt`; measured: `internal/cmd/gdvcatalog` 94.8 %, the internal packages 99 to 100 %).

**Fixtures.** Purely invented files in the real format are in the repo under `testdata/fixtures/`: one per line of business with layouts of its own, the lines that use another line's layouts, one per older release, mixed versions, application, commission statement, claims and collection, MIME, every framing and encoding, and one file per defect (`broken/`). They hold only data, no field names or descriptions, and every value is invented by the generator `internal/fixture` (own SplitMix64 stream per fixture seeded by its name, own word lists, postal codes of the unassigned range 00xxx, IBANs with bank code 00000000, no floats, no map order). The generator writes every record through the public builder and `FileWriter` (section 3.2); only whole-file defects (`broken/`), framing (byte order mark, end-of-file character, UTF-8) and the records of `groups.gdv`, whose line of business the builder locks to its layout, are assembled from `Bytes()` beside the writer. The generator needs the catalog and runs locally (`./dev.sh fixtures`); `testdata/fixtures/MANIFEST` holds the SHA-256 of every file and of the catalog they were made from, and `check` regenerates the files byte for byte when the catalog is present (visible skip without it, an error with `GDV_REQUIRE=1`). A test with a hand-written table says what each fixture proves (issue kinds and counts, contracts per package; `brokenWants`); the completeness test (all 657 layouts of the seven releases and of the statements, every field set and read back) runs in memory and commits nothing. Measured: 60 files, 300 KB, 700 records in the 25 files of lines. A copy-protection test compares the fixtures with the official sample files and third-party files of the cache (counts only). The fixtures are used for round trip, framing and grouping.

**Final documentation:** `README.md` (purpose, installation, quick start, what is supported, limits, privacy, the description and its rights, license) the package documentation (`go doc`: `gdv`, `catalog`), and in `docs/`: `architecture.md` (this document) and `edge-cases.md` (what the format gets wrong). There is no separate getting-started file: the README quick start and the `Example` in the package documentation are it.

## 8. Decisions

| Chosen | Rejected | Reason |
|---|---|---|
| Generic layer, only values are typed | 232 generated structs | generated code would be the field list and could not go into the repo |
| Catalog at run time | built in as Go source, derived from the public pages | see NOTICE for the rights |
| One catalog with the versions side by side, chosen by the header | one catalog per release; a catalog of 2023 with an issue on a newer version | positions are stable (one shifted discriminator in 14 years), but old files must not be read with fields of 2023 where a field moved, and a mixed delivery needs both |
| Ambiguous or empty number → no layout, unless occupied | best match | wrong values go unnoticed |
| Addressing by position | by name only | names change and are duplicated |
| Contract = policy number + sequence number + line of the 0200 (the insurer is no part of the key) | insurer + policy number + sequence number | the FAQ names policy number and line at level 0200; the insurer changes inside bundles; lines of other records (051, 053, 000) must not tear a motor contract apart |
| Public builder with a read-back in the file writer | fixtures only, internal; a computed trailer; a value-table check in the builder | a user who exports needs it; the read-back catches a layout of another version or a line the group does not take with one rule; sums are prose of the description, tables are those of the newest release |

## 9. Open questions

1. **Ask the GDV about redistribution?** Recommendation: now; nothing depends on it, but the answer takes time.
2. **A real commission statement file (3001):** none was available to the project. A file from an insurer would be the only evidence for the places of the part numbers and the version slots, so this part stays unverified.

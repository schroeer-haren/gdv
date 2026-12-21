# Checking files: `check` and `gdvcheck`

`check` (and the command `gdvcheck` on top of it) validates a GDV file against the built-in description and reports every
deviation as a finding. A finding names the rule, the severity, the line, the record type, the part and the field of the
catalog: never a byte of the file, so a report carries no personal data.

## What is checked

| Level | Checked | Why |
|---|---|---|
| (a) framing, packages, the count of the trailer 9999 | yes | everything the reader and package `portfolio` already notice, plus the count |
| (b) fields: numbers, dates, signs, value tables | yes | the reading rules exist (`Decimal`, `Date`, `Meaning`); the check only classifies |
| (c) order and multiplicity of the records (the logical structures) | no | the structures are published as PDF; real files do not all follow one order (type-sorted files are common), so a rule would be a guess |
| sums of the trailer 9999 | no | the page names the summed fields, but no rule is proven |

Not checked either: alphanumeric content (only `SuspectCharacters`), fillers, year ranges (that is the caller's policy), amounts that
are always negative (no sign byte by design), and the header dates with "00".

## Severity

`Error` means the bytes contradict every release the catalog holds. `Warning` is a deviation that files in practice commit, or a
rule with a single source. `Info` is a case the library cannot decide, or one in which the file departs from the description in a way
the GDV's own sample file shares. A field finding on a record whose layout is not certain (`Finding.Guessed`) is at most a warning.
The consequence: on files from insurers most findings are warnings, so failing a delivery on any finding rejects files that every
other reader accepts. Severities are ordered `Info < Warning < Error`.

| Rule | Severity | Reason |
|---|---|---|
| `RecordTooShort`, `RecordTooLong`, `LineCut`, `RecordTypeInvalid` | Error | 256 bytes per record, stated on every page |
| `RecordUnknown` | Error, Warning when only the fallback layouts were tried | the record's line has no layouts of its own, so a broken record cannot be told from an old line the catalog lacks |
| `TypeUndescribed`: four digits the catalog has no layout for (an insurer's own 0800) | Warning | insurers add their own types |
| `SuspectCharacters`, `NumberEmpty`, `DiscriminatorMismatch`, `VersionUnknown` | Warning | hints, common in files |
| `LayoutAmbiguous`, `ContractAmbiguous`, `FallbackUsed` | Info | the limit of the library; the fallback is normal (shown only with `-info`) |
| `MissingHeader`, `MissingTrailer`, `HeaderPartWithoutHeader`, `TransactionUnclosed`, `TransactionTrailerWithoutHead` | Error | a package is exactly one header and one trailer |
| `InsurerMismatch`, `PolicyNumberEmpty` | Warning | the FAQ asks for a new package per insurer; insurers report the change inside bundles |
| `TrailerCountMismatch` | Error; Info in a package of application data | see below |
| `NumberInvalid`: not a number and not blank (other characters, blanks between or behind digits) | Error, Warning when guessed | numbers are right-aligned with leading zeros |
| `NumberBlank` (all blanks) | Info | the initial value is 0, but blanks occur in every source, also in the GDV's sample file |
| `NumberLeftAligned` (digits followed by blanks) | Warning | the scale of such a number is unclear unless it is zero |
| `NumberBlankPadded` (blanks before digits) | Warning | rare |
| `DateInvalid` | Error | "DDMMYYYY", initial "00000000"; day or month "00" is valid |
| `DateBlank` (all blanks) | Info | same reasoning as `NumberBlank` |
| `DateBlankPadded` (some parts blank) | Warning | seen in files |
| `SignInvalid`: the amount reads, the sign byte is not "+", "-" or blank | Warning | one source, no file with the case |
| `KeyUnknown`: a filled field with a value table, key not in it | Warning | the tables are those of the newest release; keys of old releases miss |
| `KeyZero`: a field with a value table that holds only zeros (blanks around them aside) which the table does not list | Info | mostly "not stated"; as warnings they buried the findings that matter. A zero that the table lists is no finding; a field of several keys is `KeyZero` if every unlisted key is zeros |
| `FileEmpty` | Warning | nothing was delivered, or the transfer was cut before the first byte |
| `CatalogUnusable` | Error | the check was asked to use a description that cannot be used; nothing was checked |

A new issue kind of `gdv` or `portfolio` without a rule fails a test, so the lists stay complete.

## The count of the trailer

The trailer 9999 field "Anzahl der Sätze" (bytes 5 to 14) counts the records of the package between header and trailer, "ohne
Vor-/Nachsatz": every record type, unknown ones included, but not the header records 0001 and not the trailer. A record cut by a line
break (`LineCut`) is counted once. An unreadable count is `NumberInvalid` and no comparison; a trailer cut before byte 14 is
`RecordTooShort` only.

## The command

```
gdvcheck [-catalog file] [-encoding latin1|latin9|cp850|cp437|windows1252|utf8] [-format text|json] [-strict] [-info] [-all] [file|-]...
```

- Exit status: 0 if no finding is an error (with `-strict`: no warning either), 1 if there is one, 2 for wrong usage or a file that
  cannot be read; 2 wins over 1. One unreadable file does not stop the others.
- Text output: `name:line: error NumberInvalid 0200 part 1 field 22 "Beitrag" pos 98 len 12`, then a summary per rule. JSON output is
  one object per finding (`file`, `line`, `severity`, `rule`, `recordType`, `part`, `field`, `pos`, `len`, `guessed`), then one
  `{"summary": ...}` object.
- At most 100 findings per rule and file are printed (a file in EBCDIC has one `RecordTypeInvalid` per record); the summary counts
  all of them, `-all` prints every one.
- Without a file argument, or with `-`, standard input is read.

## Privacy

The tests prove it in two ways: a file with a marker in every field must not show the marker in any output, also not on the error
path, and no field text of four or more characters of any test file may occur in the output.

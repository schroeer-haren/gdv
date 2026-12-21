// SPDX-License-Identifier: MIT

package check

// Rule names the kind of a finding. The name is the value: the CLI prints it and
// the JSON holds it, so a rule is renamed only with an entry in CHANGELOG.md.
type Rule string

// Rules of the framing and the package: one for each issue kind of package gdv
// and of package portfolio, under the same name. Their severity is in
// docs/check.md.
const (
	RecordTooShort                Rule = "RecordTooShort"
	RecordTooLong                 Rule = "RecordTooLong"
	SuspectCharacters             Rule = "SuspectCharacters"
	LineCut                       Rule = "LineCut"
	LayoutAmbiguous               Rule = "LayoutAmbiguous"
	NumberEmpty                   Rule = "NumberEmpty"
	DiscriminatorMismatch         Rule = "DiscriminatorMismatch"
	FallbackUsed                  Rule = "FallbackUsed"
	RecordUnknown                 Rule = "RecordUnknown"
	VersionUnknown                Rule = "VersionUnknown"
	RecordTypeInvalid             Rule = "RecordTypeInvalid"
	MissingHeader                 Rule = "MissingHeader"
	MissingTrailer                Rule = "MissingTrailer"
	PolicyNumberEmpty             Rule = "PolicyNumberEmpty"
	ContractAmbiguous             Rule = "ContractAmbiguous"
	TransactionUnclosed           Rule = "TransactionUnclosed"
	TransactionTrailerWithoutHead Rule = "TransactionTrailerWithoutHead"
	HeaderPartWithoutHeader       Rule = "HeaderPartWithoutHeader"
	InsurerMismatch               Rule = "InsurerMismatch"
)

// Rules of this package.
const (
	// FileEmpty is a file without a record: nothing was delivered, or the transfer was cut before the first byte.
	FileEmpty Rule = "FileEmpty"
	// CatalogUnusable is a check that was asked to use a description that cannot be used (a nil catalog, gdv.ErrInvalidOption) or
	// that cannot be made (the built-in one, which a test excludes): nothing was checked, so it is an error and not a silent pass.
	CatalogUnusable Rule = "CatalogUnusable"
	// TypeUndescribed is a record of four digits that the catalog has no layout
	// for (an insurer's own 0800).
	TypeUndescribed Rule = "TypeUndescribed"
	// TrailerCountMismatch is a trailer 9999 whose count of records is not the
	// count of the records of its package; an info in a package of application
	// data (transactions), where the one sample of the GDV disagrees.
	TrailerCountMismatch Rule = "TrailerCountMismatch"
	// NumberInvalid is a number that has other characters than digits and blanks
	// in front, or blanks between its digits.
	NumberInvalid Rule = "NumberInvalid"
	// NumberLeftAligned is a number of digits followed by blanks: the scale of
	// such a number is unclear unless it is zero.
	NumberLeftAligned Rule = "NumberLeftAligned"
	// NumberBlank is a number of blanks only.
	NumberBlank Rule = "NumberBlank"
	// NumberBlankPadded is a number with blanks in front of its digits.
	NumberBlankPadded Rule = "NumberBlankPadded"
	// DateInvalid is a date that is none.
	DateInvalid Rule = "DateInvalid"
	// DateBlank is a date of blanks only.
	DateBlank Rule = "DateBlank"
	// DateBlankPadded is a date with some parts blank and others filled.
	DateBlankPadded Rule = "DateBlankPadded"
	// SignInvalid is an amount whose sign byte is neither "+", "-" nor, for a
	// zero amount, blank.
	SignInvalid Rule = "SignInvalid"
	// KeyUnknown is a filled field with a value table whose key is not in it.
	KeyUnknown Rule = "KeyUnknown"
	// KeyZero is a field with a value table that holds only zeros, which the
	// table does not list: mostly "not stated", so it is kept apart from KeyUnknown.
	KeyZero Rule = "KeyZero"
)

// severities is the severity of every rule: the highest it gets. A finding on a
// guessed layout is at most a warning, and RecordUnknown is a warning where only
// the fallback layouts were tried.
var severities = map[Rule]Severity{
	RecordTooShort: Error, RecordTooLong: Error, LineCut: Error, RecordTypeInvalid: Error, RecordUnknown: Error,
	TypeUndescribed:   Warning,
	SuspectCharacters: Warning, NumberEmpty: Warning, DiscriminatorMismatch: Warning, VersionUnknown: Warning,
	LayoutAmbiguous: Info, ContractAmbiguous: Info, FallbackUsed: Info,
	MissingHeader: Error, MissingTrailer: Error, HeaderPartWithoutHeader: Error,
	TransactionUnclosed: Error, TransactionTrailerWithoutHead: Error,
	InsurerMismatch: Warning, PolicyNumberEmpty: Warning,
	TrailerCountMismatch: Error, FileEmpty: Warning, CatalogUnusable: Error,
	NumberInvalid: Error, NumberLeftAligned: Warning, NumberBlank: Info, NumberBlankPadded: Warning,
	DateInvalid: Error, DateBlank: Info, DateBlankPadded: Warning,
	SignInvalid: Warning, KeyUnknown: Warning, KeyZero: Info,
}

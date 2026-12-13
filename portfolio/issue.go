// SPDX-License-Identifier: MIT

package portfolio

import "strconv"

// IssueKind says what is remarkable about a package. An issue is not an error:
// every record is still in the package.
type IssueKind uint8

const (
	// MissingHeader means the package starts with a record that is no header
	// (0001): the file begins with data, or data follows a trailer.
	MissingHeader IssueKind = iota + 1
	// MissingTrailer means the package ends without a trailer (9999): the file
	// ends, the reading failed, or the next header begins. A header with part
	// number 1 or none directly after data always begins a new package.
	MissingTrailer
	// PolicyNumberEmpty means a record of a contract has no policy number. It
	// belongs to no contract but stays in the package.
	PolicyNumberEmpty
	// ContractAmbiguous means a record joined a 0200 by position, because its key
	// has several contracts (0200 part 1 with different lines of business) and none
	// has the line of the record: a blank line, "000" without a bundle 0200, or an
	// unknown one. The record joins the latest 0200 before it, or the next 0200 for
	// types before 0200 (0100, 0102 ...).
	ContractAmbiguous
	// TransactionUnclosed means a transaction (0052) ends without its trailer
	// (9952): the next 0052 or the end of the package comes first.
	TransactionUnclosed
	// TransactionTrailerWithoutHead means a 9952 without a 0052 before it. It
	// belongs to no transaction and to no contract.
	TransactionTrailerWithoutHead
	// HeaderPartWithoutHeader means a 0001 of part 2 or 3 begins a package because
	// no header record comes right before it: the file starts with it, or data or a
	// trailer comes first. The part 1 is missing, which the FAQ allows for parts
	// that hold only initial values.
	HeaderPartWithoutHeader
	// InsurerMismatch means a record has another insurer number than the first
	// record of the package, usually the header. Real files change the number
	// inside a bundle. It is reported once per insurer, at its first record; the
	// records stay in the package, in contracts of their own key.
	InsurerMismatch
)

// String returns the name of the kind.
func (k IssueKind) String() string {
	switch k {
	case MissingHeader:
		return "MissingHeader"
	case MissingTrailer:
		return "MissingTrailer"
	case PolicyNumberEmpty:
		return "PolicyNumberEmpty"
	case ContractAmbiguous:
		return "ContractAmbiguous"
	case TransactionUnclosed:
		return "TransactionUnclosed"
	case TransactionTrailerWithoutHead:
		return "TransactionTrailerWithoutHead"
	case HeaderPartWithoutHeader:
		return "HeaderPartWithoutHeader"
	case InsurerMismatch:
		return "InsurerMismatch"
	}
	return "IssueKind(" + strconv.Itoa(int(k)) + ")"
}

// Issue is one remark on a package: where it is, never what the record
// contains, because the content is personal data.
type Issue struct {
	Kind IssueKind
	// Line is the line number of the record the issue is about.
	Line int
	// RecordType is the type of that record if the catalog has layouts for it,
	// otherwise "" (so also without a catalog): the bytes of a record in another form
	// (EBCDIC, text, a type cut off) and four digits that start a content line are
	// foreign and stay out of a report; the record itself reports gdv.RecordTypeInvalid.
	RecordType string
}

// SPDX-License-Identifier: MIT

package check

import (
	"errors"
	"strconv"
)

// Severity says how sure a finding is and how much it matters. The values are
// ordered, Info < Warning < Error, so callers compare with >=. The zero value is
// no severity (String says "Severity(0)", MarshalText refuses it), so a Finding that
// was never filled in is not taken for an info.
type Severity uint8

const (
	// Info is for what the library could not decide, or for what the GDV's own
	// sample file does too: nothing wrong with the file is proven.
	Info Severity = iota + 1
	// Warning is a deviation from the description that real files commit, or a
	// rule with one source.
	Warning
	// Error is a deviation that contradicts every release the catalog holds.
	Error
)

// String returns the name of the severity in lower case.
func (s Severity) String() string {
	switch s {
	case Info:
		return "info"
	case Warning:
		return "warning"
	case Error:
		return "error"
	}
	return "Severity(" + strconv.Itoa(int(s)) + ")"
}

var errSeverity = errors.New("check: undefined severity")

// MarshalText returns the name of the severity; an undefined value is an error.
func (s Severity) MarshalText() ([]byte, error) {
	if s < Info || s > Error {
		return nil, errSeverity
	}
	return []byte(s.String()), nil
}

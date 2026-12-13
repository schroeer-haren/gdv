// SPDX-License-Identifier: MIT

package check_test

import (
	"testing"

	"github.com/schroeer-haren/gdv/check"
)

func TestSeverityIsOrderedAndItsZeroValueIsNoLevel(t *testing.T) {
	t.Parallel()
	var zero check.Severity
	if zero == check.Info || zero == check.Warning || zero == check.Error {
		t.Errorf("zero value = %v is a real level", zero)
	}
	if _, err := zero.MarshalText(); err == nil {
		t.Error("MarshalText accepted the zero value")
	}
	if check.Info >= check.Warning || check.Warning >= check.Error {
		t.Errorf("order: Info=%d Warning=%d Error=%d", check.Info, check.Warning, check.Error)
	}
}

func TestSeverityNamesAndMarshalText(t *testing.T) {
	t.Parallel()
	for _, row := range []struct {
		s    check.Severity
		name string
		ok   bool
	}{
		{check.Info, "info", true},
		{check.Warning, "warning", true},
		{check.Error, "error", true},
		{check.Severity(0), "Severity(0)", false},
		{check.Severity(7), "Severity(7)", false},
	} {
		if got := row.s.String(); got != row.name {
			t.Errorf("String(%d) = %q, want %q", row.s, got, row.name)
		}
		text, err := row.s.MarshalText()
		if (err == nil) != row.ok || (row.ok && string(text) != row.name) {
			t.Errorf("MarshalText(%d) = %q, %v; want %q, ok=%v", row.s, text, err, row.name, row.ok)
		}
	}
}

// SPDX-License-Identifier: MIT

package gdv_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

func dateValue(t *testing.T, bytes string, kind catalog.Kind) gdv.Value {
	t.Helper()
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{
		RecordType: "0200", Part: "1", PartPos: 256,
		Fields: []catalog.Field{{Name: "Day", Pos: 44, Len: 8, Kind: kind}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	v, err := readOne(t, c, put("0200", map[int]string{256: "1", 44: bytes})).Field("Day")
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestDate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		bytes string
		want  gdv.Date
		str   string
	}{
		{"full date", "31012024", gdv.Date{Year: 2024, Month: 1, Day: 31}, "2024-01-31"},
		{"leap day", "29022024", gdv.Date{Year: 2024, Month: 2, Day: 29}, "2024-02-29"},
		{"unknown day", "00032024", gdv.Date{Year: 2024, Month: 3}, "2024-03-00"},
		{"unknown day and month", "00002024", gdv.Date{Year: 2024}, "2024-00-00"},
		{"unknown year, as in a main due date", "01010000", gdv.Date{Month: 1, Day: 1}, "0000-01-01"},
		{"leap day with unknown year", "29020000", gdv.Date{Month: 2, Day: 29}, "0000-02-29"},
		{"all zeros", "00000000", gdv.Date{}, "0000-00-00"},
		{"unknown year written as blanks", "0101    ", gdv.Date{Month: 1, Day: 1}, "0000-01-01"},
		{"unknown day written as blanks", "  032024", gdv.Date{Year: 2024, Month: 3}, "2024-03-00"},
		{"all blanks", "        ", gdv.Date{}, "0000-00-00"},
		{"29 February 2000, a leap year", "29022000", gdv.Date{Year: 2000, Month: 2, Day: 29}, "2000-02-29"},
		{"any calendar year, not a 1900 to 2199 window", "01011850", gdv.Date{Year: 1850, Month: 1, Day: 1}, "1850-01-01"},
		{"day 31 with unknown month", "31002024", gdv.Date{Year: 2024, Day: 31}, "2024-00-31"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d, err := dateValue(t, tt.bytes, catalog.Date).Date()
			if err != nil {
				t.Fatal(err)
			}
			if d != tt.want || d.String() != tt.str {
				t.Errorf("Date = %v (%s), want %v (%s)", d, d, tt.want, tt.str)
			}
		})
	}
}

func TestDateErrors(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"day 31 in February":   "31022024",
		"29 February, no leap": "29022023",
		"day 32":               "32012024",
		"month 13":             "15130000",
		"letters":              "0101ABCD",
		"29 February 1900":     "29021900",
		"31 November":          "31112024",
		"half a year":          "010120  ",
		"inner blank":          "01 12024",
		"sign":                 "-1012024",
		"31 April":             "31042024",
	}
	for name, bytes := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d, err := dateValue(t, bytes, catalog.Date).Date()
			if !errors.Is(err, gdv.ErrValue) {
				t.Fatalf("error = %v, want ErrValue", err)
			}
			if d != (gdv.Date{}) {
				t.Errorf("Date = %v on error, want zero", d)
			}
			msg := err.Error()
			if strings.Contains(msg, strings.TrimSpace(bytes)) && strings.TrimSpace(bytes) != "" {
				t.Errorf("error reveals content: %q", msg)
			}
			if !strings.Contains(msg, "line 1") || !strings.Contains(msg, "Day") {
				t.Errorf("error %q does not name line and field", msg)
			}
		})
	}
}

func TestDateOnOtherKind(t *testing.T) {
	t.Parallel()
	if _, err := dateValue(t, "31012024", catalog.Alphanumeric).Date(); !errors.Is(err, gdv.ErrValue) {
		t.Errorf("error = %v, want ErrValue for a text field", err)
	}
}

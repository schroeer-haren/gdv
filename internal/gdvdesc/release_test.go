// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"errors"
	"testing"
)

func TestReleaseDateTurnsTheDateOfTheSourcesIntoISO(t *testing.T) {
	got, err := ReleaseDate("01.12.2023")
	if err != nil || got != "2023-12-01" {
		t.Errorf("ReleaseDate = %q, %v, want 2023-12-01", got, err)
	}
	// Not a date as the sources write it: nothing is guessed.
	for _, bad := range []string{"", "1.12.2023", "01.12.23", "31.02.2023", "2023-12-01", "01/12/2023", "01.12.2023 ", "Release 2023"} {
		if got, err := ReleaseDate(bad); !errors.Is(err, ErrDescription) || got != "" {
			t.Errorf("ReleaseDate(%q) = %q, %v, want ErrDescription", bad, got, err)
		}
	}
}

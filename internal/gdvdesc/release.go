// SPDX-License-Identifier: MIT

package gdvdesc

import (
	"fmt"
	"time"
)

// ReleaseDate turns the date of a release as the sources write it ("01.12.2023")
// into the ISO date of Description.Release. Anything else is ErrDescription: a
// release is ordered by its date, so a guess would put it in the wrong place.
func ReleaseDate(stand string) (string, error) {
	t, err := time.Parse("02.01.2006", stand)
	if err != nil {
		return "", fmt.Errorf("%w: the date of the release is not DD.MM.YYYY", ErrDescription)
	}
	return t.Format(time.DateOnly), nil
}

// SPDX-License-Identifier: MIT

package portfolio_test

import (
	"github.com/schroeer-haren/gdv/catalog"
)

// orZero is the catalog of a test that gives none: the zero catalog describes nothing, so records have no layout (a nil one
// is refused by the options).
func orZero(c *catalog.Catalog) *catalog.Catalog {
	if c == nil {
		return new(catalog.Catalog)
	}
	return c
}

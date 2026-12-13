// SPDX-License-Identifier: MIT

package catalog

import "sync"

// Default returns the catalog of the GDV description that ships with the library: the portfolio releases 2005,
// 2007, 2009, 2013, 2015, 2018 and 2023 and the broker statements of 2005, ready to use, with nothing to
// download, read or build.
//
// It is made once, on the first call (measured: about 9 ms and 2.7 MB of heap), from Go source in this package
// (the files data_*.go, one per record type), and every call returns the same catalog. A Catalog is read-only and
// safe for concurrent use, so the result may be shared by all goroutines of a program; it must not be changed (it
// cannot be). The error is that of New, and cannot occur in a released version: a test makes the catalog.
//
// A program that never calls Default, directly or through gdv.NewReader, does not carry the data: it is linked
// only if this function is (a test builds a program that imports the types only and checks it).
//
// Where the description comes from: every layout names the page it was described from (Layout.Source) and the
// catalog names the index page of each release (Catalog.Sources); the description is published by the GDV at
// https://www.gdv-online.de/vuvm/bestand/ (one folder per release, rel2005 to rel2023) and for the statements
// at https://www.gdv-online.de/vuvm/vmabrech/rel2005/. The code was transferred from those public pages once
// and is maintained as code since; where a supplement corrected the description, a comment says so at the place.
func Default() (*Catalog, error) {
	// the state is a local of the function: a package variable that holds the generated data would keep it in every
	// binary that imports the package
	defaultOnce.Do(func() {
		d := generatedRest()
		d.Tables = generatedTables()
		for _, layouts := range generatedLayouts {
			d.Layouts = append(d.Layouts, layouts()...)
		}
		defaultCatalog, defaultErr = New(d)
	})
	return defaultCatalog, defaultErr
}

var (
	defaultOnce    sync.Once
	defaultCatalog *Catalog
	defaultErr     error
)

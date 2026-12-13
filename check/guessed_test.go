// SPDX-License-Identifier: MIT

package check_test

import (
	"slices"
	"testing"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/check"
)

var guessNumber = catalog.Field{Name: "Betrag", Pos: 50, Len: 8, Kind: catalog.Numeric, Decimals: 2}

func guessCatalog(t *testing.T, layouts ...catalog.LayoutData) *catalog.Catalog {
	t.Helper()
	frame := []catalog.LayoutData{
		{RecordType: "0001", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Satzart", Pos: 1, Len: 4, Kind: catalog.Numeric}}},
		{RecordType: "9999", Part: "1", PartPos: catalog.NoPartNumber, Fields: []catalog.Field{{Name: "Anzahl", Pos: 5, Len: 10, Kind: catalog.Numeric}}},
	}
	c, err := catalog.New(catalog.Data{Layouts: append(frame, layouts...)})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Every reason that makes a layout a guess turns the Error of a bad number into a Warning with Guessed: the part
// number assumed, the version inferred, the fallback layouts, a weak discriminator that disagrees. Each row fails
// when its reason is left out of the rule.
func TestFieldFindingsAreWarningsForEveryReasonTheLayoutIsAGuess(t *testing.T) {
	t.Parallel()
	bad := map[int]string{50: "0000x234"}
	for _, row := range []struct {
		name   string
		cat    *catalog.Catalog
		record string
	}{
		{
			"version guessed: two versions fit and no header names one",
			guessCatalog(t,
				catalog.LayoutData{RecordType: "0300", Part: "1", PartPos: 256, Version: "1.1", Fields: []catalog.Field{guessNumber}},
				catalog.LayoutData{RecordType: "0300", Part: "1", PartPos: 256, Version: "1.2", Fields: []catalog.Field{guessNumber}}),
			line("0300", '1', bad),
		},
		{
			"fallback layouts: the line has none of its own",
			guessCatalog(t,
				catalog.LayoutData{RecordType: "0210", LineOfBusiness: "030", Part: "1", PartPos: 256, Fields: []catalog.Field{{Name: "Eins", Pos: 60, Len: 4}}},
				catalog.LayoutData{RecordType: "0210", LineOfBusiness: catalog.Fallback, Part: "1", PartPos: 256, Fields: []catalog.Field{guessNumber}}),
			line("0210", '1', map[int]string{11: "777", 50: "0000x234"}),
		},
		{
			"weak discriminator that disagrees: the only layout that fits has another copy of the part number",
			guessCatalog(t,
				catalog.LayoutData{
					RecordType: "0300", Part: "1", PartPos: 256, Fields: []catalog.Field{guessNumber},
					Discriminators: []catalog.Discriminator{{Pos: 255, Values: []string{"1"}, Weak: true}},
				}),
			line("0300", '1', map[int]string{50: "0000x234", 255: "7"}),
		},
	} {
		got := check.Package(onePackage(t, row.cat, file(header(), row.record, trailer("1"))), gdv.WithCatalog(orZero(row.cat)))
		var numbers []check.Finding
		for i := range got {
			if got[i].Rule == check.NumberInvalid {
				numbers = append(numbers, got[i])
			}
		}
		if len(numbers) != 1 || numbers[0].Severity != check.Warning || !numbers[0].Guessed {
			t.Errorf("%s: %+v (all %v)", row.name, numbers, rules(got))
		}
	}
	// the same field on a certain layout is an error, so the rows above prove the downgrade
	c := guessCatalog(t, catalog.LayoutData{RecordType: "0300", Part: "1", PartPos: 256, Fields: []catalog.Field{guessNumber}})
	got := check.Package(onePackage(t, c, file(header(), line("0300", '1', bad), trailer("1"))), gdv.WithCatalog(orZero(c)))
	if !slices.Contains(rules(got), check.NumberInvalid) || got[0].Severity != check.Error || got[0].Guessed {
		t.Errorf("a certain layout: %+v", got)
	}
}

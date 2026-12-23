// SPDX-License-Identifier: MIT

package gdv_test

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
)

// A record that fits two layouts gets none: guessing would read the bytes of one
// part as the fields of another. The candidates are listed, and a caller who
// knows better, for example from the records around it, picks one with As.
func ExampleRecord_As() {
	part := func(number string, pos int, field string) catalog.LayoutData {
		return catalog.LayoutData{
			RecordType: "0220", LineOfBusiness: "030", Part: number, PartPos: pos,
			Fields: []catalog.Field{{Name: field, Pos: 100, Len: 4}},
		}
	}
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{part("1", 49, "Person"), part("3", 43, "Group")}})
	if err != nil {
		fmt.Println(err)
		return
	}
	line := []byte(strings.Repeat(" ", catalog.RecordLen))
	copy(line, "0220")
	copy(line[10:], "030")
	copy(line[42:], "3") // the number of part 3 ...
	copy(line[48:], "1") // ... and a "1" that is only data of that part
	copy(line[99:], "ABCD")

	for rec, err := range gdv.NewReader(strings.NewReader(string(line)), gdv.WithCatalog(orZero(c))).Records() {
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println("layout chosen:", rec.Layout() != nil, "candidates:", len(rec.Candidates()))
		as, err := rec.As(rec.Candidates()[1])
		if err != nil {
			fmt.Println(err)
			return
		}
		v, err := as.Field("Group")
		fmt.Println("part", as.Part(), "field Group:", v.Text(), err)
	}
	// Output:
	// layout chosen: false candidates: 2
	// part 3 field Group: ABCD <nil>
}

// Records of the sublines 041 (private liability) and 029 (other health
// insurance) get no layout, because no page of the description describes them.
// The layouts of the main line (040, 020) are offered as candidates. A caller
// who accepts that reading takes a single candidate with As; the catalog never
// makes this choice itself.
func ExampleRecord_As_subline() {
	line := []byte(strings.Repeat(" ", catalog.RecordLen))
	copy(line, "0210")
	copy(line[10:], "041")
	copy(line[43:], "01022024") // "Beginn" of the layout of 040

	for rec, err := range gdv.NewReader(bytes.NewReader(line)).Records() {
		if err != nil {
			fmt.Println(err)
			return
		}
		candidates := rec.Candidates()
		fmt.Println("layout chosen:", rec.Layout() != nil, "offered by the main line:", rec.Choice().Origin == catalog.OriginMainLine)
		if len(candidates) == 0 {
			return
		}
		// without a header the versions of the layout are all candidates, the newest first
		as, err := rec.As(candidates[0])
		if err != nil {
			fmt.Println(err)
			return
		}
		v, err := as.Field("Beginn")
		if err != nil {
			fmt.Println(err)
			return
		}
		start, err := v.Date()
		fmt.Println("layout of line", as.Layout().LineOfBusiness(), "Beginn:", start.Day, start.Month, start.Year, err)
	}
	// Output:
	// layout chosen: false offered by the main line: true
	// layout of line 040 Beginn: 1 2 2024 <nil>
}

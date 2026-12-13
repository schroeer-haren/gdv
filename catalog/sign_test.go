// SPDX-License-Identifier: MIT

package catalog_test

import (
	"fmt"
	"testing"

	"github.com/schroeer-haren/gdv/catalog"
)

var (
	signTable = catalog.TableData{Name: "signs", Entries: []catalog.Entry{{Key: "-", Text: "negative"}, {Key: "+", Text: "positive"}}}
	// plusFirst lists the keys in the other order and a key twice: still the table of signs.
	plusFirst = catalog.TableData{Name: "plus first", Entries: []catalog.Entry{{Key: "+", Text: "positive"}, {Key: "-", Text: "negative"}, {Key: "+", Text: "positive"}}}
	flagTable = catalog.TableData{Name: "flags", Entries: []catalog.Entry{{Key: "0", Text: "no"}, {Key: "1", Text: "yes"}}}
	// moreSigns names a third key: not the table of signs.
	moreSigns = catalog.TableData{Name: "more", Entries: []catalog.Entry{{Key: "-", Text: "negative"}, {Key: "+", Text: "positive"}, {Key: " ", Text: "none"}}}
	// plusAndX has two keys, but not the minus.
	plusAndX = catalog.TableData{Name: "plus and x", Entries: []catalog.Entry{{Key: "+", Text: "positive"}, {Key: "x", Text: "other"}}}
	// onlyPlus lacks the key "-".
	onlyPlus = catalog.TableData{Name: "only plus", Entries: []catalog.Entry{{Key: "+", Text: "positive"}}}
)

func amount(pos, length int) catalog.Field {
	return catalog.Field{Name: "Amount", Pos: pos, Len: length, Kind: catalog.Numeric, Decimals: 2}
}

func signField(pos int, table string) catalog.Field {
	return catalog.Field{Name: "Sign", Pos: pos, Len: 1, Table: table}
}

func signLayout(t *testing.T, fields ...catalog.Field) *catalog.Layout {
	t.Helper()
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{layout(fields...)},
		Tables:  []catalog.TableData{signTable, plusFirst, flagTable, moreSigns, onlyPlus, plusAndX},
	})
	if err != nil {
		t.Fatal(err)
	}
	return onlyLayout(t, c)
}

func TestLayoutSign(t *testing.T) {
	t.Parallel()
	a := amount(44, 12)
	text := catalog.Field{Name: "Text", Pos: 44, Len: 12}
	tests := []struct {
		name   string
		fields []catalog.Field
		asked  catalog.Field
		want   catalog.Field
		ok     bool
	}{
		{"sign directly after the amount", []catalog.Field{a, signField(56, "signs")}, a, signField(56, "signs"), true},
		{"the keys in the other order, one twice", []catalog.Field{a, signField(56, "plus first")}, a, signField(56, "plus first"), true},
		{"amount is the last field", []catalog.Field{a}, a, catalog.Field{}, false},
		{"a gap between amount and sign", []catalog.Field{a, signField(57, "signs")}, a, catalog.Field{}, false},
		{"a flag named like a sign is not one", []catalog.Field{a, signField(56, "flags")}, a, catalog.Field{}, false},
		{"a table with a third key", []catalog.Field{a, signField(56, "more")}, a, catalog.Field{}, false},
		{"a table without the minus", []catalog.Field{a, signField(56, "only plus")}, a, catalog.Field{}, false},
		{"two keys, one of them the plus", []catalog.Field{a, signField(56, "plus and x")}, a, catalog.Field{}, false},
		{"a field without a table", []catalog.Field{a, signField(56, "")}, a, catalog.Field{}, false},
		{"a sign of two bytes", []catalog.Field{a, {Name: "Sign", Pos: 56, Len: 2, Table: "signs"}}, a, catalog.Field{}, false},
		{"an amount that is text", []catalog.Field{text, signField(56, "signs")}, text, catalog.Field{}, false},
		{"the sign is not an amount", []catalog.Field{a, signField(56, "signs")}, signField(56, "signs"), catalog.Field{}, false},
		{"a field of another layout", []catalog.Field{a, signField(56, "signs")}, catalog.Field{Name: "Amount", Pos: 44, Len: 12, Kind: catalog.Numeric, Decimals: 3}, catalog.Field{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := signLayout(t, tt.fields...).Sign(tt.asked)
			if got != tt.want || ok != tt.ok {
				t.Errorf("Sign = %+v, %v; want %+v, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}

// Every amount of a layout with several has its own sign: the pairing is by
// position, never by the generic name "Vorzeichen".
func TestLayoutSignPairsEveryAmountWithTheFieldBehindIt(t *testing.T) {
	t.Parallel()
	a1, a2 := amount(44, 12), amount(57, 12)
	l := signLayout(t, a1, signField(56, "signs"), a2, signField(69, "signs"))
	for _, tt := range []struct{ amount, sign catalog.Field }{{a1, signField(56, "signs")}, {a2, signField(69, "signs")}} {
		if got, ok := l.Sign(tt.amount); !ok || got != tt.sign {
			t.Errorf("Sign(amount at %d) = %+v, %v; want the sign at %d", tt.amount.Pos, got, ok, tt.sign.Pos)
		}
	}
}

func ExampleLayout_Sign() {
	a := catalog.Field{Name: "Amount", Pos: 44, Len: 12, Kind: catalog.Numeric, Decimals: 2}
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{{RecordType: "0200", Part: "1", PartPos: 256, Fields: []catalog.Field{
			a, {Name: "Sign", Pos: 56, Len: 1, Table: "signs"},
		}}},
		Tables: []catalog.TableData{signTable},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	for l := range c.Layouts() {
		s, ok := l.Sign(a)
		fmt.Println(s.Name, s.Pos, ok)
	}
	// Output: Sign 56 true
}

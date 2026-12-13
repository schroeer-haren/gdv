// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0251 returns the layouts of 0251 (a record type, with its line of business if the record type did not fit one file).
func layouts0251() []LayoutData {
	return []LayoutData{
		// Record type 0251, part 2, line of business 190, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0251.190.htm
		{
			RecordType: "0251", LineOfBusiness: "190", Part: "2", PartPos: 51, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0251.190.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                             // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                        // 33-42 text
				{Name: "Lfd. Nummer der Deklaration", Pos: 43, Len: 8, Kind: Numeric},                           // 43-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1},                                                           // 51 text
				{Name: "GDV-Spartenschlüssel", Pos: 52, Len: 2, Kind: Numeric},                                  // 52-53 number, no decimals
				{Name: "Versicherungssumme in Währungseinheiten", Pos: 54, Len: 14, Kind: Numeric, Decimals: 2}, // 54-67 number, 2 decimals
				{Name: "Leerstellen", Pos: 68, Len: 189, Filler: true},                                          // 68-256 filler, blank
			},
		},
	}
}

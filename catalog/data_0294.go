// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0294 returns the layouts of 0294 (a record type, with its line of business if the record type did not fit one file).
func layouts0294() []LayoutData {
	return []LayoutData{
		// Record type 0294, part 1, line of business 550, version 1.2. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0294.550.htm
		{
			RecordType: "0294", LineOfBusiness: "550", Part: "1", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0294.550.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                        // 1-4 number, no decimals
				{Name: "KAG-Nummer der absendenden Gesellschaft", Pos: 5, Len: 5},       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                    // 43 number, no decimals
				{Name: "Nummer der Kapitalanlagegesellschaft", Pos: 44, Len: 5},         // 44-48 text
				{Name: "Fondskennung", Pos: 49, Len: 10},                                // 49-58 text
				{Name: "Wertpapierkennnummer", Pos: 59, Len: 8},                         // 59-66 text
				{Name: "Stichtag", Pos: 67, Len: 8, Kind: Date},                         // 67-74 date DDMMYYYY, unknown parts as 00
				{Name: "Zwischengewinne", Pos: 75, Len: 12, Kind: Numeric, Decimals: 2}, // 75-86 number, 2 decimals
				{Name: "Währungsschlüssel", Pos: 87, Len: 3, Table: "anlage-3"},         // 87-89 text, values in table anlage-3
				{Name: "Rücknahmepreis", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},  // 90-101 number, 2 decimals
				{Name: "Währungsschlüssel", Pos: 102, Len: 3, Table: "anlage-3"},        // 102-104 text, values in table anlage-3
				{Name: "ISIN-Nr.", Pos: 105, Len: 12},                                   // 105-116 text
				{Name: "Leerstellen", Pos: 117, Len: 140, Filler: true},                 // 117-256 filler, blank
			},
		},
	}
}

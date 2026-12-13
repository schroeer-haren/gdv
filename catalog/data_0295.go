// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0295 returns the layouts of 0295 (a record type, with its line of business if the record type did not fit one file).
func layouts0295() []LayoutData {
	return []LayoutData{
		// Record type 0295, part 1, line of business 550, version 1.2. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0295.550.htm
		{
			RecordType: "0295", LineOfBusiness: "550", Part: "1", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0295.550.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "KAG-Nummer der absendenden Gesellschaft", Pos: 5, Len: 5},    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                 // 43 number, no decimals
				{Name: "Nummer der Kapitalanlagegesellschaft", Pos: 44, Len: 5},      // 44-48 text
				{Name: "Fondskennung", Pos: 49, Len: 10},                             // 49-58 text
				{Name: "Wertpapierkennnummer", Pos: 59, Len: 8},                      // 59-66 text
				{Name: "Währungsschlüssel", Pos: 67, Len: 3, Table: "anlage-3"},      // 67-69 text, values in table anlage-3
				{Name: "Stichtag", Pos: 70, Len: 8, Kind: Date},                      // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Währungskurs", Pos: 78, Len: 11, Kind: Numeric, Decimals: 4}, // 78-88 number, 4 decimals
				{Name: "Umrechnungsmodus", Pos: 89, Len: 1, Table: "0270.550/1/21"},  // 89 text, values in table 0270.550/1/21
				{Name: "Stückelung", Pos: 90, Len: 6, Kind: Numeric},                 // 90-95 number, no decimals
				{Name: "ISIN-Nr.", Pos: 96, Len: 12},                                 // 96-107 text
				{Name: "Leerstellen", Pos: 108, Len: 149, Filler: true},              // 108-256 filler, blank
			},
		},
	}
}

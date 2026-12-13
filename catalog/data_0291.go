// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0291 returns the layouts of 0291 (a record type, with its line of business if the record type did not fit one file).
func layouts0291() []LayoutData {
	return []LayoutData{
		// Record type 0291, part 1, line of business 550, version 1.2. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0291.550.htm
		{
			RecordType: "0291", LineOfBusiness: "550", Part: "1", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0291.550.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "KAG-Nummer der absendenden Gesellschaft", Pos: 5, Len: 5},   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                // 43 number, no decimals
				{Name: "Nummer der Kapitalanlagegesellschaft", Pos: 44, Len: 5},     // 44-48 text
				{Name: "Fondskennung", Pos: 49, Len: 10},                            // 49-58 text
				{Name: "Wertpapier-Kennnummer", Pos: 59, Len: 8},                    // 59-66 text
				{Name: "Gruppierungskennzeichen", Pos: 67, Len: 4, Kind: Numeric},   // 67-70 number, no decimals
				{Name: "Name Portefeuille", Pos: 71, Len: 30},                       // 71-100 text
				{Name: "Gültig ab", Pos: 101, Len: 8, Kind: Date},                   // 101-108 date DDMMYYYY, unknown parts as 00
				{Name: "Anteil in %", Pos: 109, Len: 7, Kind: Numeric, Decimals: 4}, // 109-115 number, 4 decimals
				{Name: "Änderungsgrund", Pos: 116, Len: 2, Table: "anlage-6"},       // 116-117 text, values in table anlage-6
				{Name: "Änderungsdatum", Pos: 118, Len: 8, Kind: Date},              // 118-125 date DDMMYYYY, unknown parts as 00
				{Name: "ISIN-Nr.", Pos: 126, Len: 12},                               // 126-137 text
				{Name: "Leerstellen", Pos: 138, Len: 119, Filler: true},             // 138-256 filler, blank
			},
		},
	}
}

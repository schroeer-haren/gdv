// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0222 returns the layouts of 0222 (a record type, with its line of business if the record type did not fit one file).
func layouts0222() []LayoutData {
	return []LayoutData{
		// Record type 0222, part 1, line of business 030, version 1.0. Described in the releases 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0222.030.htm
		{
			RecordType: "0222", LineOfBusiness: "030", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0222.030.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                 // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                            // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric}, // 43-48 number, no decimals
				{Name: "Erkrankungen", Pos: 49, Len: 1, Table: "0052/1/18"},                                         // 49 text, values in table 0052/1/18
				{Name: "Unfälle", Pos: 50, Len: 1, Table: "0052/1/18"},                                              // 50 text, values in table 0052/1/18
				{Name: "Dauerschäden / Körperliche Beeinträchtigungen", Pos: 51, Len: 1, Table: "0052/1/18"},        // 51 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 52, Len: 204, Filler: true},                                              // 52-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                              // 256 text
			},
		},
	}
}

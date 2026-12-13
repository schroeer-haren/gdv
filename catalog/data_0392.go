// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0392 returns the layouts of 0392 (a record type, with its line of business if the record type did not fit one file).
func layouts0392() []LayoutData {
	return []LayoutData{
		// Record type 0392, part 1, version 1.1. Described in the releases 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0392.htm
		{
			RecordType: "0392", Part: "1", PartPos: 256, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0392.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                             // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                        // 33-42 text
				{Name: "Geschäftsstelle des VU", Pos: 43, Len: 3, Kind: Numeric},                                // 43-45 number, no decimals
				{Name: "eVB-Nummer", Pos: 46, Len: 7},                                                           // 46-52 text
				{Name: "Art der eVB", Pos: 53, Len: 1, Kind: Numeric, Table: "0392/1/10"},                       // 53 number, no decimals, values in table 0392/1/10
				{Name: "Abrufbar bis", Pos: 54, Len: 8, Kind: Date},                                             // 54-61 date DDMMYYYY, unknown parts as 00
				{Name: "Gültig bis", Pos: 62, Len: 8, Kind: Date},                                               // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Beginn Versicherungsschutz (Gültig ab)", Pos: 70, Len: 8, Kind: Date},                   // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Fahrten mit ungestempeltem Kennzeichen", Pos: 78, Len: 1, Table: "0052/1/18"},           // 78 text, values in table 0052/1/18
				{Name: "Mietfahrzeug für Selbstfahrer", Pos: 79, Len: 1, Table: "0052/1/18"},                    // 79 text, values in table 0052/1/18
				{Name: "Abweichender Halter", Pos: 80, Len: 1, Table: "0052/1/18"},                              // 80 text, values in table 0052/1/18
				{Name: "Vermerke des Versicherers 1", Pos: 81, Len: 1},                                          // 81 text
				{Name: "Vermerke des Versicherers 2", Pos: 82, Len: 1},                                          // 82 text
				{Name: "Vermerke des Versicherers 3", Pos: 83, Len: 1},                                          // 83 text
				{Name: "Vermerke des Versicherers 4", Pos: 84, Len: 1},                                          // 84 text
				{Name: "Vermerke des Versicherers 5", Pos: 85, Len: 1},                                          // 85 text
				{Name: "Vermerke des Versicherers 6", Pos: 86, Len: 1},                                          // 86 text
				{Name: "Vermerke des Versicherers 7", Pos: 87, Len: 1},                                          // 87 text
				{Name: "Vermerke des Versicherers 8", Pos: 88, Len: 1},                                          // 88 text
				{Name: "Vermerke des Versicherers 9", Pos: 89, Len: 1},                                          // 89 text
				{Name: "eVB-Nummern Segmentende", Pos: 90, Len: 7},                                              // 90-96 text
				{Name: "eVB-Status", Pos: 97, Len: 1, Kind: Numeric, Table: "0392/1/27"},                        // 97 number, no decimals, values in table 0392/1/27
				{Name: "Anzahl eVB-Nummern", Pos: 98, Len: 4, Kind: Numeric},                                    // 98-101 number, no decimals
				{Name: "Bereich", Pos: 102, Len: 1, Table: "0052/1/18"},                                         // 102 text, values in table 0052/1/18
				{Name: "Kfz für Behinderte, Schüler, Kindergartenträger", Pos: 103, Len: 1, Table: "0052/1/18"}, // 103 text, values in table 0052/1/18
				{Name: "Krankenwagen", Pos: 104, Len: 1, Table: "0052/1/18"},                                    // 104 text, values in table 0052/1/18
				{Name: "Linienbus", Pos: 105, Len: 1, Table: "0052/1/18"},                                       // 105 text, values in table 0052/1/18
				{Name: "Mietfahrzeug", Pos: 106, Len: 1, Table: "0052/1/18"},                                    // 106 text, values in table 0052/1/18
				{Name: "Taxi", Pos: 107, Len: 1, Table: "0052/1/18"},                                            // 107 text, values in table 0052/1/18
				{Name: "Sonstige besondere Verwendung", Pos: 108, Len: 1, Table: "0052/1/18"},                   // 108 text, values in table 0052/1/18
				{Name: "Ohne besondere Verwendung", Pos: 109, Len: 1, Table: "0052/1/18"},                       // 109 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 110, Len: 142, Filler: true},                                         // 110-251 filler, blank
				{Name: "Bezug zur Satzart", Pos: 252, Len: 4, Kind: Numeric},                                    // 252-255 number, no decimals
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                           // 256 number, no decimals
			},
		},
		// Record type 0392, part 1, version 1.0. Described in the releases 2007, 2009, 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0392.htm
		{
			RecordType: "0392", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0392.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                              // 33-42 text
				{Name: "Geschäftsstelle des VU", Pos: 43, Len: 3, Kind: Numeric},                      // 43-45 number, no decimals
				{Name: "eVB-Nummer", Pos: 46, Len: 7},                                                 // 46-52 text
				{Name: "Art der eVB", Pos: 53, Len: 1, Kind: Numeric, Table: "0392/1/10"},             // 53 number, no decimals, values in table 0392/1/10
				{Name: "Abrufbar bis", Pos: 54, Len: 8, Kind: Date},                                   // 54-61 date DDMMYYYY, unknown parts as 00
				{Name: "Gültig bis", Pos: 62, Len: 8, Kind: Date},                                     // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Beginn Versicherungsschutz (Gültig ab)", Pos: 70, Len: 8, Kind: Date},         // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Fahrten mit ungestempeltem Kennzeichen", Pos: 78, Len: 1, Table: "0052/1/18"}, // 78 text, values in table 0052/1/18
				{Name: "Mietfahrzeug für Selbstfahrer", Pos: 79, Len: 1, Table: "0052/1/18"},          // 79 text, values in table 0052/1/18
				{Name: "Abweichender Halter", Pos: 80, Len: 1, Table: "0052/1/18"},                    // 80 text, values in table 0052/1/18
				{Name: "Vermerke des Versicherers 1", Pos: 81, Len: 1},                                // 81 text
				{Name: "Vermerke des Versicherers 2", Pos: 82, Len: 1},                                // 82 text
				{Name: "Vermerke des Versicherers 3", Pos: 83, Len: 1},                                // 83 text
				{Name: "Vermerke des Versicherers 4", Pos: 84, Len: 1},                                // 84 text
				{Name: "Vermerke des Versicherers 5", Pos: 85, Len: 1},                                // 85 text
				{Name: "Vermerke des Versicherers 6", Pos: 86, Len: 1},                                // 86 text
				{Name: "Vermerke des Versicherers 7", Pos: 87, Len: 1},                                // 87 text
				{Name: "Vermerke des Versicherers 8", Pos: 88, Len: 1},                                // 88 text
				{Name: "Vermerke des Versicherers 9", Pos: 89, Len: 1},                                // 89 text
				{Name: "eVB-Nummern Segmentende", Pos: 90, Len: 7},                                    // 90-96 text
				{Name: "eVB-Status", Pos: 97, Len: 1, Kind: Numeric, Table: "0392/1/27"},              // 97 number, no decimals, values in table 0392/1/27
				{Name: "Anzahl eVB-Nummern", Pos: 98, Len: 4, Kind: Numeric},                          // 98-101 number, no decimals
				{Name: "Bereich", Pos: 102, Len: 1, Table: "0052/1/18"},                               // 102 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 103, Len: 149, Filler: true},                               // 103-251 filler, blank
				{Name: "Bezug zur Satzart", Pos: 252, Len: 4, Kind: Numeric},                          // 252-255 number, no decimals
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                 // 256 number, no decimals
			},
		},
	}
}

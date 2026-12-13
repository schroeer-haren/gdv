// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0420 returns the layouts of 0420 (a record type, with its line of business if the record type did not fit one file).
func layouts0420() []LayoutData {
	return []LayoutData{
		// Record type 0420, part 1, version 1.2. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0420.htm
		{
			RecordType: "0420", Part: "1", PartPos: NoPartNumber, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0420.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                               // 33-42 text
				{Name: "Leerstellen", Pos: 43, Len: 12},                                                                // 43-54 text
				{Name: "Lfd. Nummer", Pos: 55, Len: 2, Kind: Numeric},                                                  // 55-56 number, no decimals
				{Name: "Steuerart", Pos: 57, Len: 3},                                                                   // 57-59 text
				{Name: "Steuerkategorie", Pos: 60, Len: 3},                                                             // 60-62 text
				{Name: "Steuer-Prozentsatz", Pos: 63, Len: 8, Kind: Numeric, Decimals: 5},                              // 63-70 number, 5 decimals
				{Name: "Steuerpflichtiger Betrag in Währungseinheiten", Pos: 71, Len: 14, Kind: Numeric, Decimals: 2},  // 71-84 number, 2 decimals
				{Name: "Vorzeichen", Pos: 85, Len: 1, Table: "0210.580/1/24"},                                          // 85 text, values in table 0210.580/1/24
				{Name: "Steuer-Betrag in Währungseinheiten", Pos: 86, Len: 14, Kind: Numeric, Decimals: 2},             // 86-99 number, 2 decimals
				{Name: "Vorzeichen", Pos: 100, Len: 1, Table: "0210.580/1/24"},                                         // 100 text, values in table 0210.580/1/24
				{Name: "Währungsschlüssel", Pos: 101, Len: 3, Table: "anlage-3"},                                       // 101-103 text, values in table anlage-3
				{Name: "Steuerabführung durch", Pos: 104, Len: 1, Table: "0420/1/18"},                                  // 104 text, values in table 0420/1/18
				{Name: "Leerstellen", Pos: 105, Len: 12},                                                               // 105-116 text
				{Name: "Steuerart", Pos: 117, Len: 3},                                                                  // 117-119 text
				{Name: "Steuerkategorie", Pos: 120, Len: 3},                                                            // 120-122 text
				{Name: "Steuer-Prozentsatz", Pos: 123, Len: 8, Kind: Numeric, Decimals: 5},                             // 123-130 number, 5 decimals
				{Name: "Steuerpflichtiger Betrag in Währungseinheiten", Pos: 131, Len: 14, Kind: Numeric, Decimals: 2}, // 131-144 number, 2 decimals
				{Name: "Vorzeichen", Pos: 145, Len: 1, Table: "0210.580/1/24"},                                         // 145 text, values in table 0210.580/1/24
				{Name: "Steuer-Betrag in Währungseinheiten", Pos: 146, Len: 14, Kind: Numeric, Decimals: 2},            // 146-159 number, 2 decimals
				{Name: "Vorzeichen", Pos: 160, Len: 1, Table: "0210.580/1/24"},                                         // 160 text, values in table 0210.580/1/24
				{Name: "Währungsschlüssel", Pos: 161, Len: 3, Table: "anlage-3"},                                       // 161-163 text, values in table anlage-3
				{Name: "Steuerabführung durch", Pos: 164, Len: 1, Table: "0420/1/18"},                                  // 164 text, values in table 0420/1/18
				{Name: "Leerstellen", Pos: 165, Len: 12},                                                               // 165-176 text
				{Name: "Steuerart", Pos: 177, Len: 3},                                                                  // 177-179 text
				{Name: "Steuerkategorie", Pos: 180, Len: 3},                                                            // 180-182 text
				{Name: "Steuer-Prozentsatz", Pos: 183, Len: 8, Kind: Numeric, Decimals: 5},                             // 183-190 number, 5 decimals
				{Name: "Steuerpflichtiger Betrag in Währungseinheiten", Pos: 191, Len: 14, Kind: Numeric, Decimals: 2}, // 191-204 number, 2 decimals
				{Name: "Vorzeichen", Pos: 205, Len: 1, Table: "0210.580/1/24"},                                         // 205 text, values in table 0210.580/1/24
				{Name: "Steuer-Betrag in Währungseinheiten", Pos: 206, Len: 14, Kind: Numeric, Decimals: 2},            // 206-219 number, 2 decimals
				{Name: "Vorzeichen", Pos: 220, Len: 1, Table: "0210.580/1/24"},                                         // 220 text, values in table 0210.580/1/24
				{Name: "Währungsschlüssel", Pos: 221, Len: 3, Table: "anlage-3"},                                       // 221-223 text, values in table anlage-3
				{Name: "Steuerabführung durch", Pos: 224, Len: 1, Table: "0420/1/18"},                                  // 224 text, values in table 0420/1/18
				{Name: "Leerstellen", Pos: 225, Len: 32, Filler: true},                                                 // 225-256 filler, blank
			},
		},
	}
}

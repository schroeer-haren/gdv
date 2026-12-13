// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0342 returns the layouts of 0342 (a record type, with its line of business if the record type did not fit one file).
func layouts0342() []LayoutData {
	return []LayoutData{
		// Record type 0342, part 1, version 1.0. Described in the releases 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0342.htm
		{
			RecordType: "0342", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0342.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Lfd. Nummer des Dokuments", Pos: 43, Len: 3, Kind: Numeric}, // 43-45 number, no decimals
				{Name: "Dokumenttyp", Pos: 46, Len: 2, Table: "0342/1/9"},           // 46-47 text, values in table 0342/1/9
				{Name: "Dokumentname", Pos: 48, Len: 40},                            // 48-87 text
				{Name: "Versionsdatum", Pos: 88, Len: 8, Kind: Date},                // 88-95 date DDMMYYYY, unknown parts as 00
				{Name: "VersionsNr", Pos: 96, Len: 40},                              // 96-135 text
				{Name: "Datum der Unterschriftsgabe", Pos: 136, Len: 8, Kind: Date}, // 136-143 date DDMMYYYY, unknown parts as 00
				{Name: "Ort der Unterschriftsgabe", Pos: 144, Len: 40},              // 144-183 text
				{Name: "Rolle Unterzeichner", Pos: 184, Len: 2, Table: "anlage-7"},  // 184-185 text, values in table anlage-7
				{Name: "Art der Signatur", Pos: 186, Len: 2, Table: "0342/1/16"},    // 186-187 text, values in table 0342/1/16
				{Name: "Übermittlungsweg", Pos: 188, Len: 2, Table: "0342/1/17"},    // 188-189 text, values in table 0342/1/17
				{Name: "Übermittlungsmedium", Pos: 190, Len: 2, Table: "0342/1/18"}, // 190-191 text, values in table 0342/1/18
				{Name: "Bezug zur Satzart", Pos: 192, Len: 4, Kind: Numeric},        // 192-195 number, no decimals
				{Name: "Lfd. Personennummer", Pos: 196, Len: 6, Kind: Numeric},      // 196-201 number, no decimals
				{Name: "Leerstellen", Pos: 202, Len: 54, Filler: true},              // 202-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                              // 256 text
			},
		},
		// Record type 0342, part 2, version 1.0. Described in the releases 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0342.htm
		{
			RecordType: "0342", Part: "2", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0342.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Lfd. Nummer des Dokuments", Pos: 43, Len: 3, Kind: Numeric},       // 43-45 number, no decimals
				{Name: "Ablageort der Dokumentdatei", Pos: 46, Len: 1, Table: "0342/2/9"}, // 46 text, values in table 0342/2/9
				{Name: "Dokumentdatei", Pos: 47, Len: 200},                                // 47-246 text
				{Name: "Leerstellen", Pos: 247, Len: 9, Filler: true},                     // 247-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                    // 256 text
			},
		},
		// Record type 0342, part 3, version 1.0. Described in the releases 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0342.htm
		{
			RecordType: "0342", Part: "3", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0342.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Lfd. Nummer des Dokuments", Pos: 43, Len: 3, Kind: Numeric},       // 43-45 number, no decimals
				{Name: "Ablageort der Signaturdatei", Pos: 46, Len: 1, Table: "0342/2/9"}, // 46 text, values in table 0342/2/9
				{Name: "Signaturdatei", Pos: 47, Len: 200},                                // 47-246 text
				{Name: "Leerstellen", Pos: 247, Len: 9, Filler: true},                     // 247-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                    // 256 text
			},
		},
	}
}

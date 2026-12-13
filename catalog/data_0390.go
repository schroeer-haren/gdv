// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0390 returns the layouts of 0390 (a record type, with its line of business if the record type did not fit one file).
func layouts0390() []LayoutData {
	return []LayoutData{
		// Record type 0390, part 1, version 1.1. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0390.htm
		{
			RecordType: "0390", Part: "1", PartPos: 256, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0390.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                   // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                   // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                             // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                              // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                           // 33-42 text
				{Name: "Bausteinschlüssel", Pos: 43, Len: 20},                                      // 43-62 text
				{Name: "Bausteinbezeichnung", Pos: 63, Len: 30},                                    // 63-92 text
				{Name: "Laufende Nummer des Rabatts/Zuschlags", Pos: 93, Len: 3, Kind: Numeric},    // 93-95 number, no decimals
				{Name: "Grund des Rabatts/Zuschlags", Pos: 96, Len: 3},                             // 96-98 text
				{Name: "Bezeichnung des Rabatts/Zuschlags", Pos: 99, Len: 30},                      // 99-128 text
				{Name: "Version des Schlüsselverzeichnisses", Pos: 129, Len: 8, Kind: Date},        // 129-136 date DDMMYYYY, unknown parts as 00
				{Name: "Rabatt/Zuschlag in %", Pos: 137, Len: 5, Kind: Numeric, Decimals: 2},       // 137-141 number, 2 decimals
				{Name: "Rabatt/Zuschlag in WE", Pos: 142, Len: 12, Kind: Numeric, Decimals: 2},     // 142-153 number, 2 decimals
				{Name: "Vorzeichen zum Rabatt/Zuschlag", Pos: 154, Len: 1, Table: "0210.580/1/24"}, // 154 text, values in table 0210.580/1/24
				{Name: "Gültig ab-Datum", Pos: 155, Len: 8, Kind: Date},                            // 155-162 date DDMMYYYY, unknown parts as 00
				{Name: "Gültig bis-Datum", Pos: 163, Len: 8, Kind: Date},                           // 163-170 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 171, Len: 41},                                           // 171-211 text
				{Name: "Lfd. Nummer der Person", Pos: 212, Len: 17},                                // 212-228 text
				{Name: "Lfd. Nummer Tarif", Pos: 229, Len: 3},                                      // 229-231 text
				{Name: "Wagnisart", Pos: 232, Len: 1},                                              // 232 text
				{Name: "Lfd. Nummer zur Wagnisart", Pos: 233, Len: 1},                              // 233 text
				{Name: "Referenznummer", Pos: 234, Len: 7},                                         // 234-240 text
				{Name: "Lfd. Personennummer im GeVo", Pos: 241, Len: 6, Kind: Numeric},             // 241-246 number, no decimals
				{Name: "Leerstellen", Pos: 247, Len: 5, Filler: true},                              // 247-251 filler, blank
				{Name: "Bezug zur Satzart", Pos: 252, Len: 4, Kind: Numeric},                       // 252-255 number, no decimals
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                              // 256 number, no decimals
			},
		},
		// Record type 0390, part 1, version 1.0. Described in the releases 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0390.htm
		{
			RecordType: "0390", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0390.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                   // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                   // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                             // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                              // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                           // 33-42 text
				{Name: "Bausteinschlüssel", Pos: 43, Len: 20},                                      // 43-62 text
				{Name: "Bausteinbezeichnung", Pos: 63, Len: 30},                                    // 63-92 text
				{Name: "Laufende Nummer des Rabatts/Zuschlags", Pos: 93, Len: 3, Kind: Numeric},    // 93-95 number, no decimals
				{Name: "Grund des Rabatts/Zuschlags", Pos: 96, Len: 3},                             // 96-98 text
				{Name: "Bezeichnung des Rabatts/Zuschlags", Pos: 99, Len: 30},                      // 99-128 text
				{Name: "Version des Schlüsselverzeichnisses", Pos: 129, Len: 8, Kind: Date},        // 129-136 date DDMMYYYY, unknown parts as 00
				{Name: "Rabatt/Zuschlag in %", Pos: 137, Len: 5, Kind: Numeric, Decimals: 2},       // 137-141 number, 2 decimals
				{Name: "Rabatt/Zuschlag in WE", Pos: 142, Len: 12, Kind: Numeric, Decimals: 2},     // 142-153 number, 2 decimals
				{Name: "Vorzeichen zum Rabatt/Zuschlag", Pos: 154, Len: 1, Table: "0210.580/1/24"}, // 154 text, values in table 0210.580/1/24
				{Name: "Gültig ab-Datum", Pos: 155, Len: 8, Kind: Date},                            // 155-162 date DDMMYYYY, unknown parts as 00
				{Name: "Gültig bis-Datum", Pos: 163, Len: 8, Kind: Date},                           // 163-170 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 171, Len: 41},                                           // 171-211 text
				{Name: "Lfd. Nummer der Person", Pos: 212, Len: 17},                                // 212-228 text
				{Name: "Lfd. Nummer Tarif", Pos: 229, Len: 3},                                      // 229-231 text
				{Name: "Wagnisart", Pos: 232, Len: 1},                                              // 232 text
				{Name: "Lfd. Nummer zur Wagnisart", Pos: 233, Len: 1},                              // 233 text
				{Name: "Referenznummer", Pos: 234, Len: 7},                                         // 234-240 text
				{Name: "Lfd. Personennummer im GeVo", Pos: 241, Len: 6, Kind: Numeric},             // 241-246 number, no decimals
				{Name: "Leerstellen", Pos: 247, Len: 5, Filler: true},                              // 247-251 filler, blank
				{Name: "Bezug zur Satzart", Pos: 252, Len: 4, Kind: Numeric},                       // 252-255 number, no decimals
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                              // 256 number, no decimals
			},
		},
	}
}

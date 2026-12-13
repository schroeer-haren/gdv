// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_560 returns the layouts of 0220_560 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_560() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 560, version 1.0. Described in the releases 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.560.htm
		{
			RecordType: "0220", LineOfBusiness: "560", Part: "1", PartPos: 43, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.560.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                           // 1-4 number, no decimals
				{Name: "Unternehmens-Nummer", Pos: 5, Len: 5},                                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                           // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                        // 11-13 number, no decimals, values in table anlage-1
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                      // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                   // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                       // 43 number, no decimals
				{Name: "Währungsschlüssel", Pos: 44, Len: 3, Table: "anlage-3"},                            // 44-46 text, values in table anlage-3
				{Name: "Aktueller Saldo", Pos: 47, Len: 14, Kind: Numeric, Decimals: 2},                    // 47-60 number, 2 decimals
				{Name: "Zins in %", Pos: 61, Len: 5, Kind: Numeric, Decimals: 3},                           // 61-65 number, 3 decimals
				{Name: "Abtretungskennzeichen", Pos: 66, Len: 1, Table: "0052/1/18"},                       // 66 text, values in table 0052/1/18
				{Name: "Name Abtretungsgläubiger", Pos: 67, Len: 30},                                       // 67-96 text
				{Name: "Saldo Vorjahr", Pos: 97, Len: 14, Kind: Numeric, Decimals: 2},                      // 97-110 number, 2 decimals
				{Name: "Zinsen bis Fälligkeit", Pos: 111, Len: 12, Kind: Numeric, Decimals: 2},             // 111-122 number, 2 decimals
				{Name: "Zinsen pro Laufzeitjahr", Pos: 123, Len: 12, Kind: Numeric, Decimals: 2},           // 123-134 number, 2 decimals
				{Name: "Laufzeit in Jahren", Pos: 135, Len: 2, Kind: Numeric},                              // 135-136 number, no decimals
				{Name: "Laufzeit in Tagen", Pos: 137, Len: 5, Kind: Numeric},                               // 137-141 number, no decimals
				{Name: "Fälligkeit", Pos: 142, Len: 8, Kind: Date},                                         // 142-149 date DDMMYYYY, unknown parts as 00
				{Name: "gültig ab", Pos: 150, Len: 8, Kind: Date},                                          // 150-157 date DDMMYYYY, unknown parts as 00
				{Name: "gültig bis", Pos: 158, Len: 8, Kind: Date},                                         // 158-165 date DDMMYYYY, unknown parts as 00
				{Name: "Erteilter Freibetrag", Pos: 166, Len: 10, Kind: Numeric, Decimals: 2},              // 166-175 number, 2 decimals
				{Name: "erteilte Nichtveranlagungsbescheinigung gültig bis", Pos: 176, Len: 8, Kind: Date}, // 176-183 date DDMMYYYY, unknown parts as 00
				{Name: "Kennzeichen Kontogebühr", Pos: 184, Len: 1, Table: "0052/1/18"},                    // 184 text, values in table 0052/1/18
				{Name: "Höhe der Kontogebühr / Jahr", Pos: 185, Len: 10, Kind: Numeric, Decimals: 2},       // 185-194 number, 2 decimals
				{Name: "Bezieher Kundenzeitschrift", Pos: 195, Len: 1, Table: "0052/1/18"},                 // 195 text, values in table 0052/1/18
				{Name: "Zinsen bis heute", Pos: 196, Len: 12, Kind: Numeric, Decimals: 2},                  // 196-207 number, 2 decimals
				{Name: "Datum Zinsen bis heute", Pos: 208, Len: 8, Kind: Date},                             // 208-215 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 216, Len: 41, Filler: true},                                     // 216-256 filler, blank
			},
		},
	}
}

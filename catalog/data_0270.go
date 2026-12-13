// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0270 returns the layouts of 0270 (a record type, with its line of business if the record type did not fit one file).
func layouts0270() []LayoutData {
	return []LayoutData{
		// Record type 0270, part 1, line of business 550, version 1.2. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0270.550.htm
		{
			RecordType: "0270", LineOfBusiness: "550", Part: "1", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0270.550.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                    // 1-4 number, no decimals
				{Name: "KAG-Nummer", Pos: 5, Len: 5},                                                                                // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                 // 11-13 number, no decimals, values in table anlage-1
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                                                                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                            // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                                                // 43 number, no decimals
				{Name: "Programm / Variante", Pos: 44, Len: 20},                                                                     // 44-63 text
				{Name: "Gruppierungskennzeichen", Pos: 64, Len: 4, Kind: Numeric},                                                   // 64-67 number, no decimals
				{Name: "Depotnummer", Pos: 68, Len: 17},                                                                             // 68-84 text
				{Name: "Fondskennung", Pos: 85, Len: 10},                                                                            // 85-94 text
				{Name: "Wertpapierkennnummer", Pos: 95, Len: 8},                                                                     // 95-102 text
				{Name: "Valuta", Pos: 103, Len: 8, Kind: Date},                                                                      // 103-110 date DDMMYYYY, unknown parts as 00
				{Name: "Stichtag", Pos: 111, Len: 8, Kind: Date},                                                                    // 111-118 date DDMMYYYY, unknown parts as 00
				{Name: "Buchungsschlüssel", Pos: 119, Len: 4, Table: "anlage-69"},                                                   // 119-122 text, values in table anlage-69
				{Name: "Bruttoanlagebetrag in Währung Einzahlung bzw. Ausschüttung", Pos: 123, Len: 12, Kind: Numeric, Decimals: 2}, // 123-134 number, 2 decimals
				{Name: "Vorzeichen", Pos: 135, Len: 1, Table: "0270.550/1/18"},                                                      // 135 text, values in table 0270.550/1/18
				{Name: "Währungsschlüssel", Pos: 136, Len: 3, Table: "anlage-3"},                                                    // 136-138 text, values in table anlage-3
				{Name: "Währungskurs", Pos: 139, Len: 11, Kind: Numeric, Decimals: 4},                                               // 139-149 number, 4 decimals
				{Name: "Umrechnungsmodus", Pos: 150, Len: 1, Table: "0270.550/1/21"},                                                // 150 text, values in table 0270.550/1/21
				{Name: "Bruttoanlagebetrag in Währung Vermittler", Pos: 151, Len: 12, Kind: Numeric, Decimals: 2},                   // 151-162 number, 2 decimals
				{Name: "Vorzeichen", Pos: 163, Len: 1, Table: "0270.550/1/18"},                                                      // 163 text, values in table 0270.550/1/18
				{Name: "Währungsschlüssel", Pos: 164, Len: 3, Table: "anlage-3"},                                                    // 164-166 text, values in table anlage-3
				{Name: "Ausgabeaufschlag", Pos: 167, Len: 5, Kind: Numeric, Decimals: 3},                                            // 167-171 number, 3 decimals
				{Name: "Nettoanlagebetrag in Währung Vermittler", Pos: 172, Len: 12, Kind: Numeric, Decimals: 2},                    // 172-183 number, 2 decimals
				{Name: "Vorzeichen", Pos: 184, Len: 1, Table: "0270.550/1/18"},                                                      // 184 text, values in table 0270.550/1/18
				{Name: "Währungsschlüssel", Pos: 185, Len: 3, Table: "anlage-3"},                                                    // 185-187 text, values in table anlage-3
				{Name: "Referenznummer", Pos: 188, Len: 17},                                                                         // 188-204 text
				{Name: "Anteile", Pos: 205, Len: 14, Kind: Numeric, Decimals: 4},                                                    // 205-218 number, 4 decimals
				{Name: "Preis pro Anteil in Währung", Pos: 219, Len: 12, Kind: Numeric, Decimals: 2},                                // 219-230 number, 2 decimals
				{Name: "Währungsschlüssel", Pos: 231, Len: 3, Table: "anlage-3"},                                                    // 231-233 text, values in table anlage-3
				{Name: "Mehrzweckfeld", Pos: 234, Len: 23},                                                                          // 234-256 text
			},
		},
		// Record type 0270, part 2, line of business 550, version 1.2. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0270.550.htm
		{
			RecordType: "0270", LineOfBusiness: "550", Part: "2", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0270.550.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                            // 1-4 number, no decimals
				{Name: "KAG-Nummer", Pos: 5, Len: 5},                                                        // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                            // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                         // 11-13 number, no decimals, values in table anlage-1
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                       // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                    // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                        // 43 number, no decimals
				{Name: "Programm / Variante", Pos: 44, Len: 20},                                             // 44-63 text
				{Name: "Gruppierungskennzeichen", Pos: 64, Len: 4, Kind: Numeric},                           // 64-67 number, no decimals
				{Name: "Depotnummer", Pos: 68, Len: 17},                                                     // 68-84 text
				{Name: "Fondskennung", Pos: 85, Len: 10},                                                    // 85-94 text
				{Name: "Wertpapierkennnummer", Pos: 95, Len: 8},                                             // 95-102 text
				{Name: "Kapitalertragssteuer auf Dividende", Pos: 103, Len: 12, Kind: Numeric, Decimals: 2}, // 103-114 number, 2 decimals
				{Name: "Vorzeichen", Pos: 115, Len: 1, Table: "0270.550/1/18"},                              // 115 text, values in table 0270.550/1/18
				{Name: "Währungsschlüssel", Pos: 116, Len: 3, Table: "anlage-3"},                            // 116-118 text, values in table anlage-3
				{Name: "Kapitalertragssteuer auf Zinsen", Pos: 119, Len: 12, Kind: Numeric, Decimals: 2},    // 119-130 number, 2 decimals
				{Name: "Vorzeichen", Pos: 131, Len: 1, Table: "0270.550/1/18"},                              // 131 text, values in table 0270.550/1/18
				{Name: "Währungsschlüssel", Pos: 132, Len: 3, Table: "anlage-3"},                            // 132-134 text, values in table anlage-3
				{Name: "Solidaritätszuschlag auf Dividende", Pos: 135, Len: 12, Kind: Numeric, Decimals: 2}, // 135-146 number, 2 decimals
				{Name: "Vorzeichen", Pos: 147, Len: 1, Table: "0270.550/1/18"},                              // 147 text, values in table 0270.550/1/18
				{Name: "Währungsschlüssel", Pos: 148, Len: 3, Table: "anlage-3"},                            // 148-150 text, values in table anlage-3
				{Name: "Solidaritätszuschlag auf Zinsen", Pos: 151, Len: 12, Kind: Numeric, Decimals: 2},    // 151-162 number, 2 decimals
				{Name: "Vorzeichen", Pos: 163, Len: 1, Table: "0270.550/1/18"},                              // 163 text, values in table 0270.550/1/18
				{Name: "Währungsschlüssel", Pos: 164, Len: 3, Table: "anlage-3"},                            // 164-166 text, values in table anlage-3
				{Name: "ISIN-Nr.", Pos: 167, Len: 12},                                                       // 167-178 text
				{Name: "Leerstellen", Pos: 179, Len: 78, Filler: true},                                      // 179-256 filler, blank
			},
		},
	}
}

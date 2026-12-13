// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_510 returns the layouts of 0220_510 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_510() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 510, version 1.5. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.510.htm
		{
			RecordType: "0220", LineOfBusiness: "510", Part: "1", PartPos: NoPartNumber, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.510.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                // 33-42 text
				{Name: "lfd.-Nummer des versicherten Fahrzeuges", Pos: 43, Len: 1},                      // 43 text
				{Name: "Wagniskennziffer", Pos: 44, Len: 3, Table: "anlage-36"},                         // 44-46 text, values in table anlage-36
				{Name: "Vertragsdauer", Pos: 47, Len: 2, Kind: Numeric},                                 // 47-48 number, no decimals
				{Name: "Geltungsbereich", Pos: 49, Len: 1, Table: "0220.510/1/11"},                      // 49 text, values in table 0220.510/1/11
				{Name: "Vertragsstatus", Pos: 50, Len: 1, Table: "anlage-24"},                           // 50 text, values in table anlage-24
				{Name: "Beginn", Pos: 51, Len: 8, Kind: Date},                                           // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 59, Len: 8, Kind: Date},                                       // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 67, Len: 8, Kind: Date},                                   // 67-74 date DDMMYYYY, unknown parts as 00
				{Name: "Zahlungsweise", Pos: 75, Len: 1, Table: "anlage-14"},                            // 75 text, values in table anlage-14
				{Name: "Hauptfälligkeit", Pos: 76, Len: 8, Kind: Date},                                  // 76-83 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 84, Len: 3, Table: "anlage-3"},                         // 84-86 text, values in table anlage-3
				{Name: "Beitrag in Währungseinheiten", Pos: 87, Len: 12, Kind: Numeric, Decimals: 2},    // 87-98 number, 2 decimals
				{Name: "Risikotext", Pos: 99, Len: 30},                                                  // 99-128 text
				{Name: "Voraussichtliches Ende", Pos: 129, Len: 8, Kind: Date},                          // 129-136 date DDMMYYYY, unknown parts as 00
				{Name: "Allgemeine Bedingungen für die Verkehrsservice-Versicherung", Pos: 137, Len: 4}, // 137-140 text
				{Name: "Sondervereinbarungen", Pos: 141, Len: 1, Table: "0052/1/18"},                    // 141 text, values in table 0052/1/18
				{Name: "Tarifjahr", Pos: 142, Len: 4, Kind: Numeric},                                    // 142-145 number, no decimals
				{Name: "Amtl. Kennzeichen", Pos: 146, Len: 12},                                          // 146-157 text
				{Name: "Anzahl der versicherten Fahrzeuge", Pos: 158, Len: 3},                           // 158-160 text
				{Name: "Zuschlag in %", Pos: 161, Len: 5, Kind: Numeric, Decimals: 2},                   // 161-165 number, 2 decimals
				{Name: "Zuschlag in Währungseinheiten", Pos: 166, Len: 6, Kind: Numeric, Decimals: 2},   // 166-171 number, 2 decimals
				{Name: "Abschlag in %", Pos: 172, Len: 5, Kind: Numeric, Decimals: 2},                   // 172-176 number, 2 decimals
				{Name: "Abschlag in Währungseinheiten", Pos: 177, Len: 6, Kind: Numeric, Decimals: 2},   // 177-182 number, 2 decimals
				{Name: "Zusätzliche Texte", Pos: 183, Len: 60},                                          // 183-242 text
				{Name: "Referenznummer", Pos: 243, Len: 7},                                              // 243-249 text
				{Name: "Leerstellen", Pos: 250, Len: 7, Filler: true},                                   // 250-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 510, version 1.4. Described in the releases 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.510.htm
		{
			RecordType: "0220", LineOfBusiness: "510", Part: "1", PartPos: NoPartNumber, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.510.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                // 33-42 text
				{Name: "lfd.-Nummer des versicherten Fahrzeuges", Pos: 43, Len: 1},                      // 43 text
				{Name: "Wagniskennziffer", Pos: 44, Len: 3, Table: "anlage-36"},                         // 44-46 text, values in table anlage-36
				{Name: "Vertragsdauer", Pos: 47, Len: 2, Kind: Numeric},                                 // 47-48 number, no decimals
				{Name: "Geltungsbereich", Pos: 49, Len: 1, Table: "0220.510/1/11"},                      // 49 text, values in table 0220.510/1/11
				{Name: "Vertragsstatus", Pos: 50, Len: 1, Table: "anlage-24"},                           // 50 text, values in table anlage-24
				{Name: "Beginn", Pos: 51, Len: 8, Kind: Date},                                           // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "Auschluss", Pos: 59, Len: 8, Kind: Date},                                        // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 67, Len: 8, Kind: Date},                                   // 67-74 date DDMMYYYY, unknown parts as 00
				{Name: "Zahlungsweise", Pos: 75, Len: 1, Table: "anlage-14"},                            // 75 text, values in table anlage-14
				{Name: "Hauptfälligkeit", Pos: 76, Len: 8, Kind: Date},                                  // 76-83 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 84, Len: 3, Table: "anlage-3"},                         // 84-86 text, values in table anlage-3
				{Name: "Beitrag in Währungseinheiten", Pos: 87, Len: 12, Kind: Numeric, Decimals: 2},    // 87-98 number, 2 decimals
				{Name: "Risikotext", Pos: 99, Len: 30},                                                  // 99-128 text
				{Name: "Voraussichtliches Ende", Pos: 129, Len: 8, Kind: Date},                          // 129-136 date DDMMYYYY, unknown parts as 00
				{Name: "Allgemeine Bedingungen für die Verkehrsservice-Versicherung", Pos: 137, Len: 4}, // 137-140 text
				{Name: "Sondervereinbarungen", Pos: 141, Len: 1, Table: "0052/1/18"},                    // 141 text, values in table 0052/1/18
				{Name: "Tarifjahr", Pos: 142, Len: 4, Kind: Numeric},                                    // 142-145 number, no decimals
				{Name: "Amtl. Kennzeichen", Pos: 146, Len: 12},                                          // 146-157 text
				{Name: "Anzahl der versicherten Fahrzeuge", Pos: 158, Len: 3},                           // 158-160 text
				{Name: "Zuschlag in %", Pos: 161, Len: 5, Kind: Numeric, Decimals: 2},                   // 161-165 number, 2 decimals
				{Name: "Zuschlag in Währungseinheiten", Pos: 166, Len: 6, Kind: Numeric, Decimals: 2},   // 166-171 number, 2 decimals
				{Name: "Abschlag in %", Pos: 172, Len: 5, Kind: Numeric, Decimals: 2},                   // 172-176 number, 2 decimals
				{Name: "Abschlag in Währungseinheiten", Pos: 177, Len: 6, Kind: Numeric, Decimals: 2},   // 177-182 number, 2 decimals
				{Name: "Zusätzliche Texte", Pos: 183, Len: 60},                                          // 183-242 text
				{Name: "Referenznummer", Pos: 243, Len: 7},                                              // 243-249 text
				{Name: "Leerstellen", Pos: 250, Len: 7, Filler: true},                                   // 250-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 510, version 1.3. Described in the releases 2005, 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.510.htm
		{
			RecordType: "0220", LineOfBusiness: "510", Part: "1", PartPos: NoPartNumber, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.510.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                // 33-42 text
				{Name: "lfd.-Nummer des versicherten Fahrzeuges", Pos: 43, Len: 1},                      // 43 text
				{Name: "Wagniskennziffer", Pos: 44, Len: 3, Table: "anlage-36"},                         // 44-46 text, values in table anlage-36
				{Name: "Vertragsdauer", Pos: 47, Len: 2, Kind: Numeric},                                 // 47-48 number, no decimals
				{Name: "Geltungsbereich", Pos: 49, Len: 1},                                              // 49 text
				{Name: "Vertragsstatus", Pos: 50, Len: 1, Table: "anlage-24"},                           // 50 text, values in table anlage-24
				{Name: "Beginn", Pos: 51, Len: 8, Kind: Date},                                           // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "Auschluss", Pos: 59, Len: 8, Kind: Date},                                        // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 67, Len: 8, Kind: Date},                                   // 67-74 date DDMMYYYY, unknown parts as 00
				{Name: "Zahlungsweise", Pos: 75, Len: 1, Table: "anlage-14"},                            // 75 text, values in table anlage-14
				{Name: "Hauptfälligkeit", Pos: 76, Len: 8, Kind: Date},                                  // 76-83 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 84, Len: 3, Table: "anlage-3"},                         // 84-86 text, values in table anlage-3
				{Name: "Beitrag in Währungseinheiten", Pos: 87, Len: 12, Kind: Numeric, Decimals: 2},    // 87-98 number, 2 decimals
				{Name: "Risikotext", Pos: 99, Len: 30},                                                  // 99-128 text
				{Name: "Voraussichtliches Ende", Pos: 129, Len: 8, Kind: Date},                          // 129-136 date DDMMYYYY, unknown parts as 00
				{Name: "Allgemeine Bedingungen für die Verkehrsservice-Versicherung", Pos: 137, Len: 4}, // 137-140 text
				{Name: "Sondervereinbarungen", Pos: 141, Len: 1, Table: "0052/1/18"},                    // 141 text, values in table 0052/1/18
				{Name: "Tarifjahr", Pos: 142, Len: 4, Kind: Numeric},                                    // 142-145 number, no decimals
				{Name: "Amtl. Kennzeichen", Pos: 146, Len: 12},                                          // 146-157 text
				{Name: "Anzahl der versicherten Fahrzeuge", Pos: 158, Len: 3},                           // 158-160 text
				{Name: "Zuschlag in %", Pos: 161, Len: 5, Kind: Numeric, Decimals: 2},                   // 161-165 number, 2 decimals
				{Name: "Zuschlag in Währungseinheiten", Pos: 166, Len: 6, Kind: Numeric, Decimals: 2},   // 166-171 number, 2 decimals
				{Name: "Abschlag in %", Pos: 172, Len: 5, Kind: Numeric, Decimals: 2},                   // 172-176 number, 2 decimals
				{Name: "Abschlag in Währungseinheiten", Pos: 177, Len: 6, Kind: Numeric, Decimals: 2},   // 177-182 number, 2 decimals
				{Name: "Zusätzliche Texte", Pos: 183, Len: 60},                                          // 183-242 text
				{Name: "Referenznummer", Pos: 243, Len: 7},                                              // 243-249 text
				{Name: "Leerstellen", Pos: 250, Len: 7, Filler: true},                                   // 250-256 filler, blank
			},
		},
	}
}

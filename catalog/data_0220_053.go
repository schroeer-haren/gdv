// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_053 returns the layouts of 0220_053 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_053() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 053, version 2.3. Described in the releases 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.053.htm
		{
			RecordType: "0220", LineOfBusiness: "053", Part: "1", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.053.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                  // 33-42 text
				{Name: "KFT-Beginn", Pos: 43, Len: 8, Kind: Date},                                         // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "KFT-Ausschluss", Pos: 51, Len: 8, Kind: Date},                                     // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "KFT-Änderungsdatum", Pos: 59, Len: 8, Kind: Date},                                 // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "KFT-Tarifgruppe", Pos: 67, Len: 4},                                                // 67-70 text
				{Name: "KFT-Deckungsart", Pos: 71, Len: 2, Kind: Numeric, Table: "0220.053/1/12"},         // 71-72 number, no decimals, values in table 0220.053/1/12
				{Name: "KFT-Beitrag in Währungseinheiten", Pos: 73, Len: 8, Kind: Numeric, Decimals: 1},   // 73-80 number, 1 decimals
				{Name: "KFT-Zuschläge in %", Pos: 81, Len: 5, Kind: Numeric, Decimals: 2},                 // 81-85 number, 2 decimals
				{Name: "KFT-Abschläge in %", Pos: 86, Len: 5, Kind: Numeric, Decimals: 2},                 // 86-90 number, 2 decimals
				{Name: "KFT-Zuschläge in Währungseinheiten", Pos: 91, Len: 6, Kind: Numeric, Decimals: 2}, // 91-96 number, 2 decimals
				{Name: "KFT-Abschläge in Währungseinheiten", Pos: 97, Len: 6, Kind: Numeric, Decimals: 2}, // 97-102 number, 2 decimals
				{Name: "Flottenrabatt in %", Pos: 103, Len: 3, Kind: Numeric, Decimals: 1},                // 103-105 number, 1 decimals
				{Name: "Gültige AKB", Pos: 106, Len: 4, Kind: Numeric},                                    // 106-109 number, no decimals
				{Name: "Provision", Pos: 110, Len: 4, Kind: Numeric, Decimals: 2},                         // 110-113 number, 2 decimals
				{Name: "Typklasse für KFT", Pos: 114, Len: 2},                                             // 114-115 text
				// Supplement S8 at position 116 (release 2007, 2009, 2013, 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für Teilkasko", Pos: 116, Len: 10, Kind: Numeric, DecimalsUnstated: true}, // 116-125 number, decimal places not stated
				{Name: "Kennzeichen für abweichende Provision", Pos: 126, Len: 1, Table: "0052/1/18"},                                                     // 126 text, values in table 0052/1/18
				{Name: "Tarifbeitrag 100 % für Kraftfahrt-Fahrzeugteil in Währungseinheiten", Pos: 127, Len: 8, Kind: Numeric, Decimals: 1},               // 127-134 number, 1 decimals
				{Name: "Referenznummer", Pos: 135, Len: 7},                                    // 135-141 text
				{Name: "Tarif", Pos: 142, Len: 10},                                            // 142-151 text
				{Name: "Lfd. Nummer", Pos: 152, Len: 4},                                       // 152-155 text
				{Name: "Personennummer / lfd. Nummer", Pos: 156, Len: 17},                     // 156-172 text
				{Name: "Schutzbrief / Verkehrsservice", Pos: 173, Len: 1, Table: "0052/1/18"}, // 173 text, values in table 0052/1/18
				{Name: "GAP-Deckung", Pos: 174, Len: 1, Table: "0052/1/18"},                   // 174 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 175, Len: 81, Filler: true},                        // 175-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                        // 256 text
			},
		},
		// Record type 0220, part 2, line of business 053, version 2.3. Described in the releases 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.053.htm
		{
			RecordType: "0220", LineOfBusiness: "053", Part: "2", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.053.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                // 33-42 text
				{Name: "Produktkennung", Pos: 43, Len: 20},                                              // 43-62 text
				{Name: "Versicherte Gefahren", Pos: 63, Len: 30},                                        // 63-92 text
				{Name: "Selbstbeteiligung in %", Pos: 93, Len: 5, Kind: Numeric, Decimals: 2},           // 93-97 number, 2 decimals
				{Name: "Selbstbeteiligung in WE (mind.)", Pos: 98, Len: 12, Kind: Numeric, Decimals: 2}, // 98-109 number, 2 decimals
				{Name: "Selbstbeteiligung in WE (max.)", Pos: 110, Len: 12, Kind: Numeric, Decimals: 2}, // 110-121 number, 2 decimals
				{Name: "Geltungsbereich", Pos: 122, Len: 30},                                            // 122-151 text
				{Name: "Geltungsbereicheinschränkung", Pos: 152, Len: 30},                               // 152-181 text
				{Name: "Leerstellen", Pos: 182, Len: 74, Filler: true},                                  // 182-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                  // 256 text
			},
		},
		// Record type 0220, part 1, line of business 053, version 2.2. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.053.htm
		{
			RecordType: "0220", LineOfBusiness: "053", Part: "1", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.053.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                  // 33-42 text
				{Name: "KFT-Beginn", Pos: 43, Len: 8, Kind: Date},                                         // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "KFT-Ausschluss", Pos: 51, Len: 8, Kind: Date},                                     // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "KFT-Änderungsdatum", Pos: 59, Len: 8, Kind: Date},                                 // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "KFT-Tarifgruppe", Pos: 67, Len: 4},                                                // 67-70 text
				{Name: "KFT-Deckungsart", Pos: 71, Len: 2, Kind: Numeric, Table: "0220.053/1/12"},         // 71-72 number, no decimals, values in table 0220.053/1/12
				{Name: "KFT-Beitrag in Währungseinheiten", Pos: 73, Len: 8, Kind: Numeric, Decimals: 1},   // 73-80 number, 1 decimals
				{Name: "KFT-Zuschläge in %", Pos: 81, Len: 5, Kind: Numeric, Decimals: 2},                 // 81-85 number, 2 decimals
				{Name: "KFT-Abschläge in %", Pos: 86, Len: 5, Kind: Numeric, Decimals: 2},                 // 86-90 number, 2 decimals
				{Name: "KFT-Zuschläge in Währungseinheiten", Pos: 91, Len: 6, Kind: Numeric, Decimals: 2}, // 91-96 number, 2 decimals
				{Name: "KFT-Abschläge in Währungseinheiten", Pos: 97, Len: 6, Kind: Numeric, Decimals: 2}, // 97-102 number, 2 decimals
				{Name: "Flottenrabatt in %", Pos: 103, Len: 3, Kind: Numeric, Decimals: 1},                // 103-105 number, 1 decimals
				{Name: "Gültige AKB", Pos: 106, Len: 4, Kind: Numeric},                                    // 106-109 number, no decimals
				{Name: "Provision", Pos: 110, Len: 4, Kind: Numeric, Decimals: 2},                         // 110-113 number, 2 decimals
				{Name: "Typklasse für KFT", Pos: 114, Len: 2},                                             // 114-115 text
				// Supplement S8 at position 116 (release 2005): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für Teilkasko", Pos: 116, Len: 10, Kind: Numeric, DecimalsUnstated: true}, // 116-125 number, decimal places not stated
				{Name: "Kennzeichen für abweichende Provision", Pos: 126, Len: 1, Table: "0052/1/18"},                                                     // 126 text, values in table 0052/1/18
				{Name: "Tarifbeitrag 100 % für Kraftfahrt-Fahrzeugteil in Währungseinheiten", Pos: 127, Len: 8, Kind: Numeric, Decimals: 1},               // 127-134 number, 1 decimals
				{Name: "Referenznummer", Pos: 135, Len: 7},                                    // 135-141 text
				{Name: "Tarif", Pos: 142, Len: 10},                                            // 142-151 text
				{Name: "Lfd. Nummer", Pos: 152, Len: 4},                                       // 152-155 text
				{Name: "Personennummer / lfd. Nummer", Pos: 156, Len: 17},                     // 156-172 text
				{Name: "Schutzbrief / Verkehrsservice", Pos: 173, Len: 1, Table: "0052/1/18"}, // 173 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 174, Len: 82, Filler: true},                        // 174-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                        // 256 text
			},
		},
		// Record type 0220, part 2, line of business 053, version 2.2. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.053.htm
		{
			RecordType: "0220", LineOfBusiness: "053", Part: "2", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.053.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                // 33-42 text
				{Name: "Produktkennung", Pos: 43, Len: 20},                                              // 43-62 text
				{Name: "Versicherte Gefahren", Pos: 63, Len: 30},                                        // 63-92 text
				{Name: "Selbstbeteiligung in %", Pos: 93, Len: 5, Kind: Numeric, Decimals: 2},           // 93-97 number, 2 decimals
				{Name: "Selbstbeteiligung in WE (mind.)", Pos: 98, Len: 12, Kind: Numeric, Decimals: 2}, // 98-109 number, 2 decimals
				{Name: "Selbstbeteiligung in WE (max.)", Pos: 110, Len: 12, Kind: Numeric, Decimals: 2}, // 110-121 number, 2 decimals
				{Name: "Geltungsbereich", Pos: 122, Len: 30},                                            // 122-151 text
				{Name: "Geltungsbereicheinschränkung", Pos: 152, Len: 30},                               // 152-181 text
				{Name: "Leerstellen", Pos: 182, Len: 74, Filler: true},                                  // 182-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                  // 256 text
			},
		},
	}
}

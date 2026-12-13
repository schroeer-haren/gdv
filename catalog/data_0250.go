// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0250 returns the layouts of 0250 (a record type, with its line of business if the record type did not fit one file).
func layouts0250() []LayoutData {
	return []LayoutData{
		// Record type 0250, part 1, line of business 190, version 1.3. Described in the releases 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0250.190.htm
		{
			RecordType: "0250", LineOfBusiness: "190", Part: "1", PartPos: 51, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0250.190.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                            // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                         // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                            // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},         // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                      // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                       // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                    // 33-42 text
				{Name: "Lfd. Nr. der Deklaration", Pos: 43, Len: 8, Kind: Numeric},          // 43-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1, Kind: Numeric},                        // 51 number, no decimals
				{Name: "Art der Vermittlernummer", Pos: 52, Len: 1, Table: "0210.190/1/10"}, // 52 text, values in table 0210.190/1/10
				{Name: "Vermittlernummer", Pos: 53, Len: 17},                                // 53-69 text
				{Name: "Versicherungsscheinnummer des Vermittlers", Pos: 70, Len: 17},       // 70-86 text
				{Name: "Anmeldeturnus", Pos: 87, Len: 2, Table: "anlage-54"},                // 87-88 text, values in table anlage-54
				{Name: "Zeichnungsjahr", Pos: 89, Len: 4, Kind: Numeric},                    // 89-92 number, no decimals
				{Name: "Transport-Beginn", Pos: 93, Len: 8, Kind: Date},                     // 93-100 date DDMMYYYY, unknown parts as 00
				{Name: "Transport-Ende", Pos: 101, Len: 8, Kind: Date},                      // 101-108 date DDMMYYYY, unknown parts as 00
				{Name: "Transportmittel-Schlüssel", Pos: 109, Len: 2, Table: "anlage-57"},   // 109-110 text, values in table anlage-57
				{Name: "Transportmittel", Pos: 111, Len: 20},                                // 111-130 text
				{Name: "Route", Pos: 131, Len: 30},                                          // 131-160 text
				{Name: "Deckungsabweichung", Pos: 161, Len: 30},                             // 161-190 text
				{Name: "Zertifikatsnummer", Pos: 191, Len: 8},                               // 191-198 text
				{Name: "Art der Ware", Pos: 199, Len: 15},                                   // 199-213 text
				{Name: "Menge", Pos: 214, Len: 10},                                          // 214-223 text
				{Name: "Verpackungsart", Pos: 224, Len: 15},                                 // 224-238 text
				{Name: "Signierung", Pos: 239, Len: 10},                                     // 239-248 text
				{Name: "Leerstellen", Pos: 249, Len: 8, Filler: true},                       // 249-256 filler, blank
			},
		},
		// Record type 0250, part 2, line of business 190, version 1.3. Described in the releases 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0250.190.htm
		{
			RecordType: "0250", LineOfBusiness: "190", Part: "2", PartPos: 51, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0250.190.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                             // 33-42 text
				{Name: "Lfd. Nr. der Deklaration", Pos: 43, Len: 8, Kind: Numeric},                                   // 43-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1, Kind: Numeric},                                                 // 51 number, no decimals
				{Name: "GDV-Spartenschlüssel", Pos: 52, Len: 2, Kind: Numeric},                                       // 52-53 number, no decimals
				{Name: "Währungsschlüssel für Versicherungssumme", Pos: 54, Len: 3, Table: "anlage-3"},               // 54-56 text, values in table anlage-3
				{Name: "Versicherungssumme in Währungseinheiten", Pos: 57, Len: 12, Kind: Numeric},                   // 57-68 number, no decimals
				{Name: "Prämiensatz in Promille", Pos: 69, Len: 7, Kind: Numeric, Decimals: 4},                       // 69-75 number, 4 decimals
				{Name: "Währungsschlüssel für Prämie", Pos: 76, Len: 3, Table: "anlage-3"},                           // 76-78 text, values in table anlage-3
				{Name: "Prämie in Währungseinheiten", Pos: 79, Len: 12, Kind: Numeric, Decimals: 2},                  // 79-90 number, 2 decimals
				{Name: "Rabatt in Prozent", Pos: 91, Len: 4, Kind: Numeric, Decimals: 2},                             // 91-94 number, 2 decimals
				{Name: "Prämie abzüglich Rabatt in Währungseinheiten", Pos: 95, Len: 12, Kind: Numeric, Decimals: 2}, // 95-106 number, 2 decimals
				{Name: "Versicherungsteuerabführung", Pos: 107, Len: 1, Table: "0210.190/1/33"},                      // 107 text, values in table 0210.190/1/33
				{Name: "Versicherungsteuer in %", Pos: 108, Len: 4, Kind: Numeric, Decimals: 2},                      // 108-111 number, 2 decimals
				{Name: "Versicherungsteuer in Währungseinheiten", Pos: 112, Len: 12, Kind: Numeric, Decimals: 2},     // 112-123 number, 2 decimals
				{Name: "Prämie in Währungseinheiten", Pos: 124, Len: 12, Kind: Numeric, Decimals: 2},                 // 124-135 number, 2 decimals
				{Name: "Prämienabrechnung durch", Pos: 136, Len: 1, Table: "0210.190/1/32"},                          // 136 text, values in table 0210.190/1/32
				{Name: "Leerstellen", Pos: 137, Len: 120, Filler: true},                                              // 137-256 filler, blank
			},
		},
		// Record type 0250, part 1, line of business 190, version 1.2. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0250.190.htm
		{
			RecordType: "0250", LineOfBusiness: "190", Part: "1", PartPos: 51, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0250.190.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                            // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                         // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                            // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},         // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                      // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                       // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                    // 33-42 text
				{Name: "Lfd. Nr. der Deklaration", Pos: 43, Len: 8, Kind: Numeric},          // 43-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1, Kind: Numeric},                        // 51 number, no decimals
				{Name: "Art der Vermittlernummer", Pos: 52, Len: 1, Table: "0210.190/1/10"}, // 52 text, values in table 0210.190/1/10
				{Name: "Vermittlernummer", Pos: 53, Len: 17},                                // 53-69 text
				{Name: "Versicherungsscheinnummer des Vermittlers", Pos: 70, Len: 17},       // 70-86 text
				{Name: "Anmeldeturnus", Pos: 87, Len: 2, Table: "anlage-54"},                // 87-88 text, values in table anlage-54
				{Name: "Zeichnungsjahr", Pos: 89, Len: 4, Kind: Numeric},                    // 89-92 number, no decimals
				{Name: "Transport-Beginn", Pos: 93, Len: 8, Kind: Date},                     // 93-100 date DDMMYYYY, unknown parts as 00
				{Name: "Transport-Ende", Pos: 101, Len: 8, Kind: Date},                      // 101-108 date DDMMYYYY, unknown parts as 00
				{Name: "Transportmittel-Schlüssel", Pos: 109, Len: 2, Table: "anlage-57"},   // 109-110 text, values in table anlage-57
				{Name: "Transportmittel", Pos: 111, Len: 20},                                // 111-130 text
				{Name: "Route", Pos: 131, Len: 30},                                          // 131-160 text
				{Name: "Deckungsabweichung", Pos: 161, Len: 30},                             // 161-190 text
				{Name: "Zertifikatsnummer", Pos: 191, Len: 8},                               // 191-198 text
				{Name: "Art der Ware", Pos: 199, Len: 15},                                   // 199-213 text
				{Name: "Menge", Pos: 214, Len: 10},                                          // 214-223 text
				{Name: "Verpackungsart", Pos: 224, Len: 15},                                 // 224-238 text
				{Name: "Signierung", Pos: 239, Len: 10},                                     // 239-248 text
				{Name: "Leerstellen", Pos: 249, Len: 8, Filler: true},                       // 249-256 filler, blank
			},
		},
		// Record type 0250, part 2, line of business 190, version 1.2. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0250.190.htm
		{
			RecordType: "0250", LineOfBusiness: "190", Part: "2", PartPos: 51, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0250.190.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                               // 33-42 text
				{Name: "Lfd. Nr. der Deklaration", Pos: 43, Len: 8, Kind: Numeric},                     // 43-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1, Kind: Numeric},                                   // 51 number, no decimals
				{Name: "GDV-Spartenschlüssel", Pos: 52, Len: 2, Kind: Numeric},                         // 52-53 number, no decimals
				{Name: "Währungsschlüssel für Versicherungssumme", Pos: 54, Len: 3, Table: "anlage-3"}, // 54-56 text, values in table anlage-3
				// Supplement S8 at position 57 (release 2005): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Versicherungssumme in Währungseinheiten", Pos: 57, Len: 12, Kind: Numeric},                   // 57-68 number, no decimals
				{Name: "Prämiensatz in Promille", Pos: 69, Len: 7, Kind: Numeric, Decimals: 4},                       // 69-75 number, 4 decimals
				{Name: "Währungsschlüssel für Prämie", Pos: 76, Len: 3, Table: "anlage-3"},                           // 76-78 text, values in table anlage-3
				{Name: "Prämie in Währungseinheiten", Pos: 79, Len: 12, Kind: Numeric, Decimals: 2},                  // 79-90 number, 2 decimals
				{Name: "Rabatt in Prozent", Pos: 91, Len: 4, Kind: Numeric, Decimals: 2},                             // 91-94 number, 2 decimals
				{Name: "Prämie abzüglich Rabatt in Währungseinheiten", Pos: 95, Len: 12, Kind: Numeric, Decimals: 2}, // 95-106 number, 2 decimals
				{Name: "Versicherungsteuerabführung", Pos: 107, Len: 1, Table: "0210.190/1/33"},                      // 107 text, values in table 0210.190/1/33
				{Name: "Versicherungsteuer in %", Pos: 108, Len: 4, Kind: Numeric, Decimals: 2},                      // 108-111 number, 2 decimals
				{Name: "Versicherungsteuer in Währungseinheiten", Pos: 112, Len: 12, Kind: Numeric, Decimals: 2},     // 112-123 number, 2 decimals
				{Name: "Prämie in Währungseinheiten", Pos: 124, Len: 12, Kind: Numeric, Decimals: 2},                 // 124-135 number, 2 decimals
				{Name: "Prämienabrechnung durch", Pos: 136, Len: 1, Table: "0210.190/1/32"},                          // 136 text, values in table 0210.190/1/32
				{Name: "Leerstellen", Pos: 137, Len: 120, Filler: true},                                              // 137-256 filler, blank
			},
		},
	}
}

// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_190 returns the layouts of 0220_190 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_190() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 190, version 1.3. Described in the releases 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.190.htm
		{
			RecordType: "0220", LineOfBusiness: "190", Part: "1", PartPos: 49, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.190.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Lfd. Nummer des Risikos", Pos: 43, Len: 4, Kind: Numeric},   // 43-46 number, no decimals
				{Name: "GDV-Spartenschlüssel", Pos: 47, Len: 2, Kind: Numeric},      // 47-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1, Kind: Numeric},                // 49 number, no decimals
				{Name: "Einschluss", Pos: 50, Len: 8, Kind: Date},                   // 50-57 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 58, Len: 8, Kind: Date},                   // 58-65 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 66, Len: 8, Kind: Date},               // 66-73 date DDMMYYYY, unknown parts as 00
				{Name: "Versichertes Risiko", Pos: 74, Len: 50},                     // 74-123 text
				{Name: "Geltungsbereich", Pos: 124, Len: 50},                        // 124-173 text
				{Name: "Vertragsgrundlage", Pos: 174, Len: 30},                      // 174-203 text
				{Name: "Deckungsumfang", Pos: 204, Len: 30},                         // 204-233 text
				{Name: "Franchise", Pos: 234, Len: 1, Table: "0052/1/18"},           // 234 text, values in table 0052/1/18
				{Name: "Sicherungsschein", Pos: 235, Len: 1, Table: "0052/1/18"},    // 235 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 236, Len: 21, Filler: true},              // 236-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 190, version 1.3. Described in the releases 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.190.htm
		{
			RecordType: "0220", LineOfBusiness: "190", Part: "2", PartPos: 49, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.190.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                             // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                          // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                             // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                          // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                       // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                        // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                     // 33-42 text
				{Name: "Lfd. Nummer des Risikos", Pos: 43, Len: 4, Kind: Numeric},                            // 43-46 number, no decimals
				{Name: "GDV-Spartenschlüssel", Pos: 47, Len: 2, Kind: Numeric},                               // 47-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1, Kind: Numeric},                                         // 49 number, no decimals
				{Name: "Währungsschlüssel für Versicherungssumme", Pos: 50, Len: 3, Table: "anlage-3"},       // 50-52 text, values in table anlage-3
				{Name: "Versicherungssumme in Währungseinheiten", Pos: 53, Len: 12, Kind: Numeric},           // 53-64 number, no decimals
				{Name: "Prämiensatz in Promille", Pos: 65, Len: 7, Kind: Numeric, Decimals: 4},               // 65-71 number, 4 decimals
				{Name: "Währungsschlüssel für Prämien", Pos: 72, Len: 3, Table: "anlage-3"},                  // 72-74 text, values in table anlage-3
				{Name: "Basisprämie in Währungseinheiten", Pos: 75, Len: 12, Kind: Numeric, Decimals: 2},     // 75-86 number, 2 decimals
				{Name: "Zuschlagsprämie in Währungseinheiten", Pos: 87, Len: 12, Kind: Numeric, Decimals: 2}, // 87-98 number, 2 decimals
				{Name: "Abschlagsprämie in Währungseinheiten", Pos: 99, Len: 12, Kind: Numeric, Decimals: 2}, // 99-110 number, 2 decimals
				{Name: "Gesamtprämie in Währungseinheiten", Pos: 111, Len: 12, Kind: Numeric, Decimals: 2},   // 111-122 number, 2 decimals
				{Name: "Mindestprämie in Währungseinheiten", Pos: 123, Len: 12, Kind: Numeric, Decimals: 2},  // 123-134 number, 2 decimals
				{Name: "Referenznummer", Pos: 135, Len: 7},                                                   // 135-141 text
				{Name: "Leerstellen", Pos: 142, Len: 115, Filler: true},                                      // 142-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 190, version 1.2. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.190.htm
		{
			RecordType: "0220", LineOfBusiness: "190", Part: "1", PartPos: 49, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.190.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Lfd. Nummer des Risikos", Pos: 43, Len: 4, Kind: Numeric},   // 43-46 number, no decimals
				{Name: "GDV-Spartenschlüssel", Pos: 47, Len: 2, Kind: Numeric},      // 47-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1, Kind: Numeric},                // 49 number, no decimals
				{Name: "Einschluss", Pos: 50, Len: 8, Kind: Date},                   // 50-57 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 58, Len: 8, Kind: Date},                   // 58-65 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 66, Len: 8, Kind: Date},               // 66-73 date DDMMYYYY, unknown parts as 00
				{Name: "Versichertes Risiko", Pos: 74, Len: 50},                     // 74-123 text
				{Name: "Geltungsbereich", Pos: 124, Len: 50},                        // 124-173 text
				{Name: "Vertragsgrundlage", Pos: 174, Len: 30},                      // 174-203 text
				{Name: "Deckungsumfang", Pos: 204, Len: 30},                         // 204-233 text
				{Name: "Franchise", Pos: 234, Len: 1, Table: "0052/1/18"},           // 234 text, values in table 0052/1/18
				{Name: "Sicherungsschein", Pos: 235, Len: 1, Table: "0052/1/18"},    // 235 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 236, Len: 21, Filler: true},              // 236-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 190, version 1.2. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.190.htm
		{
			RecordType: "0220", LineOfBusiness: "190", Part: "2", PartPos: 49, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.190.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                             // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                        // 33-42 text
				{Name: "Lfd. Nummer des Risikos", Pos: 43, Len: 4, Kind: Numeric},                               // 43-46 number, no decimals
				{Name: "GDV-Spartenschlüssel", Pos: 47, Len: 2, Kind: Numeric},                                  // 47-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1, Kind: Numeric},                                            // 49 number, no decimals
				{Name: "Währungsschlüssel für Versicherungssumme", Pos: 50, Len: 3, Table: "anlage-3"},          // 50-52 text, values in table anlage-3
				{Name: "Versicherungssumme in Währungseinheiten", Pos: 53, Len: 12, Kind: Numeric, Decimals: 2}, // 53-64 number, 2 decimals
				{Name: "Prämiensatz in Promille", Pos: 65, Len: 7, Kind: Numeric, Decimals: 4},                  // 65-71 number, 4 decimals
				{Name: "Währungsschlüssel für Prämien", Pos: 72, Len: 3, Table: "anlage-3"},                     // 72-74 text, values in table anlage-3
				{Name: "Basisprämie in Währungseinheiten", Pos: 75, Len: 12, Kind: Numeric, Decimals: 2},        // 75-86 number, 2 decimals
				{Name: "Zuschlagsprämie in Währungseinheiten", Pos: 87, Len: 12, Kind: Numeric, Decimals: 2},    // 87-98 number, 2 decimals
				{Name: "Abschlagsprämie in Währungseinheiten", Pos: 99, Len: 12, Kind: Numeric, Decimals: 2},    // 99-110 number, 2 decimals
				{Name: "Gesamtprämie in Währungseinheiten", Pos: 111, Len: 12, Kind: Numeric, Decimals: 2},      // 111-122 number, 2 decimals
				{Name: "Mindestprämie in Währungseinheiten", Pos: 123, Len: 12, Kind: Numeric, Decimals: 2},     // 123-134 number, 2 decimals
				{Name: "Leerstellen", Pos: 135, Len: 122, Filler: true},                                         // 135-256 filler, blank
			},
		},
	}
}

// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_070 returns the layouts of 0220_070 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_070() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 070, version 1.4. Described in the releases 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.070.htm
		{
			RecordType: "0220", LineOfBusiness: "070", Part: "1", PartPos: 53, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.070.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                             // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                        // 33-42 text
				{Name: "Risikogruppe / Risikoart", Pos: 43, Len: 5, Table: "anlage-30"},                         // 43-47 text, values in table anlage-30
				{Name: "lfd. Nummer", Pos: 48, Len: 5, Kind: Numeric},                                           // 48-52 number, no decimals
				{Name: "Satznummer", Pos: 53, Len: 1, Kind: Numeric},                                            // 53 number, no decimals
				{Name: "Vertragsstatus", Pos: 54, Len: 1, Table: "anlage-24"},                                   // 54 text, values in table anlage-24
				{Name: "Beginn", Pos: 55, Len: 8, Kind: Date},                                                   // 55-62 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 63, Len: 8, Kind: Date},                                               // 63-70 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 71, Len: 8, Kind: Date},                                           // 71-78 date DDMMYYYY, unknown parts as 00
				{Name: "Zahlungsweise", Pos: 79, Len: 1, Table: "anlage-14"},                                    // 79 text, values in table anlage-14
				{Name: "Hauptfälligkeit", Pos: 80, Len: 8, Kind: Date},                                          // 80-87 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 88, Len: 3, Table: "anlage-3"},                                 // 88-90 text, values in table anlage-3
				{Name: "Beitrag in Währungseinheiten", Pos: 91, Len: 12, Kind: Numeric, Decimals: 2},            // 91-102 number, 2 decimals
				{Name: "Risikotext", Pos: 103, Len: 30},                                                         // 103-132 text
				{Name: "Tarifierungsmerkmal Laufzeit", Pos: 133, Len: 2},                                        // 133-134 text
				{Name: "voraussichtliches Ende", Pos: 135, Len: 8, Kind: Date},                                  // 135-142 date DDMMYYYY, unknown parts as 00
				{Name: "Selbstbeteiligung", Pos: 143, Len: 1, Table: "0052/1/18"},                               // 143 text, values in table 0052/1/18
				{Name: "Selbstbeteiligung in %", Pos: 144, Len: 5, Kind: Numeric, Decimals: 2},                  // 144-148 number, 2 decimals
				{Name: "Selbstbeteiligung in Währungseinheiten", Pos: 149, Len: 12, Kind: Numeric, Decimals: 2}, // 149-160 number, 2 decimals
				{Name: "Beitragsangleichungsklausel", Pos: 161, Len: 1, Table: "0052/1/18"},                     // 161 text, values in table 0052/1/18
				{Name: "Datum der letzten Beitragsangleichung", Pos: 162, Len: 8, Kind: Date},                   // 162-169 date DDMMYYYY, unknown parts as 00
				{Name: "Beitragsklasse", Pos: 170, Len: 1, Kind: Numeric, Table: "anlage-32"},                   // 170 number, no decimals, values in table anlage-32
				{Name: "Berufsgruppeneinteilung im Industrie-Straf-RS", Pos: 171, Len: 4, Table: "anlage-33"},   // 171-174 text, values in table anlage-33
				{Name: "Beitragsregulierung", Pos: 175, Len: 1, Table: "0052/1/18"},                             // 175 text, values in table 0052/1/18
				// Supplement S8 at position 176 (release 2007, 2009, 2013, 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme in Tausend Währungseinheiten", Pos: 176, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 176-184 number, decimal places not stated
				// Supplement S13 at position 185 (release 2007): Appendix 34 explains a quantity and is no value table of this field. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Risikoeinheit-1", Pos: 185, Len: 7, Kind: Numeric}, // 185-191 number, no decimals
				// Supplement S13 at position 192 (release 2007): Appendix 34 explains a quantity and is no value table of this field. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Risikoeinheit-2", Pos: 192, Len: 7, Kind: Numeric},                                       // 192-198 number, no decimals
				{Name: "ARB (Allgemeine Bedingungen für die Rechtschutzvers.)", Pos: 199, Len: 4, Kind: Numeric}, // 199-202 number, no decimals
				{Name: "Sondervereinbarungen", Pos: 203, Len: 1, Table: "0052/1/18"},                             // 203 text, values in table 0052/1/18
				{Name: "Tarifjahr", Pos: 204, Len: 4, Kind: Numeric},                                             // 204-207 number, no decimals
				{Name: "Amtl. Kennzeichen", Pos: 208, Len: 12},                                                   // 208-219 text
				{Name: "Wartezeit", Pos: 220, Len: 1, Table: "0052/1/18"},                                        // 220 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 221, Len: 36, Filler: true},                                           // 221-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 070, version 1.4. Described in the releases 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.070.htm
		{
			RecordType: "0220", LineOfBusiness: "070", Part: "2", PartPos: 53, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.070.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                // 33-42 text
				{Name: "Risikogruppe / Risikoart", Pos: 43, Len: 5, Table: "anlage-30"},                 // 43-47 text, values in table anlage-30
				{Name: "lfd. Nummer", Pos: 48, Len: 5, Kind: Numeric},                                   // 48-52 number, no decimals
				{Name: "Satznummer", Pos: 53, Len: 1, Kind: Numeric},                                    // 53 number, no decimals
				{Name: "Zuschlag-1 in %", Pos: 54, Len: 5, Kind: Numeric, Decimals: 2},                  // 54-58 number, 2 decimals
				{Name: "Zuschlag-1 in Währungseinheiten", Pos: 59, Len: 6, Kind: Numeric, Decimals: 2},  // 59-64 number, 2 decimals
				{Name: "Zuschlag-2 in %", Pos: 65, Len: 5, Kind: Numeric, Decimals: 2},                  // 65-69 number, 2 decimals
				{Name: "Zuschlag-2 in Währungseinheiten", Pos: 70, Len: 6, Kind: Numeric, Decimals: 2},  // 70-75 number, 2 decimals
				{Name: "Abschlag-1 in %", Pos: 76, Len: 5, Kind: Numeric, Decimals: 2},                  // 76-80 number, 2 decimals
				{Name: "Abschlag-1 in Währungseinheiten", Pos: 81, Len: 6, Kind: Numeric, Decimals: 2},  // 81-86 number, 2 decimals
				{Name: "Abschlag-2 in %", Pos: 87, Len: 5, Kind: Numeric, Decimals: 2},                  // 87-91 number, 2 decimals
				{Name: "Abschlag-2 in Währungseinheiten", Pos: 92, Len: 6, Kind: Numeric, Decimals: 2},  // 92-97 number, 2 decimals
				{Name: "Abschlag-3 in %", Pos: 98, Len: 5, Kind: Numeric, Decimals: 2},                  // 98-102 number, 2 decimals
				{Name: "Abschlag-3 in Währungseinheiten", Pos: 103, Len: 6, Kind: Numeric, Decimals: 2}, // 103-108 number, 2 decimals
				{Name: "Versichertes Objekt", Pos: 109, Len: 80},                                        // 109-188 text
				{Name: "Mitversicherte Person Familienname", Pos: 189, Len: 30},                         // 189-218 text
				{Name: "Mitversicherte Person Vorname", Pos: 219, Len: 30},                              // 219-248 text
				{Name: "Referenznummer", Pos: 249, Len: 7},                                              // 249-255 text
				{Name: "Leerstellen", Pos: 256, Len: 1, Filler: true},                                   // 256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 070, version 1.3. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.070.htm
		{
			RecordType: "0220", LineOfBusiness: "070", Part: "1", PartPos: 53, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.070.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                             // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                        // 33-42 text
				{Name: "Risikogruppe", Pos: 43, Len: 2, Table: "anlage-29"},                                     // 43-44 text, values in table anlage-29
				{Name: "Risikoart", Pos: 45, Len: 3},                                                            // 45-47 text
				{Name: "lfd. Nummer", Pos: 48, Len: 5, Kind: Numeric},                                           // 48-52 number, no decimals
				{Name: "Satznummer", Pos: 53, Len: 1, Kind: Numeric},                                            // 53 number, no decimals
				{Name: "Vertragsstatus", Pos: 54, Len: 1, Table: "anlage-24"},                                   // 54 text, values in table anlage-24
				{Name: "Beginn", Pos: 55, Len: 8, Kind: Date},                                                   // 55-62 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 63, Len: 8, Kind: Date},                                               // 63-70 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 71, Len: 8, Kind: Date},                                           // 71-78 date DDMMYYYY, unknown parts as 00
				{Name: "Zahlungsweise", Pos: 79, Len: 1, Table: "anlage-14"},                                    // 79 text, values in table anlage-14
				{Name: "Hauptfälligkeit", Pos: 80, Len: 8, Kind: Date},                                          // 80-87 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 88, Len: 3, Table: "anlage-3"},                                 // 88-90 text, values in table anlage-3
				{Name: "Beitrag in Währungseinheiten", Pos: 91, Len: 12, Kind: Numeric, Decimals: 2},            // 91-102 number, 2 decimals
				{Name: "Risikotext", Pos: 103, Len: 30},                                                         // 103-132 text
				{Name: "Tarifierungsmerkmal Laufzeit", Pos: 133, Len: 2},                                        // 133-134 text
				{Name: "voraussichtliches Ende", Pos: 135, Len: 8, Kind: Date},                                  // 135-142 date DDMMYYYY, unknown parts as 00
				{Name: "Selbstbeteiligung", Pos: 143, Len: 1, Table: "0052/1/18"},                               // 143 text, values in table 0052/1/18
				{Name: "Selbstbeteiligung in %", Pos: 144, Len: 5, Kind: Numeric, Decimals: 2},                  // 144-148 number, 2 decimals
				{Name: "Selbstbeteiligung in Währungseinheiten", Pos: 149, Len: 12, Kind: Numeric, Decimals: 2}, // 149-160 number, 2 decimals
				{Name: "Beitragsangleichungsklausel", Pos: 161, Len: 1, Table: "0052/1/18"},                     // 161 text, values in table 0052/1/18
				{Name: "Datum der letzten Beitragsangleichung", Pos: 162, Len: 8, Kind: Date},                   // 162-169 date DDMMYYYY, unknown parts as 00
				{Name: "Beitragsklasse", Pos: 170, Len: 1, Kind: Numeric, Table: "anlage-32"},                   // 170 number, no decimals, values in table anlage-32
				{Name: "Berufsgruppeneinteilung im Industrie-Straf-RS", Pos: 171, Len: 4, Table: "anlage-33"},   // 171-174 text, values in table anlage-33
				{Name: "Beitragsregulierung", Pos: 175, Len: 1, Table: "0052/1/18"},                             // 175 text, values in table 0052/1/18
				// Supplement S8 at position 176 (release 2005): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme in Tausend Währungseinheiten", Pos: 176, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 176-184 number, decimal places not stated
				// Supplement S13 at position 185 (release 2005): Appendix 34 explains a quantity and is no value table of this field. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Risikoeinheit-1", Pos: 185, Len: 7, Kind: Numeric}, // 185-191 number, no decimals
				// Supplement S13 at position 192 (release 2005): Appendix 34 explains a quantity and is no value table of this field. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Risikoeinheit-2", Pos: 192, Len: 7, Kind: Numeric},                                       // 192-198 number, no decimals
				{Name: "ARB (Allgemeine Bedingungen für die Rechtschutzvers.)", Pos: 199, Len: 4, Kind: Numeric}, // 199-202 number, no decimals
				{Name: "Sondervereinbarungen", Pos: 203, Len: 1, Table: "0052/1/18"},                             // 203 text, values in table 0052/1/18
				{Name: "Tarifjahr", Pos: 204, Len: 4, Kind: Numeric},                                             // 204-207 number, no decimals
				{Name: "Amtl. Kennzeichen", Pos: 208, Len: 12},                                                   // 208-219 text
				{Name: "Wartezeit", Pos: 220, Len: 1, Table: "0052/1/18"},                                        // 220 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 221, Len: 36, Filler: true},                                           // 221-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 070, version 1.3. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.070.htm
		{
			RecordType: "0220", LineOfBusiness: "070", Part: "2", PartPos: 53, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.070.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                // 33-42 text
				{Name: "Risikogruppe", Pos: 43, Len: 2, Table: "anlage-29"},                             // 43-44 text, values in table anlage-29
				{Name: "Risikoart", Pos: 45, Len: 3},                                                    // 45-47 text
				{Name: "lfd. Nummer", Pos: 48, Len: 5, Kind: Numeric},                                   // 48-52 number, no decimals
				{Name: "Satznummer", Pos: 53, Len: 1, Kind: Numeric},                                    // 53 number, no decimals
				{Name: "Zuschlag-1 in %", Pos: 54, Len: 5, Kind: Numeric, Decimals: 2},                  // 54-58 number, 2 decimals
				{Name: "Zuschlag-1 in Währungseinheiten", Pos: 59, Len: 6, Kind: Numeric, Decimals: 2},  // 59-64 number, 2 decimals
				{Name: "Zuschlag-2 in %", Pos: 65, Len: 5, Kind: Numeric, Decimals: 2},                  // 65-69 number, 2 decimals
				{Name: "Zuschlag-2 in Währungseinheiten", Pos: 70, Len: 6, Kind: Numeric, Decimals: 2},  // 70-75 number, 2 decimals
				{Name: "Abschlag-1 in %", Pos: 76, Len: 5, Kind: Numeric, Decimals: 2},                  // 76-80 number, 2 decimals
				{Name: "Abschlag-1 in Währungseinheiten", Pos: 81, Len: 6, Kind: Numeric, Decimals: 2},  // 81-86 number, 2 decimals
				{Name: "Abschlag-2 in %", Pos: 87, Len: 5, Kind: Numeric, Decimals: 2},                  // 87-91 number, 2 decimals
				{Name: "Abschlag-2 in Währungseinheiten", Pos: 92, Len: 6, Kind: Numeric, Decimals: 2},  // 92-97 number, 2 decimals
				{Name: "Abschlag-3 in %", Pos: 98, Len: 5, Kind: Numeric, Decimals: 2},                  // 98-102 number, 2 decimals
				{Name: "Abschlag-3 in Währungseinheiten", Pos: 103, Len: 6, Kind: Numeric, Decimals: 2}, // 103-108 number, 2 decimals
				{Name: "Versichertes Objekt", Pos: 109, Len: 80},                                        // 109-188 text
				{Name: "Mitversicherte Person Familienname", Pos: 189, Len: 30},                         // 189-218 text
				{Name: "Mitversicherte Person Vorname", Pos: 219, Len: 30},                              // 219-248 text
				{Name: "Referenznummer", Pos: 249, Len: 7},                                              // 249-255 text
				{Name: "Leerstellen", Pos: 256, Len: 1, Filler: true},                                   // 256 filler, blank
			},
		},
	}
}

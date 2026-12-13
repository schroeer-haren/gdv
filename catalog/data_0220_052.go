// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_052 returns the layouts of 0220_052 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_052() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 052, version 2.4. Described in the releases 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.052.htm
		{
			RecordType: "0220", LineOfBusiness: "052", Part: "1", PartPos: 256, Version: "2.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.052.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "KFV-Beginn", Pos: 43, Len: 8, Kind: Date},                   // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "KFV-Ausschluss", Pos: 51, Len: 8, Kind: Date},               // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "KFV-Änderungsdatum", Pos: 59, Len: 8, Kind: Date},           // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "KFV-Tarifgruppe", Pos: 67, Len: 4},                          // 67-70 text
				// Supplement S8 at position 71 (release 2015, 2018): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "KFV-Deckungsart", Pos: 71, Len: 2, Kind: Numeric, Table: "anlage-133"}, // 71-72 number, no decimals, values in table anlage-133
				{Name: "KFV-RGJ", Pos: 73, Len: 2},                                             // 73-74 text
				{Name: "KFV-SF/S-Klasse", Pos: 75, Len: 5},                                     // 75-79 text
				// Supplement S8 at position 80 (release 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "KFV-Beitragssatz", Pos: 80, Len: 3, Kind: Numeric, DecimalsUnstated: true},         // 80-82 number, decimal places not stated
				{Name: "KFV-Beitrag in Währungseinheiten", Pos: 83, Len: 8, Kind: Numeric, Decimals: 1},    // 83-90 number, 1 decimals
				{Name: "KFV-Zuschläge in %", Pos: 91, Len: 5, Kind: Numeric, Decimals: 2},                  // 91-95 number, 2 decimals
				{Name: "KFV-Abschläge in %", Pos: 96, Len: 5, Kind: Numeric, Decimals: 2},                  // 96-100 number, 2 decimals
				{Name: "KFV-Zuschläge in Währungseinheiten", Pos: 101, Len: 6, Kind: Numeric, Decimals: 2}, // 101-106 number, 2 decimals
				{Name: "KFV-Abschläge in Währungseinheiten", Pos: 107, Len: 6, Kind: Numeric, Decimals: 2}, // 107-112 number, 2 decimals
				{Name: "Flottenrabatt in %", Pos: 113, Len: 3, Kind: Numeric, Decimals: 1},                 // 113-115 number, 1 decimals
				{Name: "Gültige AKB", Pos: 116, Len: 4, Kind: Numeric},                                     // 116-119 number, no decimals
				{Name: "Provision", Pos: 120, Len: 4, Kind: Numeric, Decimals: 2},                          // 120-123 number, 2 decimals
				{Name: "KFV-Schäden aus Rückstufung", Pos: 124, Len: 2, Kind: Numeric},                     // 124-125 number, no decimals
				{Name: "Typklasse für KFV", Pos: 126, Len: 2},                                              // 126-127 text
				// Supplement S8 at position 128 (release 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für Vollkasko", Pos: 128, Len: 10, Kind: Numeric, DecimalsUnstated: true}, // 128-137 number, decimal places not stated
				{Name: "Kennzeichen für abweichende Provision", Pos: 138, Len: 1, Table: "0052/1/18"},                                                     // 138 text, values in table 0052/1/18
				{Name: "Tarifbeitrag 100 % für Kraftfahrt-Fahrzeugvoll in Währungseinheiten", Pos: 139, Len: 8, Kind: Numeric, Decimals: 1},               // 139-146 number, 1 decimals
				{Name: "Kasko-Beginnjahr", Pos: 147, Len: 4, Kind: Numeric},                                                                               // 147-150 number, no decimals
				// Supplement S8 at position 151 (release 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für Teilkasko im Rahmen der Vollkasko", Pos: 151, Len: 10, Kind: Numeric, DecimalsUnstated: true}, // 151-160 number, decimal places not stated
				{Name: "Referenznummer", Pos: 161, Len: 7},                                    // 161-167 text
				{Name: "Tarif", Pos: 168, Len: 10},                                            // 168-177 text
				{Name: "Lfd. Nummer", Pos: 178, Len: 4},                                       // 178-181 text
				{Name: "Personennummer / lfd. Nummer", Pos: 182, Len: 17},                     // 182-198 text
				{Name: "Schutzbrief / Verkehrsservice", Pos: 199, Len: 1, Table: "0052/1/18"}, // 199 text, values in table 0052/1/18
				{Name: "GAP-Deckung", Pos: 200, Len: 1, Table: "0052/1/18"},                   // 200 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 201, Len: 55, Filler: true},                        // 201-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                        // 256 text
			},
		},
		// Record type 0220, part 2, line of business 052, version 2.4. Described in the releases 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.052.htm
		{
			RecordType: "0220", LineOfBusiness: "052", Part: "2", PartPos: 256, Version: "2.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.052.htm",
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
		// Record type 0220, part 1, line of business 052, version 2.3. Described in the releases 2007, 2009, 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.052.htm
		{
			RecordType: "0220", LineOfBusiness: "052", Part: "1", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.052.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "KFV-Beginn", Pos: 43, Len: 8, Kind: Date},                   // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "KFV-Ausschluss", Pos: 51, Len: 8, Kind: Date},               // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "KFV-Änderungsdatum", Pos: 59, Len: 8, Kind: Date},           // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "KFV-Tarifgruppe", Pos: 67, Len: 4},                          // 67-70 text
				// Supplement S8 at position 71 (release 2007, 2009, 2013): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "KFV-Deckungsart", Pos: 71, Len: 2, Kind: Numeric, Table: "0220.052/1/12"}, // 71-72 number, no decimals, values in table 0220.052/1/12
				{Name: "KFV-RGJ", Pos: 73, Len: 2},                                                // 73-74 text
				{Name: "KFV-SF/S-Klasse", Pos: 75, Len: 5},                                        // 75-79 text
				// Supplement S8 at position 80 (release 2007, 2009, 2013): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "KFV-Beitragssatz", Pos: 80, Len: 3, Kind: Numeric, DecimalsUnstated: true},         // 80-82 number, decimal places not stated
				{Name: "KFV-Beitrag in Währungseinheiten", Pos: 83, Len: 8, Kind: Numeric, Decimals: 1},    // 83-90 number, 1 decimals
				{Name: "KFV-Zuschläge in %", Pos: 91, Len: 5, Kind: Numeric, Decimals: 2},                  // 91-95 number, 2 decimals
				{Name: "KFV-Abschläge in %", Pos: 96, Len: 5, Kind: Numeric, Decimals: 2},                  // 96-100 number, 2 decimals
				{Name: "KFV-Zuschläge in Währungseinheiten", Pos: 101, Len: 6, Kind: Numeric, Decimals: 2}, // 101-106 number, 2 decimals
				{Name: "KFV-Abschläge in Währungseinheiten", Pos: 107, Len: 6, Kind: Numeric, Decimals: 2}, // 107-112 number, 2 decimals
				{Name: "Flottenrabatt in %", Pos: 113, Len: 3, Kind: Numeric, Decimals: 1},                 // 113-115 number, 1 decimals
				{Name: "Gültige AKB", Pos: 116, Len: 4, Kind: Numeric},                                     // 116-119 number, no decimals
				{Name: "Provision", Pos: 120, Len: 4, Kind: Numeric, Decimals: 2},                          // 120-123 number, 2 decimals
				{Name: "KFV-Schäden aus Rückstufung", Pos: 124, Len: 2, Kind: Numeric},                     // 124-125 number, no decimals
				{Name: "Typklasse für KFV", Pos: 126, Len: 2},                                              // 126-127 text
				// Supplement S8 at position 128 (release 2007, 2009, 2013): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für Vollkasko", Pos: 128, Len: 10, Kind: Numeric, DecimalsUnstated: true}, // 128-137 number, decimal places not stated
				{Name: "Kennzeichen für abweichende Provision", Pos: 138, Len: 1, Table: "0052/1/18"},                                                     // 138 text, values in table 0052/1/18
				{Name: "Tarifbeitrag 100 % für Kraftfahrt-Fahrzeugvoll in Währungseinheiten", Pos: 139, Len: 8, Kind: Numeric, Decimals: 1},               // 139-146 number, 1 decimals
				{Name: "Kasko-Beginnjahr", Pos: 147, Len: 4, Kind: Numeric},                                                                               // 147-150 number, no decimals
				// Supplement S8 at position 151 (release 2007, 2009, 2013): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für Teilkasko im Rahmen der Vollkasko", Pos: 151, Len: 10, Kind: Numeric, DecimalsUnstated: true}, // 151-160 number, decimal places not stated
				{Name: "Referenznummer", Pos: 161, Len: 7},                                    // 161-167 text
				{Name: "Tarif", Pos: 168, Len: 10},                                            // 168-177 text
				{Name: "Lfd. Nummer", Pos: 178, Len: 4},                                       // 178-181 text
				{Name: "Personennummer / lfd. Nummer", Pos: 182, Len: 17},                     // 182-198 text
				{Name: "Schutzbrief / Verkehrsservice", Pos: 199, Len: 1, Table: "0052/1/18"}, // 199 text, values in table 0052/1/18
				{Name: "GAP-Deckung", Pos: 200, Len: 1, Table: "0052/1/18"},                   // 200 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 201, Len: 55, Filler: true},                        // 201-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                        // 256 text
			},
		},
		// Record type 0220, part 2, line of business 052, version 2.3. Described in the releases 2007, 2009, 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.052.htm
		{
			RecordType: "0220", LineOfBusiness: "052", Part: "2", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.052.htm",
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
		// Record type 0220, part 1, line of business 052, version 2.2. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.052.htm
		{
			RecordType: "0220", LineOfBusiness: "052", Part: "1", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.052.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "KFV-Beginn", Pos: 43, Len: 8, Kind: Date},                   // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "KFV-Ausschluss", Pos: 51, Len: 8, Kind: Date},               // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "KFV-Änderungsdatum", Pos: 59, Len: 8, Kind: Date},           // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "KFV-Tarifgruppe", Pos: 67, Len: 4},                          // 67-70 text
				// Supplement S8 at position 71 (release 2005): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "KFV-Deckungsart", Pos: 71, Len: 2, Kind: Numeric, Table: "0220.052/1/12"}, // 71-72 number, no decimals, values in table 0220.052/1/12
				{Name: "KFV-RGJ", Pos: 73, Len: 2},                                                // 73-74 text
				{Name: "KFV-SF/S-Klasse", Pos: 75, Len: 5},                                        // 75-79 text
				// Supplement S8 at position 80 (release 2005): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "KFV-Beitragssatz", Pos: 80, Len: 3, Kind: Numeric, DecimalsUnstated: true},         // 80-82 number, decimal places not stated
				{Name: "KFV-Beitrag in Währungseinheiten", Pos: 83, Len: 8, Kind: Numeric, Decimals: 1},    // 83-90 number, 1 decimals
				{Name: "KFV-Zuschläge in %", Pos: 91, Len: 5, Kind: Numeric, Decimals: 2},                  // 91-95 number, 2 decimals
				{Name: "KFV-Abschläge in %", Pos: 96, Len: 5, Kind: Numeric, Decimals: 2},                  // 96-100 number, 2 decimals
				{Name: "KFV-Zuschläge in Währungseinheiten", Pos: 101, Len: 6, Kind: Numeric, Decimals: 2}, // 101-106 number, 2 decimals
				{Name: "KFV-Abschläge in Währungseinheiten", Pos: 107, Len: 6, Kind: Numeric, Decimals: 2}, // 107-112 number, 2 decimals
				{Name: "Flottenrabatt in %", Pos: 113, Len: 3, Kind: Numeric, Decimals: 1},                 // 113-115 number, 1 decimals
				{Name: "Gültige AKB", Pos: 116, Len: 4, Kind: Numeric},                                     // 116-119 number, no decimals
				{Name: "Provision", Pos: 120, Len: 4, Kind: Numeric, Decimals: 2},                          // 120-123 number, 2 decimals
				{Name: "KFV-Schäden aus Rückstufung", Pos: 124, Len: 2, Kind: Numeric},                     // 124-125 number, no decimals
				{Name: "Typklasse für KFV", Pos: 126, Len: 2},                                              // 126-127 text
				// Supplement S8 at position 128 (release 2005): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für Vollkasko", Pos: 128, Len: 10, Kind: Numeric, DecimalsUnstated: true}, // 128-137 number, decimal places not stated
				{Name: "Kennzeichen für abweichende Provision", Pos: 138, Len: 1, Table: "0052/1/18"},                                                     // 138 text, values in table 0052/1/18
				{Name: "Tarifbeitrag 100 % für Kraftfahrt-Fahrzeugvoll in Währungseinheiten", Pos: 139, Len: 8, Kind: Numeric, Decimals: 1},               // 139-146 number, 1 decimals
				{Name: "Kasko-Beginnjahr", Pos: 147, Len: 4, Kind: Numeric},                                                                               // 147-150 number, no decimals
				// Supplement S8 at position 151 (release 2005): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für Teilkasko im Rahmen der Vollkasko", Pos: 151, Len: 10, Kind: Numeric, DecimalsUnstated: true}, // 151-160 number, decimal places not stated
				{Name: "Referenznummer", Pos: 161, Len: 7},                                    // 161-167 text
				{Name: "Tarif", Pos: 168, Len: 10},                                            // 168-177 text
				{Name: "Lfd. Nummer", Pos: 178, Len: 4},                                       // 178-181 text
				{Name: "Personennummer / lfd. Nummer", Pos: 182, Len: 17},                     // 182-198 text
				{Name: "Schutzbrief / Verkehrsservice", Pos: 199, Len: 1, Table: "0052/1/18"}, // 199 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 200, Len: 56, Filler: true},                        // 200-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                        // 256 text
			},
		},
		// Record type 0220, part 2, line of business 052, version 2.2. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.052.htm
		{
			RecordType: "0220", LineOfBusiness: "052", Part: "2", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.052.htm",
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

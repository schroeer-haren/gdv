// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_051 returns the layouts of 0220_051 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_051() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 051, version 2.5. Described in the releases 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.051.htm
		{
			RecordType: "0220", LineOfBusiness: "051", Part: "1", PartPos: 256, Version: "2.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.051.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                 // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                 // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},              // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                            // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                         // 33-42 text
				{Name: "KH-Beginn", Pos: 43, Len: 8, Kind: Date},                                 // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "KH-Ausschluß", Pos: 51, Len: 8, Kind: Date},                              // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "KH-Änderungsdatum", Pos: 59, Len: 8, Kind: Date},                         // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "KH-Tarifgruppe", Pos: 67, Len: 4},                                        // 67-70 text
				{Name: "KH Deckungsart", Pos: 71, Len: 2, Kind: Numeric, Table: "0220.051/1/12"}, // 71-72 number, no decimals, values in table 0220.051/1/12
				// Supplement S7 at position 73 (release 2013, 2015, 2018, 2023): the page writes 3 values of 9 bytes as one field; split into 3 fields. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "KH-Deckungssummen Teil 1", Pos: 73, Len: 9, Kind: Numeric}, // 73-81 number, no decimals
				{Name: "KH-Deckungssummen Teil 2", Pos: 82, Len: 9, Kind: Numeric}, // 82-90 number, no decimals
				{Name: "KH-Deckungssummen Teil 3", Pos: 91, Len: 9, Kind: Numeric}, // 91-99 number, no decimals
				{Name: "KH-RGJ", Pos: 100, Len: 2},                                 // 100-101 text
				{Name: "KH-SF/S-Klasse", Pos: 102, Len: 5},                         // 102-106 text
				// Supplement S8 at position 107 (release 2013, 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "KH-Beitragssätze", Pos: 107, Len: 3, Kind: Numeric, DecimalsUnstated: true},                                        // 107-109 number, decimal places not stated
				{Name: "KH-Beitrag in Währungseinheiten", Pos: 110, Len: 8, Kind: Numeric, Decimals: 1},                                    // 110-117 number, 1 decimals
				{Name: "KH-Zuschläge in %", Pos: 118, Len: 5, Kind: Numeric, Decimals: 2},                                                  // 118-122 number, 2 decimals
				{Name: "KH-Abschläge in %", Pos: 123, Len: 5, Kind: Numeric, Decimals: 2},                                                  // 123-127 number, 2 decimals
				{Name: "KH-Zuschläge in Währungseinheiten", Pos: 128, Len: 6, Kind: Numeric, Decimals: 2},                                  // 128-133 number, 2 decimals
				{Name: "KH-Abschläge in Währungseinheiten", Pos: 134, Len: 6, Kind: Numeric, Decimals: 2},                                  // 134-139 number, 2 decimals
				{Name: "Flottenrabatt in %", Pos: 140, Len: 3, Kind: Numeric, Decimals: 1},                                                 // 140-142 number, 1 decimals
				{Name: "Gültige AKB", Pos: 143, Len: 4, Kind: Numeric},                                                                     // 143-146 number, no decimals
				{Name: "Provision", Pos: 147, Len: 4, Kind: Numeric, Decimals: 2},                                                          // 147-150 number, 2 decimals
				{Name: "KH-Schäden aus Rückstufung", Pos: 151, Len: 2, Kind: Numeric},                                                      // 151-152 number, no decimals
				{Name: "Kennzeichen für abweichende Provision", Pos: 153, Len: 1, Table: "0052/1/18"},                                      // 153 text, values in table 0052/1/18
				{Name: "Tarifbeitrag 100 % für Kraftfahrt-Haftpflicht in Währungseinheiten", Pos: 154, Len: 8, Kind: Numeric, Decimals: 1}, // 154-161 number, 1 decimals
				{Name: "Schutzbrief /Verkehrsservice", Pos: 162, Len: 1, Table: "0052/1/18"},                                               // 162 text, values in table 0052/1/18
				{Name: "Referenznummer", Pos: 163, Len: 7},                                                                                 // 163-169 text
				// Supplement S8 at position 170 (release 2013, 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für KH", Pos: 170, Len: 10, Kind: Numeric, DecimalsUnstated: true}, // 170-179 number, decimal places not stated
				{Name: "Tyklasse KH", Pos: 180, Len: 3},                   // 180-182 text
				{Name: "Tarif", Pos: 183, Len: 10},                        // 183-192 text
				{Name: "Lfd. Nummer", Pos: 193, Len: 4},                   // 193-196 text
				{Name: "Personennummer / lfd. Nummer", Pos: 197, Len: 17}, // 197-213 text
				{Name: "Leerstellen", Pos: 214, Len: 42, Filler: true},    // 214-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                    // 256 text
			},
		},
		// Record type 0220, part 2, line of business 051, version 2.5. Described in the releases 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.051.htm
		{
			RecordType: "0220", LineOfBusiness: "051", Part: "2", PartPos: 256, Version: "2.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.051.htm",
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
		// Record type 0220, part 1, line of business 051, version 2.4. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.051.htm
		{
			RecordType: "0220", LineOfBusiness: "051", Part: "1", PartPos: 256, Version: "2.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.051.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                 // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                 // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},              // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                            // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                         // 33-42 text
				{Name: "KH-Beginn", Pos: 43, Len: 8, Kind: Date},                                 // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "KH-Ausschluß", Pos: 51, Len: 8, Kind: Date},                              // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "KH-Änderungsdatum", Pos: 59, Len: 8, Kind: Date},                         // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "KH-Tarifgruppe", Pos: 67, Len: 4},                                        // 67-70 text
				{Name: "KH Deckungsart", Pos: 71, Len: 2, Kind: Numeric, Table: "0220.051/1/12"}, // 71-72 number, no decimals, values in table 0220.051/1/12
				// Supplement S7 at position 73 (release 2009): the page writes 3 values of 9 bytes as one field; split into 3 fields. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "KH-Deckungssummen Teil 1", Pos: 73, Len: 9, Kind: Numeric}, // 73-81 number, no decimals
				{Name: "KH-Deckungssummen Teil 2", Pos: 82, Len: 9, Kind: Numeric}, // 82-90 number, no decimals
				{Name: "KH-Deckungssummen Teil 3", Pos: 91, Len: 9, Kind: Numeric}, // 91-99 number, no decimals
				{Name: "KH-RGJ", Pos: 100, Len: 2},                                 // 100-101 text
				{Name: "KH-SF/S-Klasse", Pos: 102, Len: 5},                         // 102-106 text
				// Supplement S8 at position 107 (release 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "KH-Beitragssätze", Pos: 107, Len: 3, Kind: Numeric, DecimalsUnstated: true},                                        // 107-109 number, decimal places not stated
				{Name: "KH-Beitrag in Währungseinheiten", Pos: 110, Len: 8, Kind: Numeric, Decimals: 1},                                    // 110-117 number, 1 decimals
				{Name: "KH-Zuschläge in %", Pos: 118, Len: 5, Kind: Numeric, Decimals: 2},                                                  // 118-122 number, 2 decimals
				{Name: "KH-Abschläge in %", Pos: 123, Len: 5, Kind: Numeric, Decimals: 2},                                                  // 123-127 number, 2 decimals
				{Name: "KH-Zuschläge in Währungseinheiten", Pos: 128, Len: 6, Kind: Numeric, Decimals: 2},                                  // 128-133 number, 2 decimals
				{Name: "KH-Abschläge in Währungseinheiten", Pos: 134, Len: 6, Kind: Numeric, Decimals: 2},                                  // 134-139 number, 2 decimals
				{Name: "Flottenrabatt in %", Pos: 140, Len: 3, Kind: Numeric, Decimals: 1},                                                 // 140-142 number, 1 decimals
				{Name: "Gültige AKB", Pos: 143, Len: 4, Kind: Numeric},                                                                     // 143-146 number, no decimals
				{Name: "Provision", Pos: 147, Len: 4, Kind: Numeric, Decimals: 2},                                                          // 147-150 number, 2 decimals
				{Name: "KH-Schäden aus Rückstufung", Pos: 151, Len: 2, Kind: Numeric},                                                      // 151-152 number, no decimals
				{Name: "Kennzeichen für abweichende Provision", Pos: 153, Len: 1, Table: "0052/1/18"},                                      // 153 text, values in table 0052/1/18
				{Name: "Tarifbeitrag 100 % für Kraftfahrt-Haftpflicht in Währungseinheiten", Pos: 154, Len: 8, Kind: Numeric, Decimals: 1}, // 154-161 number, 1 decimals
				{Name: "Schutzbrief /Verkehrsservice", Pos: 162, Len: 1, Table: "0052/1/18"},                                               // 162 text, values in table 0052/1/18
				{Name: "Referenznummer", Pos: 163, Len: 7},                                                                                 // 163-169 text
				// Supplement S8 at position 170 (release 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für KH", Pos: 170, Len: 10, Kind: Numeric, DecimalsUnstated: true}, // 170-179 number, decimal places not stated
				{Name: "Tyklasse KH", Pos: 180, Len: 3},                   // 180-182 text
				{Name: "Tarif", Pos: 183, Len: 10},                        // 183-192 text
				{Name: "Lfd. Nummer", Pos: 193, Len: 4},                   // 193-196 text
				{Name: "Personennummer / lfd. Nummer", Pos: 197, Len: 17}, // 197-213 text
				{Name: "Leerstellen", Pos: 214, Len: 42, Filler: true},    // 214-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                    // 256 text
			},
		},
		// Record type 0220, part 2, line of business 051, version 2.4. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.051.htm
		{
			RecordType: "0220", LineOfBusiness: "051", Part: "2", PartPos: 256, Version: "2.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.051.htm",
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
		// Record type 0220, part 1, line of business 051, version 2.3. Described in the releases 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.051.htm
		{
			RecordType: "0220", LineOfBusiness: "051", Part: "1", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.051.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                 // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                 // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},              // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                            // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                         // 33-42 text
				{Name: "KH-Beginn", Pos: 43, Len: 8, Kind: Date},                                 // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "KH-Ausschluß", Pos: 51, Len: 8, Kind: Date},                              // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "KH-Änderungsdatum", Pos: 59, Len: 8, Kind: Date},                         // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "KH-Tarifgruppe", Pos: 67, Len: 4},                                        // 67-70 text
				{Name: "KH Deckungsart", Pos: 71, Len: 2, Kind: Numeric, Table: "0220.051/1/12"}, // 71-72 number, no decimals, values in table 0220.051/1/12
				// Supplement S7 at position 73 (release 2007): the page writes 3 values of 9 bytes as one field; split into 3 fields. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "KH-Deckungssummen Teil 1", Pos: 73, Len: 9, Kind: Numeric}, // 73-81 number, no decimals
				{Name: "KH-Deckungssummen Teil 2", Pos: 82, Len: 9, Kind: Numeric}, // 82-90 number, no decimals
				{Name: "KH-Deckungssummen Teil 3", Pos: 91, Len: 9, Kind: Numeric}, // 91-99 number, no decimals
				{Name: "KH-RGJ", Pos: 100, Len: 2},                                 // 100-101 text
				{Name: "KH-SF/S-Klasse", Pos: 102, Len: 5},                         // 102-106 text
				// Supplement S8 at position 107 (release 2007): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "KH-Beitragssätze", Pos: 107, Len: 3, Kind: Numeric, DecimalsUnstated: true},                                        // 107-109 number, decimal places not stated
				{Name: "KH-Beitrag in Währungseinheiten", Pos: 110, Len: 8, Kind: Numeric, Decimals: 1},                                    // 110-117 number, 1 decimals
				{Name: "KH-Zuschläge in %", Pos: 118, Len: 5, Kind: Numeric, Decimals: 2},                                                  // 118-122 number, 2 decimals
				{Name: "KH-Abschläge in %", Pos: 123, Len: 5, Kind: Numeric, Decimals: 2},                                                  // 123-127 number, 2 decimals
				{Name: "KH-Zuschläge in Währungseinheiten", Pos: 128, Len: 6, Kind: Numeric, Decimals: 2},                                  // 128-133 number, 2 decimals
				{Name: "KH-Abschläge in Währungseinheiten", Pos: 134, Len: 6, Kind: Numeric, Decimals: 2},                                  // 134-139 number, 2 decimals
				{Name: "Flottenrabatt in %", Pos: 140, Len: 3, Kind: Numeric, Decimals: 1},                                                 // 140-142 number, 1 decimals
				{Name: "Gültige AKB", Pos: 143, Len: 4, Kind: Numeric},                                                                     // 143-146 number, no decimals
				{Name: "Provision", Pos: 147, Len: 4, Kind: Numeric, Decimals: 2},                                                          // 147-150 number, 2 decimals
				{Name: "KH-Schäden aus Rückstufung", Pos: 151, Len: 2, Kind: Numeric},                                                      // 151-152 number, no decimals
				{Name: "Kennzeichen für abweichende Provision", Pos: 153, Len: 1, Table: "0052/1/18"},                                      // 153 text, values in table 0052/1/18
				{Name: "Tarifbeitrag 100 % für Kraftfahrt-Haftpflicht in Währungseinheiten", Pos: 154, Len: 8, Kind: Numeric, Decimals: 1}, // 154-161 number, 1 decimals
				{Name: "Schutzbrief /Verkehrsservice", Pos: 162, Len: 1, Table: "0052/1/18"},                                               // 162 text, values in table 0052/1/18
				{Name: "Referenznummer", Pos: 163, Len: 7},                                                                                 // 163-169 text
				// Supplement S8 at position 170 (release 2007): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für KH", Pos: 170, Len: 10, Kind: Numeric, DecimalsUnstated: true}, // 170-179 number, decimal places not stated
				{Name: "Tyklasse KH", Pos: 180, Len: 3},                   // 180-182 text
				{Name: "Tarif", Pos: 183, Len: 10},                        // 183-192 text
				{Name: "Lfd. Nummer", Pos: 193, Len: 4},                   // 193-196 text
				{Name: "Personennummer / lfd. Nummer", Pos: 197, Len: 17}, // 197-213 text
				{Name: "Leerstellen", Pos: 214, Len: 42, Filler: true},    // 214-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                    // 256 text
			},
		},
		// Record type 0220, part 2, line of business 051, version 2.3. Described in the releases 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.051.htm
		{
			RecordType: "0220", LineOfBusiness: "051", Part: "2", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.051.htm",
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
		// Record type 0220, part 1, line of business 051, version 2.2. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.051.htm
		{
			RecordType: "0220", LineOfBusiness: "051", Part: "1", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.051.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                 // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                 // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},              // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                            // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                         // 33-42 text
				{Name: "KH-Beginn", Pos: 43, Len: 8, Kind: Date},                                 // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "KH-Ausschluß", Pos: 51, Len: 8, Kind: Date},                              // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "KH-Änderungsdatum", Pos: 59, Len: 8, Kind: Date},                         // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "KH-Tarifgruppe", Pos: 67, Len: 4},                                        // 67-70 text
				{Name: "KH Deckungsart", Pos: 71, Len: 2, Kind: Numeric, Table: "0220.051/1/12"}, // 71-72 number, no decimals, values in table 0220.051/1/12
				// Supplement S7 at position 73 (release 2005): the page writes 3 values of 9 bytes as one field; split into 3 fields. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "KH-Deckungssummen Teil 1", Pos: 73, Len: 9, Kind: Numeric}, // 73-81 number, no decimals
				{Name: "KH-Deckungssummen Teil 2", Pos: 82, Len: 9, Kind: Numeric}, // 82-90 number, no decimals
				{Name: "KH-Deckungssummen Teil 3", Pos: 91, Len: 9, Kind: Numeric}, // 91-99 number, no decimals
				{Name: "KH-RGJ", Pos: 100, Len: 2},                                 // 100-101 text
				{Name: "KH-SF/S-Klasse", Pos: 102, Len: 5},                         // 102-106 text
				// Supplement S8 at position 107 (release 2005): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "KH-Beitragssätze", Pos: 107, Len: 3, Kind: Numeric, DecimalsUnstated: true},                                        // 107-109 number, decimal places not stated
				{Name: "KH-Beitrag in Währungseinheiten", Pos: 110, Len: 8, Kind: Numeric, Decimals: 1},                                    // 110-117 number, 1 decimals
				{Name: "KH-Zuschläge in %", Pos: 118, Len: 5, Kind: Numeric, Decimals: 2},                                                  // 118-122 number, 2 decimals
				{Name: "KH-Abschläge in %", Pos: 123, Len: 5, Kind: Numeric, Decimals: 2},                                                  // 123-127 number, 2 decimals
				{Name: "KH-Zuschläge in Währungseinheiten", Pos: 128, Len: 6, Kind: Numeric, Decimals: 2},                                  // 128-133 number, 2 decimals
				{Name: "KH-Abschläge in Währungseinheiten", Pos: 134, Len: 6, Kind: Numeric, Decimals: 2},                                  // 134-139 number, 2 decimals
				{Name: "Flottenrabatt in %", Pos: 140, Len: 3, Kind: Numeric, Decimals: 1},                                                 // 140-142 number, 1 decimals
				{Name: "Gültige AKB", Pos: 143, Len: 4, Kind: Numeric},                                                                     // 143-146 number, no decimals
				{Name: "Provision", Pos: 147, Len: 4, Kind: Numeric, Decimals: 2},                                                          // 147-150 number, 2 decimals
				{Name: "KH-Schäden aus Rückstufung", Pos: 151, Len: 2, Kind: Numeric},                                                      // 151-152 number, no decimals
				{Name: "Kennzeichen für abweichende Provision", Pos: 153, Len: 1, Table: "0052/1/18"},                                      // 153 text, values in table 0052/1/18
				{Name: "Tarifbeitrag 100 % für Kraftfahrt-Haftpflicht in Währungseinheiten", Pos: 154, Len: 8, Kind: Numeric, Decimals: 1}, // 154-161 number, 1 decimals
				{Name: "Schutzbrief /Verkehrsservice", Pos: 162, Len: 1, Table: "0052/1/18"},                                               // 162 text, values in table 0052/1/18
				{Name: "Referenznummer", Pos: 163, Len: 7},                                                                                 // 163-169 text
				// Supplement S8 at position 170 (release 2005): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für KH", Pos: 170, Len: 10, Kind: Numeric, DecimalsUnstated: true}, // 170-179 number, decimal places not stated
				{Name: "Tyklasse KH", Pos: 180, Len: 3},                   // 180-182 text
				{Name: "Tarif", Pos: 183, Len: 10},                        // 183-192 text
				{Name: "Lfd. Nummer", Pos: 193, Len: 4},                   // 193-196 text
				{Name: "Personennummer / lfd. Nummer", Pos: 197, Len: 17}, // 197-213 text
				{Name: "Leerstellen", Pos: 214, Len: 42, Filler: true},    // 214-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                    // 256 text
			},
		},
		// Record type 0220, part 2, line of business 051, version 2.2. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.051.htm
		{
			RecordType: "0220", LineOfBusiness: "051", Part: "2", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.051.htm",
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

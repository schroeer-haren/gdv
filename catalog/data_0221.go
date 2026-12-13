// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0221 returns the layouts of 0221 (a record type, with its line of business if the record type did not fit one file).
func layouts0221() []LayoutData {
	return []LayoutData{
		// Record type 0221, part 1, fallback layout of the lines of business, version 1.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.000.htm
		{
			RecordType: "0221", LineOfBusiness: Fallback, Part: "1", PartPos: 47, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.000.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Lfd. Nr. des Risikos", Pos: 43, Len: 4, Kind: Numeric},      // 43-46 number, no decimals
				{Name: "Satznummer", Pos: 47, Len: 1},                               // 47 text
				// Supplement S8 at position 48 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Versicherte Summe 1 in Währungseinheiten", Pos: 48, Len: 14, Kind: Numeric, Decimals: 2}, // 48-61 number, 2 decimals
				// Supplement S8 at position 62 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Versicherte Summe 2 in Währungseinheiten", Pos: 62, Len: 14, Kind: Numeric, Decimals: 2}, // 62-75 number, 2 decimals
				// Supplement S8 at position 76 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Versicherte Summe 3 in Währungseinheiten", Pos: 76, Len: 14, Kind: Numeric, Decimals: 2}, // 76-89 number, 2 decimals
				{Name: "Referenznummer", Pos: 90, Len: 7},                                                        // 90-96 text
				{Name: "Leerstellen", Pos: 97, Len: 160, Filler: true},                                           // 97-256 filler, blank
			},
		},
		// Record type 0221, part 2, line of business 080, version 1.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.080.htm
		{
			RecordType: "0221", LineOfBusiness: "080", Part: "2", PartPos: 49, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.080.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                // 33-42 text
				{Name: "lfd. Nr. Versicherungsgrundstück", Pos: 43, Len: 3, Kind: Numeric},                              // 43-45 number, no decimals
				{Name: "lfd. Nr. Objekt / Komplex", Pos: 46, Len: 3, Kind: Numeric},                                     // 46-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1},                                                                   // 49 text
				{Name: "Basisversicherungssumme in Währungseinheiten", Pos: 50, Len: 14, Kind: Numeric, Decimals: 2},    // 50-63 number, 2 decimals
				{Name: "Versicherungssumme aktuell in Währungseinheiten", Pos: 64, Len: 14, Kind: Numeric, Decimals: 2}, // 64-77 number, 2 decimals
				{Name: "Referenznummer", Pos: 78, Len: 7},                                                               // 78-84 text
				{Name: "Leerstellen", Pos: 85, Len: 172, Filler: true},                                                  // 85-256 filler, blank
			},
		},
		// Record type 0221, part 1, line of business 110, version 1.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.110.htm
		{
			RecordType: "0221", LineOfBusiness: "110", Part: "1", PartPos: 256, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.110.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                             // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                        // 33-42 text
				{Name: "Versicherungssumme in Währungseinheiten", Pos: 43, Len: 14, Kind: Numeric, Decimals: 2}, // 43-56 number, 2 decimals
				{Name: "Referenznummer", Pos: 57, Len: 7},                                                       // 57-63 text
				{Name: "Leerstellen", Pos: 64, Len: 186, Filler: true},                                          // 64-249 filler, blank
				{Name: "Risiko lfd. Nummer", Pos: 250, Len: 6},                                                  // 250-255 text
				{Name: "Satznummer", Pos: 256, Len: 1},                                                          // 256 text
			},
		},
		// Record type 0221, part 1, line of business 040, version 1.2. Described in the releases 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.040.htm
		{
			RecordType: "0221", LineOfBusiness: "040", Part: "1", PartPos: 51, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.040.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                             // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                          // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                             // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                          // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                       // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                        // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                     // 33-42 text
				{Name: "Wagnisart", Pos: 43, Len: 6, Table: "anlage-16"},                                     // 43-48 text, values in table anlage-16
				{Name: "Ordnungs-Nummer für Wagniszusatz", Pos: 49, Len: 2, Kind: Numeric},                   // 49-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1},                                                        // 51 text
				{Name: "Deckungssumme 1 in Währungseinheiten", Pos: 52, Len: 14, Kind: Numeric, Decimals: 2}, // 52-65 number, 2 decimals
				{Name: "Deckungssumme 2 in Währungseinheiten", Pos: 66, Len: 14, Kind: Numeric, Decimals: 2}, // 66-79 number, 2 decimals
				{Name: "Deckungssumme 3 in Währungseinheiten", Pos: 80, Len: 14, Kind: Numeric, Decimals: 2}, // 80-93 number, 2 decimals
				{Name: "Deckungssumme 4 in Währungseinheiten", Pos: 94, Len: 14, Kind: Numeric, Decimals: 2}, // 94-107 number, 2 decimals
				{Name: "Referenznummer", Pos: 108, Len: 7},                                                   // 108-114 text
				{Name: "Leerstellen", Pos: 115, Len: 142, Filler: true},                                      // 115-256 filler, blank
			},
		},
		// Record type 0221, part 1, line of business 051, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.051.htm
		{
			RecordType: "0221", LineOfBusiness: "051", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.051.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				// Supplement S7 at position 43 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): the page writes 3 values of 14 bytes as one field; split into 3 fields. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "KH-Deckungssummen in Währungseinheiten Teil 1", Pos: 43, Len: 14, Kind: Numeric, Decimals: 2},                       // 43-56 number, 2 decimals
				{Name: "KH-Deckungssummen in Währungseinheiten Teil 2", Pos: 57, Len: 14, Kind: Numeric, Decimals: 2},                       // 57-70 number, 2 decimals
				{Name: "KH-Deckungssummen in Währungseinheiten Teil 3", Pos: 71, Len: 14, Kind: Numeric, Decimals: 2},                       // 71-84 number, 2 decimals
				{Name: "KH-Beitrag in Währungseinheiten", Pos: 85, Len: 12, Kind: Numeric, Decimals: 2},                                     // 85-96 number, 2 decimals
				{Name: "KH-Zuschläge in Währungseinheiten", Pos: 97, Len: 12, Kind: Numeric, Decimals: 2},                                   // 97-108 number, 2 decimals
				{Name: "KH-Abschläge in Währungseinheiten", Pos: 109, Len: 12, Kind: Numeric, Decimals: 2},                                  // 109-120 number, 2 decimals
				{Name: "Tarifbeitrag 100 % für Kraftfahrt-Haftpflicht in Währungseinheiten", Pos: 121, Len: 12, Kind: Numeric, Decimals: 2}, // 121-132 number, 2 decimals
				{Name: "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für KH", Pos: 133, Len: 12, Kind: Numeric, Decimals: 2},     // 133-144 number, 2 decimals
				{Name: "Referenznummer", Pos: 145, Len: 7},                                                                                  // 145-151 text
				{Name: "Lfd. Nummer", Pos: 152, Len: 4},                                                                                     // 152-155 text
				{Name: "Personennummer / lfd. Nummer", Pos: 156, Len: 17},                                                                   // 156-172 text
				{Name: "Leerstellen", Pos: 173, Len: 83, Filler: true},                                                                      // 173-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                                      // 256 text
			},
		},
		// Record type 0221, part 1, line of business 052, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.052.htm
		{
			RecordType: "0221", LineOfBusiness: "052", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.052.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                                                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                                                               // 33-42 text
				{Name: "KFV-Beitrag in Währungseinheiten", Pos: 43, Len: 12, Kind: Numeric, Decimals: 2},                                                               // 43-54 number, 2 decimals
				{Name: "KFV-Zuschläge in Währungseinheiten", Pos: 55, Len: 12, Kind: Numeric, Decimals: 2},                                                             // 55-66 number, 2 decimals
				{Name: "KFV-Abschläge in Währungseinheiten", Pos: 67, Len: 12, Kind: Numeric, Decimals: 2},                                                             // 67-78 number, 2 decimals
				{Name: "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für Vollkasko", Pos: 79, Len: 12, Kind: Numeric, Decimals: 2},                          // 79-90 number, 2 decimals
				{Name: "Tarifbeitrag 100 % für Kraftfahrt-Fahrzeugvoll in Währungseinheiten", Pos: 91, Len: 12, Kind: Numeric, Decimals: 2},                            // 91-102 number, 2 decimals
				{Name: "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für Teilkasko im Rahmen der Vollkasko", Pos: 103, Len: 12, Kind: Numeric, Decimals: 2}, // 103-114 number, 2 decimals
				{Name: "Referenznummer", Pos: 115, Len: 7},                                                                                                             // 115-121 text
				{Name: "Lfd. Nummer", Pos: 122, Len: 4},                                                                                                                // 122-125 text
				{Name: "Personennummer / lfd. Nummer", Pos: 126, Len: 17},                                                                                              // 126-142 text
				{Name: "Leerstellen", Pos: 143, Len: 113, Filler: true},                                                                                                // 143-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                                                                 // 256 text
			},
		},
		// Record type 0221, part 1, line of business 053, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.053.htm
		{
			RecordType: "0221", LineOfBusiness: "053", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.053.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                              // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                              // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                           // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                        // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                         // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                                      // 33-42 text
				{Name: "KFT-Beitrag in Währungseinheiten", Pos: 43, Len: 12, Kind: Numeric, Decimals: 2},                                      // 43-54 number, 2 decimals
				{Name: "KFT-Zuschläge in Währungseinheiten", Pos: 55, Len: 12, Kind: Numeric, Decimals: 2},                                    // 55-66 number, 2 decimals
				{Name: "KFT-Abschläge in Währungseinheiten", Pos: 67, Len: 12, Kind: Numeric, Decimals: 2},                                    // 67-78 number, 2 decimals
				{Name: "Frei vereinbarte Selbstbeteiligung in Währungseinheiten für Teilkasko", Pos: 79, Len: 12, Kind: Numeric, Decimals: 2}, // 79-90 number, 2 decimals
				{Name: "Tarifbeitrag 100 % für Kraftfahrt-Fahrzeugteil in Währungseinheiten", Pos: 91, Len: 12, Kind: Numeric, Decimals: 2},   // 91-102 number, 2 decimals
				{Name: "Referenznummer", Pos: 103, Len: 7},                                                                                    // 103-109 text
				{Name: "Lfd. Nummer", Pos: 110, Len: 4},                                                                                       // 110-113 text
				{Name: "Personennummer / lfd. Nummer", Pos: 114, Len: 17},                                                                     // 114-130 text
				{Name: "Leerstellen", Pos: 131, Len: 125, Filler: true},                                                                       // 131-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                                        // 256 text
			},
		},
		// Record type 0221, part 1, line of business 054, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.054.htm
		{
			RecordType: "0221", LineOfBusiness: "054", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.054.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                           // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                        // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                           // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                        // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                     // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                      // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                   // 33-42 text
				{Name: "Tod (Risiko 1)", Pos: 43, Len: 14, Kind: Numeric, Decimals: 2},                     // 43-56 number, 2 decimals
				{Name: "Invalidität (Risiko 1)", Pos: 57, Len: 14, Kind: Numeric, Decimals: 2},             // 57-70 number, 2 decimals
				{Name: "Heilkosten (Risiko 1)", Pos: 71, Len: 14, Kind: Numeric, Decimals: 2},              // 71-84 number, 2 decimals
				{Name: "Tagegeld (Risiko 1)", Pos: 85, Len: 14, Kind: Numeric, Decimals: 2},                // 85-98 number, 2 decimals
				{Name: "Krankenhaustagegeld (Risiko 1)", Pos: 99, Len: 14, Kind: Numeric, Decimals: 2},     // 99-112 number, 2 decimals
				{Name: "Tod (Risiko 2)", Pos: 113, Len: 14, Kind: Numeric, Decimals: 2},                    // 113-126 number, 2 decimals
				{Name: "Invalidität (Risiko 2)", Pos: 127, Len: 14, Kind: Numeric, Decimals: 2},            // 127-140 number, 2 decimals
				{Name: "Heilkosten (Risiko 2)", Pos: 141, Len: 14, Kind: Numeric, Decimals: 2},             // 141-154 number, 2 decimals
				{Name: "Tagegeld (Risiko 2)", Pos: 155, Len: 14, Kind: Numeric, Decimals: 2},               // 155-168 number, 2 decimals
				{Name: "Krankenhaustagegeld (Risiko 2)", Pos: 169, Len: 14, Kind: Numeric, Decimals: 2},    // 169-182 number, 2 decimals
				{Name: "KU-Beitrag in Währungseinheiten", Pos: 183, Len: 12, Kind: Numeric, Decimals: 2},   // 183-194 number, 2 decimals
				{Name: "KU-Zuschläge in Währungseinheiten", Pos: 195, Len: 12, Kind: Numeric, Decimals: 2}, // 195-206 number, 2 decimals
				{Name: "KU-Abschläge in Währungseinheiten", Pos: 207, Len: 12, Kind: Numeric, Decimals: 2}, // 207-218 number, 2 decimals
				{Name: "Referenznummer", Pos: 219, Len: 7},                                                 // 219-225 text
				{Name: "Lfd. Nummer", Pos: 226, Len: 4},                                                    // 226-229 text
				{Name: "Personennummer / lfd. Nummer", Pos: 230, Len: 17},                                  // 230-246 text
				{Name: "Leerstellen", Pos: 247, Len: 9, Filler: true},                                      // 247-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                     // 256 text
			},
		},
		// Record type 0221, part 2, line of business 054, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.054.htm
		{
			RecordType: "0221", LineOfBusiness: "054", Part: "2", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.054.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                              // 33-42 text
				{Name: "Tarifbeitrag 100 % für Kraftfahrt-Unfall in Währungseinheiten", Pos: 43, Len: 12, Kind: Numeric, Decimals: 2}, // 43-54 number, 2 decimals
				{Name: "Leerstellen", Pos: 55, Len: 201, Filler: true},                                                                // 55-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                                // 256 text
			},
		},
		// Record type 0221, part 1, line of business 059, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.059.htm
		{
			RecordType: "0221", LineOfBusiness: "059", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.059.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                           // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                        // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                           // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                        // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                     // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                      // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                                   // 33-42 text
				{Name: "Gepäckversicherungssumme in Währungseinheiten", Pos: 43, Len: 14, Kind: Numeric, Decimals: 2},                      // 43-56 number, 2 decimals
				{Name: "Gepäck-Beitrag in Währungseinheiten", Pos: 57, Len: 12, Kind: Numeric, Decimals: 2},                                // 57-68 number, 2 decimals
				{Name: "Tarifbeitrag 100 % für Kraftfahrt-Gepäckvers. in Währungseinheiten", Pos: 69, Len: 12, Kind: Numeric, Decimals: 2}, // 69-80 number, 2 decimals
				{Name: "Referenznummer", Pos: 81, Len: 7},                                                                                  // 81-87 text
				{Name: "Lfd. Nummer", Pos: 88, Len: 4},                                                                                     // 88-91 text
				{Name: "Personennummer / lfd. Nummer", Pos: 92, Len: 17},                                                                   // 92-108 text
				{Name: "Leerstellen", Pos: 109, Len: 147, Filler: true},                                                                    // 109-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                                     // 256 text
			},
		},
		// Record type 0221, part 1, line of business 055, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.055.htm
		{
			RecordType: "0221", LineOfBusiness: "055", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.055.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                             // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                        // 33-42 text
				{Name: "Selbstbehalt in Währungseinheiten", Pos: 43, Len: 12, Kind: Numeric, Decimals: 2},       // 43-54 number, 2 decimals
				{Name: "Beitrag in Währungseinheiten", Pos: 55, Len: 12, Kind: Numeric, Decimals: 2},            // 55-66 number, 2 decimals
				{Name: "Baustein-Zuschläge in Währungseinheiten", Pos: 67, Len: 12, Kind: Numeric, Decimals: 2}, // 67-78 number, 2 decimals
				{Name: "Baustein-Abschläge in Währungseinheiten", Pos: 79, Len: 12, Kind: Numeric, Decimals: 2}, // 79-90 number, 2 decimals
				{Name: "Referenznummer", Pos: 91, Len: 7},                                                       // 91-97 text
				{Name: "Lfd. Nummer", Pos: 98, Len: 4},                                                          // 98-101 text
				{Name: "Personennummer / lfd. Nummer", Pos: 102, Len: 17},                                       // 102-118 text
				{Name: "Bezug zur Teilsparte", Pos: 119, Len: 3, Kind: Numeric},                                 // 119-121 number, no decimals
				{Name: "Leerstellen", Pos: 122, Len: 134, Filler: true},                                         // 122-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                          // 256 text
			},
		},
		// Record type 0221, part 1, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.13.1.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.13.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                        // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                        // 61 text
				{Name: "Erlebensfall VS in Währungseinheiten", Pos: 62, Len: 14, Kind: Numeric, Decimals: 2},                // 62-75 number, 2 decimals
				{Name: "Todesfall VS in Währungseinheiten", Pos: 76, Len: 14, Kind: Numeric, Decimals: 2},                   // 76-89 number, 2 decimals
				{Name: "Erlebensfall VS II in Währungseinheiten", Pos: 90, Len: 14, Kind: Numeric, Decimals: 2},             // 90-103 number, 2 decimals
				{Name: "Beitragsfreie Erlebensfall VS in Währungseinheiten", Pos: 104, Len: 14, Kind: Numeric, Decimals: 2}, // 104-117 number, 2 decimals
				{Name: "Beitragsfreie Todesfall VS in Währungseinheiten", Pos: 118, Len: 14, Kind: Numeric, Decimals: 2},    // 118-131 number, 2 decimals
				{Name: "Rückkaufswert in Währungseinheiten", Pos: 132, Len: 14, Kind: Numeric, Decimals: 2},                 // 132-145 number, 2 decimals
				{Name: "Guthaben Divid. Ansammlungen in Währungseinheiten", Pos: 146, Len: 14, Kind: Numeric, Decimals: 2},  // 146-159 number, 2 decimals
				{Name: "Leerstellen", Pos: 160, Len: 96, Filler: true},                                                      // 160-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                      // 256 text
			},
		},
		// Record type 0221, part 2, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.13.1.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.13.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                 // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1}, // 61 text
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 62, Len: 12, Kind: Numeric, Decimals: 2}, // 62-73 number, 2 decimals
				{Name: "Leerstellen", Pos: 74, Len: 182, Filler: true},                                                        // 74-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                        // 256 text
			},
		},
		// Record type 0221, part 7, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.13.7.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "7", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.13.7.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                  // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                  // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                    // 62-63 text
				{Name: "Nächste Auszahlungssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2}, // 64-75 number, 2 decimals
				{Name: "Leerstellen", Pos: 76, Len: 180, Filler: true},                                                // 76-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                // 256 text
			},
		},
		// Record type 0221, part 8, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.13.8.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.13.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                          // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                          // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                            // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 14, Kind: Numeric, Decimals: 2},         // 64-77 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 78, Len: 14, Kind: Numeric, Decimals: 2}, // 78-91 number, 2 decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 92, Len: 14, Kind: Numeric, Decimals: 2},             // 92-105 number, 2 decimals
				{Name: "Anfängliche Erlebensfall VS in Währungseinheiten", Pos: 106, Len: 14, Kind: Numeric, Decimals: 2},     // 106-119 number, 2 decimals
				{Name: "Absolute Erlebensfall VS in Währungseinheiten", Pos: 120, Len: 14, Kind: Numeric, Decimals: 2},        // 120-133 number, 2 decimals
				{Name: "Nächste Erlebensfall VS in Währungseinheiten", Pos: 134, Len: 14, Kind: Numeric, Decimals: 2},         // 134-147 number, 2 decimals
				{Name: "Leerstellen", Pos: 148, Len: 108, Filler: true},                                                       // 148-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                        // 256 text
			},
		},
		// Record type 0221, part 1, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.2.1.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.2.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                    // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                    // 61 text
				{Name: "Rückkaufswert in Währungseinheiten", Pos: 62, Len: 14, Kind: Numeric, Decimals: 2},              // 62-75 number, 2 decimals
				{Name: "Guthaben Divid. Ansammlung in Währungseinheiten", Pos: 76, Len: 14, Kind: Numeric, Decimals: 2}, // 76-89 number, 2 decimals
				{Name: "Kapitalzahlungs-Summe in Währungseinheiten", Pos: 90, Len: 14, Kind: Numeric, Decimals: 2},      // 90-103 number, 2 decimals
				{Name: "Leerstellen", Pos: 104, Len: 152, Filler: true},                                                 // 104-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                   // 256 number, no decimals
			},
		},
		// Record type 0221, part 2, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.2.1.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.2.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                 // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1}, // 61 text
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 62, Len: 12, Kind: Numeric, Decimals: 2}, // 62-73 number, 2 decimals
				{Name: "Leerstellen", Pos: 74, Len: 182, Filler: true},                                                        // 74-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                         // 256 number, no decimals
			},
		},
		// Record type 0221, part 7, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.2.7.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "7", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.2.7.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                  // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                  // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                    // 62-63 text
				{Name: "Nächste Auszahlungssumme in Währungseinheiten", Pos: 64, Len: 14, Kind: Numeric, Decimals: 2}, // 64-77 number, 2 decimals
				{Name: "Leerstellen", Pos: 78, Len: 178, Filler: true},                                                // 78-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                 // 256 number, no decimals
			},
		},
		// Record type 0221, part 8, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.2.8.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.2.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                          // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                          // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                            // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 14, Kind: Numeric, Decimals: 2},         // 64-77 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 78, Len: 14, Kind: Numeric, Decimals: 2}, // 78-91 number, 2 decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 92, Len: 14, Kind: Numeric, Decimals: 2},             // 92-105 number, 2 decimals
				{Name: "Leerstellen", Pos: 106, Len: 150, Filler: true},                                                       // 106-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                        // 256 text
			},
		},
		// Record type 0221, part 2, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.48.1.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.48.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"4", "8"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 4, 8 of this field (subtype 48 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                 // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1}, // 61 text
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 62, Len: 12, Kind: Numeric, Decimals: 2}, // 62-73 number, 2 decimals
				{Name: "Leerstellen", Pos: 74, Len: 182, Filler: true},                                                        // 74-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                         // 256 number, no decimals
			},
		},
		// Record type 0221, part 1, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.5.1.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.5.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                            // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                            // 61 text
				{Name: "Versicherungssumme in Währungseinheiten", Pos: 62, Len: 14, Kind: Numeric, Decimals: 2}, // 62-75 number, 2 decimals
				{Name: "Leerstellen", Pos: 76, Len: 180, Filler: true},                                          // 76-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                           // 256 number, no decimals
			},
		},
		// Record type 0221, part 2, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.5.1.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.5.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                 // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1}, // 61 text
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 62, Len: 12, Kind: Numeric, Decimals: 2}, // 62-73 number, 2 decimals
				{Name: "Leerstellen", Pos: 74, Len: 182, Filler: true},                                                        // 74-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                         // 256 number, no decimals
			},
		},
		// Record type 0221, part 8, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.5.8.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.5.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                          // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                          // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                            // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 14, Kind: Numeric, Decimals: 2},         // 64-77 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 78, Len: 14, Kind: Numeric, Decimals: 2}, // 78-91 number, 2 decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 92, Len: 14, Kind: Numeric, Decimals: 2},             // 92-105 number, 2 decimals
				{Name: "Leerstellen", Pos: 106, Len: 150, Filler: true},                                                       // 106-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                        // 256 text
			},
		},
		// Record type 0221, part 1, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.6.1.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.6.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                     // 61 text
				{Name: "Unfallsumme in Währungseinheiten", Pos: 62, Len: 14, Kind: Numeric, Decimals: 2}, // 62-75 number, 2 decimals
				{Name: "Leerstellen", Pos: 76, Len: 180, Filler: true},                                   // 76-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                    // 256 number, no decimals
			},
		},
		// Record type 0221, part 2, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.6.1.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.6.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                 // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1}, // 61 text
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 62, Len: 12, Kind: Numeric, Decimals: 2}, // 62-73 number, 2 decimals
				{Name: "Leerstellen", Pos: 74, Len: 182, Filler: true},                                                        // 74-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                         // 256 number, no decimals
			},
		},
		// Record type 0221, part 8, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.6.8.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.6.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                       // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                       // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                         // 62-63 text
				{Name: "Absolute Unfalländerungssumme in Währungseinheiten", Pos: 64, Len: 14, Kind: Numeric, Decimals: 2}, // 64-77 number, 2 decimals
				{Name: "Nächste Unfallsumme in Währungseinheiten", Pos: 78, Len: 14, Kind: Numeric, Decimals: 2},           // 78-91 number, 2 decimals
				{Name: "Leerstellen", Pos: 92, Len: 164, Filler: true},                                                     // 92-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                      // 256 number, no decimals
			},
		},
		// Record type 0221, part 1, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.7.1.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.7.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                      // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                      // 61 text
				{Name: "Beitragssumme in Währungseinheiten", Pos: 62, Len: 14, Kind: Numeric, Decimals: 2},                // 62-75 number, 2 decimals
				{Name: "Todesfall VS in Währungseinheiten", Pos: 76, Len: 14, Kind: Numeric, Decimals: 2},                 // 76-89 number, 2 decimals
				{Name: "Erlebensfall VS II in Währungseinheiten", Pos: 90, Len: 14, Kind: Numeric, Decimals: 2},           // 90-103 number, 2 decimals
				{Name: "Beitragsfreie Beitragssumme in Währungseinheiten", Pos: 104, Len: 14, Kind: Numeric, Decimals: 2}, // 104-117 number, 2 decimals
				{Name: "Beitragsfreie Todesfall VS in Währungseinheiten", Pos: 118, Len: 14, Kind: Numeric, Decimals: 2},  // 118-131 number, 2 decimals
				{Name: "Rückkaufswert in Währungseinheiten", Pos: 132, Len: 14, Kind: Numeric, Decimals: 2},               // 132-145 number, 2 decimals
				{Name: "Leerstellen", Pos: 146, Len: 110, Filler: true},                                                   // 146-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                     // 256 number, no decimals
			},
		},
		// Record type 0221, part 2, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.7.1.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.7.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                 // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1}, // 61 text
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 62, Len: 12, Kind: Numeric, Decimals: 2}, // 62-73 number, 2 decimals
				{Name: "Leerstellen", Pos: 74, Len: 182, Filler: true},                                                        // 74-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                         // 256 number, no decimals
			},
		},
		// Record type 0221, part 8, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.7.8.htm
		{
			RecordType: "0221", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.010.7.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                          // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                          // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                            // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 14, Kind: Numeric, Decimals: 2},         // 64-77 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 78, Len: 14, Kind: Numeric, Decimals: 2}, // 78-91 number, 2 decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 92, Len: 14, Kind: Numeric, Decimals: 2},             // 92-105 number, 2 decimals
				// Supplement S8 at position 106 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Anfängliche Beitragssumme in Währungseinheiten", Pos: 106, Len: 14, Kind: Numeric, Decimals: 2}, // 106-119 number, 2 decimals
				// Supplement S8 at position 120 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Absolute Beitragssummenänderungssumme in Währungseinheiten", Pos: 120, Len: 14, Kind: Numeric, Decimals: 2}, // 120-133 number, 2 decimals
				// Supplement S8 at position 134 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Nächste Beitragssumme in Währungseinheiten", Pos: 134, Len: 14, Kind: Numeric, Decimals: 2}, // 134-147 number, 2 decimals
				{Name: "Leerstellen", Pos: 148, Len: 108, Filler: true},                                             // 148-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                              // 256 text
			},
		},
		// Record type 0221, part 1, line of business 070, version 1.2. Described in the releases 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.070.htm
		{
			RecordType: "0221", LineOfBusiness: "070", Part: "1", PartPos: 53, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.070.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                           // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                        // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                           // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                        // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                     // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                      // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                   // 33-42 text
				{Name: "Risikogruppe / Risikoart", Pos: 43, Len: 5, Table: "anlage-30"},                    // 43-47 text, values in table anlage-30
				{Name: "lfd. Nummer", Pos: 48, Len: 5, Kind: Numeric},                                      // 48-52 number, no decimals
				{Name: "Satznummer", Pos: 53, Len: 1, Kind: Numeric},                                       // 53 number, no decimals
				{Name: "Deckungssumme in Währungseinheiten", Pos: 54, Len: 14, Kind: Numeric, Decimals: 2}, // 54-67 number, 2 decimals
				{Name: "Leerstellen", Pos: 68, Len: 189, Filler: true},                                     // 68-256 filler, blank
			},
		},
		// Record type 0221, part 2, line of business 070, version 1.2. Described in the releases 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.070.htm
		{
			RecordType: "0221", LineOfBusiness: "070", Part: "2", PartPos: 53, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.070.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                      // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                         // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                      // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                   // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                 // 33-42 text
				{Name: "Risikogruppe / Risikoart", Pos: 43, Len: 5, Table: "anlage-30"},                  // 43-47 text, values in table anlage-30
				{Name: "lfd. Nummer", Pos: 48, Len: 5, Kind: Numeric},                                    // 48-52 number, no decimals
				{Name: "Satznummer", Pos: 53, Len: 1, Kind: Numeric},                                     // 53 number, no decimals
				{Name: "Zuschlag-1 in Währungseinheiten", Pos: 54, Len: 12, Kind: Numeric, Decimals: 2},  // 54-65 number, 2 decimals
				{Name: "Zuschlag-2 in Währungseinheiten", Pos: 66, Len: 12, Kind: Numeric, Decimals: 2},  // 66-77 number, 2 decimals
				{Name: "Abschlag-1 in Währungseinheiten", Pos: 78, Len: 12, Kind: Numeric, Decimals: 2},  // 78-89 number, 2 decimals
				{Name: "Abschlag-2 in Währungseinheiten", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},  // 90-101 number, 2 decimals
				{Name: "Abschlag-3 in Währungseinheiten", Pos: 102, Len: 12, Kind: Numeric, Decimals: 2}, // 102-113 number, 2 decimals
				{Name: "Referenznummer", Pos: 114, Len: 7},                                               // 114-120 text
				{Name: "Leerstellen", Pos: 121, Len: 136, Filler: true},                                  // 121-256 filler, blank
			},
		},
		// Record type 0221, part 2, line of business 170, version 1.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.170.htm
		{
			RecordType: "0221", LineOfBusiness: "170", Part: "2", PartPos: 50, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.170.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                              // 33-42 text
				{Name: "Lfd. Nr. Versicherungsgrundstück", Pos: 43, Len: 3, Kind: Numeric},                            // 43-45 number, no decimals
				{Name: "Lfd. Nr. Position des Maschinenverzeichnisses", Pos: 46, Len: 4, Kind: Numeric},               // 46-49 number, no decimals
				{Name: "Satznummer", Pos: 50, Len: 1},                                                                 // 50 text
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 51, Len: 14, Kind: Numeric, Decimals: 2}, // 51-64 number, 2 decimals
				{Name: "Referenznummer", Pos: 65, Len: 7},                                                             // 65-71 text
				{Name: "Leerstellen", Pos: 72, Len: 185, Filler: true},                                                // 72-256 filler, blank
			},
		},
		// Record type 0221, part 2, line of business 190, version 1.1. Described in the releases 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.190.htm
		{
			RecordType: "0221", LineOfBusiness: "190", Part: "2", PartPos: 49, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.190.htm",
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
				{Name: "Satznummer", Pos: 49, Len: 1},                                                           // 49 text
				{Name: "Versicherungssumme in Währungseinheiten", Pos: 50, Len: 14, Kind: Numeric, Decimals: 2}, // 50-63 number, 2 decimals
				{Name: "Referenznummer", Pos: 64, Len: 7},                                                       // 64-70 text
				{Name: "Leerstellen", Pos: 71, Len: 186, Filler: true},                                          // 71-256 filler, blank
			},
		},
		// Record type 0221, part 2, line of business 030, version 1.2. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.030.htm
		{
			RecordType: "0221", LineOfBusiness: "030", Part: "2", PartPos: 49, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.030.htm",
			Discriminators: []Discriminator{
				{Pos: 256, Values: []string{"X"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                 // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                            // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric}, // 43-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1},                                                               // 49 text
				{Name: "Tod", Pos: 50, Len: 14, Kind: Numeric, Decimals: 2},                                         // 50-63 number, 2 decimals
				{Name: "Invalidität", Pos: 64, Len: 14, Kind: Numeric, Decimals: 2},                                 // 64-77 number, 2 decimals
				{Name: "Tagegeld 1", Pos: 78, Len: 10, Kind: Numeric, Decimals: 2},                                  // 78-87 number, 2 decimals
				{Name: "Tagegeld 2", Pos: 88, Len: 10, Kind: Numeric, Decimals: 2},                                  // 88-97 number, 2 decimals
				{Name: "Krankenhaustagegeld", Pos: 98, Len: 10, Kind: Numeric, Decimals: 2},                         // 98-107 number, 2 decimals
				{Name: "Genesungsgeld", Pos: 108, Len: 10, Kind: Numeric, Decimals: 2},                              // 108-117 number, 2 decimals
				{Name: "Übergangsentschädigung", Pos: 118, Len: 14, Kind: Numeric, Decimals: 2},                     // 118-131 number, 2 decimals
				{Name: "Heilkosten", Pos: 132, Len: 14, Kind: Numeric, Decimals: 2},                                 // 132-145 number, 2 decimals
				{Name: "Feste Rente", Pos: 146, Len: 14, Kind: Numeric, Decimals: 2},                                // 146-159 number, 2 decimals
				{Name: "Kosmetische Operationen", Pos: 160, Len: 14, Kind: Numeric, Decimals: 2},                    // 160-173 number, 2 decimals
				{Name: "Kurkosten", Pos: 174, Len: 14, Kind: Numeric, Decimals: 2},                                  // 174-187 number, 2 decimals
				{Name: "Bergungskosten", Pos: 188, Len: 14, Kind: Numeric, Decimals: 2},                             // 188-201 number, 2 decimals
				{Name: "Leerstellen", Pos: 202, Len: 54, Filler: true},                                              // 202-255 filler, blank
				// Supplement S4 at position 256 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): the page describes it as a repetition or constant ("X"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Zusätzliche Satzkennung", Pos: 256, Len: 1}, // 256 text
			},
		},
		// Record type 0221, part 3, line of business 030, version 1.2. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.030.htm
		{
			RecordType: "0221", LineOfBusiness: "030", Part: "3", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"3"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1},                                     // 43 text
				{Name: "Serviceleistungen", Pos: 44, Len: 14, Kind: Numeric, Decimals: 2}, // 44-57 number, 2 decimals
				{Name: "Referenznummer", Pos: 58, Len: 7},                                 // 58-64 text
				{Name: "Leerstellen", Pos: 65, Len: 185, Filler: true},                    // 65-249 filler, blank
				// Supplement S2 at position 250 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): the page describes it as a repetition or constant ("3"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},                                                  // 250 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 251, Len: 6, Kind: Numeric}, // 251-256 number, no decimals
			},
		},
		// Record type 0221, part 1, line of business 140, version 1.1. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.140.htm
		{
			RecordType: "0221", LineOfBusiness: "140", Part: "1", PartPos: 51, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.140.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                // 33-42 text
				{Name: "Wagnis", Pos: 43, Len: 4},                                                                       // 43-46 text
				{Name: "Objekt-Nr.", Pos: 47, Len: 4},                                                                   // 47-50 text
				{Name: "Satznummer", Pos: 51, Len: 1},                                                                   // 51 text
				{Name: "Basisversicherungssumme in Währungseinheiten", Pos: 52, Len: 14, Kind: Numeric, Decimals: 2},    // 52-65 number, 2 decimals
				{Name: "Versicherungssumme aktuell in Währungseinheiten", Pos: 66, Len: 14, Kind: Numeric, Decimals: 2}, // 66-79 number, 2 decimals
				{Name: "Referenznummer", Pos: 80, Len: 7},                                                               // 80-86 text
				{Name: "Leerstellen", Pos: 87, Len: 170, Filler: true},                                                  // 87-256 filler, blank
			},
		},
		// Record type 0221, part 1, line of business 130, version 1.1. Described in the releases 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.130.htm
		{
			RecordType: "0221", LineOfBusiness: "130", Part: "1", PartPos: NoPartNumber, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.130.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                              // 33-42 text
				{Name: "Art der Summe", Pos: 43, Len: 3, Table: "anlage-13"},                                                          // 43-45 text, values in table anlage-13
				{Name: "Versicherungssumme/ Entschädigungsgrenze in Währungseinheiten", Pos: 46, Len: 14, Kind: Numeric, Decimals: 2}, // 46-59 number, 2 decimals
				{Name: "Gefahren lfd. Nummer", Pos: 60, Len: 6},                                                                       // 60-65 text
				{Name: "Referenznummer", Pos: 66, Len: 7},                                                                             // 66-72 text
				{Name: "Leerstellen", Pos: 73, Len: 179, Filler: true},                                                                // 73-251 filler, blank
				{Name: "Objektnummer", Pos: 252, Len: 5, Kind: Numeric},                                                               // 252-256 number, no decimals
			},
		},
		// Record type 0221, part 1, line of business 510, version 1.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.510.htm
		{
			RecordType: "0221", LineOfBusiness: "510", Part: "1", PartPos: 256, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0221.510.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                              // 33-42 text
				{Name: "lfd.-Nummer des versicherten Fahrzeuges", Pos: 43, Len: 1},                    // 43 text
				{Name: "Wagniskennziffer", Pos: 44, Len: 3, Table: "anlage-36"},                       // 44-46 text, values in table anlage-36
				{Name: "Zuschlag in Währungseinheiten", Pos: 47, Len: 12, Kind: Numeric, Decimals: 2}, // 47-58 number, 2 decimals
				{Name: "Abschlag in Währungseinheiten", Pos: 59, Len: 12, Kind: Numeric, Decimals: 2}, // 59-70 number, 2 decimals
				{Name: "Referenznummer", Pos: 71, Len: 7},                                             // 71-77 text
				{Name: "Leerstellen", Pos: 78, Len: 178, Filler: true},                                // 78-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                // 256 text
			},
		},
		// Record type 0221, part 2, line of business 140, version 1.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0221.140.htm
		{
			RecordType: "0221", LineOfBusiness: "140", Part: "2", PartPos: 51, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0221.140.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                // 33-42 text
				{Name: "Wagnis", Pos: 43, Len: 4},                                                                       // 43-46 text
				{Name: "Objekt-Nr.", Pos: 47, Len: 4},                                                                   // 47-50 text
				{Name: "Satznummer", Pos: 51, Len: 1},                                                                   // 51 text
				{Name: "Basisversicherungssumme in Währungseinheiten", Pos: 52, Len: 14, Kind: Numeric, Decimals: 2},    // 52-65 number, 2 decimals
				{Name: "Versicherungssumme aktuell in Währungseinheiten", Pos: 66, Len: 14, Kind: Numeric, Decimals: 2}, // 66-79 number, 2 decimals
				{Name: "Referenznummer", Pos: 80, Len: 7},                                                               // 80-86 text
				{Name: "Leerstellen", Pos: 87, Len: 170, Filler: true},                                                  // 87-256 filler, blank
			},
		},
		// Record type 0221, part 1, line of business 040, version 1.1. Described in the releases 2005, 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0221.040.htm
		{
			RecordType: "0221", LineOfBusiness: "040", Part: "1", PartPos: 51, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0221.040.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                             // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                          // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                             // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                          // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                       // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                        // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                     // 33-42 text
				{Name: "Wagnisart", Pos: 43, Len: 6, Table: "anlage-16"},                                     // 43-48 text, values in table anlage-16
				{Name: "Ordnungs-Nummer für Wagniszusatz", Pos: 49, Len: 2, Kind: Numeric},                   // 49-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1},                                                        // 51 text
				{Name: "Deckungssumme 1 in Währungseinheiten", Pos: 52, Len: 14, Kind: Numeric, Decimals: 2}, // 52-65 number, 2 decimals
				{Name: "Deckungssumme 2 in Währungseinheiten", Pos: 66, Len: 14, Kind: Numeric, Decimals: 2}, // 66-79 number, 2 decimals
				{Name: "Deckungssumme 3 in Währungseinheiten", Pos: 80, Len: 14, Kind: Numeric, Decimals: 2}, // 80-93 number, 2 decimals
				{Name: "Deckungssumme 4 in Währungseinheiten", Pos: 94, Len: 14, Kind: Numeric, Decimals: 2}, // 94-107 number, 2 decimals
				{Name: "Referenznummer", Pos: 108, Len: 7},                                                   // 108-114 text
				{Name: "Leerstellen", Pos: 115, Len: 142, Filler: true},                                      // 115-256 filler, blank
			},
		},
		// Record type 0221, part 1, line of business 070, version 1.1. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0221.070.htm
		{
			RecordType: "0221", LineOfBusiness: "070", Part: "1", PartPos: 53, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0221.070.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                           // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                        // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                           // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                        // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                     // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                      // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                   // 33-42 text
				{Name: "Risikogruppe", Pos: 43, Len: 2, Table: "anlage-29"},                                // 43-44 text, values in table anlage-29
				{Name: "Risikoart", Pos: 45, Len: 3},                                                       // 45-47 text
				{Name: "lfd. Nummer", Pos: 48, Len: 5, Kind: Numeric},                                      // 48-52 number, no decimals
				{Name: "Satznummer", Pos: 53, Len: 1, Kind: Numeric},                                       // 53 number, no decimals
				{Name: "Deckungssumme in Währungseinheiten", Pos: 54, Len: 14, Kind: Numeric, Decimals: 2}, // 54-67 number, 2 decimals
				{Name: "Leerstellen", Pos: 68, Len: 189, Filler: true},                                     // 68-256 filler, blank
			},
		},
		// Record type 0221, part 2, line of business 070, version 1.1. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0221.070.htm
		{
			RecordType: "0221", LineOfBusiness: "070", Part: "2", PartPos: 53, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0221.070.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                      // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                         // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                      // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                   // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                 // 33-42 text
				{Name: "Risikogruppe", Pos: 43, Len: 2, Table: "anlage-29"},                              // 43-44 text, values in table anlage-29
				{Name: "Risikoart", Pos: 45, Len: 3},                                                     // 45-47 text
				{Name: "lfd. Nummer", Pos: 48, Len: 5, Kind: Numeric},                                    // 48-52 number, no decimals
				{Name: "Satznummer", Pos: 53, Len: 1, Kind: Numeric},                                     // 53 number, no decimals
				{Name: "Zuschlag-1 in Währungseinheiten", Pos: 54, Len: 12, Kind: Numeric, Decimals: 2},  // 54-65 number, 2 decimals
				{Name: "Zuschlag-2 in Währungseinheiten", Pos: 66, Len: 12, Kind: Numeric, Decimals: 2},  // 66-77 number, 2 decimals
				{Name: "Abschlag-1 in Währungseinheiten", Pos: 78, Len: 12, Kind: Numeric, Decimals: 2},  // 78-89 number, 2 decimals
				{Name: "Abschlag-2 in Währungseinheiten", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},  // 90-101 number, 2 decimals
				{Name: "Abschlag-3 in Währungseinheiten", Pos: 102, Len: 12, Kind: Numeric, Decimals: 2}, // 102-113 number, 2 decimals
				{Name: "Referenznummer", Pos: 114, Len: 7},                                               // 114-120 text
				{Name: "Leerstellen", Pos: 121, Len: 136, Filler: true},                                  // 121-256 filler, blank
			},
		},
		// Record type 0221, part 2, line of business 190, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0221.190.htm
		{
			RecordType: "0221", LineOfBusiness: "190", Part: "2", PartPos: 49, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0221.190.htm",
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
				{Name: "Satznummer", Pos: 49, Len: 1},                                                           // 49 text
				{Name: "Versicherungssumme in Währungseinheiten", Pos: 50, Len: 14, Kind: Numeric, Decimals: 2}, // 50-63 number, 2 decimals
				{Name: "Leerstellen", Pos: 64, Len: 193, Filler: true},                                          // 64-256 filler, blank
			},
		},
		// Record type 0221, part 1, line of business 130, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0221.130.htm
		{
			RecordType: "0221", LineOfBusiness: "130", Part: "1", PartPos: NoPartNumber, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0221.130.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                              // 33-42 text
				{Name: "Art der Summe", Pos: 43, Len: 3, Table: "anlage-13"},                                                          // 43-45 text, values in table anlage-13
				{Name: "Versicherungssumme/ Entschädigungsgrenze in Währungseinheiten", Pos: 46, Len: 14, Kind: Numeric, Decimals: 2}, // 46-59 number, 2 decimals
				{Name: "Gefahren lfd. Nummer", Pos: 60, Len: 6},                                                                       // 60-65 text
				{Name: "Leerstellen", Pos: 66, Len: 186, Filler: true},                                                                // 66-251 filler, blank
				{Name: "Objektnummer", Pos: 252, Len: 5, Kind: Numeric},                                                               // 252-256 number, no decimals
			},
		},
	}
}

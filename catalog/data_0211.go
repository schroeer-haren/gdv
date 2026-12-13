// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0211 returns the layouts of 0211 (a record type, with its line of business if the record type did not fit one file).
func layouts0211() []LayoutData {
	return []LayoutData{
		// Record type 0211, part 1, fallback layout of the lines of business, version 1.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.000.htm
		{
			RecordType: "0211", LineOfBusiness: Fallback, Part: "1", PartPos: 43, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.000.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                              // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                              // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                           // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                        // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                         // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                      // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1},                                                         // 43 text
				{Name: "Erweiterter BerVersV-Schlüssel", Pos: 44, Len: 5, Kind: Numeric, Table: "anlage-100"}, // 44-48 number, no decimals, values in table anlage-100
				// Supplement S8 at position 49 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Versicherte Summe 1 in Währungseinheiten", Pos: 49, Len: 14, Kind: Numeric, Decimals: 2}, // 49-62 number, 2 decimals
				// Supplement S8 at position 63 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Versicherte Summe 2 in Währungseinheiten", Pos: 63, Len: 14, Kind: Numeric, Decimals: 2}, // 63-76 number, 2 decimals
				// Supplement S8 at position 77 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Versicherte Summe 3 in Währungseinheiten", Pos: 77, Len: 14, Kind: Numeric, Decimals: 2}, // 77-90 number, 2 decimals
				{Name: "Referenznummer", Pos: 91, Len: 7},                                                        // 91-97 text
				{Name: "Leerstellen", Pos: 98, Len: 159, Filler: true},                                           // 98-256 filler, blank
			},
		},
		// Record type 0211, part 1, line of business 080, version 1.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.080.htm
		{
			RecordType: "0211", LineOfBusiness: "080", Part: "1", PartPos: 43, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.080.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                              // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1},                                                                 // 43 text
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 44, Len: 14, Kind: Numeric, Decimals: 2}, // 44-57 number, 2 decimals
				{Name: "Referenznummer", Pos: 58, Len: 7},                                                             // 58-64 text
				{Name: "Leerstellen", Pos: 65, Len: 192, Filler: true},                                                // 65-256 filler, blank
			},
		},
		// Record type 0211, part 1, line of business 110, version 1.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.110.htm
		{
			RecordType: "0211", LineOfBusiness: "110", Part: "1", PartPos: 256, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.110.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                              // 33-42 text
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 43, Len: 14, Kind: Numeric, Decimals: 2}, // 43-56 number, 2 decimals
				{Name: "Referenznummer", Pos: 57, Len: 7},                                                             // 57-63 text
				{Name: "Leerstellen", Pos: 64, Len: 192, Filler: true},                                                // 64-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                // 256 text
			},
		},
		// Record type 0211, part 1, line of business 040, version 1.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.040.htm
		{
			RecordType: "0211", LineOfBusiness: "040", Part: "1", PartPos: 256, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.040.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                             // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                          // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                             // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                          // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                       // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                        // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                     // 33-42 text
				{Name: "Deckungssumme 1 in Währungseinheiten", Pos: 43, Len: 14, Kind: Numeric, Decimals: 2}, // 43-56 number, 2 decimals
				{Name: "Deckungssumme 2 in Währungseinheiten", Pos: 57, Len: 14, Kind: Numeric, Decimals: 2}, // 57-70 number, 2 decimals
				{Name: "Deckungssumme 3 in Währungseinheiten", Pos: 71, Len: 14, Kind: Numeric, Decimals: 2}, // 71-84 number, 2 decimals
				{Name: "Deckungssumme 4 in Währungseinheiten", Pos: 85, Len: 14, Kind: Numeric, Decimals: 2}, // 85-98 number, 2 decimals
				{Name: "Referenznummer", Pos: 99, Len: 7},                                                    // 99-105 text
				{Name: "Leerstellen", Pos: 106, Len: 150, Filler: true},                                      // 106-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                       // 256 text
			},
		},
		// Record type 0211, part 1, line of business 050, version 1.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.050.htm
		{
			RecordType: "0211", LineOfBusiness: "050", Part: "1", PartPos: 256, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.050.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                              // 33-42 text
				{Name: "Neupreis in Währungseinheiten", Pos: 43, Len: 12, Kind: Numeric, Decimals: 2}, // 43-54 number, 2 decimals
				{Name: "Mehrwert in Währungseinheiten", Pos: 55, Len: 12, Kind: Numeric, Decimals: 2}, // 55-66 number, 2 decimals
				{Name: "Referenznummer", Pos: 67, Len: 7},                                             // 67-73 text
				{Name: "Lfd. Nummer", Pos: 74, Len: 4},                                                // 74-77 text
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 78, Len: 17},                   // 78-94 text
				{Name: "Leerstellen", Pos: 95, Len: 161, Filler: true},                                // 95-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                // 256 text
			},
		},
		// Record type 0211, part 1, line of business 010, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.010.htm
		{
			RecordType: "0211", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.010.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                               // 33-42 text
				{Name: "Vorlaufsumme in Währungseinheiten", Pos: 43, Len: 14, Kind: Numeric, Decimals: 2},              // 43-56 number, 2 decimals
				{Name: "Zukünftiger Gesamtbeitrag in Währungseinheiten", Pos: 57, Len: 12, Kind: Numeric, Decimals: 2}, // 57-68 number, 2 decimals
				{Name: "Leerstellen", Pos: 69, Len: 187, Filler: true},                                                 // 69-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                 // 256 text
			},
		},
		// Record type 0211, part 1, line of business 170, version 1.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.170.htm
		{
			RecordType: "0211", LineOfBusiness: "170", Part: "1", PartPos: 43, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.170.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                              // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1},                                                                 // 43 text
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 44, Len: 14, Kind: Numeric, Decimals: 2}, // 44-57 number, 2 decimals
				{Name: "Referenznummer", Pos: 58, Len: 7},                                                             // 58-64 text
				{Name: "Leerstellen", Pos: 65, Len: 192, Filler: true},                                                // 65-256 filler, blank
			},
		},
		// Record type 0211, part 1, line of business 190, version 1.1. Described in the releases 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.190.htm
		{
			RecordType: "0211", LineOfBusiness: "190", Part: "1", PartPos: 43, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.190.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                              // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1},                                                                 // 43 text
				{Name: "GDV-Spartenschlüssel", Pos: 44, Len: 2, Kind: Numeric},                                        // 44-45 number, no decimals
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 46, Len: 14, Kind: Numeric, Decimals: 2}, // 46-59 number, 2 decimals
				{Name: "Referenznummer", Pos: 60, Len: 7},                                                             // 60-66 text
				{Name: "Leerstellen", Pos: 67, Len: 190, Filler: true},                                                // 67-256 filler, blank
			},
		},
		// Record type 0211, part 1, line of business 140, version 1.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.140.htm
		{
			RecordType: "0211", LineOfBusiness: "140", Part: "1", PartPos: 256, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.140.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                              // 33-42 text
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 43, Len: 14, Kind: Numeric, Decimals: 2}, // 43-56 number, 2 decimals
				{Name: "Referenznummer", Pos: 57, Len: 7},                                                             // 57-63 text
				{Name: "Leerstellen", Pos: 64, Len: 192, Filler: true},                                                // 64-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                // 256 text
			},
		},
		// Record type 0211, part 1, line of business 130, version 1.1. Described in the releases 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.130.htm
		{
			RecordType: "0211", LineOfBusiness: "130", Part: "1", PartPos: NoPartNumber, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0211.130.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                              // 33-42 text
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 43, Len: 14, Kind: Numeric, Decimals: 2}, // 43-56 number, 2 decimals
				{Name: "Referenznummer", Pos: 57, Len: 7},                                                             // 57-63 text
				{Name: "Leerstellen", Pos: 64, Len: 188, Filler: true},                                                // 64-251 filler, blank
				{Name: "Objektnummer", Pos: 252, Len: 5, Kind: Numeric},                                               // 252-256 number, no decimals
			},
		},
		// Record type 0211, part 1, line of business 190, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0211.190.htm
		{
			RecordType: "0211", LineOfBusiness: "190", Part: "1", PartPos: 43, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0211.190.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                              // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1},                                                                 // 43 text
				{Name: "GDV-Spartenschlüssel", Pos: 44, Len: 2, Kind: Numeric},                                        // 44-45 number, no decimals
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 46, Len: 14, Kind: Numeric, Decimals: 2}, // 46-59 number, 2 decimals
				{Name: "Leerstellen", Pos: 60, Len: 197, Filler: true},                                                // 60-256 filler, blank
			},
		},
		// Record type 0211, part 1, line of business 130, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0211.130.htm
		{
			RecordType: "0211", LineOfBusiness: "130", Part: "1", PartPos: NoPartNumber, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0211.130.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                              // 33-42 text
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 43, Len: 14, Kind: Numeric, Decimals: 2}, // 43-56 number, 2 decimals
				{Name: "Leerstellen", Pos: 57, Len: 195, Filler: true},                                                // 57-251 filler, blank
				{Name: "Objektnummer", Pos: 252, Len: 5, Kind: Numeric},                                               // 252-256 number, no decimals
			},
		},
	}
}

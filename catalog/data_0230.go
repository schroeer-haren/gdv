// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0230 returns the layouts of 0230 (a record type, with its line of business if the record type did not fit one file).
func layouts0230() []LayoutData {
	return []LayoutData{
		// Record type 0230, part 1, line of business 050, version 1.0. Described in the releases 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0230.050.htm
		{
			RecordType: "0230", LineOfBusiness: "050", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0230.050.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                  // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                               // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                  // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},               // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                            // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                             // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                          // 33-42 text
				{Name: "Amtliches Kennzeichen", Pos: 43, Len: 12},                                 // 43-54 text
				{Name: "Art des amtlichen Kennzeichens", Pos: 55, Len: 2, Table: "0210.050/2/11"}, // 55-56 text, values in table 0210.050/2/11
				{Name: "Versicherer", Pos: 57, Len: 5},                                            // 57-61 text
				{Name: "Versicherungsschein-Nummer", Pos: 62, Len: 17},                            // 62-78 text
				{Name: "Rolle W-AKZ", Pos: 79, Len: 2, Table: "0210.050/2/37"},                    // 79-80 text, values in table 0210.050/2/37
				{Name: "Leerstellen", Pos: 81, Len: 175, Filler: true},                            // 81-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                            // 256 text
			},
		},
		// Record type 0230, part 1, line of business 010, version 1.0. Described in the releases 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0230.010.htm
		{
			RecordType: "0230", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0230.010.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				{Name: "Wagnisart", Pos: 60, Len: 1},                                 // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                 // 61 text
				{Name: "Lfd. Nummer des Fonds", Pos: 62, Len: 4, Kind: Numeric},      // 62-65 number, no decimals
				{Name: "Wertpapierkennnummer", Pos: 66, Len: 6},                      // 66-71 text
				{Name: "Fondskennung", Pos: 72, Len: 10},                             // 72-81 text
				{Name: "ISIN-Nummer", Pos: 82, Len: 12},                              // 82-93 text
				{Name: "Fondsname", Pos: 94, Len: 50},                                // 94-143 text
				{Name: "Thesaur", Pos: 144, Len: 1, Table: "0052/1/18"},              // 144 text, values in table 0052/1/18
				{Name: "Anteile", Pos: 145, Len: 14, Kind: Numeric, Decimals: 6},     // 145-158 number, 6 decimals
				{Name: "Bezugsdatum", Pos: 159, Len: 8, Kind: Date},                  // 159-166 date DDMMYYYY, unknown parts as 00
				{Name: "Prozentsatz", Pos: 167, Len: 7, Kind: Numeric, Decimals: 4},  // 167-173 number, 4 decimals
				{Name: "Leerstellen", Pos: 174, Len: 82, Filler: true},               // 174-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                               // 256 text
			},
		},
		// Record type 0230, part 1, line of business 030, version 1.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0230.030.htm
		{
			RecordType: "0230", LineOfBusiness: "030", Part: "1", PartPos: 256, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0230.030.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                           // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                        // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                           // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                        // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                     // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                      // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                                   // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric},                        // 43-48 number, no decimals
				{Name: "Art der Leistung", Pos: 49, Len: 3, Kind: Numeric, Table: "anlage-80"},                                             // 49-51 number, no decimals, values in table anlage-80
				{Name: "Bezeichnung der Leistung", Pos: 52, Len: 30},                                                                       // 52-81 text
				{Name: "Laufende Nummer zur Art der Leistung", Pos: 82, Len: 3, Kind: Numeric},                                             // 82-84 number, no decimals
				{Name: "Art der Auszahlung", Pos: 85, Len: 2, Kind: Numeric, Table: "0225.010/1/14"},                                       // 85-86 number, no decimals, values in table 0225.010/1/14
				{Name: "Leistungszahlungsweise", Pos: 87, Len: 1, Table: "0225.010/1/15"},                                                  // 87 text, values in table 0225.010/1/15
				{Name: "Beginn der Zahlung ab Tag", Pos: 88, Len: 3, Kind: Numeric},                                                        // 88-90 number, no decimals
				{Name: "Leistung in WE", Pos: 91, Len: 14, Kind: Numeric, Decimals: 2},                                                     // 91-104 number, 2 decimals
				{Name: "Beitragssatz", Pos: 105, Len: 7, Kind: Numeric, Decimals: 4},                                                       // 105-111 number, 4 decimals
				{Name: "Art des Beitragssatzes", Pos: 112, Len: 2, Table: "0230.030/1/17"},                                                 // 112-113 text, values in table 0230.030/1/17
				{Name: "Beitrag in WE", Pos: 114, Len: 12, Kind: Numeric, Decimals: 2},                                                     // 114-125 number, 2 decimals
				{Name: "Prozentsatz progressive Invalidität / Mehrleistung bei Invalidität", Pos: 126, Len: 6, Kind: Numeric, Decimals: 2}, // 126-131 number, 2 decimals
				{Name: "Leistung ab Invaliditätsgrad in Prozent", Pos: 132, Len: 7, Kind: Numeric, Decimals: 4},                            // 132-138 number, 4 decimals
				{Name: "Referenznummer", Pos: 139, Len: 7},                                                                                 // 139-145 text
				{Name: "Dauer der Leistung in Monaten", Pos: 146, Len: 3, Kind: Numeric},                                                   // 146-148 number, no decimals
				{Name: "Ende der Leistungszahlung", Pos: 149, Len: 8, Kind: Date},                                                          // 149-156 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 157, Len: 99, Filler: true},                                                                     // 157-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                                     // 256 text
			},
		},
		// Record type 0230, part 1, line of business 140, version 1.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0230.140.htm
		{
			RecordType: "0230", LineOfBusiness: "140", Part: "1", PartPos: 256, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0230.140.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                      // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                         // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                      // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                   // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                 // 33-42 text
				{Name: "Bezug zur Wagnisnummer", Pos: 43, Len: 4},                                                        // 43-46 text
				{Name: "Bezug zur Objektnummer", Pos: 47, Len: 4},                                                        // 47-50 text
				{Name: "Laufende Nummer der Zusatzdeckung", Pos: 51, Len: 3, Kind: Numeric},                              // 51-53 number, no decimals
				{Name: "Bezeichnung der Zusatzdeckung", Pos: 54, Len: 30},                                                // 54-83 text
				{Name: "Versicherungssumme/ Entschädigungsgrenze in Währungseinheiten", Pos: 84, Len: 12, Kind: Numeric}, // 84-95 number, no decimals
				{Name: "Beitrag in Währungseinheiten", Pos: 96, Len: 12, Kind: Numeric, Decimals: 2},                     // 96-107 number, 2 decimals
				{Name: "Selbstbeteiligung in %", Pos: 108, Len: 5, Kind: Numeric, Decimals: 2},                           // 108-112 number, 2 decimals
				{Name: "Selbstbehalt in Währungseinheiten", Pos: 113, Len: 10, Kind: Numeric},                            // 113-122 number, no decimals
				{Name: "Referenznummer", Pos: 123, Len: 7},                                                               // 123-129 text
				{Name: "Selbstbeteiligung in WE (mind.)", Pos: 130, Len: 12, Kind: Numeric, Decimals: 2},                 // 130-141 number, 2 decimals
				{Name: "Selbstbeteiligung in WE (max.)", Pos: 142, Len: 12, Kind: Numeric, Decimals: 2},                  // 142-153 number, 2 decimals
				{Name: "Beitragssatz", Pos: 154, Len: 6, Kind: Numeric, Decimals: 3},                                     // 154-159 number, 3 decimals
				{Name: "Leerstellen", Pos: 160, Len: 96, Filler: true},                                                   // 160-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                   // 256 text
			},
		},
		// Record type 0230, part 1, line of business 030, version 1.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0230.030.htm
		{
			RecordType: "0230", LineOfBusiness: "030", Part: "1", PartPos: 256, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0230.030.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                           // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                        // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                           // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                        // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                     // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                      // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                                   // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric},                        // 43-48 number, no decimals
				{Name: "Art der Leistung", Pos: 49, Len: 3, Kind: Numeric, Table: "anlage-80"},                                             // 49-51 number, no decimals, values in table anlage-80
				{Name: "Bezeichnung der Leistung", Pos: 52, Len: 30},                                                                       // 52-81 text
				{Name: "Laufende Nummer zur Art der Leistung", Pos: 82, Len: 3, Kind: Numeric},                                             // 82-84 number, no decimals
				{Name: "Art der Auszahlung", Pos: 85, Len: 2, Kind: Numeric, Table: "0225.010/1/14"},                                       // 85-86 number, no decimals, values in table 0225.010/1/14
				{Name: "Leistungszahlungsweise", Pos: 87, Len: 1, Table: "0225.010/1/15"},                                                  // 87 text, values in table 0225.010/1/15
				{Name: "Beginn der Zahlung ab Tag", Pos: 88, Len: 3, Kind: Numeric},                                                        // 88-90 number, no decimals
				{Name: "Leistung in WE", Pos: 91, Len: 14, Kind: Numeric, Decimals: 2},                                                     // 91-104 number, 2 decimals
				{Name: "Beitragssatz", Pos: 105, Len: 7, Kind: Numeric, Decimals: 4},                                                       // 105-111 number, 4 decimals
				{Name: "Art des Beitragssatzes", Pos: 112, Len: 2, Table: "0230.030/1/17"},                                                 // 112-113 text, values in table 0230.030/1/17
				{Name: "Beitrag in WE", Pos: 114, Len: 12, Kind: Numeric, Decimals: 2},                                                     // 114-125 number, 2 decimals
				{Name: "Prozentsatz progressive Invalidität / Mehrleistung bei Invalidität", Pos: 126, Len: 6, Kind: Numeric, Decimals: 2}, // 126-131 number, 2 decimals
				{Name: "Leistung ab Invaliditätsgrad in Prozent", Pos: 132, Len: 7, Kind: Numeric, Decimals: 4},                            // 132-138 number, 4 decimals
				{Name: "Referenznummer", Pos: 139, Len: 7},                                                                                 // 139-145 text
				{Name: "Leerstellen", Pos: 146, Len: 110, Filler: true},                                                                    // 146-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                                     // 256 text
			},
		},
		// Record type 0230, part 1, line of business 140, version 1.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0230.140.htm
		{
			RecordType: "0230", LineOfBusiness: "140", Part: "1", PartPos: 256, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0230.140.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                      // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                         // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                      // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                   // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                 // 33-42 text
				{Name: "Bezug zur Wagnisnummer", Pos: 43, Len: 4},                                                        // 43-46 text
				{Name: "Bezug zur Objektnummer", Pos: 47, Len: 4},                                                        // 47-50 text
				{Name: "Laufende Nummer der Zusatzdeckung", Pos: 51, Len: 3, Kind: Numeric},                              // 51-53 number, no decimals
				{Name: "Bezeichnung der Zusatzdeckung", Pos: 54, Len: 30},                                                // 54-83 text
				{Name: "Versicherungssumme/ Entschädigungsgrenze in Währungseinheiten", Pos: 84, Len: 12, Kind: Numeric}, // 84-95 number, no decimals
				{Name: "Beitrag in Währungseinheiten", Pos: 96, Len: 12, Kind: Numeric, Decimals: 2},                     // 96-107 number, 2 decimals
				{Name: "Selbstbeteiligung in %", Pos: 108, Len: 5, Kind: Numeric, Decimals: 2},                           // 108-112 number, 2 decimals
				{Name: "Selbstbehalt in Währungseinheiten", Pos: 113, Len: 10, Kind: Numeric},                            // 113-122 number, no decimals
				{Name: "Referenznummer", Pos: 123, Len: 7},                                                               // 123-129 text
				{Name: "Leerstellen", Pos: 130, Len: 126, Filler: true},                                                  // 130-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                   // 256 text
			},
		},
		// Record type 0230, part 1, line of business 030, version 1.0. Described in the releases 2009, 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0230.030.htm
		{
			RecordType: "0230", LineOfBusiness: "030", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0230.030.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                           // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                        // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                           // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                        // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                     // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                      // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                                   // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric},                        // 43-48 number, no decimals
				{Name: "Art der Leistung", Pos: 49, Len: 3, Kind: Numeric, Table: "anlage-80"},                                             // 49-51 number, no decimals, values in table anlage-80
				{Name: "Bezeichnung der Leistung", Pos: 52, Len: 30},                                                                       // 52-81 text
				{Name: "Laufende Nummer zur Art der Leistung", Pos: 82, Len: 3, Kind: Numeric},                                             // 82-84 number, no decimals
				{Name: "Art der Auszahlung", Pos: 85, Len: 2, Kind: Numeric, Table: "0230.030/1/12"},                                       // 85-86 number, no decimals, values in table 0230.030/1/12
				{Name: "Leistungszahlungsweise", Pos: 87, Len: 1, Table: "0230.030/1/13"},                                                  // 87 text, values in table 0230.030/1/13
				{Name: "Beginn der Zahlung ab Tag", Pos: 88, Len: 3, Kind: Numeric},                                                        // 88-90 number, no decimals
				{Name: "Leistung in WE", Pos: 91, Len: 14, Kind: Numeric, Decimals: 2},                                                     // 91-104 number, 2 decimals
				{Name: "Beitragssatz", Pos: 105, Len: 7, Kind: Numeric, Decimals: 4},                                                       // 105-111 number, 4 decimals
				{Name: "Art des Beitragssatzes", Pos: 112, Len: 2, Table: "0230.030/1/17"},                                                 // 112-113 text, values in table 0230.030/1/17
				{Name: "Beitrag in WE", Pos: 114, Len: 12, Kind: Numeric, Decimals: 2},                                                     // 114-125 number, 2 decimals
				{Name: "Prozentsatz progressive Invalidität / Mehrleistung bei Invalidität", Pos: 126, Len: 6, Kind: Numeric, Decimals: 2}, // 126-131 number, 2 decimals
				{Name: "Leistung ab Invaliditätsgrad in Prozent", Pos: 132, Len: 7, Kind: Numeric, Decimals: 4},                            // 132-138 number, 4 decimals
				{Name: "Leerstellen", Pos: 139, Len: 117, Filler: true},                                                                    // 139-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                                     // 256 text
			},
		},
		// Record type 0230, part 1, line of business 140, version 1.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0230.140.htm
		{
			RecordType: "0230", LineOfBusiness: "140", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0230.140.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                      // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                         // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                      // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                   // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                 // 33-42 text
				{Name: "Bezug zur Wagnisnummer", Pos: 43, Len: 4},                                                        // 43-46 text
				{Name: "Bezug zur Objektnummer", Pos: 47, Len: 4},                                                        // 47-50 text
				{Name: "Laufende Nummer der Zusatzdeckung", Pos: 51, Len: 3, Kind: Numeric},                              // 51-53 number, no decimals
				{Name: "Bezeichnung der Zusatzdeckung", Pos: 54, Len: 30},                                                // 54-83 text
				{Name: "Versicherungssumme/ Entschädigungsgrenze in Währungseinheiten", Pos: 84, Len: 12, Kind: Numeric}, // 84-95 number, no decimals
				// Supplement S8 at position 96 (release 2013): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Beitrag in Währungseinheiten", Pos: 96, Len: 12, Kind: Numeric, Decimals: 2}, // 96-107 number, 2 decimals
				{Name: "Selbstbeteiligung in %", Pos: 108, Len: 5, Kind: Numeric, Decimals: 2},       // 108-112 number, 2 decimals
				{Name: "Selbstbehalt in Währungseinheiten", Pos: 113, Len: 10, Kind: Numeric},        // 113-122 number, no decimals
				{Name: "Leerstellen", Pos: 123, Len: 133, Filler: true},                              // 123-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                               // 256 text
			},
		},
	}
}

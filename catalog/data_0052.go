// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0052 returns the layouts of 0052 (a record type, with its line of business if the record type did not fit one file).
func layouts0052() []LayoutData {
	return []LayoutData{
		// Record type 0052, part 1, version 1.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0052.htm
		{
			RecordType: "0052", Part: "1", PartPos: 256, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0052.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                             // 33-42 text
				{Name: "Art des Geschäftsvorfalls - Kategorie", Pos: 43, Len: 3, Kind: Numeric, Table: "anlage-130"}, // 43-45 number, no decimals, values in table anlage-130
				{Name: "Aufgabedatum dieses Geschäftsvorfalls", Pos: 46, Len: 8, Kind: Date},                         // 46-53 date DDMMYYYY, unknown parts as 00
				{Name: "Aufgabeuhrzeit dieses Geschäftsvorfall", Pos: 54, Len: 6, Kind: Numeric},                     // 54-59 number, no decimals
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                                // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Vorgangsnummer VU", Pos: 68, Len: 17},                                                        // 68-84 text
				{Name: "Vorgangsnummer VM (Vermittler)", Pos: 85, Len: 17},                                           // 85-101 text
				{Name: "Sollstellung-/ Buchungssnummer VU", Pos: 102, Len: 17},                                       // 102-118 text
				{Name: "Sollstellung-/ Buchungssnummer VM", Pos: 119, Len: 17},                                       // 119-135 text
				{Name: "Anzahlungsbetrag", Pos: 136, Len: 12, Kind: Numeric, Decimals: 2},                            // 136-147 number, 2 decimals
				{Name: "Autorisierung durch den Antragsteller", Pos: 148, Len: 2, Table: "0052/1/17"},                // 148-149 text, values in table 0052/1/17
				{Name: "Postzustellung über Vermittler", Pos: 150, Len: 1, Table: "0052/1/18"},                       // 150 text, values in table 0052/1/18
				{Name: "Kategorie des Geschäftsvorfalls", Pos: 151, Len: 9, Kind: Numeric, Table: "anlage-131"},      // 151-159 number, no decimals, values in table anlage-131
				{Name: "Art des Geschäfstvorfalls - Klartext", Pos: 160, Len: 20},                                    // 160-179 text
				{Name: "Eingangsbestätigung erforderlich", Pos: 180, Len: 1, Table: "0052/1/18"},                     // 180 text, values in table 0052/1/18
				{Name: "Registrierungsnummer Vermittler", Pos: 181, Len: 15},                                         // 181-195 text
				{Name: "Vorgangsnummer VU Teil 2", Pos: 196, Len: 18},                                                // 196-213 text
				{Name: "Vorgangsnummer VM (Vermittler) Teil 2", Pos: 214, Len: 18},                                   // 214-231 text
				{Name: "Leerstellen", Pos: 232, Len: 24, Filler: true},                                               // 232-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                               // 256 text
			},
		},
		// Record type 0052, part 2, version 1.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0052.htm
		{
			RecordType: "0052", Part: "2", PartPos: 256, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0052.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Verfalldatum des Geschäftsvorfalls", Pos: 43, Len: 8, Kind: Date}, // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "Mehrzweckfeld", Pos: 51, Len: 30},                                 // 51-80 text
				{Name: "Leerstellen", Pos: 81, Len: 175, Filler: true},                    // 81-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                    // 256 text
			},
		},
		// Record type 0052, part 1, version 1.1. Described in the releases 2007, 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0052.htm
		{
			RecordType: "0052", Part: "1", PartPos: 256, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0052.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                             // 33-42 text
				{Name: "Art des Geschäftsvorfalls - Kategorie", Pos: 43, Len: 3, Kind: Numeric, Table: "anlage-130"}, // 43-45 number, no decimals, values in table anlage-130
				{Name: "Aufgabedatum dieses Geschäftsvorfalls", Pos: 46, Len: 8, Kind: Date},                         // 46-53 date DDMMYYYY, unknown parts as 00
				{Name: "Aufgabeuhrzeit dieses Geschäftsvorfall", Pos: 54, Len: 6, Kind: Numeric},                     // 54-59 number, no decimals
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                                // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Vorgangsnummer VU", Pos: 68, Len: 17},                                                        // 68-84 text
				{Name: "Vorgangsnummer VM (Vermittler)", Pos: 85, Len: 17},                                           // 85-101 text
				{Name: "Sollstellung-/ Buchungssnummer VU", Pos: 102, Len: 17},                                       // 102-118 text
				{Name: "Sollstellung-/ Buchungssnummer VM", Pos: 119, Len: 17},                                       // 119-135 text
				{Name: "Anzahlungsbetrag", Pos: 136, Len: 12, Kind: Numeric, Decimals: 2},                            // 136-147 number, 2 decimals
				{Name: "Autorisierung durch den Antragsteller", Pos: 148, Len: 2, Table: "0052/1/17"},                // 148-149 text, values in table 0052/1/17
				{Name: "Postzustellung über Vermittler", Pos: 150, Len: 1, Table: "0052/1/18"},                       // 150 text, values in table 0052/1/18
				{Name: "Kategorie des Geschäftsvorfalls", Pos: 151, Len: 9, Kind: Numeric, Table: "anlage-131"},      // 151-159 number, no decimals, values in table anlage-131
				{Name: "Art des Geschäfstvorfalls - Klartext", Pos: 160, Len: 20},                                    // 160-179 text
				{Name: "Eingangsbestätigung erforderlich", Pos: 180, Len: 1, Table: "0052/1/18"},                     // 180 text, values in table 0052/1/18
				{Name: "Registrierungsnummer Vermittler", Pos: 181, Len: 15},                                         // 181-195 text
				{Name: "Leerstellen", Pos: 196, Len: 60, Filler: true},                                               // 196-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                               // 256 text
			},
		},
		// Record type 0052, part 2, version 1.1. Described in the releases 2007, 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0052.htm
		{
			RecordType: "0052", Part: "2", PartPos: 256, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0052.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Verfalldatum des Geschäftsvorfalls", Pos: 43, Len: 8, Kind: Date}, // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "Mehrzweckfeld", Pos: 51, Len: 30},                                 // 51-80 text
				{Name: "Leerstellen", Pos: 81, Len: 175, Filler: true},                    // 81-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                    // 256 text
			},
		},
		// Record type 0052, part 1, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0052.htm
		{
			RecordType: "0052", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0052.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                      // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                         // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                      // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                   // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                 // 33-42 text
				{Name: "Art des Geschäftsvorfalls", Pos: 43, Len: 3, Kind: Numeric, Table: "anlage-130"}, // 43-45 number, no decimals, values in table anlage-130
				{Name: "Aufgabedatum dieses Geschäftsvorfalls", Pos: 46, Len: 8, Kind: Date},             // 46-53 date DDMMYYYY, unknown parts as 00
				{Name: "Aufgabeuhrzeit dieses Geschäftsvorfall", Pos: 54, Len: 6, Kind: Numeric},         // 54-59 number, no decimals
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                    // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Vorgangsnummer VU", Pos: 68, Len: 17},                                            // 68-84 text
				{Name: "Vorgangsnummer VM (Vermittler)", Pos: 85, Len: 17},                               // 85-101 text
				{Name: "Sollstellung-/ Buchungssnummer VU", Pos: 102, Len: 17},                           // 102-118 text
				{Name: "Sollstellung-/ Buchungssnummer VM", Pos: 119, Len: 17},                           // 119-135 text
				{Name: "Anzahlungsbetrag", Pos: 136, Len: 12, Kind: Numeric, Decimals: 2},                // 136-147 number, 2 decimals
				{Name: "Autorisierung durch den Antragsteller", Pos: 148, Len: 2, Table: "0052/1/17"},    // 148-149 text, values in table 0052/1/17
				{Name: "Postzustellung über Vermittler", Pos: 150, Len: 1, Table: "0052/1/18"},           // 150 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 151, Len: 105, Filler: true},                                  // 151-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                    // 256 number, no decimals
			},
		},
	}
}

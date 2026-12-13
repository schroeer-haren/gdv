// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0300 returns the layouts of 0300 (a record type, with its line of business if the record type did not fit one file).
func layouts0300() []LayoutData {
	return []LayoutData{
		// Record type 0300, part 1, version 1.5. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0300.htm
		{
			RecordType: "0300", Part: "1", PartPos: 256, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0300.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                 // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                 // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                              // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                            // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                         // 33-42 text
				{Name: "Änderungsdatum", Pos: 43, Len: 8, Kind: Date},                                            // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "Anteil des Versicherers am Vertrag", Pos: 51, Len: 5, Kind: Numeric, Decimals: 3},        // 51-55 number, 3 decimals
				{Name: "Anteil des Vermittlers am Vertrag", Pos: 56, Len: 6, Kind: Numeric, Decimals: 3},         // 56-61 number, 3 decimals
				{Name: "Mit den Beteiligten selbstabrechnender Vermittler", Pos: 62, Len: 1, Table: "0052/1/18"}, // 62 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 63, Len: 12},                                                          // 63-74 text
				{Name: "Lfd. Satznummer", Pos: 75, Len: 2, Kind: Numeric},                                        // 75-76 number, no decimals
				{Name: "VU-Nr. der beteiligten Gesellschaft", Pos: 77, Len: 5},                                   // 77-81 text
				{Name: "Anteil der beteiligten Gesellschaft", Pos: 82, Len: 5, Kind: Numeric, Decimals: 3},       // 82-86 number, 3 decimals
				{Name: "Abrechnung Vermittler", Pos: 87, Len: 1, Table: "0052/1/18"},                             // 87 text, values in table 0052/1/18
				{Name: "Vermittler-Nummer Assekuradeur", Pos: 88, Len: 20},                                       // 88-107 text
				{Name: "Versicherungsschein-Nummer der beteiligten Gesellschaft", Pos: 108, Len: 17},             // 108-124 text
				{Name: "Leerstellen", Pos: 125, Len: 12},                                                         // 125-136 text
				{Name: "VU-Nr. der beteiligten Gesellschaft", Pos: 137, Len: 5},                                  // 137-141 text
				{Name: "Anteil der beteiligten Gesellschaft", Pos: 142, Len: 5, Kind: Numeric, Decimals: 3},      // 142-146 number, 3 decimals
				{Name: "Abrechnung Vermittler", Pos: 147, Len: 1, Table: "0052/1/18"},                            // 147 text, values in table 0052/1/18
				{Name: "Vermittler-NummerAssekuradeur", Pos: 148, Len: 20},                                       // 148-167 text
				{Name: "Versicherungsschein-Nummer der beteiligten Gesellschaft", Pos: 168, Len: 17},             // 168-184 text
				{Name: "Leerstellen", Pos: 185, Len: 12},                                                         // 185-196 text
				{Name: "VU-Nr. der beteiligten Gesellschaft", Pos: 197, Len: 5},                                  // 197-201 text
				{Name: "Anteil der beteiligten Gesellschaft", Pos: 202, Len: 5, Kind: Numeric, Decimals: 3},      // 202-206 number, 3 decimals
				{Name: "Abrechnung Vermittler", Pos: 207, Len: 1, Table: "0052/1/18"},                            // 207 text, values in table 0052/1/18
				{Name: "Vermittler-NummerAssekuradeur", Pos: 208, Len: 20},                                       // 208-227 text
				{Name: "Versicherungsschein-Nummer der beteiligten Gesellschaft", Pos: 228, Len: 17},             // 228-244 text
				{Name: "Leerstellen", Pos: 245, Len: 11, Filler: true},                                           // 245-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                            // 256 number, no decimals
			},
		},
		// Record type 0300, part 2, version 1.5. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0300.htm
		{
			RecordType: "0300", Part: "2", PartPos: 256, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0300.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Ordnungsbegriff", Pos: 43, Len: 17},                         // 43-59 text
				{Name: "Leerstellen", Pos: 60, Len: 196, Filler: true},              // 60-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},               // 256 number, no decimals
			},
		},
		// Record type 0300, part 1, version 1.4. Described in the releases 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0300.htm
		{
			RecordType: "0300", Part: "1", PartPos: 256, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0300.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                 // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                 // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                              // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                            // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                         // 33-42 text
				{Name: "Änderungsdatum", Pos: 43, Len: 8, Kind: Date},                                            // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "Anteil des Versicherers am Vertrag", Pos: 51, Len: 5, Kind: Numeric, Decimals: 3},        // 51-55 number, 3 decimals
				{Name: "Anteil des Vermittlers am Vertrag", Pos: 56, Len: 6, Kind: Numeric, Decimals: 3},         // 56-61 number, 3 decimals
				{Name: "Mit den Beteiligten selbstabrechnender Vermittler", Pos: 62, Len: 1, Table: "0052/1/18"}, // 62 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 63, Len: 12},                                                          // 63-74 text
				{Name: "Lfd. Satznummer", Pos: 75, Len: 2, Kind: Numeric},                                        // 75-76 number, no decimals
				{Name: "VU-Nr. der beteiligten Gesellschaft", Pos: 77, Len: 5},                                   // 77-81 text
				{Name: "Anteil der beteiligten Gesellschaft", Pos: 82, Len: 5, Kind: Numeric, Decimals: 3},       // 82-86 number, 3 decimals
				{Name: "Abrechnung Vermittler", Pos: 87, Len: 1, Table: "0052/1/18"},                             // 87 text, values in table 0052/1/18
				{Name: "Vermittler-Nummer Assekuradeur", Pos: 88, Len: 20},                                       // 88-107 text
				{Name: "Versicherungsschein-Nummer der beteiligten Gesellschaft", Pos: 108, Len: 17},             // 108-124 text
				{Name: "Leerstellen", Pos: 125, Len: 12},                                                         // 125-136 text
				{Name: "VU-Nr. der beteiligten Gesellschaft", Pos: 137, Len: 5},                                  // 137-141 text
				{Name: "Anteil der beteiligten Gesellschaft", Pos: 142, Len: 5, Kind: Numeric, Decimals: 3},      // 142-146 number, 3 decimals
				{Name: "Abrechnung Vermittler", Pos: 147, Len: 1, Table: "0052/1/18"},                            // 147 text, values in table 0052/1/18
				{Name: "Vermittler-NummerAssekuradeur", Pos: 148, Len: 20},                                       // 148-167 text
				{Name: "Versicherungsschein-Nummer der beteiligten Gesellschaft", Pos: 168, Len: 17},             // 168-184 text
				{Name: "Leerstellen", Pos: 185, Len: 12},                                                         // 185-196 text
				{Name: "VU-Nr. der beteiligten Gesellschaft", Pos: 197, Len: 5},                                  // 197-201 text
				{Name: "Anteil der beteiligten Gesellschaft", Pos: 202, Len: 5, Kind: Numeric, Decimals: 3},      // 202-206 number, 3 decimals
				{Name: "Abrechnung Vermittler", Pos: 207, Len: 1, Table: "0052/1/18"},                            // 207 text, values in table 0052/1/18
				{Name: "Vermittler-NummerAssekuradeur", Pos: 208, Len: 20},                                       // 208-227 text
				{Name: "Versicherungsschein-Nummer der beteiligten Gesellschaft", Pos: 228, Len: 17},             // 228-244 text
				{Name: "Leerstellen", Pos: 245, Len: 11, Filler: true},                                           // 245-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                            // 256 number, no decimals
			},
		},
		// Record type 0300, part 2, version 1.4. Described in the releases 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0300.htm
		{
			RecordType: "0300", Part: "2", PartPos: 256, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0300.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Ordnungsbegriff", Pos: 43, Len: 17},                         // 43-59 text
				{Name: "Leerstellen", Pos: 60, Len: 196, Filler: true},              // 60-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},               // 256 number, no decimals
			},
		},
		// Record type 0300, part 1, version 1.3. Described in the releases 2005, 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0300.htm
		{
			RecordType: "0300", Part: "1", PartPos: 256, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0300.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                 // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                 // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                              // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                            // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                         // 33-42 text
				{Name: "Änderungsdatum", Pos: 43, Len: 8, Kind: Date},                                            // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "Anteil des Versicherers am Vertrag", Pos: 51, Len: 5, Kind: Numeric, Decimals: 3},        // 51-55 number, 3 decimals
				{Name: "Anteil des Vermittlers am Vertrag", Pos: 56, Len: 6, Kind: Numeric, Decimals: 3},         // 56-61 number, 3 decimals
				{Name: "Mit den Beteiligten selbstabrechnender Vermittler", Pos: 62, Len: 1, Table: "0052/1/18"}, // 62 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 63, Len: 12},                                                          // 63-74 text
				{Name: "Lfd. Satznummer", Pos: 75, Len: 2, Kind: Numeric},                                        // 75-76 number, no decimals
				{Name: "VU-Nr. der beteiligten Gesellschaft", Pos: 77, Len: 5},                                   // 77-81 text
				{Name: "Anteil der beteiligten Gesellschaft", Pos: 82, Len: 5, Kind: Numeric, Decimals: 3},       // 82-86 number, 3 decimals
				{Name: "Abrechnung Vermittler", Pos: 87, Len: 1, Table: "0052/1/18"},                             // 87 text, values in table 0052/1/18
				{Name: "Vermittler-Nummer Assekuradeur", Pos: 88, Len: 20},                                       // 88-107 text
				{Name: "Versicherungsschein-Nummer der beteiligten Gesellschaft", Pos: 108, Len: 17},             // 108-124 text
				{Name: "Leerstellen", Pos: 125, Len: 12},                                                         // 125-136 text
				{Name: "VU-Nr. der beteiligten Gesellschaft", Pos: 137, Len: 5},                                  // 137-141 text
				{Name: "Anteil der beteiligten Gesellschaft", Pos: 142, Len: 5, Kind: Numeric, Decimals: 3},      // 142-146 number, 3 decimals
				{Name: "Abrechnung Vermittler", Pos: 147, Len: 1, Table: "0052/1/18"},                            // 147 text, values in table 0052/1/18
				{Name: "Vermittler-NummerAssekuradeur", Pos: 148, Len: 20},                                       // 148-167 text
				{Name: "Versicherungsschein-Nummer der beteiligten Gesellschaft", Pos: 168, Len: 17},             // 168-184 text
				{Name: "Leerstellen", Pos: 185, Len: 12},                                                         // 185-196 text
				{Name: "VU-Nr. der beteiligten Gesellschaft", Pos: 197, Len: 5},                                  // 197-201 text
				{Name: "Anteil der beteiligten Gesellschaft", Pos: 202, Len: 5, Kind: Numeric, Decimals: 3},      // 202-206 number, 3 decimals
				{Name: "Abrechnung Vermittler", Pos: 207, Len: 1, Table: "0052/1/18"},                            // 207 text, values in table 0052/1/18
				{Name: "Vermittler-NummerAssekuradeur", Pos: 208, Len: 20},                                       // 208-227 text
				{Name: "Versicherungsschein-Nummer der beteiligten Gesellschaft", Pos: 228, Len: 17},             // 228-244 text
				{Name: "Leerstellen", Pos: 245, Len: 11, Filler: true},                                           // 245-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                            // 256 number, no decimals
			},
		},
		// Record type 0300, part 2, version 1.3. Described in the releases 2005, 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0300.htm
		{
			RecordType: "0300", Part: "2", PartPos: 256, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0300.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Ordnungsbegriff", Pos: 43, Len: 17},                         // 43-59 text
				{Name: "Leerstellen", Pos: 60, Len: 196, Filler: true},              // 60-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},               // 256 number, no decimals
			},
		},
	}
}

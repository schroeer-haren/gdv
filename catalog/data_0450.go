// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0450 returns the layouts of 0450 (a record type, with its line of business if the record type did not fit one file).
func layouts0450() []LayoutData {
	return []LayoutData{
		// Record type 0450, part 1, version 1.4. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0450.htm
		{
			RecordType: "0450", Part: "1", PartPos: 51, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0450.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                            // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                         // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                            // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                         // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                      // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                       // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                    // 33-42 text
				{Name: "lfd. Nr. der Deklaration", Pos: 43, Len: 8, Kind: Numeric},                                          // 43-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1, Kind: Numeric},                                                        // 51 number, no decimals
				{Name: "Abrechnungszeitraum von", Pos: 52, Len: 8, Kind: Date},                                              // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Abrechnungszeitraum bis", Pos: 60, Len: 8, Kind: Date},                                              // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "GDV-Spartenschlüssel", Pos: 68, Len: 2, Kind: Numeric},                                              // 68-69 number, no decimals
				{Name: "Prämie in Währungseinheiten", Pos: 70, Len: 11, Kind: Numeric, Decimals: 2},                         // 70-80 number, 2 decimals
				{Name: "Vorzeichen", Pos: 81, Len: 1, Table: "0210.580/1/24"},                                               // 81 text, values in table 0210.580/1/24
				{Name: "Rabatt in Prozent", Pos: 82, Len: 4, Kind: Numeric, Decimals: 2},                                    // 82-85 number, 2 decimals
				{Name: "Anteil in Prozent", Pos: 86, Len: 6, Kind: Numeric, Decimals: 3},                                    // 86-91 number, 3 decimals
				{Name: "anteilige Prämie abzgl. Rabatt in Währungseinheiten", Pos: 92, Len: 11, Kind: Numeric, Decimals: 2}, // 92-102 number, 2 decimals
				{Name: "Vorzeichen", Pos: 103, Len: 1, Table: "0210.580/1/24"},                                              // 103 text, values in table 0210.580/1/24
				{Name: "Versicherungsteuer in %", Pos: 104, Len: 4, Kind: Numeric, Decimals: 2},                             // 104-107 number, 2 decimals
				{Name: "Versicherungsteuer in Währungseinheiten", Pos: 108, Len: 11, Kind: Numeric, Decimals: 2},            // 108-118 number, 2 decimals
				{Name: "Vorzeichen", Pos: 119, Len: 1, Table: "0210.580/1/24"},                                              // 119 text, values in table 0210.580/1/24
				{Name: "Provisionsart 1", Pos: 120, Len: 1, Table: "0450/1/22"},                                             // 120 text, values in table 0450/1/22
				{Name: "Prov-Pflicht-Betrag 1 in Währungseinheiten", Pos: 121, Len: 11, Kind: Numeric, Decimals: 2},         // 121-131 number, 2 decimals
				{Name: "Vorzeichen", Pos: 132, Len: 1, Table: "0210.580/1/24"},                                              // 132 text, values in table 0210.580/1/24
				{Name: "Provisionssatz 1", Pos: 133, Len: 5, Kind: Numeric, Decimals: 2},                                    // 133-137 number, 2 decimals
				{Name: "Provisions-Betrag 1 in Währungseinheiten", Pos: 138, Len: 11, Kind: Numeric, Decimals: 2},           // 138-148 number, 2 decimals
				{Name: "Vorzeichen", Pos: 149, Len: 1, Table: "0210.580/1/24"},                                              // 149 text, values in table 0210.580/1/24
				{Name: "Provisionsart 2", Pos: 150, Len: 1, Table: "0450/1/22"},                                             // 150 text, values in table 0450/1/22
				{Name: "Prov-Pflicht-Betrag 2 in Währungseinheiten", Pos: 151, Len: 11, Kind: Numeric, Decimals: 2},         // 151-161 number, 2 decimals
				{Name: "Vorzeichen", Pos: 162, Len: 1, Table: "0210.580/1/24"},                                              // 162 text, values in table 0210.580/1/24
				{Name: "Provisionssatz 2", Pos: 163, Len: 5, Kind: Numeric, Decimals: 2},                                    // 163-167 number, 2 decimals
				{Name: "Provisions-Betrag 2 in Währungseinheiten", Pos: 168, Len: 11, Kind: Numeric, Decimals: 2},           // 168-178 number, 2 decimals
				{Name: "Vorzeichen", Pos: 179, Len: 1, Table: "0210.580/1/24"},                                              // 179 text, values in table 0210.580/1/24
				{Name: "Zeichnungsjahr", Pos: 180, Len: 4, Kind: Numeric},                                                   // 180-183 number, no decimals
				{Name: "Art der Vermittlernummer", Pos: 184, Len: 1, Table: "0210.190/1/10"},                                // 184 text, values in table 0210.190/1/10
				{Name: "Vermittlernummer", Pos: 185, Len: 17},                                                               // 185-201 text
				{Name: "Versicherungsscheinnummer des Vermittlers", Pos: 202, Len: 17},                                      // 202-218 text
				{Name: "Leerstellen", Pos: 219, Len: 38, Filler: true},                                                      // 219-256 filler, blank
			},
		},
		// Record type 0450, part 1, version 1.3. Described in the releases 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0450.htm
		{
			RecordType: "0450", Part: "1", PartPos: 51, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0450.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                            // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                         // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                            // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                         // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                      // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                       // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                    // 33-42 text
				{Name: "lfd. Nr. der Deklaration", Pos: 43, Len: 8, Kind: Numeric},                                          // 43-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1, Kind: Numeric},                                                        // 51 number, no decimals
				{Name: "Abrechnungszeitraum von", Pos: 52, Len: 8, Kind: Date},                                              // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Abrechnungszeitraum bis", Pos: 60, Len: 8, Kind: Date},                                              // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "GDV-Spartenschlüssel", Pos: 68, Len: 2, Kind: Numeric},                                              // 68-69 number, no decimals
				{Name: "Prämie in Währungseinheiten", Pos: 70, Len: 11, Kind: Numeric, Decimals: 2},                         // 70-80 number, 2 decimals
				{Name: "Vorzeichen", Pos: 81, Len: 1, Table: "0210.580/1/24"},                                               // 81 text, values in table 0210.580/1/24
				{Name: "Rabatt in Prozent", Pos: 82, Len: 4, Kind: Numeric, Decimals: 2},                                    // 82-85 number, 2 decimals
				{Name: "Anteil in Prozent", Pos: 86, Len: 6, Kind: Numeric, Decimals: 3},                                    // 86-91 number, 3 decimals
				{Name: "anteilige Prämie abzgl. Rabatt in Währungseinheiten", Pos: 92, Len: 11, Kind: Numeric, Decimals: 2}, // 92-102 number, 2 decimals
				{Name: "Vorzeichen", Pos: 103, Len: 1, Table: "0210.580/1/24"},                                              // 103 text, values in table 0210.580/1/24
				{Name: "Versicherungsteuer in %", Pos: 104, Len: 4, Kind: Numeric, Decimals: 2},                             // 104-107 number, 2 decimals
				{Name: "Versicherungsteuer in Währungseinheiten", Pos: 108, Len: 11, Kind: Numeric, Decimals: 2},            // 108-118 number, 2 decimals
				{Name: "Vorzeichen", Pos: 119, Len: 1, Table: "0210.580/1/24"},                                              // 119 text, values in table 0210.580/1/24
				{Name: "Provisionsart 1", Pos: 120, Len: 1, Table: "0450/1/22"},                                             // 120 text, values in table 0450/1/22
				{Name: "Prov-Pflicht-Betrag 1in Währungseinheiten", Pos: 121, Len: 11, Kind: Numeric, Decimals: 2},          // 121-131 number, 2 decimals
				{Name: "Vorzeichen", Pos: 132, Len: 1, Table: "0210.580/1/24"},                                              // 132 text, values in table 0210.580/1/24
				{Name: "Provisionssatz 1", Pos: 133, Len: 5, Kind: Numeric, Decimals: 2},                                    // 133-137 number, 2 decimals
				{Name: "Provisions-Betrag 1 in Währungseinheiten", Pos: 138, Len: 11, Kind: Numeric, Decimals: 2},           // 138-148 number, 2 decimals
				{Name: "Vorzeichen", Pos: 149, Len: 1, Table: "0210.580/1/24"},                                              // 149 text, values in table 0210.580/1/24
				{Name: "Provisionsart 2", Pos: 150, Len: 1, Table: "0450/1/22"},                                             // 150 text, values in table 0450/1/22
				{Name: "Prov-Pflicht-Betrag 2 in Währungseinheiten", Pos: 151, Len: 11, Kind: Numeric, Decimals: 2},         // 151-161 number, 2 decimals
				{Name: "Vorzeichen", Pos: 162, Len: 1, Table: "0210.580/1/24"},                                              // 162 text, values in table 0210.580/1/24
				{Name: "Provisionssatz 2", Pos: 163, Len: 5, Kind: Numeric, Decimals: 2},                                    // 163-167 number, 2 decimals
				{Name: "Provisions-Betrag 2 in Währungseinheiten", Pos: 168, Len: 11, Kind: Numeric, Decimals: 2},           // 168-178 number, 2 decimals
				{Name: "Vorzeichen", Pos: 179, Len: 1, Table: "0210.580/1/24"},                                              // 179 text, values in table 0210.580/1/24
				{Name: "Zeichnungsjahr", Pos: 180, Len: 4, Kind: Numeric},                                                   // 180-183 number, no decimals
				{Name: "Art der Vermittlernummer", Pos: 184, Len: 1, Table: "0210.190/1/10"},                                // 184 text, values in table 0210.190/1/10
				{Name: "Vermittlernummer", Pos: 185, Len: 17},                                                               // 185-201 text
				{Name: "Versicherungsscheinnummer des Vermittlers", Pos: 202, Len: 17},                                      // 202-218 text
				{Name: "Leerstellen", Pos: 219, Len: 38, Filler: true},                                                      // 219-256 filler, blank
			},
		},
		// Record type 0450, part 1, version 1.2. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0450.htm
		{
			RecordType: "0450", Part: "1", PartPos: 51, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0450.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                            // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                         // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                            // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                         // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                      // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                       // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                    // 33-42 text
				{Name: "lfd. Nr. der Deklaration", Pos: 43, Len: 8, Kind: Numeric},                                          // 43-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1, Kind: Numeric},                                                        // 51 number, no decimals
				{Name: "Abrechnungszeitraum von", Pos: 52, Len: 8, Kind: Date},                                              // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Abrechnungszeitraum bis", Pos: 60, Len: 8, Kind: Date},                                              // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "GDV-Spartenschlüssel", Pos: 68, Len: 2, Kind: Numeric},                                              // 68-69 number, no decimals
				{Name: "Prämie in Währungseinheiten", Pos: 70, Len: 11, Kind: Numeric, Decimals: 2},                         // 70-80 number, 2 decimals
				{Name: "Vorzeichen", Pos: 81, Len: 1, Table: "0210.580/1/24"},                                               // 81 text, values in table 0210.580/1/24
				{Name: "Rabatt in Prozent", Pos: 82, Len: 4, Kind: Numeric, Decimals: 2},                                    // 82-85 number, 2 decimals
				{Name: "Anteil in Prozent", Pos: 86, Len: 6, Kind: Numeric, Decimals: 3},                                    // 86-91 number, 3 decimals
				{Name: "anteilige Prämie abzgl. Rabatt in Währungseinheiten", Pos: 92, Len: 11, Kind: Numeric, Decimals: 2}, // 92-102 number, 2 decimals
				{Name: "Vorzeichen", Pos: 103, Len: 1, Table: "0210.580/1/24"},                                              // 103 text, values in table 0210.580/1/24
				{Name: "Versicherungsteuer in %", Pos: 104, Len: 4, Kind: Numeric, Decimals: 2},                             // 104-107 number, 2 decimals
				{Name: "Versicherungsteuer in Währungseinheiten", Pos: 108, Len: 11, Kind: Numeric, Decimals: 2},            // 108-118 number, 2 decimals
				{Name: "Vorzeichen", Pos: 119, Len: 1, Table: "0210.580/1/24"},                                              // 119 text, values in table 0210.580/1/24
				{Name: "Provisionsart 1", Pos: 120, Len: 1, Table: "0450/1/22"},                                             // 120 text, values in table 0450/1/22
				{Name: "Prov-Pflicht-Betrag 1in Währungseinheiten", Pos: 121, Len: 11, Kind: Numeric, Decimals: 2},          // 121-131 number, 2 decimals
				{Name: "Vorzeichen", Pos: 132, Len: 1, Table: "0210.580/1/24"},                                              // 132 text, values in table 0210.580/1/24
				{Name: "Provisionssatz 1", Pos: 133, Len: 5, Kind: Numeric, Decimals: 2},                                    // 133-137 number, 2 decimals
				// Supplement S8 at position 138 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Provisions-Betrag 1 in Währungseinheiten", Pos: 138, Len: 11, Kind: Numeric, Decimals: 2},   // 138-148 number, 2 decimals
				{Name: "Vorzeichen", Pos: 149, Len: 1, Table: "0210.580/1/24"},                                      // 149 text, values in table 0210.580/1/24
				{Name: "Provisionsart 2", Pos: 150, Len: 1, Table: "0450/1/22"},                                     // 150 text, values in table 0450/1/22
				{Name: "Prov-Pflicht-Betrag 2 in Währungseinheiten", Pos: 151, Len: 11, Kind: Numeric, Decimals: 2}, // 151-161 number, 2 decimals
				{Name: "Vorzeichen", Pos: 162, Len: 1, Table: "0210.580/1/24"},                                      // 162 text, values in table 0210.580/1/24
				{Name: "Provisionssatz 2", Pos: 163, Len: 5, Kind: Numeric, Decimals: 2},                            // 163-167 number, 2 decimals
				// Supplement S8 at position 168 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Provisions-Betrag 2 in Währungseinheiten", Pos: 168, Len: 11, Kind: Numeric, Decimals: 2}, // 168-178 number, 2 decimals
				{Name: "Vorzeichen", Pos: 179, Len: 1, Table: "0210.580/1/24"},                                    // 179 text, values in table 0210.580/1/24
				{Name: "Zeichnungsjahr", Pos: 180, Len: 4, Kind: Numeric},                                         // 180-183 number, no decimals
				{Name: "Art der Vermittlernummer", Pos: 184, Len: 1, Table: "0210.190/1/10"},                      // 184 text, values in table 0210.190/1/10
				{Name: "Vermittlernummer", Pos: 185, Len: 17},                                                     // 185-201 text
				{Name: "Versicherungsscheinnummer des Vermittlers", Pos: 202, Len: 17},                            // 202-218 text
				{Name: "Leerstellen", Pos: 219, Len: 38, Filler: true},                                            // 219-256 filler, blank
			},
		},
	}
}

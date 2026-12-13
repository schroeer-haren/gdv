// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_170 returns the layouts of 0220_170 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_170() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 170, version 1.4. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.170.htm
		{
			RecordType: "0220", LineOfBusiness: "170", Part: "1", PartPos: 50, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.170.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                // 33-42 text
				{Name: "Lfd. Nr. Versicherungsgrundstück", Pos: 43, Len: 3, Kind: Numeric},              // 43-45 number, no decimals
				{Name: "Lfd. Nr. Position des Maschinenverzeichnisses", Pos: 46, Len: 4, Kind: Numeric}, // 46-49 number, no decimals
				{Name: "Satznummer", Pos: 50, Len: 1, Kind: Numeric},                                    // 50 number, no decimals
				{Name: "Länderkennzeichen", Pos: 51, Len: 3, Table: "anlage-63"},                        // 51-53 text, values in table anlage-63
				{Name: "Postleitzahl", Pos: 54, Len: 6},                                                 // 54-59 text
				{Name: "Ort", Pos: 60, Len: 25},                                                         // 60-84 text
				{Name: "Straße", Pos: 85, Len: 30},                                                      // 85-114 text
				{Name: "Betriebsart", Pos: 115, Len: 30},                                                // 115-144 text
				{Name: "Leerstellen", Pos: 145, Len: 112, Filler: true},                                 // 145-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 170, version 1.4. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.170.htm
		{
			RecordType: "0220", LineOfBusiness: "170", Part: "2", PartPos: 50, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.170.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                                // 33-42 text
				{Name: "Lfd. Nr. Versicherungsgrundstück", Pos: 43, Len: 3, Kind: Numeric},                                              // 43-45 number, no decimals
				{Name: "lfd. Nr. Position des Maschinenverzeichnisses", Pos: 46, Len: 4, Kind: Numeric},                                 // 46-49 number, no decimals
				{Name: "Satznummer", Pos: 50, Len: 1, Kind: Numeric},                                                                    // 50 number, no decimals
				{Name: "Einschluss", Pos: 51, Len: 8, Kind: Date},                                                                       // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 59, Len: 8, Kind: Date},                                                                       // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 67, Len: 8, Kind: Date},                                                                   // 67-74 date DDMMYYYY, unknown parts as 00
				{Name: "Objektkennziffer", Pos: 75, Len: 4, Kind: Numeric, Table: "anlage-48"},                                          // 75-78 number, no decimals, values in table anlage-48
				{Name: "Versicherte Sache", Pos: 79, Len: 30},                                                                           // 79-108 text
				{Name: "Hersteller", Pos: 109, Len: 15},                                                                                 // 109-123 text
				{Name: "Typ", Pos: 124, Len: 15},                                                                                        // 124-138 text
				{Name: "Fabrik-Nr.", Pos: 139, Len: 20},                                                                                 // 139-158 text
				{Name: "Baujahr", Pos: 159, Len: 4, Kind: Numeric},                                                                      // 159-162 number, no decimals
				{Name: "Neuwert / Listenpreis im Anschaffungsjahr in Währungseinheiten", Pos: 163, Len: 12, Kind: Numeric, Decimals: 2}, // 163-174 number, 2 decimals
				{Name: "Versicherungssumme in Währungseinheiten", Pos: 175, Len: 12, Kind: Numeric},                                     // 175-186 number, no decimals
				{Name: "Art der Summe", Pos: 187, Len: 2, Table: "anlage-45"},                                                           // 187-188 text, values in table anlage-45
				{Name: "Nachhaftung", Pos: 189, Len: 1, Table: "0052/1/18"},                                                             // 189 text, values in table 0052/1/18
				{Name: "Bewegungsrisiko", Pos: 190, Len: 1, Table: "0220.170/2/24"},                                                     // 190 text, values in table 0220.170/2/24
				{Name: "Selbstbehalt in Währungseinheiten", Pos: 191, Len: 12, Kind: Numeric, Decimals: 2},                              // 191-202 number, 2 decimals
				{Name: "Selbstbehalt in %", Pos: 203, Len: 4, Kind: Numeric, Decimals: 2},                                               // 203-206 number, 2 decimals
				{Name: "Art des Selbstbehalts", Pos: 207, Len: 1, Table: "0220.170/2/27"},                                               // 207 text, values in table 0220.170/2/27
				{Name: "Selbstbehalt in Tagen", Pos: 208, Len: 3, Kind: Numeric},                                                        // 208-210 number, no decimals
				{Name: "Haftzeit", Pos: 211, Len: 3, Kind: Numeric},                                                                     // 211-213 number, no decimals
				{Name: "Ausfallziffer in %", Pos: 214, Len: 4, Kind: Numeric, Decimals: 2},                                              // 214-217 number, 2 decimals
				{Name: "Prämiensatz in Promille", Pos: 218, Len: 6, Kind: Numeric, Decimals: 3},                                         // 218-223 number, 3 decimals
				{Name: "Basisbeitrag in Währungseinheiten", Pos: 224, Len: 12, Kind: Numeric, Decimals: 2},                              // 224-235 number, 2 decimals
				{Name: "Beitrag aktuell in Währungseinheiten", Pos: 236, Len: 12, Kind: Numeric, Decimals: 2},                           // 236-247 number, 2 decimals
				{Name: "Wartungsvertrag", Pos: 248, Len: 1, Table: "0052/1/18"},                                                         // 248 text, values in table 0052/1/18
				{Name: "Sicherungsschein", Pos: 249, Len: 1, Table: "0052/1/18"},                                                        // 249 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 250, Len: 7, Filler: true},                                                                   // 250-256 filler, blank
			},
		},
		// Record type 0220, part 3, line of business 170, version 1.4. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.170.htm
		{
			RecordType: "0220", LineOfBusiness: "170", Part: "3", PartPos: 50, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.170.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                // 33-42 text
				{Name: "Lfd. Nr. Versicherungsgrundstück", Pos: 43, Len: 3, Kind: Numeric},              // 43-45 number, no decimals
				{Name: "lfd. Nr. Position des Maschinenverzeichnisses", Pos: 46, Len: 4, Kind: Numeric}, // 46-49 number, no decimals
				{Name: "Satznummer", Pos: 50, Len: 1, Kind: Numeric},                                    // 50 number, no decimals
				{Name: "Mehrzweckfeld", Pos: 51, Len: 20},                                               // 51-70 text
				{Name: "Fristüberwachungsdatum 1", Pos: 71, Len: 8, Kind: Date},                         // 71-78 date DDMMYYYY, unknown parts as 00
				{Name: "Fristüberwachungsdatum 2", Pos: 79, Len: 8, Kind: Date},                         // 79-86 date DDMMYYYY, unknown parts as 00
				{Name: "Info-Feld 1", Pos: 87, Len: 20},                                                 // 87-106 text
				{Name: "Info-Feld 2", Pos: 107, Len: 20},                                                // 107-126 text
				{Name: "Info-Feld 3", Pos: 127, Len: 20},                                                // 127-146 text
				{Name: "Referenznummer", Pos: 147, Len: 7},                                              // 147-153 text
				{Name: "Leerstellen", Pos: 154, Len: 103, Filler: true},                                 // 154-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 170, version 1.3. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.170.htm
		{
			RecordType: "0220", LineOfBusiness: "170", Part: "1", PartPos: 50, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.170.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                // 33-42 text
				{Name: "Lfd. Nr. Versicherungsgrundstück", Pos: 43, Len: 3, Kind: Numeric},              // 43-45 number, no decimals
				{Name: "Lfd. Nr. Position des Maschinenverzeichnisses", Pos: 46, Len: 4, Kind: Numeric}, // 46-49 number, no decimals
				{Name: "Satznummer", Pos: 50, Len: 1, Kind: Numeric},                                    // 50 number, no decimals
				{Name: "Länderkennzeichen", Pos: 51, Len: 3, Table: "anlage-63"},                        // 51-53 text, values in table anlage-63
				{Name: "Postleitzahl", Pos: 54, Len: 6},                                                 // 54-59 text
				{Name: "Ort", Pos: 60, Len: 25},                                                         // 60-84 text
				{Name: "Straße", Pos: 85, Len: 30},                                                      // 85-114 text
				{Name: "Betriebsart", Pos: 115, Len: 30},                                                // 115-144 text
				{Name: "Leerstellen", Pos: 145, Len: 112, Filler: true},                                 // 145-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 170, version 1.3. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.170.htm
		{
			RecordType: "0220", LineOfBusiness: "170", Part: "2", PartPos: 50, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.170.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                                // 33-42 text
				{Name: "Lfd. Nr. Versicherungsgrundstück", Pos: 43, Len: 3, Kind: Numeric},                                              // 43-45 number, no decimals
				{Name: "lfd. Nr. Position des Maschinenverzeichnisses", Pos: 46, Len: 4, Kind: Numeric},                                 // 46-49 number, no decimals
				{Name: "Satznummer", Pos: 50, Len: 1, Kind: Numeric},                                                                    // 50 number, no decimals
				{Name: "Einschluss", Pos: 51, Len: 8, Kind: Date},                                                                       // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "Auschluss", Pos: 59, Len: 8, Kind: Date},                                                                        // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 67, Len: 8, Kind: Date},                                                                   // 67-74 date DDMMYYYY, unknown parts as 00
				{Name: "Objektkennziffer", Pos: 75, Len: 4, Kind: Numeric, Table: "anlage-48"},                                          // 75-78 number, no decimals, values in table anlage-48
				{Name: "Versicherte Sache", Pos: 79, Len: 30},                                                                           // 79-108 text
				{Name: "Hersteller", Pos: 109, Len: 15},                                                                                 // 109-123 text
				{Name: "Typ", Pos: 124, Len: 15},                                                                                        // 124-138 text
				{Name: "Fabrik-Nr.", Pos: 139, Len: 20},                                                                                 // 139-158 text
				{Name: "Baujahr", Pos: 159, Len: 4, Kind: Numeric},                                                                      // 159-162 number, no decimals
				{Name: "Neuwert / Listenpreis im Anschaffungsjahr in Währungseinheiten", Pos: 163, Len: 12, Kind: Numeric, Decimals: 2}, // 163-174 number, 2 decimals
				{Name: "Versicherungssumme in Währungseinheiten", Pos: 175, Len: 12, Kind: Numeric},                                     // 175-186 number, no decimals
				{Name: "Art der Summe", Pos: 187, Len: 2, Table: "anlage-45"},                                                           // 187-188 text, values in table anlage-45
				{Name: "Nachhaftung", Pos: 189, Len: 1, Table: "0052/1/18"},                                                             // 189 text, values in table 0052/1/18
				{Name: "Bewegungsrisiko", Pos: 190, Len: 1, Table: "0220.170/2/24"},                                                     // 190 text, values in table 0220.170/2/24
				{Name: "Selbstbehalt in Währungseinheiten", Pos: 191, Len: 12, Kind: Numeric, Decimals: 2},                              // 191-202 number, 2 decimals
				{Name: "Selbstbehalt in %", Pos: 203, Len: 4, Kind: Numeric, Decimals: 2},                                               // 203-206 number, 2 decimals
				{Name: "Art des Selbstbehalts", Pos: 207, Len: 1, Table: "0220.170/2/27"},                                               // 207 text, values in table 0220.170/2/27
				{Name: "Selbstbehalt in Tagen", Pos: 208, Len: 3, Kind: Numeric},                                                        // 208-210 number, no decimals
				{Name: "Haftzeit", Pos: 211, Len: 3, Kind: Numeric},                                                                     // 211-213 number, no decimals
				{Name: "Ausfallziffer in %", Pos: 214, Len: 4, Kind: Numeric, Decimals: 2},                                              // 214-217 number, 2 decimals
				{Name: "Prämiensatz in Promille", Pos: 218, Len: 6, Kind: Numeric, Decimals: 3},                                         // 218-223 number, 3 decimals
				{Name: "Basisbeitrag in Währungseinheiten", Pos: 224, Len: 12, Kind: Numeric, Decimals: 2},                              // 224-235 number, 2 decimals
				{Name: "Beitrag aktuell in Währungseinheiten", Pos: 236, Len: 12, Kind: Numeric, Decimals: 2},                           // 236-247 number, 2 decimals
				{Name: "Wartungsvertrag", Pos: 248, Len: 1, Table: "0052/1/18"},                                                         // 248 text, values in table 0052/1/18
				{Name: "Sicherungsschein", Pos: 249, Len: 1, Table: "0052/1/18"},                                                        // 249 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 250, Len: 7, Filler: true},                                                                   // 250-256 filler, blank
			},
		},
		// Record type 0220, part 3, line of business 170, version 1.3. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.170.htm
		{
			RecordType: "0220", LineOfBusiness: "170", Part: "3", PartPos: 50, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.170.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                // 33-42 text
				{Name: "Lfd. Nr. Versicherungsgrundstück", Pos: 43, Len: 3, Kind: Numeric},              // 43-45 number, no decimals
				{Name: "lfd. Nr. Position des Maschinenverzeichnisses", Pos: 46, Len: 4, Kind: Numeric}, // 46-49 number, no decimals
				{Name: "Satznummer", Pos: 50, Len: 1, Kind: Numeric},                                    // 50 number, no decimals
				{Name: "Mehrzweckfeld", Pos: 51, Len: 20},                                               // 51-70 text
				{Name: "Fristüberwachungsdatum 1", Pos: 71, Len: 8, Kind: Date},                         // 71-78 date DDMMYYYY, unknown parts as 00
				{Name: "Fristüberwachungsdatum 2", Pos: 79, Len: 8, Kind: Date},                         // 79-86 date DDMMYYYY, unknown parts as 00
				{Name: "Info-Feld 1", Pos: 87, Len: 20},                                                 // 87-106 text
				{Name: "Info-Feld 2", Pos: 107, Len: 20},                                                // 107-126 text
				{Name: "Info-Feld 3", Pos: 127, Len: 20},                                                // 127-146 text
				{Name: "Referenznummer", Pos: 147, Len: 7},                                              // 147-153 text
				{Name: "Leerstellen", Pos: 154, Len: 103, Filler: true},                                 // 154-256 filler, blank
			},
		},
	}
}

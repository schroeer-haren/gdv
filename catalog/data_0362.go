// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0362 returns the layouts of 0362 (a record type, with its line of business if the record type did not fit one file).
func layouts0362() []LayoutData {
	return []LayoutData{
		// Record type 0362, part 1, version 1.3. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0362.htm
		{
			RecordType: "0362", Part: "1", PartPos: 256, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0362.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                                       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                                                  // 33-42 text
				{Name: "Bausteinschlüssel", Pos: 43, Len: 20},                                                                                             // 43-62 text
				{Name: "Bausteinbezeichnung", Pos: 63, Len: 30},                                                                                           // 63-92 text
				{Name: "Laufende Nummer der Vor-/ Mitversicherung", Pos: 93, Len: 3, Kind: Numeric},                                                       // 93-95 number, no decimals
				{Name: "VU-Nummer des Vor-/ Mitversicherers", Pos: 96, Len: 5},                                                                            // 96-100 text
				{Name: "Ablaufdatum der Vor-/ Mitversicherung", Pos: 101, Len: 8, Kind: Date},                                                             // 101-108 date DDMMYYYY, unknown parts as 00
				{Name: "Abgangsgrund der Vor-/ Mitversicherung", Pos: 109, Len: 2, Table: "anlage-5"},                                                     // 109-110 text, values in table anlage-5
				{Name: "Versicherungsscheinnummer der Vor-/ Mitversicherung", Pos: 111, Len: 17},                                                          // 111-127 text
				{Name: "Anzahl der Schäden im laufenden Jahr", Pos: 128, Len: 4, Kind: Numeric},                                                           // 128-131 number, no decimals
				{Name: "Anzahl der Schäden im Vorjahr", Pos: 132, Len: 4, Kind: Numeric},                                                                  // 132-135 number, no decimals
				{Name: "Rabattgrundjahr der Vorversicherung", Pos: 136, Len: 4, Kind: Numeric},                                                            // 136-139 number, no decimals
				{Name: "Ablehnung (bereits bei einem anderen Vers. erfolgt?)", Pos: 140, Len: 1, Table: "0052/1/18"},                                      // 140 text, values in table 0052/1/18
				{Name: "Amtl. Kennzeichen des Vorfahrzeuges", Pos: 141, Len: 12},                                                                          // 141-152 text
				{Name: "Verkaufsdatum", Pos: 153, Len: 8, Kind: Date},                                                                                     // 153-160 date DDMMYYYY, unknown parts as 00
				{Name: "Abmeldedatum", Pos: 161, Len: 8, Kind: Date},                                                                                      // 161-168 date DDMMYYYY, unknown parts as 00
				{Name: "Zweitwagenregelung", Pos: 169, Len: 1, Table: "0052/1/18"},                                                                        // 169 text, values in table 0052/1/18
				{Name: "SFR-Übertrag", Pos: 170, Len: 1, Table: "0052/1/18"},                                                                              // 170 text, values in table 0052/1/18
				{Name: "Kennzeichen Vor-/ Mitversicherung", Pos: 171, Len: 2, Table: "0362/1/24"},                                                         // 171-172 text, values in table 0362/1/24
				{Name: "Versicherungssumme Invalidität der Vorversicherung / Mit- bzw. Nebenversicherung", Pos: 173, Len: 14, Kind: Numeric, Decimals: 2}, // 173-186 number, 2 decimals
				{Name: "Versicherungssumme Tod der Vorversicherung / Mit- bzw. Nebenversicherung", Pos: 187, Len: 14, Kind: Numeric, Decimals: 2},         // 187-200 number, 2 decimals
				{Name: "Tagegeld derVorversicherung / Mit- bzw. Nebenversicherung", Pos: 201, Len: 10, Kind: Numeric, Decimals: 2},                        // 201-210 number, 2 decimals
				{Name: "Leerstellen", Pos: 211, Len: 1},                                                                                                   // 211 text
				{Name: "Lfd. Nummer der Person", Pos: 212, Len: 17},                                                                                       // 212-228 text
				{Name: "Lfd. Nummer Tarif", Pos: 229, Len: 3},                                                                                             // 229-231 text
				{Name: "Wagnisart", Pos: 232, Len: 1},                                                                                                     // 232 text
				{Name: "Lfd. Nummer zur Wagnisart", Pos: 233, Len: 1},                                                                                     // 233 text
				{Name: "Referenznummer", Pos: 234, Len: 7},                                                                                                // 234-240 text
				{Name: "Lfd. Personennummer im GeVo", Pos: 241, Len: 6, Kind: Numeric},                                                                    // 241-246 number, no decimals
				{Name: "Leerstellen", Pos: 247, Len: 4, Filler: true},                                                                                     // 247-250 filler, blank
				{Name: "Kennung Vor-/ Mitversicherung", Pos: 251, Len: 1, Table: "0362/1/36"},                                                             // 251 text, values in table 0362/1/36
				{Name: "Bezug zur Satzart", Pos: 252, Len: 4, Kind: Numeric},                                                                              // 252-255 number, no decimals
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                                                     // 256 number, no decimals
			},
		},
		// Record type 0362, part 2, version 1.3. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0362.htm
		{
			RecordType: "0362", Part: "2", PartPos: 256, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0362.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                             // 33-42 text
				{Name: "Laufende Nummer der Vor-/ Mitversicherung", Pos: 43, Len: 3, Kind: Numeric},                                  // 43-45 number, no decimals
				{Name: "Anzahl der Schäden der Vorversicherung / Mitversicherung", Pos: 46, Len: 4, Kind: Numeric},                   // 46-49 number, no decimals
				{Name: "Höhe der Entschädigung der Vorversicherung / Mitversicherung", Pos: 50, Len: 14, Kind: Numeric, Decimals: 2}, // 50-63 number, 2 decimals
				{Name: "Leerstellen", Pos: 64, Len: 192, Filler: true},                                                               // 64-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                               // 256 text
			},
		},
		// Record type 0362, part 1, version 1.2. Described in the releases 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0362.htm
		{
			RecordType: "0362", Part: "1", PartPos: 256, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0362.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                                       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                                                  // 33-42 text
				{Name: "Bausteinschlüssel", Pos: 43, Len: 20},                                                                                             // 43-62 text
				{Name: "Bausteinbezeichnung", Pos: 63, Len: 30},                                                                                           // 63-92 text
				{Name: "Laufende Nummer der Vor-/ Mitversicherung", Pos: 93, Len: 3, Kind: Numeric},                                                       // 93-95 number, no decimals
				{Name: "VU-Nummer des Vor-/ Mitversicherers", Pos: 96, Len: 5},                                                                            // 96-100 text
				{Name: "Ablaufdatum der Vor-/ Mitversicherung", Pos: 101, Len: 8, Kind: Date},                                                             // 101-108 date DDMMYYYY, unknown parts as 00
				{Name: "Abgangsgrund der Vor-/ Mitversicherung", Pos: 109, Len: 2, Table: "anlage-5"},                                                     // 109-110 text, values in table anlage-5
				{Name: "Versicherungsscheinnummer der Vor-/ Mitversicherung", Pos: 111, Len: 17},                                                          // 111-127 text
				{Name: "Anzahl der Schäden im laufenden Jahr", Pos: 128, Len: 4, Kind: Numeric},                                                           // 128-131 number, no decimals
				{Name: "Anzahl der Schäden im Vorjahr", Pos: 132, Len: 4, Kind: Numeric},                                                                  // 132-135 number, no decimals
				{Name: "Rabattgrundjahr der Vorversicherung", Pos: 136, Len: 4, Kind: Numeric},                                                            // 136-139 number, no decimals
				{Name: "Ablehnung (bereits bei einem anderen Vers. erfolgt?)", Pos: 140, Len: 1, Table: "0052/1/18"},                                      // 140 text, values in table 0052/1/18
				{Name: "Amtl. Kennzeichen des Vorfahrzeuges", Pos: 141, Len: 12},                                                                          // 141-152 text
				{Name: "Verkaufsdatum", Pos: 153, Len: 8, Kind: Date},                                                                                     // 153-160 date DDMMYYYY, unknown parts as 00
				{Name: "Abmeldedatum", Pos: 161, Len: 8, Kind: Date},                                                                                      // 161-168 date DDMMYYYY, unknown parts as 00
				{Name: "Zweitwagenregelung", Pos: 169, Len: 1, Table: "0052/1/18"},                                                                        // 169 text, values in table 0052/1/18
				{Name: "SFR-Übertrag", Pos: 170, Len: 1, Table: "0052/1/18"},                                                                              // 170 text, values in table 0052/1/18
				{Name: "Kennzeichen Vor-/ Mitversicherung", Pos: 171, Len: 2, Table: "0362/1/24"},                                                         // 171-172 text, values in table 0362/1/24
				{Name: "Versicherungssumme Invalidität der Vorversicherung / Mit- bzw. Nebenversicherung", Pos: 173, Len: 14, Kind: Numeric, Decimals: 2}, // 173-186 number, 2 decimals
				{Name: "Versicherungssumme Tod der Vorversicherung / Mit- bzw. Nebenversicherung", Pos: 187, Len: 14, Kind: Numeric, Decimals: 2},         // 187-200 number, 2 decimals
				{Name: "Tagegeld derVorversicherung / Mit- bzw. Nebenversicherung", Pos: 201, Len: 10, Kind: Numeric, Decimals: 2},                        // 201-210 number, 2 decimals
				{Name: "Leerstellen", Pos: 211, Len: 1},                                                                                                   // 211 text
				{Name: "Lfd. Nummer der Person", Pos: 212, Len: 17},                                                                                       // 212-228 text
				{Name: "Lfd. Nummer Tarif", Pos: 229, Len: 3},                                                                                             // 229-231 text
				{Name: "Wagnisart", Pos: 232, Len: 1},                                                                                                     // 232 text
				{Name: "Lfd. Nummer zur Wagnisart", Pos: 233, Len: 1},                                                                                     // 233 text
				{Name: "Referenznummer", Pos: 234, Len: 7},                                                                                                // 234-240 text
				{Name: "Lfd. Personennummer im GeVo", Pos: 241, Len: 6, Kind: Numeric},                                                                    // 241-246 number, no decimals
				{Name: "Leerstellen", Pos: 247, Len: 4, Filler: true},                                                                                     // 247-250 filler, blank
				{Name: "Kennung Vor-/ Mitversicherung", Pos: 251, Len: 1, Table: "0362/1/36"},                                                             // 251 text, values in table 0362/1/36
				{Name: "Bezug zur Satzart", Pos: 252, Len: 4, Kind: Numeric},                                                                              // 252-255 number, no decimals
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                                                     // 256 number, no decimals
			},
		},
		// Record type 0362, part 2, version 1.2. Described in the releases 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0362.htm
		{
			RecordType: "0362", Part: "2", PartPos: 256, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0362.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                             // 33-42 text
				{Name: "Laufende Nummer der Vor-/ Mitversicherung", Pos: 43, Len: 3, Kind: Numeric},                                  // 43-45 number, no decimals
				{Name: "Anzahl der Schäden der Vorversicherung / Mitversicherung", Pos: 46, Len: 4, Kind: Numeric},                   // 46-49 number, no decimals
				{Name: "Höhe der Entschädigung der Vorversicherung / Mitversicherung", Pos: 50, Len: 14, Kind: Numeric, Decimals: 2}, // 50-63 number, 2 decimals
				{Name: "Leerstellen", Pos: 64, Len: 192, Filler: true},                                                               // 64-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                               // 256 text
			},
		},
		// Record type 0362, part 1, version 1.1. Described in the releases 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0362.htm
		{
			RecordType: "0362", Part: "1", PartPos: 256, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0362.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                             // 33-42 text
				{Name: "Bausteinschlüssel", Pos: 43, Len: 20},                                                        // 43-62 text
				{Name: "Bausteinbezeichnung", Pos: 63, Len: 30},                                                      // 63-92 text
				{Name: "Laufende Nummer der Vor-/ Mitversicherung", Pos: 93, Len: 3, Kind: Numeric},                  // 93-95 number, no decimals
				{Name: "VU-Nummer des Vor-/ Mitversicherers", Pos: 96, Len: 5},                                       // 96-100 text
				{Name: "Ablaufdatum der Vor-/ Mitversicherung", Pos: 101, Len: 8, Kind: Date},                        // 101-108 date DDMMYYYY, unknown parts as 00
				{Name: "Abgangsgrund der Vor-/ Mitversicherung", Pos: 109, Len: 2, Table: "anlage-5"},                // 109-110 text, values in table anlage-5
				{Name: "Versicherungsscheinnummer der Vor-/ Mitversicherung", Pos: 111, Len: 17},                     // 111-127 text
				{Name: "Anzahl der Schäden im laufenden Jahr", Pos: 128, Len: 4, Kind: Numeric},                      // 128-131 number, no decimals
				{Name: "Anzahl der Schäden im Vorjahr", Pos: 132, Len: 4, Kind: Numeric},                             // 132-135 number, no decimals
				{Name: "Rabattgrundjahr der Vorversicherung", Pos: 136, Len: 4, Kind: Numeric},                       // 136-139 number, no decimals
				{Name: "Ablehnung (bereits bei einem anderen Vers. erfolgt?)", Pos: 140, Len: 1, Table: "0052/1/18"}, // 140 text, values in table 0052/1/18
				{Name: "Amtl. Kennzeichen des Vorfahrzeuges", Pos: 141, Len: 12},                                     // 141-152 text
				{Name: "Verkaufsdatum", Pos: 153, Len: 8, Kind: Date},                                                // 153-160 date DDMMYYYY, unknown parts as 00
				{Name: "Abmeldedatum", Pos: 161, Len: 8, Kind: Date},                                                 // 161-168 date DDMMYYYY, unknown parts as 00
				{Name: "Zweitwagenregelung", Pos: 169, Len: 1, Table: "0052/1/18"},                                   // 169 text, values in table 0052/1/18
				{Name: "SFR-Übertrag", Pos: 170, Len: 1, Table: "0052/1/18"},                                         // 170 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 171, Len: 41},                                                             // 171-211 text
				{Name: "Lfd. Nummer der Person", Pos: 212, Len: 17},                                                  // 212-228 text
				{Name: "Lfd. Nummer Tarif", Pos: 229, Len: 3},                                                        // 229-231 text
				{Name: "Wagnisart", Pos: 232, Len: 1},                                                                // 232 text
				{Name: "Lfd. Nummer zur Wagnisart", Pos: 233, Len: 1},                                                // 233 text
				{Name: "Referenznummer", Pos: 234, Len: 7},                                                           // 234-240 text
				{Name: "Lfd. Personennummer im GeVo", Pos: 241, Len: 6, Kind: Numeric},                               // 241-246 number, no decimals
				{Name: "Leerstellen", Pos: 247, Len: 4, Filler: true},                                                // 247-250 filler, blank
				{Name: "Kennung Vor-/ Mitversicherung", Pos: 251, Len: 1, Table: "0362/1/32"},                        // 251 text, values in table 0362/1/32
				{Name: "Bezug zur Satzart", Pos: 252, Len: 4, Kind: Numeric},                                         // 252-255 number, no decimals
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                // 256 number, no decimals
			},
		},
		// Record type 0362, part 1, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0362.htm
		{
			RecordType: "0362", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0362.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                             // 33-42 text
				{Name: "Bausteinschlüssel", Pos: 43, Len: 20},                                                        // 43-62 text
				{Name: "Bausteinbezeichnung", Pos: 63, Len: 30},                                                      // 63-92 text
				{Name: "Laufende Nummer der Vorversicherung", Pos: 93, Len: 3, Kind: Numeric},                        // 93-95 number, no decimals
				{Name: "VU-Nummer des Vorversicherers", Pos: 96, Len: 5},                                             // 96-100 text
				{Name: "Ablaufdatum der Vorversicherung", Pos: 101, Len: 8, Kind: Date},                              // 101-108 date DDMMYYYY, unknown parts as 00
				{Name: "Abgangsgrund der Vorversicherung", Pos: 109, Len: 2, Table: "anlage-5"},                      // 109-110 text, values in table anlage-5
				{Name: "Versicherungsscheinnummer der Vorversicherung", Pos: 111, Len: 17},                           // 111-127 text
				{Name: "Anzahl der Schäden im laufenden Jahr", Pos: 128, Len: 4, Kind: Numeric},                      // 128-131 number, no decimals
				{Name: "Anzahl der Schäden im Vorjahr", Pos: 132, Len: 4, Kind: Numeric},                             // 132-135 number, no decimals
				{Name: "Rabattgrundjahr der Vorversicherung", Pos: 136, Len: 4, Kind: Numeric},                       // 136-139 number, no decimals
				{Name: "Ablehnung (bereits bei einem anderen Vers. erfolgt?)", Pos: 140, Len: 1, Table: "0052/1/18"}, // 140 text, values in table 0052/1/18
				{Name: "Amtl. Kennzeichen des Vorfahrzeuges", Pos: 141, Len: 12},                                     // 141-152 text
				{Name: "Verkaufsdatum", Pos: 153, Len: 8, Kind: Date},                                                // 153-160 date DDMMYYYY, unknown parts as 00
				{Name: "Abmeldedatum", Pos: 161, Len: 8, Kind: Date},                                                 // 161-168 date DDMMYYYY, unknown parts as 00
				{Name: "Zweitwagenregelung", Pos: 169, Len: 1, Table: "0052/1/18"},                                   // 169 text, values in table 0052/1/18
				{Name: "SFR-Übertrag", Pos: 170, Len: 1, Table: "0052/1/18"},                                         // 170 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 171, Len: 41},                                                             // 171-211 text
				{Name: "Lfd. Nummer der Person", Pos: 212, Len: 17},                                                  // 212-228 text
				{Name: "Lfd. Nummer Tarif", Pos: 229, Len: 3},                                                        // 229-231 text
				{Name: "Wagnisart", Pos: 232, Len: 1},                                                                // 232 text
				{Name: "Lfd. Nummer zur Wagnisart", Pos: 233, Len: 1},                                                // 233 text
				{Name: "Referenznummer", Pos: 234, Len: 7},                                                           // 234-240 text
				{Name: "Lfd. Personennummer im GeVo", Pos: 241, Len: 6, Kind: Numeric},                               // 241-246 number, no decimals
				{Name: "Leerstellen", Pos: 247, Len: 5, Filler: true},                                                // 247-251 filler, blank
				{Name: "Bezug zur Satzart", Pos: 252, Len: 4, Kind: Numeric},                                         // 252-255 number, no decimals
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                // 256 number, no decimals
			},
		},
	}
}

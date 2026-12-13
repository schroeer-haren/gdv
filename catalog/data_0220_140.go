// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_140 returns the layouts of 0220_140 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_140() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 140, version 1.6. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.140.htm
		{
			RecordType: "0220", LineOfBusiness: "140", Part: "1", PartPos: 51, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.140.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                  // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                               // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                  // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                               // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                            // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                             // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                          // 33-42 text
				{Name: "Wagnis", Pos: 43, Len: 4},                                                                 // 43-46 text
				{Name: "Objekt-Nr.", Pos: 47, Len: 4},                                                             // 47-50 text
				{Name: "Satznummer", Pos: 51, Len: 1},                                                             // 51 text
				{Name: "Beginn", Pos: 52, Len: 8, Kind: Date},                                                     // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 60, Len: 8, Kind: Date},                                                 // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 68, Len: 8, Kind: Date},                                             // 68-75 date DDMMYYYY, unknown parts as 00
				{Name: "Länderkennzeichen zur Risikoanschrift", Pos: 76, Len: 3, Table: "anlage-63"},              // 76-78 text, values in table anlage-63
				{Name: "Postleitzahl zur Risikoanschrift", Pos: 79, Len: 6},                                       // 79-84 text
				{Name: "Risikoort", Pos: 85, Len: 25},                                                             // 85-109 text
				{Name: "Risikostraße", Pos: 110, Len: 30},                                                         // 110-139 text
				{Name: "Sturmzone", Pos: 140, Len: 1, Kind: Numeric},                                              // 140 number, no decimals
				{Name: "Bauartklasse", Pos: 141, Len: 1, Table: "anlage-12"},                                      // 141 text, values in table anlage-12
				{Name: "Baujahr", Pos: 142, Len: 4, Kind: Numeric},                                                // 142-145 number, no decimals
				{Name: "umbauter Raum", Pos: 146, Len: 5, Kind: Numeric},                                          // 146-150 number, no decimals
				{Name: "Stockwerke", Pos: 151, Len: 2, Kind: Numeric},                                             // 151-152 number, no decimals
				{Name: "Anzahl Wohneinheiten", Pos: 153, Len: 3, Kind: Numeric},                                   // 153-155 number, no decimals
				{Name: "Fremdnutzung", Pos: 156, Len: 1, Table: "0052/1/18"},                                      // 156 text, values in table 0052/1/18
				{Name: "Fremder Grund und Boden", Pos: 157, Len: 1, Table: "0052/1/18"},                           // 157 text, values in table 0052/1/18
				{Name: "Datum der Bezugsfertigkeit", Pos: 158, Len: 8, Kind: Date},                                // 158-165 date DDMMYYYY, unknown parts as 00
				{Name: "Rohbau-Einmalbetrag in Währungseinheiten", Pos: 166, Len: 12, Kind: Numeric, Decimals: 2}, // 166-177 number, 2 decimals
				{Name: "Sicherungsgläubiger", Pos: 178, Len: 1, Table: "0052/1/18"},                               // 178 text, values in table 0052/1/18
				{Name: "Vorsteuerabzugsberechtigt", Pos: 179, Len: 1, Table: "0052/1/18"},                         // 179 text, values in table 0052/1/18
				{Name: "Selbstbeteiligung in WE (mind.)", Pos: 180, Len: 12, Kind: Numeric, Decimals: 2},          // 180-191 number, 2 decimals
				{Name: "Selbstbeteiligung in WE (max.)", Pos: 192, Len: 12, Kind: Numeric, Decimals: 2},           // 192-203 number, 2 decimals
				{Name: "Leerstellen", Pos: 204, Len: 53, Filler: true},                                            // 204-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 140, version 1.6. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.140.htm
		{
			RecordType: "0220", LineOfBusiness: "140", Part: "2", PartPos: 51, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.140.htm",
			Discriminators: []Discriminator{
				{Pos: 256, Values: []string{"2"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                             // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                        // 33-42 text
				{Name: "Wagnis", Pos: 43, Len: 4},                                                               // 43-46 text
				{Name: "Objekt.-Nr.", Pos: 47, Len: 4},                                                          // 47-50 text
				{Name: "Satznummer", Pos: 51, Len: 1},                                                           // 51 text
				{Name: "Risikokennziffer", Pos: 52, Len: 5, Table: "anlage-11"},                                 // 52-56 text, values in table anlage-11
				{Name: "Objektbeschreibung", Pos: 57, Len: 30},                                                  // 57-86 text
				{Name: "Gefahrenschlüssel", Pos: 87, Len: 4},                                                    // 87-90 text
				{Name: "Art der Summe", Pos: 91, Len: 3, Kind: Numeric, Table: "anlage-28"},                     // 91-93 number, no decimals, values in table anlage-28
				{Name: "Basisjahr", Pos: 94, Len: 4, Kind: Numeric},                                             // 94-97 number, no decimals
				{Name: "Basisversicherungssumme in Währungseinheiten", Pos: 98, Len: 12, Kind: Numeric},         // 98-109 number, no decimals
				{Name: "Baupreisindex / Wertzuschlag", Pos: 110, Len: 6, Kind: Numeric, Decimals: 1},            // 110-115 number, 1 decimals
				{Name: "Versicherungssumme aktuell in Währungseinheiten", Pos: 116, Len: 12, Kind: Numeric},     // 116-127 number, no decimals
				{Name: "Beitragssatz", Pos: 128, Len: 6, Kind: Numeric, Decimals: 3},                            // 128-133 number, 3 decimals
				{Name: "Basisbeitrag in Währungseinheiten", Pos: 134, Len: 12, Kind: Numeric, Decimals: 2},      // 134-145 number, 2 decimals
				{Name: "Prämienrichtzahl", Pos: 146, Len: 4, Kind: Numeric},                                     // 146-149 number, no decimals
				{Name: "Prämienfaktor", Pos: 150, Len: 4, Kind: Numeric, Decimals: 2},                           // 150-153 number, 2 decimals
				{Name: "Beitrag aktuell in Währungseinheiten", Pos: 154, Len: 12, Kind: Numeric, Decimals: 2},   // 154-165 number, 2 decimals
				{Name: "Datum der letzten Summenanpassung", Pos: 166, Len: 8, Kind: Date},                       // 166-173 date DDMMYYYY, unknown parts as 00
				{Name: "Selbstbeteiligung %", Pos: 174, Len: 4, Kind: Numeric, Decimals: 2},                     // 174-177 number, 2 decimals
				{Name: "Selbstbeteiligung in Währungseinheiten", Pos: 178, Len: 12, Kind: Numeric, Decimals: 2}, // 178-189 number, 2 decimals
				{Name: "Besonderheiten", Pos: 190, Len: 24, Table: "anlage-23"},                                 // 190-213 text, values in table anlage-23
				{Name: "Unterversicherungsverzicht", Pos: 214, Len: 1, Table: "0052/1/18"},                      // 214 text, values in table 0052/1/18
				{Name: "Neuwertfaktor", Pos: 215, Len: 6, Kind: Numeric, Decimals: 3},                           // 215-220 number, 3 decimals
				{Name: "Elementarschäden", Pos: 221, Len: 1, Table: "0052/1/18"},                                // 221 text, values in table 0052/1/18
				{Name: "Gebäudetyp", Pos: 222, Len: 2, Table: "anlage-73"},                                      // 222-223 text, values in table anlage-73
				{Name: "Art der Schätzung", Pos: 224, Len: 1, Table: "anlage-74"},                               // 224 text, values in table anlage-74
				{Name: "Wertermittlungs-/Schätzjahr", Pos: 225, Len: 4},                                         // 225-228 text
				{Name: "Wert 1914 pro qm Wohnfläche in Mark", Pos: 229, Len: 6, Kind: Numeric, Decimals: 2},     // 229-234 number, 2 decimals
				{Name: "Referenznummer", Pos: 235, Len: 7},                                                      // 235-241 text
				{Name: "Denkmalschutz", Pos: 242, Len: 1, Table: "0052/1/18"},                                   // 242 text, values in table 0052/1/18
				{Name: "Böswillige Beschädigung / Vandalismus", Pos: 243, Len: 1, Table: "0052/1/18"},           // 243 text, values in table 0052/1/18
				{Name: "Graffiti", Pos: 244, Len: 1, Table: "0052/1/18"},                                        // 244 text, values in table 0052/1/18
				{Name: "Unbenannte Gefahren", Pos: 245, Len: 1, Table: "0052/1/18"},                             // 245 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 246, Len: 10, Filler: true},                                          // 246-255 filler, blank
				// Supplement S3 at position 256 (release 2018, 2023): the page describes it as a repetition or constant ("2"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummer38", Pos: 256, Len: 1}, // 256 text
			},
		},
		// Record type 0220, part 1, line of business 140, version 1.5. Described in the releases 2007, 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.140.htm
		{
			RecordType: "0220", LineOfBusiness: "140", Part: "1", PartPos: 51, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.140.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                  // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                               // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                  // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                               // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                            // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                             // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                          // 33-42 text
				{Name: "Wagnis", Pos: 43, Len: 4},                                                                 // 43-46 text
				{Name: "Objekt-Nr.", Pos: 47, Len: 4},                                                             // 47-50 text
				{Name: "Satznummer", Pos: 51, Len: 1},                                                             // 51 text
				{Name: "Beginn", Pos: 52, Len: 8, Kind: Date},                                                     // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 60, Len: 8, Kind: Date},                                                 // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 68, Len: 8, Kind: Date},                                             // 68-75 date DDMMYYYY, unknown parts as 00
				{Name: "Länderkennzeichen zur Risikoanschrift", Pos: 76, Len: 3, Table: "anlage-63"},              // 76-78 text, values in table anlage-63
				{Name: "Postleitzahl zur Risikoanschrift", Pos: 79, Len: 6},                                       // 79-84 text
				{Name: "Risikoort", Pos: 85, Len: 25},                                                             // 85-109 text
				{Name: "Risikostraße", Pos: 110, Len: 30},                                                         // 110-139 text
				{Name: "Sturmzone", Pos: 140, Len: 1, Kind: Numeric},                                              // 140 number, no decimals
				{Name: "Bauartklasse", Pos: 141, Len: 1, Kind: Numeric},                                           // 141 number, no decimals
				{Name: "Baujahr", Pos: 142, Len: 4, Kind: Numeric},                                                // 142-145 number, no decimals
				{Name: "umbauter Raum", Pos: 146, Len: 5, Kind: Numeric},                                          // 146-150 number, no decimals
				{Name: "Stockwerke", Pos: 151, Len: 2, Kind: Numeric},                                             // 151-152 number, no decimals
				{Name: "Anzahl Wohneinheiten", Pos: 153, Len: 3, Kind: Numeric},                                   // 153-155 number, no decimals
				{Name: "Fremdnutzung", Pos: 156, Len: 1, Table: "0052/1/18"},                                      // 156 text, values in table 0052/1/18
				{Name: "Fremder Grund und Boden", Pos: 157, Len: 1, Table: "0052/1/18"},                           // 157 text, values in table 0052/1/18
				{Name: "Datum der Bezugsfertigkeit", Pos: 158, Len: 8, Kind: Date},                                // 158-165 date DDMMYYYY, unknown parts as 00
				{Name: "Rohbau-Einmalbetrag in Währungseinheiten", Pos: 166, Len: 12, Kind: Numeric, Decimals: 2}, // 166-177 number, 2 decimals
				{Name: "Sicherungsgläubiger", Pos: 178, Len: 1, Table: "0052/1/18"},                               // 178 text, values in table 0052/1/18
				{Name: "Vorsteuerabzugsberechtigt", Pos: 179, Len: 1, Table: "0052/1/18"},                         // 179 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 180, Len: 77, Filler: true},                                            // 180-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 140, version 1.5. Described in the releases 2007, 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.140.htm
		{
			RecordType: "0220", LineOfBusiness: "140", Part: "2", PartPos: 51, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.140.htm",
			Discriminators: []Discriminator{
				{Pos: 256, Values: []string{"2"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                             // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                        // 33-42 text
				{Name: "Wagnis", Pos: 43, Len: 4},                                                               // 43-46 text
				{Name: "Objekt.-Nr.", Pos: 47, Len: 4},                                                          // 47-50 text
				{Name: "Satznummer", Pos: 51, Len: 1},                                                           // 51 text
				{Name: "Risikokennziffer", Pos: 52, Len: 5, Table: "anlage-11"},                                 // 52-56 text, values in table anlage-11
				{Name: "Objektbeschreibung", Pos: 57, Len: 30},                                                  // 57-86 text
				{Name: "Gefahrenschlüssel", Pos: 87, Len: 4},                                                    // 87-90 text
				{Name: "Art der Summe", Pos: 91, Len: 3, Kind: Numeric, Table: "anlage-28"},                     // 91-93 number, no decimals, values in table anlage-28
				{Name: "Basisjahr", Pos: 94, Len: 4, Kind: Numeric},                                             // 94-97 number, no decimals
				{Name: "Basisversicherungssumme in Währungseinheiten", Pos: 98, Len: 12, Kind: Numeric},         // 98-109 number, no decimals
				{Name: "Baupreisindex / Wertzuschlag", Pos: 110, Len: 6, Kind: Numeric, Decimals: 1},            // 110-115 number, 1 decimals
				{Name: "Versicherungssumme aktuell in Währungseinheiten", Pos: 116, Len: 12, Kind: Numeric},     // 116-127 number, no decimals
				{Name: "Beitragssatz", Pos: 128, Len: 6, Kind: Numeric, Decimals: 3},                            // 128-133 number, 3 decimals
				{Name: "Basisbeitrag in Währungseinheiten", Pos: 134, Len: 12, Kind: Numeric, Decimals: 2},      // 134-145 number, 2 decimals
				{Name: "Prämienrichtzahl", Pos: 146, Len: 4, Kind: Numeric},                                     // 146-149 number, no decimals
				{Name: "Prämienfaktor", Pos: 150, Len: 4, Kind: Numeric, Decimals: 2},                           // 150-153 number, 2 decimals
				{Name: "Beitrag aktuell in Währungseinheiten", Pos: 154, Len: 12, Kind: Numeric, Decimals: 2},   // 154-165 number, 2 decimals
				{Name: "Datum der letzten Summenanpassung", Pos: 166, Len: 8, Kind: Date},                       // 166-173 date DDMMYYYY, unknown parts as 00
				{Name: "Selbstbeteiligung %", Pos: 174, Len: 4, Kind: Numeric, Decimals: 2},                     // 174-177 number, 2 decimals
				{Name: "Selbstbeteiligung in Währungseinheiten", Pos: 178, Len: 12, Kind: Numeric, Decimals: 2}, // 178-189 number, 2 decimals
				{Name: "Besonderheiten", Pos: 190, Len: 24, Table: "anlage-23"},                                 // 190-213 text, values in table anlage-23
				{Name: "Unterversicherungsverzicht", Pos: 214, Len: 1, Table: "0052/1/18"},                      // 214 text, values in table 0052/1/18
				{Name: "Neuwertfaktor", Pos: 215, Len: 6, Kind: Numeric, Decimals: 3},                           // 215-220 number, 3 decimals
				{Name: "Elementarschäden", Pos: 221, Len: 1, Table: "0052/1/18"},                                // 221 text, values in table 0052/1/18
				{Name: "Gebäudetyp", Pos: 222, Len: 2, Table: "anlage-73"},                                      // 222-223 text, values in table anlage-73
				{Name: "Art der Schätzung", Pos: 224, Len: 1, Table: "anlage-74"},                               // 224 text, values in table anlage-74
				{Name: "Wertermittlungs-/Schätzjahr", Pos: 225, Len: 4},                                         // 225-228 text
				{Name: "Wert 1914 pro qm Wohnfläche in Mark", Pos: 229, Len: 6, Kind: Numeric, Decimals: 2},     // 229-234 number, 2 decimals
				{Name: "Referenznummer", Pos: 235, Len: 7},                                                      // 235-241 text
				{Name: "Denkmalschutz", Pos: 242, Len: 1, Table: "0052/1/18"},                                   // 242 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 243, Len: 13, Filler: true},                                          // 243-255 filler, blank
				// Supplement S3 at position 256 (release 2013, 2015): the page describes it as a repetition or constant ("2"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummer38", Pos: 256, Len: 1}, // 256 text
			},
		},
		// Record type 0220, part 1, line of business 140, version 1.4. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.140.htm
		{
			RecordType: "0220", LineOfBusiness: "140", Part: "1", PartPos: 51, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.140.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                             // 33-42 text
				{Name: "Wagnis", Pos: 43, Len: 4},                                                    // 43-46 text
				{Name: "Objekt-Nr.", Pos: 47, Len: 4},                                                // 47-50 text
				{Name: "Satznummer", Pos: 51, Len: 1},                                                // 51 text
				{Name: "Beginn", Pos: 52, Len: 8, Kind: Date},                                        // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 60, Len: 8, Kind: Date},                                    // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 68, Len: 8, Kind: Date},                                // 68-75 date DDMMYYYY, unknown parts as 00
				{Name: "Länderkennzeichen zur Risikoanschrift", Pos: 76, Len: 3, Table: "anlage-63"}, // 76-78 text, values in table anlage-63
				{Name: "Postleitzahl zur Risikoanschrift", Pos: 79, Len: 6},                          // 79-84 text
				{Name: "Risikoort", Pos: 85, Len: 25},                                                // 85-109 text
				{Name: "Risikostraße", Pos: 110, Len: 30},                                            // 110-139 text
				// Supplement S11 at position 140 (release 2005): the page links Appendix 22, which this release does not publish; the field has no value table. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Sturmzone", Pos: 140, Len: 1, Kind: Numeric},                                              // 140 number, no decimals
				{Name: "Bauartklasse", Pos: 141, Len: 1, Kind: Numeric},                                           // 141 number, no decimals
				{Name: "Baujahr", Pos: 142, Len: 4, Kind: Numeric},                                                // 142-145 number, no decimals
				{Name: "umbauter Raum", Pos: 146, Len: 5, Kind: Numeric},                                          // 146-150 number, no decimals
				{Name: "Stockwerke", Pos: 151, Len: 2, Kind: Numeric},                                             // 151-152 number, no decimals
				{Name: "Anzahl Wohneinheiten", Pos: 153, Len: 3, Kind: Numeric},                                   // 153-155 number, no decimals
				{Name: "Fremdnutzung", Pos: 156, Len: 1, Table: "0052/1/18"},                                      // 156 text, values in table 0052/1/18
				{Name: "Fremder Grund und Boden", Pos: 157, Len: 1, Table: "0052/1/18"},                           // 157 text, values in table 0052/1/18
				{Name: "Datum der Bezugsfertigkeit", Pos: 158, Len: 8, Kind: Date},                                // 158-165 date DDMMYYYY, unknown parts as 00
				{Name: "Rohbau-Einmalbetrag in Währungseinheiten", Pos: 166, Len: 12, Kind: Numeric, Decimals: 2}, // 166-177 number, 2 decimals
				{Name: "Sicherungsgläubiger", Pos: 178, Len: 1, Table: "0052/1/18"},                               // 178 text, values in table 0052/1/18
				{Name: "Vorsteuerabzugsberechtigt", Pos: 179, Len: 1, Table: "0052/1/18"},                         // 179 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 180, Len: 77, Filler: true},                                            // 180-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 140, version 1.4. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.140.htm
		{
			RecordType: "0220", LineOfBusiness: "140", Part: "2", PartPos: 51, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.140.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                      // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                         // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                      // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                   // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                 // 33-42 text
				{Name: "Wagnis", Pos: 43, Len: 4},                                                                        // 43-46 text
				{Name: "Objekt.-Nr.", Pos: 47, Len: 4},                                                                   // 47-50 text
				{Name: "Satznummer", Pos: 51, Len: 1},                                                                    // 51 text
				{Name: "Risikokennziffer", Pos: 52, Len: 5},                                                              // 52-56 text
				{Name: "Objektbeschreibung", Pos: 57, Len: 30},                                                           // 57-86 text
				{Name: "Gefahrenschlüssel", Pos: 87, Len: 4},                                                             // 87-90 text
				{Name: "Art der Summe", Pos: 91, Len: 3, Kind: Numeric, Table: "anlage-28"},                              // 91-93 number, no decimals, values in table anlage-28
				{Name: "Basisjahr", Pos: 94, Len: 4, Kind: Numeric},                                                      // 94-97 number, no decimals
				{Name: "Basisversicherungssumme in Währungseinheiten", Pos: 98, Len: 12, Kind: Numeric, Decimals: 2},     // 98-109 number, 2 decimals
				{Name: "Baupreisindex / Wertzuschlag", Pos: 110, Len: 6, Kind: Numeric, Decimals: 1},                     // 110-115 number, 1 decimals
				{Name: "Versicherungssumme aktuell in Währungseinheiten", Pos: 116, Len: 12, Kind: Numeric, Decimals: 2}, // 116-127 number, 2 decimals
				{Name: "Beitragssatz", Pos: 128, Len: 6, Kind: Numeric, Decimals: 3},                                     // 128-133 number, 3 decimals
				{Name: "Basisbeitrag in Währungseinheiten", Pos: 134, Len: 12, Kind: Numeric, Decimals: 2},               // 134-145 number, 2 decimals
				{Name: "Prämienrichtzahl", Pos: 146, Len: 4, Kind: Numeric},                                              // 146-149 number, no decimals
				{Name: "Prämienfaktor", Pos: 150, Len: 4, Kind: Numeric, Decimals: 2},                                    // 150-153 number, 2 decimals
				{Name: "Beitrag aktuell in Währungseinheiten", Pos: 154, Len: 12, Kind: Numeric, Decimals: 2},            // 154-165 number, 2 decimals
				{Name: "Datum der letzten Summenanpassung", Pos: 166, Len: 8, Kind: Date},                                // 166-173 date DDMMYYYY, unknown parts as 00
				{Name: "Selbstbeteiligung %", Pos: 174, Len: 4, Kind: Numeric, Decimals: 2},                              // 174-177 number, 2 decimals
				{Name: "Selbstbeteiligung in Währungseinheiten", Pos: 178, Len: 12, Kind: Numeric, Decimals: 2},          // 178-189 number, 2 decimals
				{Name: "Besonderheiten", Pos: 190, Len: 24, Table: "anlage-23"},                                          // 190-213 text, values in table anlage-23
				{Name: "Unterversicherungsverzicht", Pos: 214, Len: 1, Table: "0052/1/18"},                               // 214 text, values in table 0052/1/18
				{Name: "Neuwertfaktor", Pos: 215, Len: 6, Kind: Numeric, Decimals: 3},                                    // 215-220 number, 3 decimals
				{Name: "Elementarschäden", Pos: 221, Len: 1, Table: "0052/1/18"},                                         // 221 text, values in table 0052/1/18
				{Name: "Gebäudetyp", Pos: 222, Len: 2, Table: "anlage-73"},                                               // 222-223 text, values in table anlage-73
				{Name: "Art der Schätzung", Pos: 224, Len: 1, Table: "anlage-74"},                                        // 224 text, values in table anlage-74
				{Name: "Wertermittlungs-/Schätzjahr", Pos: 225, Len: 4},                                                  // 225-228 text
				{Name: "Wert 1914 pro qm Wohnfläche in Mark", Pos: 229, Len: 6, Kind: Numeric, Decimals: 2},              // 229-234 number, 2 decimals
				{Name: "Referenznummer", Pos: 235, Len: 7},                                                               // 235-241 text
				{Name: "Leerstellen", Pos: 242, Len: 15, Filler: true},                                                   // 242-256 filler, blank
			},
		},
	}
}

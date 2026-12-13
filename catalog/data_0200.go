// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0200 returns the layouts of 0200 (a record type, with its line of business if the record type did not fit one file).
func layouts0200() []LayoutData {
	return []LayoutData{
		// Record type 0200, part 1, version 2.5. Described in the releases 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0200.htm
		{
			RecordType: "0200", Part: "1", PartPos: 256, Version: "2.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0200.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                             // 33-42 text
				{Name: "Inkassoart", Pos: 43, Len: 1, Table: "0200/1/8"},                                             // 43 text, values in table 0200/1/8
				{Name: "Vertragsbeginn", Pos: 44, Len: 8, Kind: Date},                                                // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragsablauf", Pos: 52, Len: 8, Kind: Date},                                                // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Hauptfälligkeit", Pos: 60, Len: 8, Kind: Date},                                               // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Zahlungsweise", Pos: 68, Len: 1, Table: "anlage-14"},                                         // 68 text, values in table anlage-14
				{Name: "Vertragsstatus", Pos: 69, Len: 1, Table: "anlage-24"},                                        // 69 text, values in table anlage-24
				{Name: "Abgangsgrund", Pos: 70, Len: 2, Table: "anlage-5"},                                           // 70-71 text, values in table anlage-5
				{Name: "Abgangsdatum", Pos: 72, Len: 8, Kind: Date},                                                  // 72-79 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsgrund", Pos: 80, Len: 10},                                                           // 80-89 text
				{Name: "Änderungsdatum", Pos: 90, Len: 8, Kind: Date},                                                // 90-97 date DDMMYYYY, unknown parts as 00
				{Name: "A, F, B", Pos: 98, Len: 1, Table: "0200/1/18"},                                               // 98 text, values in table 0200/1/18
				{Name: "Anteil in %", Pos: 99, Len: 5, Kind: Numeric, Decimals: 3},                                   // 99-103 number, 3 decimals
				{Name: "Auftrags-Nr. des Vermittlers", Pos: 104, Len: 9},                                             // 104-112 text
				{Name: "Währungsschlüssel", Pos: 113, Len: 3, Table: "anlage-3"},                                     // 113-115 text, values in table anlage-3
				{Name: "Gesamtbeitrag (Netto) in Währungseinheiten", Pos: 116, Len: 12, Kind: Numeric, Decimals: 2},  // 116-127 number, 2 decimals
				{Name: "Mehrzweckfeld", Pos: 128, Len: 30},                                                           // 128-157 text
				{Name: "Kennzeichen Vers.-Steuer frei", Pos: 158, Len: 1, Table: "0052/1/18"},                        // 158 text, values in table 0052/1/18
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 159, Len: 17},                                 // 159-175 text
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 176, Len: 17},                                  // 176-192 text
				{Name: "Aufsichtsfreier Vertrag", Pos: 193, Len: 1, Table: "0052/1/18"},                              // 193 text, values in table 0052/1/18
				{Name: "Aufteilung Versicherungsteuer gemäß EG-Richtlinien", Pos: 194, Len: 1, Table: "0052/1/18"},   // 194 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 195, Len: 2, Kind: Numeric},                                // 195-196 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 197, Len: 4, Kind: Numeric, Decimals: 2},                          // 197-200 number, 2 decimals
				{Name: "Antragsdatum", Pos: 201, Len: 8, Kind: Date},                                                 // 201-208 date DDMMYYYY, unknown parts as 00
				{Name: "Referenz-Versicherungsscheinnummer", Pos: 209, Len: 17},                                      // 209-225 text
				{Name: "Spezifikation der Referenz-Versicherungsscheinnummer", Pos: 226, Len: 1, Table: "0200/1/33"}, // 226 text, values in table 0200/1/33
				{Name: "Ordnungsbegriff", Pos: 227, Len: 17},                                                         // 227-243 text
				{Name: "Währung der Dokumente für VN", Pos: 244, Len: 3, Table: "anlage-3"},                          // 244-246 text, values in table anlage-3
				{Name: "Erweiterungssatz vorhanden", Pos: 247, Len: 1, Table: "0052/1/18"},                           // 247 text, values in table 0052/1/18
				{Name: "Einzahlung / Ausschüttung", Pos: 248, Len: 1, Table: "0200/1/37"},                            // 248 text, values in table 0200/1/37
				{Name: "Leerstellen", Pos: 249, Len: 7, Filler: true},                                                // 249-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                // 256 number, no decimals
			},
		},
		// Record type 0200, part 2, version 2.5. Described in the releases 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0200.htm
		{
			RecordType: "0200", Part: "2", PartPos: 256, Version: "2.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0200.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                 // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                            // 33-42 text
				{Name: "Kündigungsklausel", Pos: 43, Len: 1, Table: "0052/1/18"},                                    // 43 text, values in table 0052/1/18
				{Name: "Versicherungsscheinnummer VM", Pos: 44, Len: 17},                                            // 44-60 text
				{Name: "Produktform", Pos: 61, Len: 5},                                                              // 61-65 text
				{Name: "Produktform gültig ab", Pos: 66, Len: 6, Kind: Numeric},                                     // 66-71 number, no decimals
				{Name: "Gesamtbeitrag (Brutto) in Währungseinheiten", Pos: 72, Len: 12, Kind: Numeric, Decimals: 2}, // 72-83 number, 2 decimals
				{Name: "Druckaufbereitete Versicherungsscheinnummer", Pos: 84, Len: 30},                             // 84-113 text
				{Name: "Produktname", Pos: 114, Len: 20},                                                            // 114-133 text
				{Name: "Ratenzahlungszuschlag in %", Pos: 134, Len: 5, Kind: Numeric, Decimals: 2},                  // 134-138 number, 2 decimals
				{Name: "Antragseingangsdatum", Pos: 139, Len: 8, Kind: Date},                                        // 139-146 date DDMMYYYY, unknown parts as 00
				{Name: "Policierungsdatum", Pos: 147, Len: 8, Kind: Date},                                           // 147-154 date DDMMYYYY, unknown parts as 00
				{Name: "Registrierungsnummer Vermittler", Pos: 155, Len: 15},                                        // 155-169 text
				{Name: "Internes Ordnungsmerkmal des VM", Pos: 170, Len: 50},                                        // 170-219 text
				{Name: "Vertragsverbindungsnummer", Pos: 220, Len: 35},                                              // 220-254 text
				{Name: "Leerstellen", Pos: 255, Len: 1, Filler: true},                                               // 255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                              // 256 text
			},
		},
		// Record type 0200, part 1, version 2.4. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0200.htm
		{
			RecordType: "0200", Part: "1", PartPos: 256, Version: "2.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0200.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                             // 33-42 text
				{Name: "Inkassoart", Pos: 43, Len: 1, Table: "0200/1/8"},                                             // 43 text, values in table 0200/1/8
				{Name: "Vertragsbeginn", Pos: 44, Len: 8, Kind: Date},                                                // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragsablauf", Pos: 52, Len: 8, Kind: Date},                                                // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Hauptfälligkeit", Pos: 60, Len: 8, Kind: Date},                                               // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Zahlungsweise", Pos: 68, Len: 1, Table: "anlage-14"},                                         // 68 text, values in table anlage-14
				{Name: "Vertragsstatus", Pos: 69, Len: 1, Table: "anlage-24"},                                        // 69 text, values in table anlage-24
				{Name: "Abgangsgrund", Pos: 70, Len: 2, Table: "anlage-5"},                                           // 70-71 text, values in table anlage-5
				{Name: "Abgangsdatum", Pos: 72, Len: 8, Kind: Date},                                                  // 72-79 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsgrund", Pos: 80, Len: 10},                                                           // 80-89 text
				{Name: "Änderungsdatum", Pos: 90, Len: 8, Kind: Date},                                                // 90-97 date DDMMYYYY, unknown parts as 00
				{Name: "A, F, B", Pos: 98, Len: 1, Table: "0200/1/18"},                                               // 98 text, values in table 0200/1/18
				{Name: "Anteil in %", Pos: 99, Len: 5, Kind: Numeric, Decimals: 3},                                   // 99-103 number, 3 decimals
				{Name: "Auftrags-Nr. des Vermittlers", Pos: 104, Len: 9},                                             // 104-112 text
				{Name: "Währungsschlüssel", Pos: 113, Len: 3, Table: "anlage-3"},                                     // 113-115 text, values in table anlage-3
				{Name: "Gesamtbeitrag (Netto) in Währungseinheiten", Pos: 116, Len: 12, Kind: Numeric, Decimals: 2},  // 116-127 number, 2 decimals
				{Name: "Mehrzweckfeld", Pos: 128, Len: 30},                                                           // 128-157 text
				{Name: "Kennzeichen Vers.-Steuer frei", Pos: 158, Len: 1, Table: "0052/1/18"},                        // 158 text, values in table 0052/1/18
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 159, Len: 17},                                 // 159-175 text
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 176, Len: 17},                                  // 176-192 text
				{Name: "Aufsichtsfreier Vertrag", Pos: 193, Len: 1, Table: "0052/1/18"},                              // 193 text, values in table 0052/1/18
				{Name: "Aufteilung Versicherungsteuer gemäß EG-Richtlinien", Pos: 194, Len: 1, Table: "0052/1/18"},   // 194 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 195, Len: 2, Kind: Numeric},                                // 195-196 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 197, Len: 4, Kind: Numeric, Decimals: 2},                          // 197-200 number, 2 decimals
				{Name: "Antragsdatum", Pos: 201, Len: 8, Kind: Date},                                                 // 201-208 date DDMMYYYY, unknown parts as 00
				{Name: "Referenz-Versicherungsscheinnummer", Pos: 209, Len: 17},                                      // 209-225 text
				{Name: "Spezifikation der Referenz-Versicherungsscheinnummer", Pos: 226, Len: 1, Table: "0200/1/33"}, // 226 text, values in table 0200/1/33
				{Name: "Ordnungsbegriff", Pos: 227, Len: 17},                                                         // 227-243 text
				{Name: "Währung der Dokumente für VN", Pos: 244, Len: 3, Table: "anlage-3"},                          // 244-246 text, values in table anlage-3
				{Name: "Erweiterungssatz vorhanden", Pos: 247, Len: 1, Table: "0052/1/18"},                           // 247 text, values in table 0052/1/18
				{Name: "Einzahlung / Ausschüttung", Pos: 248, Len: 1, Table: "0200/1/37"},                            // 248 text, values in table 0200/1/37
				{Name: "Leerstellen", Pos: 249, Len: 7, Filler: true},                                                // 249-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                // 256 number, no decimals
			},
		},
		// Record type 0200, part 2, version 2.4. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0200.htm
		{
			RecordType: "0200", Part: "2", PartPos: 256, Version: "2.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0200.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                 // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                            // 33-42 text
				{Name: "Kündigungsklausel", Pos: 43, Len: 1, Table: "0052/1/18"},                                    // 43 text, values in table 0052/1/18
				{Name: "Versicherungsscheinnummer VM", Pos: 44, Len: 17},                                            // 44-60 text
				{Name: "Produktform", Pos: 61, Len: 5},                                                              // 61-65 text
				{Name: "Produktform gültig ab", Pos: 66, Len: 6, Kind: Numeric},                                     // 66-71 number, no decimals
				{Name: "Gesamtbeitrag (Brutto) in Währungseinheiten", Pos: 72, Len: 12, Kind: Numeric, Decimals: 2}, // 72-83 number, 2 decimals
				{Name: "Druckaufbereitete Versicherungsscheinnummer", Pos: 84, Len: 30},                             // 84-113 text
				{Name: "Produktname", Pos: 114, Len: 20},                                                            // 114-133 text
				{Name: "Ratenzahlungszuschlag in %", Pos: 134, Len: 5, Kind: Numeric, Decimals: 2},                  // 134-138 number, 2 decimals
				{Name: "Antragseingangsdatum", Pos: 139, Len: 8, Kind: Date},                                        // 139-146 date DDMMYYYY, unknown parts as 00
				{Name: "Policierungsdatum", Pos: 147, Len: 8, Kind: Date},                                           // 147-154 date DDMMYYYY, unknown parts as 00
				{Name: "Registrierungsnummer Vermittler", Pos: 155, Len: 15},                                        // 155-169 text
				{Name: "Internes Ordnungsmerkmal des VM", Pos: 170, Len: 50},                                        // 170-219 text
				{Name: "Vertragsverbindungsnummer", Pos: 220, Len: 17},                                              // 220-236 text
				{Name: "Leerstellen", Pos: 237, Len: 19, Filler: true},                                              // 237-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                              // 256 text
			},
		},
		// Record type 0200, part 1, version 2.3. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0200.htm
		{
			RecordType: "0200", Part: "1", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0200.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                             // 33-42 text
				{Name: "Inkassoart", Pos: 43, Len: 1, Table: "0200/1/8"},                                             // 43 text, values in table 0200/1/8
				{Name: "Vertragsbeginn", Pos: 44, Len: 8, Kind: Date},                                                // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragsablauf", Pos: 52, Len: 8, Kind: Date},                                                // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Hauptfälligkeit", Pos: 60, Len: 8, Kind: Date},                                               // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Zahlungsweise", Pos: 68, Len: 1, Table: "anlage-14"},                                         // 68 text, values in table anlage-14
				{Name: "Vertragsstatus", Pos: 69, Len: 1, Table: "anlage-24"},                                        // 69 text, values in table anlage-24
				{Name: "Abgangsgrund", Pos: 70, Len: 2, Table: "anlage-5"},                                           // 70-71 text, values in table anlage-5
				{Name: "Abgangsdatum", Pos: 72, Len: 8, Kind: Date},                                                  // 72-79 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsgrund", Pos: 80, Len: 10},                                                           // 80-89 text
				{Name: "Änderungsdatum", Pos: 90, Len: 8, Kind: Date},                                                // 90-97 date DDMMYYYY, unknown parts as 00
				{Name: "A, F, B", Pos: 98, Len: 1, Table: "0200/1/18"},                                               // 98 text, values in table 0200/1/18
				{Name: "Anteil in %", Pos: 99, Len: 5, Kind: Numeric, Decimals: 3},                                   // 99-103 number, 3 decimals
				{Name: "Auftrags-Nr. des Vermittlers", Pos: 104, Len: 9},                                             // 104-112 text
				{Name: "Währungsschlüssel", Pos: 113, Len: 3, Table: "anlage-3"},                                     // 113-115 text, values in table anlage-3
				{Name: "Gesamtbeitrag (Netto) in Währungseinheiten", Pos: 116, Len: 12, Kind: Numeric, Decimals: 2},  // 116-127 number, 2 decimals
				{Name: "Mehrzweckfeld", Pos: 128, Len: 30},                                                           // 128-157 text
				{Name: "Kennzeichen Vers.-Steuer frei", Pos: 158, Len: 1, Table: "0052/1/18"},                        // 158 text, values in table 0052/1/18
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 159, Len: 17},                                 // 159-175 text
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 176, Len: 17},                                  // 176-192 text
				{Name: "Aufsichtsfreier Vertrag", Pos: 193, Len: 1, Table: "0052/1/18"},                              // 193 text, values in table 0052/1/18
				{Name: "Aufteilung Versicherungsteuer gemäß EG-Richtlinien", Pos: 194, Len: 1, Table: "0052/1/18"},   // 194 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 195, Len: 2, Kind: Numeric},                                // 195-196 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 197, Len: 4, Kind: Numeric, Decimals: 2},                          // 197-200 number, 2 decimals
				{Name: "Antragsdatum", Pos: 201, Len: 8, Kind: Date},                                                 // 201-208 date DDMMYYYY, unknown parts as 00
				{Name: "Referenz-Versicherungsscheinnummer", Pos: 209, Len: 17},                                      // 209-225 text
				{Name: "Spezifikation der Referenz-Versicherungsscheinnummer", Pos: 226, Len: 1, Table: "0200/1/33"}, // 226 text, values in table 0200/1/33
				{Name: "Ordnungsbegriff", Pos: 227, Len: 17},                                                         // 227-243 text
				{Name: "Währung der Dokumente für VN", Pos: 244, Len: 3, Table: "anlage-3"},                          // 244-246 text, values in table anlage-3
				{Name: "Erweiterungssatz vorhanden", Pos: 247, Len: 1, Table: "0052/1/18"},                           // 247 text, values in table 0052/1/18
				{Name: "Einzahlung / Ausschüttung", Pos: 248, Len: 1, Table: "0200/1/37"},                            // 248 text, values in table 0200/1/37
				{Name: "Leerstellen", Pos: 249, Len: 7, Filler: true},                                                // 249-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                // 256 number, no decimals
			},
		},
		// Record type 0200, part 2, version 2.3. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0200.htm
		{
			RecordType: "0200", Part: "2", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0200.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                 // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                            // 33-42 text
				{Name: "Kündigungsklausel", Pos: 43, Len: 1, Table: "0052/1/18"},                                    // 43 text, values in table 0052/1/18
				{Name: "Versicherungsscheinnummer VM", Pos: 44, Len: 17},                                            // 44-60 text
				{Name: "Produktform", Pos: 61, Len: 5},                                                              // 61-65 text
				{Name: "Produktform gültig ab", Pos: 66, Len: 6, Kind: Numeric},                                     // 66-71 number, no decimals
				{Name: "Gesamtbeitrag (Brutto) in Währungseinheiten", Pos: 72, Len: 12, Kind: Numeric, Decimals: 2}, // 72-83 number, 2 decimals
				{Name: "Druckaufbereitete Versicherungsscheinnummer", Pos: 84, Len: 30},                             // 84-113 text
				{Name: "Produktname", Pos: 114, Len: 20},                                                            // 114-133 text
				{Name: "Ratenzahlungszuschlag in %", Pos: 134, Len: 5, Kind: Numeric, Decimals: 2},                  // 134-138 number, 2 decimals
				{Name: "Antragseingangsdatum", Pos: 139, Len: 8, Kind: Date},                                        // 139-146 date DDMMYYYY, unknown parts as 00
				{Name: "Policierungsdatum", Pos: 147, Len: 8, Kind: Date},                                           // 147-154 date DDMMYYYY, unknown parts as 00
				{Name: "Registrierungsnummer Vermittler", Pos: 155, Len: 15},                                        // 155-169 text
				{Name: "Internes Ordnungsmerkmal des VM", Pos: 170, Len: 50},                                        // 170-219 text
				{Name: "Leerstellen", Pos: 220, Len: 36, Filler: true},                                              // 220-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                              // 256 text
			},
		},
		// Record type 0200, part 1, version 2.2. Described in the releases 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0200.htm
		{
			RecordType: "0200", Part: "1", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0200.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                             // 33-42 text
				{Name: "Inkassoart", Pos: 43, Len: 1, Table: "0200/1/8"},                                             // 43 text, values in table 0200/1/8
				{Name: "Vertragsbeginn", Pos: 44, Len: 8, Kind: Date},                                                // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragsablauf", Pos: 52, Len: 8, Kind: Date},                                                // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Hauptfälligkeit", Pos: 60, Len: 8, Kind: Date},                                               // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Zahlungsweise", Pos: 68, Len: 1, Table: "anlage-14"},                                         // 68 text, values in table anlage-14
				{Name: "Vertragsstatus", Pos: 69, Len: 1, Table: "anlage-24"},                                        // 69 text, values in table anlage-24
				{Name: "Abgangsgrund", Pos: 70, Len: 2, Table: "anlage-5"},                                           // 70-71 text, values in table anlage-5
				{Name: "Abgangsdatum", Pos: 72, Len: 8, Kind: Date},                                                  // 72-79 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsgrund", Pos: 80, Len: 10},                                                           // 80-89 text
				{Name: "Änderungsdatum", Pos: 90, Len: 8, Kind: Date},                                                // 90-97 date DDMMYYYY, unknown parts as 00
				{Name: "A, F, B", Pos: 98, Len: 1, Table: "0200/1/18"},                                               // 98 text, values in table 0200/1/18
				{Name: "Anteil in %", Pos: 99, Len: 5, Kind: Numeric, Decimals: 3},                                   // 99-103 number, 3 decimals
				{Name: "Auftrags-Nr. des Vermittlers", Pos: 104, Len: 9},                                             // 104-112 text
				{Name: "Währungsschlüssel", Pos: 113, Len: 3, Table: "anlage-3"},                                     // 113-115 text, values in table anlage-3
				{Name: "Gesamtbeitrag (Netto) in Währungseinheiten", Pos: 116, Len: 12, Kind: Numeric, Decimals: 2},  // 116-127 number, 2 decimals
				{Name: "Mehrzweckfeld", Pos: 128, Len: 30},                                                           // 128-157 text
				{Name: "Kennzeichen Vers.-Steuer frei", Pos: 158, Len: 1, Table: "0052/1/18"},                        // 158 text, values in table 0052/1/18
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 159, Len: 17},                                 // 159-175 text
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 176, Len: 17},                                  // 176-192 text
				{Name: "Aufsichtsfreier Vertrag", Pos: 193, Len: 1, Table: "0052/1/18"},                              // 193 text, values in table 0052/1/18
				{Name: "Aufteilung Versicherungsteuer gemäß EG-Richtlinien", Pos: 194, Len: 1, Table: "0052/1/18"},   // 194 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 195, Len: 2, Kind: Numeric},                                // 195-196 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 197, Len: 4, Kind: Numeric, Decimals: 2},                          // 197-200 number, 2 decimals
				{Name: "Antragsdatum", Pos: 201, Len: 8, Kind: Date},                                                 // 201-208 date DDMMYYYY, unknown parts as 00
				{Name: "Referenz-Versicherungsscheinnummer", Pos: 209, Len: 17},                                      // 209-225 text
				{Name: "Spezifikation der Referenz-Versicherungsscheinnummer", Pos: 226, Len: 1, Table: "0200/1/33"}, // 226 text, values in table 0200/1/33
				{Name: "Ordnungsbegriff", Pos: 227, Len: 17},                                                         // 227-243 text
				{Name: "Währung der Dokumente für VN", Pos: 244, Len: 3, Table: "anlage-3"},                          // 244-246 text, values in table anlage-3
				{Name: "Erweiterungssatz vorhanden", Pos: 247, Len: 1, Table: "0052/1/18"},                           // 247 text, values in table 0052/1/18
				{Name: "Einzahlung / Ausschüttung", Pos: 248, Len: 1, Table: "0200/1/37"},                            // 248 text, values in table 0200/1/37
				{Name: "Leerstellen", Pos: 249, Len: 7, Filler: true},                                                // 249-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                // 256 number, no decimals
			},
		},
		// Record type 0200, part 2, version 2.2. Described in the releases 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0200.htm
		{
			RecordType: "0200", Part: "2", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0200.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                 // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                            // 33-42 text
				{Name: "Kündigungsklausel", Pos: 43, Len: 1, Table: "0052/1/18"},                                    // 43 text, values in table 0052/1/18
				{Name: "Versicherungsscheinnummer VM", Pos: 44, Len: 17},                                            // 44-60 text
				{Name: "Produktform", Pos: 61, Len: 5},                                                              // 61-65 text
				{Name: "Produktform gültig ab", Pos: 66, Len: 6, Kind: Numeric},                                     // 66-71 number, no decimals
				{Name: "Gesamtbeitrag (Brutto) in Währungseinheiten", Pos: 72, Len: 12, Kind: Numeric, Decimals: 2}, // 72-83 number, 2 decimals
				{Name: "Druckaufbereitete Versicherungsscheinnummer", Pos: 84, Len: 30},                             // 84-113 text
				{Name: "Produktname", Pos: 114, Len: 20},                                                            // 114-133 text
				{Name: "Ratenzahlungszuschlag in %", Pos: 134, Len: 5, Kind: Numeric, Decimals: 2},                  // 134-138 number, 2 decimals
				{Name: "Antragseingangsdatum", Pos: 139, Len: 8, Kind: Date},                                        // 139-146 date DDMMYYYY, unknown parts as 00
				{Name: "Policierungsdatum", Pos: 147, Len: 8, Kind: Date},                                           // 147-154 date DDMMYYYY, unknown parts as 00
				{Name: "Registrierungsnummer Vermittler", Pos: 155, Len: 15},                                        // 155-169 text
				{Name: "Leerstellen", Pos: 170, Len: 86, Filler: true},                                              // 170-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                              // 256 text
			},
		},
		// Record type 0200, part 1, version 2.1. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0200.htm
		{
			RecordType: "0200", Part: "1", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0200.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                             // 33-42 text
				{Name: "Inkassoart", Pos: 43, Len: 1, Table: "0200/1/8"},                                             // 43 text, values in table 0200/1/8
				{Name: "Vertragsbeginn", Pos: 44, Len: 8, Kind: Date},                                                // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragsablauf", Pos: 52, Len: 8, Kind: Date},                                                // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Hauptfälligkeit", Pos: 60, Len: 8, Kind: Date},                                               // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Zahlungsweise", Pos: 68, Len: 1, Table: "anlage-14"},                                         // 68 text, values in table anlage-14
				{Name: "Vertragsstatus", Pos: 69, Len: 1, Table: "anlage-24"},                                        // 69 text, values in table anlage-24
				{Name: "Abgangsgrund", Pos: 70, Len: 2, Table: "anlage-5"},                                           // 70-71 text, values in table anlage-5
				{Name: "Abgangsdatum", Pos: 72, Len: 8, Kind: Date},                                                  // 72-79 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsgrund", Pos: 80, Len: 10},                                                           // 80-89 text
				{Name: "Änderungsdatum", Pos: 90, Len: 8, Kind: Date},                                                // 90-97 date DDMMYYYY, unknown parts as 00
				{Name: "A, F, B", Pos: 98, Len: 1, Table: "0200/1/18"},                                               // 98 text, values in table 0200/1/18
				{Name: "Anteil in %", Pos: 99, Len: 5, Kind: Numeric, Decimals: 3},                                   // 99-103 number, 3 decimals
				{Name: "Auftrags-Nr. des Vermittlers", Pos: 104, Len: 9},                                             // 104-112 text
				{Name: "Währungsschlüssel", Pos: 113, Len: 3, Table: "anlage-3"},                                     // 113-115 text, values in table anlage-3
				{Name: "Gesamtbeitrag (Netto) in Währungseinheiten", Pos: 116, Len: 12, Kind: Numeric, Decimals: 2},  // 116-127 number, 2 decimals
				{Name: "Mehrzweckfeld", Pos: 128, Len: 30},                                                           // 128-157 text
				{Name: "Kennzeichen Vers.-Steuer frei", Pos: 158, Len: 1, Table: "0052/1/18"},                        // 158 text, values in table 0052/1/18
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 159, Len: 17},                                 // 159-175 text
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 176, Len: 17},                                  // 176-192 text
				{Name: "Aufsichtsfreier Vertrag", Pos: 193, Len: 1, Table: "0052/1/18"},                              // 193 text, values in table 0052/1/18
				{Name: "Aufteilung Versicherungsteuer gemäß EG-Richtlinien", Pos: 194, Len: 1, Table: "0052/1/18"},   // 194 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 195, Len: 2, Kind: Numeric},                                // 195-196 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 197, Len: 4, Kind: Numeric, Decimals: 2},                          // 197-200 number, 2 decimals
				{Name: "Antragsdatum", Pos: 201, Len: 8, Kind: Date},                                                 // 201-208 date DDMMYYYY, unknown parts as 00
				{Name: "Referenz-Versicherungsscheinnummer", Pos: 209, Len: 17},                                      // 209-225 text
				{Name: "Spezifikation der Referenz-Versicherungsscheinnummer", Pos: 226, Len: 1, Table: "0200/1/33"}, // 226 text, values in table 0200/1/33
				{Name: "Ordnungsbegriff", Pos: 227, Len: 17},                                                         // 227-243 text
				{Name: "Währung der Dokumente für VN", Pos: 244, Len: 3, Table: "anlage-3"},                          // 244-246 text, values in table anlage-3
				{Name: "Erweiterungssatz vorhanden", Pos: 247, Len: 1, Table: "0052/1/18"},                           // 247 text, values in table 0052/1/18
				{Name: "Einzahlung / Ausschüttung", Pos: 248, Len: 1, Table: "0200/1/37"},                            // 248 text, values in table 0200/1/37
				{Name: "Leerstellen", Pos: 249, Len: 7, Filler: true},                                                // 249-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                // 256 number, no decimals
			},
		},
		// Record type 0200, part 2, version 2.1. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0200.htm
		{
			RecordType: "0200", Part: "2", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0200.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                 // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                            // 33-42 text
				{Name: "Kündigungsklausel", Pos: 43, Len: 1, Table: "0052/1/18"},                                    // 43 text, values in table 0052/1/18
				{Name: "Versicherungsscheinnummer VM", Pos: 44, Len: 17},                                            // 44-60 text
				{Name: "Produktform", Pos: 61, Len: 5},                                                              // 61-65 text
				{Name: "Produktform gültig ab", Pos: 66, Len: 6, Kind: Numeric},                                     // 66-71 number, no decimals
				{Name: "Gesamtbeitrag (Brutto) in Währungseinheiten", Pos: 72, Len: 12, Kind: Numeric, Decimals: 2}, // 72-83 number, 2 decimals
				{Name: "Druckaufbereitete Versicherungsscheinnummer", Pos: 84, Len: 30},                             // 84-113 text
				{Name: "Produktname", Pos: 114, Len: 20},                                                            // 114-133 text
				{Name: "Leerstellen", Pos: 134, Len: 122, Filler: true},                                             // 134-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                               // 256 number, no decimals
			},
		},
	}
}

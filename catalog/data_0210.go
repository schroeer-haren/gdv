// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0210 returns the layouts of 0210 (a record type, with its line of business if the record type did not fit one file).
func layouts0210() []LayoutData {
	return []LayoutData{
		// Record type 0210, part 1, fallback layout of the lines of business, version 1.5. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.000.htm
		{
			RecordType: "0210", LineOfBusiness: Fallback, Part: "1", PartPos: 43, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.000.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                            // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                       // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                           // 43 number, no decimals
				{Name: "Erweiterter BerVersV-Schlüssel", Pos: 44, Len: 5, Kind: Numeric, Table: "anlage-100"},  // 44-48 number, no decimals, values in table anlage-100
				{Name: "Spartenbezeichnung", Pos: 49, Len: 30},                                                 // 49-78 text
				{Name: "Vertragsstatus", Pos: 79, Len: 1, Table: "anlage-24"},                                  // 79 text, values in table anlage-24
				{Name: "Beginn", Pos: 80, Len: 8, Kind: Date},                                                  // 80-87 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluß", Pos: 88, Len: 8, Kind: Date},                                               // 88-95 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 96, Len: 8, Kind: Date},                                          // 96-103 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 104, Len: 3, Table: "anlage-3"},                               // 104-106 text, values in table anlage-3
				{Name: "Versicherte Summe 1 in Währungseinheiten", Pos: 107, Len: 12, Kind: Numeric},           // 107-118 number, no decimals
				{Name: "Art der versicherten Summe 1", Pos: 119, Len: 20},                                      // 119-138 text
				{Name: "Versicherte Summe 2 in Währungseinheiten", Pos: 139, Len: 12, Kind: Numeric},           // 139-150 number, no decimals
				{Name: "Art der versicherten Summe 2", Pos: 151, Len: 20},                                      // 151-170 text
				{Name: "Versicherte Summe 3 in Währungseinheiten", Pos: 171, Len: 12, Kind: Numeric},           // 171-182 number, no decimals
				{Name: "Art der versicherten Summe 3", Pos: 183, Len: 20},                                      // 183-202 text
				{Name: "Mindestprämie in Währungseinheiten", Pos: 203, Len: 12, Kind: Numeric, Decimals: 2},    // 203-214 number, 2 decimals
				{Name: "Gesamtprämie in Währungseinheiten", Pos: 215, Len: 12, Kind: Numeric, Decimals: 2},     // 215-226 number, 2 decimals
				{Name: "Abschlussprovision in %", Pos: 227, Len: 5, Kind: Numeric, Decimals: 2},                // 227-231 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 232, Len: 1, Table: "0052/1/18"}, // 232 text, values in table 0052/1/18
				{Name: "Folgeprovision in %", Pos: 233, Len: 5, Kind: Numeric, Decimals: 2},                    // 233-237 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 238, Len: 1, Table: "0052/1/18"},     // 238 text, values in table 0052/1/18
				{Name: "Selbstbehalt", Pos: 239, Len: 1, Table: "0052/1/18"},                                   // 239 text, values in table 0052/1/18
				{Name: "Pool", Pos: 240, Len: 1, Table: "0052/1/18"},                                           // 240 text, values in table 0052/1/18
				{Name: "Sicherungsschein", Pos: 241, Len: 1, Table: "0052/1/18"},                               // 241 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 242, Len: 2, Kind: Numeric},                          // 242-243 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 244, Len: 4, Kind: Numeric, Decimals: 2},                    // 244-247 number, 2 decimals
				{Name: "Leerstellen", Pos: 248, Len: 9, Filler: true},                                          // 248-256 filler, blank
			},
		},
		// Record type 0210, part 2, fallback layout of the lines of business, version 1.5. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.000.htm
		{
			RecordType: "0210", LineOfBusiness: Fallback, Part: "2", PartPos: 43, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.000.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},            // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                       // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                           // 43 number, no decimals
				{Name: "Risikobeschreibung 1", Pos: 44, Len: 30},                               // 44-73 text
				{Name: "Risikobeschreibung 2", Pos: 74, Len: 30},                               // 74-103 text
				{Name: "Risikobeschreibung 3", Pos: 104, Len: 30},                              // 104-133 text
				{Name: "Fristüberwachungsgrund", Pos: 134, Len: 20},                            // 134-153 text
				{Name: "Datum zum Fristüberwachungsgrund", Pos: 154, Len: 8, Kind: Date},       // 154-161 date DDMMYYYY, unknown parts as 00
				{Name: "Zeitraum zum Fristüberwachungsgrund", Pos: 162, Len: 3, Kind: Numeric}, // 162-164 number, no decimals
				{Name: "Info-Feld zum Fristüberwachungsgrund", Pos: 165, Len: 20},              // 165-184 text
				{Name: "Produktform", Pos: 185, Len: 5},                                        // 185-189 text
				{Name: "Produktform gültig ab", Pos: 190, Len: 6, Kind: Numeric},               // 190-195 number, no decimals
				{Name: "Produktname", Pos: 196, Len: 20},                                       // 196-215 text
				{Name: "Referenznummer", Pos: 216, Len: 7},                                     // 216-222 text
				{Name: "Leerstellen", Pos: 223, Len: 34, Filler: true},                         // 223-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 560, version 1.0. Described in the releases 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.560.htm
		{
			RecordType: "0210", LineOfBusiness: "560", Part: "1", PartPos: 43, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.560.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                           // 1-4 number, no decimals
				{Name: "Unternehmens-Nummer", Pos: 5, Len: 5},                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                           // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},        // 11-13 number, no decimals, values in table anlage-1
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                      // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                   // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                       // 43 number, no decimals
				{Name: "Währungsschlüssel", Pos: 44, Len: 3, Table: "anlage-3"},            // 44-46 text, values in table anlage-3
				{Name: "Berufsgruppe", Pos: 47, Len: 2, Kind: Numeric, Table: "anlage-90"}, // 47-48 number, no decimals, values in table anlage-90
				{Name: "Tarifbezeichnung", Pos: 49, Len: 30},                               // 49-78 text
				{Name: "Datum letzte Buchung", Pos: 79, Len: 8, Kind: Date},                // 79-86 date DDMMYYYY, unknown parts as 00
				{Name: "Lastschriftbetrag", Pos: 87, Len: 12, Kind: Numeric, Decimals: 2},  // 87-98 number, 2 decimals
				{Name: "Lastschriftturnus", Pos: 99, Len: 1, Table: "anlage-14"},           // 99 text, values in table anlage-14
				{Name: "VL-Gesamt", Pos: 100, Len: 12, Kind: Numeric, Decimals: 2},         // 100-111 number, 2 decimals
				{Name: "Leerstellen", Pos: 112, Len: 145, Filler: true},                    // 112-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 570, version 1.0. Described in the releases 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.570.htm
		{
			RecordType: "0210", LineOfBusiness: "570", Part: "1", PartPos: 43, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.570.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                     // 1-4 number, no decimals
				{Name: "Unternehmens-Nummer", Pos: 5, Len: 5},                                        // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                             // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                 // 43 number, no decimals
				{Name: "Währungsschlüssel", Pos: 44, Len: 3, Table: "anlage-3"},                      // 44-46 text, values in table anlage-3
				{Name: "Produktvariante", Pos: 47, Len: 30},                                          // 47-76 text
				{Name: "Lastschriftbetrag", Pos: 77, Len: 12, Kind: Numeric, Decimals: 2},            // 77-88 number, 2 decimals
				{Name: "Lastschriftturnus", Pos: 89, Len: 1, Table: "anlage-14"},                     // 89 text, values in table anlage-14
				{Name: "Berufsgruppe", Pos: 90, Len: 2, Kind: Numeric, Table: "anlage-90"},           // 90-91 number, no decimals, values in table anlage-90
				{Name: "Kreditlimit", Pos: 92, Len: 14, Kind: Numeric, Decimals: 2},                  // 92-105 number, 2 decimals
				{Name: "Ausgezahltes Darlehen", Pos: 106, Len: 14, Kind: Numeric, Decimals: 2},       // 106-119 number, 2 decimals
				{Name: "Zusagedatum", Pos: 120, Len: 8, Kind: Date},                                  // 120-127 date DDMMYYYY, unknown parts as 00
				{Name: "Letzte Prolongation", Pos: 128, Len: 8, Kind: Date},                          // 128-135 date DDMMYYYY, unknown parts as 00
				{Name: "Letzte Buchung", Pos: 136, Len: 8, Kind: Date},                               // 136-143 date DDMMYYYY, unknown parts as 00
				{Name: "Kennzeichen Kontogebühr", Pos: 144, Len: 1, Table: "0052/1/18"},              // 144 text, values in table 0052/1/18
				{Name: "Höhe der Kontogebühr / Jahr", Pos: 145, Len: 10, Kind: Numeric, Decimals: 2}, // 145-154 number, 2 decimals
				{Name: "Bezieher Kundenzeitschrift", Pos: 155, Len: 1, Table: "0052/1/18"},           // 155 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 156, Len: 101, Filler: true},                              // 156-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 580, version 1.3. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.580.htm
		{
			RecordType: "0210", LineOfBusiness: "580", Part: "1", PartPos: 43, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.580.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                               // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                               // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},                              // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                                     // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                       // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                           // 43 number, no decimals
				{Name: "Vertragsart / -zustand", Pos: 44, Len: 1, Table: "0210.580/1/9"},       // 44 text, values in table 0210.580/1/9
				{Name: "Währungsschlüssel", Pos: 45, Len: 3, Table: "anlage-3"},                // 45-47 text, values in table anlage-3
				{Name: "Tarifkurzbezeichnung", Pos: 48, Len: 4},                                // 48-51 text
				{Name: "Tarifbezeichnung", Pos: 52, Len: 30},                                   // 52-81 text
				{Name: "Leerstellen", Pos: 82, Len: 2, Kind: Numeric},                          // 82-83 number, no decimals
				{Name: "Teil-Bausparsumme", Pos: 84, Len: 12, Kind: Numeric, Decimals: 2},      // 84-95 number, 2 decimals
				{Name: "Steuerlicher Vertragsbeginn", Pos: 96, Len: 8, Kind: Date},             // 96-103 date DDMMYYYY, unknown parts as 00
				{Name: "Technischer Vertragsbeginn", Pos: 104, Len: 8, Kind: Date},             // 104-111 date DDMMYYYY, unknown parts as 00
				{Name: "Zugangsgrund", Pos: 112, Len: 1, Table: "0210.580/1/17"},               // 112 text, values in table 0210.580/1/17
				{Name: "Vertragsauflösung", Pos: 113, Len: 8, Kind: Date},                      // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Auflösungsgrund", Pos: 121, Len: 2},                                    // 121-122 text
				{Name: "Brutto/Netto", Pos: 123, Len: 1},                                       // 123 text
				{Name: "Abschlussgebühr", Pos: 124, Len: 8, Kind: Numeric, Decimals: 2},        // 124-131 number, 2 decimals
				{Name: "offene Abschlussgebühr", Pos: 132, Len: 8, Kind: Numeric, Decimals: 2}, // 132-139 number, 2 decimals
				{Name: "Kontostand", Pos: 140, Len: 12, Kind: Numeric, Decimals: 2},            // 140-151 number, 2 decimals
				{Name: "Vorzeichen Kontostand", Pos: 152, Len: 1, Table: "0210.580/1/24"},      // 152 text, values in table 0210.580/1/24
				{Name: "Sparzins", Pos: 153, Len: 5, Kind: Numeric, Decimals: 3},               // 153-157 number, 3 decimals
				{Name: "Dahrlehenszins", Pos: 158, Len: 5, Kind: Numeric, Decimals: 3},         // 158-162 number, 3 decimals
				{Name: "Mindestsparzeit", Pos: 163, Len: 3, Kind: Numeric},                     // 163-165 number, no decimals
				{Name: "Mindestbewertungszahl", Pos: 166, Len: 7, Kind: Numeric, Decimals: 4},  // 166-172 number, 4 decimals
				{Name: "Mindestansparung", Pos: 173, Len: 5, Kind: Numeric, Decimals: 2},       // 173-177 number, 2 decimals
				{Name: "Finanzierung", Pos: 178, Len: 1, Table: "0210.580/1/30"},               // 178 text, values in table 0210.580/1/30
				{Name: "Bewertungszahl-Faktor", Pos: 179, Len: 5, Kind: Numeric, Decimals: 4},  // 179-183 number, 4 decimals
				{Name: "LEV-Betrag", Pos: 184, Len: 9, Kind: Numeric, Decimals: 2},             // 184-192 number, 2 decimals
				{Name: "LEV-Turnus", Pos: 193, Len: 1, Table: "anlage-14"},                     // 193 text, values in table anlage-14
				{Name: "Zins-Bonus", Pos: 194, Len: 6, Kind: Numeric, Decimals: 3},             // 194-199 number, 3 decimals
				{Name: "VL 23-Aufgelaufen", Pos: 200, Len: 7, Kind: Numeric, Decimals: 2},      // 200-206 number, 2 decimals
				{Name: "VL 30-Aufgelaufen", Pos: 207, Len: 7, Kind: Numeric, Decimals: 2},      // 207-213 number, 2 decimals
				{Name: "VL 33-Aufgelaufen", Pos: 214, Len: 7, Kind: Numeric, Decimals: 2},      // 214-220 number, 2 decimals
				{Name: "VL 10-Aufgelaufen", Pos: 221, Len: 7, Kind: Numeric, Decimals: 2},      // 221-227 number, 2 decimals
				{Name: "VL 40-Aufgelaufen", Pos: 228, Len: 7, Kind: Numeric, Decimals: 2},      // 228-234 number, 2 decimals
				{Name: "VL Laufendes Jahr", Pos: 235, Len: 7, Kind: Numeric, Decimals: 2},      // 235-241 number, 2 decimals
				{Name: "Bausparsumme", Pos: 242, Len: 12, Kind: Numeric, Decimals: 2},          // 242-253 number, 2 decimals
				{Name: "Leerstellen", Pos: 254, Len: 3, Filler: true},                          // 254-256 filler, blank
			},
		},
		// Record type 0210, part 2, line of business 580, version 1.3. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.580.htm
		{
			RecordType: "0210", LineOfBusiness: "580", Part: "2", PartPos: 43, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.580.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},                           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},                        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                 // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                     // 43 number, no decimals
				{Name: "VL 40-Aufgelaufen", Pos: 44, Len: 7, Kind: Numeric, Decimals: 2}, // 44-50 number, 2 decimals
				{Name: "VL Laufendes Jahr", Pos: 51, Len: 7, Kind: Numeric, Decimals: 2}, // 51-57 number, 2 decimals
				{Name: "Datum Letzte Buchung", Pos: 58, Len: 8, Kind: Date},              // 58-65 date DDMMYYYY, unknown parts as 00
				{Name: "Datum Letzte Einzahlung", Pos: 66, Len: 8, Kind: Date},           // 66-73 date DDMMYYYY, unknown parts as 00
				{Name: "Gültige ABB von", Pos: 74, Len: 8, Kind: Date},                   // 74-81 date DDMMYYYY, unknown parts as 00
				{Name: "Gültige ABB bis", Pos: 82, Len: 8, Kind: Date},                   // 82-89 date DDMMYYYY, unknown parts as 00
				{Name: "Dauerzulagenantrag", Pos: 90, Len: 1, Table: "0052/1/18"},        // 90 text, values in table 0052/1/18
				{Name: "Anzahl der Kinder", Pos: 91, Len: 2, Kind: Numeric},              // 91-92 number, no decimals
				{Name: "Leerstellen", Pos: 93, Len: 164, Filler: true},                   // 93-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 080, version 1.5. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.080.htm
		{
			RecordType: "0210", LineOfBusiness: "080", Part: "1", PartPos: 43, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.080.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                            // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                       // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                           // 43 number, no decimals
				{Name: "Vertragsstatus", Pos: 44, Len: 1, Table: "anlage-24"},                                  // 44 text, values in table anlage-24
				{Name: "Beginn", Pos: 45, Len: 8, Kind: Date},                                                  // 45-52 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 53, Len: 8, Kind: Date},                                              // 53-60 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 61, Len: 8, Kind: Date},                                          // 61-68 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 69, Len: 3, Table: "anlage-3"},                                // 69-71 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 72, Len: 12, Kind: Numeric, Decimals: 2},   // 72-83 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 84, Len: 12, Kind: Numeric, Decimals: 2},   // 84-95 number, 2 decimals
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 96, Len: 12, Kind: Numeric},       // 96-107 number, no decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 108, Len: 12, Kind: Numeric, Decimals: 2},    // 108-119 number, 2 decimals
				{Name: "Allgemeine Versicherungsbedingungen", Pos: 120, Len: 4, Kind: Numeric},                 // 120-123 number, no decimals
				{Name: "Abschlussprovision", Pos: 124, Len: 5, Kind: Numeric, Decimals: 2},                     // 124-128 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 129, Len: 1, Table: "0052/1/18"}, // 129 text, values in table 0052/1/18
				{Name: "Folgeprovision", Pos: 130, Len: 5, Kind: Numeric, Decimals: 2},                         // 130-134 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 135, Len: 1, Table: "0052/1/18"},     // 135 text, values in table 0052/1/18
				{Name: "Jahr letzte Prämienrückgewähr", Pos: 136, Len: 4, Kind: Numeric},                       // 136-139 number, no decimals
				{Name: "Fristüberwachung-Grund 1", Pos: 140, Len: 2, Table: "anlage-40"},                       // 140-141 text, values in table anlage-40
				{Name: "Datum 1", Pos: 142, Len: 8, Kind: Date},                                                // 142-149 date DDMMYYYY, unknown parts as 00
				{Name: "Zeitraum 1", Pos: 150, Len: 3, Kind: Numeric},                                          // 150-152 number, no decimals
				{Name: "Fristüberwachung-Grund 2", Pos: 153, Len: 2, Table: "anlage-40"},                       // 153-154 text, values in table anlage-40
				{Name: "Datum 2", Pos: 155, Len: 8, Kind: Date},                                                // 155-162 date DDMMYYYY, unknown parts as 00
				{Name: "Zeitraum 2", Pos: 163, Len: 3, Kind: Numeric},                                          // 163-165 number, no decimals
				{Name: "Fristüberwachung-Grund 3", Pos: 166, Len: 2, Table: "anlage-40"},                       // 166-167 text, values in table anlage-40
				{Name: "Datum 3", Pos: 168, Len: 8, Kind: Date},                                                // 168-175 date DDMMYYYY, unknown parts as 00
				{Name: "Zeitraum 3", Pos: 176, Len: 3, Kind: Numeric},                                          // 176-178 number, no decimals
				{Name: "Fristüberwachung-Grund 4", Pos: 179, Len: 2, Table: "anlage-40"},                       // 179-180 text, values in table anlage-40
				{Name: "Datum 4", Pos: 181, Len: 8, Kind: Date},                                                // 181-188 date DDMMYYYY, unknown parts as 00
				{Name: "Zeitraum 4", Pos: 189, Len: 3, Kind: Numeric},                                          // 189-191 number, no decimals
				{Name: "Sicherungsschein", Pos: 192, Len: 1, Table: "0052/1/18"},                               // 192 text, values in table 0052/1/18
				{Name: "Selbstbehalt", Pos: 193, Len: 1, Table: "0052/1/18"},                                   // 193 text, values in table 0052/1/18
				{Name: "Höchstentschädigungssumme", Pos: 194, Len: 1, Table: "0052/1/18"},                      // 194 text, values in table 0052/1/18
				{Name: "Kennzeichen Klein-BU", Pos: 195, Len: 1, Table: "0210.080/1/39"},                       // 195 text, values in table 0210.080/1/39
				{Name: "Pauschaldeklaration", Pos: 196, Len: 1, Table: "0052/1/18"},                            // 196 text, values in table 0052/1/18
				{Name: "Erhöhte Entschädigungsgrenzen", Pos: 197, Len: 1, Table: "0052/1/18"},                  // 197 text, values in table 0052/1/18
				{Name: "Vandalismus", Pos: 198, Len: 1, Table: "0052/1/18"},                                    // 198 text, values in table 0052/1/18
				{Name: "Betriebsprämiensatz", Pos: 199, Len: 6, Kind: Numeric, Decimals: 3},                    // 199-204 number, 3 decimals
				{Name: "Statistisches Hauptkonto / Risikokennziffer", Pos: 205, Len: 4, Table: "anlage-38"},    // 205-208 text, values in table anlage-38
				{Name: "Info-Feld", Pos: 209, Len: 40},                                                         // 209-248 text
				{Name: "Restlaufzeit des Vertrages", Pos: 249, Len: 2, Kind: Numeric},                          // 249-250 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 251, Len: 4, Kind: Numeric, Decimals: 2},                    // 251-254 number, 2 decimals
				{Name: "Leerstellen", Pos: 255, Len: 2, Filler: true},                                          // 255-256 filler, blank
			},
		},
		// Record type 0210, part 2, line of business 080, version 1.5. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.080.htm
		{
			RecordType: "0210", LineOfBusiness: "080", Part: "2", PartPos: 43, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.080.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                              // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                              // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                           // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                        // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                         // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                      // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                          // 43 number, no decimals
				{Name: "Produktform", Pos: 44, Len: 5},                                                        // 44-48 text
				{Name: "Produktform gültig ab", Pos: 49, Len: 6, Kind: Numeric},                               // 49-54 number, no decimals
				{Name: "Produktname", Pos: 55, Len: 20},                                                       // 55-74 text
				{Name: "Referenznummer", Pos: 75, Len: 7},                                                     // 75-81 text
				{Name: "Erweiterter BerVersV-Schlüssel", Pos: 82, Len: 5, Kind: Numeric, Table: "anlage-100"}, // 82-86 number, no decimals, values in table anlage-100
				{Name: "Leerstellen", Pos: 87, Len: 170, Filler: true},                                        // 87-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 110, version 1.6. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.110.htm
		{
			RecordType: "0210", LineOfBusiness: "110", Part: "1", PartPos: NoPartNumber, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.110.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                            // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                       // 33-42 text
				{Name: "Vertragsstatus", Pos: 43, Len: 1, Table: "anlage-24"},                                  // 43 text, values in table anlage-24
				{Name: "Beginn", Pos: 44, Len: 8, Kind: Date},                                                  // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 52, Len: 8, Kind: Date},                                              // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                          // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 68, Len: 3, Table: "anlage-3"},                                // 68-70 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 71, Len: 12, Kind: Numeric, Decimals: 2},   // 71-82 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 83, Len: 12, Kind: Numeric, Decimals: 2},   // 83-94 number, 2 decimals
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 95, Len: 12, Kind: Numeric},       // 95-106 number, no decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 107, Len: 12, Kind: Numeric, Decimals: 2},    // 107-118 number, 2 decimals
				{Name: "Bedingungen", Pos: 119, Len: 4, Kind: Numeric},                                         // 119-122 number, no decimals
				{Name: "Abschlussprovision", Pos: 123, Len: 5, Kind: Numeric, Decimals: 2},                     // 123-127 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 128, Len: 1, Table: "0052/1/18"}, // 128 text, values in table 0052/1/18
				{Name: "Folgeprovision", Pos: 129, Len: 5, Kind: Numeric, Decimals: 2},                         // 129-133 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 134, Len: 1, Table: "0052/1/18"},     // 134 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 135, Len: 2, Kind: Numeric},                          // 135-136 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 137, Len: 4, Kind: Numeric, Decimals: 2},                    // 137-140 number, 2 decimals
				{Name: "Produktform", Pos: 141, Len: 5},                                                        // 141-145 text
				{Name: "Produktform gültig ab", Pos: 146, Len: 6, Kind: Numeric},                               // 146-151 number, no decimals
				{Name: "Produktname", Pos: 152, Len: 20},                                                       // 152-171 text
				{Name: "Referenznummer", Pos: 172, Len: 7},                                                     // 172-178 text
				{Name: "Erweiterter BerVersV-Schlüssel", Pos: 179, Len: 5, Kind: Numeric, Table: "anlage-100"}, // 179-183 number, no decimals, values in table anlage-100
				{Name: "Leerstellen", Pos: 184, Len: 73, Filler: true},                                         // 184-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 040, version 1.7. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.040.htm
		{
			RecordType: "0210", LineOfBusiness: "040", Part: "1", PartPos: NoPartNumber, Version: "1.7",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.040.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Vertragsstatus", Pos: 43, Len: 1, Table: "anlage-24"},       // 43 text, values in table anlage-24
				{Name: "Beginn", Pos: 44, Len: 8, Kind: Date},                       // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 52, Len: 8, Kind: Date},                   // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},               // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Summenart 1", Pos: 68, Len: 1, Table: "0210.040/1/12"},      // 68 text, values in table 0210.040/1/12
				{Name: "Währungsschlüssel 1", Pos: 69, Len: 3, Table: "anlage-3"},   // 69-71 text, values in table anlage-3
				// Supplement S8 at position 72 (release 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 1 in Tausend Währungseinheiten", Pos: 72, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 72-80 number, decimal places not stated
				{Name: "Summenart 2", Pos: 81, Len: 1},                            // 81 text
				{Name: "Währungsschlüssel 2", Pos: 82, Len: 3, Table: "anlage-3"}, // 82-84 text, values in table anlage-3
				// Supplement S8 at position 85 (release 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 2 in Tausend Währungseinheiten", Pos: 85, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 85-93 number, decimal places not stated
				{Name: "Summenart 3", Pos: 94, Len: 1},                            // 94 text
				{Name: "Währungsschlüssel 3", Pos: 95, Len: 3, Table: "anlage-3"}, // 95-97 text, values in table anlage-3
				// Supplement S8 at position 98 (release 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 3 in Tausend Währungseinheiten", Pos: 98, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 98-106 number, decimal places not stated
				{Name: "Summenart 4", Pos: 107, Len: 1},                            // 107 text
				{Name: "Währungsschlüssel 4", Pos: 108, Len: 3, Table: "anlage-3"}, // 108-110 text, values in table anlage-3
				// Supplement S8 at position 111 (release 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 4 in Tausend Währungseinheiten", Pos: 111, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 111-119 number, decimal places not stated
				{Name: "Kennzeichen für Jahres-Maximierung", Pos: 120, Len: 1, Table: "0210.040/1/24"},                          // 120 text, values in table 0210.040/1/24
				{Name: "Selbstbehalt", Pos: 121, Len: 1, Table: "0052/1/18"},                                                    // 121 text, values in table 0052/1/18
				{Name: "Allgemeine Versicherungsbedingungen", Pos: 122, Len: 4, Kind: Numeric},                                  // 122-125 number, no decimals
				{Name: "Sonderbedingungen", Pos: 126, Len: 1, Table: "0052/1/18"},                                               // 126 text, values in table 0052/1/18
				{Name: "Währungsschlüssel", Pos: 127, Len: 3, Table: "anlage-3"},                                                // 127-129 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 130, Len: 12, Kind: Numeric, Decimals: 2},                   // 130-141 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 142, Len: 12, Kind: Numeric, Decimals: 2},                   // 142-153 number, 2 decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 154, Len: 12, Kind: Numeric, Decimals: 2},                     // 154-165 number, 2 decimals
				{Name: "Abschlussprovision", Pos: 166, Len: 5, Kind: Numeric, Decimals: 2},                                      // 166-170 number, 2 decimals
				{Name: "Folgeprovision", Pos: 171, Len: 5, Kind: Numeric, Decimals: 2},                                          // 171-175 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 176, Len: 1, Table: "0052/1/18"},                  // 176 text, values in table 0052/1/18
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 177, Len: 1, Table: "0052/1/18"},                      // 177 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 178, Len: 2, Kind: Numeric},                                           // 178-179 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 180, Len: 4, Kind: Numeric, Decimals: 2},                                     // 180-183 number, 2 decimals
				{Name: "Produktform", Pos: 184, Len: 5},                                                                         // 184-188 text
				{Name: "Produktform gültig ab", Pos: 189, Len: 6, Kind: Numeric},                                                // 189-194 number, no decimals
				{Name: "Produktname", Pos: 195, Len: 20},                                                                        // 195-214 text
				{Name: "Referenznummer", Pos: 215, Len: 7},                                                                      // 215-221 text
				{Name: "Erweiterter BerVersV-Schlüssel", Pos: 222, Len: 5, Kind: Numeric, Table: "anlage-100"},                  // 222-226 number, no decimals, values in table anlage-100
				{Name: "Leerstellen", Pos: 227, Len: 30, Filler: true},                                                          // 227-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 550, version 1.2. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.550.htm
		{
			RecordType: "0210", LineOfBusiness: "550", Part: "1", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.550.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                               // 1-4 number, no decimals
				{Name: "KAG-Nummer", Pos: 5, Len: 5},                                                           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                            // 11-13 number, no decimals, values in table anlage-1
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                                                     // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                       // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                           // 43 number, no decimals
				{Name: "Programm / Variante", Pos: 44, Len: 20},                                                // 44-63 text
				{Name: "Gruppierungskennzeichen", Pos: 64, Len: 4, Kind: Numeric},                              // 64-67 number, no decimals
				{Name: "Depotnummer", Pos: 68, Len: 17},                                                        // 68-84 text
				{Name: "Kennzeichen Vertragsentstehung", Pos: 85, Len: 1, Table: "0210.550/1/12"},              // 85 text, values in table 0210.550/1/12
				{Name: "Beitragsdepot", Pos: 86, Len: 1, Table: "0052/1/18"},                                   // 86 text, values in table 0052/1/18
				{Name: "Verkürzte Beitragszahlungsdauer", Pos: 87, Len: 2, Kind: Numeric},                      // 87-88 number, no decimals
				{Name: "Besonderer Verwendungszweck", Pos: 89, Len: 1, Table: "0210.550/1/15"},                 // 89 text, values in table 0210.550/1/15
				{Name: "Vertragsform", Pos: 90, Len: 1, Kind: Numeric, Table: "0210.550/1/16"},                 // 90 number, no decimals, values in table 0210.550/1/16
				{Name: "Gruppenart", Pos: 91, Len: 40},                                                         // 91-130 text
				{Name: "Verpfändung", Pos: 131, Len: 1, Table: "0052/1/18"},                                    // 131 text, values in table 0052/1/18
				{Name: "Sparziel", Pos: 132, Len: 12, Kind: Numeric, Decimals: 2},                              // 132-143 number, 2 decimals
				{Name: "Währungsschlüssel für Sparziel", Pos: 144, Len: 3, Table: "anlage-3"},                  // 144-146 text, values in table anlage-3
				{Name: "Datum erste Einzahlung", Pos: 147, Len: 8, Kind: Date},                                 // 147-154 date DDMMYYYY, unknown parts as 00
				{Name: "Datum letzte Einzahlung", Pos: 155, Len: 8, Kind: Date},                                // 155-162 date DDMMYYYY, unknown parts as 00
				{Name: "Dynamik Einzahlungen", Pos: 163, Len: 5, Kind: Numeric, Decimals: 2},                   // 163-167 number, 2 decimals
				{Name: "Abschlussprovision", Pos: 168, Len: 6, Kind: Numeric, Decimals: 3},                     // 168-173 number, 3 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 174, Len: 1, Table: "0052/1/18"}, // 174 text, values in table 0052/1/18
				{Name: "Bestandspflegeprovision", Pos: 175, Len: 6, Kind: Numeric, Decimals: 3},                // 175-180 number, 3 decimals
				{Name: "Kennzeichen für abweichende Bestandspflegeprovision", Pos: 181, Len: 1},                // 181 text
				{Name: "Datum Dynamisierung Einzahlungen", Pos: 182, Len: 8, Kind: Date},                       // 182-189 date DDMMYYYY, unknown parts as 00
				{Name: "Mindestguthaben für Ausschüttung", Pos: 190, Len: 12, Kind: Numeric, Decimals: 2},      // 190-201 number, 2 decimals
				{Name: "Währungsschlüssel für Mindestguthaben", Pos: 202, Len: 3, Table: "anlage-3"},           // 202-204 text, values in table anlage-3
				{Name: "Dynamik Ausschüttungen", Pos: 205, Len: 5, Kind: Numeric, Decimals: 2},                 // 205-209 number, 2 decimals
				{Name: "Datum Dynamisierung Ausschüttungen", Pos: 210, Len: 8, Kind: Date},                     // 210-217 date DDMMYYYY, unknown parts as 00
				{Name: "Datum erste Ausschüttung", Pos: 218, Len: 8, Kind: Date},                               // 218-225 date DDMMYYYY, unknown parts as 00
				{Name: "Datum letzte Ausschüttung", Pos: 226, Len: 8, Kind: Date},                              // 226-233 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 234, Len: 23, Filler: true},                                         // 234-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 050, version 2.7. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.050.htm
		{
			RecordType: "0210", LineOfBusiness: "050", Part: "1", PartPos: 256, Version: "2.7",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.050.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                               // 33-42 text
				{Name: "Wagniskennziffer", Pos: 43, Len: 3, Kind: Numeric, Table: "anlage-110"},                        // 43-45 number, no decimals, values in table anlage-110
				{Name: "Stärke", Pos: 46, Len: 4, Kind: Numeric, Decimals: 1},                                          // 46-49 number, 1 decimals
				{Name: "Herstellername", Pos: 50, Len: 15},                                                             // 50-64 text
				{Name: "Modellname", Pos: 65, Len: 25},                                                                 // 65-89 text
				{Name: "Hersteller-Schlüssel-Nr.", Pos: 90, Len: 4},                                                    // 90-93 text
				{Name: "Typschlüssel-Nr.", Pos: 94, Len: 3},                                                            // 94-96 text
				{Name: "Fahrzeugidentifizierungsnummer", Pos: 97, Len: 17},                                             // 97-113 text
				{Name: "Amtliches Kennzeichen", Pos: 114, Len: 12},                                                     // 114-125 text
				{Name: "Erstzulassung", Pos: 126, Len: 8, Kind: Date},                                                  // 126-133 date DDMMYYYY, unknown parts as 00
				{Name: "Neupreis in Währungseinheiten", Pos: 134, Len: 7, Kind: Numeric},                               // 134-140 number, no decimals
				{Name: "Mehrwert in Währungseinheiten", Pos: 141, Len: 6, Kind: Numeric},                               // 141-146 number, no decimals
				{Name: "Kennung für ABS-Rabatt", Pos: 147, Len: 1, Table: "0052/1/18"},                                 // 147 text, values in table 0052/1/18
				{Name: "Flottenkennzeichen", Pos: 148, Len: 1, Table: "0052/1/18"},                                     // 148 text, values in table 0052/1/18
				{Name: "Währungsschlüssel", Pos: 149, Len: 3, Table: "anlage-3"},                                       // 149-151 text, values in table anlage-3
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 152, Len: 12, Kind: Numeric, Decimals: 2},            // 152-163 number, 2 decimals
				{Name: "Sicherungsschein", Pos: 164, Len: 1, Table: "0210.050/1/23"},                                   // 164 text, values in table 0210.050/1/23
				{Name: "Sonderbedingungen / Klauseln", Pos: 165, Len: 1, Table: "0052/1/18"},                           // 165 text, values in table 0052/1/18
				{Name: "Sicherungseinrichtung", Pos: 166, Len: 1, Table: "0052/1/18"},                                  // 166 text, values in table 0052/1/18
				{Name: "Klartext Sicherungseinrichtung", Pos: 167, Len: 30},                                            // 167-196 text
				{Name: "Schlüssel Sicherungseinrichtung", Pos: 197, Len: 3},                                            // 197-199 text
				{Name: "Baustein-Gesamtbeitrag 1 in Währungseinheiten", Pos: 200, Len: 12, Kind: Numeric, Decimals: 2}, // 200-211 number, 2 decimals
				{Name: "Baustein-Gesamtbeitrag 2 in Währungseinheiten", Pos: 212, Len: 12, Kind: Numeric, Decimals: 2}, // 212-223 number, 2 decimals
				{Name: "Referenznummer", Pos: 224, Len: 7},                                                             // 224-230 text
				{Name: "Lfd. Nummer", Pos: 231, Len: 4},                                                                // 231-234 text
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 235, Len: 17},                                   // 235-251 text
				{Name: "Saisonkennzeichen", Pos: 252, Len: 4},                                                          // 252-255 text
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                  // 256 number, no decimals
			},
		},
		// Record type 0210, part 2, line of business 050, version 2.7. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.050.htm
		{
			RecordType: "0210", LineOfBusiness: "050", Part: "2", PartPos: 256, Version: "2.7",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.050.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                  // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                               // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                  // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                               // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                            // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                             // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                          // 33-42 text
				{Name: "Produktform", Pos: 43, Len: 5},                                                            // 43-47 text
				{Name: "Produktform gültig ab", Pos: 48, Len: 6, Kind: Numeric},                                   // 48-53 number, no decimals
				{Name: "Fahrzeugart", Pos: 54, Len: 30},                                                           // 54-83 text
				{Name: "Art des amtlichen Kennzeichens", Pos: 84, Len: 2, Table: "0210.050/2/11"},                 // 84-85 text, values in table 0210.050/2/11
				{Name: "Land des amtl. Kennzeichens", Pos: 86, Len: 3},                                            // 86-88 text
				{Name: "Baujahr", Pos: 89, Len: 8, Kind: Date},                                                    // 89-96 date DDMMYYYY, unknown parts as 00
				{Name: "Erste Zulassung auf den VN", Pos: 97, Len: 8, Kind: Date},                                 // 97-104 date DDMMYYYY, unknown parts as 00
				{Name: "Art der Zulassung beim Vorbesitzer", Pos: 105, Len: 2, Table: "0210.050/2/15"},            // 105-106 text, values in table 0210.050/2/15
				{Name: "Anzahl der Vorbesitzer", Pos: 107, Len: 2, Kind: Numeric},                                 // 107-108 number, no decimals
				{Name: "Kaufpreis", Pos: 109, Len: 12, Kind: Numeric, Decimals: 2},                                // 109-120 number, 2 decimals
				{Name: "Mehrwertgrund", Pos: 121, Len: 30},                                                        // 121-150 text
				{Name: "Lfd. Personennummer des Sicherungsgläubigers", Pos: 151, Len: 6, Kind: Numeric},           // 151-156 number, no decimals
				{Name: "Jährliche Fahrleistung", Pos: 157, Len: 6, Kind: Numeric},                                 // 157-162 number, no decimals
				{Name: "Garage", Pos: 163, Len: 2, Table: "0210.050/2/21"},                                        // 163-164 text, values in table 0210.050/2/21
				{Name: "Nutzungsart", Pos: 165, Len: 2, Table: "0210.050/2/22"},                                   // 165-166 text, values in table 0210.050/2/22
				{Name: "Eigentumsverhältnis (Fahrzeug)", Pos: 167, Len: 1, Table: "0210.050/2/23"},                // 167 text, values in table 0210.050/2/23
				{Name: "Wohneigentum", Pos: 168, Len: 1, Table: "0210.050/2/24"},                                  // 168 text, values in table 0210.050/2/24
				{Name: "Produktname", Pos: 169, Len: 20},                                                          // 169-188 text
				{Name: "Kreisgemeindeschlüssel", Pos: 189, Len: 5, Kind: Numeric},                                 // 189-193 number, no decimals
				{Name: "Kreisgemeindeschlüssel Zusatzinformation", Pos: 194, Len: 1, Kind: Numeric},               // 194 number, no decimals
				{Name: "Beginn Versicherungsschutz", Pos: 195, Len: 8, Kind: Date},                                // 195-202 date DDMMYYYY, unknown parts as 00
				{Name: "Endedatum des Versicherungsschutzes bei roten Kennzeichen", Pos: 203, Len: 8, Kind: Date}, // 203-210 date DDMMYYYY, unknown parts as 00
				{Name: "Gültigkeitsdauer in Tagen bei Kurzzeitkennzeichen", Pos: 211, Len: 2, Kind: Numeric},      // 211-212 number, no decimals
				{Name: "eVB-Nummer", Pos: 213, Len: 7},                                                            // 213-219 text
				{Name: "Aufbauart", Pos: 220, Len: 2, Kind: Numeric, Table: "0210.050/2/32"},                      // 220-221 number, no decimals, values in table 0210.050/2/32
				{Name: "Gefahrgut", Pos: 222, Len: 1, Kind: Numeric, Table: "0210.050/2/33"},                      // 222 number, no decimals, values in table 0210.050/2/33
				{Name: "Gesamtmasse", Pos: 223, Len: 6, Kind: Numeric},                                            // 223-228 number, no decimals
				{Name: "Stärkeeinheit", Pos: 229, Len: 1, Kind: Numeric, Table: "0210.050/2/35"},                  // 229 number, no decimals, values in table 0210.050/2/35
				{Name: "Wechselkennzeichen W-AKZ", Pos: 230, Len: 1, Table: "0052/1/18"},                          // 230 text, values in table 0052/1/18
				{Name: "Rolle W-AKZ", Pos: 231, Len: 2, Table: "0210.050/2/37"},                                   // 231-232 text, values in table 0210.050/2/37
				{Name: "Fahrzeugklasse", Pos: 233, Len: 10},                                                       // 233-242 text
				{Name: "Aufbauart KBA", Pos: 243, Len: 10},                                                        // 243-252 text
				{Name: "Leerstellen", Pos: 253, Len: 3, Filler: true},                                             // 253-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                             // 256 number, no decimals
			},
		},
		// Record type 0210, part 1, line of business 020, version 1.7. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.020.htm
		{
			RecordType: "0210", LineOfBusiness: "020", Part: "1", PartPos: 256, Version: "1.7",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.020.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                 // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                 // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},              // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                            // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                         // 33-42 text
				{Name: "Vertragsform", Pos: 43, Len: 1, Table: "0210.020/1/8"},                   // 43 text, values in table 0210.020/1/8
				{Name: "Zahlungsart", Pos: 44, Len: 1, Table: "0210.020/1/9"},                    // 44 text, values in table 0210.020/1/9
				{Name: "Berufsschlüssel VN", Pos: 45, Len: 3, Kind: Numeric},                     // 45-47 number, no decimals
				{Name: "Beruf - Text", Pos: 48, Len: 30},                                         // 48-77 text
				{Name: "1. Referenz Versicherungsschein-Nr.", Pos: 78, Len: 17},                  // 78-94 text
				{Name: "2. Referenz Versicherungsschein-Nr.", Pos: 95, Len: 17},                  // 95-111 text
				{Name: "3. Referenz Versicherungsschein-Nr.", Pos: 112, Len: 17},                 // 112-128 text
				{Name: "Mehrzweckfeld", Pos: 129, Len: 30},                                       // 129-158 text
				{Name: "Widerspruch Vorsorgezuschlag", Pos: 159, Len: 1, Table: "0210.020/1/16"}, // 159 text, values in table 0210.020/1/16
				// Supplement S8 at position 160 (release 2018, 2023): decimals set to 1: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Prozentsatz Vorsorgezuschlag", Pos: 160, Len: 3, Kind: Numeric, Decimals: 1},           // 160-162 number, 1 decimals
				{Name: "Betrag Vorsorgezuschlag", Pos: 163, Len: 12, Kind: Numeric, Decimals: 2},               // 163-174 number, 2 decimals
				{Name: "Summe Vorsorgezuschlag", Pos: 175, Len: 12, Kind: Numeric, Decimals: 2},                // 175-186 number, 2 decimals
				{Name: "Deckungsrückstellung Vorsorgezuschlag", Pos: 187, Len: 12, Kind: Numeric, Decimals: 2}, // 187-198 number, 2 decimals
				{Name: "gültig ab", Pos: 199, Len: 8, Kind: Date},                                              // 199-206 date DDMMYYYY, unknown parts as 00
				{Name: "Wert Zuschreibung Vorsorgezuschlag", Pos: 207, Len: 12, Kind: Numeric, Decimals: 2},    // 207-218 number, 2 decimals
				{Name: "Währungsschlüssel", Pos: 219, Len: 3, Table: "anlage-3"},                               // 219-221 text, values in table anlage-3
				{Name: "Abschlussprovision", Pos: 222, Len: 5, Kind: Numeric, Decimals: 2},                     // 222-226 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 227, Len: 1, Table: "0052/1/18"}, // 227 text, values in table 0052/1/18
				{Name: "Folgeprovision", Pos: 228, Len: 5, Kind: Numeric, Decimals: 2},                         // 228-232 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 233, Len: 1, Table: "0052/1/18"},     // 233 text, values in table 0052/1/18
				{Name: "Produktform", Pos: 234, Len: 5},                                                        // 234-238 text
				{Name: "Produktform gültig ab", Pos: 239, Len: 6, Kind: Numeric},                               // 239-244 number, no decimals
				{Name: "Art des Berufsschlüsselverzeichnisses", Pos: 245, Len: 1, Table: "0210.020/1/30"},      // 245 text, values in table 0210.020/1/30
				{Name: "Erweiterter BerVersV-Schlüssel", Pos: 246, Len: 5, Kind: Numeric, Table: "anlage-100"}, // 246-250 number, no decimals, values in table anlage-100
				{Name: "Leerstellen", Pos: 251, Len: 5, Filler: true},                                          // 251-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                         // 256 text
			},
		},
		// Record type 0210, part 2, line of business 020, version 1.7. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.020.htm
		{
			RecordType: "0210", LineOfBusiness: "020", Part: "2", PartPos: 256, Version: "1.7",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.020.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Produktname", Pos: 43, Len: 20},                             // 43-62 text
				{Name: "Leerstellen", Pos: 63, Len: 193, Filler: true},              // 63-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                              // 256 text
			},
		},
		// Record type 0210, part 1, line of business 684, version 1.0. Described in the releases 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.684.htm
		{
			RecordType: "0210", LineOfBusiness: "684", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.684.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                 // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                            // 33-42 text
				{Name: "Vertragsstatus", Pos: 43, Len: 1, Table: "anlage-24"},                                       // 43 text, values in table anlage-24
				{Name: "Beginn", Pos: 44, Len: 8, Kind: Date},                                                       // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 52, Len: 8, Kind: Date},                                                   // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                               // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Tarifbezeichnung", Pos: 68, Len: 30},                                                        // 68-97 text
				{Name: "Erhöhungsart Dynamik", Pos: 98, Len: 1, Table: "anlage-72"},                                 // 98 text, values in table anlage-72
				{Name: "Erhöhungsbasis Dynamik", Pos: 99, Len: 1, Table: "0210.684/1/14"},                           // 99 text, values in table 0210.684/1/14
				{Name: "Dynamik in %", Pos: 100, Len: 5, Kind: Numeric, Decimals: 3},                                // 100-104 number, 3 decimals
				{Name: "Letze Erhöhung durch Dynamik", Pos: 105, Len: 6, Kind: Numeric},                             // 105-110 number, no decimals
				{Name: "Nächste Erhöhung durch Dynamik", Pos: 111, Len: 6, Kind: Numeric},                           // 111-116 number, no decimals
				{Name: "Selbstbehalt in WE", Pos: 117, Len: 12, Kind: Numeric, Decimals: 2},                         // 117-128 number, 2 decimals
				{Name: "Selbstbehalt in Prozent", Pos: 129, Len: 5, Kind: Numeric, Decimals: 2},                     // 129-133 number, 2 decimals
				{Name: "Art des Selbstbehalts", Pos: 134, Len: 1, Kind: Numeric, Table: "0210.684/1/20"},            // 134 number, no decimals, values in table 0210.684/1/20
				{Name: "Ausschluss der Beitragsanpassung", Pos: 135, Len: 1, Table: "0052/1/18"},                    // 135 text, values in table 0052/1/18
				{Name: "Währungsschlüssel", Pos: 136, Len: 3, Table: "anlage-3"},                                    // 136-138 text, values in table anlage-3
				{Name: "Gesamtbeitrag in WE", Pos: 139, Len: 14, Kind: Numeric, Decimals: 2},                        // 139-152 number, 2 decimals
				{Name: "Gesamtversicherungssumme in WE", Pos: 153, Len: 14, Kind: Numeric, Decimals: 2},             // 153-166 number, 2 decimals
				{Name: "Entschädigungsgrenze pro Leistungsfall", Pos: 167, Len: 12, Kind: Numeric, Decimals: 2},     // 167-178 number, 2 decimals
				{Name: "Entschädigungsgrenze pro Versicherungsjahr", Pos: 179, Len: 12, Kind: Numeric, Decimals: 2}, // 179-190 number, 2 decimals
				{Name: "Besondere Vereinbarungen", Pos: 191, Len: 1, Table: "0052/1/18"},                            // 191 text, values in table 0052/1/18
				{Name: "Vertragsform", Pos: 192, Len: 1, Table: "0210.020/1/8"},                                     // 192 text, values in table 0210.020/1/8
				{Name: "Vorversicherung bei VU", Pos: 193, Len: 5},                                                  // 193-197 text
				{Name: "Versicherungsscheinnummer der Vorversicherung", Pos: 198, Len: 17},                          // 198-214 text
				{Name: "Leerstellen", Pos: 215, Len: 41, Filler: true},                                              // 215-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                              // 256 text
			},
		},
		// Record type 0210, part 1, line of business 010, version 1.9. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.010.htm
		{
			RecordType: "0210", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "1.9",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.010.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                  // 33-42 text
				{Name: "Kennzeichen Vertragsentstehung", Pos: 43, Len: 1, Table: "0210.550/1/12"},                         // 43 text, values in table 0210.550/1/12
				{Name: "Währungsschlüssel", Pos: 44, Len: 3, Table: "anlage-3"},                                           // 44-46 text, values in table anlage-3
				{Name: "Beitragsdepot", Pos: 47, Len: 1, Table: "0052/1/18"},                                              // 47 text, values in table 0052/1/18
				{Name: "Risikovorlauf", Pos: 48, Len: 1, Table: "0052/1/18"},                                              // 48 text, values in table 0052/1/18
				{Name: "Vorlaufsumme in Währungseinheiten", Pos: 49, Len: 12, Kind: Numeric},                              // 49-60 number, no decimals
				{Name: "Verkürzte Beitragszahlungsdauer", Pos: 61, Len: 2, Kind: Numeric},                                 // 61-62 number, no decimals
				{Name: "besonderer Verwendungszweck", Pos: 63, Len: 1, Table: "0210.010/1/14"},                            // 63 text, values in table 0210.010/1/14
				{Name: "Vertragsform", Pos: 64, Len: 1, Kind: Numeric, Table: "0210.550/1/16"},                            // 64 number, no decimals, values in table 0210.550/1/16
				{Name: "Gruppenart", Pos: 65, Len: 40},                                                                    // 65-104 text
				{Name: "Name des mitversicherten Kindes", Pos: 105, Len: 20},                                              // 105-124 text
				{Name: "Abschlussprovision", Pos: 125, Len: 5, Kind: Numeric, Decimals: 2},                                // 125-129 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 130, Len: 1, Table: "0052/1/18"},            // 130 text, values in table 0052/1/18
				{Name: "Bestandspflegeprovision", Pos: 131, Len: 5, Kind: Numeric, Decimals: 2},                           // 131-135 number, 2 decimals
				{Name: "Kennzeichen für abweichende Bestandspflegeprovision", Pos: 136, Len: 1, Table: "0052/1/18"},       // 136 text, values in table 0052/1/18
				{Name: "Art des Drittrechts", Pos: 137, Len: 2, Table: "0210.010/1/22"},                                   // 137-138 text, values in table 0210.010/1/22
				{Name: "Aktuelle Beitragsdepotsumme in Währungseinheiten", Pos: 139, Len: 12, Kind: Numeric, Decimals: 2}, // 139-150 number, 2 decimals
				{Name: "Zahlungsanfang", Pos: 151, Len: 8, Kind: Date},                                                    // 151-158 date DDMMYYYY, unknown parts as 00
				{Name: "Zuzahlungsrecht", Pos: 159, Len: 1, Table: "0052/1/18"},                                           // 159 text, values in table 0052/1/18
				{Name: "Zuzahlungsbetrag in Währungseinheiten", Pos: 160, Len: 12, Kind: Numeric, Decimals: 2},            // 160-171 number, 2 decimals
				{Name: "Zuzahlungsdatum", Pos: 172, Len: 8, Kind: Date},                                                   // 172-179 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Gesamtbeitrag in Währungseinheiten", Pos: 180, Len: 12, Kind: Numeric, Decimals: 2},   // 180-191 number, 2 decimals
				{Name: "Zahlungsweise des zukünftigen Gesamtbeitrags", Pos: 192, Len: 1, Table: "anlage-14"},              // 192 text, values in table anlage-14
				{Name: "Beitragsumstellungsdatum", Pos: 193, Len: 8, Kind: Date},                                          // 193-200 date DDMMYYYY, unknown parts as 00
				{Name: "Beitragsumstellungsgrund", Pos: 201, Len: 2, Table: "anlage-6"},                                   // 201-202 text, values in table anlage-6
				{Name: "1. Referenz-Versicherungsscheinnummer", Pos: 203, Len: 17},                                        // 203-219 text
				{Name: "2. Referenz-Versicherungsscheinnummer", Pos: 220, Len: 17},                                        // 220-236 text
				{Name: "3. Referenz-Versicherungsscheinnummer", Pos: 237, Len: 17},                                        // 237-253 text
				{Name: "Weitere Referenznummern", Pos: 254, Len: 1, Table: "0052/1/18"},                                   // 254 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 255, Len: 1, Filler: true},                                                     // 255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                     // 256 number, no decimals
			},
		},
		// Record type 0210, part 2, line of business 010, version 1.9. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.010.htm
		{
			RecordType: "0210", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "1.9",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.010.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                              // 33-42 text
				{Name: "Betriebliche Altersversorgung", Pos: 43, Len: 1, Table: "0210.010/2/8"},                                       // 43 text, values in table 0210.010/2/8
				{Name: "Unverfallbarkeit", Pos: 44, Len: 1, Table: "0052/1/18"},                                                       // 44 text, values in table 0052/1/18
				{Name: "Diensteintrittsdatum", Pos: 45, Len: 8, Kind: Date},                                                           // 45-52 date DDMMYYYY, unknown parts as 00
				{Name: "Bilanzmonat Arbeitgeber", Pos: 53, Len: 2, Kind: Numeric},                                                     // 53-54 number, no decimals
				{Name: "Produktbeschreibung", Pos: 55, Len: 30},                                                                       // 55-84 text
				{Name: "Kapitalertragsteuerpflicht", Pos: 85, Len: 1, Table: "0052/1/18"},                                             // 85 text, values in table 0052/1/18
				{Name: "Produktform", Pos: 86, Len: 5},                                                                                // 86-90 text
				{Name: "Produktform gültig ab", Pos: 91, Len: 6, Kind: Numeric},                                                       // 91-96 number, no decimals
				{Name: "Produktname", Pos: 97, Len: 20},                                                                               // 97-116 text
				{Name: "Art der steuerlichen Förderung", Pos: 117, Len: 1, Table: "0210.010/2/17"},                                    // 117 text, values in table 0210.010/2/17
				{Name: "Finanzierungsart", Pos: 118, Len: 1, Table: "0210.010/2/18"},                                                  // 118 text, values in table 0210.010/2/18
				{Name: "Durchführungsweg", Pos: 119, Len: 1, Table: "0210.010/2/19"},                                                  // 119 text, values in table 0210.010/2/19
				{Name: "Finanzierung der Zusage", Pos: 120, Len: 1, Table: "0210.010/2/20"},                                           // 120 text, values in table 0210.010/2/20
				{Name: "Unterstützungskasse Schlüssel", Pos: 121, Len: 4},                                                             // 121-124 text
				{Name: "Unterstützungskasse Name", Pos: 125, Len: 40},                                                                 // 125-164 text
				{Name: "Trägerunternehmen Schlüssel", Pos: 165, Len: 4},                                                               // 165-168 text
				{Name: "Trägerunternehmen Name", Pos: 169, Len: 40},                                                                   // 169-208 text
				{Name: "Kollektiv-Nr.", Pos: 209, Len: 15},                                                                            // 209-223 text
				{Name: "Fälligkeit der letzten Beitragszahlung", Pos: 224, Len: 8, Kind: Date},                                        // 224-231 date DDMMYYYY, unknown parts as 00
				{Name: "Lebenslange Beitragszahlung", Pos: 232, Len: 1, Table: "0052/1/18"},                                           // 232 text, values in table 0052/1/18
				{Name: "Summe der Zuzahlungen im aktuellen Jahr in Währungseinheiten", Pos: 233, Len: 12, Kind: Numeric, Decimals: 2}, // 233-244 number, 2 decimals
				{Name: "Erweiterter BerVersV-Schlüssel", Pos: 245, Len: 5, Kind: Numeric, Table: "anlage-100"},                        // 245-249 number, no decimals, values in table anlage-100
				{Name: "Leerstellen", Pos: 250, Len: 6, Filler: true},                                                                 // 250-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                                // 256 text
			},
		},
		// Record type 0210, part 1, line of business 070, version 1.5. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.070.htm
		{
			RecordType: "0210", LineOfBusiness: "070", Part: "1", PartPos: NoPartNumber, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.070.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                // 33-42 text
				{Name: "Vertragsstatus", Pos: 43, Len: 1, Table: "anlage-24"},                                           // 43 text, values in table anlage-24
				{Name: "Beginn", Pos: 44, Len: 8, Kind: Date},                                                           // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 52, Len: 8, Kind: Date},                                                       // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                                   // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Zahlungsweise", Pos: 68, Len: 1, Table: "anlage-14"},                                            // 68 text, values in table anlage-14
				{Name: "Hauptfälligkeit", Pos: 69, Len: 8, Kind: Date},                                                  // 69-76 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 77, Len: 3, Table: "anlage-3"},                                         // 77-79 text, values in table anlage-3
				{Name: "Beitrag in Währungseinheiten", Pos: 80, Len: 12, Kind: Numeric, Decimals: 2},                    // 80-91 number, 2 decimals
				{Name: "Abschlussprovision", Pos: 92, Len: 5, Kind: Numeric, Decimals: 2},                               // 92-96 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 97, Len: 1, Table: "0052/1/18"},           // 97 text, values in table 0052/1/18
				{Name: "Folgeprovision", Pos: 98, Len: 5, Kind: Numeric, Decimals: 2},                                   // 98-102 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 103, Len: 1, Table: "0052/1/18"},              // 103 text, values in table 0052/1/18
				{Name: "Abweichende VU-Nr.", Pos: 104, Len: 5},                                                          // 104-108 text
				{Name: "Kennzeichen zur Erläuterung der abweichenden VU-Nr.", Pos: 109, Len: 1, Table: "0210.070/1/21"}, // 109 text, values in table 0210.070/1/21
				{Name: "Restlaufzeit des Vertrages", Pos: 110, Len: 2, Kind: Numeric},                                   // 110-111 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 112, Len: 4, Kind: Numeric, Decimals: 2},                             // 112-115 number, 2 decimals
				{Name: "Produktform", Pos: 116, Len: 5},                                                                 // 116-120 text
				{Name: "Produktform gültig ab", Pos: 121, Len: 6, Kind: Numeric},                                        // 121-126 number, no decimals
				{Name: "Produktname", Pos: 127, Len: 20},                                                                // 127-146 text
				{Name: "Referenznummer", Pos: 147, Len: 7},                                                              // 147-153 text
				{Name: "Erweiterter BerVersV-Schlüssel", Pos: 154, Len: 5, Kind: Numeric, Table: "anlage-100"},          // 154-158 number, no decimals, values in table anlage-100
				{Name: "Leerstellen", Pos: 159, Len: 98, Filler: true},                                                  // 159-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 170, version 1.6. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.170.htm
		{
			RecordType: "0210", LineOfBusiness: "170", Part: "1", PartPos: 43, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.170.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                 // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                 // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                              // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                            // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                         // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                                             // 43 number, no decimals
				{Name: "Vertragsstatus", Pos: 44, Len: 1, Table: "anlage-24"},                                                    // 44 text, values in table anlage-24
				{Name: "Beginn", Pos: 45, Len: 8, Kind: Date},                                                                    // 45-52 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 53, Len: 8, Kind: Date},                                                                // 53-60 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 61, Len: 8, Kind: Date},                                                            // 61-68 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 69, Len: 3, Table: "anlage-3"},                                                  // 69-71 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 72, Len: 12, Kind: Numeric, Decimals: 2},                     // 72-83 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 84, Len: 12, Kind: Numeric, Decimals: 2},                     // 84-95 number, 2 decimals
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 96, Len: 12, Kind: Numeric},                         // 96-107 number, no decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 108, Len: 12, Kind: Numeric, Decimals: 2},                      // 108-119 number, 2 decimals
				{Name: "Branchenschlüssel / Art der allgemeinen Versicherungsbedingungen", Pos: 120, Len: 4, Table: "anlage-47"}, // 120-123 text, values in table anlage-47
				{Name: "Allgemeine Versicherungsbedingungen", Pos: 124, Len: 4, Kind: Numeric},                                   // 124-127 number, no decimals
				{Name: "Abschlussprovision", Pos: 128, Len: 5, Kind: Numeric, Decimals: 2},                                       // 128-132 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 133, Len: 1, Table: "0052/1/18"},                   // 133 text, values in table 0052/1/18
				{Name: "Folgeprovision", Pos: 134, Len: 5, Kind: Numeric, Decimals: 2},                                           // 134-138 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 139, Len: 1, Table: "0052/1/18"},                       // 139 text, values in table 0052/1/18
				{Name: "Gewinnbeteiligung / Schadenverlaufsabhängiger Rabatt", Pos: 140, Len: 1, Table: "0052/1/18"},             // 140 text, values in table 0052/1/18
				{Name: "Prämienrückgewähr", Pos: 141, Len: 1, Table: "0052/1/18"},                                                // 141 text, values in table 0052/1/18
				{Name: "Prämienstundung", Pos: 142, Len: 1, Table: "0052/1/18"},                                                  // 142 text, values in table 0052/1/18
				{Name: "Fristüberwachung", Pos: 143, Len: 1, Table: "0052/1/18"},                                                 // 143 text, values in table 0052/1/18
				{Name: "Sicherungsschein", Pos: 144, Len: 1, Table: "0052/1/18"},                                                 // 144 text, values in table 0052/1/18
				{Name: "Selbstbehalt", Pos: 145, Len: 1, Table: "0052/1/18"},                                                     // 145 text, values in table 0052/1/18
				{Name: "Höchstentschädigung", Pos: 146, Len: 1, Table: "0052/1/18"},                                              // 146 text, values in table 0052/1/18
				{Name: "Pauschalversicherung", Pos: 147, Len: 1, Table: "0052/1/18"},                                             // 147 text, values in table 0052/1/18
				{Name: "Basisjahr", Pos: 148, Len: 4, Kind: Numeric},                                                             // 148-151 number, no decimals
				{Name: "Prämienfaktor", Pos: 152, Len: 6, Kind: Numeric, Decimals: 4},                                            // 152-157 number, 4 decimals
				{Name: "Summenfaktor", Pos: 158, Len: 6, Kind: Numeric, Decimals: 4},                                             // 158-163 number, 4 decimals
				{Name: "Prämiensatz in Promille", Pos: 164, Len: 6, Kind: Numeric, Decimals: 3},                                  // 164-169 number, 3 decimals
				{Name: "Info-Feld 1", Pos: 170, Len: 20},                                                                         // 170-189 text
				{Name: "Info-Feld 2", Pos: 190, Len: 20},                                                                         // 190-209 text
				{Name: "Info-Feld 3", Pos: 210, Len: 20},                                                                         // 210-229 text
				{Name: "Vertragsdauer", Pos: 230, Len: 1, Kind: Numeric, Table: "anlage-46"},                                     // 230 number, no decimals, values in table anlage-46
				{Name: "Vertragsform", Pos: 231, Len: 1, Kind: Numeric, Table: "anlage-50"},                                      // 231 number, no decimals, values in table anlage-50
				{Name: "Restlaufzeit des Vertrages", Pos: 232, Len: 2, Kind: Numeric},                                            // 232-233 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 234, Len: 4, Kind: Numeric, Decimals: 2},                                      // 234-237 number, 2 decimals
				{Name: "Produktform", Pos: 238, Len: 5},                                                                          // 238-242 text
				{Name: "Produktform gültig ab", Pos: 243, Len: 6, Kind: Numeric},                                                 // 243-248 number, no decimals
				{Name: "Erweiterter BerVersV-Schlüssel", Pos: 249, Len: 5, Kind: Numeric, Table: "anlage-100"},                   // 249-253 number, no decimals, values in table anlage-100
				{Name: "Leerstellen", Pos: 254, Len: 3, Filler: true},                                                            // 254-256 filler, blank
			},
		},
		// Record type 0210, part 2, line of business 170, version 1.6. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.170.htm
		{
			RecordType: "0210", LineOfBusiness: "170", Part: "2", PartPos: 43, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.170.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                // 43 number, no decimals
				{Name: "Produktname", Pos: 44, Len: 20},                             // 44-63 text
				{Name: "Referenznummer", Pos: 64, Len: 7},                           // 64-70 text
				{Name: "Leerstellen", Pos: 71, Len: 186, Filler: true},              // 71-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 190, version 1.7. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.190.htm
		{
			RecordType: "0210", LineOfBusiness: "190", Part: "1", PartPos: 43, Version: "1.7",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.190.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                            // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                       // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                           // 43 number, no decimals
				{Name: "GDV-Spartenschlüssel", Pos: 44, Len: 2, Kind: Numeric},                                 // 44-45 number, no decimals
				{Name: "Art der Vermittlernummer", Pos: 46, Len: 1, Table: "0210.190/1/10"},                    // 46 text, values in table 0210.190/1/10
				{Name: "Vermittlernummer", Pos: 47, Len: 17},                                                   // 47-63 text
				{Name: "Versicherungsscheinnummer des Vermittlers", Pos: 64, Len: 17},                          // 64-80 text
				{Name: "Vertragsstatus", Pos: 81, Len: 1, Table: "anlage-24"},                                  // 81 text, values in table anlage-24
				{Name: "Beginn", Pos: 82, Len: 8, Kind: Date},                                                  // 82-89 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluß", Pos: 90, Len: 8, Kind: Date},                                               // 90-97 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 98, Len: 8, Kind: Date},                                          // 98-105 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel für Gesamtversicherungssumme", Pos: 106, Len: 3, Table: "anlage-3"},  // 106-108 text, values in table anlage-3
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 109, Len: 12, Kind: Numeric},      // 109-120 number, no decimals
				{Name: "Währungsschlüssel für Prämien", Pos: 121, Len: 3, Table: "anlage-3"},                   // 121-123 text, values in table anlage-3
				{Name: "Basisprämie in Währungseinheiten", Pos: 124, Len: 12, Kind: Numeric, Decimals: 2},      // 124-135 number, 2 decimals
				{Name: "Zuschlagsprämie in Währungseinheiten", Pos: 136, Len: 12, Kind: Numeric, Decimals: 2},  // 136-147 number, 2 decimals
				{Name: "Abschlagsprämie in Währungseinheiten", Pos: 148, Len: 12, Kind: Numeric, Decimals: 2},  // 148-159 number, 2 decimals
				{Name: "Gesamtprämie in Währungseinheiten", Pos: 160, Len: 12, Kind: Numeric, Decimals: 2},     // 160-171 number, 2 decimals
				{Name: "Abschlussprovision in %", Pos: 172, Len: 5, Kind: Numeric, Decimals: 2},                // 172-176 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 177, Len: 1, Table: "0052/1/18"}, // 177 text, values in table 0052/1/18
				{Name: "Folgeprovision in %", Pos: 178, Len: 5, Kind: Numeric, Decimals: 2},                    // 178-182 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 183, Len: 1, Table: "0052/1/18"},     // 183 text, values in table 0052/1/18
				{Name: "Pool", Pos: 184, Len: 1, Table: "0052/1/18"},                                           // 184 text, values in table 0052/1/18
				{Name: "Sicherungsschein", Pos: 185, Len: 1, Table: "0052/1/18"},                               // 185 text, values in table 0052/1/18
				{Name: "Prolongationsklausel", Pos: 186, Len: 1, Table: "0210.190/1/30"},                       // 186 text, values in table 0210.190/1/30
				{Name: "Prolongationsfrist", Pos: 187, Len: 3, Kind: Numeric},                                  // 187-189 number, no decimals
				{Name: "Abrechnung durch", Pos: 190, Len: 1, Table: "0210.190/1/32"},                           // 190 text, values in table 0210.190/1/32
				{Name: "Versicherungsteuerabführung", Pos: 191, Len: 1, Table: "0210.190/1/33"},                // 191 text, values in table 0210.190/1/33
				{Name: "Schadenabhängiger Rabatt", Pos: 192, Len: 1, Table: "0052/1/18"},                       // 192 text, values in table 0052/1/18
				{Name: "Gewinnabrechnung", Pos: 193, Len: 1, Table: "0052/1/18"},                               // 193 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 194, Len: 2, Kind: Numeric},                          // 194-195 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 196, Len: 4, Kind: Numeric, Decimals: 2},                    // 196-199 number, 2 decimals
				{Name: "Produktform", Pos: 200, Len: 5},                                                        // 200-204 text
				{Name: "Produktform gültig ab", Pos: 205, Len: 6, Kind: Numeric},                               // 205-210 number, no decimals
				{Name: "Produktname", Pos: 211, Len: 20},                                                       // 211-230 text
				{Name: "Referenznummer", Pos: 231, Len: 7},                                                     // 231-237 text
				{Name: "Erweiterter BerVersV-Schlüssel", Pos: 238, Len: 5, Kind: Numeric, Table: "anlage-100"}, // 238-242 number, no decimals, values in table anlage-100
				{Name: "Leerstellen", Pos: 243, Len: 14, Filler: true},                                         // 243-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 030, version 1.9. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.030.htm
		{
			RecordType: "0210", LineOfBusiness: "030", Part: "1", PartPos: NoPartNumber, Version: "1.9",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.030.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                            // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                       // 33-42 text
				{Name: "Vertragsstatus", Pos: 43, Len: 1, Table: "anlage-24"},                                  // 43 text, values in table anlage-24
				{Name: "Beginn", Pos: 44, Len: 8, Kind: Date},                                                  // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 52, Len: 8, Kind: Date},                                              // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                          // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Allgemeine Versicherungsbedingungen", Pos: 68, Len: 4, Kind: Numeric},                  // 68-71 number, no decimals
				{Name: "Sonderbedingungen", Pos: 72, Len: 1, Table: "0052/1/18"},                               // 72 text, values in table 0052/1/18
				{Name: "Beitragsrückgewähr", Pos: 73, Len: 1, Table: "0052/1/18"},                              // 73 text, values in table 0052/1/18
				{Name: "Dynamik", Pos: 74, Len: 1, Table: "0052/1/18"},                                         // 74 text, values in table 0052/1/18
				{Name: "Dynamik in %", Pos: 75, Len: 5, Kind: Numeric, Decimals: 3},                            // 75-79 number, 3 decimals
				{Name: "Letzte Erhöhung", Pos: 80, Len: 6, Kind: Numeric},                                      // 80-85 number, no decimals
				{Name: "Nächste Erhöhung", Pos: 86, Len: 6, Kind: Numeric},                                     // 86-91 number, no decimals
				{Name: "Beitragsregulierung", Pos: 92, Len: 1, Table: "0052/1/18"},                             // 92 text, values in table 0052/1/18
				{Name: "Währungsschlüssel", Pos: 93, Len: 3, Table: "anlage-3"},                                // 93-95 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 96, Len: 12, Kind: Numeric, Decimals: 2},   // 96-107 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 108, Len: 12, Kind: Numeric, Decimals: 2},  // 108-119 number, 2 decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 120, Len: 12, Kind: Numeric, Decimals: 2},    // 120-131 number, 2 decimals
				{Name: "Abschlussprovision", Pos: 132, Len: 5, Kind: Numeric, Decimals: 2},                     // 132-136 number, 2 decimals
				{Name: "Folgeprovision", Pos: 137, Len: 5, Kind: Numeric, Decimals: 2},                         // 137-141 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 142, Len: 1, Table: "0052/1/18"}, // 142 text, values in table 0052/1/18
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 143, Len: 1, Table: "0052/1/18"},     // 143 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 144, Len: 2, Kind: Numeric},                          // 144-145 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 146, Len: 4, Kind: Numeric, Decimals: 2},                    // 146-149 number, 2 decimals
				{Name: "Tarifbezeichnung", Pos: 150, Len: 30},                                                  // 150-179 text
				{Name: "Erhöhungsart Dynamik", Pos: 180, Len: 1, Table: "anlage-72"},                           // 180 text, values in table anlage-72
				{Name: "Referenz-Versicherungsscheinnummer", Pos: 181, Len: 17},                                // 181-197 text
				{Name: "Weitere Referenznummern", Pos: 198, Len: 1, Table: "0052/1/18"},                        // 198 text, values in table 0052/1/18
				{Name: "Produktform", Pos: 199, Len: 5},                                                        // 199-203 text
				{Name: "Produktform gültig ab", Pos: 204, Len: 6, Kind: Numeric},                               // 204-209 number, no decimals
				{Name: "Produktname", Pos: 210, Len: 20},                                                       // 210-229 text
				{Name: "Referenznummer", Pos: 230, Len: 7},                                                     // 230-236 text
				{Name: "Besondere Vereinbarungen", Pos: 237, Len: 1, Table: "0052/1/18"},                       // 237 text, values in table 0052/1/18
				{Name: "Direktanspruch", Pos: 238, Len: 1, Table: "0052/1/18"},                                 // 238 text, values in table 0052/1/18
				{Name: "Erweiterter BerVersV-Schlüssel", Pos: 239, Len: 5, Kind: Numeric, Table: "anlage-100"}, // 239-243 number, no decimals, values in table anlage-100
				{Name: "Leerstellen", Pos: 244, Len: 13, Filler: true},                                         // 244-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 140, version 1.6. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.140.htm
		{
			RecordType: "0210", LineOfBusiness: "140", Part: "1", PartPos: 256, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.140.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                            // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                       // 33-42 text
				{Name: "Vertragsstatus", Pos: 43, Len: 1, Table: "anlage-24"},                                  // 43 text, values in table anlage-24
				{Name: "Beginn", Pos: 44, Len: 8, Kind: Date},                                                  // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 52, Len: 8, Kind: Date},                                              // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                          // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 68, Len: 3, Table: "anlage-3"},                                // 68-70 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 71, Len: 12, Kind: Numeric, Decimals: 2},   // 71-82 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 83, Len: 12, Kind: Numeric, Decimals: 2},   // 83-94 number, 2 decimals
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 95, Len: 12, Kind: Numeric},       // 95-106 number, no decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 107, Len: 12, Kind: Numeric, Decimals: 2},    // 107-118 number, 2 decimals
				{Name: "Bedingungen", Pos: 119, Len: 4, Kind: Numeric},                                         // 119-122 number, no decimals
				{Name: "Abschlussprovision", Pos: 123, Len: 5, Kind: Numeric, Decimals: 2},                     // 123-127 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 128, Len: 1, Table: "0052/1/18"}, // 128 text, values in table 0052/1/18
				{Name: "Folgeprovision", Pos: 129, Len: 5, Kind: Numeric, Decimals: 2},                         // 129-133 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 134, Len: 1, Table: "0052/1/18"},     // 134 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 135, Len: 2, Kind: Numeric},                          // 135-136 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 137, Len: 4, Kind: Numeric, Decimals: 2},                    // 137-140 number, 2 decimals
				{Name: "Produktform", Pos: 141, Len: 5},                                                        // 141-145 text
				{Name: "Produktform gültig ab", Pos: 146, Len: 6, Kind: Numeric},                               // 146-151 number, no decimals
				{Name: "Produktname", Pos: 152, Len: 20},                                                       // 152-171 text
				{Name: "Bedingungsbezeichnung", Pos: 172, Len: 20},                                             // 172-191 text
				{Name: "Referenznummer", Pos: 192, Len: 7},                                                     // 192-198 text
				{Name: "Erweiterter BerVersV-Schlüssel", Pos: 199, Len: 5, Kind: Numeric, Table: "anlage-100"}, // 199-203 number, no decimals, values in table anlage-100
				{Name: "Leerstellen", Pos: 204, Len: 52, Filler: true},                                         // 204-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                         // 256 text
			},
		},
		// Record type 0210, part 1, line of business 130, version 1.8. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.130.htm
		{
			RecordType: "0210", LineOfBusiness: "130", Part: "1", PartPos: 251, Version: "1.8",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.130.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                            // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                       // 33-42 text
				{Name: "Vertragsstatus", Pos: 43, Len: 1, Table: "anlage-24"},                                  // 43 text, values in table anlage-24
				{Name: "Beginn", Pos: 44, Len: 8, Kind: Date},                                                  // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 52, Len: 8, Kind: Date},                                              // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                          // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "versicherte Gefahren", Pos: 68, Len: 10, Table: "0210.130/1/12"},                       // 68-77 text, values in table 0210.130/1/12
				{Name: "Länderkennzeichen der Risikoanschrift", Pos: 78, Len: 3, Table: "anlage-63"},           // 78-80 text, values in table anlage-63
				{Name: "Postleitzahl der Risikoanschrift", Pos: 81, Len: 6},                                    // 81-86 text
				{Name: "Risikoort", Pos: 87, Len: 25},                                                          // 87-111 text
				{Name: "Risikostraße", Pos: 112, Len: 30},                                                      // 112-141 text
				{Name: "Währungsschlüssel", Pos: 142, Len: 3, Table: "anlage-3"},                               // 142-144 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 145, Len: 12, Kind: Numeric, Decimals: 2},  // 145-156 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 157, Len: 12, Kind: Numeric, Decimals: 2},  // 157-168 number, 2 decimals
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 169, Len: 12, Kind: Numeric},      // 169-180 number, no decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 181, Len: 12, Kind: Numeric, Decimals: 2},    // 181-192 number, 2 decimals
				{Name: "Bedingungen", Pos: 193, Len: 5},                                                        // 193-197 text
				{Name: "erweiterte Neuwertversicherung", Pos: 198, Len: 1, Table: "0052/1/18"},                 // 198 text, values in table 0052/1/18
				{Name: "Sicherungsrichtlinien", Pos: 199, Len: 1},                                              // 199 text
				{Name: "Einbruch Meldeanlage", Pos: 200, Len: 1, Table: "0052/1/18"},                           // 200 text, values in table 0052/1/18
				{Name: "Risikokennziffer", Pos: 201, Len: 5, Table: "anlage-11"},                               // 201-205 text, values in table anlage-11
				{Name: "Anzahl Monate unbewohnt", Pos: 206, Len: 2, Kind: Numeric},                             // 206-207 number, no decimals
				{Name: "Wohnfläche qm", Pos: 208, Len: 5, Kind: Numeric},                                       // 208-212 number, no decimals
				{Name: "Tarifzone", Pos: 213, Len: 1},                                                          // 213 text
				{Name: "Bauartklasse", Pos: 214, Len: 1, Table: "anlage-12"},                                   // 214 text, values in table anlage-12
				{Name: "Gefahrenerhöhung", Pos: 215, Len: 1, Table: "0210.130/1/31"},                           // 215 text, values in table 0210.130/1/31
				{Name: "Einschluss Vandalismus", Pos: 216, Len: 1, Table: "0052/1/18"},                         // 216 text, values in table 0052/1/18
				{Name: "Untervers.-Verzicht", Pos: 217, Len: 1, Table: "0052/1/18"},                            // 217 text, values in table 0052/1/18
				{Name: "Abschlussprovision", Pos: 218, Len: 5, Kind: Numeric, Decimals: 2},                     // 218-222 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 223, Len: 1, Table: "0052/1/18"}, // 223 text, values in table 0052/1/18
				{Name: "Folgeprovision", Pos: 224, Len: 5, Kind: Numeric, Decimals: 2},                         // 224-228 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 229, Len: 1, Table: "0052/1/18"},     // 229 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 230, Len: 2, Kind: Numeric},                          // 230-231 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 232, Len: 4, Kind: Numeric, Decimals: 2},                    // 232-235 number, 2 decimals
				{Name: "Produktform", Pos: 236, Len: 5},                                                        // 236-240 text
				{Name: "Produktform gültig ab", Pos: 241, Len: 6, Kind: Numeric},                               // 241-246 number, no decimals
				{Name: "Leerstellen", Pos: 247, Len: 4, Filler: true},                                          // 247-250 filler, blank
				{Name: "Satznummer", Pos: 251, Len: 1},                                                         // 251 text
				{Name: "Objektnummer", Pos: 252, Len: 5, Kind: Numeric},                                        // 252-256 number, no decimals
			},
		},
		// Record type 0210, part 2, line of business 130, version 1.8. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.130.htm
		{
			RecordType: "0210", LineOfBusiness: "130", Part: "2", PartPos: 251, Version: "1.8",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.130.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                              // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                              // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                           // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                        // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                         // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                      // 33-42 text
				{Name: "Produktname", Pos: 43, Len: 20},                                                       // 43-62 text
				{Name: "Referenznummer", Pos: 63, Len: 7},                                                     // 63-69 text
				{Name: "Ständig bewohnt", Pos: 70, Len: 1, Table: "0052/1/18"},                                // 70 text, values in table 0052/1/18
				{Name: "Erweiterter BerVersV-Schlüssel", Pos: 71, Len: 5, Kind: Numeric, Table: "anlage-100"}, // 71-75 number, no decimals, values in table anlage-100
				{Name: "Leerstellen", Pos: 76, Len: 175, Filler: true},                                        // 76-250 filler, blank
				{Name: "Satznummer", Pos: 251, Len: 1},                                                        // 251 text
				{Name: "Objektnummer", Pos: 252, Len: 5, Kind: Numeric},                                       // 252-256 number, no decimals
			},
		},
		// Record type 0210, part 1, line of business 510, version 1.4. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.510.htm
		{
			RecordType: "0210", LineOfBusiness: "510", Part: "1", PartPos: NoPartNumber, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0210.510.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                             // 33-42 text
				{Name: "Vertragsstatus", Pos: 43, Len: 1, Table: "anlage-24"},                        // 43 text, values in table anlage-24
				{Name: "Beginn", Pos: 44, Len: 8, Kind: Date},                                        // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 52, Len: 8, Kind: Date},                                    // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Zahlungsweise", Pos: 68, Len: 1, Table: "anlage-14"},                         // 68 text, values in table anlage-14
				{Name: "Hauptfälligkeit", Pos: 69, Len: 8, Kind: Date},                               // 69-76 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 77, Len: 3, Table: "anlage-3"},                      // 77-79 text, values in table anlage-3
				{Name: "Beitrag in Währungseinheiten", Pos: 80, Len: 12, Kind: Numeric, Decimals: 2}, // 80-91 number, 2 decimals
				// Supplement S8 at position 92 (release 2005, 2007): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Abschlussprovision", Pos: 92, Len: 5, Kind: Numeric, Decimals: 2},                     // 92-96 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 97, Len: 1, Table: "0052/1/18"}, // 97 text, values in table 0052/1/18
				// Supplement S8 at position 98 (release 2005, 2007): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgeprovision", Pos: 98, Len: 5, Kind: Numeric, Decimals: 2},                      // 98-102 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 103, Len: 1, Table: "0052/1/18"}, // 103 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 104, Len: 2, Kind: Numeric},                      // 104-105 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 106, Len: 4, Kind: Numeric, Decimals: 2},                // 106-109 number, 2 decimals
				{Name: "Produktform", Pos: 110, Len: 5},                                                    // 110-114 text
				{Name: "Produktform gültig ab", Pos: 115, Len: 6, Kind: Numeric},                           // 115-120 number, no decimals
				{Name: "Produktname", Pos: 121, Len: 20},                                                   // 121-140 text
				{Name: "Referenznummer", Pos: 141, Len: 7},                                                 // 141-147 text
				{Name: "Leerstellen", Pos: 148, Len: 109, Filler: true},                                    // 148-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 580, version 1.2. Described in the releases 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0210.580.htm
		{
			RecordType: "0210", LineOfBusiness: "580", Part: "1", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0210.580.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                               // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                               // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},                              // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                                     // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                       // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                           // 43 number, no decimals
				{Name: "Vertragsart / -zustand", Pos: 44, Len: 1, Table: "0210.580/1/9"},       // 44 text, values in table 0210.580/1/9
				{Name: "Währungsschlüssel", Pos: 45, Len: 3, Table: "anlage-3"},                // 45-47 text, values in table anlage-3
				{Name: "Tarifkurzbezeichnung", Pos: 48, Len: 4},                                // 48-51 text
				{Name: "Tarifbezeichnung", Pos: 52, Len: 30},                                   // 52-81 text
				{Name: "Leerstellen", Pos: 82, Len: 2, Kind: Numeric},                          // 82-83 number, no decimals
				{Name: "Teil-Bausparsumme", Pos: 84, Len: 12, Kind: Numeric, Decimals: 2},      // 84-95 number, 2 decimals
				{Name: "Steuerlicher Vertragsbeginn", Pos: 96, Len: 8, Kind: Date},             // 96-103 date DDMMYYYY, unknown parts as 00
				{Name: "Technischer Vertragsbeginn", Pos: 104, Len: 8, Kind: Date},             // 104-111 date DDMMYYYY, unknown parts as 00
				{Name: "Zugangsgrund", Pos: 112, Len: 1, Table: "0210.580/1/17"},               // 112 text, values in table 0210.580/1/17
				{Name: "Vertragsauflösung", Pos: 113, Len: 8, Kind: Date},                      // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Auflösungsgrund", Pos: 121, Len: 2},                                    // 121-122 text
				{Name: "Brutto/Netto", Pos: 123, Len: 1},                                       // 123 text
				{Name: "Abschlussgebühr", Pos: 124, Len: 8, Kind: Numeric, Decimals: 2},        // 124-131 number, 2 decimals
				{Name: "offene Abschlussgebühr", Pos: 132, Len: 8, Kind: Numeric, Decimals: 2}, // 132-139 number, 2 decimals
				{Name: "Kontostand", Pos: 140, Len: 12, Kind: Numeric, Decimals: 2},            // 140-151 number, 2 decimals
				{Name: "Vorzeichen Kontostand", Pos: 152, Len: 1, Table: "0210.580/1/24"},      // 152 text, values in table 0210.580/1/24
				{Name: "Sparzins", Pos: 153, Len: 5, Kind: Numeric, Decimals: 3},               // 153-157 number, 3 decimals
				{Name: "Dahrlehenszins", Pos: 158, Len: 5, Kind: Numeric, Decimals: 3},         // 158-162 number, 3 decimals
				{Name: "Mindestsparzeit", Pos: 163, Len: 3, Kind: Numeric},                     // 163-165 number, no decimals
				{Name: "Mindestbewertungszahl", Pos: 166, Len: 7, Kind: Numeric, Decimals: 4},  // 166-172 number, 4 decimals
				{Name: "Mindestansparung", Pos: 173, Len: 5, Kind: Numeric, Decimals: 2},       // 173-177 number, 2 decimals
				{Name: "Finanzierung", Pos: 178, Len: 1, Table: "0210.580/1/30"},               // 178 text, values in table 0210.580/1/30
				{Name: "Bewertungszahl-Faktor", Pos: 179, Len: 5, Kind: Numeric, Decimals: 4},  // 179-183 number, 4 decimals
				{Name: "LEV-Betrag", Pos: 184, Len: 9, Kind: Numeric, Decimals: 2},             // 184-192 number, 2 decimals
				{Name: "LEV-Turnus", Pos: 193, Len: 1, Table: "anlage-14"},                     // 193 text, values in table anlage-14
				{Name: "Zins-Bonus", Pos: 194, Len: 6, Kind: Numeric, Decimals: 3},             // 194-199 number, 3 decimals
				{Name: "VL 23-Aufgelaufen", Pos: 200, Len: 7, Kind: Numeric, Decimals: 2},      // 200-206 number, 2 decimals
				{Name: "VL 30-Aufgelaufen", Pos: 207, Len: 7, Kind: Numeric, Decimals: 2},      // 207-213 number, 2 decimals
				{Name: "VL 33-Aufgelaufen", Pos: 214, Len: 7, Kind: Numeric, Decimals: 2},      // 214-220 number, 2 decimals
				{Name: "VL 10-Aufgelaufen", Pos: 221, Len: 7, Kind: Numeric, Decimals: 2},      // 221-227 number, 2 decimals
				{Name: "VL 40-Aufgelaufen", Pos: 228, Len: 7, Kind: Numeric, Decimals: 2},      // 228-234 number, 2 decimals
				{Name: "VL Laufendes Jahr", Pos: 235, Len: 7, Kind: Numeric, Decimals: 2},      // 235-241 number, 2 decimals
				{Name: "Bausparsumme", Pos: 242, Len: 12, Kind: Numeric, Decimals: 2},          // 242-253 number, 2 decimals
				{Name: "Leerstellen", Pos: 254, Len: 3, Filler: true},                          // 254-256 filler, blank
			},
		},
		// Record type 0210, part 2, line of business 580, version 1.2. Described in the releases 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0210.580.htm
		{
			RecordType: "0210", LineOfBusiness: "580", Part: "2", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0210.580.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},                           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},                        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                 // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                     // 43 number, no decimals
				{Name: "VL 40-Aufgelaufen", Pos: 44, Len: 7, Kind: Numeric, Decimals: 2}, // 44-50 number, 2 decimals
				{Name: "VL Laufendes Jahr", Pos: 51, Len: 7, Kind: Numeric, Decimals: 2}, // 51-57 number, 2 decimals
				{Name: "Datum Letzte Buchung", Pos: 58, Len: 8, Kind: Date},              // 58-65 date DDMMYYYY, unknown parts as 00
				{Name: "Datum Letzte Einzahlung", Pos: 66, Len: 8, Kind: Date},           // 66-73 date DDMMYYYY, unknown parts as 00
				{Name: "Gültige ABB von", Pos: 74, Len: 8, Kind: Date},                   // 74-81 date DDMMYYYY, unknown parts as 00
				{Name: "Gültige ABB bis", Pos: 82, Len: 8, Kind: Date},                   // 82-89 date DDMMYYYY, unknown parts as 00
				{Name: "Dauerzulagenantrag", Pos: 90, Len: 1, Table: "0052/1/18"},        // 90 text, values in table 0052/1/18
				{Name: "Anzahl der Kinder", Pos: 91, Len: 2, Kind: Numeric},              // 91-92 number, no decimals
				{Name: "Leerstellen", Pos: 93, Len: 164, Filler: true},                   // 93-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 550, version 1.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0210.550.htm
		{
			RecordType: "0210", LineOfBusiness: "550", Part: "1", PartPos: 43, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0210.550.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                               // 1-4 number, no decimals
				{Name: "KAG-Nummer", Pos: 5, Len: 5},                                                           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                            // 11-13 number, no decimals, values in table anlage-1
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                                                     // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                       // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                           // 43 number, no decimals
				{Name: "Programm / Variante", Pos: 44, Len: 20},                                                // 44-63 text
				{Name: "Gruppierungskennzeichen", Pos: 64, Len: 4, Kind: Numeric},                              // 64-67 number, no decimals
				{Name: "Depotnummer", Pos: 68, Len: 17},                                                        // 68-84 text
				{Name: "Kennzeichen Vertragsentstehung", Pos: 85, Len: 1, Table: "0210.550/1/12"},              // 85 text, values in table 0210.550/1/12
				{Name: "Beitragsdepot", Pos: 86, Len: 1, Table: "0052/1/18"},                                   // 86 text, values in table 0052/1/18
				{Name: "Verkürzte Beitragszahlungsdauer", Pos: 87, Len: 2, Kind: Numeric},                      // 87-88 number, no decimals
				{Name: "Besonderer Verwendungszweck", Pos: 89, Len: 1, Table: "0210.550/1/15"},                 // 89 text, values in table 0210.550/1/15
				{Name: "Vertragsform", Pos: 90, Len: 1, Kind: Numeric, Table: "0210.550/1/16"},                 // 90 number, no decimals, values in table 0210.550/1/16
				{Name: "Gruppenart", Pos: 91, Len: 40},                                                         // 91-130 text
				{Name: "Verpfändung", Pos: 131, Len: 1, Table: "0052/1/18"},                                    // 131 text, values in table 0052/1/18
				{Name: "Sparziel", Pos: 132, Len: 12, Kind: Numeric, Decimals: 2},                              // 132-143 number, 2 decimals
				{Name: "Währungsschlüssel für Sparziel", Pos: 144, Len: 3, Table: "anlage-3"},                  // 144-146 text, values in table anlage-3
				{Name: "Datum erste Einzahlung", Pos: 147, Len: 8, Kind: Date},                                 // 147-154 date DDMMYYYY, unknown parts as 00
				{Name: "Datum letzte Einzahlung", Pos: 155, Len: 8, Kind: Date},                                // 155-162 date DDMMYYYY, unknown parts as 00
				{Name: "Dynamik Einzahlungen", Pos: 163, Len: 5, Kind: Numeric, Decimals: 2},                   // 163-167 number, 2 decimals
				{Name: "Abschlusprovision", Pos: 168, Len: 6, Kind: Numeric, Decimals: 3},                      // 168-173 number, 3 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 174, Len: 1, Table: "0052/1/18"}, // 174 text, values in table 0052/1/18
				// Supplement S8 at position 175 (release 2005): decimals set to 3: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Bestandspflegeprovision", Pos: 175, Len: 6, Kind: Numeric, Decimals: 3},           // 175-180 number, 3 decimals
				{Name: "Kennzeichen für abweichende Bestandspflegeprovision", Pos: 181, Len: 1},           // 181 text
				{Name: "Datum Dynamisierung Einzahlungen", Pos: 182, Len: 8, Kind: Date},                  // 182-189 date DDMMYYYY, unknown parts as 00
				{Name: "Mindestguthaben für Ausschüttung", Pos: 190, Len: 12, Kind: Numeric, Decimals: 2}, // 190-201 number, 2 decimals
				{Name: "Währungsschlüssel für Mindestguthaben", Pos: 202, Len: 3, Table: "anlage-3"},      // 202-204 text, values in table anlage-3
				{Name: "Dynamik Ausschüttungen", Pos: 205, Len: 5, Kind: Numeric, Decimals: 2},            // 205-209 number, 2 decimals
				{Name: "Datum Dynamisierung Ausschüttungen", Pos: 210, Len: 8, Kind: Date},                // 210-217 date DDMMYYYY, unknown parts as 00
				{Name: "Datum erste Ausschüttung", Pos: 218, Len: 8, Kind: Date},                          // 218-225 date DDMMYYYY, unknown parts as 00
				{Name: "Datum letzte Ausschüttung", Pos: 226, Len: 8, Kind: Date},                         // 226-233 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 234, Len: 23, Filler: true},                                    // 234-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 050, version 2.6. Described in the releases 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0210.050.htm
		{
			RecordType: "0210", LineOfBusiness: "050", Part: "1", PartPos: 256, Version: "2.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0210.050.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                               // 33-42 text
				{Name: "Wagniskennziffer", Pos: 43, Len: 3, Kind: Numeric, Table: "anlage-110"},                        // 43-45 number, no decimals, values in table anlage-110
				{Name: "Stärke", Pos: 46, Len: 4, Kind: Numeric, Decimals: 1},                                          // 46-49 number, 1 decimals
				{Name: "Herstellername", Pos: 50, Len: 15},                                                             // 50-64 text
				{Name: "Modellname", Pos: 65, Len: 25},                                                                 // 65-89 text
				{Name: "Hersteller-Schlüssel-Nr.", Pos: 90, Len: 4},                                                    // 90-93 text
				{Name: "Typschlüssel-Nr.", Pos: 94, Len: 3},                                                            // 94-96 text
				{Name: "Fahrzeugidentifizierungsnummer", Pos: 97, Len: 17},                                             // 97-113 text
				{Name: "Amtliches Kennzeichen", Pos: 114, Len: 12},                                                     // 114-125 text
				{Name: "Erstzulassung", Pos: 126, Len: 8, Kind: Date},                                                  // 126-133 date DDMMYYYY, unknown parts as 00
				{Name: "Neupreis in Währungseinheiten", Pos: 134, Len: 7, Kind: Numeric},                               // 134-140 number, no decimals
				{Name: "Mehrwert in Währungseinheiten", Pos: 141, Len: 6, Kind: Numeric},                               // 141-146 number, no decimals
				{Name: "Kennung für ABS-Rabatt", Pos: 147, Len: 1, Table: "0052/1/18"},                                 // 147 text, values in table 0052/1/18
				{Name: "Flottenkennzeichen", Pos: 148, Len: 1, Table: "0052/1/18"},                                     // 148 text, values in table 0052/1/18
				{Name: "Währungsschlüssel", Pos: 149, Len: 3, Table: "anlage-3"},                                       // 149-151 text, values in table anlage-3
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 152, Len: 12, Kind: Numeric, Decimals: 2},            // 152-163 number, 2 decimals
				{Name: "Sicherungsschein", Pos: 164, Len: 1, Table: "0210.050/1/23"},                                   // 164 text, values in table 0210.050/1/23
				{Name: "Sonderbedingungen / Klauseln", Pos: 165, Len: 1, Table: "0052/1/18"},                           // 165 text, values in table 0052/1/18
				{Name: "Sicherungseinrichtung", Pos: 166, Len: 1, Table: "0052/1/18"},                                  // 166 text, values in table 0052/1/18
				{Name: "Klartext Sicherungseinrichtung", Pos: 167, Len: 30},                                            // 167-196 text
				{Name: "Schlüssel Sicherungseinrichtung", Pos: 197, Len: 3},                                            // 197-199 text
				{Name: "Baustein-Gesamtbeitrag 1 in Währungseinheiten", Pos: 200, Len: 12, Kind: Numeric, Decimals: 2}, // 200-211 number, 2 decimals
				{Name: "Baustein-Gesamtbeitrag 2 in Währungseinheiten", Pos: 212, Len: 12, Kind: Numeric, Decimals: 2}, // 212-223 number, 2 decimals
				{Name: "Referenznummer", Pos: 224, Len: 7},                                                             // 224-230 text
				{Name: "Lfd. Nummer", Pos: 231, Len: 4},                                                                // 231-234 text
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 235, Len: 17},                                   // 235-251 text
				{Name: "Saisonkennzeichen", Pos: 252, Len: 4},                                                          // 252-255 text
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                  // 256 number, no decimals
			},
		},
		// Record type 0210, part 2, line of business 050, version 2.6. Described in the releases 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0210.050.htm
		{
			RecordType: "0210", LineOfBusiness: "050", Part: "2", PartPos: 256, Version: "2.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0210.050.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                  // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                               // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                  // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                               // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                            // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                             // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                          // 33-42 text
				{Name: "Produktform", Pos: 43, Len: 5},                                                            // 43-47 text
				{Name: "Produktform gültig ab", Pos: 48, Len: 6, Kind: Numeric},                                   // 48-53 number, no decimals
				{Name: "Fahrzeugart", Pos: 54, Len: 30},                                                           // 54-83 text
				{Name: "Art des amtlichen Kennzeichens", Pos: 84, Len: 2, Table: "0210.050/2/11"},                 // 84-85 text, values in table 0210.050/2/11
				{Name: "Land des amtl. Kennzeichens", Pos: 86, Len: 3},                                            // 86-88 text
				{Name: "Baujahr", Pos: 89, Len: 8, Kind: Date},                                                    // 89-96 date DDMMYYYY, unknown parts as 00
				{Name: "Erste Zulassung auf den VN", Pos: 97, Len: 8, Kind: Date},                                 // 97-104 date DDMMYYYY, unknown parts as 00
				{Name: "Art der Zulassung beim Vorbesitzer", Pos: 105, Len: 2, Table: "0210.050/2/15"},            // 105-106 text, values in table 0210.050/2/15
				{Name: "Anzahl der Vorbesitzer", Pos: 107, Len: 2, Kind: Numeric},                                 // 107-108 number, no decimals
				{Name: "Kaufpreis", Pos: 109, Len: 12, Kind: Numeric, Decimals: 2},                                // 109-120 number, 2 decimals
				{Name: "Mehrwertgrund", Pos: 121, Len: 30},                                                        // 121-150 text
				{Name: "Lfd. Personennummer des Sicherungsgläubigers", Pos: 151, Len: 6, Kind: Numeric},           // 151-156 number, no decimals
				{Name: "Jährliche Fahrleistung", Pos: 157, Len: 6, Kind: Numeric},                                 // 157-162 number, no decimals
				{Name: "Garage", Pos: 163, Len: 2, Table: "0210.050/2/21"},                                        // 163-164 text, values in table 0210.050/2/21
				{Name: "Nutzungsart", Pos: 165, Len: 2, Table: "0210.050/2/22"},                                   // 165-166 text, values in table 0210.050/2/22
				{Name: "Eigentumsverhältnis (Fahrzeug)", Pos: 167, Len: 1, Table: "0210.050/2/23"},                // 167 text, values in table 0210.050/2/23
				{Name: "Wohneigentum", Pos: 168, Len: 1, Table: "0210.050/2/24"},                                  // 168 text, values in table 0210.050/2/24
				{Name: "Produktname", Pos: 169, Len: 20},                                                          // 169-188 text
				{Name: "Kreisgemeindeschlüssel", Pos: 189, Len: 5, Kind: Numeric},                                 // 189-193 number, no decimals
				{Name: "Kreisgemeindeschlüssel Zusatzinformation", Pos: 194, Len: 1, Kind: Numeric},               // 194 number, no decimals
				{Name: "Beginn Versicherungsschutz", Pos: 195, Len: 8, Kind: Date},                                // 195-202 date DDMMYYYY, unknown parts as 00
				{Name: "Endedatum des Versicherungsschutzes bei roten Kennzeichen", Pos: 203, Len: 8, Kind: Date}, // 203-210 date DDMMYYYY, unknown parts as 00
				{Name: "Gültigkeitsdauer in Tagen bei Kurzzeitkennzeichen", Pos: 211, Len: 2, Kind: Numeric},      // 211-212 number, no decimals
				{Name: "eVB-Nummer", Pos: 213, Len: 7},                                                            // 213-219 text
				{Name: "Aufbauart", Pos: 220, Len: 2, Kind: Numeric, Table: "0210.050/2/32"},                      // 220-221 number, no decimals, values in table 0210.050/2/32
				{Name: "Gefahrgut", Pos: 222, Len: 1, Kind: Numeric, Table: "0210.050/2/33"},                      // 222 number, no decimals, values in table 0210.050/2/33
				{Name: "Gesamtmasse", Pos: 223, Len: 6, Kind: Numeric},                                            // 223-228 number, no decimals
				{Name: "Stärkeeinheit", Pos: 229, Len: 1, Kind: Numeric, Table: "0210.050/2/35"},                  // 229 number, no decimals, values in table 0210.050/2/35
				{Name: "Wechselkennzeichen W-AKZ", Pos: 230, Len: 1, Table: "0052/1/18"},                          // 230 text, values in table 0052/1/18
				{Name: "Rolle W-AKZ", Pos: 231, Len: 2, Table: "0210.050/2/37"},                                   // 231-232 text, values in table 0210.050/2/37
				{Name: "Leerstellen", Pos: 233, Len: 23, Filler: true},                                            // 233-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                             // 256 number, no decimals
			},
		},
		// Record type 0210, part 1, fallback layout of the lines of business, version 1.4. Described in the releases 2005, 2007, 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.000.htm
		{
			RecordType: "0210", LineOfBusiness: Fallback, Part: "1", PartPos: 43, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.000.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                      // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                         // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},      // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                   // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                 // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                     // 43 number, no decimals
				{Name: "Erweiterter BerVersV-Schlüssel", Pos: 44, Len: 5, Kind: Numeric}, // 44-48 number, no decimals
				{Name: "Spartenbezeichnung", Pos: 49, Len: 30},                           // 49-78 text
				{Name: "Vertragsstatus", Pos: 79, Len: 1, Table: "anlage-24"},            // 79 text, values in table anlage-24
				{Name: "Beginn", Pos: 80, Len: 8, Kind: Date},                            // 80-87 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluß", Pos: 88, Len: 8, Kind: Date},                         // 88-95 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 96, Len: 8, Kind: Date},                    // 96-103 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 104, Len: 3, Table: "anlage-3"},         // 104-106 text, values in table anlage-3
				// Supplement S8 at position 107 (release 2005): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Versicherte Summe 1 in Währungseinheiten", Pos: 107, Len: 12, Kind: Numeric}, // 107-118 number, no decimals
				{Name: "Art der versicherten Summe 1", Pos: 119, Len: 20},                            // 119-138 text
				// Supplement S8 at position 139 (release 2005): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Versicherte Summe 2 in Währungseinheiten", Pos: 139, Len: 12, Kind: Numeric}, // 139-150 number, no decimals
				{Name: "Art der versicherten Summe 2", Pos: 151, Len: 20},                            // 151-170 text
				// Supplement S8 at position 171 (release 2005): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Versicherte Summe 3 in Währungseinheiten", Pos: 171, Len: 12, Kind: Numeric},           // 171-182 number, no decimals
				{Name: "Art der versicherten Summe 3", Pos: 183, Len: 20},                                      // 183-202 text
				{Name: "Mindestprämie in Währungseinheiten", Pos: 203, Len: 12, Kind: Numeric, Decimals: 2},    // 203-214 number, 2 decimals
				{Name: "Gesamtprämie in Währungseinheiten", Pos: 215, Len: 12, Kind: Numeric, Decimals: 2},     // 215-226 number, 2 decimals
				{Name: "Abschlussprovision in %", Pos: 227, Len: 5, Kind: Numeric, Decimals: 2},                // 227-231 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 232, Len: 1, Table: "0052/1/18"}, // 232 text, values in table 0052/1/18
				// Supplement S8 at position 233 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgeprovision in %", Pos: 233, Len: 5, Kind: Numeric, Decimals: 2},                // 233-237 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 238, Len: 1, Table: "0052/1/18"}, // 238 text, values in table 0052/1/18
				{Name: "Selbstbehalt", Pos: 239, Len: 1, Table: "0052/1/18"},                               // 239 text, values in table 0052/1/18
				{Name: "Pool", Pos: 240, Len: 1, Table: "0052/1/18"},                                       // 240 text, values in table 0052/1/18
				{Name: "Sicherungsschein", Pos: 241, Len: 1, Table: "0052/1/18"},                           // 241 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 242, Len: 2, Kind: Numeric},                      // 242-243 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 244, Len: 4, Kind: Numeric, Decimals: 2},                // 244-247 number, 2 decimals
				{Name: "Leerstellen", Pos: 248, Len: 9, Filler: true},                                      // 248-256 filler, blank
			},
		},
		// Record type 0210, part 2, fallback layout of the lines of business, version 1.4. Described in the releases 2005, 2007, 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.000.htm
		{
			RecordType: "0210", LineOfBusiness: Fallback, Part: "2", PartPos: 43, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.000.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},            // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                       // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                           // 43 number, no decimals
				{Name: "Risikobeschreibung 1", Pos: 44, Len: 30},                               // 44-73 text
				{Name: "Risikobeschreibung 2", Pos: 74, Len: 30},                               // 74-103 text
				{Name: "Risikobeschreibung 3", Pos: 104, Len: 30},                              // 104-133 text
				{Name: "Fristüberwachungsgrund", Pos: 134, Len: 20},                            // 134-153 text
				{Name: "Datum zum Fristüberwachungsgrund", Pos: 154, Len: 8, Kind: Date},       // 154-161 date DDMMYYYY, unknown parts as 00
				{Name: "Zeitraum zum Fristüberwachungsgrund", Pos: 162, Len: 3, Kind: Numeric}, // 162-164 number, no decimals
				{Name: "Info-Feld zum Fristüberwachungsgrund", Pos: 165, Len: 20},              // 165-184 text
				{Name: "Produktform", Pos: 185, Len: 5},                                        // 185-189 text
				{Name: "Produktform gültig ab", Pos: 190, Len: 6, Kind: Numeric},               // 190-195 number, no decimals
				{Name: "Produktname", Pos: 196, Len: 20},                                       // 196-215 text
				{Name: "Referenznummer", Pos: 216, Len: 7},                                     // 216-222 text
				{Name: "Leerstellen", Pos: 223, Len: 34, Filler: true},                         // 223-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 080, version 1.4. Described in the releases 2005, 2007, 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.080.htm
		{
			RecordType: "0210", LineOfBusiness: "080", Part: "1", PartPos: 43, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.080.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                             // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                          // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                             // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                          // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                       // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                        // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                     // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                         // 43 number, no decimals
				{Name: "Vertragsstatus", Pos: 44, Len: 1, Table: "anlage-24"},                                // 44 text, values in table anlage-24
				{Name: "Beginn", Pos: 45, Len: 8, Kind: Date},                                                // 45-52 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 53, Len: 8, Kind: Date},                                            // 53-60 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 61, Len: 8, Kind: Date},                                        // 61-68 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 69, Len: 3, Table: "anlage-3"},                              // 69-71 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 72, Len: 12, Kind: Numeric, Decimals: 2}, // 72-83 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 84, Len: 12, Kind: Numeric, Decimals: 2}, // 84-95 number, 2 decimals
				// Supplement S8 at position 96 (release 2005): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 96, Len: 12, Kind: Numeric},       // 96-107 number, no decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 108, Len: 12, Kind: Numeric, Decimals: 2},    // 108-119 number, 2 decimals
				{Name: "Allgemeine Versicherungsbedingungen", Pos: 120, Len: 4, Kind: Numeric},                 // 120-123 number, no decimals
				{Name: "Abschlussprovision", Pos: 124, Len: 5, Kind: Numeric, Decimals: 2},                     // 124-128 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 129, Len: 1, Table: "0052/1/18"}, // 129 text, values in table 0052/1/18
				// Supplement S8 at position 130 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgeprovision", Pos: 130, Len: 5, Kind: Numeric, Decimals: 2},                      // 130-134 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 135, Len: 1, Table: "0052/1/18"},  // 135 text, values in table 0052/1/18
				{Name: "Jahr letzte Prämienrückgewähr", Pos: 136, Len: 4, Kind: Numeric},                    // 136-139 number, no decimals
				{Name: "Fristüberwachung-Grund 1", Pos: 140, Len: 2, Table: "anlage-40"},                    // 140-141 text, values in table anlage-40
				{Name: "Datum 1", Pos: 142, Len: 8, Kind: Date},                                             // 142-149 date DDMMYYYY, unknown parts as 00
				{Name: "Zeitraum 1", Pos: 150, Len: 3, Kind: Numeric},                                       // 150-152 number, no decimals
				{Name: "Fristüberwachung-Grund 2", Pos: 153, Len: 2, Table: "anlage-40"},                    // 153-154 text, values in table anlage-40
				{Name: "Datum 2", Pos: 155, Len: 8, Kind: Date},                                             // 155-162 date DDMMYYYY, unknown parts as 00
				{Name: "Zeitraum 2", Pos: 163, Len: 3, Kind: Numeric},                                       // 163-165 number, no decimals
				{Name: "Fristüberwachung-Grund 3", Pos: 166, Len: 2, Table: "anlage-40"},                    // 166-167 text, values in table anlage-40
				{Name: "Datum 3", Pos: 168, Len: 8, Kind: Date},                                             // 168-175 date DDMMYYYY, unknown parts as 00
				{Name: "Zeitraum 3", Pos: 176, Len: 3, Kind: Numeric},                                       // 176-178 number, no decimals
				{Name: "Fristüberwachung-Grund 4", Pos: 179, Len: 2, Table: "anlage-40"},                    // 179-180 text, values in table anlage-40
				{Name: "Datum 4", Pos: 181, Len: 8, Kind: Date},                                             // 181-188 date DDMMYYYY, unknown parts as 00
				{Name: "Zeitraum 4", Pos: 189, Len: 3, Kind: Numeric},                                       // 189-191 number, no decimals
				{Name: "Sicherungsschein", Pos: 192, Len: 1, Table: "0052/1/18"},                            // 192 text, values in table 0052/1/18
				{Name: "Selbstbehalt", Pos: 193, Len: 1, Table: "0052/1/18"},                                // 193 text, values in table 0052/1/18
				{Name: "Höchstentschädigungssumme", Pos: 194, Len: 1, Table: "0052/1/18"},                   // 194 text, values in table 0052/1/18
				{Name: "Kennzeichen Klein-BU", Pos: 195, Len: 1, Table: "0210.080/1/39"},                    // 195 text, values in table 0210.080/1/39
				{Name: "Pauschaldeklaration", Pos: 196, Len: 1, Table: "0052/1/18"},                         // 196 text, values in table 0052/1/18
				{Name: "Erhöhte Entschädigungsgrenzen", Pos: 197, Len: 1, Table: "0052/1/18"},               // 197 text, values in table 0052/1/18
				{Name: "Vandalismus", Pos: 198, Len: 1, Table: "0052/1/18"},                                 // 198 text, values in table 0052/1/18
				{Name: "Betriebsprämiensatz", Pos: 199, Len: 6, Kind: Numeric, Decimals: 3},                 // 199-204 number, 3 decimals
				{Name: "Statistisches Hauptkonto / Risikokennziffer", Pos: 205, Len: 4, Table: "anlage-38"}, // 205-208 text, values in table anlage-38
				{Name: "Info-Feld", Pos: 209, Len: 40},                                                      // 209-248 text
				{Name: "Restlaufzeit des Vertrages", Pos: 249, Len: 2, Kind: Numeric},                       // 249-250 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 251, Len: 4, Kind: Numeric, Decimals: 2},                 // 251-254 number, 2 decimals
				{Name: "Leerstellen", Pos: 255, Len: 2, Filler: true},                                       // 255-256 filler, blank
			},
		},
		// Record type 0210, part 2, line of business 080, version 1.4. Described in the releases 2005, 2007, 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.080.htm
		{
			RecordType: "0210", LineOfBusiness: "080", Part: "2", PartPos: 43, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.080.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                // 43 number, no decimals
				{Name: "Produktform", Pos: 44, Len: 5},                              // 44-48 text
				{Name: "Produktform gültig ab", Pos: 49, Len: 6, Kind: Numeric},     // 49-54 number, no decimals
				{Name: "Produktname", Pos: 55, Len: 20},                             // 55-74 text
				{Name: "Referenznummer", Pos: 75, Len: 7},                           // 75-81 text
				{Name: "Leerstellen", Pos: 82, Len: 175, Filler: true},              // 82-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 110, version 1.5. Described in the releases 2005, 2007, 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.110.htm
		{
			RecordType: "0210", LineOfBusiness: "110", Part: "1", PartPos: NoPartNumber, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.110.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                             // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                          // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                             // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                          // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                       // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                        // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                     // 33-42 text
				{Name: "Vertragsstatus", Pos: 43, Len: 1, Table: "anlage-24"},                                // 43 text, values in table anlage-24
				{Name: "Beginn", Pos: 44, Len: 8, Kind: Date},                                                // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 52, Len: 8, Kind: Date},                                            // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                        // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 68, Len: 3, Table: "anlage-3"},                              // 68-70 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 71, Len: 12, Kind: Numeric, Decimals: 2}, // 71-82 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 83, Len: 12, Kind: Numeric, Decimals: 2}, // 83-94 number, 2 decimals
				// Supplement S8 at position 95 (release 2005): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 95, Len: 12, Kind: Numeric},       // 95-106 number, no decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 107, Len: 12, Kind: Numeric, Decimals: 2},    // 107-118 number, 2 decimals
				{Name: "Bedingungen", Pos: 119, Len: 4, Kind: Numeric},                                         // 119-122 number, no decimals
				{Name: "Abschlussprovision", Pos: 123, Len: 5, Kind: Numeric, Decimals: 2},                     // 123-127 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 128, Len: 1, Table: "0052/1/18"}, // 128 text, values in table 0052/1/18
				// Supplement S8 at position 129 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgeprovision", Pos: 129, Len: 5, Kind: Numeric, Decimals: 2},                     // 129-133 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 134, Len: 1, Table: "0052/1/18"}, // 134 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 135, Len: 2, Kind: Numeric},                      // 135-136 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 137, Len: 4, Kind: Numeric, Decimals: 2},                // 137-140 number, 2 decimals
				{Name: "Produktform", Pos: 141, Len: 5},                                                    // 141-145 text
				{Name: "Produktform gültig ab", Pos: 146, Len: 6, Kind: Numeric},                           // 146-151 number, no decimals
				{Name: "Produktname", Pos: 152, Len: 20},                                                   // 152-171 text
				{Name: "Referenznummer", Pos: 172, Len: 7},                                                 // 172-178 text
				{Name: "Leerstellen", Pos: 179, Len: 78, Filler: true},                                     // 179-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 040, version 1.6. Described in the releases 2005, 2007, 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.040.htm
		{
			RecordType: "0210", LineOfBusiness: "040", Part: "1", PartPos: NoPartNumber, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.040.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Vertragsstatus", Pos: 43, Len: 1, Table: "anlage-24"},       // 43 text, values in table anlage-24
				{Name: "Beginn", Pos: 44, Len: 8, Kind: Date},                       // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 52, Len: 8, Kind: Date},                   // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},               // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Summenart 1", Pos: 68, Len: 1, Table: "0210.040/1/12"},      // 68 text, values in table 0210.040/1/12
				{Name: "Währungsschlüssel 1", Pos: 69, Len: 3, Table: "anlage-3"},   // 69-71 text, values in table anlage-3
				// Supplement S8 at position 72 (release 2005, 2007, 2009, 2013, 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 1 in Tausend Währungseinheiten", Pos: 72, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 72-80 number, decimal places not stated
				{Name: "Summenart 2", Pos: 81, Len: 1},                            // 81 text
				{Name: "Währungsschlüssel 2", Pos: 82, Len: 3, Table: "anlage-3"}, // 82-84 text, values in table anlage-3
				// Supplement S8 at position 85 (release 2005, 2007, 2009, 2013, 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 2 in Tausend Währungseinheiten", Pos: 85, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 85-93 number, decimal places not stated
				{Name: "Summenart 3", Pos: 94, Len: 1},                            // 94 text
				{Name: "Währungsschlüssel 3", Pos: 95, Len: 3, Table: "anlage-3"}, // 95-97 text, values in table anlage-3
				// Supplement S8 at position 98 (release 2005, 2007, 2009, 2013, 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 3 in Tausend Währungseinheiten", Pos: 98, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 98-106 number, decimal places not stated
				{Name: "Summenart 4", Pos: 107, Len: 1},                            // 107 text
				{Name: "Währungsschlüssel 4", Pos: 108, Len: 3, Table: "anlage-3"}, // 108-110 text, values in table anlage-3
				// Supplement S8 at position 111 (release 2005, 2007, 2009, 2013, 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 4 in Tausend Währungseinheiten", Pos: 111, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 111-119 number, decimal places not stated
				{Name: "Kennzeichen für Jahres-Maximierung", Pos: 120, Len: 1, Table: "0210.040/1/24"},                          // 120 text, values in table 0210.040/1/24
				{Name: "Selbstbehalt", Pos: 121, Len: 1, Table: "0052/1/18"},                                                    // 121 text, values in table 0052/1/18
				{Name: "Allgemeine Versicherungsbedingungen", Pos: 122, Len: 4, Kind: Numeric},                                  // 122-125 number, no decimals
				{Name: "Sonderbedingungen", Pos: 126, Len: 1, Table: "0052/1/18"},                                               // 126 text, values in table 0052/1/18
				{Name: "Währungsschlüssel", Pos: 127, Len: 3, Table: "anlage-3"},                                                // 127-129 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 130, Len: 12, Kind: Numeric, Decimals: 2},                   // 130-141 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 142, Len: 12, Kind: Numeric, Decimals: 2},                   // 142-153 number, 2 decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 154, Len: 12, Kind: Numeric, Decimals: 2},                     // 154-165 number, 2 decimals
				{Name: "Abschlussprovision", Pos: 166, Len: 5, Kind: Numeric, Decimals: 2},                                      // 166-170 number, 2 decimals
				// Supplement S8 at position 171 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgeprovision", Pos: 171, Len: 5, Kind: Numeric, Decimals: 2},                         // 171-175 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 176, Len: 1, Table: "0052/1/18"}, // 176 text, values in table 0052/1/18
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 177, Len: 1, Table: "0052/1/18"},     // 177 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 178, Len: 2, Kind: Numeric},                          // 178-179 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 180, Len: 4, Kind: Numeric, Decimals: 2},                    // 180-183 number, 2 decimals
				{Name: "Produktform", Pos: 184, Len: 5},                                                        // 184-188 text
				{Name: "Produktform gültig ab", Pos: 189, Len: 6, Kind: Numeric},                               // 189-194 number, no decimals
				{Name: "Produktname", Pos: 195, Len: 20},                                                       // 195-214 text
				{Name: "Referenznummer", Pos: 215, Len: 7},                                                     // 215-221 text
				{Name: "Leerstellen", Pos: 222, Len: 35, Filler: true},                                         // 222-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 020, version 1.6. Described in the releases 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.020.htm
		{
			RecordType: "0210", LineOfBusiness: "020", Part: "1", PartPos: 256, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.020.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                 // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                 // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},              // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                            // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                         // 33-42 text
				{Name: "Vertragsform", Pos: 43, Len: 1, Table: "0210.020/1/8"},                   // 43 text, values in table 0210.020/1/8
				{Name: "Zahlungsart", Pos: 44, Len: 1, Table: "0210.020/1/9"},                    // 44 text, values in table 0210.020/1/9
				{Name: "Berufsschlüssel VN", Pos: 45, Len: 3, Kind: Numeric},                     // 45-47 number, no decimals
				{Name: "Beruf - Text", Pos: 48, Len: 30},                                         // 48-77 text
				{Name: "1. Referenz Versicherungsschein-Nr.", Pos: 78, Len: 17},                  // 78-94 text
				{Name: "2. Referenz Versicherungsschein-Nr.", Pos: 95, Len: 17},                  // 95-111 text
				{Name: "3. Referenz Versicherungsschein-Nr.", Pos: 112, Len: 17},                 // 112-128 text
				{Name: "Mehrzweckfeld", Pos: 129, Len: 30},                                       // 129-158 text
				{Name: "Widerspruch Vorsorgezuschlag", Pos: 159, Len: 1, Table: "0210.020/1/16"}, // 159 text, values in table 0210.020/1/16
				// Supplement S8 at position 160 (release 2013, 2015): decimals set to 1: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Prozentsatz Vorsorgezuschlag", Pos: 160, Len: 3, Kind: Numeric, Decimals: 1},           // 160-162 number, 1 decimals
				{Name: "Betrag Vorsorgezuschlag", Pos: 163, Len: 12, Kind: Numeric, Decimals: 2},               // 163-174 number, 2 decimals
				{Name: "Summe Vorsorgezuschlag", Pos: 175, Len: 12, Kind: Numeric, Decimals: 2},                // 175-186 number, 2 decimals
				{Name: "Deckungsrückstellung Vorsorgezuschlag", Pos: 187, Len: 12, Kind: Numeric, Decimals: 2}, // 187-198 number, 2 decimals
				{Name: "gültig ab", Pos: 199, Len: 8, Kind: Date},                                              // 199-206 date DDMMYYYY, unknown parts as 00
				{Name: "Wert Zuschreibung Vorsorgezuschlag", Pos: 207, Len: 12, Kind: Numeric, Decimals: 2},    // 207-218 number, 2 decimals
				{Name: "Währungsschlüssel", Pos: 219, Len: 3, Table: "anlage-3"},                               // 219-221 text, values in table anlage-3
				{Name: "Abschlussprovision", Pos: 222, Len: 5, Kind: Numeric, Decimals: 2},                     // 222-226 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 227, Len: 1, Table: "0052/1/18"}, // 227 text, values in table 0052/1/18
				{Name: "Folgeprovision", Pos: 228, Len: 5, Kind: Numeric, Decimals: 2},                         // 228-232 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 233, Len: 1, Table: "0052/1/18"},     // 233 text, values in table 0052/1/18
				{Name: "Produktform", Pos: 234, Len: 5},                                                        // 234-238 text
				{Name: "Produktform gültig ab", Pos: 239, Len: 6, Kind: Numeric},                               // 239-244 number, no decimals
				{Name: "Art des Berufsschlüsselverzeichnisses", Pos: 245, Len: 1, Table: "0210.020/1/30"},      // 245 text, values in table 0210.020/1/30
				{Name: "Leerstellen", Pos: 246, Len: 10, Filler: true},                                         // 246-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                         // 256 text
			},
		},
		// Record type 0210, part 2, line of business 020, version 1.6. Described in the releases 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.020.htm
		{
			RecordType: "0210", LineOfBusiness: "020", Part: "2", PartPos: 256, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.020.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Produktname", Pos: 43, Len: 20},                             // 43-62 text
				{Name: "Leerstellen", Pos: 63, Len: 193, Filler: true},              // 63-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                              // 256 text
			},
		},
		// Record type 0210, part 1, line of business 010, version 1.8. Described in the releases 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.010.htm
		{
			RecordType: "0210", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "1.8",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.010.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                  // 33-42 text
				{Name: "Kennzeichen Vertragsentstehung", Pos: 43, Len: 1, Table: "0210.550/1/12"},                         // 43 text, values in table 0210.550/1/12
				{Name: "Währungsschlüssel", Pos: 44, Len: 3, Table: "anlage-3"},                                           // 44-46 text, values in table anlage-3
				{Name: "Beitragsdepot", Pos: 47, Len: 1, Table: "0052/1/18"},                                              // 47 text, values in table 0052/1/18
				{Name: "Risikovorlauf", Pos: 48, Len: 1, Table: "0052/1/18"},                                              // 48 text, values in table 0052/1/18
				{Name: "Vorlaufsumme in Währungseinheiten", Pos: 49, Len: 12, Kind: Numeric},                              // 49-60 number, no decimals
				{Name: "Verkürzte Beitragszahlungsdauer", Pos: 61, Len: 2, Kind: Numeric},                                 // 61-62 number, no decimals
				{Name: "besonderer Verwendungszweck", Pos: 63, Len: 1, Table: "0210.010/1/14"},                            // 63 text, values in table 0210.010/1/14
				{Name: "Vertragsform", Pos: 64, Len: 1, Kind: Numeric, Table: "0210.550/1/16"},                            // 64 number, no decimals, values in table 0210.550/1/16
				{Name: "Gruppenart", Pos: 65, Len: 40},                                                                    // 65-104 text
				{Name: "Name des mitversicherten Kindes", Pos: 105, Len: 20},                                              // 105-124 text
				{Name: "Abschlussprovision", Pos: 125, Len: 5, Kind: Numeric, Decimals: 2},                                // 125-129 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 130, Len: 1, Table: "0052/1/18"},            // 130 text, values in table 0052/1/18
				{Name: "Bestandspflegeprovision", Pos: 131, Len: 5, Kind: Numeric, Decimals: 2},                           // 131-135 number, 2 decimals
				{Name: "Kennzeichen für abweichende Bestandspflegeprovision", Pos: 136, Len: 1, Table: "0052/1/18"},       // 136 text, values in table 0052/1/18
				{Name: "Art des Drittrechts", Pos: 137, Len: 2, Table: "0210.010/1/22"},                                   // 137-138 text, values in table 0210.010/1/22
				{Name: "Aktuelle Beitragsdepotsumme in Währungseinheiten", Pos: 139, Len: 12, Kind: Numeric, Decimals: 2}, // 139-150 number, 2 decimals
				{Name: "Zahlungsanfang", Pos: 151, Len: 8, Kind: Date},                                                    // 151-158 date DDMMYYYY, unknown parts as 00
				{Name: "Zuzahlungsrecht", Pos: 159, Len: 1, Table: "0052/1/18"},                                           // 159 text, values in table 0052/1/18
				{Name: "Zuzahlungsbetrag in Währungseinheiten", Pos: 160, Len: 12, Kind: Numeric, Decimals: 2},            // 160-171 number, 2 decimals
				{Name: "Zuzahlungsdatum", Pos: 172, Len: 8, Kind: Date},                                                   // 172-179 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Gesamtbeitrag in Währungseinheiten", Pos: 180, Len: 12, Kind: Numeric, Decimals: 2},   // 180-191 number, 2 decimals
				{Name: "Zahlungsweise des zukünftigen Gesamtbeitrags", Pos: 192, Len: 1, Table: "anlage-14"},              // 192 text, values in table anlage-14
				{Name: "Beitragsumstellungsdatum", Pos: 193, Len: 8, Kind: Date},                                          // 193-200 date DDMMYYYY, unknown parts as 00
				{Name: "Beitragsumstellungsgrund", Pos: 201, Len: 2, Table: "anlage-6"},                                   // 201-202 text, values in table anlage-6
				{Name: "1. Referenz-Versicherungsscheinnummer", Pos: 203, Len: 17},                                        // 203-219 text
				{Name: "2. Referenz-Versicherungsscheinnummer", Pos: 220, Len: 17},                                        // 220-236 text
				{Name: "3. Referenz-Versicherungsscheinnummer", Pos: 237, Len: 17},                                        // 237-253 text
				{Name: "Weitere Referenznummern", Pos: 254, Len: 1, Table: "0052/1/18"},                                   // 254 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 255, Len: 1, Filler: true},                                                     // 255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                     // 256 number, no decimals
			},
		},
		// Record type 0210, part 2, line of business 010, version 1.8. Described in the releases 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.010.htm
		{
			RecordType: "0210", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "1.8",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.010.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                   // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                   // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                             // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                              // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                           // 33-42 text
				{Name: "Betriebliche Altersversorgung", Pos: 43, Len: 1, Table: "0210.010/2/8"},    // 43 text, values in table 0210.010/2/8
				{Name: "Unverfallbarkeit", Pos: 44, Len: 1, Table: "0052/1/18"},                    // 44 text, values in table 0052/1/18
				{Name: "Diensteintrittsdatum", Pos: 45, Len: 8, Kind: Date},                        // 45-52 date DDMMYYYY, unknown parts as 00
				{Name: "Bilanzmonat Arbeitgeber", Pos: 53, Len: 2, Kind: Numeric},                  // 53-54 number, no decimals
				{Name: "Produktbeschreibung", Pos: 55, Len: 30},                                    // 55-84 text
				{Name: "Kapitalertragsteuerpflicht", Pos: 85, Len: 1, Table: "0052/1/18"},          // 85 text, values in table 0052/1/18
				{Name: "Produktform", Pos: 86, Len: 5},                                             // 86-90 text
				{Name: "Produktform gültig ab", Pos: 91, Len: 6, Kind: Numeric},                    // 91-96 number, no decimals
				{Name: "Produktname", Pos: 97, Len: 20},                                            // 97-116 text
				{Name: "Art der steuerlichen Förderung", Pos: 117, Len: 1, Table: "0210.010/2/17"}, // 117 text, values in table 0210.010/2/17
				{Name: "Finanzierungsart", Pos: 118, Len: 1, Table: "0210.010/2/18"},               // 118 text, values in table 0210.010/2/18
				{Name: "Durchführungsweg", Pos: 119, Len: 1, Table: "0210.010/2/19"},               // 119 text, values in table 0210.010/2/19
				{Name: "Finanzierung der Zusage", Pos: 120, Len: 1, Table: "0210.010/2/20"},        // 120 text, values in table 0210.010/2/20
				{Name: "Unterstützungskasse Schlüssel", Pos: 121, Len: 4},                          // 121-124 text
				{Name: "Unterstützungskasse Name", Pos: 125, Len: 40},                              // 125-164 text
				{Name: "Trägerunternehmen Schlüssel", Pos: 165, Len: 4},                            // 165-168 text
				{Name: "Trägerunternehmen Name", Pos: 169, Len: 40},                                // 169-208 text
				{Name: "Kollektiv-Nr.", Pos: 209, Len: 15},                                         // 209-223 text
				{Name: "Fälligkeit der letzten Beitragszahlung", Pos: 224, Len: 8, Kind: Date},     // 224-231 date DDMMYYYY, unknown parts as 00
				{Name: "Lebenslange Beitragszahlung", Pos: 232, Len: 1, Table: "0052/1/18"},        // 232 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 233, Len: 23, Filler: true},                             // 233-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                             // 256 text
			},
		},
		// Record type 0210, part 1, line of business 070, version 1.4. Described in the releases 2005, 2007, 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.070.htm
		{
			RecordType: "0210", LineOfBusiness: "070", Part: "1", PartPos: NoPartNumber, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.070.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                              // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                              // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                           // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                        // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                         // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                      // 33-42 text
				{Name: "Vertragsstatus", Pos: 43, Len: 1, Table: "anlage-24"},                                 // 43 text, values in table anlage-24
				{Name: "Beginn", Pos: 44, Len: 8, Kind: Date},                                                 // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 52, Len: 8, Kind: Date},                                             // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                         // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Zahlungsweise", Pos: 68, Len: 1, Table: "anlage-14"},                                  // 68 text, values in table anlage-14
				{Name: "Hauptfälligkeit", Pos: 69, Len: 8, Kind: Date},                                        // 69-76 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 77, Len: 3, Table: "anlage-3"},                               // 77-79 text, values in table anlage-3
				{Name: "Beitrag in Währungseinheiten", Pos: 80, Len: 12, Kind: Numeric, Decimals: 2},          // 80-91 number, 2 decimals
				{Name: "Abschlussprovision", Pos: 92, Len: 5, Kind: Numeric, Decimals: 2},                     // 92-96 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 97, Len: 1, Table: "0052/1/18"}, // 97 text, values in table 0052/1/18
				// Supplement S8 at position 98 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgeprovision", Pos: 98, Len: 5, Kind: Numeric, Decimals: 2},                                   // 98-102 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 103, Len: 1, Table: "0052/1/18"},              // 103 text, values in table 0052/1/18
				{Name: "Abweichende VU-Nr.", Pos: 104, Len: 5},                                                          // 104-108 text
				{Name: "Kennzeichen zur Erläuterung der abweichenden VU-Nr.", Pos: 109, Len: 1, Table: "0210.070/1/21"}, // 109 text, values in table 0210.070/1/21
				{Name: "Restlaufzeit des Vertrages", Pos: 110, Len: 2, Kind: Numeric},                                   // 110-111 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 112, Len: 4, Kind: Numeric, Decimals: 2},                             // 112-115 number, 2 decimals
				{Name: "Produktform", Pos: 116, Len: 5},                                                                 // 116-120 text
				{Name: "Produktform gültig ab", Pos: 121, Len: 6, Kind: Numeric},                                        // 121-126 number, no decimals
				{Name: "Produktname", Pos: 127, Len: 20},                                                                // 127-146 text
				{Name: "Referenznummer", Pos: 147, Len: 7},                                                              // 147-153 text
				{Name: "Leerstellen", Pos: 154, Len: 103, Filler: true},                                                 // 154-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 170, version 1.5. Described in the releases 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.170.htm
		{
			RecordType: "0210", LineOfBusiness: "170", Part: "1", PartPos: 43, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.170.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                 // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                 // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                              // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                            // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                         // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                                             // 43 number, no decimals
				{Name: "Vertragsstatus", Pos: 44, Len: 1, Table: "anlage-24"},                                                    // 44 text, values in table anlage-24
				{Name: "Beginn", Pos: 45, Len: 8, Kind: Date},                                                                    // 45-52 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 53, Len: 8, Kind: Date},                                                                // 53-60 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 61, Len: 8, Kind: Date},                                                            // 61-68 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 69, Len: 3, Table: "anlage-3"},                                                  // 69-71 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 72, Len: 12, Kind: Numeric, Decimals: 2},                     // 72-83 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 84, Len: 12, Kind: Numeric, Decimals: 2},                     // 84-95 number, 2 decimals
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 96, Len: 12, Kind: Numeric},                         // 96-107 number, no decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 108, Len: 12, Kind: Numeric, Decimals: 2},                      // 108-119 number, 2 decimals
				{Name: "Branchenschlüssel / Art der allgemeinen Versicherungsbedingungen", Pos: 120, Len: 4, Table: "anlage-47"}, // 120-123 text, values in table anlage-47
				{Name: "Allgemeine Versicherungsbedingungen", Pos: 124, Len: 4, Kind: Numeric},                                   // 124-127 number, no decimals
				{Name: "Abschlussprovision", Pos: 128, Len: 5, Kind: Numeric, Decimals: 2},                                       // 128-132 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 133, Len: 1, Table: "0052/1/18"},                   // 133 text, values in table 0052/1/18
				{Name: "Folgeprovision", Pos: 134, Len: 5, Kind: Numeric, Decimals: 2},                                           // 134-138 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 139, Len: 1, Table: "0052/1/18"},                       // 139 text, values in table 0052/1/18
				{Name: "Gewinnbeteiligung / Schadenverlaufsabhängiger Rabatt", Pos: 140, Len: 1, Table: "0052/1/18"},             // 140 text, values in table 0052/1/18
				{Name: "Prämienrückgewähr", Pos: 141, Len: 1, Table: "0052/1/18"},                                                // 141 text, values in table 0052/1/18
				{Name: "Prämienstundung", Pos: 142, Len: 1, Table: "0052/1/18"},                                                  // 142 text, values in table 0052/1/18
				{Name: "Fristüberwachung", Pos: 143, Len: 1, Table: "0052/1/18"},                                                 // 143 text, values in table 0052/1/18
				{Name: "Sicherungsschein", Pos: 144, Len: 1, Table: "0052/1/18"},                                                 // 144 text, values in table 0052/1/18
				{Name: "Selbstbehalt", Pos: 145, Len: 1, Table: "0052/1/18"},                                                     // 145 text, values in table 0052/1/18
				{Name: "Höchstentschädigung", Pos: 146, Len: 1, Table: "0052/1/18"},                                              // 146 text, values in table 0052/1/18
				{Name: "Pauschalversicherung", Pos: 147, Len: 1, Table: "0052/1/18"},                                             // 147 text, values in table 0052/1/18
				{Name: "Basisjahr", Pos: 148, Len: 4, Kind: Numeric},                                                             // 148-151 number, no decimals
				{Name: "Prämienfaktor", Pos: 152, Len: 6, Kind: Numeric, Decimals: 4},                                            // 152-157 number, 4 decimals
				{Name: "Summenfaktor", Pos: 158, Len: 6, Kind: Numeric, Decimals: 4},                                             // 158-163 number, 4 decimals
				{Name: "Prämiensatz in Promille", Pos: 164, Len: 6, Kind: Numeric, Decimals: 3},                                  // 164-169 number, 3 decimals
				{Name: "Info-Feld 1", Pos: 170, Len: 20},                                                                         // 170-189 text
				{Name: "Info-Feld 2", Pos: 190, Len: 20},                                                                         // 190-209 text
				{Name: "Info-Feld 3", Pos: 210, Len: 20},                                                                         // 210-229 text
				{Name: "Vertragsdauer", Pos: 230, Len: 1, Kind: Numeric, Table: "anlage-46"},                                     // 230 number, no decimals, values in table anlage-46
				{Name: "Vertragsform", Pos: 231, Len: 1, Kind: Numeric, Table: "anlage-50"},                                      // 231 number, no decimals, values in table anlage-50
				{Name: "Restlaufzeit des Vertrages", Pos: 232, Len: 2, Kind: Numeric},                                            // 232-233 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 234, Len: 4, Kind: Numeric, Decimals: 2},                                      // 234-237 number, 2 decimals
				{Name: "Produktform", Pos: 238, Len: 5},                                                                          // 238-242 text
				{Name: "Produktform gültig ab", Pos: 243, Len: 6, Kind: Numeric},                                                 // 243-248 number, no decimals
				{Name: "Leerstellen", Pos: 249, Len: 8, Filler: true},                                                            // 249-256 filler, blank
			},
		},
		// Record type 0210, part 2, line of business 170, version 1.5. Described in the releases 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.170.htm
		{
			RecordType: "0210", LineOfBusiness: "170", Part: "2", PartPos: 43, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.170.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                // 43 number, no decimals
				{Name: "Produktname", Pos: 44, Len: 20},                             // 44-63 text
				{Name: "Referenznummer", Pos: 64, Len: 7},                           // 64-70 text
				{Name: "Leerstellen", Pos: 71, Len: 186, Filler: true},              // 71-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 190, version 1.6. Described in the releases 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.190.htm
		{
			RecordType: "0210", LineOfBusiness: "190", Part: "1", PartPos: 43, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.190.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                            // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                       // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                           // 43 number, no decimals
				{Name: "GDV-Spartenschlüssel", Pos: 44, Len: 2, Kind: Numeric},                                 // 44-45 number, no decimals
				{Name: "Art der Vermittlernummer", Pos: 46, Len: 1, Table: "0210.190/1/10"},                    // 46 text, values in table 0210.190/1/10
				{Name: "Vermittlernummer", Pos: 47, Len: 17},                                                   // 47-63 text
				{Name: "Versicherungsscheinnummer des Vermittlers", Pos: 64, Len: 17},                          // 64-80 text
				{Name: "Vertragsstatus", Pos: 81, Len: 1, Table: "anlage-24"},                                  // 81 text, values in table anlage-24
				{Name: "Beginn", Pos: 82, Len: 8, Kind: Date},                                                  // 82-89 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluß", Pos: 90, Len: 8, Kind: Date},                                               // 90-97 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 98, Len: 8, Kind: Date},                                          // 98-105 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel für Gesamtversicherungssumme", Pos: 106, Len: 3, Table: "anlage-3"},  // 106-108 text, values in table anlage-3
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 109, Len: 12, Kind: Numeric},      // 109-120 number, no decimals
				{Name: "Währungsschlüssel für Prämien", Pos: 121, Len: 3, Table: "anlage-3"},                   // 121-123 text, values in table anlage-3
				{Name: "Basisprämie in Währungseinheiten", Pos: 124, Len: 12, Kind: Numeric, Decimals: 2},      // 124-135 number, 2 decimals
				{Name: "Zuschlagsprämie in Währungseinheiten", Pos: 136, Len: 12, Kind: Numeric, Decimals: 2},  // 136-147 number, 2 decimals
				{Name: "Abschlagsprämie in Währungseinheiten", Pos: 148, Len: 12, Kind: Numeric, Decimals: 2},  // 148-159 number, 2 decimals
				{Name: "Gesamtprämie in Währungseinheiten", Pos: 160, Len: 12, Kind: Numeric, Decimals: 2},     // 160-171 number, 2 decimals
				{Name: "Abschlussprovision in %", Pos: 172, Len: 5, Kind: Numeric, Decimals: 2},                // 172-176 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 177, Len: 1, Table: "0052/1/18"}, // 177 text, values in table 0052/1/18
				{Name: "Folgeprovision in %", Pos: 178, Len: 5, Kind: Numeric, Decimals: 2},                    // 178-182 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 183, Len: 1, Table: "0052/1/18"},     // 183 text, values in table 0052/1/18
				{Name: "Pool", Pos: 184, Len: 1, Table: "0052/1/18"},                                           // 184 text, values in table 0052/1/18
				{Name: "Sicherungsschein", Pos: 185, Len: 1, Table: "0052/1/18"},                               // 185 text, values in table 0052/1/18
				{Name: "Prolongationsklausel", Pos: 186, Len: 1, Table: "0210.190/1/30"},                       // 186 text, values in table 0210.190/1/30
				{Name: "Prolongationsfrist", Pos: 187, Len: 3, Kind: Numeric},                                  // 187-189 number, no decimals
				{Name: "Abrechnung durch", Pos: 190, Len: 1, Table: "0210.190/1/32"},                           // 190 text, values in table 0210.190/1/32
				{Name: "Versicherungsteuerabführung", Pos: 191, Len: 1, Table: "0210.190/1/33"},                // 191 text, values in table 0210.190/1/33
				{Name: "Schadenabhängiger Rabatt", Pos: 192, Len: 1, Table: "0052/1/18"},                       // 192 text, values in table 0052/1/18
				{Name: "Gewinnabrechnung", Pos: 193, Len: 1, Table: "0052/1/18"},                               // 193 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 194, Len: 2, Kind: Numeric},                          // 194-195 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 196, Len: 4, Kind: Numeric, Decimals: 2},                    // 196-199 number, 2 decimals
				{Name: "Produktform", Pos: 200, Len: 5},                                                        // 200-204 text
				{Name: "Produktform gültig ab", Pos: 205, Len: 6, Kind: Numeric},                               // 205-210 number, no decimals
				{Name: "Produktname", Pos: 211, Len: 20},                                                       // 211-230 text
				{Name: "Referenznummer", Pos: 231, Len: 7},                                                     // 231-237 text
				{Name: "Leerstellen", Pos: 238, Len: 19, Filler: true},                                         // 238-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 030, version 1.8. Described in the releases 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.030.htm
		{
			RecordType: "0210", LineOfBusiness: "030", Part: "1", PartPos: NoPartNumber, Version: "1.8",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.030.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                            // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                       // 33-42 text
				{Name: "Vertragsstatus", Pos: 43, Len: 1, Table: "anlage-24"},                                  // 43 text, values in table anlage-24
				{Name: "Beginn", Pos: 44, Len: 8, Kind: Date},                                                  // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 52, Len: 8, Kind: Date},                                              // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                          // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Allgemeine Versicherungsbedingungen", Pos: 68, Len: 4, Kind: Numeric},                  // 68-71 number, no decimals
				{Name: "Sonderbedingungen", Pos: 72, Len: 1, Table: "0052/1/18"},                               // 72 text, values in table 0052/1/18
				{Name: "Beitragsrückgewähr", Pos: 73, Len: 1, Table: "0052/1/18"},                              // 73 text, values in table 0052/1/18
				{Name: "Dynamik", Pos: 74, Len: 1, Table: "0052/1/18"},                                         // 74 text, values in table 0052/1/18
				{Name: "Dynamik in %", Pos: 75, Len: 5, Kind: Numeric, Decimals: 3},                            // 75-79 number, 3 decimals
				{Name: "Letzte Erhöhung", Pos: 80, Len: 6, Kind: Numeric},                                      // 80-85 number, no decimals
				{Name: "Nächste Erhöhung", Pos: 86, Len: 6, Kind: Numeric},                                     // 86-91 number, no decimals
				{Name: "Beitragsregulierung", Pos: 92, Len: 1, Table: "0052/1/18"},                             // 92 text, values in table 0052/1/18
				{Name: "Währungsschlüssel", Pos: 93, Len: 3, Table: "anlage-3"},                                // 93-95 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 96, Len: 12, Kind: Numeric, Decimals: 2},   // 96-107 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 108, Len: 12, Kind: Numeric, Decimals: 2},  // 108-119 number, 2 decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 120, Len: 12, Kind: Numeric, Decimals: 2},    // 120-131 number, 2 decimals
				{Name: "Abschlussprovision", Pos: 132, Len: 5, Kind: Numeric, Decimals: 2},                     // 132-136 number, 2 decimals
				{Name: "Folgeprovision", Pos: 137, Len: 5, Kind: Numeric, Decimals: 2},                         // 137-141 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 142, Len: 1, Table: "0052/1/18"}, // 142 text, values in table 0052/1/18
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 143, Len: 1, Table: "0052/1/18"},     // 143 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 144, Len: 2, Kind: Numeric},                          // 144-145 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 146, Len: 4, Kind: Numeric, Decimals: 2},                    // 146-149 number, 2 decimals
				{Name: "Tarifbezeichnung", Pos: 150, Len: 30},                                                  // 150-179 text
				{Name: "Erhöhungsart Dynamik", Pos: 180, Len: 1, Table: "anlage-72"},                           // 180 text, values in table anlage-72
				{Name: "Referenz-Versicherungsscheinnummer", Pos: 181, Len: 17},                                // 181-197 text
				{Name: "Weitere Referenznummern", Pos: 198, Len: 1, Table: "0052/1/18"},                        // 198 text, values in table 0052/1/18
				{Name: "Produktform", Pos: 199, Len: 5},                                                        // 199-203 text
				{Name: "Produktform gültig ab", Pos: 204, Len: 6, Kind: Numeric},                               // 204-209 number, no decimals
				{Name: "Produktname", Pos: 210, Len: 20},                                                       // 210-229 text
				{Name: "Referenznummer", Pos: 230, Len: 7},                                                     // 230-236 text
				{Name: "Besondere Vereinbarungen", Pos: 237, Len: 1, Table: "0052/1/18"},                       // 237 text, values in table 0052/1/18
				{Name: "Direktanspruch", Pos: 238, Len: 1, Table: "0052/1/18"},                                 // 238 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 239, Len: 18, Filler: true},                                         // 239-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 140, version 1.5. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.140.htm
		{
			RecordType: "0210", LineOfBusiness: "140", Part: "1", PartPos: 256, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.140.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                            // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                       // 33-42 text
				{Name: "Vertragsstatus", Pos: 43, Len: 1, Table: "anlage-24"},                                  // 43 text, values in table anlage-24
				{Name: "Beginn", Pos: 44, Len: 8, Kind: Date},                                                  // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 52, Len: 8, Kind: Date},                                              // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                          // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 68, Len: 3, Table: "anlage-3"},                                // 68-70 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 71, Len: 12, Kind: Numeric, Decimals: 2},   // 71-82 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 83, Len: 12, Kind: Numeric, Decimals: 2},   // 83-94 number, 2 decimals
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 95, Len: 12, Kind: Numeric},       // 95-106 number, no decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 107, Len: 12, Kind: Numeric, Decimals: 2},    // 107-118 number, 2 decimals
				{Name: "Bedingungen", Pos: 119, Len: 4, Kind: Numeric},                                         // 119-122 number, no decimals
				{Name: "Abschlussprovision", Pos: 123, Len: 5, Kind: Numeric, Decimals: 2},                     // 123-127 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 128, Len: 1, Table: "0052/1/18"}, // 128 text, values in table 0052/1/18
				{Name: "Folgeprovision", Pos: 129, Len: 5, Kind: Numeric, Decimals: 2},                         // 129-133 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 134, Len: 1, Table: "0052/1/18"},     // 134 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 135, Len: 2, Kind: Numeric},                          // 135-136 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 137, Len: 4, Kind: Numeric, Decimals: 2},                    // 137-140 number, 2 decimals
				{Name: "Produktform", Pos: 141, Len: 5},                                                        // 141-145 text
				{Name: "Produktform gültig ab", Pos: 146, Len: 6, Kind: Numeric},                               // 146-151 number, no decimals
				{Name: "Produktname", Pos: 152, Len: 20},                                                       // 152-171 text
				{Name: "Bedingungsbezeichnung", Pos: 172, Len: 20},                                             // 172-191 text
				{Name: "Referenznummer", Pos: 192, Len: 7},                                                     // 192-198 text
				{Name: "Leerstellen", Pos: 199, Len: 57, Filler: true},                                         // 199-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                         // 256 text
			},
		},
		// Record type 0210, part 1, line of business 130, version 1.7. Described in the releases 2007, 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.130.htm
		{
			RecordType: "0210", LineOfBusiness: "130", Part: "1", PartPos: 251, Version: "1.7",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.130.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                            // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                       // 33-42 text
				{Name: "Vertragsstatus", Pos: 43, Len: 1, Table: "anlage-24"},                                  // 43 text, values in table anlage-24
				{Name: "Beginn", Pos: 44, Len: 8, Kind: Date},                                                  // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 52, Len: 8, Kind: Date},                                              // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                          // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "versicherte Gefahren", Pos: 68, Len: 10, Table: "0210.130/1/12"},                       // 68-77 text, values in table 0210.130/1/12
				{Name: "Länderkennzeichen der Risikoanschrift", Pos: 78, Len: 3, Table: "anlage-63"},           // 78-80 text, values in table anlage-63
				{Name: "Postleitzahl der Risikoanschrift", Pos: 81, Len: 6},                                    // 81-86 text
				{Name: "Risikoort", Pos: 87, Len: 25},                                                          // 87-111 text
				{Name: "Risikostraße", Pos: 112, Len: 30},                                                      // 112-141 text
				{Name: "Währungsschlüssel", Pos: 142, Len: 3, Table: "anlage-3"},                               // 142-144 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 145, Len: 12, Kind: Numeric, Decimals: 2},  // 145-156 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 157, Len: 12, Kind: Numeric, Decimals: 2},  // 157-168 number, 2 decimals
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 169, Len: 12, Kind: Numeric},      // 169-180 number, no decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 181, Len: 12, Kind: Numeric, Decimals: 2},    // 181-192 number, 2 decimals
				{Name: "Bedingungen", Pos: 193, Len: 5},                                                        // 193-197 text
				{Name: "erweiterte Neuwertversicherung", Pos: 198, Len: 1, Table: "0052/1/18"},                 // 198 text, values in table 0052/1/18
				{Name: "Sicherungsrichtlinien", Pos: 199, Len: 1},                                              // 199 text
				{Name: "Einbruch Meldeanlage", Pos: 200, Len: 1, Table: "0052/1/18"},                           // 200 text, values in table 0052/1/18
				{Name: "Risikokennziffer", Pos: 201, Len: 5, Table: "anlage-11"},                               // 201-205 text, values in table anlage-11
				{Name: "Anzahl Monate unbewohnt", Pos: 206, Len: 2, Kind: Numeric},                             // 206-207 number, no decimals
				{Name: "Wohnfläche qm", Pos: 208, Len: 5, Kind: Numeric},                                       // 208-212 number, no decimals
				{Name: "Tarifzone", Pos: 213, Len: 1},                                                          // 213 text
				{Name: "Bauartklasse", Pos: 214, Len: 1, Table: "anlage-12"},                                   // 214 text, values in table anlage-12
				{Name: "Gefahrenerhöhung", Pos: 215, Len: 1, Table: "0210.130/1/31"},                           // 215 text, values in table 0210.130/1/31
				{Name: "Einschluss Vandalismus", Pos: 216, Len: 1, Table: "0052/1/18"},                         // 216 text, values in table 0052/1/18
				{Name: "Untervers.-Verzicht", Pos: 217, Len: 1, Table: "0052/1/18"},                            // 217 text, values in table 0052/1/18
				{Name: "Abschlussprovision", Pos: 218, Len: 5, Kind: Numeric, Decimals: 2},                     // 218-222 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 223, Len: 1, Table: "0052/1/18"}, // 223 text, values in table 0052/1/18
				{Name: "Folgeprovision", Pos: 224, Len: 5, Kind: Numeric, Decimals: 2},                         // 224-228 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 229, Len: 1, Table: "0052/1/18"},     // 229 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 230, Len: 2, Kind: Numeric},                          // 230-231 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 232, Len: 4, Kind: Numeric, Decimals: 2},                    // 232-235 number, 2 decimals
				{Name: "Produktform", Pos: 236, Len: 5},                                                        // 236-240 text
				{Name: "Produktform gültig ab", Pos: 241, Len: 6, Kind: Numeric},                               // 241-246 number, no decimals
				{Name: "Leerstellen", Pos: 247, Len: 4, Filler: true},                                          // 247-250 filler, blank
				{Name: "Satznummer", Pos: 251, Len: 1},                                                         // 251 text
				{Name: "Objektnummer", Pos: 252, Len: 5, Kind: Numeric},                                        // 252-256 number, no decimals
			},
		},
		// Record type 0210, part 2, line of business 130, version 1.7. Described in the releases 2007, 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.130.htm
		{
			RecordType: "0210", LineOfBusiness: "130", Part: "2", PartPos: 251, Version: "1.7",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0210.130.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Produktname", Pos: 43, Len: 20},                             // 43-62 text
				{Name: "Referenznummer", Pos: 63, Len: 7},                           // 63-69 text
				{Name: "Ständig bewohnt", Pos: 70, Len: 1, Table: "0052/1/18"},      // 70 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 71, Len: 180, Filler: true},              // 71-250 filler, blank
				{Name: "Satznummer", Pos: 251, Len: 1},                              // 251 text
				{Name: "Objektnummer", Pos: 252, Len: 5, Kind: Numeric},             // 252-256 number, no decimals
			},
		},
		// Record type 0210, part 1, line of business 580, version 1.1. Described in the releases 2005, 2007, 2009, 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0210.580.htm
		{
			RecordType: "0210", LineOfBusiness: "580", Part: "1", PartPos: 43, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0210.580.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                               // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                               // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},                              // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                                     // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                       // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                           // 43 number, no decimals
				{Name: "Vertragsart / -zustand", Pos: 44, Len: 1, Table: "0210.580/1/9"},       // 44 text, values in table 0210.580/1/9
				{Name: "Währungsschlüssel", Pos: 45, Len: 3, Table: "anlage-3"},                // 45-47 text, values in table anlage-3
				{Name: "Tarifkurzbezeichnung", Pos: 48, Len: 4},                                // 48-51 text
				{Name: "Tarifbezeichnung", Pos: 52, Len: 30},                                   // 52-81 text
				{Name: "Leerstellen", Pos: 82, Len: 2, Kind: Numeric},                          // 82-83 number, no decimals
				{Name: "Teil-Bausparsumme", Pos: 84, Len: 12, Kind: Numeric, Decimals: 2},      // 84-95 number, 2 decimals
				{Name: "Steuerlicher Vertragsbeginn", Pos: 96, Len: 8, Kind: Date},             // 96-103 date DDMMYYYY, unknown parts as 00
				{Name: "Technischer Vertragsbeginn", Pos: 104, Len: 8, Kind: Date},             // 104-111 date DDMMYYYY, unknown parts as 00
				{Name: "Zugangsgrund", Pos: 112, Len: 1, Table: "0210.580/1/17"},               // 112 text, values in table 0210.580/1/17
				{Name: "Vertragsauflösung", Pos: 113, Len: 8, Kind: Date},                      // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Auflösungsgrund", Pos: 121, Len: 2},                                    // 121-122 text
				{Name: "Brutto/Netto", Pos: 123, Len: 1},                                       // 123 text
				{Name: "Abschlussgebühr", Pos: 124, Len: 8, Kind: Numeric, Decimals: 2},        // 124-131 number, 2 decimals
				{Name: "offene Abschlussgebühr", Pos: 132, Len: 8, Kind: Numeric, Decimals: 2}, // 132-139 number, 2 decimals
				{Name: "Kontostand", Pos: 140, Len: 12, Kind: Numeric, Decimals: 2},            // 140-151 number, 2 decimals
				{Name: "Vorzeichen Kontostand", Pos: 152, Len: 1, Table: "0210.580/1/24"},      // 152 text, values in table 0210.580/1/24
				{Name: "Sparzins", Pos: 153, Len: 5, Kind: Numeric, Decimals: 3},               // 153-157 number, 3 decimals
				{Name: "Dahrlehenszins", Pos: 158, Len: 5, Kind: Numeric, Decimals: 3},         // 158-162 number, 3 decimals
				{Name: "Mindestsparzeit", Pos: 163, Len: 3, Kind: Numeric},                     // 163-165 number, no decimals
				{Name: "Mindestbewertungszahl", Pos: 166, Len: 7, Kind: Numeric, Decimals: 4},  // 166-172 number, 4 decimals
				{Name: "Mindestansparung", Pos: 173, Len: 5, Kind: Numeric, Decimals: 2},       // 173-177 number, 2 decimals
				{Name: "Finanzierung", Pos: 178, Len: 1, Table: "0210.580/1/30"},               // 178 text, values in table 0210.580/1/30
				{Name: "Bewertungszahl-Faktor", Pos: 179, Len: 5, Kind: Numeric, Decimals: 4},  // 179-183 number, 4 decimals
				{Name: "LEV-Betrag", Pos: 184, Len: 9, Kind: Numeric, Decimals: 2},             // 184-192 number, 2 decimals
				{Name: "LEV-Turnus", Pos: 193, Len: 1, Table: "anlage-14"},                     // 193 text, values in table anlage-14
				{Name: "Zins-Bonus", Pos: 194, Len: 6, Kind: Numeric, Decimals: 3},             // 194-199 number, 3 decimals
				{Name: "VL 23-Aufgelaufen", Pos: 200, Len: 7, Kind: Numeric, Decimals: 2},      // 200-206 number, 2 decimals
				{Name: "VL 30-Aufgelaufen", Pos: 207, Len: 7, Kind: Numeric, Decimals: 2},      // 207-213 number, 2 decimals
				{Name: "VL 33-Aufgelaufen", Pos: 214, Len: 7, Kind: Numeric, Decimals: 2},      // 214-220 number, 2 decimals
				{Name: "VL 10-Aufgelaufen", Pos: 221, Len: 7, Kind: Numeric, Decimals: 2},      // 221-227 number, 2 decimals
				{Name: "VL 40-Aufgelaufen", Pos: 228, Len: 7, Kind: Numeric, Decimals: 2},      // 228-234 number, 2 decimals
				{Name: "VL Laufendes Jahr", Pos: 235, Len: 7, Kind: Numeric, Decimals: 2},      // 235-241 number, 2 decimals
				{Name: "Bausparsumme", Pos: 242, Len: 12, Kind: Numeric, Decimals: 2},          // 242-253 number, 2 decimals
				{Name: "Leerstellen", Pos: 254, Len: 3, Filler: true},                          // 254-256 filler, blank
			},
		},
		// Record type 0210, part 2, line of business 580, version 1.1. Described in the releases 2005, 2007, 2009, 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0210.580.htm
		{
			RecordType: "0210", LineOfBusiness: "580", Part: "2", PartPos: 43, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0210.580.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},                           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},                        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                 // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                     // 43 number, no decimals
				{Name: "VL 40-Aufgelaufen", Pos: 44, Len: 7, Kind: Numeric, Decimals: 2}, // 44-50 number, 2 decimals
				{Name: "VL Laufendes Jahr", Pos: 51, Len: 7, Kind: Numeric, Decimals: 2}, // 51-57 number, 2 decimals
				{Name: "Datum Letzte Buchung", Pos: 58, Len: 8, Kind: Date},              // 58-65 date DDMMYYYY, unknown parts as 00
				{Name: "Datum Letzte Einzahlung", Pos: 66, Len: 8, Kind: Date},           // 66-73 date DDMMYYYY, unknown parts as 00
				{Name: "Gültige ABB von", Pos: 74, Len: 8, Kind: Date},                   // 74-81 date DDMMYYYY, unknown parts as 00
				{Name: "Gültige ABB bis", Pos: 82, Len: 8, Kind: Date},                   // 82-89 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 90, Len: 167, Filler: true},                   // 90-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 140, version 1.4. Described in the releases 2005, 2007, 2009, 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0210.140.htm
		{
			RecordType: "0210", LineOfBusiness: "140", Part: "1", PartPos: NoPartNumber, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0210.140.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                             // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                          // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                             // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                          // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                       // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                        // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                     // 33-42 text
				{Name: "Vertragsstatus", Pos: 43, Len: 1, Table: "anlage-24"},                                // 43 text, values in table anlage-24
				{Name: "Beginn", Pos: 44, Len: 8, Kind: Date},                                                // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 52, Len: 8, Kind: Date},                                            // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                        // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 68, Len: 3, Table: "anlage-3"},                              // 68-70 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 71, Len: 12, Kind: Numeric, Decimals: 2}, // 71-82 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 83, Len: 12, Kind: Numeric, Decimals: 2}, // 83-94 number, 2 decimals
				// Supplement S8 at position 95 (release 2005): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 95, Len: 12, Kind: Numeric},       // 95-106 number, no decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 107, Len: 12, Kind: Numeric, Decimals: 2},    // 107-118 number, 2 decimals
				{Name: "Bedingungen", Pos: 119, Len: 4, Kind: Numeric},                                         // 119-122 number, no decimals
				{Name: "Abschlussprovision", Pos: 123, Len: 5, Kind: Numeric, Decimals: 2},                     // 123-127 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 128, Len: 1, Table: "0052/1/18"}, // 128 text, values in table 0052/1/18
				// Supplement S8 at position 129 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgeprovision", Pos: 129, Len: 5, Kind: Numeric, Decimals: 2},                     // 129-133 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 134, Len: 1, Table: "0052/1/18"}, // 134 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 135, Len: 2, Kind: Numeric},                      // 135-136 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 137, Len: 4, Kind: Numeric, Decimals: 2},                // 137-140 number, 2 decimals
				{Name: "Produktform", Pos: 141, Len: 5},                                                    // 141-145 text
				{Name: "Produktform gültig ab", Pos: 146, Len: 6, Kind: Numeric},                           // 146-151 number, no decimals
				{Name: "Produktname", Pos: 152, Len: 20},                                                   // 152-171 text
				{Name: "Bedingungsbezeichnung", Pos: 172, Len: 20},                                         // 172-191 text
				{Name: "Referenznummer", Pos: 192, Len: 7},                                                 // 192-198 text
				{Name: "Leerstellen", Pos: 199, Len: 58, Filler: true},                                     // 199-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 050, version 2.5. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0210.050.htm
		{
			RecordType: "0210", LineOfBusiness: "050", Part: "1", PartPos: 256, Version: "2.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0210.050.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                               // 33-42 text
				{Name: "Wagniskennziffer", Pos: 43, Len: 3, Kind: Numeric, Table: "anlage-110"},                        // 43-45 number, no decimals, values in table anlage-110
				{Name: "Stärke", Pos: 46, Len: 4, Kind: Numeric, Decimals: 1},                                          // 46-49 number, 1 decimals
				{Name: "Herstellername", Pos: 50, Len: 15},                                                             // 50-64 text
				{Name: "Modellname", Pos: 65, Len: 25},                                                                 // 65-89 text
				{Name: "Hersteller-Schlüssel-Nr.", Pos: 90, Len: 4},                                                    // 90-93 text
				{Name: "Typschlüssel-Nr.", Pos: 94, Len: 3},                                                            // 94-96 text
				{Name: "Fahrzeugidentifizierungsnummer", Pos: 97, Len: 17},                                             // 97-113 text
				{Name: "Amtliches Kennzeichen", Pos: 114, Len: 12},                                                     // 114-125 text
				{Name: "Erstzulassung", Pos: 126, Len: 8, Kind: Date},                                                  // 126-133 date DDMMYYYY, unknown parts as 00
				{Name: "Neupreis in Währungseinheiten", Pos: 134, Len: 7, Kind: Numeric},                               // 134-140 number, no decimals
				{Name: "Mehrwert in Währungseinheiten", Pos: 141, Len: 6, Kind: Numeric},                               // 141-146 number, no decimals
				{Name: "Kennung für ABS-Rabatt", Pos: 147, Len: 1, Table: "0052/1/18"},                                 // 147 text, values in table 0052/1/18
				{Name: "Flottenkennzeichen", Pos: 148, Len: 1, Table: "0052/1/18"},                                     // 148 text, values in table 0052/1/18
				{Name: "Währungsschlüssel", Pos: 149, Len: 3, Table: "anlage-3"},                                       // 149-151 text, values in table anlage-3
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 152, Len: 12, Kind: Numeric, Decimals: 2},            // 152-163 number, 2 decimals
				{Name: "Sicherungsschein", Pos: 164, Len: 1, Table: "0210.050/1/23"},                                   // 164 text, values in table 0210.050/1/23
				{Name: "Sonderbedingungen / Klauseln", Pos: 165, Len: 1, Table: "0052/1/18"},                           // 165 text, values in table 0052/1/18
				{Name: "Sicherungseinrichtung", Pos: 166, Len: 1, Table: "0052/1/18"},                                  // 166 text, values in table 0052/1/18
				{Name: "Klartext Sicherungseinrichtung", Pos: 167, Len: 30},                                            // 167-196 text
				{Name: "Schlüssel Sicherungseinrichtung", Pos: 197, Len: 3},                                            // 197-199 text
				{Name: "Baustein-Gesamtbeitrag 1 in Währungseinheiten", Pos: 200, Len: 12, Kind: Numeric, Decimals: 2}, // 200-211 number, 2 decimals
				{Name: "Baustein-Gesamtbeitrag 2 in Währungseinheiten", Pos: 212, Len: 12, Kind: Numeric, Decimals: 2}, // 212-223 number, 2 decimals
				{Name: "Referenznummer", Pos: 224, Len: 7},                                                             // 224-230 text
				{Name: "Lfd. Nummer", Pos: 231, Len: 4},                                                                // 231-234 text
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 235, Len: 17},                                   // 235-251 text
				{Name: "Saisonkennzeichen", Pos: 252, Len: 4},                                                          // 252-255 text
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                  // 256 number, no decimals
			},
		},
		// Record type 0210, part 2, line of business 050, version 2.5. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0210.050.htm
		{
			RecordType: "0210", LineOfBusiness: "050", Part: "2", PartPos: 256, Version: "2.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0210.050.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                            // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                         // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                            // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                         // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                      // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                       // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                    // 33-42 text
				{Name: "Produktform", Pos: 43, Len: 5},                                                                      // 43-47 text
				{Name: "Produktform gültig ab", Pos: 48, Len: 6, Kind: Numeric},                                             // 48-53 number, no decimals
				{Name: "Fahrzeugart", Pos: 54, Len: 30},                                                                     // 54-83 text
				{Name: "Art des amtlichen Kennzeichens", Pos: 84, Len: 2, Table: "0210.050/2/11"},                           // 84-85 text, values in table 0210.050/2/11
				{Name: "Land des amtl. Kennzeichens", Pos: 86, Len: 3},                                                      // 86-88 text
				{Name: "Baujahr", Pos: 89, Len: 8, Kind: Date},                                                              // 89-96 date DDMMYYYY, unknown parts as 00
				{Name: "Erste Zulassung auf den VN", Pos: 97, Len: 8, Kind: Date},                                           // 97-104 date DDMMYYYY, unknown parts as 00
				{Name: "Art der Zulassung beim Vorbesitzer", Pos: 105, Len: 2, Table: "0210.050/2/15"},                      // 105-106 text, values in table 0210.050/2/15
				{Name: "Anzahl der Vorbesitzer", Pos: 107, Len: 2, Kind: Numeric},                                           // 107-108 number, no decimals
				{Name: "Kaufpreis", Pos: 109, Len: 12, Kind: Numeric, Decimals: 2},                                          // 109-120 number, 2 decimals
				{Name: "Mehrwertgrund", Pos: 121, Len: 30},                                                                  // 121-150 text
				{Name: "Lfd. Personennummer des Sicherungsgläubigers", Pos: 151, Len: 6, Kind: Numeric},                     // 151-156 number, no decimals
				{Name: "Jährliche Fahrleistung", Pos: 157, Len: 6, Kind: Numeric},                                           // 157-162 number, no decimals
				{Name: "Garage", Pos: 163, Len: 2, Table: "0210.050/2/21"},                                                  // 163-164 text, values in table 0210.050/2/21
				{Name: "Nutzungsart", Pos: 165, Len: 2, Table: "0210.050/2/22"},                                             // 165-166 text, values in table 0210.050/2/22
				{Name: "Eigentumsverhältnis (Fahrzeug)", Pos: 167, Len: 1, Table: "0210.050/2/23"},                          // 167 text, values in table 0210.050/2/23
				{Name: "Wohneigentum", Pos: 168, Len: 1, Table: "0210.050/2/24"},                                            // 168 text, values in table 0210.050/2/24
				{Name: "Produktname", Pos: 169, Len: 20},                                                                    // 169-188 text
				{Name: "Kreisgemeindeschlüssel", Pos: 189, Len: 5, Kind: Numeric},                                           // 189-193 number, no decimals
				{Name: "Kreisgemeindeschlüssel Zusatzinformation", Pos: 194, Len: 1, Kind: Numeric, Table: "0210.050/2/27"}, // 194 number, no decimals, values in table 0210.050/2/27
				{Name: "Beginn Versicherungsschutz", Pos: 195, Len: 8, Kind: Date},                                          // 195-202 date DDMMYYYY, unknown parts as 00
				{Name: "Endedatum des Versicherungsschutzes bei roten Kennzeichen", Pos: 203, Len: 8, Kind: Date},           // 203-210 date DDMMYYYY, unknown parts as 00
				{Name: "Gültigkeitsdauer in Tagen bei Kurzzeitkennzeichen", Pos: 211, Len: 2, Kind: Numeric},                // 211-212 number, no decimals
				{Name: "eVB-Nummer", Pos: 213, Len: 7},                                                                      // 213-219 text
				{Name: "Aufbauart", Pos: 220, Len: 2, Kind: Numeric, Table: "0210.050/2/32"},                                // 220-221 number, no decimals, values in table 0210.050/2/32
				{Name: "Gefahrgut", Pos: 222, Len: 1, Kind: Numeric, Table: "0210.050/2/33"},                                // 222 number, no decimals, values in table 0210.050/2/33
				{Name: "Gesamtmasse", Pos: 223, Len: 6, Kind: Numeric},                                                      // 223-228 number, no decimals
				{Name: "Stärkeeinheit", Pos: 229, Len: 1, Kind: Numeric, Table: "0210.050/2/35"},                            // 229 number, no decimals, values in table 0210.050/2/35
				{Name: "Leerstellen", Pos: 230, Len: 26, Filler: true},                                                      // 230-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                       // 256 number, no decimals
			},
		},
		// Record type 0210, part 1, line of business 020, version 1.5. Described in the releases 2005, 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0210.020.htm
		{
			RecordType: "0210", LineOfBusiness: "020", Part: "1", PartPos: 256, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0210.020.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Vertragsform", Pos: 43, Len: 1, Table: "0210.020/1/8"},      // 43 text, values in table 0210.020/1/8
				{Name: "Zahlungsart", Pos: 44, Len: 1, Table: "0210.020/1/9"},       // 44 text, values in table 0210.020/1/9
				{Name: "Berufsschlüssel VN", Pos: 45, Len: 3, Kind: Numeric},        // 45-47 number, no decimals
				{Name: "Beruf - Text", Pos: 48, Len: 30},                            // 48-77 text
				{Name: "1. Referenz Versicherungsschein-Nr.", Pos: 78, Len: 17},     // 78-94 text
				{Name: "2. Referenz Versicherungsschein-Nr.", Pos: 95, Len: 17},     // 95-111 text
				{Name: "3. Referenz Versicherungsschein-Nr.", Pos: 112, Len: 17},    // 112-128 text
				{Name: "Mehrzweckfeld", Pos: 129, Len: 30},                          // 129-158 text
				{Name: "Widerspruch Vorsorgezuschlag", Pos: 159, Len: 1},            // 159 text
				// Supplement S8 at position 160 (release 2005, 2007, 2009): decimals set to 1: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Prozentsatz Vorsorgezuschlag", Pos: 160, Len: 3, Kind: Numeric, Decimals: 1},           // 160-162 number, 1 decimals
				{Name: "Betrag Vorsorgezuschlag", Pos: 163, Len: 12, Kind: Numeric, Decimals: 2},               // 163-174 number, 2 decimals
				{Name: "Summe Vorsorgezuschlag", Pos: 175, Len: 12, Kind: Numeric, Decimals: 2},                // 175-186 number, 2 decimals
				{Name: "Deckungsrückstellung Vorsorgezuschlag", Pos: 187, Len: 12, Kind: Numeric, Decimals: 2}, // 187-198 number, 2 decimals
				{Name: "gültig ab", Pos: 199, Len: 8, Kind: Date},                                              // 199-206 date DDMMYYYY, unknown parts as 00
				{Name: "Wert Zuschreibung Vorsorgezuschlag", Pos: 207, Len: 12, Kind: Numeric, Decimals: 2},    // 207-218 number, 2 decimals
				{Name: "Währungsschlüssel", Pos: 219, Len: 3, Table: "anlage-3"},                               // 219-221 text, values in table anlage-3
				{Name: "Abschlussprovision", Pos: 222, Len: 5, Kind: Numeric, Decimals: 2},                     // 222-226 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 227, Len: 1, Table: "0052/1/18"}, // 227 text, values in table 0052/1/18
				// Supplement S8 at position 228 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgeprovision", Pos: 228, Len: 5, Kind: Numeric, Decimals: 2},                     // 228-232 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 233, Len: 1, Table: "0052/1/18"}, // 233 text, values in table 0052/1/18
				{Name: "Produktform", Pos: 234, Len: 5},                                                    // 234-238 text
				{Name: "Produktform gültig ab", Pos: 239, Len: 6, Kind: Numeric},                           // 239-244 number, no decimals
				{Name: "Leerstellen", Pos: 245, Len: 11, Filler: true},                                     // 245-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                     // 256 text
			},
		},
		// Record type 0210, part 2, line of business 020, version 1.5. Described in the releases 2005, 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0210.020.htm
		{
			RecordType: "0210", LineOfBusiness: "020", Part: "2", PartPos: 256, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0210.020.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Produktname", Pos: 43, Len: 20},                             // 43-62 text
				{Name: "Leerstellen", Pos: 63, Len: 193, Filler: true},              // 63-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                              // 256 text
			},
		},
		// Record type 0210, part 1, line of business 050, version 2.4. Described in the releases 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0210.050.htm
		{
			RecordType: "0210", LineOfBusiness: "050", Part: "1", PartPos: 256, Version: "2.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0210.050.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                               // 33-42 text
				{Name: "Wagniskennziffer", Pos: 43, Len: 3, Kind: Numeric, Table: "anlage-110"},                        // 43-45 number, no decimals, values in table anlage-110
				{Name: "Stärke", Pos: 46, Len: 4, Kind: Numeric, Decimals: 1},                                          // 46-49 number, 1 decimals
				{Name: "Herstellername", Pos: 50, Len: 15},                                                             // 50-64 text
				{Name: "Modellname", Pos: 65, Len: 25},                                                                 // 65-89 text
				{Name: "Hersteller-Schlüssel-Nr.", Pos: 90, Len: 4},                                                    // 90-93 text
				{Name: "Typschlüssel-Nr.", Pos: 94, Len: 3},                                                            // 94-96 text
				{Name: "Fahrzeugidentifizierungsnummer", Pos: 97, Len: 17},                                             // 97-113 text
				{Name: "Amtliches Kennzeichen", Pos: 114, Len: 12},                                                     // 114-125 text
				{Name: "Erstzulassung", Pos: 126, Len: 8, Kind: Date},                                                  // 126-133 date DDMMYYYY, unknown parts as 00
				{Name: "Neupreis in Währungseinheiten", Pos: 134, Len: 7, Kind: Numeric},                               // 134-140 number, no decimals
				{Name: "Mehrwert in Währungseinheiten", Pos: 141, Len: 6, Kind: Numeric},                               // 141-146 number, no decimals
				{Name: "Kennung für ABS-Rabatt", Pos: 147, Len: 1, Table: "0052/1/18"},                                 // 147 text, values in table 0052/1/18
				{Name: "Flottenkennzeichen", Pos: 148, Len: 1, Table: "0052/1/18"},                                     // 148 text, values in table 0052/1/18
				{Name: "Währungsschlüssel", Pos: 149, Len: 3, Table: "anlage-3"},                                       // 149-151 text, values in table anlage-3
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 152, Len: 12, Kind: Numeric, Decimals: 2},            // 152-163 number, 2 decimals
				{Name: "Sicherungsschein", Pos: 164, Len: 1, Table: "0210.050/1/23"},                                   // 164 text, values in table 0210.050/1/23
				{Name: "Sonderbedingungen / Klauseln", Pos: 165, Len: 1, Table: "0052/1/18"},                           // 165 text, values in table 0052/1/18
				{Name: "Sicherungseinrichtung", Pos: 166, Len: 1, Table: "0052/1/18"},                                  // 166 text, values in table 0052/1/18
				{Name: "Klartext Sicherungseinrichtung", Pos: 167, Len: 30},                                            // 167-196 text
				{Name: "Schlüssel Sicherungseinrichtung", Pos: 197, Len: 3},                                            // 197-199 text
				{Name: "Baustein-Gesamtbeitrag 1 in Währungseinheiten", Pos: 200, Len: 12, Kind: Numeric, Decimals: 2}, // 200-211 number, 2 decimals
				{Name: "Baustein-Gesamtbeitrag 2 in Währungseinheiten", Pos: 212, Len: 12, Kind: Numeric, Decimals: 2}, // 212-223 number, 2 decimals
				{Name: "Referenznummer", Pos: 224, Len: 7},                                                             // 224-230 text
				{Name: "Lfd. Nummer", Pos: 231, Len: 4},                                                                // 231-234 text
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 235, Len: 17},                                   // 235-251 text
				{Name: "Saisonkennzeichen", Pos: 252, Len: 4},                                                          // 252-255 text
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                  // 256 number, no decimals
			},
		},
		// Record type 0210, part 2, line of business 050, version 2.4. Described in the releases 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0210.050.htm
		{
			RecordType: "0210", LineOfBusiness: "050", Part: "2", PartPos: 256, Version: "2.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0210.050.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                  // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                               // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                  // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                               // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                            // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                             // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                          // 33-42 text
				{Name: "Produktform", Pos: 43, Len: 5},                                                            // 43-47 text
				{Name: "Produktform gültig ab", Pos: 48, Len: 6, Kind: Numeric},                                   // 48-53 number, no decimals
				{Name: "Fahrzeugart", Pos: 54, Len: 30},                                                           // 54-83 text
				{Name: "Art des amtlichen Kennzeichens", Pos: 84, Len: 2, Table: "0210.050/2/11"},                 // 84-85 text, values in table 0210.050/2/11
				{Name: "Land des amtl. Kennzeichens", Pos: 86, Len: 3},                                            // 86-88 text
				{Name: "Baujahr", Pos: 89, Len: 8, Kind: Date},                                                    // 89-96 date DDMMYYYY, unknown parts as 00
				{Name: "Erste Zulassung auf den VN", Pos: 97, Len: 8, Kind: Date},                                 // 97-104 date DDMMYYYY, unknown parts as 00
				{Name: "Art der Zulassung beim Vorbesitzer", Pos: 105, Len: 2, Table: "0210.050/2/15"},            // 105-106 text, values in table 0210.050/2/15
				{Name: "Anzahl der Vorbesitzer", Pos: 107, Len: 2, Kind: Numeric},                                 // 107-108 number, no decimals
				{Name: "Kaufpreis", Pos: 109, Len: 12, Kind: Numeric, Decimals: 2},                                // 109-120 number, 2 decimals
				{Name: "Mehrwertgrund", Pos: 121, Len: 30},                                                        // 121-150 text
				{Name: "Lfd. Personennummer des Sicherungsgläubigers", Pos: 151, Len: 6, Kind: Numeric},           // 151-156 number, no decimals
				{Name: "Jährliche Fahrleistung", Pos: 157, Len: 6, Kind: Numeric},                                 // 157-162 number, no decimals
				{Name: "Garage", Pos: 163, Len: 2, Table: "0210.050/2/21"},                                        // 163-164 text, values in table 0210.050/2/21
				{Name: "Nutzungsart", Pos: 165, Len: 2, Table: "0210.050/2/22"},                                   // 165-166 text, values in table 0210.050/2/22
				{Name: "Eigentumsverhältnis (Fahrzeug)", Pos: 167, Len: 1, Table: "0210.050/2/23"},                // 167 text, values in table 0210.050/2/23
				{Name: "Wohneigentum", Pos: 168, Len: 1, Table: "0210.050/2/24"},                                  // 168 text, values in table 0210.050/2/24
				{Name: "Produktname", Pos: 169, Len: 20},                                                          // 169-188 text
				{Name: "Kreisgemeindeschlüssel", Pos: 189, Len: 5, Kind: Numeric},                                 // 189-193 number, no decimals
				{Name: "Zulassungsstellenkennziffer", Pos: 194, Len: 1, Kind: Numeric},                            // 194 number, no decimals
				{Name: "Beginn Versicherungsschutz", Pos: 195, Len: 8, Kind: Date},                                // 195-202 date DDMMYYYY, unknown parts as 00
				{Name: "Endedatum des Versicherungsschutzes bei roten Kennzeichen", Pos: 203, Len: 8, Kind: Date}, // 203-210 date DDMMYYYY, unknown parts as 00
				{Name: "Gültigkeitsdauer in Tagen bei Kurzzeitkennzeichen", Pos: 211, Len: 2, Kind: Numeric},      // 211-212 number, no decimals
				{Name: "eVB-Nummer", Pos: 213, Len: 7},                                                            // 213-219 text
				{Name: "Leerstellen", Pos: 220, Len: 36, Filler: true},                                            // 220-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                             // 256 number, no decimals
			},
		},
		// Record type 0210, part 1, line of business 010, version 1.7. Described in the releases 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0210.010.htm
		{
			RecordType: "0210", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "1.7",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0210.010.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                  // 33-42 text
				{Name: "Kennzeichen Vertragsentstehung", Pos: 43, Len: 1, Table: "0210.550/1/12"},                         // 43 text, values in table 0210.550/1/12
				{Name: "Währungsschlüssel", Pos: 44, Len: 3, Table: "anlage-3"},                                           // 44-46 text, values in table anlage-3
				{Name: "Beitragsdepot", Pos: 47, Len: 1, Table: "0052/1/18"},                                              // 47 text, values in table 0052/1/18
				{Name: "Risikovorlauf", Pos: 48, Len: 1, Table: "0052/1/18"},                                              // 48 text, values in table 0052/1/18
				{Name: "Vorlaufsumme in Währungseinheiten", Pos: 49, Len: 12, Kind: Numeric},                              // 49-60 number, no decimals
				{Name: "Verkürzte Beitragszahlungsdauer", Pos: 61, Len: 2, Kind: Numeric},                                 // 61-62 number, no decimals
				{Name: "besonderer Verwendungszweck", Pos: 63, Len: 1, Table: "0210.010/1/14"},                            // 63 text, values in table 0210.010/1/14
				{Name: "Vertragsform", Pos: 64, Len: 1, Kind: Numeric, Table: "0210.550/1/16"},                            // 64 number, no decimals, values in table 0210.550/1/16
				{Name: "Gruppenart", Pos: 65, Len: 40},                                                                    // 65-104 text
				{Name: "Name des mitversicherten Kindes", Pos: 105, Len: 20},                                              // 105-124 text
				{Name: "Abschlussprovision", Pos: 125, Len: 5, Kind: Numeric, Decimals: 2},                                // 125-129 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 130, Len: 1, Table: "0052/1/18"},            // 130 text, values in table 0052/1/18
				{Name: "Bestandspflegeprovision", Pos: 131, Len: 5, Kind: Numeric, Decimals: 2},                           // 131-135 number, 2 decimals
				{Name: "Kennzeichen für abweichende Bestandspflegeprovision", Pos: 136, Len: 1, Table: "0052/1/18"},       // 136 text, values in table 0052/1/18
				{Name: "Art des Drittrechts", Pos: 137, Len: 2, Table: "0210.010/1/22"},                                   // 137-138 text, values in table 0210.010/1/22
				{Name: "Aktuelle Beitragsdepotsumme in Währungseinheiten", Pos: 139, Len: 12, Kind: Numeric, Decimals: 2}, // 139-150 number, 2 decimals
				{Name: "Zahlungsanfang", Pos: 151, Len: 8, Kind: Date},                                                    // 151-158 date DDMMYYYY, unknown parts as 00
				{Name: "Zuzahlungsrecht", Pos: 159, Len: 1, Table: "0052/1/18"},                                           // 159 text, values in table 0052/1/18
				{Name: "Zuzahlungsbetrag in Währungseinheiten", Pos: 160, Len: 12, Kind: Numeric, Decimals: 2},            // 160-171 number, 2 decimals
				{Name: "Zuzahlungsdatum", Pos: 172, Len: 8, Kind: Date},                                                   // 172-179 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Gesamtbeitrag in Währungseinheiten", Pos: 180, Len: 12, Kind: Numeric, Decimals: 2},   // 180-191 number, 2 decimals
				{Name: "Zahlungsweise des zukünftigen Gesamtbeitrags", Pos: 192, Len: 1, Table: "anlage-14"},              // 192 text, values in table anlage-14
				{Name: "Beitragsumstellungsdatum", Pos: 193, Len: 8, Kind: Date},                                          // 193-200 date DDMMYYYY, unknown parts as 00
				{Name: "Beitragsumstellungsgrund", Pos: 201, Len: 2, Table: "anlage-6"},                                   // 201-202 text, values in table anlage-6
				{Name: "1. Referenz-Versicherungsscheinnummer", Pos: 203, Len: 17},                                        // 203-219 text
				{Name: "2. Referenz-Versicherungsscheinnummer", Pos: 220, Len: 17},                                        // 220-236 text
				{Name: "3. Referenz-Versicherungsscheinnummer", Pos: 237, Len: 17},                                        // 237-253 text
				{Name: "Weitere Referenznummern", Pos: 254, Len: 1, Table: "0052/1/18"},                                   // 254 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 255, Len: 1, Filler: true},                                                     // 255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                     // 256 number, no decimals
			},
		},
		// Record type 0210, part 2, line of business 010, version 1.7. Described in the releases 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0210.010.htm
		{
			RecordType: "0210", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "1.7",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0210.010.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                   // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                   // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                             // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                              // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                           // 33-42 text
				{Name: "Betriebliche Altersversorgung", Pos: 43, Len: 1, Table: "0210.010/2/8"},    // 43 text, values in table 0210.010/2/8
				{Name: "Unverfallbarkeit", Pos: 44, Len: 1, Table: "0052/1/18"},                    // 44 text, values in table 0052/1/18
				{Name: "Diensteintrittsdatum", Pos: 45, Len: 8, Kind: Date},                        // 45-52 date DDMMYYYY, unknown parts as 00
				{Name: "Bilanzmonat Arbeitgeber", Pos: 53, Len: 2, Kind: Numeric},                  // 53-54 number, no decimals
				{Name: "Produktbeschreibung", Pos: 55, Len: 30},                                    // 55-84 text
				{Name: "Kapitalertragsteuerpflicht", Pos: 85, Len: 1, Table: "0052/1/18"},          // 85 text, values in table 0052/1/18
				{Name: "Produktform", Pos: 86, Len: 5},                                             // 86-90 text
				{Name: "Produktform gültig ab", Pos: 91, Len: 6, Kind: Numeric},                    // 91-96 number, no decimals
				{Name: "Produktname", Pos: 97, Len: 20},                                            // 97-116 text
				{Name: "Art der steuerlichen Förderung", Pos: 117, Len: 1, Table: "0210.010/2/17"}, // 117 text, values in table 0210.010/2/17
				{Name: "Finanzierungsart", Pos: 118, Len: 1, Table: "0210.010/2/18"},               // 118 text, values in table 0210.010/2/18
				{Name: "Durchführungsweg", Pos: 119, Len: 1, Table: "0210.010/2/19"},               // 119 text, values in table 0210.010/2/19
				{Name: "Finanzierung der Zusage", Pos: 120, Len: 1, Table: "0210.010/2/20"},        // 120 text, values in table 0210.010/2/20
				{Name: "Unterstützungskasse Schlüssel", Pos: 121, Len: 4},                          // 121-124 text
				{Name: "Unterstützungskasse Name", Pos: 125, Len: 40},                              // 125-164 text
				{Name: "Trägerunternehmen Schlüssel", Pos: 165, Len: 4},                            // 165-168 text
				{Name: "Trägerunternehmen Name", Pos: 169, Len: 40},                                // 169-208 text
				{Name: "Kollektiv-Nr.", Pos: 209, Len: 15},                                         // 209-223 text
				{Name: "Leerstellen", Pos: 224, Len: 32, Filler: true},                             // 224-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                              // 256 number, no decimals
			},
		},
		// Record type 0210, part 1, line of business 170, version 1.4. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0210.170.htm
		{
			RecordType: "0210", LineOfBusiness: "170", Part: "1", PartPos: 43, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0210.170.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                             // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                          // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                             // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                          // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                       // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                        // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                     // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                         // 43 number, no decimals
				{Name: "Vertragsstatus", Pos: 44, Len: 1, Table: "anlage-24"},                                // 44 text, values in table anlage-24
				{Name: "Beginn", Pos: 45, Len: 8, Kind: Date},                                                // 45-52 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 53, Len: 8, Kind: Date},                                            // 53-60 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 61, Len: 8, Kind: Date},                                        // 61-68 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 69, Len: 3, Table: "anlage-3"},                              // 69-71 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 72, Len: 12, Kind: Numeric, Decimals: 2}, // 72-83 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 84, Len: 12, Kind: Numeric, Decimals: 2}, // 84-95 number, 2 decimals
				// Supplement S8 at position 96 (release 2005): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 96, Len: 12, Kind: Numeric},       // 96-107 number, no decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 108, Len: 12, Kind: Numeric, Decimals: 2},    // 108-119 number, 2 decimals
				{Name: "Branchenschlüssel gem. Risikostatistik", Pos: 120, Len: 3, Table: "anlage-47"},         // 120-122 text, values in table anlage-47
				{Name: "Art der allgemeinen Versicherungsbedingungen", Pos: 123, Len: 1},                       // 123 text
				{Name: "Allgemeine Versicherungsbedingungen", Pos: 124, Len: 4, Kind: Numeric},                 // 124-127 number, no decimals
				{Name: "Abschlussprovision", Pos: 128, Len: 5, Kind: Numeric, Decimals: 2},                     // 128-132 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 133, Len: 1, Table: "0052/1/18"}, // 133 text, values in table 0052/1/18
				// Supplement S8 at position 134 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgeprovision", Pos: 134, Len: 5, Kind: Numeric, Decimals: 2},                               // 134-138 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 139, Len: 1, Table: "0052/1/18"},           // 139 text, values in table 0052/1/18
				{Name: "Gewinnbeteiligung / Schadenverlaufsabhängiger Rabatt", Pos: 140, Len: 1, Table: "0052/1/18"}, // 140 text, values in table 0052/1/18
				{Name: "Prämienrückgewähr", Pos: 141, Len: 1, Table: "0052/1/18"},                                    // 141 text, values in table 0052/1/18
				{Name: "Prämienstundung", Pos: 142, Len: 1, Table: "0052/1/18"},                                      // 142 text, values in table 0052/1/18
				{Name: "Fristüberwachung", Pos: 143, Len: 1, Table: "0052/1/18"},                                     // 143 text, values in table 0052/1/18
				{Name: "Sicherungsschein", Pos: 144, Len: 1, Table: "0052/1/18"},                                     // 144 text, values in table 0052/1/18
				{Name: "Selbstbehalt", Pos: 145, Len: 1, Table: "0052/1/18"},                                         // 145 text, values in table 0052/1/18
				{Name: "Höchstentschädigung", Pos: 146, Len: 1, Table: "0052/1/18"},                                  // 146 text, values in table 0052/1/18
				{Name: "Pauschalversicherung", Pos: 147, Len: 1, Table: "0052/1/18"},                                 // 147 text, values in table 0052/1/18
				{Name: "Basisjahr", Pos: 148, Len: 4, Kind: Numeric},                                                 // 148-151 number, no decimals
				{Name: "Prämienfaktor", Pos: 152, Len: 6, Kind: Numeric, Decimals: 4},                                // 152-157 number, 4 decimals
				{Name: "Summenfaktor", Pos: 158, Len: 6, Kind: Numeric, Decimals: 4},                                 // 158-163 number, 4 decimals
				{Name: "Prämiensatz in Promille", Pos: 164, Len: 6, Kind: Numeric, Decimals: 3},                      // 164-169 number, 3 decimals
				{Name: "Info-Feld 1", Pos: 170, Len: 20},                                                             // 170-189 text
				{Name: "Info-Feld 2", Pos: 190, Len: 20},                                                             // 190-209 text
				{Name: "Info-Feld 3", Pos: 210, Len: 20},                                                             // 210-229 text
				{Name: "Vertragsdauer", Pos: 230, Len: 1, Kind: Numeric, Table: "anlage-46"},                         // 230 number, no decimals, values in table anlage-46
				{Name: "Vertragsform", Pos: 231, Len: 1, Kind: Numeric, Table: "anlage-50"},                          // 231 number, no decimals, values in table anlage-50
				{Name: "Restlaufzeit des Vertrages", Pos: 232, Len: 2, Kind: Numeric},                                // 232-233 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 234, Len: 4, Kind: Numeric, Decimals: 2},                          // 234-237 number, 2 decimals
				{Name: "Produktform", Pos: 238, Len: 5},                                                              // 238-242 text
				{Name: "Produktform gültig ab", Pos: 243, Len: 6, Kind: Numeric},                                     // 243-248 number, no decimals
				{Name: "Leerstellen", Pos: 249, Len: 8, Filler: true},                                                // 249-256 filler, blank
			},
		},
		// Record type 0210, part 2, line of business 170, version 1.4. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0210.170.htm
		{
			RecordType: "0210", LineOfBusiness: "170", Part: "2", PartPos: 43, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0210.170.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                // 43 number, no decimals
				{Name: "Produktname", Pos: 44, Len: 20},                             // 44-63 text
				{Name: "Referenznummer", Pos: 64, Len: 7},                           // 64-70 text
				{Name: "Leerstellen", Pos: 71, Len: 186, Filler: true},              // 71-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 190, version 1.5. Described in the releases 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0210.190.htm
		{
			RecordType: "0210", LineOfBusiness: "190", Part: "1", PartPos: 43, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0210.190.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                            // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                       // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                           // 43 number, no decimals
				{Name: "GDV-Spartenschlüssel", Pos: 44, Len: 2, Kind: Numeric},                                 // 44-45 number, no decimals
				{Name: "Art der Vermittlernummer", Pos: 46, Len: 1, Table: "0210.190/1/10"},                    // 46 text, values in table 0210.190/1/10
				{Name: "Vermittlernummer", Pos: 47, Len: 17},                                                   // 47-63 text
				{Name: "Versicherungsscheinnummer des Vermittlers", Pos: 64, Len: 17},                          // 64-80 text
				{Name: "Vertragsstatus", Pos: 81, Len: 1, Table: "anlage-24"},                                  // 81 text, values in table anlage-24
				{Name: "Beginn", Pos: 82, Len: 8, Kind: Date},                                                  // 82-89 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluß", Pos: 90, Len: 8, Kind: Date},                                               // 90-97 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 98, Len: 8, Kind: Date},                                          // 98-105 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel für Gesamtversicherungssumme", Pos: 106, Len: 3, Table: "anlage-3"},  // 106-108 text, values in table anlage-3
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 109, Len: 12, Kind: Numeric},      // 109-120 number, no decimals
				{Name: "Währungsschlüssel für Prämien", Pos: 121, Len: 3, Table: "anlage-3"},                   // 121-123 text, values in table anlage-3
				{Name: "Basisprämie in Währungseinheiten", Pos: 124, Len: 12, Kind: Numeric, Decimals: 2},      // 124-135 number, 2 decimals
				{Name: "Zuschlagsprämie in Währungseinheiten", Pos: 136, Len: 12, Kind: Numeric, Decimals: 2},  // 136-147 number, 2 decimals
				{Name: "Abschlagsprämie in Währungseinheiten", Pos: 148, Len: 12, Kind: Numeric, Decimals: 2},  // 148-159 number, 2 decimals
				{Name: "Gesamtprämie in Währungseinheiten", Pos: 160, Len: 12, Kind: Numeric, Decimals: 2},     // 160-171 number, 2 decimals
				{Name: "Abschlussprovision in %", Pos: 172, Len: 5, Kind: Numeric, Decimals: 2},                // 172-176 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 177, Len: 1, Table: "0052/1/18"}, // 177 text, values in table 0052/1/18
				{Name: "Folgeprovision in %", Pos: 178, Len: 5, Kind: Numeric, Decimals: 2},                    // 178-182 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 183, Len: 1, Table: "0052/1/18"},     // 183 text, values in table 0052/1/18
				{Name: "Pool", Pos: 184, Len: 1, Table: "0052/1/18"},                                           // 184 text, values in table 0052/1/18
				{Name: "Sicherungsschein", Pos: 185, Len: 1, Table: "0052/1/18"},                               // 185 text, values in table 0052/1/18
				{Name: "Prolongationsklausel", Pos: 186, Len: 1, Table: "0210.190/1/30"},                       // 186 text, values in table 0210.190/1/30
				{Name: "Prolongationsfrist", Pos: 187, Len: 3, Kind: Numeric},                                  // 187-189 number, no decimals
				{Name: "Abrechnung durch", Pos: 190, Len: 1, Table: "0210.190/1/32"},                           // 190 text, values in table 0210.190/1/32
				{Name: "Versicherungsteuerabführung", Pos: 191, Len: 1, Table: "0210.190/1/33"},                // 191 text, values in table 0210.190/1/33
				{Name: "Schadenabhängiger Rabatt", Pos: 192, Len: 1, Table: "0052/1/18"},                       // 192 text, values in table 0052/1/18
				{Name: "Gewinnabrechnung", Pos: 193, Len: 1, Table: "0052/1/18"},                               // 193 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 194, Len: 2, Kind: Numeric},                          // 194-195 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 196, Len: 4, Kind: Numeric, Decimals: 2},                    // 196-199 number, 2 decimals
				{Name: "Produktform", Pos: 200, Len: 5},                                                        // 200-204 text
				{Name: "Produktform gültig ab", Pos: 205, Len: 6, Kind: Numeric},                               // 205-210 number, no decimals
				{Name: "Produktname", Pos: 211, Len: 20},                                                       // 211-230 text
				{Name: "Referenznummer", Pos: 231, Len: 7},                                                     // 231-237 text
				{Name: "Leerstellen", Pos: 238, Len: 19, Filler: true},                                         // 238-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 030, version 1.7. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0210.030.htm
		{
			RecordType: "0210", LineOfBusiness: "030", Part: "1", PartPos: NoPartNumber, Version: "1.7",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0210.030.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                              // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                              // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                           // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                        // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                         // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                      // 33-42 text
				{Name: "Vertragsstatus", Pos: 43, Len: 1, Table: "anlage-24"},                                 // 43 text, values in table anlage-24
				{Name: "Beginn", Pos: 44, Len: 8, Kind: Date},                                                 // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 52, Len: 8, Kind: Date},                                             // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                         // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "Allgemeine Versicherungsbedingungen", Pos: 68, Len: 4, Kind: Numeric},                 // 68-71 number, no decimals
				{Name: "Sonderbedingungen", Pos: 72, Len: 1, Table: "0052/1/18"},                              // 72 text, values in table 0052/1/18
				{Name: "Beitragsrückgewähr", Pos: 73, Len: 1, Table: "0052/1/18"},                             // 73 text, values in table 0052/1/18
				{Name: "Dynamik", Pos: 74, Len: 1, Table: "0052/1/18"},                                        // 74 text, values in table 0052/1/18
				{Name: "Dynamik in %", Pos: 75, Len: 5, Kind: Numeric, Decimals: 3},                           // 75-79 number, 3 decimals
				{Name: "Letzte Erhöhung", Pos: 80, Len: 6, Kind: Numeric},                                     // 80-85 number, no decimals
				{Name: "Nächste Erhöhung", Pos: 86, Len: 6, Kind: Numeric},                                    // 86-91 number, no decimals
				{Name: "Beitragsregulierung", Pos: 92, Len: 1, Table: "0052/1/18"},                            // 92 text, values in table 0052/1/18
				{Name: "Währungsschlüssel", Pos: 93, Len: 3, Table: "anlage-3"},                               // 93-95 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 96, Len: 12, Kind: Numeric, Decimals: 2},  // 96-107 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 108, Len: 12, Kind: Numeric, Decimals: 2}, // 108-119 number, 2 decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 120, Len: 12, Kind: Numeric, Decimals: 2},   // 120-131 number, 2 decimals
				{Name: "Abschlussprovision", Pos: 132, Len: 5, Kind: Numeric, Decimals: 2},                    // 132-136 number, 2 decimals
				// Supplement S8 at position 137 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgeprovision", Pos: 137, Len: 5, Kind: Numeric, Decimals: 2},                         // 137-141 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 142, Len: 1, Table: "0052/1/18"}, // 142 text, values in table 0052/1/18
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 143, Len: 1, Table: "0052/1/18"},     // 143 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 144, Len: 2, Kind: Numeric},                          // 144-145 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 146, Len: 4, Kind: Numeric, Decimals: 2},                    // 146-149 number, 2 decimals
				{Name: "Tarifbezeichnung", Pos: 150, Len: 30},                                                  // 150-179 text
				{Name: "Erhöhungsart Dynamik", Pos: 180, Len: 1, Table: "anlage-72"},                           // 180 text, values in table anlage-72
				{Name: "Referenz-Versicherungsscheinnummer", Pos: 181, Len: 17},                                // 181-197 text
				{Name: "Weitere Referenznummern", Pos: 198, Len: 1, Table: "0052/1/18"},                        // 198 text, values in table 0052/1/18
				{Name: "Produktform", Pos: 199, Len: 5},                                                        // 199-203 text
				{Name: "Produktform gültig ab", Pos: 204, Len: 6, Kind: Numeric},                               // 204-209 number, no decimals
				{Name: "Produktname", Pos: 210, Len: 20},                                                       // 210-229 text
				{Name: "Referenznummer", Pos: 230, Len: 7},                                                     // 230-236 text
				{Name: "Leerstellen", Pos: 237, Len: 20, Filler: true},                                         // 237-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 050, version 2.3. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0210.050.htm
		{
			RecordType: "0210", LineOfBusiness: "050", Part: "1", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0210.050.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                               // 33-42 text
				{Name: "Wagniskennziffer", Pos: 43, Len: 3, Kind: Numeric, Table: "anlage-110"},                        // 43-45 number, no decimals, values in table anlage-110
				{Name: "Stärke", Pos: 46, Len: 4, Kind: Numeric, Decimals: 1},                                          // 46-49 number, 1 decimals
				{Name: "Herstellername", Pos: 50, Len: 15},                                                             // 50-64 text
				{Name: "Modellname", Pos: 65, Len: 25},                                                                 // 65-89 text
				{Name: "Hersteller-Schlüssel-Nr.", Pos: 90, Len: 4},                                                    // 90-93 text
				{Name: "Typschlüssel-Nr.", Pos: 94, Len: 3},                                                            // 94-96 text
				{Name: "Fahrzeugidentifizierungsnummer", Pos: 97, Len: 17},                                             // 97-113 text
				{Name: "Amtliches Kennzeichen", Pos: 114, Len: 12},                                                     // 114-125 text
				{Name: "Erstzulassung", Pos: 126, Len: 8, Kind: Date},                                                  // 126-133 date DDMMYYYY, unknown parts as 00
				{Name: "Neupreis in Währungseinheiten", Pos: 134, Len: 7, Kind: Numeric},                               // 134-140 number, no decimals
				{Name: "Mehrwert in Währungseinheiten", Pos: 141, Len: 6, Kind: Numeric},                               // 141-146 number, no decimals
				{Name: "Kennung für ABS-Rabatt", Pos: 147, Len: 1, Table: "0052/1/18"},                                 // 147 text, values in table 0052/1/18
				{Name: "Flottenkennzeichen", Pos: 148, Len: 1, Table: "0052/1/18"},                                     // 148 text, values in table 0052/1/18
				{Name: "Währungsschlüssel", Pos: 149, Len: 3, Table: "anlage-3"},                                       // 149-151 text, values in table anlage-3
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 152, Len: 12, Kind: Numeric, Decimals: 2},            // 152-163 number, 2 decimals
				{Name: "Sicherungsschein", Pos: 164, Len: 1, Table: "0210.050/1/23"},                                   // 164 text, values in table 0210.050/1/23
				{Name: "Sonderbedingungen / Klauseln", Pos: 165, Len: 1, Table: "0052/1/18"},                           // 165 text, values in table 0052/1/18
				{Name: "Sicherungseinrichtung", Pos: 166, Len: 1, Table: "0052/1/18"},                                  // 166 text, values in table 0052/1/18
				{Name: "Klartext Sicherungseinrichtung", Pos: 167, Len: 30},                                            // 167-196 text
				{Name: "Schlüssel Sicherungseinrichtung", Pos: 197, Len: 3},                                            // 197-199 text
				{Name: "Baustein-Gesamtbeitrag 1 in Währungseinheiten", Pos: 200, Len: 12, Kind: Numeric, Decimals: 2}, // 200-211 number, 2 decimals
				{Name: "Baustein-Gesamtbeitrag 2 in Währungseinheiten", Pos: 212, Len: 12, Kind: Numeric, Decimals: 2}, // 212-223 number, 2 decimals
				{Name: "Referenznummer", Pos: 224, Len: 7},                                                             // 224-230 text
				{Name: "Lfd. Nummer", Pos: 231, Len: 4},                                                                // 231-234 text
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 235, Len: 17},                                   // 235-251 text
				{Name: "Saisonkennzeichen", Pos: 252, Len: 4},                                                          // 252-255 text
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                  // 256 number, no decimals
			},
		},
		// Record type 0210, part 2, line of business 050, version 2.3. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0210.050.htm
		{
			RecordType: "0210", LineOfBusiness: "050", Part: "2", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0210.050.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                // 33-42 text
				{Name: "Produktform", Pos: 43, Len: 5},                                                  // 43-47 text
				{Name: "Produktform gültig ab", Pos: 48, Len: 6, Kind: Numeric},                         // 48-53 number, no decimals
				{Name: "Fahrzeugart", Pos: 54, Len: 30},                                                 // 54-83 text
				{Name: "Art des amtlichen Kennzeichens", Pos: 84, Len: 2, Table: "0210.050/2/11"},       // 84-85 text, values in table 0210.050/2/11
				{Name: "Land des amtl. Kennzeichens", Pos: 86, Len: 3},                                  // 86-88 text
				{Name: "Baujahr", Pos: 89, Len: 8, Kind: Date},                                          // 89-96 date DDMMYYYY, unknown parts as 00
				{Name: "Erste Zulassung auf den VN", Pos: 97, Len: 8, Kind: Date},                       // 97-104 date DDMMYYYY, unknown parts as 00
				{Name: "Art der Zulassung beim Vorbesitzer", Pos: 105, Len: 2, Table: "0210.050/2/15"},  // 105-106 text, values in table 0210.050/2/15
				{Name: "Anzahl der Vorbesitzer", Pos: 107, Len: 2, Kind: Numeric},                       // 107-108 number, no decimals
				{Name: "Kaufpreis", Pos: 109, Len: 12, Kind: Numeric, Decimals: 2},                      // 109-120 number, 2 decimals
				{Name: "Mehrwertgrund", Pos: 121, Len: 30},                                              // 121-150 text
				{Name: "Lfd. Personennummer des Sicherungsgläubigers", Pos: 151, Len: 6, Kind: Numeric}, // 151-156 number, no decimals
				{Name: "Jährliche Fahrleistung", Pos: 157, Len: 6, Kind: Numeric},                       // 157-162 number, no decimals
				{Name: "Garage", Pos: 163, Len: 2, Table: "0210.050/2/21"},                              // 163-164 text, values in table 0210.050/2/21
				{Name: "Nutzungsart", Pos: 165, Len: 2, Table: "0210.050/2/22"},                         // 165-166 text, values in table 0210.050/2/22
				{Name: "Eigentumsverhältnis (Fahrzeug)", Pos: 167, Len: 1, Table: "0210.050/2/23"},      // 167 text, values in table 0210.050/2/23
				{Name: "Wohneigentum", Pos: 168, Len: 1, Table: "0210.050/2/24"},                        // 168 text, values in table 0210.050/2/24
				{Name: "Produktname", Pos: 169, Len: 20},                                                // 169-188 text
				{Name: "Leerstellen", Pos: 189, Len: 67, Filler: true},                                  // 189-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                   // 256 number, no decimals
			},
		},
		// Record type 0210, part 1, line of business 010, version 1.6. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0210.010.htm
		{
			RecordType: "0210", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0210.010.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                            // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                       // 33-42 text
				{Name: "Kennzeichen Vertragsentstehung", Pos: 43, Len: 1, Table: "0210.550/1/12"},              // 43 text, values in table 0210.550/1/12
				{Name: "Währungsschlüssel", Pos: 44, Len: 3, Table: "anlage-3"},                                // 44-46 text, values in table anlage-3
				{Name: "Beitragsdepot", Pos: 47, Len: 1, Table: "0052/1/18"},                                   // 47 text, values in table 0052/1/18
				{Name: "Risikovorlauf", Pos: 48, Len: 1, Table: "0052/1/18"},                                   // 48 text, values in table 0052/1/18
				{Name: "Vorlaufsumme in Währungseinheiten", Pos: 49, Len: 12, Kind: Numeric, Decimals: 2},      // 49-60 number, 2 decimals
				{Name: "Verkürzte Beitragszahlungsdauer", Pos: 61, Len: 2, Kind: Numeric},                      // 61-62 number, no decimals
				{Name: "besonderer Verwendungszweck", Pos: 63, Len: 1, Table: "0210.010/1/14"},                 // 63 text, values in table 0210.010/1/14
				{Name: "Vertragsform", Pos: 64, Len: 1, Kind: Numeric, Table: "0210.550/1/16"},                 // 64 number, no decimals, values in table 0210.550/1/16
				{Name: "Gruppenart", Pos: 65, Len: 40},                                                         // 65-104 text
				{Name: "Name des mitversicherten Kindes", Pos: 105, Len: 20},                                   // 105-124 text
				{Name: "Abschlussprovision", Pos: 125, Len: 5, Kind: Numeric, Decimals: 2},                     // 125-129 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 130, Len: 1, Table: "0052/1/18"}, // 130 text, values in table 0052/1/18
				// Supplement S8 at position 131 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Bestandspflegeprovision", Pos: 131, Len: 5, Kind: Numeric, Decimals: 2},                           // 131-135 number, 2 decimals
				{Name: "Kennzeichen für abweichende Bestandspflegeprovision", Pos: 136, Len: 1, Table: "0052/1/18"},       // 136 text, values in table 0052/1/18
				{Name: "Art des Drittrechts", Pos: 137, Len: 2, Table: "0210.010/1/22"},                                   // 137-138 text, values in table 0210.010/1/22
				{Name: "Aktuelle Beitragsdepotsumme in Währungseinheiten", Pos: 139, Len: 12, Kind: Numeric, Decimals: 2}, // 139-150 number, 2 decimals
				{Name: "Zahlungsanfang", Pos: 151, Len: 8, Kind: Date},                                                    // 151-158 date DDMMYYYY, unknown parts as 00
				{Name: "Zuzahlungsrecht", Pos: 159, Len: 1, Table: "0052/1/18"},                                           // 159 text, values in table 0052/1/18
				{Name: "Zuzahlungsbetrag in Währungseinheiten", Pos: 160, Len: 12, Kind: Numeric, Decimals: 2},            // 160-171 number, 2 decimals
				{Name: "Zuzahlungsdatum", Pos: 172, Len: 8, Kind: Date},                                                   // 172-179 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Gesamtbeitrag in Währungseinheiten", Pos: 180, Len: 12, Kind: Numeric, Decimals: 2},   // 180-191 number, 2 decimals
				{Name: "Zahlungsweise des zukünftigen Gesamtbeitrags", Pos: 192, Len: 1, Table: "anlage-14"},              // 192 text, values in table anlage-14
				{Name: "Beitragsumstellungsdatum", Pos: 193, Len: 8, Kind: Date},                                          // 193-200 date DDMMYYYY, unknown parts as 00
				{Name: "Beitragsumstellungsgrund", Pos: 201, Len: 2, Table: "anlage-6"},                                   // 201-202 text, values in table anlage-6
				{Name: "1. Referenz-Versicherungsscheinnummer", Pos: 203, Len: 17},                                        // 203-219 text
				{Name: "2. Referenz-Versicherungsscheinnummer", Pos: 220, Len: 17},                                        // 220-236 text
				{Name: "3. Referenz-Versicherungsscheinnummer", Pos: 237, Len: 17},                                        // 237-253 text
				{Name: "Weitere Referenznummern", Pos: 254, Len: 1, Table: "0052/1/18"},                                   // 254 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 255, Len: 1, Filler: true},                                                     // 255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                     // 256 number, no decimals
			},
		},
		// Record type 0210, part 2, line of business 010, version 1.6. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0210.010.htm
		{
			RecordType: "0210", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0210.010.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                   // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                   // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                             // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                              // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                           // 33-42 text
				{Name: "Betriebliche Altersversorgung", Pos: 43, Len: 1, Table: "0210.010/2/8"},    // 43 text, values in table 0210.010/2/8
				{Name: "Unverfallbarkeit", Pos: 44, Len: 1, Table: "0052/1/18"},                    // 44 text, values in table 0052/1/18
				{Name: "Diensteintrittsdatum", Pos: 45, Len: 8, Kind: Date},                        // 45-52 date DDMMYYYY, unknown parts as 00
				{Name: "Bilanzmonat Arbeitgeber", Pos: 53, Len: 2, Kind: Numeric},                  // 53-54 number, no decimals
				{Name: "Produktbeschreibung", Pos: 55, Len: 30},                                    // 55-84 text
				{Name: "Kapitalertragsteuerpflicht", Pos: 85, Len: 1, Table: "0052/1/18"},          // 85 text, values in table 0052/1/18
				{Name: "Produktform", Pos: 86, Len: 5},                                             // 86-90 text
				{Name: "Produktform gültig ab", Pos: 91, Len: 6, Kind: Numeric},                    // 91-96 number, no decimals
				{Name: "Produktname", Pos: 97, Len: 20},                                            // 97-116 text
				{Name: "Art der steuerlichen Förderung", Pos: 117, Len: 1, Table: "0210.010/2/17"}, // 117 text, values in table 0210.010/2/17
				{Name: "Finanzierungsart", Pos: 118, Len: 1, Table: "0210.010/2/18"},               // 118 text, values in table 0210.010/2/18
				{Name: "Durchführungsweg", Pos: 119, Len: 1, Table: "0210.010/2/19"},               // 119 text, values in table 0210.010/2/19
				{Name: "Finanzierung der Zusage", Pos: 120, Len: 1, Table: "0210.010/2/20"},        // 120 text, values in table 0210.010/2/20
				{Name: "Unterstützungskasse Schlüssel", Pos: 121, Len: 4},                          // 121-124 text
				{Name: "Unterstützungskasse Name", Pos: 125, Len: 40},                              // 125-164 text
				{Name: "Trägerunternehmen Schlüssel", Pos: 165, Len: 4},                            // 165-168 text
				{Name: "Trägerunternehmen Name", Pos: 169, Len: 40},                                // 169-208 text
				{Name: "Kollektiv-Nr.", Pos: 209, Len: 15},                                         // 209-223 text
				{Name: "Leerstellen", Pos: 224, Len: 32, Filler: true},                             // 224-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                              // 256 number, no decimals
			},
		},
		// Record type 0210, part 1, line of business 190, version 1.4. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0210.190.htm
		{
			RecordType: "0210", LineOfBusiness: "190", Part: "1", PartPos: 43, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0210.190.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                               // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                                   // 43 number, no decimals
				{Name: "GDV-Spartenschlüssel", Pos: 44, Len: 2, Kind: Numeric},                                         // 44-45 number, no decimals
				{Name: "Art der Vermittlernummer", Pos: 46, Len: 1, Table: "0210.190/1/10"},                            // 46 text, values in table 0210.190/1/10
				{Name: "Vermittlernummer", Pos: 47, Len: 17},                                                           // 47-63 text
				{Name: "Versicherungsscheinnummer des Vermittlers", Pos: 64, Len: 17},                                  // 64-80 text
				{Name: "Vertragsstatus", Pos: 81, Len: 1, Table: "anlage-24"},                                          // 81 text, values in table anlage-24
				{Name: "Beginn", Pos: 82, Len: 8, Kind: Date},                                                          // 82-89 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluß", Pos: 90, Len: 8, Kind: Date},                                                       // 90-97 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 98, Len: 8, Kind: Date},                                                  // 98-105 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel für Gesamtversicherungssumme", Pos: 106, Len: 3, Table: "anlage-3"},          // 106-108 text, values in table anlage-3
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 109, Len: 12, Kind: Numeric, Decimals: 2}, // 109-120 number, 2 decimals
				{Name: "Währungsschlüssel für Prämien", Pos: 121, Len: 3, Table: "anlage-3"},                           // 121-123 text, values in table anlage-3
				{Name: "Basisprämie in Währungseinheiten", Pos: 124, Len: 12, Kind: Numeric, Decimals: 2},              // 124-135 number, 2 decimals
				{Name: "Zuschlagsprämie in Währungseinheiten", Pos: 136, Len: 12, Kind: Numeric, Decimals: 2},          // 136-147 number, 2 decimals
				{Name: "Abschlagsprämie in Währungseinheiten", Pos: 148, Len: 12, Kind: Numeric, Decimals: 2},          // 148-159 number, 2 decimals
				{Name: "Gesamtprämie in Währungseinheiten", Pos: 160, Len: 12, Kind: Numeric, Decimals: 2},             // 160-171 number, 2 decimals
				{Name: "Abschlussprovision in %", Pos: 172, Len: 5, Kind: Numeric, Decimals: 2},                        // 172-176 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 177, Len: 1, Table: "0052/1/18"},         // 177 text, values in table 0052/1/18
				// Supplement S8 at position 178 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgeprovision in %", Pos: 178, Len: 5, Kind: Numeric, Decimals: 2},                // 178-182 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 183, Len: 1, Table: "0052/1/18"}, // 183 text, values in table 0052/1/18
				{Name: "Pool", Pos: 184, Len: 1, Table: "0052/1/18"},                                       // 184 text, values in table 0052/1/18
				{Name: "Sicherungsschein", Pos: 185, Len: 1, Table: "0052/1/18"},                           // 185 text, values in table 0052/1/18
				{Name: "Prolongationsklausel", Pos: 186, Len: 1, Table: "0210.190/1/30"},                   // 186 text, values in table 0210.190/1/30
				{Name: "Prolongationsfrist", Pos: 187, Len: 3, Kind: Numeric},                              // 187-189 number, no decimals
				{Name: "Abrechnung durch", Pos: 190, Len: 1, Table: "0210.190/1/32"},                       // 190 text, values in table 0210.190/1/32
				{Name: "Versicherungsteuerabführung", Pos: 191, Len: 1, Table: "0210.190/1/33"},            // 191 text, values in table 0210.190/1/33
				{Name: "Schadenabhängiger Rabatt", Pos: 192, Len: 1, Table: "0052/1/18"},                   // 192 text, values in table 0052/1/18
				{Name: "Gewinnabrechnung", Pos: 193, Len: 1, Table: "0052/1/18"},                           // 193 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 194, Len: 2, Kind: Numeric},                      // 194-195 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 196, Len: 4, Kind: Numeric, Decimals: 2},                // 196-199 number, 2 decimals
				{Name: "Produktform", Pos: 200, Len: 5},                                                    // 200-204 text
				{Name: "Produktform gültig ab", Pos: 205, Len: 6, Kind: Numeric},                           // 205-210 number, no decimals
				{Name: "Produktname", Pos: 211, Len: 20},                                                   // 211-230 text
				{Name: "Leerstellen", Pos: 231, Len: 26, Filler: true},                                     // 231-256 filler, blank
			},
		},
		// Record type 0210, part 1, line of business 130, version 1.6. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0210.130.htm
		{
			RecordType: "0210", LineOfBusiness: "130", Part: "1", PartPos: 251, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0210.130.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                               // 33-42 text
				{Name: "Vertragsstatus", Pos: 43, Len: 1, Table: "anlage-24"},                                          // 43 text, values in table anlage-24
				{Name: "Beginn", Pos: 44, Len: 8, Kind: Date},                                                          // 44-51 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 52, Len: 8, Kind: Date},                                                      // 52-59 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 60, Len: 8, Kind: Date},                                                  // 60-67 date DDMMYYYY, unknown parts as 00
				{Name: "versicherte Gefahren", Pos: 68, Len: 10, Table: "0210.130/1/12"},                               // 68-77 text, values in table 0210.130/1/12
				{Name: "Länderkennzeichen der Risikoanschrift", Pos: 78, Len: 3, Table: "anlage-63"},                   // 78-80 text, values in table anlage-63
				{Name: "Postleitzahl der Risikoanschrift", Pos: 81, Len: 6},                                            // 81-86 text
				{Name: "Risikoort", Pos: 87, Len: 25},                                                                  // 87-111 text
				{Name: "Risikostraße", Pos: 112, Len: 30},                                                              // 112-141 text
				{Name: "Währungsschlüssel", Pos: 142, Len: 3, Table: "anlage-3"},                                       // 142-144 text, values in table anlage-3
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 145, Len: 12, Kind: Numeric, Decimals: 2},          // 145-156 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 157, Len: 12, Kind: Numeric, Decimals: 2},          // 157-168 number, 2 decimals
				{Name: "Gesamtversicherungssumme in Währungseinheiten", Pos: 169, Len: 12, Kind: Numeric, Decimals: 2}, // 169-180 number, 2 decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 181, Len: 12, Kind: Numeric, Decimals: 2},            // 181-192 number, 2 decimals
				{Name: "Bedingungen", Pos: 193, Len: 5},                                                                // 193-197 text
				{Name: "erweiterte Neuwertversicherung", Pos: 198, Len: 1, Table: "0052/1/18"},                         // 198 text, values in table 0052/1/18
				{Name: "Sicherungsrichtlinien", Pos: 199, Len: 1},                                                      // 199 text
				{Name: "Einbruch Meldeanlage", Pos: 200, Len: 1, Table: "0052/1/18"},                                   // 200 text, values in table 0052/1/18
				{Name: "Risikokennziffer", Pos: 201, Len: 5},                                                           // 201-205 text
				{Name: "Anzahl Monate unbewohnt", Pos: 206, Len: 2, Kind: Numeric},                                     // 206-207 number, no decimals
				{Name: "Wohnfläche qm", Pos: 208, Len: 5, Kind: Numeric},                                               // 208-212 number, no decimals
				{Name: "Tarifzone", Pos: 213, Len: 1},                                                                  // 213 text
				{Name: "Bauartklasse", Pos: 214, Len: 1, Table: "anlage-12"},                                           // 214 text, values in table anlage-12
				{Name: "Gefahrenerhöhung", Pos: 215, Len: 1, Table: "0210.130/1/31"},                                   // 215 text, values in table 0210.130/1/31
				{Name: "Einschluss Vandalismus", Pos: 216, Len: 1, Table: "0052/1/18"},                                 // 216 text, values in table 0052/1/18
				{Name: "Untervers.-Verzicht", Pos: 217, Len: 1, Table: "0052/1/18"},                                    // 217 text, values in table 0052/1/18
				{Name: "Abschlussprovision", Pos: 218, Len: 5, Kind: Numeric, Decimals: 2},                             // 218-222 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 223, Len: 1, Table: "0052/1/18"},         // 223 text, values in table 0052/1/18
				// Supplement S8 at position 224 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgeprovision", Pos: 224, Len: 5, Kind: Numeric, Decimals: 2},                     // 224-228 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 229, Len: 1, Table: "0052/1/18"}, // 229 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 230, Len: 2, Kind: Numeric},                      // 230-231 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 232, Len: 4, Kind: Numeric, Decimals: 2},                // 232-235 number, 2 decimals
				{Name: "Produktform", Pos: 236, Len: 5},                                                    // 236-240 text
				{Name: "Produktform gültig ab", Pos: 241, Len: 6, Kind: Numeric},                           // 241-246 number, no decimals
				{Name: "Leerstellen", Pos: 247, Len: 4, Filler: true},                                      // 247-250 filler, blank
				{Name: "Satznummer", Pos: 251, Len: 1},                                                     // 251 text
				{Name: "Objektnummer", Pos: 252, Len: 5, Kind: Numeric},                                    // 252-256 number, no decimals
			},
		},
		// Record type 0210, part 2, line of business 130, version 1.6. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0210.130.htm
		{
			RecordType: "0210", LineOfBusiness: "130", Part: "2", PartPos: 251, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0210.130.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Produktname", Pos: 43, Len: 20},                             // 43-62 text
				{Name: "Leerstellen", Pos: 63, Len: 188, Filler: true},              // 63-250 filler, blank
				{Name: "Satznummer", Pos: 251, Len: 1},                              // 251 text
				{Name: "Objektnummer", Pos: 252, Len: 5, Kind: Numeric},             // 252-256 number, no decimals
			},
		},
	}
}

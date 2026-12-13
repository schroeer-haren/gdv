// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0400 returns the layouts of 0400 (a record type, with its line of business if the record type did not fit one file).
func layouts0400() []LayoutData {
	return []LayoutData{
		// Record type 0400, part 1, version 1.7. Described in the releases 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0400.htm
		{
			RecordType: "0400", Part: "1", PartPos: 256, Version: "1.7",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0400.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                // 33-42 text
				{Name: "Inkassoart", Pos: 43, Len: 1, Table: "0200/1/8"},                                                // 43 text, values in table 0200/1/8
				{Name: "Sollstellungsart", Pos: 44, Len: 2, Table: "anlage-60"},                                         // 44-45 text, values in table anlage-60
				{Name: "Buchungsdatum", Pos: 46, Len: 8, Kind: Date},                                                    // 46-53 date DDMMYYYY, unknown parts as 00
				{Name: "Abrechnungszeitraum von", Pos: 54, Len: 8, Kind: Date},                                          // 54-61 date DDMMYYYY, unknown parts as 00
				{Name: "Abrechnungszeitraum bis", Pos: 62, Len: 8, Kind: Date},                                          // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Zahlungsweise", Pos: 70, Len: 1, Table: "anlage-14"},                                            // 70 text, values in table anlage-14
				{Name: "Erstellungsdatum", Pos: 71, Len: 8, Kind: Date},                                                 // 71-78 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 79, Len: 8, Kind: Date},                                                   // 79-86 date DDMMYYYY, unknown parts as 00
				{Name: "Nachtragsnummer", Pos: 87, Len: 3, Kind: Numeric},                                               // 87-89 number, no decimals
				{Name: "Sperrvermerk", Pos: 90, Len: 2, Table: "0400/1/17"},                                             // 90-91 text, values in table 0400/1/17
				{Name: "Inkasso-Sammelnummer", Pos: 92, Len: 15},                                                        // 92-106 text
				{Name: "Währungsschlüssel", Pos: 107, Len: 3, Table: "anlage-3"},                                        // 107-109 text, values in table anlage-3
				{Name: "Gesamtbeitrag Netto in Währungseinheiten", Pos: 110, Len: 11, Kind: Numeric, Decimals: 2},       // 110-120 number, 2 decimals
				{Name: "Vorzeichen", Pos: 121, Len: 1, Table: "0210.580/1/24"},                                          // 121 text, values in table 0210.580/1/24
				{Name: "Versicherungsteuer in Währungseinheiten", Pos: 122, Len: 11, Kind: Numeric, Decimals: 2},        // 122-132 number, 2 decimals
				{Name: "Vorzeichen", Pos: 133, Len: 1, Table: "0210.580/1/24"},                                          // 133 text, values in table 0210.580/1/24
				{Name: "Gebühr in Währungseinheiten", Pos: 134, Len: 4, Kind: Numeric, Decimals: 2},                     // 134-137 number, 2 decimals
				{Name: "Vorzeichen", Pos: 138, Len: 1, Table: "0210.580/1/24"},                                          // 138 text, values in table 0210.580/1/24
				{Name: "Gesamtbeitrag brutto in Währungseinheiten", Pos: 139, Len: 11, Kind: Numeric, Decimals: 2},      // 139-149 number, 2 decimals
				{Name: "Vorzeichen", Pos: 150, Len: 1, Table: "0210.580/1/24"},                                          // 150 text, values in table 0210.580/1/24
				{Name: "Gesamt-Provisionsbetrag in Währungseinheiten", Pos: 151, Len: 11, Kind: Numeric, Decimals: 2},   // 151-161 number, 2 decimals
				{Name: "Vorzeichen", Pos: 162, Len: 1, Table: "0210.580/1/24"},                                          // 162 text, values in table 0210.580/1/24
				{Name: "Beitrag Führungsgeschäft in Währungseinheiten", Pos: 163, Len: 11, Kind: Numeric, Decimals: 2},  // 163-173 number, 2 decimals
				{Name: "Vorzeichen", Pos: 174, Len: 1, Table: "0210.580/1/24"},                                          // 174 text, values in table 0210.580/1/24
				{Name: "Retourengrund", Pos: 175, Len: 2, Table: "anlage-68"},                                           // 175-176 text, values in table anlage-68
				{Name: "Mehrzweckfeld", Pos: 177, Len: 30},                                                              // 177-206 text
				{Name: "Skontobetrag in Währungseinheiten", Pos: 207, Len: 11, Kind: Numeric, Decimals: 2},              // 207-217 number, 2 decimals
				{Name: "Vorzeichen", Pos: 218, Len: 1, Table: "0210.580/1/24"},                                          // 218 text, values in table 0210.580/1/24
				{Name: "Abweichende VU-Nr.", Pos: 219, Len: 5},                                                          // 219-223 text
				{Name: "Kennzeichen zur Erläuterung der abweichenden VU-Nr.", Pos: 224, Len: 1, Table: "0210.070/1/21"}, // 224 text, values in table 0210.070/1/21
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 225, Len: 17},                                     // 225-241 text
				{Name: "Aufteilung Versicherungsteuer gemäß EG-Richtlinien", Pos: 242, Len: 1, Table: "0052/1/18"},      // 242 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 243, Len: 2, Kind: Numeric},                                   // 243-244 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 245, Len: 4, Kind: Numeric, Decimals: 2},                             // 245-248 number, 2 decimals
				{Name: "A, F, B", Pos: 249, Len: 1, Table: "0400/1/42"},                                                 // 249 text, values in table 0400/1/42
				{Name: "Anteil in %", Pos: 250, Len: 5, Kind: Numeric, Decimals: 3},                                     // 250-254 number, 3 decimals
				{Name: "Leerstellen", Pos: 255, Len: 1, Filler: true},                                                   // 255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                   // 256 number, no decimals
			},
		},
		// Record type 0400, part 2, version 1.7. Described in the releases 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0400.htm
		{
			RecordType: "0400", Part: "2", PartPos: 256, Version: "1.7",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0400.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                             // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                        // 33-42 text
				{Name: "Referenznummer Versicherer", Pos: 43, Len: 17},                                          // 43-59 text
				{Name: "Referenznummer Vermittler", Pos: 60, Len: 17},                                           // 60-76 text
				{Name: "Name Versicherungsnehmer", Pos: 77, Len: 30},                                            // 77-106 text
				{Name: "Abrechnungsbetrag in Währungseinheiten", Pos: 107, Len: 11, Kind: Numeric, Decimals: 2}, // 107-117 number, 2 decimals
				{Name: "Vorzeichen", Pos: 118, Len: 1, Table: "0210.580/1/24"},                                  // 118 text, values in table 0210.580/1/24
				{Name: "Währungsschlüssel", Pos: 119, Len: 3, Table: "anlage-3"},                                // 119-121 text, values in table anlage-3
				{Name: "Ordnungsbegriff", Pos: 122, Len: 17},                                                    // 122-138 text
				{Name: "Leerstellen", Pos: 139, Len: 117, Filler: true},                                         // 139-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                           // 256 number, no decimals
			},
		},
		// Record type 0400, part 1, version 1.6. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0400.htm
		{
			RecordType: "0400", Part: "1", PartPos: 256, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0400.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                // 33-42 text
				{Name: "Inkassoart", Pos: 43, Len: 1, Table: "0200/1/8"},                                                // 43 text, values in table 0200/1/8
				{Name: "Sollstellungsart", Pos: 44, Len: 2, Table: "anlage-60"},                                         // 44-45 text, values in table anlage-60
				{Name: "Buchungsdatum", Pos: 46, Len: 8, Kind: Date},                                                    // 46-53 date DDMMYYYY, unknown parts as 00
				{Name: "Abrechnungszeitraum von", Pos: 54, Len: 8, Kind: Date},                                          // 54-61 date DDMMYYYY, unknown parts as 00
				{Name: "Abrechnungszeitraum bis", Pos: 62, Len: 8, Kind: Date},                                          // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Zahlungsweise", Pos: 70, Len: 1, Table: "anlage-14"},                                            // 70 text, values in table anlage-14
				{Name: "Erstellungsdatum", Pos: 71, Len: 8, Kind: Date},                                                 // 71-78 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 79, Len: 8, Kind: Date},                                                   // 79-86 date DDMMYYYY, unknown parts as 00
				{Name: "Nachtragsnummer", Pos: 87, Len: 3, Kind: Numeric},                                               // 87-89 number, no decimals
				{Name: "Sperrvermerk", Pos: 90, Len: 2, Table: "0400/1/17"},                                             // 90-91 text, values in table 0400/1/17
				{Name: "Inkasso-Sammelnummer", Pos: 92, Len: 15},                                                        // 92-106 text
				{Name: "Währungsschlüssel", Pos: 107, Len: 3, Table: "anlage-3"},                                        // 107-109 text, values in table anlage-3
				{Name: "Gesamtbeitrag Netto in Währungseinheiten", Pos: 110, Len: 11, Kind: Numeric, Decimals: 2},       // 110-120 number, 2 decimals
				{Name: "Vorzeichen", Pos: 121, Len: 1, Table: "0210.580/1/24"},                                          // 121 text, values in table 0210.580/1/24
				{Name: "Versicherungsteuer in Währungseinheiten", Pos: 122, Len: 11, Kind: Numeric, Decimals: 2},        // 122-132 number, 2 decimals
				{Name: "Vorzeichen", Pos: 133, Len: 1, Table: "0210.580/1/24"},                                          // 133 text, values in table 0210.580/1/24
				{Name: "Gebühr in Währungseinheiten", Pos: 134, Len: 4, Kind: Numeric, Decimals: 2},                     // 134-137 number, 2 decimals
				{Name: "Vorzeichen", Pos: 138, Len: 1, Table: "0210.580/1/24"},                                          // 138 text, values in table 0210.580/1/24
				{Name: "Gesamtbeitrag brutto in Währungseinheiten", Pos: 139, Len: 11, Kind: Numeric, Decimals: 2},      // 139-149 number, 2 decimals
				{Name: "Vorzeichen", Pos: 150, Len: 1, Table: "0210.580/1/24"},                                          // 150 text, values in table 0210.580/1/24
				{Name: "Gesamt-Provisionsbetrag in Währungseinheiten", Pos: 151, Len: 11, Kind: Numeric, Decimals: 2},   // 151-161 number, 2 decimals
				{Name: "Vorzeichen", Pos: 162, Len: 1, Table: "0210.580/1/24"},                                          // 162 text, values in table 0210.580/1/24
				{Name: "Beitrag Führungsgeschäft in Währungseinheiten", Pos: 163, Len: 11, Kind: Numeric, Decimals: 2},  // 163-173 number, 2 decimals
				{Name: "Vorzeichen", Pos: 174, Len: 1, Table: "0210.580/1/24"},                                          // 174 text, values in table 0210.580/1/24
				{Name: "Retourengrund", Pos: 175, Len: 2, Table: "anlage-68"},                                           // 175-176 text, values in table anlage-68
				{Name: "Mehrzweckfeld", Pos: 177, Len: 30},                                                              // 177-206 text
				{Name: "Skontobetrag in Währungseinheiten", Pos: 207, Len: 11, Kind: Numeric, Decimals: 2},              // 207-217 number, 2 decimals
				{Name: "Vorzeichen", Pos: 218, Len: 1, Table: "0210.580/1/24"},                                          // 218 text, values in table 0210.580/1/24
				{Name: "Abweichende VU-Nr.", Pos: 219, Len: 5},                                                          // 219-223 text
				{Name: "Kennzeichen zur Erläuterung der abweichenden VU-Nr.", Pos: 224, Len: 1, Table: "0210.070/1/21"}, // 224 text, values in table 0210.070/1/21
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 225, Len: 17},                                     // 225-241 text
				{Name: "Aufteilung Versicherungsteuer gemäß EG-Richtlinien", Pos: 242, Len: 1, Table: "0052/1/18"},      // 242 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 243, Len: 2, Kind: Numeric},                                   // 243-244 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 245, Len: 4, Kind: Numeric, Decimals: 2},                             // 245-248 number, 2 decimals
				{Name: "Leerstellen", Pos: 249, Len: 7, Filler: true},                                                   // 249-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                   // 256 number, no decimals
			},
		},
		// Record type 0400, part 2, version 1.6. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0400.htm
		{
			RecordType: "0400", Part: "2", PartPos: 256, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0400.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                             // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                        // 33-42 text
				{Name: "Referenznummer Versicherer", Pos: 43, Len: 17},                                          // 43-59 text
				{Name: "Referenznummer Vermittler", Pos: 60, Len: 17},                                           // 60-76 text
				{Name: "Name Versicherungsnehmer", Pos: 77, Len: 30},                                            // 77-106 text
				{Name: "Abrechnungsbetrag in Währungseinheiten", Pos: 107, Len: 11, Kind: Numeric, Decimals: 2}, // 107-117 number, 2 decimals
				{Name: "Vorzeichen", Pos: 118, Len: 1, Table: "0210.580/1/24"},                                  // 118 text, values in table 0210.580/1/24
				{Name: "Währungsschlüssel", Pos: 119, Len: 3, Table: "anlage-3"},                                // 119-121 text, values in table anlage-3
				{Name: "Ordnungsbegriff", Pos: 122, Len: 17},                                                    // 122-138 text
				{Name: "Leerstellen", Pos: 139, Len: 117, Filler: true},                                         // 139-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                           // 256 number, no decimals
			},
		},
		// Record type 0400, part 1, version 1.5. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0400.htm
		{
			RecordType: "0400", Part: "1", PartPos: 256, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0400.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                   // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                   // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                             // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                              // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                           // 33-42 text
				{Name: "Inkassoart", Pos: 43, Len: 1, Table: "0200/1/8"},                                           // 43 text, values in table 0200/1/8
				{Name: "Sollstellungsart", Pos: 44, Len: 2, Table: "anlage-60"},                                    // 44-45 text, values in table anlage-60
				{Name: "Buchungsdatum", Pos: 46, Len: 8, Kind: Date},                                               // 46-53 date DDMMYYYY, unknown parts as 00
				{Name: "Abrechnungszeitraum von", Pos: 54, Len: 8, Kind: Date},                                     // 54-61 date DDMMYYYY, unknown parts as 00
				{Name: "Abrechnungszeitraum bis", Pos: 62, Len: 8, Kind: Date},                                     // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Zahlungsweise", Pos: 70, Len: 1, Table: "anlage-14"},                                       // 70 text, values in table anlage-14
				{Name: "Erstellungsdatum", Pos: 71, Len: 8, Kind: Date},                                            // 71-78 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 79, Len: 8, Kind: Date},                                              // 79-86 date DDMMYYYY, unknown parts as 00
				{Name: "Nachtragsnummer", Pos: 87, Len: 3, Kind: Numeric},                                          // 87-89 number, no decimals
				{Name: "Sperrvermerk", Pos: 90, Len: 2, Table: "0400/1/17"},                                        // 90-91 text, values in table 0400/1/17
				{Name: "Inkasso-Sammelnummer", Pos: 92, Len: 15},                                                   // 92-106 text
				{Name: "Währungsschlüssel", Pos: 107, Len: 3, Table: "anlage-3"},                                   // 107-109 text, values in table anlage-3
				{Name: "Gesamtbeitrag Netto in Währungseinheiten", Pos: 110, Len: 11, Kind: Numeric, Decimals: 2},  // 110-120 number, 2 decimals
				{Name: "Vorzeichen", Pos: 121, Len: 1, Table: "0210.580/1/24"},                                     // 121 text, values in table 0210.580/1/24
				{Name: "Versicherungsteuerin Währungseinheiten", Pos: 122, Len: 11, Kind: Numeric, Decimals: 2},    // 122-132 number, 2 decimals
				{Name: "Vorzeichen", Pos: 133, Len: 1, Table: "0210.580/1/24"},                                     // 133 text, values in table 0210.580/1/24
				{Name: "Gebühr in Währungseinheiten", Pos: 134, Len: 4, Kind: Numeric, Decimals: 2},                // 134-137 number, 2 decimals
				{Name: "Vorzeichen", Pos: 138, Len: 1, Table: "0210.580/1/24"},                                     // 138 text, values in table 0210.580/1/24
				{Name: "Gesamtbeitrag brutto in Währungseinheiten", Pos: 139, Len: 11, Kind: Numeric, Decimals: 2}, // 139-149 number, 2 decimals
				{Name: "Vorzeichen", Pos: 150, Len: 1, Table: "0210.580/1/24"},                                     // 150 text, values in table 0210.580/1/24
				// Supplement S8 at position 151 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Gesamt-Provisionsbetragin Währungseinheiten", Pos: 151, Len: 11, Kind: Numeric, Decimals: 2},    // 151-161 number, 2 decimals
				{Name: "Vorzeichen", Pos: 162, Len: 1, Table: "0210.580/1/24"},                                          // 162 text, values in table 0210.580/1/24
				{Name: "Beitrag Führungsgeschäft in Währungseinheiten", Pos: 163, Len: 11, Kind: Numeric, Decimals: 2},  // 163-173 number, 2 decimals
				{Name: "Vorzeichen", Pos: 174, Len: 1, Table: "0210.580/1/24"},                                          // 174 text, values in table 0210.580/1/24
				{Name: "Retourengrund", Pos: 175, Len: 2, Table: "anlage-68"},                                           // 175-176 text, values in table anlage-68
				{Name: "Mehrzweckfeld", Pos: 177, Len: 30},                                                              // 177-206 text
				{Name: "Skontobetragin Währungseinheiten", Pos: 207, Len: 11, Kind: Numeric, Decimals: 2},               // 207-217 number, 2 decimals
				{Name: "Vorzeichen", Pos: 218, Len: 1, Table: "0210.580/1/24"},                                          // 218 text, values in table 0210.580/1/24
				{Name: "Abweichende VU-Nr.", Pos: 219, Len: 5},                                                          // 219-223 text
				{Name: "Kennzeichen zur Erläuterung der abweichenden VU-Nr.", Pos: 224, Len: 1, Table: "0210.070/1/21"}, // 224 text, values in table 0210.070/1/21
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 225, Len: 17},                                     // 225-241 text
				{Name: "Aufteilung Versicherungsteuer gemäß EG-Richtlinien", Pos: 242, Len: 1, Table: "0052/1/18"},      // 242 text, values in table 0052/1/18
				{Name: "Restlaufzeit des Vertrages", Pos: 243, Len: 2, Kind: Numeric},                                   // 243-244 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 245, Len: 4, Kind: Numeric, Decimals: 2},                             // 245-248 number, 2 decimals
				{Name: "Leerstellen", Pos: 249, Len: 7, Filler: true},                                                   // 249-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                   // 256 number, no decimals
			},
		},
		// Record type 0400, part 2, version 1.5. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0400.htm
		{
			RecordType: "0400", Part: "2", PartPos: 256, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0400.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                             // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                        // 33-42 text
				{Name: "Referenznummer Versicherer", Pos: 43, Len: 17},                                          // 43-59 text
				{Name: "Referenznummer Vermittler", Pos: 60, Len: 17},                                           // 60-76 text
				{Name: "Name Versicherungsnehmer", Pos: 77, Len: 30},                                            // 77-106 text
				{Name: "Abrechnungsbetrag in Währungseinheiten", Pos: 107, Len: 11, Kind: Numeric, Decimals: 2}, // 107-117 number, 2 decimals
				{Name: "Vorzeichen", Pos: 118, Len: 1, Table: "0210.580/1/24"},                                  // 118 text, values in table 0210.580/1/24
				{Name: "Währungsschlüssel", Pos: 119, Len: 3, Table: "anlage-3"},                                // 119-121 text, values in table anlage-3
				{Name: "Ordnungsbegriff", Pos: 122, Len: 17},                                                    // 122-138 text
				{Name: "Leerstellen", Pos: 139, Len: 117, Filler: true},                                         // 139-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                           // 256 number, no decimals
			},
		},
	}
}

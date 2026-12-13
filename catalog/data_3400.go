// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts3400 returns the layouts of 3400 (a record type, with its line of business if the record type did not fit one file).
func layouts3400() []LayoutData {
	return []LayoutData{
		// Record type 3400, part 1, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3400.htm
		{
			RecordType: "3400", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3400.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "abrechnung-anlage-1"}, // 11-13 number, no decimals, values in table abrechnung-anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                       // 33-42 text
				{Name: "Inkassoart", Pos: 43, Len: 1, Table: "3400/1/8"},                       // 43 text, values in table 3400/1/8
				{Name: "Sollstellungsart", Pos: 44, Len: 2, Table: "abrechnung-anlage-60"},     // 44-45 text, values in table abrechnung-anlage-60
				{Name: "Buchungsdatum", Pos: 46, Len: 8, Kind: Date},                           // 46-53 date DDMMYYYY, unknown parts as 00
				{Name: "Abrechnungszeitraum von", Pos: 54, Len: 8, Kind: Date},                 // 54-61 date DDMMYYYY, unknown parts as 00
				{Name: "Abrechnungszeitraum bis", Pos: 62, Len: 8, Kind: Date},                 // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Zahlungsweise", Pos: 70, Len: 1, Table: "abrechnung-anlage-14"},        // 70 text, values in table abrechnung-anlage-14
				{Name: "Erstellungsdatum", Pos: 71, Len: 8, Kind: Date},                        // 71-78 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 79, Len: 8, Kind: Date},                          // 79-86 date DDMMYYYY, unknown parts as 00
				{Name: "Nachtragsnummer", Pos: 87, Len: 3, Kind: Numeric},                      // 87-89 number, no decimals
				{Name: "Sperrvermerk", Pos: 90, Len: 2, Table: "3400/1/17"},                    // 90-91 text, values in table 3400/1/17
				{Name: "Inkasso-Sammelnummer", Pos: 92, Len: 15},                               // 92-106 text
				{Name: "Währungsschlüssel", Pos: 107, Len: 3, Table: "abrechnung-anlage-3"},    // 107-109 text, values in table abrechnung-anlage-3
				// Supplement T2 at position 110 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Gesamtbeitrag Netto in Währungseinheiten", Pos: 110, Len: 11, Kind: Numeric, Decimals: 2}, // 110-120 number, 2 decimals
				{Name: "Vorzeichen", Pos: 121, Len: 1, Table: "3400/1/21"},                                        // 121 text, values in table 3400/1/21
				{Name: "Versicherungsteuer in Währungseinheiten", Pos: 122, Len: 11, Kind: Numeric, Decimals: 2},  // 122-132 number, 2 decimals
				{Name: "Vorzeichen", Pos: 133, Len: 1, Table: "3400/1/21"},                                        // 133 text, values in table 3400/1/21
				{Name: "Gebühr in Währungseinheiten", Pos: 134, Len: 4, Kind: Numeric, Decimals: 2},               // 134-137 number, 2 decimals
				{Name: "Vorzeichen", Pos: 138, Len: 1, Table: "3400/1/21"},                                        // 138 text, values in table 3400/1/21
				// Supplement T2 at position 139 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Gesamtbeitrag brutto in Währungseinheiten", Pos: 139, Len: 11, Kind: Numeric, Decimals: 2},     // 139-149 number, 2 decimals
				{Name: "Vorzeichen", Pos: 150, Len: 1, Table: "3400/1/21"},                                             // 150 text, values in table 3400/1/21
				{Name: "Gesamt-Provisionsbetrag in Währungseinheiten", Pos: 151, Len: 11, Kind: Numeric, Decimals: 2},  // 151-161 number, 2 decimals
				{Name: "Vorzeichen", Pos: 162, Len: 1, Table: "3400/1/21"},                                             // 162 text, values in table 3400/1/21
				{Name: "Beitrag Führungsgeschäft in Währungseinheiten", Pos: 163, Len: 11, Kind: Numeric, Decimals: 2}, // 163-173 number, 2 decimals
				{Name: "Vorzeichen", Pos: 174, Len: 1, Table: "3400/1/21"},                                             // 174 text, values in table 3400/1/21
				{Name: "Retouren- / Meldungsgrund", Pos: 175, Len: 2, Table: "abrechnung-anlage-68"},                   // 175-176 text, values in table abrechnung-anlage-68
				{Name: "Mehrzweckfeld", Pos: 177, Len: 30},                                                             // 177-206 text
				{Name: "Skontobetrag in Währungseinheiten", Pos: 207, Len: 11, Kind: Numeric, Decimals: 2},             // 207-217 number, 2 decimals
				{Name: "Vorzeichen", Pos: 218, Len: 1, Table: "3400/1/21"},                                             // 218 text, values in table 3400/1/21
				{Name: "Abweichende VU-Nr.", Pos: 219, Len: 5},                                                         // 219-223 text
				{Name: "Kennzeichen zur Erläuterung der abweichenden VU-Nr.", Pos: 224, Len: 1, Table: "3400/1/37"},    // 224 text, values in table 3400/1/37
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 225, Len: 17},                                    // 225-241 text
				{Name: "Aufteilung Versicherungsteuer gemäß EG-Richtlinien", Pos: 242, Len: 1, Table: "3100/1/23"},     // 242 text, values in table 3100/1/23
				{Name: "Restlaufzeit des Vertrages", Pos: 243, Len: 2, Kind: Numeric},                                  // 243-244 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 245, Len: 4, Kind: Numeric, Decimals: 2},                            // 245-248 number, 2 decimals
				{Name: "Leerstellen", Pos: 249, Len: 7, Filler: true},                                                  // 249-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                  // 256 number, no decimals
			},
		},
		// Record type 3400, part 2, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3400.htm
		{
			RecordType: "3400", Part: "2", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3400.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "abrechnung-anlage-1"},                  // 11-13 number, no decimals, values in table abrechnung-anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                        // 33-42 text
				{Name: "Sollstellungsreferenznummer Versicherer", Pos: 43, Len: 17},                             // 43-59 text
				{Name: "Sollstellungsreferenznummer Vermittler", Pos: 60, Len: 17},                              // 60-76 text
				{Name: "Name Versicherungsnehmer", Pos: 77, Len: 30},                                            // 77-106 text
				{Name: "Abrechnungsbetrag in Währungseinheiten", Pos: 107, Len: 11, Kind: Numeric, Decimals: 2}, // 107-117 number, 2 decimals
				{Name: "Vorzeichen", Pos: 118, Len: 1, Table: "3400/1/21"},                                      // 118 text, values in table 3400/1/21
				{Name: "Währungsschlüssel", Pos: 119, Len: 3, Table: "abrechnung-anlage-3"},                     // 119-121 text, values in table abrechnung-anlage-3
				{Name: "Ordnungsbegriff", Pos: 122, Len: 17},                                                    // 122-138 text
				{Name: "Versichertes Risiko", Pos: 139, Len: 30},                                                // 139-168 text
				{Name: "A, F, B", Pos: 169, Len: 1, Table: "3400/2/16"},                                         // 169 text, values in table 3400/2/16
				// Supplement T2 at position 170 (release 2005): decimals set to 3: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Anteil in %", Pos: 170, Len: 5, Kind: Numeric, Decimals: 3},                         // 170-174 number, 3 decimals
				{Name: "Ordnungsbegriff des führenden VU", Pos: 175, Len: 17},                               // 175-191 text
				{Name: "Weitergabedatum VM-VN", Pos: 192, Len: 8, Kind: Date},                               // 192-199 date DDMMYYYY, unknown parts as 00
				{Name: "Posten-Kennzeichnung", Pos: 200, Len: 1, Kind: Numeric, Table: "3400/2/20"},         // 200 number, no decimals, values in table 3400/2/20
				{Name: "Schlüssel Kosten / Zuschüsse", Pos: 201, Len: 2, Kind: Numeric, Table: "3400/2/21"}, // 201-202 number, no decimals, values in table 3400/2/21
				{Name: "Klartext zum Schlüssel Kosten / Zuschüsse", Pos: 203, Len: 15},                      // 203-217 text
				{Name: "Betrag Kosten / Zuschüsse", Pos: 218, Len: 11, Kind: Numeric, Decimals: 2},          // 218-228 number, 2 decimals
				{Name: "Vorzeichen", Pos: 229, Len: 1, Table: "3400/1/21"},                                  // 229 text, values in table 3400/1/21
				{Name: "Leerstellen", Pos: 230, Len: 26, Filler: true},                                      // 230-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                       // 256 number, no decimals
			},
		},
	}
}

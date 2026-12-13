// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts3410 returns the layouts of 3410 (a record type, with its line of business if the record type did not fit one file).
func layouts3410() []LayoutData {
	return []LayoutData{
		// Record type 3410, part 1, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3410.htm
		{
			RecordType: "3410", Part: "1", PartPos: NoPartNumber, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3410.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "abrechnung-anlage-1"},                          // 11-13 number, no decimals, values in table abrechnung-anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                // 33-42 text
				{Name: "Abrechnungszeitraum von", Pos: 43, Len: 8, Kind: Date},                                          // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "Abrechnungszeitraum bis", Pos: 51, Len: 8, Kind: Date},                                          // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "Teilspartenbeitrag Netto in Währungseinheiten", Pos: 59, Len: 11, Kind: Numeric, Decimals: 2},   // 59-69 number, 2 decimals
				{Name: "Vorzeichen", Pos: 70, Len: 1, Table: "3400/1/21"},                                               // 70 text, values in table 3400/1/21
				{Name: "Teilspartensteuer in Währungseinheiten", Pos: 71, Len: 11, Kind: Numeric, Decimals: 2},          // 71-81 number, 2 decimals
				{Name: "Vorzeichen", Pos: 82, Len: 1, Table: "3400/1/21"},                                               // 82 text, values in table 3400/1/21
				{Name: "Teilspartensteuersatz", Pos: 83, Len: 4, Kind: Numeric, Decimals: 2},                            // 83-86 number, 2 decimals
				{Name: "Prov-Pflicht-Betrag 1 in Währungseinheiten", Pos: 87, Len: 11, Kind: Numeric, Decimals: 2},      // 87-97 number, 2 decimals
				{Name: "Vorzeichen", Pos: 98, Len: 1, Table: "3400/1/21"},                                               // 98 text, values in table 3400/1/21
				{Name: "Provisionssatz 1", Pos: 99, Len: 5, Kind: Numeric, Decimals: 2},                                 // 99-103 number, 2 decimals
				{Name: "Teilsparten-Prov-Betrag 1 in Währungseinheiten", Pos: 104, Len: 11, Kind: Numeric, Decimals: 2}, // 104-114 number, 2 decimals
				{Name: "Vorzeichen", Pos: 115, Len: 1, Table: "3400/1/21"},                                              // 115 text, values in table 3400/1/21
				{Name: "Provisionsart 1", Pos: 116, Len: 1, Table: "abrechnung-anlage-64"},                              // 116 text, values in table abrechnung-anlage-64
				// Supplement T2 at position 117 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Prov-Pflicht-Betrag 2 in Währungseinheiten", Pos: 117, Len: 11, Kind: Numeric, Decimals: 2}, // 117-127 number, 2 decimals
				{Name: "Vorzeichen", Pos: 128, Len: 1, Table: "3400/1/21"},                                          // 128 text, values in table 3400/1/21
				{Name: "Provisionssatz 2", Pos: 129, Len: 5, Kind: Numeric, Decimals: 2},                            // 129-133 number, 2 decimals
				// Supplement T2 at position 134 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Teilsparten-Prov-Betrag 2 in Währungseinheiten", Pos: 134, Len: 11, Kind: Numeric, Decimals: 2}, // 134-144 number, 2 decimals
				{Name: "Vorzeichen", Pos: 145, Len: 1, Table: "3400/1/21"},                                              // 145 text, values in table 3400/1/21
				{Name: "Provisionsart 2", Pos: 146, Len: 1, Table: "abrechnung-anlage-64"},                              // 146 text, values in table abrechnung-anlage-64
				// Supplement T2 at position 147 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Prov-Pflicht-Betrag 3 in Währungseinheiten", Pos: 147, Len: 11, Kind: Numeric, Decimals: 2}, // 147-157 number, 2 decimals
				{Name: "Vorzeichen", Pos: 158, Len: 1, Table: "3400/1/21"},                                          // 158 text, values in table 3400/1/21
				{Name: "Provisionssatz 3", Pos: 159, Len: 5, Kind: Numeric, Decimals: 2},                            // 159-163 number, 2 decimals
				// Supplement T2 at position 164 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Teilsparten-Prov-Betrag 3 in Währungseinheiten", Pos: 164, Len: 11, Kind: Numeric, Decimals: 2},           // 164-174 number, 2 decimals
				{Name: "Vorzeichen", Pos: 175, Len: 1, Table: "3400/1/21"},                                                        // 175 text, values in table 3400/1/21
				{Name: "Provisionsart 3", Pos: 176, Len: 1, Table: "abrechnung-anlage-64"},                                        // 176 text, values in table abrechnung-anlage-64
				{Name: "lfd. Nummer der VP", Pos: 177, Len: 17},                                                                   // 177-193 text
				{Name: "Policendarlehen in Währungseinheiten", Pos: 194, Len: 11, Kind: Numeric, Decimals: 2},                     // 194-204 number, 2 decimals
				{Name: "Vorzeichen", Pos: 205, Len: 1, Table: "3400/1/21"},                                                        // 205 text, values in table 3400/1/21
				{Name: "Beitragsstundung in Währungseinheiten", Pos: 206, Len: 11, Kind: Numeric, Decimals: 2},                    // 206-216 number, 2 decimals
				{Name: "Vorzeichen", Pos: 217, Len: 1, Table: "3400/1/21"},                                                        // 217 text, values in table 3400/1/21
				{Name: "Nettobeitrag aus Zusatzversicherung in Währungseinheiten", Pos: 218, Len: 11, Kind: Numeric, Decimals: 2}, // 218-228 number, 2 decimals
				{Name: "Vorzeichen", Pos: 229, Len: 1, Table: "3400/1/21"},                                                        // 229 text, values in table 3400/1/21
				{Name: "Verrechnung aus Dividenden in Währungseinheiten", Pos: 230, Len: 11, Kind: Numeric, Decimals: 2},          // 230-240 number, 2 decimals
				{Name: "Vorzeichen", Pos: 241, Len: 1, Table: "3400/1/21"},                                                        // 241 text, values in table 3400/1/21
				{Name: "abweichende VU-Nr.", Pos: 242, Len: 5},                                                                    // 242-246 text
				{Name: "Kennzeichen zu Erläuterung der abweichenden VU-Nr", Pos: 247, Len: 1, Table: "3400/1/37"},                 // 247 text, values in table 3400/1/37
				{Name: "Aufteilung Versicherungsteuer gemäß EG-Richtlinien", Pos: 248, Len: 1, Table: "3100/1/23"},                // 248 text, values in table 3100/1/23
				{Name: "Restlaufzeit des Vertrages", Pos: 249, Len: 2, Kind: Numeric},                                             // 249-250 number, no decimals
				{Name: "Laufzeitrabatt in %", Pos: 251, Len: 4, Kind: Numeric, Decimals: 2},                                       // 251-254 number, 2 decimals
				{Name: "Leerstellen", Pos: 255, Len: 2, Filler: true},                                                             // 255-256 filler, blank
			},
		},
	}
}

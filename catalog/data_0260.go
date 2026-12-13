// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0260 returns the layouts of 0260 (a record type, with its line of business if the record type did not fit one file).
func layouts0260() []LayoutData {
	return []LayoutData{
		// Record type 0260, part 1, line of business 190, version 1.3. Described in the releases 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0260.190.htm
		{
			RecordType: "0260", LineOfBusiness: "190", Part: "1", PartPos: NoPartNumber, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0260.190.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                              // 33-42 text
				{Name: "Art der Vermittlernummer", Pos: 43, Len: 1, Table: "0210.190/1/10"},                           // 43 text, values in table 0210.190/1/10
				{Name: "Vermittlernummer", Pos: 44, Len: 17},                                                          // 44-60 text
				{Name: "Versicherungsscheinnummer des Vermittlers", Pos: 61, Len: 17},                                 // 61-77 text
				{Name: "Art der Meldung", Pos: 78, Len: 2, Table: "anlage-56"},                                        // 78-79 text, values in table anlage-56
				{Name: "Zeichnungsjahr", Pos: 80, Len: 4, Kind: Numeric},                                              // 80-83 number, no decimals
				{Name: "Abrechnungszeitraum von", Pos: 84, Len: 8, Kind: Date},                                        // 84-91 date DDMMYYYY, unknown parts as 00
				{Name: "Abrechnungszeitraum bis", Pos: 92, Len: 8, Kind: Date},                                        // 92-99 date DDMMYYYY, unknown parts as 00
				{Name: "Geltungsbereich für Umsatzanmeldung", Pos: 100, Len: 30},                                      // 100-129 text
				{Name: "GDV-Spartenschlüssel", Pos: 130, Len: 2, Kind: Numeric},                                       // 130-131 number, no decimals
				{Name: "Währungsschlüssel für Abrechnungssumme", Pos: 132, Len: 3, Table: "anlage-3"},                 // 132-134 text, values in table anlage-3
				{Name: "Abrechnungssumme in Währungseinheiten", Pos: 135, Len: 12, Kind: Numeric, Decimals: 2},        // 135-146 number, 2 decimals
				{Name: "Prämiensatz in Promille", Pos: 147, Len: 7, Kind: Numeric, Decimals: 4},                       // 147-153 number, 4 decimals
				{Name: "Währungsschlüssel für Prämie", Pos: 154, Len: 3, Table: "anlage-3"},                           // 154-156 text, values in table anlage-3
				{Name: "Prämie in Währungseinheiten", Pos: 157, Len: 12, Kind: Numeric, Decimals: 2},                  // 157-168 number, 2 decimals
				{Name: "Rabatt in Prozent", Pos: 169, Len: 4, Kind: Numeric, Decimals: 2},                             // 169-172 number, 2 decimals
				{Name: "Prämie abzüglich Rabatt in Währungseinheiten", Pos: 173, Len: 12, Kind: Numeric, Decimals: 2}, // 173-184 number, 2 decimals
				{Name: "Versicherungsteuerabführung", Pos: 185, Len: 1, Table: "0210.190/1/33"},                       // 185 text, values in table 0210.190/1/33
				{Name: "Versicherungsteuer in %", Pos: 186, Len: 4, Kind: Numeric, Decimals: 2},                       // 186-189 number, 2 decimals
				{Name: "Versicherungsteuer in Währungseinheiten", Pos: 190, Len: 12, Kind: Numeric, Decimals: 2},      // 190-201 number, 2 decimals
				{Name: "Prämie in Währungseinheiten", Pos: 202, Len: 12, Kind: Numeric, Decimals: 2},                  // 202-213 number, 2 decimals
				{Name: "Prämienabrechnung durch", Pos: 214, Len: 1, Table: "0210.190/1/32"},                           // 214 text, values in table 0210.190/1/32
				{Name: "Leerstellen", Pos: 215, Len: 42, Filler: true},                                                // 215-256 filler, blank
			},
		},
		// Record type 0260, part 1, line of business 190, version 1.2. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0260.190.htm
		{
			RecordType: "0260", LineOfBusiness: "190", Part: "1", PartPos: NoPartNumber, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0260.190.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                              // 33-42 text
				{Name: "Art der Vermittlernummer", Pos: 43, Len: 1, Table: "0210.190/1/10"},                           // 43 text, values in table 0210.190/1/10
				{Name: "Vermittlernummer", Pos: 44, Len: 17},                                                          // 44-60 text
				{Name: "Versicherungsscheinnummer des Vermittlers", Pos: 61, Len: 17},                                 // 61-77 text
				{Name: "Art der Meldung", Pos: 78, Len: 2, Table: "anlage-56"},                                        // 78-79 text, values in table anlage-56
				{Name: "Zeichnungsjahr", Pos: 80, Len: 4, Kind: Numeric},                                              // 80-83 number, no decimals
				{Name: "Abrechnungszeitraum von", Pos: 84, Len: 8, Kind: Date},                                        // 84-91 date DDMMYYYY, unknown parts as 00
				{Name: "Abrechnungszeitraum bis", Pos: 92, Len: 8, Kind: Date},                                        // 92-99 date DDMMYYYY, unknown parts as 00
				{Name: "Geltungsbereich für Umsatzanmeldung", Pos: 100, Len: 30},                                      // 100-129 text
				{Name: "GDV-Spartenschlüssel", Pos: 130, Len: 2, Kind: Numeric},                                       // 130-131 number, no decimals
				{Name: "Währungsschlüssel für Abrechnungssumme", Pos: 132, Len: 3, Table: "anlage-3"},                 // 132-134 text, values in table anlage-3
				{Name: "Abrechnungssumme in Währungseinheiten", Pos: 135, Len: 12, Kind: Numeric, Decimals: 2},        // 135-146 number, 2 decimals
				{Name: "Prämiensatz in Promille", Pos: 147, Len: 7, Kind: Numeric, Decimals: 4},                       // 147-153 number, 4 decimals
				{Name: "Währungsschlüssel für Prämie", Pos: 154, Len: 3, Table: "anlage-3"},                           // 154-156 text, values in table anlage-3
				{Name: "Prämie in Währungseinheiten", Pos: 157, Len: 12, Kind: Numeric, Decimals: 2},                  // 157-168 number, 2 decimals
				{Name: "Rabatt in Prozent", Pos: 169, Len: 4, Kind: Numeric, Decimals: 2},                             // 169-172 number, 2 decimals
				{Name: "Prämie abzüglich Rabatt in Währungseinheiten", Pos: 173, Len: 12, Kind: Numeric, Decimals: 2}, // 173-184 number, 2 decimals
				{Name: "Versicherungsteuerabführung", Pos: 185, Len: 1, Table: "0210.190/1/33"},                       // 185 text, values in table 0210.190/1/33
				{Name: "Versicherungsteuer in %", Pos: 186, Len: 4, Kind: Numeric, Decimals: 2},                       // 186-189 number, 2 decimals
				{Name: "Versicherungsteuer in Währungseinheiten", Pos: 190, Len: 12, Kind: Numeric, Decimals: 2},      // 190-201 number, 2 decimals
				{Name: "Prämie in Währungseinheiten", Pos: 202, Len: 12, Kind: Numeric, Decimals: 2},                  // 202-213 number, 2 decimals
				{Name: "Prämienabrechnung durch", Pos: 214, Len: 1, Table: "0210.190/1/32"},                           // 214 text, values in table 0210.190/1/32
				{Name: "Leerstellen", Pos: 215, Len: 42, Filler: true},                                                // 215-256 filler, blank
			},
		},
	}
}

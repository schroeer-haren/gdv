// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_000 returns the layouts of 0220_000 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_000() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, fallback layout of the lines of business, version 1.3. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.000.htm
		{
			RecordType: "0220", LineOfBusiness: Fallback, Part: "1", PartPos: 47, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.000.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Lfd. Nummer des Risikos", Pos: 43, Len: 4, Kind: Numeric},   // 43-46 number, no decimals
				{Name: "Satznummer", Pos: 47, Len: 1, Kind: Numeric},                // 47 number, no decimals
				{Name: "Einschluss", Pos: 48, Len: 8, Kind: Date},                   // 48-55 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 56, Len: 8, Kind: Date},                   // 56-63 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 64, Len: 8, Kind: Date},               // 64-71 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 72, Len: 3, Table: "anlage-3"},     // 72-74 text, values in table anlage-3
				// Supplement S8 at position 75 (release 2005): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Versicherte Summe 1 in Währungseinheiten", Pos: 75, Len: 12, Kind: Numeric}, // 75-86 number, no decimals
				{Name: "Art der versicherten Summe 1", Pos: 87, Len: 20},                            // 87-106 text
				// Supplement S8 at position 107 (release 2005): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Versicherte Summe 2 in Währungseinheiten", Pos: 107, Len: 12, Kind: Numeric}, // 107-118 number, no decimals
				{Name: "Art der versicherten Summe 2", Pos: 119, Len: 20},                            // 119-138 text
				// Supplement S8 at position 139 (release 2005): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Versicherte Summe 3 in Währungseinheiten", Pos: 139, Len: 12, Kind: Numeric},           // 139-150 number, no decimals
				{Name: "Art der versicherten Summe 3", Pos: 151, Len: 20},                                      // 151-170 text
				{Name: "Mindestprämie in Währungseinheiten", Pos: 171, Len: 12, Kind: Numeric, Decimals: 2},    // 171-182 number, 2 decimals
				{Name: "Gesamtprämie in Währungseinheiten", Pos: 183, Len: 12, Kind: Numeric, Decimals: 2},     // 183-194 number, 2 decimals
				{Name: "Abschlussprovision in %", Pos: 195, Len: 5, Kind: Numeric, Decimals: 2},                // 195-199 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 200, Len: 1, Table: "0052/1/18"}, // 200 text, values in table 0052/1/18
				// Supplement S8 at position 201 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgeprovision in %", Pos: 201, Len: 5, Kind: Numeric, Decimals: 2},                // 201-205 number, 2 decimals
				{Name: "Kennzeichen für abweichende Folgeprovision", Pos: 206, Len: 1, Table: "0052/1/18"}, // 206 text, values in table 0052/1/18
				{Name: "Selbstbehalt", Pos: 207, Len: 1, Table: "0052/1/18"},                               // 207 text, values in table 0052/1/18
				{Name: "Sicherungsschein", Pos: 208, Len: 1, Table: "0052/1/18"},                           // 208 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 209, Len: 48, Filler: true},                                     // 209-256 filler, blank
			},
		},
		// Record type 0220, part 2, fallback layout of the lines of business, version 1.3. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.000.htm
		{
			RecordType: "0220", LineOfBusiness: Fallback, Part: "2", PartPos: 47, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.000.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Lfd. Nummer des Risikos", Pos: 43, Len: 4, Kind: Numeric},   // 43-46 number, no decimals
				{Name: "Satznummer", Pos: 47, Len: 1, Kind: Numeric},                // 47 number, no decimals
				{Name: "Risikobeschreibung 1", Pos: 48, Len: 30},                    // 48-77 text
				{Name: "Risikobeschreibung 2", Pos: 78, Len: 30},                    // 78-107 text
				{Name: "Risikobeschreibung 3", Pos: 108, Len: 30},                   // 108-137 text
				{Name: "Fristüberwachungsgrund", Pos: 138, Len: 20},                 // 138-157 text
				{Name: "Datum", Pos: 158, Len: 8, Kind: Date},                       // 158-165 date DDMMYYYY, unknown parts as 00
				{Name: "Zeitraum", Pos: 166, Len: 3, Kind: Numeric},                 // 166-168 number, no decimals
				{Name: "Info-Feld", Pos: 169, Len: 20},                              // 169-188 text
				{Name: "Referenznummer", Pos: 189, Len: 7},                          // 189-195 text
				{Name: "Leerstellen", Pos: 196, Len: 61, Filler: true},              // 196-256 filler, blank
			},
		},
	}
}

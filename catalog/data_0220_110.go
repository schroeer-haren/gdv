// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_110 returns the layouts of 0220_110 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_110() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 110, version 1.5. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.110.htm
		{
			RecordType: "0220", LineOfBusiness: "110", Part: "1", PartPos: NoPartNumber, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.110.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                              // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                              // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                           // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                        // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                         // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                      // 33-42 text
				{Name: "Beginn", Pos: 43, Len: 8, Kind: Date},                                                                 // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 51, Len: 8, Kind: Date},                                                             // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 59, Len: 8, Kind: Date},                                                         // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "Länderkennzeichen der Risikoanschrift", Pos: 67, Len: 3, Table: "anlage-63"},                          // 67-69 text, values in table anlage-63
				{Name: "Postleitzahl der Risikoanschrift", Pos: 70, Len: 6},                                                   // 70-75 text
				{Name: "Risikoort", Pos: 76, Len: 25},                                                                         // 76-100 text
				{Name: "Risikostraße", Pos: 101, Len: 30},                                                                     // 101-130 text
				{Name: "Form", Pos: 131, Len: 1, Table: "0220.110/1/15"},                                                      // 131 text, values in table 0220.110/1/15
				{Name: "Formart", Pos: 132, Len: 1, Table: "0220.110/1/16"},                                                   // 132 text, values in table 0220.110/1/16
				{Name: "Ausschluss", Pos: 133, Len: 2, Table: "0220.110/1/17"},                                                // 133-134 text, values in table 0220.110/1/17
				{Name: "Risiko", Pos: 135, Len: 2, Table: "anlage-19"},                                                        // 135-136 text, values in table anlage-19
				{Name: "Risikokennziffer", Pos: 137, Len: 5, Table: "anlage-11"},                                              // 137-141 text, values in table anlage-11
				{Name: "Berechnungsart", Pos: 142, Len: 2, Table: "anlage-20"},                                                // 142-143 text, values in table anlage-20
				{Name: "Versicherungssumme in Währungseinheiten", Pos: 144, Len: 12, Kind: Numeric},                           // 144-155 number, no decimals
				{Name: "qm", Pos: 156, Len: 5, Kind: Numeric},                                                                 // 156-160 number, no decimals
				{Name: "Beitragssatz für Berechnungsart", Pos: 161, Len: 6, Kind: Numeric, Decimals: 3},                       // 161-166 number, 3 decimals
				{Name: "Beitrag in Währungseinheiten", Pos: 167, Len: 12, Kind: Numeric, Decimals: 2},                         // 167-178 number, 2 decimals
				{Name: "Selbstbeteiligung %-Satz", Pos: 179, Len: 4, Kind: Numeric, Decimals: 2},                              // 179-182 number, 2 decimals
				{Name: "Selbstbeteiligung in Währungseinheiten", Pos: 183, Len: 12, Kind: Numeric, Decimals: 2},               // 183-194 number, 2 decimals
				{Name: "Glaspreisangleichung", Pos: 195, Len: 1, Table: "0052/1/18"},                                          // 195 text, values in table 0052/1/18
				{Name: "%-Satz Erhöhung der letzten Glaspreisangleichung", Pos: 196, Len: 5, Kind: Numeric, Decimals: 3},      // 196-200 number, 3 decimals
				{Name: "Datum der letzten Glaspreisangleichung", Pos: 201, Len: 8, Kind: Date},                                // 201-208 date DDMMYYYY, unknown parts as 00
				{Name: "Pauschale Glasversicherung ohne Angabe der Versicherungssumme", Pos: 209, Len: 1, Table: "0052/1/18"}, // 209 text, values in table 0052/1/18
				{Name: "Risiko lfd. Nummer", Pos: 210, Len: 6},                                                                // 210-215 text
				{Name: "Referenznummer", Pos: 216, Len: 7},                                                                    // 216-222 text
				{Name: "Leerstellen", Pos: 223, Len: 34, Filler: true},                                                        // 223-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 110, version 1.4. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.110.htm
		{
			RecordType: "0220", LineOfBusiness: "110", Part: "1", PartPos: NoPartNumber, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.110.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                             // 33-42 text
				{Name: "Beginn", Pos: 43, Len: 8, Kind: Date},                                        // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 51, Len: 8, Kind: Date},                                    // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 59, Len: 8, Kind: Date},                                // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "Länderkennzeichen der Risikoanschrift", Pos: 67, Len: 3, Table: "anlage-63"}, // 67-69 text, values in table anlage-63
				{Name: "Postleitzahl der Risikoanschrift", Pos: 70, Len: 6},                          // 70-75 text
				{Name: "Risikoort", Pos: 76, Len: 25},                                                // 76-100 text
				{Name: "Risikostraße", Pos: 101, Len: 30},                                            // 101-130 text
				{Name: "Form", Pos: 131, Len: 1, Table: "0220.110/1/15"},                             // 131 text, values in table 0220.110/1/15
				{Name: "Formart", Pos: 132, Len: 1, Table: "0220.110/1/16"},                          // 132 text, values in table 0220.110/1/16
				{Name: "Ausschluss", Pos: 133, Len: 2, Table: "0220.110/1/17"},                       // 133-134 text, values in table 0220.110/1/17
				{Name: "Risiko", Pos: 135, Len: 2, Table: "anlage-19"},                               // 135-136 text, values in table anlage-19
				{Name: "Risikokennziffer", Pos: 137, Len: 5, Table: "anlage-11"},                     // 137-141 text, values in table anlage-11
				{Name: "Berechnungsart", Pos: 142, Len: 2, Table: "anlage-20"},                       // 142-143 text, values in table anlage-20
				// Supplement S8 at position 144 (release 2005): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Versicherungssumme in Währungseinheiten", Pos: 144, Len: 12, Kind: Numeric},                           // 144-155 number, no decimals
				{Name: "qm", Pos: 156, Len: 5, Kind: Numeric},                                                                 // 156-160 number, no decimals
				{Name: "Beitragssatz für Berechnungsart", Pos: 161, Len: 6, Kind: Numeric, Decimals: 3},                       // 161-166 number, 3 decimals
				{Name: "Beitrag in Währungseinheiten", Pos: 167, Len: 12, Kind: Numeric, Decimals: 2},                         // 167-178 number, 2 decimals
				{Name: "Selbstbeteiligung %-Satz", Pos: 179, Len: 4, Kind: Numeric, Decimals: 2},                              // 179-182 number, 2 decimals
				{Name: "Selbstbeteiligung in Währungseinheiten", Pos: 183, Len: 12, Kind: Numeric, Decimals: 2},               // 183-194 number, 2 decimals
				{Name: "Glaspreisangleichung", Pos: 195, Len: 1, Table: "0052/1/18"},                                          // 195 text, values in table 0052/1/18
				{Name: "%-Satz Erhöhung der letzten Glaspreisangleichung", Pos: 196, Len: 5, Kind: Numeric, Decimals: 3},      // 196-200 number, 3 decimals
				{Name: "Datum der letzten Glaspreisangleichung", Pos: 201, Len: 8, Kind: Date},                                // 201-208 date DDMMYYYY, unknown parts as 00
				{Name: "Pauschale Glasversicherung ohne Angabe der Versicherungssumme", Pos: 209, Len: 1, Table: "0052/1/18"}, // 209 text, values in table 0052/1/18
				{Name: "Risiko lfd. Nummer", Pos: 210, Len: 6},                                                                // 210-215 text
				{Name: "Referenznummer", Pos: 216, Len: 7},                                                                    // 216-222 text
				{Name: "Leerstellen", Pos: 223, Len: 34, Filler: true},                                                        // 223-256 filler, blank
			},
		},
	}
}

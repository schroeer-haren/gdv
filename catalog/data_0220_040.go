// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_040 returns the layouts of 0220_040 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_040() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 040, version 1.9. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.040.htm
		{
			RecordType: "0220", LineOfBusiness: "040", Part: "1", PartPos: 51, Version: "1.9",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.040.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                  // 33-42 text
				{Name: "Wagnisart", Pos: 43, Len: 6, Table: "anlage-16"},                                                  // 43-48 text, values in table anlage-16
				{Name: "Ordnungs-Nummer für Wagniszusatz", Pos: 49, Len: 2, Kind: Numeric},                                // 49-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1},                                                                     // 51 text
				{Name: "Berechnungseinheit", Pos: 52, Len: 3, Kind: Numeric, Table: "anlage-9"},                           // 52-54 number, no decimals, values in table anlage-9
				{Name: "Mengenschlüssel", Pos: 55, Len: 1, Kind: Numeric, Table: "anlage-10"},                             // 55 number, no decimals, values in table anlage-10
				{Name: "Wagnismenge", Pos: 56, Len: 12, Kind: Numeric},                                                    // 56-67 number, no decimals
				{Name: "Währungsschlüssel", Pos: 68, Len: 3, Table: "anlage-3"},                                           // 68-70 text, values in table anlage-3
				{Name: "Beitrag je Berechnungseinheit und Mengenschlüssel", Pos: 71, Len: 13, Kind: Numeric, Decimals: 3}, // 71-83 number, 3 decimals
				{Name: "Mindestbeitrag je Wagnis in Währungseinheiten", Pos: 84, Len: 12, Kind: Numeric, Decimals: 2},     // 84-95 number, 2 decimals
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 96, Len: 12, Kind: Numeric, Decimals: 2},              // 96-107 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 108, Len: 12, Kind: Numeric, Decimals: 2},             // 108-119 number, 2 decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 120, Len: 12, Kind: Numeric, Decimals: 2},               // 120-131 number, 2 decimals
				{Name: "Summenart 1", Pos: 132, Len: 1, Table: "0210.040/1/12"},                                           // 132 text, values in table 0210.040/1/12
				// Supplement S8 at position 133 (release 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 1 in Tausend Währungseinheiten", Pos: 133, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 133-141 number, decimal places not stated
				{Name: "Summenart 2", Pos: 142, Len: 1}, // 142 text
				// Supplement S8 at position 143 (release 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 2 in Tausend Währungseinheiten", Pos: 143, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 143-151 number, decimal places not stated
				{Name: "Summenart 3", Pos: 152, Len: 1}, // 152 text
				// Supplement S8 at position 153 (release 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 3 in Tausend Währungseinheiten", Pos: 153, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 153-161 number, decimal places not stated
				{Name: "Summenart 4", Pos: 162, Len: 1}, // 162 text
				// Supplement S8 at position 163 (release 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 4 in Tausend Währungseinheiten", Pos: 163, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 163-171 number, decimal places not stated
				{Name: "Kennzeichen für Jahres-Maximierung", Pos: 172, Len: 1, Table: "0210.040/1/24"},                          // 172 text, values in table 0210.040/1/24
				{Name: "Kennung Erhöhungssatz", Pos: 173, Len: 1},                                                               // 173 text
				{Name: "Erhöhungssatz § 8, III AHB", Pos: 174, Len: 5, Kind: Numeric, Decimals: 2},                              // 174-178 number, 2 decimals
				{Name: "letzte Erhöhung § 8,III AHB", Pos: 179, Len: 8, Kind: Date},                                             // 179-186 date DDMMYYYY, unknown parts as 00
				{Name: "Beginn", Pos: 187, Len: 8, Kind: Date},                                                                  // 187-194 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 195, Len: 8, Kind: Date},                                                              // 195-202 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 203, Len: 8, Kind: Date},                                                          // 203-210 date DDMMYYYY, unknown parts as 00
				{Name: "Selbstbeteiligung in WE (mind.)", Pos: 211, Len: 12, Kind: Numeric, Decimals: 2},                        // 211-222 number, 2 decimals
				{Name: "Selbstbeteiligung in WE (max.)", Pos: 223, Len: 12, Kind: Numeric, Decimals: 2},                         // 223-234 number, 2 decimals
				{Name: "Selbstbeteiligung %", Pos: 235, Len: 4, Kind: Numeric, Decimals: 2},                                     // 235-238 number, 2 decimals
				{Name: "Selbstbeteiligung in Währungseinheiten", Pos: 239, Len: 12, Kind: Numeric, Decimals: 2},                 // 239-250 number, 2 decimals
				{Name: "Leerstellen", Pos: 251, Len: 6, Filler: true},                                                           // 251-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 040, version 1.9. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.040.htm
		{
			RecordType: "0220", LineOfBusiness: "040", Part: "2", PartPos: 51, Version: "1.9",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.040.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Wagnisart", Pos: 43, Len: 6, Table: "anlage-16"},                  // 43-48 text, values in table anlage-16
				{Name: "Ordnungs-Nummer für Wagnis-Teil", Pos: 49, Len: 2, Kind: Numeric}, // 49-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1},                                     // 51 text
				{Name: "Wagnistext", Pos: 52, Len: 50},                                    // 52-101 text
				{Name: "Wagnisbeschreibung", Pos: 102, Len: 80},                           // 102-181 text
				{Name: "Postleitzahl der Risikoanschrift", Pos: 182, Len: 6},              // 182-187 text
				{Name: "Risikoort", Pos: 188, Len: 25},                                    // 188-212 text
				{Name: "Risikostraße", Pos: 213, Len: 30},                                 // 213-242 text
				{Name: "Referenznummer", Pos: 243, Len: 7},                                // 243-249 text
				{Name: "Leerstellen", Pos: 250, Len: 7, Filler: true},                     // 250-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 040, version 1.8. Described in the releases 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.040.htm
		{
			RecordType: "0220", LineOfBusiness: "040", Part: "1", PartPos: 51, Version: "1.8",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.040.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                  // 33-42 text
				{Name: "Wagnisart", Pos: 43, Len: 6, Table: "anlage-16"},                                                  // 43-48 text, values in table anlage-16
				{Name: "Ordnungs-Nummer für Wagniszuatz", Pos: 49, Len: 2, Kind: Numeric},                                 // 49-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1},                                                                     // 51 text
				{Name: "Berechnungseinheit", Pos: 52, Len: 3, Kind: Numeric, Table: "anlage-9"},                           // 52-54 number, no decimals, values in table anlage-9
				{Name: "Mengenschlüssel", Pos: 55, Len: 1, Kind: Numeric, Table: "anlage-10"},                             // 55 number, no decimals, values in table anlage-10
				{Name: "Wagnismenge", Pos: 56, Len: 12, Kind: Numeric},                                                    // 56-67 number, no decimals
				{Name: "Währungsschlüssel", Pos: 68, Len: 3, Table: "anlage-3"},                                           // 68-70 text, values in table anlage-3
				{Name: "Beitrag je Berechnungseinheit und Mengenschlüssel", Pos: 71, Len: 13, Kind: Numeric, Decimals: 3}, // 71-83 number, 3 decimals
				{Name: "Mindestbeitrag je Wagnis in Währungseinheiten", Pos: 84, Len: 12, Kind: Numeric, Decimals: 2},     // 84-95 number, 2 decimals
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 96, Len: 12, Kind: Numeric, Decimals: 2},              // 96-107 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 108, Len: 12, Kind: Numeric, Decimals: 2},             // 108-119 number, 2 decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 120, Len: 12, Kind: Numeric, Decimals: 2},               // 120-131 number, 2 decimals
				{Name: "Summenart 1", Pos: 132, Len: 1, Table: "0210.040/1/12"},                                           // 132 text, values in table 0210.040/1/12
				// Supplement S8 at position 133 (release 2018): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 1 in Tausend Währungseinheiten", Pos: 133, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 133-141 number, decimal places not stated
				{Name: "Summenart 2", Pos: 142, Len: 1}, // 142 text
				// Supplement S8 at position 143 (release 2018): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 2 in Tausend Währungseinheiten", Pos: 143, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 143-151 number, decimal places not stated
				{Name: "Summenart 3", Pos: 152, Len: 1}, // 152 text
				// Supplement S8 at position 153 (release 2018): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 3 in Tausend Währungseinheiten", Pos: 153, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 153-161 number, decimal places not stated
				{Name: "Summenart 4", Pos: 162, Len: 1}, // 162 text
				// Supplement S8 at position 163 (release 2018): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 4 in Tausend Währungseinheiten", Pos: 163, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 163-171 number, decimal places not stated
				{Name: "Kennzeichen für Jahres-Maximierung", Pos: 172, Len: 1, Table: "0210.040/1/24"},                          // 172 text, values in table 0210.040/1/24
				{Name: "Kennung Erhöhungssatz", Pos: 173, Len: 1},                                                               // 173 text
				{Name: "Erhöhungssatz § 8, III AHB", Pos: 174, Len: 5, Kind: Numeric, Decimals: 2},                              // 174-178 number, 2 decimals
				{Name: "letzte Erhöhung § 8,III AHB", Pos: 179, Len: 8, Kind: Date},                                             // 179-186 date DDMMYYYY, unknown parts as 00
				{Name: "Beginn", Pos: 187, Len: 8, Kind: Date},                                                                  // 187-194 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 195, Len: 8, Kind: Date},                                                              // 195-202 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 203, Len: 8, Kind: Date},                                                          // 203-210 date DDMMYYYY, unknown parts as 00
				{Name: "Selbstbeteiligung in WE (mind.)", Pos: 211, Len: 12, Kind: Numeric, Decimals: 2},                        // 211-222 number, 2 decimals
				{Name: "Selbstbeteiligung in WE (max.)", Pos: 223, Len: 12, Kind: Numeric, Decimals: 2},                         // 223-234 number, 2 decimals
				{Name: "Selbstbeteiligung %", Pos: 235, Len: 4, Kind: Numeric, Decimals: 2},                                     // 235-238 number, 2 decimals
				{Name: "Selbstbeteiligung in Währungseinheiten", Pos: 239, Len: 12, Kind: Numeric, Decimals: 2},                 // 239-250 number, 2 decimals
				{Name: "Leerstellen", Pos: 251, Len: 6, Filler: true},                                                           // 251-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 040, version 1.8. Described in the releases 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.040.htm
		{
			RecordType: "0220", LineOfBusiness: "040", Part: "2", PartPos: 51, Version: "1.8",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.040.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Wagnisart", Pos: 43, Len: 6, Table: "anlage-16"},                  // 43-48 text, values in table anlage-16
				{Name: "Ordnungs-Nummer für Wagnis-Teil", Pos: 49, Len: 2, Kind: Numeric}, // 49-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1},                                     // 51 text
				{Name: "Wagnistext", Pos: 52, Len: 50},                                    // 52-101 text
				{Name: "Wagnisbeschreibung", Pos: 102, Len: 80},                           // 102-181 text
				{Name: "Postleitzahl der Risikoanschrift", Pos: 182, Len: 6},              // 182-187 text
				{Name: "Risikoort", Pos: 188, Len: 25},                                    // 188-212 text
				{Name: "Risikostraße", Pos: 213, Len: 30},                                 // 213-242 text
				{Name: "Referenznummer", Pos: 243, Len: 7},                                // 243-249 text
				{Name: "Leerstellen", Pos: 250, Len: 7, Filler: true},                     // 250-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 040, version 1.7. Described in the releases 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.040.htm
		{
			RecordType: "0220", LineOfBusiness: "040", Part: "1", PartPos: 51, Version: "1.7",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.040.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                  // 33-42 text
				{Name: "Wagnisart", Pos: 43, Len: 6, Table: "anlage-16"},                                                  // 43-48 text, values in table anlage-16
				{Name: "Ordnungs-Nummer für Wagniszuatz", Pos: 49, Len: 2, Kind: Numeric},                                 // 49-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1},                                                                     // 51 text
				{Name: "Berechnungseinheit", Pos: 52, Len: 3, Kind: Numeric, Table: "anlage-9"},                           // 52-54 number, no decimals, values in table anlage-9
				{Name: "Mengenschlüssel", Pos: 55, Len: 1, Kind: Numeric, Table: "anlage-10"},                             // 55 number, no decimals, values in table anlage-10
				{Name: "Wagnismenge", Pos: 56, Len: 12, Kind: Numeric},                                                    // 56-67 number, no decimals
				{Name: "Währungsschlüssel", Pos: 68, Len: 3, Table: "anlage-3"},                                           // 68-70 text, values in table anlage-3
				{Name: "Beitrag je Berechnungseinheit und Mengenschlüssel", Pos: 71, Len: 13, Kind: Numeric, Decimals: 3}, // 71-83 number, 3 decimals
				{Name: "Mindestbeitrag je Wagnis in Währungseinheiten", Pos: 84, Len: 12, Kind: Numeric, Decimals: 2},     // 84-95 number, 2 decimals
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 96, Len: 12, Kind: Numeric, Decimals: 2},              // 96-107 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 108, Len: 12, Kind: Numeric, Decimals: 2},             // 108-119 number, 2 decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 120, Len: 12, Kind: Numeric, Decimals: 2},               // 120-131 number, 2 decimals
				{Name: "Summenart 1", Pos: 132, Len: 1, Table: "0210.040/1/12"},                                           // 132 text, values in table 0210.040/1/12
				// Supplement S8 at position 133 (release 2013, 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 1 in Tausend Währungseinheiten", Pos: 133, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 133-141 number, decimal places not stated
				{Name: "Summenart 2", Pos: 142, Len: 1}, // 142 text
				// Supplement S8 at position 143 (release 2013, 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 2 in Tausend Währungseinheiten", Pos: 143, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 143-151 number, decimal places not stated
				{Name: "Summenart 3", Pos: 152, Len: 1}, // 152 text
				// Supplement S8 at position 153 (release 2013, 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 3 in Tausend Währungseinheiten", Pos: 153, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 153-161 number, decimal places not stated
				{Name: "Summenart 4", Pos: 162, Len: 1}, // 162 text
				// Supplement S8 at position 163 (release 2013, 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 4 in Tausend Währungseinheiten", Pos: 163, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 163-171 number, decimal places not stated
				{Name: "Kennzeichen für Jahres-Maximierung", Pos: 172, Len: 1, Table: "0210.040/1/24"},                          // 172 text, values in table 0210.040/1/24
				{Name: "Kennung Erhöhungssatz", Pos: 173, Len: 1},                                                               // 173 text
				{Name: "Erhöhungssatz § 8, III AHB", Pos: 174, Len: 5, Kind: Numeric, Decimals: 2},                              // 174-178 number, 2 decimals
				{Name: "letzte Erhöhung § 8,III AHB", Pos: 179, Len: 8, Kind: Date},                                             // 179-186 date DDMMYYYY, unknown parts as 00
				{Name: "Beginn", Pos: 187, Len: 8, Kind: Date},                                                                  // 187-194 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 195, Len: 8, Kind: Date},                                                              // 195-202 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 203, Len: 8, Kind: Date},                                                          // 203-210 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 211, Len: 46, Filler: true},                                                          // 211-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 040, version 1.7. Described in the releases 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.040.htm
		{
			RecordType: "0220", LineOfBusiness: "040", Part: "2", PartPos: 51, Version: "1.7",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.040.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Wagnisart", Pos: 43, Len: 6, Table: "anlage-16"},                  // 43-48 text, values in table anlage-16
				{Name: "Ordnungs-Nummer für Wagnis-Teil", Pos: 49, Len: 2, Kind: Numeric}, // 49-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1},                                     // 51 text
				{Name: "Wagnistext", Pos: 52, Len: 50},                                    // 52-101 text
				{Name: "Wagnisbeschreibung", Pos: 102, Len: 80},                           // 102-181 text
				{Name: "Postleitzahl der Risikoanschrift", Pos: 182, Len: 6},              // 182-187 text
				{Name: "Risikoort", Pos: 188, Len: 25},                                    // 188-212 text
				{Name: "Risikostraße", Pos: 213, Len: 30},                                 // 213-242 text
				{Name: "Referenznummer", Pos: 243, Len: 7},                                // 243-249 text
				{Name: "Leerstellen", Pos: 250, Len: 7, Filler: true},                     // 250-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 040, version 1.6. Described in the releases 2005, 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.040.htm
		{
			RecordType: "0220", LineOfBusiness: "040", Part: "1", PartPos: 51, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.040.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},             // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                        // 33-42 text
				{Name: "Wagnisart", Pos: 43, Len: 6, Table: "anlage-16"},                        // 43-48 text, values in table anlage-16
				{Name: "Ordnungs-Nummer für Wagniszuatz", Pos: 49, Len: 2, Kind: Numeric},       // 49-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1},                                           // 51 text
				{Name: "Berechnungseinheit", Pos: 52, Len: 3, Kind: Numeric, Table: "anlage-9"}, // 52-54 number, no decimals, values in table anlage-9
				{Name: "Mengenschlüssel", Pos: 55, Len: 1, Kind: Numeric, Table: "anlage-10"},   // 55 number, no decimals, values in table anlage-10
				// Supplement S8 at position 56 (release 2005): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnismenge", Pos: 56, Len: 12, Kind: Numeric},                                                    // 56-67 number, no decimals
				{Name: "Währungsschlüssel", Pos: 68, Len: 3, Table: "anlage-3"},                                           // 68-70 text, values in table anlage-3
				{Name: "Beitrag je Berechnungseinheit und Mengenschlüssel", Pos: 71, Len: 13, Kind: Numeric, Decimals: 3}, // 71-83 number, 3 decimals
				{Name: "Mindestbeitrag je Wagnis in Währungseinheiten", Pos: 84, Len: 12, Kind: Numeric, Decimals: 2},     // 84-95 number, 2 decimals
				{Name: "Zuschlagsbetrag in Währungseinheiten", Pos: 96, Len: 12, Kind: Numeric, Decimals: 2},              // 96-107 number, 2 decimals
				{Name: "Abschlagsbetrag in Währungseinheiten", Pos: 108, Len: 12, Kind: Numeric, Decimals: 2},             // 108-119 number, 2 decimals
				{Name: "Gesamtbeitrag in Währungseinheiten", Pos: 120, Len: 12, Kind: Numeric, Decimals: 2},               // 120-131 number, 2 decimals
				{Name: "Summenart 1", Pos: 132, Len: 1, Table: "0210.040/1/12"},                                           // 132 text, values in table 0210.040/1/12
				// Supplement S8 at position 133 (release 2005, 2007, 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 1 in Tausend Währungseinheiten", Pos: 133, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 133-141 number, decimal places not stated
				{Name: "Summenart 2", Pos: 142, Len: 1}, // 142 text
				// Supplement S8 at position 143 (release 2005, 2007, 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 2 in Tausend Währungseinheiten", Pos: 143, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 143-151 number, decimal places not stated
				{Name: "Summenart 3", Pos: 152, Len: 1}, // 152 text
				// Supplement S8 at position 153 (release 2005, 2007, 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 3 in Tausend Währungseinheiten", Pos: 153, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 153-161 number, decimal places not stated
				{Name: "Summenart 4", Pos: 162, Len: 1}, // 162 text
				// Supplement S8 at position 163 (release 2005, 2007, 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Deckungssumme 4 in Tausend Währungseinheiten", Pos: 163, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 163-171 number, decimal places not stated
				{Name: "Kennzeichen für Jahres-Maximierung", Pos: 172, Len: 1, Table: "0210.040/1/24"},                          // 172 text, values in table 0210.040/1/24
				{Name: "Kennung Erhöhungssatz", Pos: 173, Len: 1},                                                               // 173 text
				{Name: "Erhöhungssatz § 8, III AHB", Pos: 174, Len: 5, Kind: Numeric, Decimals: 2},                              // 174-178 number, 2 decimals
				{Name: "letzte Erhöhung § 8,III AHB", Pos: 179, Len: 8, Kind: Date},                                             // 179-186 date DDMMYYYY, unknown parts as 00
				{Name: "Beginn", Pos: 187, Len: 8, Kind: Date},                                                                  // 187-194 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 195, Len: 8, Kind: Date},                                                              // 195-202 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 203, Len: 8, Kind: Date},                                                          // 203-210 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 211, Len: 46, Filler: true},                                                          // 211-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 040, version 1.6. Described in the releases 2005, 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.040.htm
		{
			RecordType: "0220", LineOfBusiness: "040", Part: "2", PartPos: 51, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.040.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Wagnisart", Pos: 43, Len: 6, Table: "anlage-16"},                  // 43-48 text, values in table anlage-16
				{Name: "Ordnungs-Nummer für Wagnis-Teil", Pos: 49, Len: 2, Kind: Numeric}, // 49-50 number, no decimals
				{Name: "Satznummer", Pos: 51, Len: 1},                                     // 51 text
				{Name: "Wagnistext", Pos: 52, Len: 50},                                    // 52-101 text
				{Name: "Wagnisbeschreibung", Pos: 102, Len: 80, Kind: Numeric},            // 102-181 number, no decimals
				{Name: "Postleitzahl der Risikoanschrift", Pos: 182, Len: 6},              // 182-187 text
				{Name: "Risikoort", Pos: 188, Len: 25},                                    // 188-212 text
				{Name: "Risikostraße", Pos: 213, Len: 30},                                 // 213-242 text
				{Name: "Referenznummer", Pos: 243, Len: 7},                                // 243-249 text
				{Name: "Leerstellen", Pos: 250, Len: 7, Filler: true},                     // 250-256 filler, blank
			},
		},
	}
}

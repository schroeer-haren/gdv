// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_054 returns the layouts of 0220_054 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_054() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 054, version 2.3. Described in the releases 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.054.htm
		{
			RecordType: "0220", LineOfBusiness: "054", Part: "1", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.054.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                      // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                         // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},      // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                   // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                 // 33-42 text
				{Name: "KU-Beginn", Pos: 43, Len: 8, Kind: Date},                         // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "KU-Ausschluss", Pos: 51, Len: 8, Kind: Date},                     // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "KU-Änderungsdatum", Pos: 59, Len: 8, Kind: Date},                 // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "KU-Deckung (Risiko 1)", Pos: 67, Len: 1, Table: "0220.054/1/11"}, // 67 text, values in table 0220.054/1/11
				{Name: "KU-Deckung (Risiko 2)", Pos: 68, Len: 1, Table: "0220.054/1/11"}, // 68 text, values in table 0220.054/1/11
				// Supplement S8 at position 69 (release 2013, 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Tod (Risiko 1)", Pos: 69, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 69-72 number, decimal places not stated
				// Supplement S8 at position 73 (release 2013, 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Invalidität (Risiko 1)", Pos: 73, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 73-76 number, decimal places not stated
				// Supplement S8 at position 77 (release 2013, 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Heilkosten (Risiko 1)", Pos: 77, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 77-80 number, decimal places not stated
				// Supplement S8 at position 81 (release 2013, 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Tagegeld (Risiko 1)", Pos: 81, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 81-84 number, decimal places not stated
				// Supplement S8 at position 85 (release 2013, 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Krankenhaustagegeld (Risiko 1)", Pos: 85, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 85-88 number, decimal places not stated
				{Name: "Anzahl der Plätze (Risiko 1)", Pos: 89, Len: 3, Kind: Numeric},                           // 89-91 number, no decimals
				// Supplement S8 at position 92 (release 2013, 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Tod (Risiko 2)", Pos: 92, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 92-95 number, decimal places not stated
				// Supplement S8 at position 96 (release 2013, 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Invalidität (Risiko 2)", Pos: 96, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 96-99 number, decimal places not stated
				// Supplement S8 at position 100 (release 2013, 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Heilkosten (Risiko 2)", Pos: 100, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 100-103 number, decimal places not stated
				// Supplement S8 at position 104 (release 2013, 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Tagegeld (Risiko 2)", Pos: 104, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 104-107 number, decimal places not stated
				// Supplement S8 at position 108 (release 2013, 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Krankenhaustagegeld (Risiko 2)", Pos: 108, Len: 4, Kind: Numeric, DecimalsUnstated: true},                                                  // 108-111 number, decimal places not stated
				{Name: "Anzahl der Plätze (Risiko 2)", Pos: 112, Len: 3, Kind: Numeric},                                                                            // 112-114 number, no decimals
				{Name: "KU-Beitrag in Währungseinheiten", Pos: 115, Len: 8, Kind: Numeric, Decimals: 1},                                                            // 115-122 number, 1 decimals
				{Name: "KU-Zuschläge in %", Pos: 123, Len: 5, Kind: Numeric, Decimals: 2},                                                                          // 123-127 number, 2 decimals
				{Name: "KU-Abschläge in %", Pos: 128, Len: 5, Kind: Numeric, Decimals: 2},                                                                          // 128-132 number, 2 decimals
				{Name: "KU-Zuschläge in Währungseinheiten", Pos: 133, Len: 6, Kind: Numeric, Decimals: 2},                                                          // 133-138 number, 2 decimals
				{Name: "KU-Abschläge in Währungseinheiten", Pos: 139, Len: 6, Kind: Numeric, Decimals: 2},                                                          // 139-144 number, 2 decimals
				{Name: "Flottenrabatt in %", Pos: 145, Len: 3, Kind: Numeric, Decimals: 1},                                                                         // 145-147 number, 1 decimals
				{Name: "Gültige AKB", Pos: 148, Len: 4, Kind: Numeric},                                                                                             // 148-151 number, no decimals
				{Name: "Provision", Pos: 152, Len: 4, Kind: Numeric, Decimals: 2},                                                                                  // 152-155 number, 2 decimals
				{Name: "Kennzeichen für abweichende Provision", Pos: 156, Len: 1, Table: "0052/1/18"},                                                              // 156 text, values in table 0052/1/18
				{Name: "Tarifbeitrag 100 % für Kraftfahrt-Unfall in Währungseinheiten", Pos: 157, Len: 8, Kind: Numeric, Decimals: 1},                              // 157-164 number, 1 decimals
				{Name: "Kennzeichen, ob das Krankenhaustagegeld mit oder ohne Einschluss Genesungsgeld ist (Risiko 1).", Pos: 165, Len: 1, Table: "0220.054/1/35"}, // 165 text, values in table 0220.054/1/35
				{Name: "Kennzeichen, ob das Krankenhaustagegeld mit oder ohne Einschluss Genesungsgeld ist (Risiko 2).", Pos: 166, Len: 1, Table: "0220.054/1/35"}, // 166 text, values in table 0220.054/1/35
				{Name: "Referenznummer", Pos: 167, Len: 7},                                                                                                         // 167-173 text
				{Name: "Lfd. Nummer", Pos: 174, Len: 4},                                                                                                            // 174-177 text
				{Name: "Tarif", Pos: 178, Len: 10},                                                                                                                 // 178-187 text
				{Name: "Personennummer / lfd. Nummer", Pos: 188, Len: 17},                                                                                          // 188-204 text
				{Name: "Leerstellen", Pos: 205, Len: 51, Filler: true},                                                                                             // 205-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                                                              // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 054, version 2.3. Described in the releases 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.054.htm
		{
			RecordType: "0220", LineOfBusiness: "054", Part: "2", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.054.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Produktkennung", Pos: 43, Len: 20},                          // 43-62 text
				{Name: "Versicherte Gefahren", Pos: 63, Len: 30},                    // 63-92 text
				{Name: "Geltungsbereich", Pos: 93, Len: 30},                         // 93-122 text
				{Name: "Geltungsbereicheinschränkung", Pos: 123, Len: 30},           // 123-152 text
				{Name: "Leerstellen", Pos: 153, Len: 103, Filler: true},             // 153-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                              // 256 text
			},
		},
		// Record type 0220, part 1, line of business 054, version 2.2. Described in the releases 2005, 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.054.htm
		{
			RecordType: "0220", LineOfBusiness: "054", Part: "1", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.054.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                      // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                         // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},      // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                   // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                 // 33-42 text
				{Name: "KU-Beginn", Pos: 43, Len: 8, Kind: Date},                         // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "KU-Ausschluss", Pos: 51, Len: 8, Kind: Date},                     // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "KU-Änderungsdatum", Pos: 59, Len: 8, Kind: Date},                 // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "KU-Deckung (Risiko 1)", Pos: 67, Len: 1, Table: "0220.054/1/11"}, // 67 text, values in table 0220.054/1/11
				{Name: "KU-Deckung (Risiko 2)", Pos: 68, Len: 1, Table: "0220.054/1/11"}, // 68 text, values in table 0220.054/1/11
				// Supplement S8 at position 69 (release 2005, 2007, 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Tod (Risiko 1)", Pos: 69, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 69-72 number, decimal places not stated
				// Supplement S8 at position 73 (release 2005, 2007, 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Invalidität (Risiko 1)", Pos: 73, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 73-76 number, decimal places not stated
				// Supplement S8 at position 77 (release 2005, 2007, 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Heilkosten (Risiko 1)", Pos: 77, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 77-80 number, decimal places not stated
				// Supplement S8 at position 81 (release 2005, 2007, 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Tagegeld (Risiko 1)", Pos: 81, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 81-84 number, decimal places not stated
				// Supplement S8 at position 85 (release 2005, 2007, 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Krankenhaustagegeld (Risiko 1)", Pos: 85, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 85-88 number, decimal places not stated
				{Name: "Anzahl der Plätze (Risiko 1)", Pos: 89, Len: 3, Kind: Numeric},                           // 89-91 number, no decimals
				// Supplement S8 at position 92 (release 2005, 2007, 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Tod (Risiko 2)", Pos: 92, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 92-95 number, decimal places not stated
				// Supplement S8 at position 96 (release 2005, 2007, 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Invalidität (Risiko 2)", Pos: 96, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 96-99 number, decimal places not stated
				// Supplement S8 at position 100 (release 2005, 2007, 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Heilkosten (Risiko 2)", Pos: 100, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 100-103 number, decimal places not stated
				// Supplement S8 at position 104 (release 2005, 2007, 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Tagegeld (Risiko 2)", Pos: 104, Len: 4, Kind: Numeric, DecimalsUnstated: true}, // 104-107 number, decimal places not stated
				// Supplement S8 at position 108 (release 2005, 2007, 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Krankenhaustagegeld (Risiko 2)", Pos: 108, Len: 4, Kind: Numeric, DecimalsUnstated: true},                                                  // 108-111 number, decimal places not stated
				{Name: "Anzahl der Plätze (Risiko 2)", Pos: 112, Len: 3, Kind: Numeric},                                                                            // 112-114 number, no decimals
				{Name: "KU-Beitrag in Währungseinheiten", Pos: 115, Len: 8, Kind: Numeric, Decimals: 1},                                                            // 115-122 number, 1 decimals
				{Name: "KU-Zuschläge in %", Pos: 123, Len: 5, Kind: Numeric, Decimals: 2},                                                                          // 123-127 number, 2 decimals
				{Name: "KU-Abschläge in %", Pos: 128, Len: 5, Kind: Numeric, Decimals: 2},                                                                          // 128-132 number, 2 decimals
				{Name: "KU-Zuschläge in Währungseinheiten", Pos: 133, Len: 6, Kind: Numeric, Decimals: 2},                                                          // 133-138 number, 2 decimals
				{Name: "KU-Abschläge in Währungseinheiten", Pos: 139, Len: 6, Kind: Numeric, Decimals: 2},                                                          // 139-144 number, 2 decimals
				{Name: "Flottenrabatt in %", Pos: 145, Len: 3, Kind: Numeric, Decimals: 1},                                                                         // 145-147 number, 1 decimals
				{Name: "Gültige AKB", Pos: 148, Len: 4, Kind: Numeric},                                                                                             // 148-151 number, no decimals
				{Name: "Provision", Pos: 152, Len: 4, Kind: Numeric, Decimals: 2},                                                                                  // 152-155 number, 2 decimals
				{Name: "Kennzeichen für abweichende Provision", Pos: 156, Len: 1, Table: "0052/1/18"},                                                              // 156 text, values in table 0052/1/18
				{Name: "Tarifbeitrag 100 % für Kraftfahrt-Unfall in Währungseinheiten", Pos: 157, Len: 8, Kind: Numeric, Decimals: 1},                              // 157-164 number, 1 decimals
				{Name: "Kennzeichen, ob das Krankenhaustagegeld mit oder ohne Einschluss Genesungsgeld ist (Risiko 1).", Pos: 165, Len: 1, Table: "0220.054/1/35"}, // 165 text, values in table 0220.054/1/35
				{Name: "Kennzeichen, ob das Krankenhaustagegeld mit oder ohne Einschluss Genesungsgeld ist (Risiko 2).", Pos: 166, Len: 1, Table: "0220.054/1/35"}, // 166 text, values in table 0220.054/1/35
				{Name: "Referenznummer", Pos: 167, Len: 7},                                                                                                         // 167-173 text
				{Name: "Lfd. Nummer", Pos: 174, Len: 4},                                                                                                            // 174-177 text
				{Name: "Tarif", Pos: 178, Len: 10},                                                                                                                 // 178-187 text
				{Name: "Personennummer / lfd. Nummer", Pos: 188, Len: 17},                                                                                          // 188-204 text
				{Name: "Leerstellen", Pos: 205, Len: 51, Filler: true},                                                                                             // 205-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                                                              // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 054, version 2.2. Described in the releases 2005, 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.054.htm
		{
			RecordType: "0220", LineOfBusiness: "054", Part: "2", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.054.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Produktkennung", Pos: 43, Len: 20},                          // 43-62 text
				{Name: "Versicherte Gefahren", Pos: 63, Len: 30},                    // 63-92 text
				{Name: "Geltungsbereich", Pos: 93, Len: 30},                         // 93-122 text
				{Name: "Geltungsbereicheinschränkung", Pos: 123, Len: 30},           // 123-152 text
				{Name: "Leerstellen", Pos: 153, Len: 103, Filler: true},             // 153-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                              // 256 text
			},
		},
	}
}

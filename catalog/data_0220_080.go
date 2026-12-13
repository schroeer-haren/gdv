// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_080 returns the layouts of 0220_080 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_080() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 080, version 1.6. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.080.htm
		{
			RecordType: "0220", LineOfBusiness: "080", Part: "1", PartPos: 49, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.080.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                             // 33-42 text
				{Name: "lfd. Nr. Versicherungsgrundstück", Pos: 43, Len: 3, Kind: Numeric},                                           // 43-45 number, no decimals
				{Name: "lfd. Nr. Objekt / Komplex", Pos: 46, Len: 3, Kind: Numeric},                                                  // 46-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1, Kind: Numeric},                                                                 // 49 number, no decimals
				{Name: "Beschreibung zu lfd. Nr. Objekt / Komplex", Pos: 50, Len: 30},                                                // 50-79 text
				{Name: "Länderkennzeichen", Pos: 80, Len: 3, Table: "anlage-63"},                                                     // 80-82 text, values in table anlage-63
				{Name: "Postleitzahl", Pos: 83, Len: 6},                                                                              // 83-88 text
				{Name: "Ort", Pos: 89, Len: 25},                                                                                      // 89-113 text
				{Name: "Straße", Pos: 114, Len: 30},                                                                                  // 114-143 text
				{Name: "Kennzeichen für weitere nicht spezifizierte Versicherungsgrundstücke", Pos: 144, Len: 1, Table: "0052/1/18"}, // 144 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 145, Len: 112, Filler: true},                                                              // 145-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 080, version 1.6. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.080.htm
		{
			RecordType: "0220", LineOfBusiness: "080", Part: "2", PartPos: 49, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.080.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                 // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                 // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                              // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                            // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                         // 33-42 text
				{Name: "lfd. Nr. Versicherungsgrundstück", Pos: 43, Len: 3, Kind: Numeric},                       // 43-45 number, no decimals
				{Name: "lfd. Nr. Objekt / Komplex", Pos: 46, Len: 3, Kind: Numeric},                              // 46-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1, Kind: Numeric},                                             // 49 number, no decimals
				{Name: "Position der Deklaration", Pos: 50, Len: 8},                                              // 50-57 text
				{Name: "Art der Summe", Pos: 58, Len: 2, Kind: Numeric, Table: "anlage-39"},                      // 58-59 number, no decimals, values in table anlage-39
				{Name: "Basisjahr", Pos: 60, Len: 4, Kind: Numeric},                                              // 60-63 number, no decimals
				{Name: "Basisversicherungssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric},          // 64-75 number, no decimals
				{Name: "Wertzuschlag / Baupreisindex", Pos: 76, Len: 7, Kind: Numeric, Decimals: 2},              // 76-82 number, 2 decimals
				{Name: "Versicherungssumme aktuell in Währungseinheiten", Pos: 83, Len: 12, Kind: Numeric},       // 83-94 number, no decimals
				{Name: "Basisbeitrag in Währungseinheiten", Pos: 95, Len: 12, Kind: Numeric, Decimals: 2},        // 95-106 number, 2 decimals
				{Name: "Prämienrichtzahl", Pos: 107, Len: 4, Kind: Numeric},                                      // 107-110 number, no decimals
				{Name: "Prämienfaktor / gleitender Neuwertfaktor", Pos: 111, Len: 4, Kind: Numeric, Decimals: 2}, // 111-114 number, 2 decimals
				{Name: "Beitrag aktuell in Währungseinheiten", Pos: 115, Len: 12, Kind: Numeric, Decimals: 2},    // 115-126 number, 2 decimals
				{Name: "Art der Summenanpassung", Pos: 127, Len: 1, Table: "0220.080/2/21"},                      // 127 text, values in table 0220.080/2/21
				{Name: "Summenanpassung - %-Satz", Pos: 128, Len: 5, Kind: Numeric, Decimals: 2},                 // 128-132 number, 2 decimals
				{Name: "Datum der letzten Summenanpassung", Pos: 133, Len: 8, Kind: Date},                        // 133-140 date DDMMYYYY, unknown parts as 00
				{Name: "Vorauszahlung in Prozent", Pos: 141, Len: 3, Kind: Numeric, Decimals: 1},                 // 141-143 number, 1 decimals
				{Name: "Bruchteilsatz in Prozent", Pos: 144, Len: 3, Kind: Numeric, Decimals: 1},                 // 144-146 number, 1 decimals
				{Name: "Zuordnung Vorsorgeversicherung", Pos: 147, Len: 4},                                       // 147-150 text
				{Name: "Haftzeit", Pos: 151, Len: 2, Kind: Numeric},                                              // 151-152 number, no decimals
				{Name: "Nachhaftung", Pos: 153, Len: 1, Table: "0052/1/18"},                                      // 153 text, values in table 0052/1/18
				{Name: "Kombinationsschlüssel (EC)", Pos: 154, Len: 9, Table: "anlage-41"},                       // 154-162 text, values in table anlage-41
				{Name: "Statistisches Hauptkonto / Risikokennziffer", Pos: 163, Len: 4, Table: "anlage-38"},      // 163-166 text, values in table anlage-38
				{Name: "Prämiensatz je Position", Pos: 167, Len: 6, Kind: Numeric, Decimals: 3},                  // 167-172 number, 3 decimals
				{Name: "Referenznummer", Pos: 173, Len: 7},                                                       // 173-179 text
				{Name: "Betriebsartenverzeichnis", Pos: 180, Len: 5, Table: "0220.080/2/33"},                     // 180-184 text, values in table 0220.080/2/33
				{Name: "Kombinationsschlüssel (EC) 2", Pos: 185, Len: 20, Table: "0220.080/2/34"},                // 185-204 text, values in table 0220.080/2/34
				{Name: "Leerstellen", Pos: 205, Len: 52, Filler: true},                                           // 205-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 080, version 1.5. Described in the releases 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.080.htm
		{
			RecordType: "0220", LineOfBusiness: "080", Part: "1", PartPos: 49, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.080.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                             // 33-42 text
				{Name: "lfd. Nr. Versicherungsgrundstück", Pos: 43, Len: 3, Kind: Numeric},                                           // 43-45 number, no decimals
				{Name: "lfd. Nr. Objekt / Komplex", Pos: 46, Len: 3, Kind: Numeric},                                                  // 46-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1, Kind: Numeric},                                                                 // 49 number, no decimals
				{Name: "Beschreibung zu lfd. Nr. Objekt / Komplex", Pos: 50, Len: 30},                                                // 50-79 text
				{Name: "Länderkennzeichen", Pos: 80, Len: 3, Table: "anlage-63"},                                                     // 80-82 text, values in table anlage-63
				{Name: "Postleitzahl", Pos: 83, Len: 6},                                                                              // 83-88 text
				{Name: "Ort", Pos: 89, Len: 25},                                                                                      // 89-113 text
				{Name: "Straße", Pos: 114, Len: 30},                                                                                  // 114-143 text
				{Name: "Kennzeichen für weitere nicht spezifizierte Versicherungsgrundstücke", Pos: 144, Len: 1, Table: "0052/1/18"}, // 144 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 145, Len: 112, Filler: true},                                                              // 145-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 080, version 1.5. Described in the releases 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.080.htm
		{
			RecordType: "0220", LineOfBusiness: "080", Part: "2", PartPos: 49, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.080.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                 // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                 // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                              // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                            // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                         // 33-42 text
				{Name: "lfd. Nr. Versicherungsgrundstück", Pos: 43, Len: 3, Kind: Numeric},                       // 43-45 number, no decimals
				{Name: "lfd. Nr. Objekt / Komplex", Pos: 46, Len: 3, Kind: Numeric},                              // 46-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1, Kind: Numeric},                                             // 49 number, no decimals
				{Name: "Position der Deklaration", Pos: 50, Len: 8},                                              // 50-57 text
				{Name: "Art der Summe", Pos: 58, Len: 2, Kind: Numeric, Table: "anlage-39"},                      // 58-59 number, no decimals, values in table anlage-39
				{Name: "Basisjahr", Pos: 60, Len: 4, Kind: Numeric},                                              // 60-63 number, no decimals
				{Name: "Basiversicherungssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric},           // 64-75 number, no decimals
				{Name: "Wertzuschlag / Baupreisindex", Pos: 76, Len: 7, Kind: Numeric, Decimals: 2},              // 76-82 number, 2 decimals
				{Name: "Versicherungssumme aktuell in Währungseinheiten", Pos: 83, Len: 12, Kind: Numeric},       // 83-94 number, no decimals
				{Name: "Basisbeitrag in Währungseinheiten", Pos: 95, Len: 12, Kind: Numeric, Decimals: 2},        // 95-106 number, 2 decimals
				{Name: "Prämienrichtzahl", Pos: 107, Len: 4, Kind: Numeric},                                      // 107-110 number, no decimals
				{Name: "Prämienfaktor / gleitender Neuwertfaktor", Pos: 111, Len: 4, Kind: Numeric, Decimals: 2}, // 111-114 number, 2 decimals
				{Name: "Beitrag aktuell in Währungseinheiten", Pos: 115, Len: 12, Kind: Numeric, Decimals: 2},    // 115-126 number, 2 decimals
				{Name: "Art der Summenanpassung", Pos: 127, Len: 1, Table: "0220.080/2/21"},                      // 127 text, values in table 0220.080/2/21
				{Name: "Summenanpassung - %-Satz", Pos: 128, Len: 5, Kind: Numeric, Decimals: 2},                 // 128-132 number, 2 decimals
				{Name: "Datum der letzten Summenanpassung", Pos: 133, Len: 8, Kind: Date},                        // 133-140 date DDMMYYYY, unknown parts as 00
				{Name: "Vorauszahlung in Prozent", Pos: 141, Len: 3, Kind: Numeric, Decimals: 1},                 // 141-143 number, 1 decimals
				{Name: "Bruchteilsatz in Prozent", Pos: 144, Len: 3, Kind: Numeric, Decimals: 1},                 // 144-146 number, 1 decimals
				{Name: "Zuordnung Vorsorgeversicherung", Pos: 147, Len: 4},                                       // 147-150 text
				{Name: "Haftzeit", Pos: 151, Len: 2, Kind: Numeric},                                              // 151-152 number, no decimals
				{Name: "Nachhaftung", Pos: 153, Len: 1, Table: "0052/1/18"},                                      // 153 text, values in table 0052/1/18
				{Name: "Kombinationsschlüssel (EC)", Pos: 154, Len: 9, Table: "anlage-41"},                       // 154-162 text, values in table anlage-41
				{Name: "Statistisches Hauptkonto / Risikokennziffer", Pos: 163, Len: 4, Table: "anlage-38"},      // 163-166 text, values in table anlage-38
				{Name: "Prämiensatz je Position", Pos: 167, Len: 6, Kind: Numeric, Decimals: 3},                  // 167-172 number, 3 decimals
				{Name: "Referenznummer", Pos: 173, Len: 7},                                                       // 173-179 text
				{Name: "Betriebsartenverzeichnis", Pos: 180, Len: 5, Table: "0220.080/2/33"},                     // 180-184 text, values in table 0220.080/2/33
				{Name: "Kombinationsschlüssel (EC) 2", Pos: 185, Len: 20, Table: "0220.080/2/34"},                // 185-204 text, values in table 0220.080/2/34
				{Name: "Leerstellen", Pos: 205, Len: 52, Filler: true},                                           // 205-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 080, version 1.4. Described in the releases 2005, 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.080.htm
		{
			RecordType: "0220", LineOfBusiness: "080", Part: "1", PartPos: 49, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.080.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                             // 33-42 text
				{Name: "lfd. Nr. Versicherungsgrundstück", Pos: 43, Len: 3, Kind: Numeric},                                           // 43-45 number, no decimals
				{Name: "lfd. Nr. Objekt / Komplex", Pos: 46, Len: 3, Kind: Numeric},                                                  // 46-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1, Kind: Numeric},                                                                 // 49 number, no decimals
				{Name: "Beschreibung zu lfd. Nr. Objekt / Komplex", Pos: 50, Len: 30},                                                // 50-79 text
				{Name: "Länderkennzeichen", Pos: 80, Len: 3, Table: "anlage-63"},                                                     // 80-82 text, values in table anlage-63
				{Name: "Postleitzahl", Pos: 83, Len: 6},                                                                              // 83-88 text
				{Name: "Ort", Pos: 89, Len: 25},                                                                                      // 89-113 text
				{Name: "Straße", Pos: 114, Len: 30},                                                                                  // 114-143 text
				{Name: "Kennzeichen für weitere nicht spezifizierte Versicherungsgrundstücke", Pos: 144, Len: 1, Table: "0052/1/18"}, // 144 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 145, Len: 112, Filler: true},                                                              // 145-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 080, version 1.4. Described in the releases 2005, 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.080.htm
		{
			RecordType: "0220", LineOfBusiness: "080", Part: "2", PartPos: 49, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.080.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                            // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                         // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                            // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},         // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                      // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                       // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                    // 33-42 text
				{Name: "lfd. Nr. Versicherungsgrundstück", Pos: 43, Len: 3, Kind: Numeric},  // 43-45 number, no decimals
				{Name: "lfd. Nr. Objekt / Komplex", Pos: 46, Len: 3, Kind: Numeric},         // 46-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1, Kind: Numeric},                        // 49 number, no decimals
				{Name: "Position der Deklaration", Pos: 50, Len: 8},                         // 50-57 text
				{Name: "Art der Summe", Pos: 58, Len: 2, Kind: Numeric, Table: "anlage-39"}, // 58-59 number, no decimals, values in table anlage-39
				{Name: "Basisjahr", Pos: 60, Len: 4, Kind: Numeric},                         // 60-63 number, no decimals
				// Supplement S8 at position 64 (release 2005): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Basiversicherungssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric}, // 64-75 number, no decimals
				{Name: "Wertzuschlag / Baupreisindex", Pos: 76, Len: 7, Kind: Numeric, Decimals: 2},    // 76-82 number, 2 decimals
				// Supplement S8 at position 83 (release 2005): decimals set to 0: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Versicherungssumme aktuell in Währungseinheiten", Pos: 83, Len: 12, Kind: Numeric},       // 83-94 number, no decimals
				{Name: "Basisbeitrag in Währungseinheiten", Pos: 95, Len: 12, Kind: Numeric, Decimals: 2},        // 95-106 number, 2 decimals
				{Name: "Prämienrichtzahl", Pos: 107, Len: 4, Kind: Numeric},                                      // 107-110 number, no decimals
				{Name: "Prämienfaktor / gleitender Neuwertfaktor", Pos: 111, Len: 4, Kind: Numeric, Decimals: 2}, // 111-114 number, 2 decimals
				{Name: "Beitrag aktuell in Währungseinheiten", Pos: 115, Len: 12, Kind: Numeric, Decimals: 2},    // 115-126 number, 2 decimals
				{Name: "Art der Summenanpassung", Pos: 127, Len: 1, Table: "0220.080/2/21"},                      // 127 text, values in table 0220.080/2/21
				{Name: "Summenanpassung - %-Satz", Pos: 128, Len: 5, Kind: Numeric, Decimals: 2},                 // 128-132 number, 2 decimals
				{Name: "Datum der letzten Summenanpassung", Pos: 133, Len: 8, Kind: Date},                        // 133-140 date DDMMYYYY, unknown parts as 00
				{Name: "Vorauszahlung in Prozent", Pos: 141, Len: 3, Kind: Numeric, Decimals: 1},                 // 141-143 number, 1 decimals
				{Name: "Bruchteilsatz in Prozent", Pos: 144, Len: 3, Kind: Numeric, Decimals: 1},                 // 144-146 number, 1 decimals
				{Name: "Zuordnung Vorsorgeversicherung", Pos: 147, Len: 4},                                       // 147-150 text
				{Name: "Haftzeit", Pos: 151, Len: 2, Kind: Numeric},                                              // 151-152 number, no decimals
				{Name: "Nachhaftung", Pos: 153, Len: 1, Table: "0052/1/18"},                                      // 153 text, values in table 0052/1/18
				{Name: "Kombinationsschlüssel (EC)", Pos: 154, Len: 9, Table: "anlage-41"},                       // 154-162 text, values in table anlage-41
				{Name: "Statistisches Hauptkonto / Risikokennziffer", Pos: 163, Len: 4, Table: "anlage-38"},      // 163-166 text, values in table anlage-38
				{Name: "Prämiensatz je Position", Pos: 167, Len: 6, Kind: Numeric, Decimals: 3},                  // 167-172 number, 3 decimals
				{Name: "Referenznummer", Pos: 173, Len: 7},                                                       // 173-179 text
				{Name: "Leerstellen", Pos: 180, Len: 77, Filler: true},                                           // 180-256 filler, blank
			},
		},
	}
}

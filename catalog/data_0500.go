// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0500 returns the layouts of 0500 (a record type, with its line of business if the record type did not fit one file).
func layouts0500() []LayoutData {
	return []LayoutData{
		// Record type 0500, part 1, version 1.8. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0500.htm
		{
			RecordType: "0500", Part: "1", PartPos: 66, Version: "1.8",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0500.htm",
			Discriminators: []Discriminator{
				{Pos: 256, Values: []string{"1"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                // 33-42 text
				{Name: "Schadennummer des VU", Pos: 43, Len: 20},                                                        // 43-62 text
				{Name: "lfd. Nummer des Bearbeitungsvorganges", Pos: 63, Len: 3, Kind: Numeric},                         // 63-65 number, no decimals
				{Name: "Satznummer", Pos: 66, Len: 1, Kind: Numeric},                                                    // 66 number, no decimals
				{Name: "Lieferart", Pos: 67, Len: 1, Table: "anlage-51"},                                                // 67 text, values in table anlage-51
				{Name: "Bearbeitungsdatum", Pos: 68, Len: 8, Kind: Date},                                                // 68-75 date DDMMYYYY, unknown parts as 00
				{Name: "Schadennummer des Vermittlers", Pos: 76, Len: 20},                                               // 76-95 text
				{Name: "A, F, B", Pos: 96, Len: 1, Table: "0400/1/42"},                                                  // 96 text, values in table 0400/1/42
				{Name: "Anteil in %", Pos: 97, Len: 5, Kind: Numeric, Decimals: 3},                                      // 97-101 number, 3 decimals
				{Name: "Schadendatum", Pos: 102, Len: 8, Kind: Date},                                                    // 102-109 date DDMMYYYY, unknown parts as 00
				{Name: "Schadenmeldedatum", Pos: 110, Len: 8, Kind: Date},                                               // 110-117 date DDMMYYYY, unknown parts as 00
				{Name: "Risiko-Beginn-Datum/Zeichnungsjahr", Pos: 118, Len: 8, Kind: Date},                              // 118-125 date DDMMYYYY, unknown parts as 00
				{Name: "Schadensparte", Pos: 126, Len: 3},                                                               // 126-128 text
				{Name: "Schadenursache", Pos: 129, Len: 3, Table: "anlage-58"},                                          // 129-131 text, values in table anlage-58
				{Name: "Regulierungsart", Pos: 132, Len: 1, Table: "0500/1/21"},                                         // 132 text, values in table 0500/1/21
				{Name: "Zahlungsempfänger", Pos: 133, Len: 2, Table: "0500/1/22"},                                       // 133-134 text, values in table 0500/1/22
				{Name: "Währungsschlüssel", Pos: 135, Len: 3, Table: "anlage-3"},                                        // 135-137 text, values in table anlage-3
				{Name: "Zahlungsart", Pos: 138, Len: 2, Table: "anlage-65"},                                             // 138-139 text, values in table anlage-65
				{Name: "Betrag in Währungseinheiten gemäß Zahlungsart", Pos: 140, Len: 13, Kind: Numeric, Decimals: 2},  // 140-152 number, 2 decimals
				{Name: "Vorzeichen", Pos: 153, Len: 1, Table: "0210.580/1/24"},                                          // 153 text, values in table 0210.580/1/24
				{Name: "Schadenbearbeitungskosten in Währungseinheiten", Pos: 154, Len: 13, Kind: Numeric, Decimals: 2}, // 154-166 number, 2 decimals
				{Name: "Vorzeichen", Pos: 167, Len: 1, Table: "0210.580/1/24"},                                          // 167 text, values in table 0210.580/1/24
				{Name: "Selbstbehalt", Pos: 168, Len: 1, Table: "0052/1/18"},                                            // 168 text, values in table 0052/1/18
				{Name: "Franchisebetrag in Währungseinheiten", Pos: 169, Len: 13, Kind: Numeric, Decimals: 2},           // 169-181 number, 2 decimals
				{Name: "Vorzeichen", Pos: 182, Len: 1, Table: "0210.580/1/24"},                                          // 182 text, values in table 0210.580/1/24
				{Name: "Teilungsabkommen", Pos: 183, Len: 1, Table: "0500/1/32"},                                        // 183 text, values in table 0500/1/32
				{Name: "Erledigter Schaden", Pos: 184, Len: 1, Table: "0500/1/33"},                                      // 184 text, values in table 0500/1/33
				{Name: "Sachverständiger", Pos: 185, Len: 1, Table: "0052/1/18"},                                        // 185 text, values in table 0052/1/18
				{Name: "Mehrzweckfeld", Pos: 186, Len: 30},                                                              // 186-215 text
				{Name: "Risikoinformation", Pos: 216, Len: 20},                                                          // 216-235 text
				{Name: "Neuanlage", Pos: 236, Len: 1, Table: "0500/1/37"},                                               // 236 text, values in table 0500/1/37
				{Name: "Ordnungsbegriff", Pos: 237, Len: 17},                                                            // 237-253 text
				{Name: "Leerstellen", Pos: 254, Len: 2, Filler: true},                                                   // 254-255 filler, blank
				// Supplement S3 at position 256 (release 2018, 2023): the page describes it as a repetition or constant ("1"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummer40", Pos: 256, Len: 1}, // 256 text
			},
		},
		// Record type 0500, part 2, version 1.8. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0500.htm
		{
			RecordType: "0500", Part: "2", PartPos: 256, Version: "1.8",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0500.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                 // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                 // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},              // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                            // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                         // 33-42 text
				{Name: "Schadenursache - alle Sparten", Pos: 43, Len: 4, Table: "anlage-132"},    // 43-46 text, values in table anlage-132
				{Name: "Internes Ordnungsmerkmal des VM", Pos: 47, Len: 50},                      // 47-96 text
				{Name: "Referenznummer", Pos: 97, Len: 7},                                        // 97-103 text
				{Name: "Schadennummer des VU", Pos: 104, Len: 20},                                // 104-123 text
				{Name: "Schadennummer des Vermittlers", Pos: 124, Len: 20},                       // 124-143 text
				{Name: "Höhe der Schadenreserve", Pos: 144, Len: 14, Kind: Numeric, Decimals: 2}, // 144-157 number, 2 decimals
				{Name: "Große Haverei", Pos: 158, Len: 1, Table: "0052/1/18"},                    // 158 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 159, Len: 97, Filler: true},                           // 159-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                           // 256 text
			},
		},
		// Record type 0500, part 1, version 1.7. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0500.htm
		{
			RecordType: "0500", Part: "1", PartPos: 66, Version: "1.7",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0500.htm",
			Discriminators: []Discriminator{
				{Pos: 256, Values: []string{"1"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                // 33-42 text
				{Name: "Schadennummer des VU", Pos: 43, Len: 20},                                                        // 43-62 text
				{Name: "lfd. Nummer des Bearbeitungsvorganges", Pos: 63, Len: 3, Kind: Numeric},                         // 63-65 number, no decimals
				{Name: "Satznummer", Pos: 66, Len: 1, Kind: Numeric},                                                    // 66 number, no decimals
				{Name: "Lieferart", Pos: 67, Len: 1, Table: "anlage-51"},                                                // 67 text, values in table anlage-51
				{Name: "Bearbeitungsdatum", Pos: 68, Len: 8, Kind: Date},                                                // 68-75 date DDMMYYYY, unknown parts as 00
				{Name: "Schadennummer des Vermittlers", Pos: 76, Len: 20},                                               // 76-95 text
				{Name: "A, F, B", Pos: 96, Len: 1, Table: "0400/1/42"},                                                  // 96 text, values in table 0400/1/42
				{Name: "Anteil in %", Pos: 97, Len: 5, Kind: Numeric, Decimals: 3},                                      // 97-101 number, 3 decimals
				{Name: "Schadendatum", Pos: 102, Len: 8, Kind: Date},                                                    // 102-109 date DDMMYYYY, unknown parts as 00
				{Name: "Schadenmeldedatum", Pos: 110, Len: 8, Kind: Date},                                               // 110-117 date DDMMYYYY, unknown parts as 00
				{Name: "Risiko-Beginn-Datum/Zeichnungsjahr", Pos: 118, Len: 8, Kind: Date},                              // 118-125 date DDMMYYYY, unknown parts as 00
				{Name: "Schadensparte", Pos: 126, Len: 3},                                                               // 126-128 text
				{Name: "Schadenursache", Pos: 129, Len: 3, Table: "anlage-58"},                                          // 129-131 text, values in table anlage-58
				{Name: "Regulierungsart", Pos: 132, Len: 1, Table: "0500/1/21"},                                         // 132 text, values in table 0500/1/21
				{Name: "Zahlungsempfänger", Pos: 133, Len: 2, Table: "0500/1/22"},                                       // 133-134 text, values in table 0500/1/22
				{Name: "Währungsschlüssel", Pos: 135, Len: 3, Table: "anlage-3"},                                        // 135-137 text, values in table anlage-3
				{Name: "Zahlungsart", Pos: 138, Len: 2, Table: "anlage-65"},                                             // 138-139 text, values in table anlage-65
				{Name: "Betrag in Währungseinheiten gemäß Zahlungsart", Pos: 140, Len: 13, Kind: Numeric, Decimals: 2},  // 140-152 number, 2 decimals
				{Name: "Vorzeichen", Pos: 153, Len: 1, Table: "0210.580/1/24"},                                          // 153 text, values in table 0210.580/1/24
				{Name: "Schadenbearbeitungskosten in Währungseinheiten", Pos: 154, Len: 13, Kind: Numeric, Decimals: 2}, // 154-166 number, 2 decimals
				{Name: "Vorzeichen", Pos: 167, Len: 1, Table: "0210.580/1/24"},                                          // 167 text, values in table 0210.580/1/24
				{Name: "Selbstbehalt", Pos: 168, Len: 1, Table: "0052/1/18"},                                            // 168 text, values in table 0052/1/18
				{Name: "Franchisebetrag in Währungseinheiten", Pos: 169, Len: 13, Kind: Numeric, Decimals: 2},           // 169-181 number, 2 decimals
				{Name: "Vorzeichen", Pos: 182, Len: 1, Table: "0210.580/1/24"},                                          // 182 text, values in table 0210.580/1/24
				{Name: "Teilungsabkommen", Pos: 183, Len: 1, Table: "0500/1/32"},                                        // 183 text, values in table 0500/1/32
				{Name: "Erledigter Schaden", Pos: 184, Len: 1, Table: "0500/1/33"},                                      // 184 text, values in table 0500/1/33
				{Name: "Sachverständiger", Pos: 185, Len: 1, Table: "0052/1/18"},                                        // 185 text, values in table 0052/1/18
				{Name: "Mehrzweckfeld", Pos: 186, Len: 30},                                                              // 186-215 text
				{Name: "Risikoinformation", Pos: 216, Len: 20},                                                          // 216-235 text
				{Name: "Neuanlage", Pos: 236, Len: 1, Table: "0500/1/37"},                                               // 236 text, values in table 0500/1/37
				{Name: "Ordnungsbegriff", Pos: 237, Len: 17},                                                            // 237-253 text
				{Name: "Leerstellen", Pos: 254, Len: 2, Filler: true},                                                   // 254-255 filler, blank
				// Supplement S3 at position 256 (release 2015): the page describes it as a repetition or constant ("1"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummer40", Pos: 256, Len: 1}, // 256 text
			},
		},
		// Record type 0500, part 2, version 1.7. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0500.htm
		{
			RecordType: "0500", Part: "2", PartPos: 256, Version: "1.7",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0500.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                 // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                 // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},              // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                            // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                         // 33-42 text
				{Name: "Schadenursache - alle Sparten", Pos: 43, Len: 4, Table: "anlage-132"},    // 43-46 text, values in table anlage-132
				{Name: "Internes Ordnungsmerkmal des VM", Pos: 47, Len: 50},                      // 47-96 text
				{Name: "Referenznummer", Pos: 97, Len: 7},                                        // 97-103 text
				{Name: "Schadennummer des VU", Pos: 104, Len: 20},                                // 104-123 text
				{Name: "Schadennummer des Vermittlers", Pos: 124, Len: 20},                       // 124-143 text
				{Name: "Höhe der Schadenreserve", Pos: 144, Len: 14, Kind: Numeric, Decimals: 2}, // 144-157 number, 2 decimals
				{Name: "Leerstellen", Pos: 158, Len: 98, Filler: true},                           // 158-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                           // 256 text
			},
		},
		// Record type 0500, part 1, version 1.6. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0500.htm
		{
			RecordType: "0500", Part: "1", PartPos: 66, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0500.htm",
			Discriminators: []Discriminator{
				{Pos: 256, Values: []string{"1"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                // 33-42 text
				{Name: "Schadennummer des VU", Pos: 43, Len: 20},                                                        // 43-62 text
				{Name: "lfd. Nummer des Bearbeitungsvorganges", Pos: 63, Len: 3, Kind: Numeric},                         // 63-65 number, no decimals
				{Name: "Satznummer", Pos: 66, Len: 1, Kind: Numeric},                                                    // 66 number, no decimals
				{Name: "Lieferart", Pos: 67, Len: 1, Table: "anlage-51"},                                                // 67 text, values in table anlage-51
				{Name: "Bearbeitungsdatum", Pos: 68, Len: 8, Kind: Date},                                                // 68-75 date DDMMYYYY, unknown parts as 00
				{Name: "Schadennummer des Vermittlers", Pos: 76, Len: 20},                                               // 76-95 text
				{Name: "A, F, B", Pos: 96, Len: 1, Table: "0400/1/42"},                                                  // 96 text, values in table 0400/1/42
				{Name: "Anteil in %", Pos: 97, Len: 5, Kind: Numeric, Decimals: 3},                                      // 97-101 number, 3 decimals
				{Name: "Schadendatum", Pos: 102, Len: 8, Kind: Date},                                                    // 102-109 date DDMMYYYY, unknown parts as 00
				{Name: "Schadenmeldedatum", Pos: 110, Len: 8, Kind: Date},                                               // 110-117 date DDMMYYYY, unknown parts as 00
				{Name: "Risiko-Beginn-Datum/Zeichnungsjahr", Pos: 118, Len: 8, Kind: Date},                              // 118-125 date DDMMYYYY, unknown parts as 00
				{Name: "Schadensparte", Pos: 126, Len: 3},                                                               // 126-128 text
				{Name: "Schadenursache", Pos: 129, Len: 3, Table: "anlage-58"},                                          // 129-131 text, values in table anlage-58
				{Name: "Regulierungsart", Pos: 132, Len: 1, Table: "0500/1/21"},                                         // 132 text, values in table 0500/1/21
				{Name: "Zahlungsempfänger", Pos: 133, Len: 2, Table: "0500/1/22"},                                       // 133-134 text, values in table 0500/1/22
				{Name: "Währungsschlüssel", Pos: 135, Len: 3, Table: "anlage-3"},                                        // 135-137 text, values in table anlage-3
				{Name: "Zahlungsart", Pos: 138, Len: 2, Table: "anlage-65"},                                             // 138-139 text, values in table anlage-65
				{Name: "Betrag in Währungseinheiten gemäß Zahlungsart", Pos: 140, Len: 13, Kind: Numeric, Decimals: 2},  // 140-152 number, 2 decimals
				{Name: "Vorzeichen", Pos: 153, Len: 1, Table: "0210.580/1/24"},                                          // 153 text, values in table 0210.580/1/24
				{Name: "Schadenbearbeitungskosten in Währungseinheiten", Pos: 154, Len: 13, Kind: Numeric, Decimals: 2}, // 154-166 number, 2 decimals
				{Name: "Vorzeichen", Pos: 167, Len: 1, Table: "0210.580/1/24"},                                          // 167 text, values in table 0210.580/1/24
				{Name: "Selbstbehalt", Pos: 168, Len: 1, Table: "0052/1/18"},                                            // 168 text, values in table 0052/1/18
				{Name: "Franchisebetrag in Währungseinheiten", Pos: 169, Len: 13, Kind: Numeric, Decimals: 2},           // 169-181 number, 2 decimals
				{Name: "Vorzeichen", Pos: 182, Len: 1, Table: "0210.580/1/24"},                                          // 182 text, values in table 0210.580/1/24
				{Name: "Teilungsabkommen", Pos: 183, Len: 1, Table: "0500/1/32"},                                        // 183 text, values in table 0500/1/32
				{Name: "Erledigter Schaden", Pos: 184, Len: 1, Table: "0500/1/33"},                                      // 184 text, values in table 0500/1/33
				{Name: "Sachverständiger", Pos: 185, Len: 1, Table: "0052/1/18"},                                        // 185 text, values in table 0052/1/18
				{Name: "Mehrzweckfeld", Pos: 186, Len: 30},                                                              // 186-215 text
				{Name: "Risikoinformation", Pos: 216, Len: 20},                                                          // 216-235 text
				{Name: "Neuanlage", Pos: 236, Len: 1, Table: "0500/1/37"},                                               // 236 text, values in table 0500/1/37
				{Name: "Ordnungsbegriff", Pos: 237, Len: 17},                                                            // 237-253 text
				{Name: "Leerstellen", Pos: 254, Len: 2, Filler: true},                                                   // 254-255 filler, blank
				// Supplement S3 at position 256 (release 2013): the page describes it as a repetition or constant ("1"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummer", Pos: 256, Len: 1}, // 256 text
			},
		},
		// Record type 0500, part 2, version 1.6. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0500.htm
		{
			RecordType: "0500", Part: "2", PartPos: 256, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0500.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                              // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                              // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},           // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                        // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                         // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                      // 33-42 text
				{Name: "Schadenursache - alle Sparten", Pos: 43, Len: 4, Table: "anlage-132"}, // 43-46 text, values in table anlage-132
				{Name: "Internes Ordnungsmerkmal des VM", Pos: 47, Len: 50},                   // 47-96 text
				{Name: "Referenznummer", Pos: 97, Len: 7},                                     // 97-103 text
				{Name: "Schadennummer des VU", Pos: 104, Len: 20},                             // 104-123 text
				{Name: "Schadennummer des Vermittlers", Pos: 124, Len: 20},                    // 124-143 text
				{Name: "Leerstellen", Pos: 144, Len: 112, Filler: true},                       // 144-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                        // 256 text
			},
		},
		// Record type 0500, part 1, version 1.5. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0500.htm
		{
			RecordType: "0500", Part: "1", PartPos: 66, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0500.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                // 33-42 text
				{Name: "Schadennummer des VU", Pos: 43, Len: 20},                                                        // 43-62 text
				{Name: "lfd. Nummer des Bearbeitungsvorganges", Pos: 63, Len: 3, Kind: Numeric},                         // 63-65 number, no decimals
				{Name: "Satznummer", Pos: 66, Len: 1, Kind: Numeric},                                                    // 66 number, no decimals
				{Name: "Lieferart", Pos: 67, Len: 1, Table: "anlage-51"},                                                // 67 text, values in table anlage-51
				{Name: "Bearbeitungsdatum", Pos: 68, Len: 8, Kind: Date},                                                // 68-75 date DDMMYYYY, unknown parts as 00
				{Name: "Schadennummer des Vermittlers", Pos: 76, Len: 20},                                               // 76-95 text
				{Name: "A, F, B", Pos: 96, Len: 1, Table: "0500/1/14"},                                                  // 96 text, values in table 0500/1/14
				{Name: "Anteil in %", Pos: 97, Len: 5, Kind: Numeric, Decimals: 3},                                      // 97-101 number, 3 decimals
				{Name: "Schadendatum", Pos: 102, Len: 8, Kind: Date},                                                    // 102-109 date DDMMYYYY, unknown parts as 00
				{Name: "Schadenmeldedatum", Pos: 110, Len: 8, Kind: Date},                                               // 110-117 date DDMMYYYY, unknown parts as 00
				{Name: "Risiko-Beginn-Datum/Zeichnungsjahr", Pos: 118, Len: 8, Kind: Date},                              // 118-125 date DDMMYYYY, unknown parts as 00
				{Name: "Schadensparte", Pos: 126, Len: 3},                                                               // 126-128 text
				{Name: "Schadenursache", Pos: 129, Len: 3, Table: "anlage-58"},                                          // 129-131 text, values in table anlage-58
				{Name: "Regulierungsart", Pos: 132, Len: 1, Table: "0500/1/21"},                                         // 132 text, values in table 0500/1/21
				{Name: "Zahlungsempfänger", Pos: 133, Len: 2, Table: "0500/1/22"},                                       // 133-134 text, values in table 0500/1/22
				{Name: "Währungsschlüssel", Pos: 135, Len: 3, Table: "anlage-3"},                                        // 135-137 text, values in table anlage-3
				{Name: "Zahlungsart", Pos: 138, Len: 2, Table: "anlage-65"},                                             // 138-139 text, values in table anlage-65
				{Name: "Betrag in Währungseinheiten gemäß Zahlungsart", Pos: 140, Len: 13, Kind: Numeric, Decimals: 2},  // 140-152 number, 2 decimals
				{Name: "Vorzeichen", Pos: 153, Len: 1, Table: "0210.580/1/24"},                                          // 153 text, values in table 0210.580/1/24
				{Name: "Schadenbearbeitungskosten in Währungseinheiten", Pos: 154, Len: 13, Kind: Numeric, Decimals: 2}, // 154-166 number, 2 decimals
				{Name: "Vorzeichen", Pos: 167, Len: 1, Table: "0210.580/1/24"},                                          // 167 text, values in table 0210.580/1/24
				{Name: "Selbstbehalt", Pos: 168, Len: 1, Table: "0052/1/18"},                                            // 168 text, values in table 0052/1/18
				{Name: "Franchisebetrag in Währungseinheiten", Pos: 169, Len: 13, Kind: Numeric, Decimals: 2},           // 169-181 number, 2 decimals
				{Name: "Vorzeichen", Pos: 182, Len: 1, Table: "0210.580/1/24"},                                          // 182 text, values in table 0210.580/1/24
				{Name: "Teilungsabkommen", Pos: 183, Len: 1, Table: "0500/1/32"},                                        // 183 text, values in table 0500/1/32
				{Name: "Erledigter Schaden", Pos: 184, Len: 1, Table: "0500/1/33"},                                      // 184 text, values in table 0500/1/33
				{Name: "Sachverständiger", Pos: 185, Len: 1, Table: "0052/1/18"},                                        // 185 text, values in table 0052/1/18
				{Name: "Mehrzweckfeld", Pos: 186, Len: 30},                                                              // 186-215 text
				{Name: "Risikoinformation", Pos: 216, Len: 20},                                                          // 216-235 text
				{Name: "Neuanlage", Pos: 236, Len: 1, Table: "0500/1/37"},                                               // 236 text, values in table 0500/1/37
				{Name: "Ordnungsbegriff", Pos: 237, Len: 17},                                                            // 237-253 text
				{Name: "Leerstellen", Pos: 254, Len: 3, Filler: true},                                                   // 254-256 filler, blank
			},
		},
		// Record type 0500, part 2, version 1.5. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0500.htm
		{
			RecordType: "0500", Part: "2", PartPos: 256, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0500.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                              // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                              // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},           // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                        // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                         // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                      // 33-42 text
				{Name: "Schadenursache - alle Sparten", Pos: 43, Len: 4, Table: "anlage-132"}, // 43-46 text, values in table anlage-132
				{Name: "Internes Ordnungsmerkmal des VM", Pos: 47, Len: 50},                   // 47-96 text
				{Name: "Leerstellen", Pos: 97, Len: 159, Filler: true},                        // 97-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                        // 256 text
			},
		},
		// Record type 0500, part 1, version 1.4. Described in the releases 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0500.htm
		{
			RecordType: "0500", Part: "1", PartPos: 66, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0500.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                // 33-42 text
				{Name: "Schadennummer des VU", Pos: 43, Len: 20},                                                        // 43-62 text
				{Name: "lfd. Nummer des Bearbeitungsvorganges", Pos: 63, Len: 3, Kind: Numeric},                         // 63-65 number, no decimals
				{Name: "Satznummer", Pos: 66, Len: 1, Kind: Numeric},                                                    // 66 number, no decimals
				{Name: "Lieferart", Pos: 67, Len: 1, Table: "anlage-51"},                                                // 67 text, values in table anlage-51
				{Name: "Bearbeitungsdatum", Pos: 68, Len: 8, Kind: Date},                                                // 68-75 date DDMMYYYY, unknown parts as 00
				{Name: "Schadennummer des Vermittlers", Pos: 76, Len: 20},                                               // 76-95 text
				{Name: "A, F, B", Pos: 96, Len: 1, Table: "0500/1/14"},                                                  // 96 text, values in table 0500/1/14
				{Name: "Anteil in %", Pos: 97, Len: 5, Kind: Numeric, Decimals: 3},                                      // 97-101 number, 3 decimals
				{Name: "Schadendatum", Pos: 102, Len: 8, Kind: Date},                                                    // 102-109 date DDMMYYYY, unknown parts as 00
				{Name: "Schadenmeldedatum", Pos: 110, Len: 8, Kind: Date},                                               // 110-117 date DDMMYYYY, unknown parts as 00
				{Name: "Risiko-Beginn-Datum/Zeichnungsjahr", Pos: 118, Len: 8, Kind: Date},                              // 118-125 date DDMMYYYY, unknown parts as 00
				{Name: "Schadensparte", Pos: 126, Len: 3},                                                               // 126-128 text
				{Name: "Schadenursache", Pos: 129, Len: 3, Table: "anlage-58"},                                          // 129-131 text, values in table anlage-58
				{Name: "Regulierungsart", Pos: 132, Len: 1, Table: "0500/1/21"},                                         // 132 text, values in table 0500/1/21
				{Name: "Zahlungsempfänger", Pos: 133, Len: 2, Table: "0500/1/22"},                                       // 133-134 text, values in table 0500/1/22
				{Name: "Währungsschlüssel", Pos: 135, Len: 3, Table: "anlage-3"},                                        // 135-137 text, values in table anlage-3
				{Name: "Zahlungsart", Pos: 138, Len: 2, Table: "anlage-65"},                                             // 138-139 text, values in table anlage-65
				{Name: "Betrag in Währungseinheiten gemäß Zahlungsart", Pos: 140, Len: 13, Kind: Numeric, Decimals: 2},  // 140-152 number, 2 decimals
				{Name: "Vorzeichen", Pos: 153, Len: 1, Table: "0210.580/1/24"},                                          // 153 text, values in table 0210.580/1/24
				{Name: "Schadenbearbeitungskosten in Währungseinheiten", Pos: 154, Len: 13, Kind: Numeric, Decimals: 2}, // 154-166 number, 2 decimals
				{Name: "Vorzeichen", Pos: 167, Len: 1, Table: "0210.580/1/24"},                                          // 167 text, values in table 0210.580/1/24
				{Name: "Selbstbehalt", Pos: 168, Len: 1, Table: "0052/1/18"},                                            // 168 text, values in table 0052/1/18
				{Name: "Franchisebetrag in Währungseinheiten", Pos: 169, Len: 13, Kind: Numeric, Decimals: 2},           // 169-181 number, 2 decimals
				{Name: "Vorzeichen", Pos: 182, Len: 1, Table: "0210.580/1/24"},                                          // 182 text, values in table 0210.580/1/24
				{Name: "Teilungsabkommen", Pos: 183, Len: 1, Table: "0500/1/32"},                                        // 183 text, values in table 0500/1/32
				{Name: "Erledigter Schaden", Pos: 184, Len: 1, Table: "0500/1/33"},                                      // 184 text, values in table 0500/1/33
				{Name: "Sachverständiger", Pos: 185, Len: 1, Table: "0052/1/18"},                                        // 185 text, values in table 0052/1/18
				{Name: "Mehrzweckfeld", Pos: 186, Len: 30},                                                              // 186-215 text
				{Name: "Risikoinformation", Pos: 216, Len: 20},                                                          // 216-235 text
				{Name: "Neuanlage", Pos: 236, Len: 1, Table: "0500/1/37"},                                               // 236 text, values in table 0500/1/37
				{Name: "Ordnungsbegriff", Pos: 237, Len: 17},                                                            // 237-253 text
				{Name: "Leerstellen", Pos: 254, Len: 3, Filler: true},                                                   // 254-256 filler, blank
			},
		},
		// Record type 0500, part 2, version 1.4. Described in the releases 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0500.htm
		{
			RecordType: "0500", Part: "2", PartPos: 256, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0500.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                              // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                              // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},           // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                        // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                         // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                      // 33-42 text
				{Name: "Schadenursache - alle Sparten", Pos: 43, Len: 4, Table: "anlage-132"}, // 43-46 text, values in table anlage-132
				{Name: "Leerstellen", Pos: 47, Len: 209, Filler: true},                        // 47-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                        // 256 text
			},
		},
		// Record type 0500, part 1, version 1.1. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0500.htm
		{
			RecordType: "0500", Part: "1", PartPos: 66, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0500.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                // 33-42 text
				{Name: "Schadennummer des VU", Pos: 43, Len: 20},                                                        // 43-62 text
				{Name: "lfd. Nummer des Bearbeitungsvorganges", Pos: 63, Len: 3, Kind: Numeric},                         // 63-65 number, no decimals
				{Name: "Satznummer", Pos: 66, Len: 1, Kind: Numeric},                                                    // 66 number, no decimals
				{Name: "Lieferart", Pos: 67, Len: 1, Table: "anlage-51"},                                                // 67 text, values in table anlage-51
				{Name: "Bearbeitungsdatum", Pos: 68, Len: 8, Kind: Date},                                                // 68-75 date DDMMYYYY, unknown parts as 00
				{Name: "Schadennummer des Vermittlers", Pos: 76, Len: 20},                                               // 76-95 text
				{Name: "A, F, B", Pos: 96, Len: 1, Table: "0500/1/14"},                                                  // 96 text, values in table 0500/1/14
				{Name: "Anteil in %", Pos: 97, Len: 5, Kind: Numeric, Decimals: 3},                                      // 97-101 number, 3 decimals
				{Name: "Schadendatum", Pos: 102, Len: 8, Kind: Date},                                                    // 102-109 date DDMMYYYY, unknown parts as 00
				{Name: "Schadenmeldedatum", Pos: 110, Len: 8, Kind: Date},                                               // 110-117 date DDMMYYYY, unknown parts as 00
				{Name: "Risiko-Beginn-Datum/Zeichnungsjahr", Pos: 118, Len: 8, Kind: Date},                              // 118-125 date DDMMYYYY, unknown parts as 00
				{Name: "Schadensparte", Pos: 126, Len: 3},                                                               // 126-128 text
				{Name: "Schadenursache", Pos: 129, Len: 3},                                                              // 129-131 text
				{Name: "Regulierungsart", Pos: 132, Len: 1, Table: "0500/1/21"},                                         // 132 text, values in table 0500/1/21
				{Name: "Zahlungsempfänger", Pos: 133, Len: 2, Table: "0500/1/22"},                                       // 133-134 text, values in table 0500/1/22
				{Name: "Währungsschlüssel", Pos: 135, Len: 3, Table: "anlage-3"},                                        // 135-137 text, values in table anlage-3
				{Name: "Zahlungsart", Pos: 138, Len: 2, Table: "anlage-65"},                                             // 138-139 text, values in table anlage-65
				{Name: "Betrag in Währungseinheiten gemäß Zahlungsart", Pos: 140, Len: 13, Kind: Numeric, Decimals: 2},  // 140-152 number, 2 decimals
				{Name: "Vorzeichen", Pos: 153, Len: 1, Table: "0210.580/1/24"},                                          // 153 text, values in table 0210.580/1/24
				{Name: "Schadenbearbeitungskosten in Währungseinheiten", Pos: 154, Len: 13, Kind: Numeric, Decimals: 2}, // 154-166 number, 2 decimals
				{Name: "Vorzeichen", Pos: 167, Len: 1, Table: "0210.580/1/24"},                                          // 167 text, values in table 0210.580/1/24
				{Name: "Selbstbehalt", Pos: 168, Len: 1, Table: "0052/1/18"},                                            // 168 text, values in table 0052/1/18
				{Name: "Franchisebetrag in Währungseinheiten", Pos: 169, Len: 13, Kind: Numeric, Decimals: 2},           // 169-181 number, 2 decimals
				{Name: "Vorzeichen", Pos: 182, Len: 1, Table: "0210.580/1/24"},                                          // 182 text, values in table 0210.580/1/24
				{Name: "Teilungsabkommen", Pos: 183, Len: 1, Table: "0500/1/32"},                                        // 183 text, values in table 0500/1/32
				{Name: "Erledigter Schaden", Pos: 184, Len: 1, Table: "0500/1/33"},                                      // 184 text, values in table 0500/1/33
				{Name: "Sachverständiger", Pos: 185, Len: 1, Table: "0052/1/18"},                                        // 185 text, values in table 0052/1/18
				{Name: "Mehrzweckfeld", Pos: 186, Len: 30},                                                              // 186-215 text
				{Name: "Risikoinformation", Pos: 216, Len: 20},                                                          // 216-235 text
				{Name: "Neuanlage", Pos: 236, Len: 1, Table: "0500/1/37"},                                               // 236 text, values in table 0500/1/37
				{Name: "Ordnungsbegriff", Pos: 237, Len: 17},                                                            // 237-253 text
				{Name: "Leerstellen", Pos: 254, Len: 3, Filler: true},                                                   // 254-256 filler, blank
			},
		},
	}
}

// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_010_a returns the layouts of 0220_010_a (a record type, with its line of business if the record type did not fit one file).
func layouts0220_010_a() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.0.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.0.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"0"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 0 of this field (subtype 0 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                      // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                      // 61 text
				{Name: "Name der VP", Pos: 62, Len: 30},                                                   // 62-91 text
				{Name: "Vorname der VP", Pos: 92, Len: 30},                                                // 92-121 text
				{Name: "Geburtsdatum der VP", Pos: 122, Len: 8, Kind: Date},                               // 122-129 date DDMMYYYY, unknown parts as 00
				{Name: "Geschlecht der VP", Pos: 130, Len: 1, Table: "0100/1/25"},                         // 130 text, values in table 0100/1/25
				{Name: "Berufsschlüssel", Pos: 131, Len: 3, Kind: Numeric},                                // 131-133 number, no decimals
				{Name: "Beruf - Text", Pos: 134, Len: 30},                                                 // 134-163 text
				{Name: "Anzahl der versicherten Personen", Pos: 164, Len: 1, Kind: Numeric},               // 164 number, no decimals
				{Name: "Geburtsdatum der 2. VP", Pos: 165, Len: 8, Kind: Date},                            // 165-172 date DDMMYYYY, unknown parts as 00
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 173, Len: 17},                      // 173-189 text
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 190, Len: 17},                       // 190-206 text
				{Name: "Diensteintritt", Pos: 207, Len: 8, Kind: Date},                                    // 207-214 date DDMMYYYY, unknown parts as 00
				{Name: "Mitarbeiter-Status", Pos: 215, Len: 2, Kind: Numeric, Table: "anlage-79"},         // 215-216 number, no decimals, values in table anlage-79
				{Name: "Status seit", Pos: 217, Len: 8, Kind: Date},                                       // 217-224 date DDMMYYYY, unknown parts as 00
				{Name: "Sozialversicherung Nummer", Pos: 225, Len: 12},                                    // 225-236 text
				{Name: "Staatsangehörigkeit", Pos: 237, Len: 3, Table: "anlage-63"},                       // 237-239 text, values in table anlage-63
				{Name: "Unverfallbarkeit", Pos: 240, Len: 1, Table: "0052/1/18"},                          // 240 text, values in table 0052/1/18
				{Name: "Datum Unverfallbarkeit", Pos: 241, Len: 8, Kind: Date},                            // 241-248 date DDMMYYYY, unknown parts as 00
				{Name: "Art des Berufsschlüsselverzeichnisses", Pos: 249, Len: 1, Table: "0210.020/1/30"}, // 249 text, values in table 0210.020/1/30
				{Name: "Leerstellen", Pos: 250, Len: 6, Filler: true},                                     // 250-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                    // 256 text
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.13.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.13.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                          // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                          // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                                 // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                                 // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                               // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                    // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                             // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},                               // 90-101 number, 2 decimals
				{Name: "Erlebensfall VS in Währungseinheiten zum Ablauf", Pos: 102, Len: 9, Kind: Numeric},    // 102-110 number, no decimals
				{Name: "Todesfall VS in Währungseinheiten zum Ablauf", Pos: 111, Len: 9, Kind: Numeric},       // 111-119 number, no decimals
				{Name: "fallende VS", Pos: 120, Len: 1, Table: "0052/1/18"},                                   // 120 text, values in table 0052/1/18
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 121, Len: 12, Kind: Numeric, Decimals: 2},    // 121-132 number, 2 decimals
				{Name: "Erlebensfall VS II in Währungseinheiten zum Ablauf", Pos: 133, Len: 9, Kind: Numeric}, // 133-141 number, no decimals
				{Name: "Tarifbezeichnung", Pos: 142, Len: 20},                                                 // 142-161 text
				{Name: "Status", Pos: 162, Len: 1, Table: "anlage-24"},                                        // 162 text, values in table anlage-24
				{Name: "Beitragsfreie Erlebensfall VS in Währungseinheiten", Pos: 163, Len: 9, Kind: Numeric}, // 163-171 number, no decimals
				{Name: "Beitragsfreie Todesfall VS in Währungseinheiten", Pos: 172, Len: 9, Kind: Numeric},    // 172-180 number, no decimals
				{Name: "Laufzeitverkürzung", Pos: 181, Len: 1, Table: "0052/1/18"},                            // 181 text, values in table 0052/1/18
				{Name: "Gewinnverwendungsart", Pos: 182, Len: 1, Table: "anlage-71"},                          // 182 text, values in table anlage-71
				{Name: "Überschuss gültig ab", Pos: 183, Len: 8, Kind: Date},                                  // 183-190 date DDMMYYYY, unknown parts as 00
				{Name: "Risikoeinschränkung", Pos: 191, Len: 1, Table: "0052/1/18"},                           // 191 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 192, Len: 1, Table: "0052/1/18"},                               // 192 text, values in table 0052/1/18
				{Name: "Dynamik %-Satz", Pos: 193, Len: 5, Kind: Numeric, Decimals: 2},                        // 193-197 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 198, Len: 1, Table: "0210.684/1/14"},                    // 198 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 199, Len: 1, Table: "anlage-72"},                          // 199 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 200, Len: 8, Kind: Date},                                           // 200-207 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 208, Len: 8, Kind: Date},                   // 208-215 date DDMMYYYY, unknown parts as 00
				{Name: "Endalter", Pos: 216, Len: 3, Kind: Numeric},                                           // 216-218 number, no decimals
				{Name: "Eintrittsalter", Pos: 219, Len: 2, Kind: Numeric},                                     // 219-220 number, no decimals
				{Name: "Vertrag mit Zuwachsgarantie", Pos: 221, Len: 1, Table: "0052/1/18"},                   // 221 text, values in table 0052/1/18
				{Name: "Rückkaufswert in Währungseinheiten", Pos: 222, Len: 9, Kind: Numeric},                 // 222-230 number, no decimals
				{Name: "Rückkaufswert gültig am", Pos: 231, Len: 6, Kind: Numeric},                            // 231-236 number, no decimals
				// Supplement S8 at position 237 (release 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Guthaben Divid. Ansammlungen in Währungseinheiten", Pos: 237, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 237-245 number, decimal places not stated
				{Name: "Umtauschrecht", Pos: 246, Len: 1, Table: "0052/1/18"},                                                        // 246 text, values in table 0052/1/18
				{Name: "Sparvorgang", Pos: 247, Len: 1, Table: "0220.010.13/1/43"},                                                   // 247 text, values in table 0220.010.13/1/43
				{Name: "gestundet / ausgesetzt bis", Pos: 248, Len: 8, Kind: Date},                                                   // 248-255 date DDMMYYYY, unknown parts as 00
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                                // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.13.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.13.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Abweichende Vertragslaufzeit", Pos: 62, Len: 3, Kind: Numeric},                                   // 62-64 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 65, Len: 8, Kind: Date},                                               // 65-72 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 73, Len: 12, Kind: Numeric, Decimals: 2},              // 73-84 number, 2 decimals
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 85, Len: 30},                                             // 85-114 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 115, Len: 8, Kind: Date},                                 // 115-122 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag in Währungseinheiten", Pos: 123, Len: 12, Kind: Numeric, Decimals: 2},        // 123-134 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 135, Len: 30},                                                           // 135-164 text
				{Name: "Dynamikbeginn", Pos: 165, Len: 8, Kind: Date},                                                    // 165-172 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 173, Len: 3, Kind: Numeric},                                  // 173-175 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag", Pos: 176, Len: 9, Kind: Numeric},                              // 176-184 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 185, Len: 5, Kind: Numeric, Decimals: 2},                    // 185-189 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 190, Len: 5, Kind: Numeric, Decimals: 2}, // 190-194 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 195, Len: 5, Kind: Numeric, Decimals: 2}, // 195-199 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 200, Len: 1, Kind: Numeric},                       // 200 number, no decimals
				{Name: "Leistung bei schwerer Erkrankung", Pos: 201, Len: 1, Table: "0052/1/18"},                         // 201 text, values in table 0052/1/18
				{Name: "Versicherte Erkrankungen", Pos: 202, Len: 30, Table: "0220.010.13/2/26"},                         // 202-231 text, values in table 0220.010.13/2/26
				{Name: "Leistungsbeginn ab", Pos: 232, Len: 4},                                                           // 232-235 text
				{Name: "Beginn Abrufphase", Pos: 236, Len: 8, Kind: Date},                                                // 236-243 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 244, Len: 12, Filler: true},                                                   // 244-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                   // 256 text
			},
		},
		// Record type 0220, part 3, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.13.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "3", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.13.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                 // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1}, // 61 text
				{Name: "Erlebensfall VS in Währungseinheiten zum Beginn der Abrufphase", Pos: 62, Len: 14, Kind: Numeric, Decimals: 2},    // 62-75 number, 2 decimals
				{Name: "Todesfall VS in Währungseinheiten zum Beginn der Abrufphase", Pos: 76, Len: 14, Kind: Numeric, Decimals: 2},       // 76-89 number, 2 decimals
				{Name: "Erlebensfall VS II in Währungseinheiten zum Beginn der Abrufphase", Pos: 90, Len: 14, Kind: Numeric, Decimals: 2}, // 90-103 number, 2 decimals
				{Name: "Rückkaufswert inklusive Bewertungsreserven", Pos: 104, Len: 1, Table: "0052/1/18"},                                // 104 text, values in table 0052/1/18
				// Supplement S8 at position 105 (release 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Anteil an den Bewertungsreserven", Pos: 105, Len: 14, Kind: Numeric, DecimalsUnstated: true}, // 105-118 number, decimal places not stated
				{Name: "Leerstellen", Pos: 119, Len: 137, Filler: true},                                              // 119-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.13.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.13.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                         // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                           // 62-63 text
				{Name: "Bezugsberechtigt im Erlebensfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Erlebensfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Erlebensfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Erlebensfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Bezugsberechtigt im Todesfall", Pos: 101, Len: 1, Table: "0220.010.13/6/16"},         // 101 text, values in table 0220.010.13/6/16
				{Name: "Sonstiger Bezugsberechtigter im Todesfall", Pos: 102, Len: 30},                       // 102-131 text
				{Name: "Bezugsrechtanteil im Todesfall", Pos: 132, Len: 5, Kind: Numeric, Decimals: 2},       // 132-136 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Todesfall", Pos: 137, Len: 1, Table: "0052/1/18"},    // 137 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 138, Len: 118, Filler: true},                                      // 138-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                        // 256 number, no decimals
			},
		},
		// Record type 0220, part 7, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.13.7.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "7", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.13.7.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                    // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                    // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                      // 62-63 text
				{Name: "Nächste Auszahlungssumme in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric}, // 64-72 number, no decimals
				{Name: "Nächster Auszahlungstermin", Pos: 73, Len: 8, Kind: Date},                       // 73-80 date DDMMYYYY, unknown parts as 00
				{Name: "Auszahlungsweise", Pos: 81, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},   // 81-83 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Anzahl der Auszahlungen", Pos: 84, Len: 2, Kind: Numeric},                       // 84-85 number, no decimals
				{Name: "Leerstellen", Pos: 86, Len: 170, Filler: true},                                  // 86-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                   // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.13.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.13.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                       // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                       // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                         // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric},                    // 64-72 number, no decimals
				{Name: "Änderung der Todesfallleistung", Pos: 73, Len: 1, Table: "0220.010.13/8/13"},                       // 73 text, values in table 0220.010.13/8/13
				{Name: "Abstand der Todesfalländerungstermine", Pos: 74, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"}, // 74-76 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Todesfalländerungs-Prozentsatz", Pos: 77, Len: 5, Kind: Numeric, Decimals: 2},                      // 77-81 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 82, Len: 9, Kind: Numeric},            // 82-90 number, no decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 91, Len: 9, Kind: Numeric},                        // 91-99 number, no decimals
				{Name: "Beginndatum der nächsten Todesfall VS", Pos: 100, Len: 8, Kind: Date},                              // 100-107 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 108 (release 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Anfängliche Erlebensfall VS in Währungseinheiten", Pos: 108, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 108-116 number, decimal places not stated
				{Name: "Änderung der Erlebensfall VS", Pos: 117, Len: 1, Table: "0220.010.13/8/20"},                                 // 117 text, values in table 0220.010.13/8/20
				{Name: "Abstand der Erlebensfall VS-änderungstermine", Pos: 118, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},  // 118-120 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Erlebensfall VS-Änderungs-Prozentsatz", Pos: 121, Len: 5, Kind: Numeric, Decimals: 2},                       // 121-125 number, 2 decimals
				// Supplement S8 at position 126 (release 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Absolute Erlebensfall VS- in Währungseinheiten", Pos: 126, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 126-134 number, decimal places not stated
				// Supplement S8 at position 135 (release 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Nächste Erlebensfall VS in Währungseinheiten", Pos: 135, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 135-143 number, decimal places not stated
				{Name: "Beginndatum der nächsten Erlebensfall VS", Pos: 144, Len: 8, Kind: Date},                                // 144-151 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 152, Len: 104, Filler: true},                                                         // 152-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                           // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.13.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.13.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ursprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.2.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.2.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                                                      // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                                                      // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                                                                             // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                                                                             // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                                                                           // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                                                                // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                                                                         // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},                                                                           // 90-101 number, 2 decimals
				{Name: "Tarifbezeichnung", Pos: 102, Len: 20},                                                                                             // 102-121 text
				{Name: "Status", Pos: 122, Len: 1, Table: "anlage-24"},                                                                                    // 122 text, values in table anlage-24
				{Name: "Gewinnverwendungsart", Pos: 123, Len: 1, Table: "anlage-71"},                                                                      // 123 text, values in table anlage-71
				{Name: "Überschuss gültig ab", Pos: 124, Len: 8, Kind: Date},                                                                              // 124-131 date DDMMYYYY, unknown parts as 00
				{Name: "Risikoeinschränkung", Pos: 132, Len: 1, Table: "0052/1/18"},                                                                       // 132 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 133, Len: 1, Table: "0052/1/18"},                                                                           // 133 text, values in table 0052/1/18
				{Name: "Dynamik %-Satz", Pos: 134, Len: 5, Kind: Numeric, Decimals: 2},                                                                    // 134-138 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 139, Len: 1, Table: "0210.684/1/14"},                                                                // 139 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 140, Len: 1, Table: "anlage-72"},                                                                      // 140 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 141, Len: 8, Kind: Date},                                                                                       // 141-148 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 149, Len: 8, Kind: Date},                                                               // 149-156 date DDMMYYYY, unknown parts as 00
				{Name: "Rückkaufswert in Währungseinheiten", Pos: 157, Len: 9, Kind: Numeric},                                                             // 157-165 number, no decimals
				{Name: "Rückkaufswert gültig am", Pos: 166, Len: 6, Kind: Numeric},                                                                        // 166-171 number, no decimals
				{Name: "Guthaben Divid. Ansammlung in Währungseinheiten", Pos: 172, Len: 9, Kind: Numeric},                                                // 172-180 number, no decimals
				{Name: "Beginn der Rentenzahlung", Pos: 181, Len: 8, Kind: Date},                                                                          // 181-188 date DDMMYYYY, unknown parts as 00
				{Name: "Mindestlaufzeit", Pos: 189, Len: 2, Kind: Numeric},                                                                                // 189-190 number, no decimals
				{Name: "Rückgewähr bei Tod", Pos: 191, Len: 1, Table: "0052/1/18"},                                                                        // 191 text, values in table 0052/1/18
				{Name: "Jahresrente in Währungseinheiten", Pos: 192, Len: 12, Kind: Numeric, Decimals: 2},                                                 // 192-203 number, 2 decimals
				{Name: "Kapitalzahlungssumme in Währungseinheiten", Pos: 204, Len: 9, Kind: Numeric},                                                      // 204-212 number, no decimals
				{Name: "Witwen-/Witwerrente %", Pos: 213, Len: 5, Kind: Numeric, Decimals: 2},                                                             // 213-217 number, 2 decimals
				{Name: "technische Witwe/Witwer % (im Rahmen einer Gesellschafter/Gesschäftsführer-Vers.)", Pos: 218, Len: 5, Kind: Numeric, Decimals: 2}, // 218-222 number, 2 decimals
				{Name: "Waisenrente %", Pos: 223, Len: 5, Kind: Numeric, Decimals: 2},                                                                     // 223-227 number, 2 decimals
				{Name: "technische Waise % (im Rahmen einer Gesellschafter/Gesschäftsführer-Vers.)", Pos: 228, Len: 5, Kind: Numeric, Decimals: 2},        // 228-232 number, 2 decimals
				{Name: "Schlussalter des Waisen", Pos: 233, Len: 2, Kind: Numeric},                                                                        // 233-234 number, no decimals
				{Name: "Auslösung der Leistung", Pos: 235, Len: 1, Table: "0220.010.2/1/41"},                                                              // 235 text, values in table 0220.010.2/1/41
				{Name: "Zahlung der Witwen-/Witwerrente bis", Pos: 236, Len: 1, Table: "0220.010.2/1/42"},                                                 // 236 text, values in table 0220.010.2/1/42
				{Name: "Endalter", Pos: 237, Len: 3, Kind: Numeric},                                                                                       // 237-239 number, no decimals
				{Name: "Eintrittsalter", Pos: 240, Len: 2, Kind: Numeric},                                                                                 // 240-241 number, no decimals
				{Name: "Umtauschrecht", Pos: 242, Len: 1, Table: "0052/1/18"},                                                                             // 242 text, values in table 0052/1/18
				{Name: "Stundung", Pos: 243, Len: 1, Table: "0052/1/18"},                                                                                  // 243 text, values in table 0052/1/18
				{Name: "Beginn Abrufphase", Pos: 244, Len: 8, Kind: Date},                                                                                 // 244-251 date DDMMYYYY, unknown parts as 00
				// Supplement S9 at position 252 (release 2018): no value table: the page writes "Pflegegrad 1 =" and so on, with no key and no meaning behind the "=". Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Pflegegrad benötigt", Pos: 252, Len: 1, Table: "0220.010.2/1/48"}, // 252 text, values in table 0220.010.2/1/48
				{Name: "Leerstellen", Pos: 253, Len: 3, Filler: true},                     // 253-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                     // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.2.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.2.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Abweichende Vertragslaufzeit", Pos: 62, Len: 3, Kind: Numeric},                                   // 62-64 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 65, Len: 8, Kind: Date},                                               // 65-72 date DDMMYYYY, unknown parts as 00
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 73, Len: 12, Kind: Numeric, Decimals: 2},                // 73-84 number, 2 decimals
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 85, Len: 12, Kind: Numeric, Decimals: 2},              // 85-96 number, 2 decimals
				{Name: "Rentenzahlweise", Pos: 97, Len: 1, Table: "anlage-14"},                                           // 97 text, values in table anlage-14
				{Name: "Beitragsrückgewähr", Pos: 98, Len: 1, Table: "0220.010.2/2/16"},                                  // 98 text, values in table 0220.010.2/2/16
				{Name: "Mitzuversichernde Person", Pos: 99, Len: 30},                                                     // 99-128 text
				{Name: "Geburtsdatum der mitzuversichernden Person", Pos: 129, Len: 8, Kind: Date},                       // 129-136 date DDMMYYYY, unknown parts as 00
				{Name: "Geschlecht der mitzuversichernden Person", Pos: 137, Len: 1, Table: "0100/1/25"},                 // 137 text, values in table 0100/1/25
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 138, Len: 30},                                            // 138-167 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 168, Len: 8, Kind: Date},                                 // 168-175 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag in Währungseinheiten", Pos: 176, Len: 12, Kind: Numeric, Decimals: 2},        // 176-187 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 188, Len: 30},                                                           // 188-217 text
				{Name: "Dynamikbeginn", Pos: 218, Len: 8, Kind: Date},                                                    // 218-225 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 226, Len: 3, Kind: Numeric},                                  // 226-228 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 229, Len: 9, Kind: Numeric},         // 229-237 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 238, Len: 5, Kind: Numeric, Decimals: 2},                    // 238-242 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 243, Len: 5, Kind: Numeric, Decimals: 2}, // 243-247 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 248, Len: 5, Kind: Numeric, Decimals: 2}, // 248-252 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 253, Len: 1, Kind: Numeric},                       // 253 number, no decimals
				{Name: "Leerstellen", Pos: 254, Len: 2, Filler: true},                                                    // 254-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                    // 256 number, no decimals
			},
		},
		// Record type 0220, part 3, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.2.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "3", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.2.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                                         // 61 text
				{Name: "Leistung bei schwerer Erkrankung", Pos: 62, Len: 1, Table: "0052/1/18"},                                              // 62 text, values in table 0052/1/18
				{Name: "Versicherte Erkrankungen", Pos: 63, Len: 30, Table: "0220.010.13/2/26"},                                              // 63-92 text, values in table 0220.010.13/2/26
				{Name: "Leistungsbeginn ab", Pos: 93, Len: 4},                                                                                // 93-96 text
				{Name: "Jahresrente in Währungseinheiten zum Beginn der Abrufphase", Pos: 97, Len: 14, Kind: Numeric, Decimals: 2},           // 97-110 number, 2 decimals
				{Name: "Kapitalzahlungssumme in Währungseinheiten zum Beginn der Abrufphase", Pos: 111, Len: 14, Kind: Numeric, Decimals: 2}, // 111-124 number, 2 decimals
				{Name: "Teilkapitalisierung", Pos: 125, Len: 1, Table: "0052/1/18"},                                                          // 125 text, values in table 0052/1/18
				{Name: "Todesfallleistung in Währungseinheiten", Pos: 126, Len: 14, Kind: Numeric, Decimals: 2},                              // 126-139 number, 2 decimals
				{Name: "Eingerechnete Zulage", Pos: 140, Len: 14, Kind: Numeric, Decimals: 2},                                                // 140-153 number, 2 decimals
				{Name: "Einrechnungsjahr", Pos: 154, Len: 4, Kind: Numeric},                                                                  // 154-157 number, no decimals
				// Supplement S8 at position 158 (release 2018, 2023): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Jahresrente inkl. Gewinnbeteiligung in WE", Pos: 158, Len: 14, Kind: Numeric, Decimals: 2}, // 158-171 number, 2 decimals
				// Supplement S8 at position 172 (release 2018, 2023): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Kapitalzahlungssumme inkl. Gewinnbeteiligung in WE", Pos: 172, Len: 14, Kind: Numeric, Decimals: 2}, // 172-185 number, 2 decimals
				{Name: "Termin der Berechnung", Pos: 186, Len: 6, Kind: Numeric},                                            // 186-191 number, no decimals
				// Supplement S8 at position 192 (release 2018, 2023): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Altersvorsorgevermögen", Pos: 192, Len: 14, Kind: Numeric, Decimals: 2},            // 192-205 number, 2 decimals
				{Name: "Dauerzulagenantrag", Pos: 206, Len: 1, Table: "0052/1/18"},                         // 206 text, values in table 0052/1/18
				{Name: "Anzahl der Kinder", Pos: 207, Len: 2, Kind: Numeric},                               // 207-208 number, no decimals
				{Name: "Rückkaufswert inklusive Bewertungsreserven", Pos: 209, Len: 1, Table: "0052/1/18"}, // 209 text, values in table 0052/1/18
				// Supplement S8 at position 210 (release 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Anteil an den Bewertungsreserven", Pos: 210, Len: 14, Kind: Numeric, DecimalsUnstated: true}, // 210-223 number, decimal places not stated
				{Name: "Leerstellen", Pos: 224, Len: 32, Filler: true},                                               // 224-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.2.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.2.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                         // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                           // 62-63 text
				{Name: "Bezugsberechtigt im Erlebensfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Erlebensfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Erlebensfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Erlebensfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Bezugsberechtigt im Todesfall", Pos: 101, Len: 1, Table: "0220.010.13/6/16"},         // 101 text, values in table 0220.010.13/6/16
				{Name: "Sonstiger Bezugsberechtigter im Todesfall", Pos: 102, Len: 30},                       // 102-131 text
				{Name: "Bezugsrechtanteil im Todesfall", Pos: 132, Len: 5, Kind: Numeric, Decimals: 2},       // 132-136 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Todesfall", Pos: 137, Len: 1, Table: "0052/1/18"},    // 137 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 138, Len: 118, Filler: true},                                      // 138-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                        // 256 number, no decimals
			},
		},
		// Record type 0220, part 7, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.2.7.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "7", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.2.7.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                    // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                    // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                      // 62-63 text
				{Name: "Nächste Auszahlungssumme in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric}, // 64-72 number, no decimals
				{Name: "Nächster Auszahlungstermin", Pos: 73, Len: 8, Kind: Date},                       // 73-80 date DDMMYYYY, unknown parts as 00
				{Name: "Auszahlungsweise", Pos: 81, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},   // 81-83 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Anzahl der Auszahlungen", Pos: 84, Len: 2, Kind: Numeric},                       // 84-85 number, no decimals
				{Name: "Leerstellen", Pos: 86, Len: 170, Filler: true},                                  // 86-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                   // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.2.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.2.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                              // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                              // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                                // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric},                           // 64-72 number, no decimals
				{Name: "Änderung der Todesfallleistung", Pos: 73, Len: 1, Table: "0220.010.13/8/13"},                              // 73 text, values in table 0220.010.13/8/13
				{Name: "Abstand der Todesfalländerungstermine", Pos: 74, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},        // 74-76 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Todesfalländerungs-Prozentsatz", Pos: 77, Len: 5, Kind: Numeric, Decimals: 2},                             // 77-81 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 82, Len: 9, Kind: Numeric},                   // 82-90 number, no decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 91, Len: 9, Kind: Numeric},                               // 91-99 number, no decimals
				{Name: "Beginndatum der nächsten Todesfall VS", Pos: 100, Len: 8, Kind: Date},                                     // 100-107 date DDMMYYYY, unknown parts as 00
				{Name: "Anfängliche Jahresrente in Währungseinheiten", Pos: 108, Len: 12, Kind: Numeric, Decimals: 2},             // 108-119 number, 2 decimals
				{Name: "Änderung der Jahresrente", Pos: 120, Len: 1, Table: "0220.010.2/8/20"},                                    // 120 text, values in table 0220.010.2/8/20
				{Name: "Abstand der Jahresrentenänderungstermine", Pos: 121, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},    // 121-123 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Jahresrentenänderungs-Prozentsatz", Pos: 124, Len: 5, Kind: Numeric, Decimals: 2},                         // 124-128 number, 2 decimals
				{Name: "Absolute Jahresrentenänderungssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Nächste Jahresrente in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2},                 // 141-152 number, 2 decimals
				{Name: "Beginndatum der nächsten Jahresrente", Pos: 153, Len: 8, Kind: Date},                                      // 153-160 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 161, Len: 95, Filler: true},                                                            // 161-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                             // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.2.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.2.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ursprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.48.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.48.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"4", "8"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 4, 8 of this field (subtype 48 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                            // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                            // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                                                   // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                                                   // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                                                 // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                                      // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                                               // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag BU in Währungseinheiten", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},                         // 90-101 number, 2 decimals
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 102, Len: 12, Kind: Numeric, Decimals: 2},                      // 102-113 number, 2 decimals
				{Name: "Status", Pos: 114, Len: 1, Table: "anlage-24"},                                                          // 114 text, values in table anlage-24
				{Name: "Gewinnverwendungsart", Pos: 115, Len: 1, Table: "anlage-71"},                                            // 115 text, values in table anlage-71
				{Name: "Risikoeinschränkung", Pos: 116, Len: 1, Table: "0052/1/18"},                                             // 116 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 117, Len: 1, Table: "0220.010.48/1/21"},                                          // 117 text, values in table 0220.010.48/1/21
				{Name: "Dynamik %-Satz", Pos: 118, Len: 5, Kind: Numeric, Decimals: 2},                                          // 118-122 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 123, Len: 1, Table: "0210.684/1/14"},                                      // 123 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 124, Len: 1, Table: "anlage-72"},                                            // 124 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 125, Len: 8, Kind: Date},                                                             // 125-132 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 133, Len: 8, Kind: Date},                                     // 133-140 date DDMMYYYY, unknown parts as 00
				{Name: "Jahresrente in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2},                       // 141-152 number, 2 decimals
				{Name: "Endalter", Pos: 153, Len: 3, Kind: Numeric},                                                             // 153-155 number, no decimals
				{Name: "Eintrittsalter", Pos: 156, Len: 2, Kind: Numeric},                                                       // 156-157 number, no decimals
				{Name: "Einschluss %-Satz", Pos: 158, Len: 5, Kind: Numeric, Decimals: 2},                                       // 158-162 number, 2 decimals
				{Name: "Zwang zur BUZ", Pos: 163, Len: 1, Table: "0052/1/18"},                                                   // 163 text, values in table 0052/1/18
				{Name: "Leistungsdauer", Pos: 164, Len: 4, Kind: Numeric},                                                       // 164-167 number, no decimals
				{Name: "Verwendungsart", Pos: 168, Len: 1, Table: "0220.010.48/1/33"},                                           // 168 text, values in table 0220.010.48/1/33
				{Name: "Rente incl. Überschussbeteiligung in Währungseinheiten", Pos: 169, Len: 12, Kind: Numeric, Decimals: 2}, // 169-180 number, 2 decimals
				{Name: "Leistung von", Pos: 181, Len: 8, Kind: Date},                                                            // 181-188 date DDMMYYYY, unknown parts as 00
				{Name: "Leistung bis", Pos: 189, Len: 8, Kind: Date},                                                            // 189-196 date DDMMYYYY, unknown parts as 00
				{Name: "Prozent-Satz", Pos: 197, Len: 5, Kind: Numeric, Decimals: 2},                                            // 197-201 number, 2 decimals
				{Name: "Abweichende Vertragslaufzeit", Pos: 202, Len: 3, Kind: Numeric},                                         // 202-204 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 205, Len: 8, Kind: Date},                                                     // 205-212 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 213, Len: 12, Kind: Numeric, Decimals: 2},                    // 213-224 number, 2 decimals
				{Name: "Karenzzeit", Pos: 225, Len: 2, Kind: Numeric},                                                           // 225-226 number, no decimals
				{Name: "Abweichende Leistungsdauer", Pos: 227, Len: 2, Kind: Numeric},                                           // 227-228 number, no decimals
				// Supplement S8 at position 229 (release 2018, 2023): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Garantierter Steigerungssatz bei BU", Pos: 229, Len: 5, Kind: Numeric, Decimals: 2}, // 229-233 number, 2 decimals
				// Supplement S8 at position 234 (release 2018, 2023): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Steigerungssatz für BU-Rente", Pos: 234, Len: 5, Kind: Numeric, Decimals: 2},             // 234-238 number, 2 decimals
				{Name: "Risikozuschlag in %", Pos: 239, Len: 5, Kind: Numeric, Decimals: 2},                      // 239-243 number, 2 decimals
				{Name: "Beitragsfreie Dynamik im BU-Fall (Leistungsfall)", Pos: 244, Len: 1, Table: "0052/1/18"}, // 244 text, values in table 0052/1/18
				// Supplement S9 at position 245 (release 2018): no value table: the page writes "Pflegegrad 1 =" and so on, with no key and no meaning behind the "=". Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Pflegegrad benötigt", Pos: 245, Len: 1, Table: "0220.010.2/1/48"}, // 245 text, values in table 0220.010.2/1/48
				{Name: "Leerstellen", Pos: 246, Len: 10, Filler: true},                    // 246-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                     // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.48.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.48.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"4", "8"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 4, 8 of this field (subtype 48 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Tarifbezeichnung", Pos: 62, Len: 30},                                                             // 62-91 text
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 92, Len: 30},                                             // 92-121 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 122, Len: 8, Kind: Date},                                 // 122-129 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag", Pos: 130, Len: 12, Kind: Numeric, Decimals: 2},                             // 130-141 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 142, Len: 30},                                                           // 142-171 text
				{Name: "Dynamikbeginn", Pos: 172, Len: 8, Kind: Date},                                                    // 172-179 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 180, Len: 3, Kind: Numeric},                                  // 180-182 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 183, Len: 9, Kind: Numeric},         // 183-191 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 192, Len: 5, Kind: Numeric, Decimals: 2},                    // 192-196 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 197, Len: 5, Kind: Numeric, Decimals: 2}, // 197-201 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 202, Len: 5, Kind: Numeric, Decimals: 2}, // 202-206 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 207, Len: 1, Kind: Numeric},                       // 207 number, no decimals
				{Name: "Leerstellen", Pos: 208, Len: 48, Filler: true},                                                   // 208-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                    // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.48.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.48.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"4", "8"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 4, 8 of this field (subtype 48 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                          // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                          // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                            // 62-63 text
				{Name: "Bezugsberechtigt im Leistungsfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Leistungsfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Leistungsfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Leistungsfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 101, Len: 155, Filler: true},                                       // 101-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                         // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.48.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.48.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"4", "8"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 4, 8 of this field (subtype 48 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Anfängliche Jahresrente in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},             // 64-75 number, 2 decimals
				{Name: "Änderung der Jahresrente", Pos: 76, Len: 1, Table: "0220.010.2/8/20"},                                    // 76 text, values in table 0220.010.2/8/20
				{Name: "Abstand der Jahresrentenänderungstermine", Pos: 77, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},    // 77-79 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Jahresrentenänderungs-Prozentsatz", Pos: 80, Len: 5, Kind: Numeric, Decimals: 2},                         // 80-84 number, 2 decimals
				{Name: "Absolute Jahresrentenänderungssumme in Währungseinheiten", Pos: 85, Len: 12, Kind: Numeric, Decimals: 2}, // 85-96 number, 2 decimals
				{Name: "Nächste Jahresrente in Währungseinheiten", Pos: 97, Len: 12, Kind: Numeric, Decimals: 2},                 // 97-108 number, 2 decimals
				{Name: "Beginndatum der nächsten Jahresrente", Pos: 109, Len: 8, Kind: Date},                                     // 109-116 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 117, Len: 139, Filler: true},                                                          // 117-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.48.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.48.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"4", "8"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 4, 8 of this field (subtype 48 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ursprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.5.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.5.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                           // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                           // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                                                  // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                                                  // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                                                // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                                     // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                                              // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},                                                // 90-101 number, 2 decimals
				{Name: "Versicherungssumme in Währungseinheiten", Pos: 102, Len: 9, Kind: Numeric},                             // 102-110 number, no decimals
				{Name: "fallende Summe", Pos: 111, Len: 1, Table: "0220.010.5/1/18"},                                           // 111 text, values in table 0220.010.5/1/18
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 112, Len: 12, Kind: Numeric, Decimals: 2},                     // 112-123 number, 2 decimals
				{Name: "Status", Pos: 124, Len: 1, Table: "anlage-24"},                                                         // 124 text, values in table anlage-24
				{Name: "Gewinnverwendungsart", Pos: 125, Len: 1, Table: "anlage-71"},                                           // 125 text, values in table anlage-71
				{Name: "Risikoeinschränkung", Pos: 126, Len: 1, Table: "0052/1/18"},                                            // 126 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 127, Len: 1, Table: "0052/1/18"},                                                // 127 text, values in table 0052/1/18
				{Name: "Dynamik %-Satz", Pos: 128, Len: 5, Kind: Numeric, Decimals: 2},                                         // 128-132 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 133, Len: 1, Table: "0210.684/1/14"},                                     // 133 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 134, Len: 1, Table: "anlage-72"},                                           // 134 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 135, Len: 8, Kind: Date},                                                            // 135-142 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 143, Len: 8, Kind: Date},                                    // 143-150 date DDMMYYYY, unknown parts as 00
				{Name: "Jahresrente in Währungseinheiten", Pos: 151, Len: 12, Kind: Numeric, Decimals: 2},                      // 151-162 number, 2 decimals
				{Name: "Endalter", Pos: 163, Len: 3, Kind: Numeric},                                                            // 163-165 number, no decimals
				{Name: "Eintrittsalter", Pos: 166, Len: 2, Kind: Numeric},                                                      // 166-167 number, no decimals
				{Name: "Rente incl. Überschussanrechnung in Währungseinheiten", Pos: 168, Len: 12, Kind: Numeric, Decimals: 2}, // 168-179 number, 2 decimals
				{Name: "Umtauschrecht", Pos: 180, Len: 1, Table: "0052/1/18"},                                                  // 180 text, values in table 0052/1/18
				{Name: "Abweichende Vertragslaufzeit", Pos: 181, Len: 3, Kind: Numeric},                                        // 181-183 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 184, Len: 8, Kind: Date},                                                    // 184-191 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 192, Len: 12, Kind: Numeric, Decimals: 2},                   // 192-203 number, 2 decimals
				{Name: "Leerstellen", Pos: 204, Len: 52, Filler: true},                                                         // 204-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                          // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.5.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.5.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Tarifbezeichnung", Pos: 62, Len: 30},                                                             // 62-91 text
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 92, Len: 30},                                             // 92-121 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 122, Len: 8, Kind: Date},                                 // 122-129 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag", Pos: 130, Len: 12, Kind: Numeric, Decimals: 2},                             // 130-141 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 142, Len: 30},                                                           // 142-171 text
				{Name: "Dynamikbeginn", Pos: 172, Len: 8, Kind: Date},                                                    // 172-179 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 180, Len: 3, Kind: Numeric},                                  // 180-182 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 183, Len: 9, Kind: Numeric},         // 183-191 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 192, Len: 5, Kind: Numeric, Decimals: 2},                    // 192-196 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 197, Len: 5, Kind: Numeric, Decimals: 2}, // 197-201 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 202, Len: 5, Kind: Numeric, Decimals: 2}, // 202-206 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 207, Len: 1, Kind: Numeric},                       // 207 number, no decimals
				{Name: "Leerstellen", Pos: 208, Len: 48, Filler: true},                                                   // 208-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                    // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.5.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.5.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                      // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                      // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                        // 62-63 text
				{Name: "Bezugsberechtigt im Todesfall", Pos: 64, Len: 1, Table: "0220.010.13/6/16"},       // 64 text, values in table 0220.010.13/6/16
				{Name: "Sonstiger Bezugsberechtigter im Todesfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Todesfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Todesfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 101, Len: 155, Filler: true},                                   // 101-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                     // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.5.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.5.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                       // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                       // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                         // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric},                    // 64-72 number, no decimals
				{Name: "Änderung der Todesfallleistung", Pos: 73, Len: 1, Table: "0220.010.13/8/13"},                       // 73 text, values in table 0220.010.13/8/13
				{Name: "Abstand der Todesfalländerungstermine", Pos: 74, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"}, // 74-76 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Todesfalländerungs-Prozentsatz", Pos: 77, Len: 5, Kind: Numeric, Decimals: 2},                      // 77-81 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 82, Len: 9, Kind: Numeric},            // 82-90 number, no decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 91, Len: 9, Kind: Numeric},                        // 91-99 number, no decimals
				{Name: "Beginndatum der nächsten Todesfall VS", Pos: 100, Len: 8, Kind: Date},                              // 100-107 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 108, Len: 148, Filler: true},                                                    // 108-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                      // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.5.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.5.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ursprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.6.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.6.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                       // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                       // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                              // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                              // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                            // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                 // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                          // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag Promille", Pos: 90, Len: 6, Kind: Numeric, Decimals: 2},                    // 90-95 number, 2 decimals
				{Name: "Unfallsumme in Währungseinheiten", Pos: 96, Len: 9, Kind: Numeric},                 // 96-104 number, no decimals
				{Name: "Status", Pos: 105, Len: 1, Table: "anlage-24"},                                     // 105 text, values in table anlage-24
				{Name: "Dynamik %-Satz", Pos: 106, Len: 5, Kind: Numeric, Decimals: 2},                     // 106-110 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 111, Len: 1, Table: "0210.684/1/14"},                 // 111 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 112, Len: 1, Table: "anlage-72"},                       // 112 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 113, Len: 8, Kind: Date},                                        // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 121, Len: 8, Kind: Date},                // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Endalter", Pos: 129, Len: 3, Kind: Numeric},                                        // 129-131 number, no decimals
				{Name: "Eintrittsalter", Pos: 132, Len: 2, Kind: Numeric},                                  // 132-133 number, no decimals
				{Name: "Einschluss %-Satz", Pos: 134, Len: 5, Kind: Numeric, Decimals: 2},                  // 134-138 number, 2 decimals
				{Name: "Beitrag in Währungseinheiten", Pos: 139, Len: 12, Kind: Numeric, Decimals: 2},      // 139-150 number, 2 decimals
				{Name: "Abweichende Vertragslaufzeit", Pos: 151, Len: 3, Kind: Numeric},                    // 151-153 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 154, Len: 8, Kind: Date},                                // 154-161 date DDMMYYYY, unknown parts as 00
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 162, Len: 12, Kind: Numeric, Decimals: 2}, // 162-173 number, 2 decimals
				{Name: "Risikozuschlag", Pos: 174, Len: 12, Kind: Numeric, Decimals: 2},                    // 174-185 number, 2 decimals
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                     // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                      // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.6.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.6.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Tarifbezeichnung", Pos: 62, Len: 30},                                                             // 62-91 text
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 92, Len: 30},                                             // 92-121 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 122, Len: 8, Kind: Date},                                 // 122-129 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag", Pos: 130, Len: 12, Kind: Numeric, Decimals: 2},                             // 130-141 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 142, Len: 30},                                                           // 142-171 text
				{Name: "Dynamikbeginn", Pos: 172, Len: 8, Kind: Date},                                                    // 172-179 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 180, Len: 3, Kind: Numeric},                                  // 180-182 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 183, Len: 9, Kind: Numeric},         // 183-191 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 192, Len: 5, Kind: Numeric, Decimals: 2},                    // 192-196 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 197, Len: 5, Kind: Numeric, Decimals: 2}, // 197-201 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 202, Len: 5, Kind: Numeric, Decimals: 2}, // 202-206 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 207, Len: 1, Kind: Numeric},                       // 207 number, no decimals
				{Name: "Leerstellen", Pos: 208, Len: 48, Filler: true},                                                   // 208-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                    // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.6.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.6.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                          // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                          // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                            // 62-63 text
				{Name: "Bezugsberechtigt im Leistungsfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Leistungsfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Leistungsfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Leistungsfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 101, Len: 155, Filler: true},                                       // 101-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                         // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.6.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.6.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                    // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                    // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                      // 62-63 text
				{Name: "Anfängliche Unfallsumme", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},                         // 64-75 number, 2 decimals
				{Name: "Änderung der Unfallleistung", Pos: 76, Len: 1, Table: "0220.010.6/8/13"},                        // 76 text, values in table 0220.010.6/8/13
				{Name: "Abstand der Unfalländerungstermine", Pos: 77, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"}, // 77-79 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Unfalländerungs-Prozentsatz", Pos: 80, Len: 5, Kind: Numeric, Decimals: 2},                      // 80-84 number, 2 decimals
				// Supplement S8 at position 85 (release 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Absolute Unfalländerungssumme in Währungseinheiten", Pos: 85, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 85-93 number, decimal places not stated
				// Supplement S8 at position 94 (release 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Nächste Unfallsumme in Währungseinheiten", Pos: 94, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 94-102 number, decimal places not stated
				{Name: "Beginndatum der nächsten Unfallsumme", Pos: 103, Len: 8, Kind: Date},                               // 103-110 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 111, Len: 145, Filler: true},                                                    // 111-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                      // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.6.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.6.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ursprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.7.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.7.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                        // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                        // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                               // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                               // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                             // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                  // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                           // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag in Währungseinheiten", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},        // 90-101 number, 2 decimals
				{Name: "Beitragssumme in Währungseinheiten", Pos: 102, Len: 9, Kind: Numeric},               // 102-110 number, no decimals
				{Name: "Todesfall VS in Währungseinheiten", Pos: 111, Len: 9, Kind: Numeric},                // 111-119 number, no decimals
				{Name: "fallende VS", Pos: 120, Len: 1, Table: "0052/1/18"},                                 // 120 text, values in table 0052/1/18
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 121, Len: 12, Kind: Numeric, Decimals: 2},  // 121-132 number, 2 decimals
				{Name: "Erlebensfall VS II in Währungseinheiten", Pos: 133, Len: 9, Kind: Numeric},          // 133-141 number, no decimals
				{Name: "Tarifbezeichnung", Pos: 142, Len: 20},                                               // 142-161 text
				{Name: "Status", Pos: 162, Len: 1, Table: "anlage-24"},                                      // 162 text, values in table anlage-24
				{Name: "Beitragsfreie Beitragssumme in Währungseinheiten", Pos: 163, Len: 9, Kind: Numeric}, // 163-171 number, no decimals
				{Name: "Beitragsfreie Todesfall VS in Währungseinheiten", Pos: 172, Len: 9, Kind: Numeric},  // 172-180 number, no decimals
				{Name: "Laufzeitverkürzung", Pos: 181, Len: 1, Table: "0052/1/18"},                          // 181 text, values in table 0052/1/18
				{Name: "Gewinnverwendungsart", Pos: 182, Len: 1, Table: "anlage-71"},                        // 182 text, values in table anlage-71
				{Name: "Überschuss gültig ab", Pos: 183, Len: 8, Kind: Date},                                // 183-190 date DDMMYYYY, unknown parts as 00
				{Name: "Risikoeinschränkung", Pos: 191, Len: 1, Table: "0052/1/18"},                         // 191 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 192, Len: 1, Table: "0052/1/18"},                             // 192 text, values in table 0052/1/18
				{Name: "Dynamik %-Satz", Pos: 193, Len: 5, Kind: Numeric, Decimals: 2},                      // 193-197 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 198, Len: 1, Table: "0210.684/1/14"},                  // 198 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 199, Len: 1, Table: "anlage-72"},                        // 199 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 200, Len: 8, Kind: Date},                                         // 200-207 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 208, Len: 8, Kind: Date},                 // 208-215 date DDMMYYYY, unknown parts as 00
				{Name: "Endalter", Pos: 216, Len: 3, Kind: Numeric},                                         // 216-218 number, no decimals
				{Name: "Eintrittsalter", Pos: 219, Len: 2, Kind: Numeric},                                   // 219-220 number, no decimals
				{Name: "Vertrag mit Zuwachsgarantie", Pos: 221, Len: 1, Table: "0052/1/18"},                 // 221 text, values in table 0052/1/18
				{Name: "Rückkaufswert in Währungseinheiten", Pos: 222, Len: 9, Kind: Numeric},               // 222-230 number, no decimals
				{Name: "Rückkaufswert gültig am", Pos: 231, Len: 6, Kind: Numeric},                          // 231-236 number, no decimals
				{Name: "Todesfall-Leistung in %", Pos: 237, Len: 5, Kind: Numeric, Decimals: 2},             // 237-241 number, 2 decimals
				{Name: "Umtauschrecht", Pos: 242, Len: 1, Table: "0052/1/18"},                               // 242 text, values in table 0052/1/18
				{Name: "Sparvorgang", Pos: 243, Len: 1, Table: "0220.010.13/1/43"},                          // 243 text, values in table 0220.010.13/1/43
				{Name: "gestundet / ausgesetzt bis", Pos: 244, Len: 8, Kind: Date},                          // 244-251 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 252, Len: 4, Filler: true},                                       // 252-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                       // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.7.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.7.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Abweichende Vertragslaufzeit", Pos: 62, Len: 3, Kind: Numeric},                                   // 62-64 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 65, Len: 8, Kind: Date},                                               // 65-72 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 73, Len: 12, Kind: Numeric, Decimals: 2},              // 73-84 number, 2 decimals
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 85, Len: 30},                                             // 85-114 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 115, Len: 8, Kind: Date},                                 // 115-122 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag in Währungseinheiten", Pos: 123, Len: 12, Kind: Numeric, Decimals: 2},        // 123-134 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 135, Len: 30},                                                           // 135-164 text
				{Name: "Dynamikbeginn", Pos: 165, Len: 8, Kind: Date},                                                    // 165-172 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 173, Len: 3, Kind: Numeric},                                  // 173-175 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 176, Len: 9, Kind: Numeric},         // 176-184 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 185, Len: 5, Kind: Numeric, Decimals: 2},                    // 185-189 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 190, Len: 5, Kind: Numeric, Decimals: 2}, // 190-194 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 195, Len: 5, Kind: Numeric, Decimals: 2}, // 195-199 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 200, Len: 1, Kind: Numeric},                       // 200 number, no decimals
				{Name: "Leistung bei schwerer Erkrankung", Pos: 201, Len: 1, Table: "0052/1/18"},                         // 201 text, values in table 0052/1/18
				{Name: "Versicherte Erkrankungen", Pos: 202, Len: 30, Table: "0220.010.13/2/26"},                         // 202-231 text, values in table 0220.010.13/2/26
				{Name: "Leistungsbeginn ab", Pos: 232, Len: 4},                                                           // 232-235 text
				{Name: "Beginn Abrufphase", Pos: 236, Len: 8, Kind: Date},                                                // 236-243 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 244, Len: 12, Filler: true},                                                   // 244-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                   // 256 text
			},
		},
		// Record type 0220, part 3, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.7.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "3", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.7.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                         // 61 text
				{Name: "Anlagestrategie", Pos: 62, Len: 30},                                                  // 62-91 text
				{Name: "Erlebensfall VS in Währungseinheiten", Pos: 92, Len: 14, Kind: Numeric, Decimals: 2}, // 92-105 number, 2 decimals
				{Name: "Rückkaufswert inklusive Bewertungsreserven", Pos: 106, Len: 1, Table: "0052/1/18"},   // 106 text, values in table 0052/1/18
				// Supplement S8 at position 107 (release 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Anteil an den Bewertungsreserven", Pos: 107, Len: 14, Kind: Numeric, DecimalsUnstated: true}, // 107-120 number, decimal places not stated
				{Name: "Leerstellen", Pos: 121, Len: 135, Filler: true},                                              // 121-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.7.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.7.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                         // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                           // 62-63 text
				{Name: "Bezugsberechtigt im Erlebensfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Erlebensfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Erlebensfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Erlebensfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Bezugsberechtigt im Todesfall", Pos: 101, Len: 1, Table: "0220.010.13/6/16"},         // 101 text, values in table 0220.010.13/6/16
				{Name: "Sonstiger Bezugsberechtigter im Todesfall", Pos: 102, Len: 30},                       // 102-131 text
				{Name: "Bezugsrechtanteil im Todesfall", Pos: 132, Len: 5, Kind: Numeric, Decimals: 2},       // 132-136 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Todesfall", Pos: 137, Len: 1, Table: "0052/1/18"},    // 137 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 138, Len: 118, Filler: true},                                      // 138-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                        // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.7.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.7.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                       // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                       // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                         // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric},                    // 64-72 number, no decimals
				{Name: "Änderung der Todesfallleistung", Pos: 73, Len: 1, Table: "0220.010.13/8/13"},                       // 73 text, values in table 0220.010.13/8/13
				{Name: "Abstand der Todesfalländerungstermine", Pos: 74, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"}, // 74-76 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Todesfalländerungs-Prozentsatz", Pos: 77, Len: 5, Kind: Numeric, Decimals: 2},                      // 77-81 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 82, Len: 9, Kind: Numeric},            // 82-90 number, no decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 91, Len: 9, Kind: Numeric},                        // 91-99 number, no decimals
				{Name: "Beginndatum der nächsten Todesfall VS", Pos: 100, Len: 8, Kind: Date},                              // 100-107 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 108 (release 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Anfängliche Beitragssumme in Währungseinheiten", Pos: 108, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 108-116 number, decimal places not stated
				{Name: "Änderung der Beitragssumme", Pos: 117, Len: 1, Table: "0220.010.7/8/20"},                                  // 117 text, values in table 0220.010.7/8/20
				{Name: "Abstand der Beitragssummenänderungstermine", Pos: 118, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},  // 118-120 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Beitragssummenänderungs-Prozentsatz", Pos: 121, Len: 5, Kind: Numeric, Decimals: 2},                       // 121-125 number, 2 decimals
				// Supplement S8 at position 126 (release 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Absolute Beitragssummenänderungssumme in Währungseinheiten", Pos: 126, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 126-134 number, decimal places not stated
				// Supplement S8 at position 135 (release 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Nächste Beitragssumme in Währungseinheiten", Pos: 135, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 135-143 number, decimal places not stated
				{Name: "Beginndatum der nächsten Beitragssumme", Pos: 144, Len: 8, Kind: Date},                                // 144-151 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 152, Len: 104, Filler: true},                                                       // 152-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                         // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.7.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.7.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ursprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.9.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.9.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                                                      // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                                                      // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                                                                             // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                                                                             // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                                                                           // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                                                                // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                                                                         // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},                                                                           // 90-101 number, 2 decimals
				{Name: "Tarifbezeichnung", Pos: 102, Len: 20},                                                                                             // 102-121 text
				{Name: "Status", Pos: 122, Len: 1, Table: "anlage-24"},                                                                                    // 122 text, values in table anlage-24
				{Name: "Gewinnverwendungsart", Pos: 123, Len: 1, Table: "anlage-71"},                                                                      // 123 text, values in table anlage-71
				{Name: "Überschuss gültig ab", Pos: 124, Len: 8, Kind: Date},                                                                              // 124-131 date DDMMYYYY, unknown parts as 00
				{Name: "Risikoeinschränkung", Pos: 132, Len: 1, Table: "0052/1/18"},                                                                       // 132 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 133, Len: 1, Table: "0052/1/18"},                                                                           // 133 text, values in table 0052/1/18
				{Name: "Dynamik %-Satz", Pos: 134, Len: 5, Kind: Numeric, Decimals: 2},                                                                    // 134-138 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 139, Len: 1, Table: "0210.684/1/14"},                                                                // 139 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 140, Len: 1, Table: "anlage-72"},                                                                      // 140 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 141, Len: 8, Kind: Date},                                                                                       // 141-148 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 149, Len: 8, Kind: Date},                                                               // 149-156 date DDMMYYYY, unknown parts as 00
				{Name: "Rückkaufswert in Währungseinheiten", Pos: 157, Len: 12, Kind: Numeric, Decimals: 2},                                               // 157-168 number, 2 decimals
				{Name: "Rückkaufswert gültig am", Pos: 169, Len: 6, Kind: Numeric},                                                                        // 169-174 number, no decimals
				{Name: "Guthaben Divid. Ansammlung in Währungseinheiten", Pos: 175, Len: 12, Kind: Numeric, Decimals: 2},                                  // 175-186 number, 2 decimals
				{Name: "Beginn der Rentenzahlung", Pos: 187, Len: 8, Kind: Date},                                                                          // 187-194 date DDMMYYYY, unknown parts as 00
				{Name: "Mindestlaufzeit", Pos: 195, Len: 2, Kind: Numeric},                                                                                // 195-196 number, no decimals
				{Name: "Rückgewähr bei Tod", Pos: 197, Len: 1, Table: "0052/1/18"},                                                                        // 197 text, values in table 0052/1/18
				{Name: "Jahresrente in Währungseinheiten", Pos: 198, Len: 12, Kind: Numeric, Decimals: 2},                                                 // 198-209 number, 2 decimals
				{Name: "Kapitalzahlungssumme in Währungseinheiten", Pos: 210, Len: 12, Kind: Numeric, Decimals: 2},                                        // 210-221 number, 2 decimals
				{Name: "Witwen-/Witwerrente %", Pos: 222, Len: 5, Kind: Numeric, Decimals: 2},                                                             // 222-226 number, 2 decimals
				{Name: "technische Witwe/Witwer % (im Rahmen einer Gesellschafter/Gesschäftsführer-Vers.)", Pos: 227, Len: 5, Kind: Numeric, Decimals: 2}, // 227-231 number, 2 decimals
				{Name: "Waisenrente %", Pos: 232, Len: 5, Kind: Numeric, Decimals: 2},                                                                     // 232-236 number, 2 decimals
				{Name: "technische Waise % (im Rahmen einer Gesellschafter/Gesschäftsführer-Vers.)", Pos: 237, Len: 5, Kind: Numeric, Decimals: 2},        // 237-241 number, 2 decimals
				{Name: "Schlussalter des Waisen", Pos: 242, Len: 2, Kind: Numeric},                                                                        // 242-243 number, no decimals
				{Name: "Auslösung der Leistung", Pos: 244, Len: 1, Table: "0220.010.2/1/41"},                                                              // 244 text, values in table 0220.010.2/1/41
				{Name: "Zahlung der Witwen-/Witwerrente bis", Pos: 245, Len: 1, Table: "0220.010.2/1/42"},                                                 // 245 text, values in table 0220.010.2/1/42
				{Name: "Endalter", Pos: 246, Len: 3, Kind: Numeric},                                                                                       // 246-248 number, no decimals
				{Name: "Eintrittsalter", Pos: 249, Len: 2, Kind: Numeric},                                                                                 // 249-250 number, no decimals
				{Name: "Umtauschrecht", Pos: 251, Len: 1, Table: "0052/1/18"},                                                                             // 251 text, values in table 0052/1/18
				{Name: "Stundung", Pos: 252, Len: 1, Table: "0052/1/18"},                                                                                  // 252 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 253, Len: 3, Filler: true},                                                                                     // 253-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                                                     // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.9.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.9.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                           // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                           // 61 text
				{Name: "Abweichende Vertragslaufzeit", Pos: 62, Len: 3, Kind: Numeric},                                         // 62-64 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 65, Len: 8, Kind: Date},                                                     // 65-72 date DDMMYYYY, unknown parts as 00
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 73, Len: 12, Kind: Numeric, Decimals: 2},                      // 73-84 number, 2 decimals
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 85, Len: 12, Kind: Numeric, Decimals: 2},                    // 85-96 number, 2 decimals
				{Name: "Rentenzahlweise", Pos: 97, Len: 1, Table: "anlage-14"},                                                 // 97 text, values in table anlage-14
				{Name: "Beitragsrückgewähr", Pos: 98, Len: 1, Table: "0220.010.2/2/16"},                                        // 98 text, values in table 0220.010.2/2/16
				{Name: "Mitzuversichernde Person", Pos: 99, Len: 30},                                                           // 99-128 text
				{Name: "Geburtsdatum der mitzuversichernden Person", Pos: 129, Len: 8, Kind: Date},                             // 129-136 date DDMMYYYY, unknown parts as 00
				{Name: "Geschlecht der mitzuversichernden Person", Pos: 137, Len: 1, Table: "0100/1/25"},                       // 137 text, values in table 0100/1/25
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 138, Len: 30},                                                  // 138-167 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 168, Len: 8, Kind: Date},                                       // 168-175 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag in Währungseinheiten", Pos: 176, Len: 12, Kind: Numeric, Decimals: 2},              // 176-187 number, 2 decimals
				{Name: "Dynamikbeginn", Pos: 188, Len: 8, Kind: Date},                                                          // 188-195 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 196, Len: 3, Kind: Numeric},                                        // 196-198 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 199, Len: 12, Kind: Numeric, Decimals: 2}, // 199-210 number, 2 decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 211, Len: 5, Kind: Numeric, Decimals: 2},                          // 211-215 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 216, Len: 5, Kind: Numeric, Decimals: 2},       // 216-220 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 221, Len: 5, Kind: Numeric, Decimals: 2},       // 221-225 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 226, Len: 1, Kind: Numeric},                             // 226 number, no decimals
				{Name: "Beginn Abrufphase", Pos: 227, Len: 8, Kind: Date},                                                      // 227-234 date DDMMYYYY, unknown parts as 00
				{Name: "Jahresrente in Währungseinheiten", Pos: 235, Len: 14, Kind: Numeric, Decimals: 2},                      // 235-248 number, 2 decimals
				{Name: "Leerstellen", Pos: 249, Len: 7, Filler: true},                                                          // 249-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                          // 256 number, no decimals
			},
		},
		// Record type 0220, part 3, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.9.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "3", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.9.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                                         // 61 text
				{Name: "Vertragsbedingung", Pos: 62, Len: 30},                                                                                // 62-91 text
				{Name: "Leistung bei schwerer Erkrankung", Pos: 92, Len: 1, Table: "0052/1/18"},                                              // 92 text, values in table 0052/1/18
				{Name: "Versicherte Erkrankungen", Pos: 93, Len: 30, Table: "0220.010.13/2/26"},                                              // 93-122 text, values in table 0220.010.13/2/26
				{Name: "Leistungsbeginn ab", Pos: 123, Len: 4},                                                                               // 123-126 text
				{Name: "Kapitalzahlungssumme in Währungseinheiten zum Beginn der Abrufphase", Pos: 127, Len: 14, Kind: Numeric, Decimals: 2}, // 127-140 number, 2 decimals
				{Name: "Garantierte Fondsjahresrente zum Ablauf (inkl. Abrufphase)", Pos: 141, Len: 14, Kind: Numeric, Decimals: 2},          // 141-154 number, 2 decimals
				{Name: "Garantierte Fondsjahresrente zum Beginn der Abrufphase", Pos: 155, Len: 14, Kind: Numeric, Decimals: 2},              // 155-168 number, 2 decimals
				{Name: "Aktuelle Fondsjahresrente zum Ablauf (inkl. Abrufphase)", Pos: 169, Len: 14, Kind: Numeric, Decimals: 2},             // 169-182 number, 2 decimals
				{Name: "Aktuelle Fondsjahresrente zum Beginn der Abrufphase", Pos: 183, Len: 14, Kind: Numeric, Decimals: 2},                 // 183-196 number, 2 decimals
				{Name: "Anlagestrategie", Pos: 197, Len: 30},                                                                                 // 197-226 text
				{Name: "Beitragssumme in Währungseinheiten", Pos: 227, Len: 14, Kind: Numeric, Decimals: 2},                                  // 227-240 number, 2 decimals
				{Name: "Leerstellen", Pos: 241, Len: 15, Filler: true},                                                                       // 241-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                                       // 256 text
			},
		},
		// Record type 0220, part 4, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.9.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "4", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.9.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                           // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                           // 61 text
				{Name: "Teilkapitalisierung", Pos: 62, Len: 1, Table: "0052/1/18"},                             // 62 text, values in table 0052/1/18
				{Name: "Todesfallleistung in Währungseinheiten", Pos: 63, Len: 14, Kind: Numeric, Decimals: 2}, // 63-76 number, 2 decimals
				{Name: "Eingerechnete Zulage", Pos: 77, Len: 14, Kind: Numeric, Decimals: 2},                   // 77-90 number, 2 decimals
				{Name: "Einrechnungsjahr", Pos: 91, Len: 4, Kind: Numeric},                                     // 91-94 number, no decimals
				// Supplement S8 at position 95 (release 2018, 2023): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Jahresrente inkl. Gewinnbeteiligung in WE", Pos: 95, Len: 14, Kind: Numeric, Decimals: 2}, // 95-108 number, 2 decimals
				// Supplement S8 at position 109 (release 2018, 2023): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Kapitalzahlungssumme inkl. Gewinnbeteiligung in WE", Pos: 109, Len: 14, Kind: Numeric, Decimals: 2}, // 109-122 number, 2 decimals
				{Name: "Termin der Berechnung", Pos: 123, Len: 6, Kind: Numeric},                                            // 123-128 number, no decimals
				// Supplement S8 at position 129 (release 2018, 2023): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Altersvorsorgevermögen", Pos: 129, Len: 14, Kind: Numeric, Decimals: 2},     // 129-142 number, 2 decimals
				{Name: "Beitragsgarantie in Prozent", Pos: 143, Len: 5, Kind: Numeric, Decimals: 2}, // 143-147 number, 2 decimals
				{Name: "Dauerzulagenantrag", Pos: 148, Len: 1, Table: "0052/1/18"},                  // 148 text, values in table 0052/1/18
				{Name: "Anzahl der Kinder", Pos: 149, Len: 2, Kind: Numeric},                        // 149-150 number, no decimals
				{Name: "Leerstellen", Pos: 151, Len: 105, Filler: true},                             // 151-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                               // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.9.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.9.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                         // 60 text
				{Name: "lfd.Nummer zur Wagnisart", Pos: 61, Len: 1},                                          // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                           // 62-63 text
				{Name: "Bezugsberechtigt im Erlebensfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Erlebensfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Erlebensfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Erlebensfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Bezugsberechtigt im Todesfall", Pos: 101, Len: 1, Table: "0220.010.13/6/16"},         // 101 text, values in table 0220.010.13/6/16
				{Name: "Sonstiger Bezugsberechtigter im Todesfall", Pos: 102, Len: 30},                       // 102-131 text
				{Name: "Bezugsrechtanteil im Todesfall", Pos: 132, Len: 5, Kind: Numeric, Decimals: 2},       // 132-136 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Todesfall", Pos: 137, Len: 1, Table: "0052/1/18"},    // 137 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 138, Len: 118, Filler: true},                                      // 138-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                        // 256 number, no decimals
			},
		},
		// Record type 0220, part 7, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.9.7.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "7", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.9.7.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                  // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                  // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                    // 62-63 text
				{Name: "Nächste Auszahlungssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2}, // 64-75 number, 2 decimals
				{Name: "Nächster Auszahlungstermin", Pos: 76, Len: 8, Kind: Date},                                     // 76-83 date DDMMYYYY, unknown parts as 00
				{Name: "Auszahlungsweise", Pos: 84, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},                 // 84-86 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Anzahl der Auszahlungen", Pos: 87, Len: 2, Kind: Numeric},                                     // 87-88 number, no decimals
				{Name: "Leerstellen", Pos: 89, Len: 167, Filler: true},                                                // 89-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                 // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.9.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.9.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                              // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                              // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                                // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},             // 64-75 number, 2 decimals
				{Name: "Änderung der Todesfallleistung", Pos: 76, Len: 1, Table: "0220.010.13/8/13"},                              // 76 text, values in table 0220.010.13/8/13
				{Name: "Abstand der Todesfalländerungstermine", Pos: 77, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},        // 77-79 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Todesfalländerungs-Prozentsatz", Pos: 80, Len: 5, Kind: Numeric, Decimals: 2},                             // 80-84 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 85, Len: 12, Kind: Numeric, Decimals: 2},     // 85-96 number, 2 decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 97, Len: 12, Kind: Numeric, Decimals: 2},                 // 97-108 number, 2 decimals
				{Name: "Beginndatum der nächsten Todesfall VS", Pos: 109, Len: 8, Kind: Date},                                     // 109-116 date DDMMYYYY, unknown parts as 00
				{Name: "Anfängliche Jahresrente in Währungseinheiten", Pos: 117, Len: 12, Kind: Numeric, Decimals: 2},             // 117-128 number, 2 decimals
				{Name: "Änderung der Jahresrente", Pos: 129, Len: 1, Table: "0220.010.2/8/20"},                                    // 129 text, values in table 0220.010.2/8/20
				{Name: "Abstand der Jahresrentenänderungstermine", Pos: 130, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},    // 130-132 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Jahresrentenänderungs-Prozentsatz", Pos: 133, Len: 5, Kind: Numeric, Decimals: 2},                         // 133-137 number, 2 decimals
				{Name: "Absolute Jahresrentenänderungssumme in Währungseinheiten", Pos: 138, Len: 12, Kind: Numeric, Decimals: 2}, // 138-149 number, 2 decimals
				{Name: "Nächste Jahresrente in Währungseinheiten", Pos: 150, Len: 12, Kind: Numeric, Decimals: 2},                 // 150-161 number, 2 decimals
				{Name: "Beginndatum der nächsten Jahresrente", Pos: 162, Len: 8, Kind: Date},                                      // 162-169 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 170, Len: 86, Filler: true},                                                            // 170-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                             // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.2. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.9.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.010.9.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2018, 2023): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "Lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ursprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.0.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.0.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"0"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 0 of this field (subtype 0 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                      // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                      // 61 text
				{Name: "Name der VP", Pos: 62, Len: 30},                                                   // 62-91 text
				{Name: "Vorname der VP", Pos: 92, Len: 30},                                                // 92-121 text
				{Name: "Geburtsdatum der VP", Pos: 122, Len: 8, Kind: Date},                               // 122-129 date DDMMYYYY, unknown parts as 00
				{Name: "Geschlecht der VP", Pos: 130, Len: 1, Table: "0100/1/25"},                         // 130 text, values in table 0100/1/25
				{Name: "Berufsschlüssel", Pos: 131, Len: 3, Kind: Numeric},                                // 131-133 number, no decimals
				{Name: "Beruf - Text", Pos: 134, Len: 30},                                                 // 134-163 text
				{Name: "Anzahl der versicherten Personen", Pos: 164, Len: 1, Kind: Numeric},               // 164 number, no decimals
				{Name: "Geburtsdatum der 2. VP", Pos: 165, Len: 8, Kind: Date},                            // 165-172 date DDMMYYYY, unknown parts as 00
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 173, Len: 17},                      // 173-189 text
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 190, Len: 17},                       // 190-206 text
				{Name: "Diensteintritt", Pos: 207, Len: 8, Kind: Date},                                    // 207-214 date DDMMYYYY, unknown parts as 00
				{Name: "Mitarbeiter-Status", Pos: 215, Len: 2, Kind: Numeric, Table: "anlage-79"},         // 215-216 number, no decimals, values in table anlage-79
				{Name: "Status seit", Pos: 217, Len: 8, Kind: Date},                                       // 217-224 date DDMMYYYY, unknown parts as 00
				{Name: "Sozialversicherung Nummer", Pos: 225, Len: 12},                                    // 225-236 text
				{Name: "Staatsangehörigkeit", Pos: 237, Len: 3, Table: "anlage-63"},                       // 237-239 text, values in table anlage-63
				{Name: "Unverfallbarkeit", Pos: 240, Len: 1, Table: "0052/1/18"},                          // 240 text, values in table 0052/1/18
				{Name: "Datum Unverfallbarkeit", Pos: 241, Len: 8, Kind: Date},                            // 241-248 date DDMMYYYY, unknown parts as 00
				{Name: "Art des Berufsschlüsselverzeichnisses", Pos: 249, Len: 1, Table: "0210.020/1/30"}, // 249 text, values in table 0210.020/1/30
				{Name: "Leerstellen", Pos: 250, Len: 6, Filler: true},                                     // 250-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                    // 256 text
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.13.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.13.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                          // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                          // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                                 // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                                 // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                               // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                    // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                             // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},                               // 90-101 number, 2 decimals
				{Name: "Erlebensfall VS in Währungseinheiten zum Ablauf", Pos: 102, Len: 9, Kind: Numeric},    // 102-110 number, no decimals
				{Name: "Todesfall VS in Währungseinheiten zum Ablauf", Pos: 111, Len: 9, Kind: Numeric},       // 111-119 number, no decimals
				{Name: "fallende VS", Pos: 120, Len: 1, Table: "0052/1/18"},                                   // 120 text, values in table 0052/1/18
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 121, Len: 12, Kind: Numeric, Decimals: 2},    // 121-132 number, 2 decimals
				{Name: "Erlebensfall VS II in Währungseinheiten zum Ablauf", Pos: 133, Len: 9, Kind: Numeric}, // 133-141 number, no decimals
				{Name: "Tarifbezeichnung", Pos: 142, Len: 20},                                                 // 142-161 text
				{Name: "Status", Pos: 162, Len: 1, Table: "anlage-24"},                                        // 162 text, values in table anlage-24
				{Name: "Beitragsfreie Erlebensfall VS in Währungseinheiten", Pos: 163, Len: 9, Kind: Numeric}, // 163-171 number, no decimals
				{Name: "Beitragsfreie Todesfall VS in Währungseinheiten", Pos: 172, Len: 9, Kind: Numeric},    // 172-180 number, no decimals
				{Name: "Laufzeitverkürzung", Pos: 181, Len: 1, Table: "0052/1/18"},                            // 181 text, values in table 0052/1/18
				{Name: "Gewinnverwendungsart", Pos: 182, Len: 1, Table: "anlage-71"},                          // 182 text, values in table anlage-71
				{Name: "Überschuss gültig ab", Pos: 183, Len: 8, Kind: Date},                                  // 183-190 date DDMMYYYY, unknown parts as 00
				{Name: "Risikoeinschränkung", Pos: 191, Len: 1, Table: "0052/1/18"},                           // 191 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 192, Len: 1, Table: "0052/1/18"},                               // 192 text, values in table 0052/1/18
				{Name: "Dynamik %-Satz", Pos: 193, Len: 5, Kind: Numeric, Decimals: 2},                        // 193-197 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 198, Len: 1, Table: "0210.684/1/14"},                    // 198 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 199, Len: 1, Table: "anlage-72"},                          // 199 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 200, Len: 8, Kind: Date},                                           // 200-207 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 208, Len: 8, Kind: Date},                   // 208-215 date DDMMYYYY, unknown parts as 00
				{Name: "Endalter", Pos: 216, Len: 3, Kind: Numeric},                                           // 216-218 number, no decimals
				{Name: "Eintrittsalter", Pos: 219, Len: 2, Kind: Numeric},                                     // 219-220 number, no decimals
				{Name: "Vertrag mit Zuwachsgarantie", Pos: 221, Len: 1, Table: "0052/1/18"},                   // 221 text, values in table 0052/1/18
				{Name: "Rückkaufswert in Währungseinheiten", Pos: 222, Len: 9, Kind: Numeric},                 // 222-230 number, no decimals
				{Name: "Rückkaufswert gültig ab", Pos: 231, Len: 6, Kind: Numeric},                            // 231-236 number, no decimals
				// Supplement S8 at position 237 (release 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Guthaben Divid. Ansammlungen in Währungseinheiten", Pos: 237, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 237-245 number, decimal places not stated
				{Name: "Umtauschrecht", Pos: 246, Len: 1, Table: "0052/1/18"},                                                        // 246 text, values in table 0052/1/18
				{Name: "Sparvorgang", Pos: 247, Len: 1, Table: "0220.010.13/1/43"},                                                   // 247 text, values in table 0220.010.13/1/43
				{Name: "gestundet / ausgesetzt bis", Pos: 248, Len: 8, Kind: Date},                                                   // 248-255 date DDMMYYYY, unknown parts as 00
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                                // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.13.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.13.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Abweichende Vertragslaufzeit", Pos: 62, Len: 3, Kind: Numeric},                                   // 62-64 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 65, Len: 8, Kind: Date},                                               // 65-72 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 73, Len: 12, Kind: Numeric, Decimals: 2},              // 73-84 number, 2 decimals
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 85, Len: 30},                                             // 85-114 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 115, Len: 8, Kind: Date},                                 // 115-122 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag in Währungseinheiten", Pos: 123, Len: 12, Kind: Numeric, Decimals: 2},        // 123-134 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 135, Len: 30},                                                           // 135-164 text
				{Name: "Dynamikbeginn", Pos: 165, Len: 8, Kind: Date},                                                    // 165-172 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 173, Len: 3, Kind: Numeric},                                  // 173-175 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag", Pos: 176, Len: 9, Kind: Numeric},                              // 176-184 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 185, Len: 5, Kind: Numeric, Decimals: 2},                    // 185-189 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 190, Len: 5, Kind: Numeric, Decimals: 2}, // 190-194 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 195, Len: 5, Kind: Numeric, Decimals: 2}, // 195-199 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 200, Len: 1, Kind: Numeric},                       // 200 number, no decimals
				{Name: "Leistung bei schwerer Erkrankung", Pos: 201, Len: 1, Table: "0052/1/18"},                         // 201 text, values in table 0052/1/18
				{Name: "Versicherte Erkrankungen", Pos: 202, Len: 30, Table: "0220.010.13/2/26"},                         // 202-231 text, values in table 0220.010.13/2/26
				{Name: "Leistungsbeginn ab", Pos: 232, Len: 4},                                                           // 232-235 text
				{Name: "Beginn Abrufphase", Pos: 236, Len: 8, Kind: Date},                                                // 236-243 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 244, Len: 12, Filler: true},                                                   // 244-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                   // 256 text
			},
		},
		// Record type 0220, part 3, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.13.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "3", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.13.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                 // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1}, // 61 text
				{Name: "Erlebensfall VS in Währungseinheiten zum Beginn der Abrufphase", Pos: 62, Len: 14, Kind: Numeric, Decimals: 2},    // 62-75 number, 2 decimals
				{Name: "Todesfall VS in Währungseinheiten zum Beginn der Abrufphase", Pos: 76, Len: 14, Kind: Numeric, Decimals: 2},       // 76-89 number, 2 decimals
				{Name: "Erlebensfall VS II in Währungseinheiten zum Beginn der Abrufphase", Pos: 90, Len: 14, Kind: Numeric, Decimals: 2}, // 90-103 number, 2 decimals
				{Name: "Leerstellen", Pos: 104, Len: 152, Filler: true},                                                                   // 104-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                                     // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.13.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.13.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                         // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                           // 62-63 text
				{Name: "Bezugsberechtigt im Erlebensfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Erlebensfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Erlebensfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Erlebensfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Bezugsberechtigt im Todesfall", Pos: 101, Len: 1, Table: "0220.010.13/6/16"},         // 101 text, values in table 0220.010.13/6/16
				{Name: "Sonstiger Bezugsberechtigter im Todesfall", Pos: 102, Len: 30},                       // 102-131 text
				{Name: "Bezugsrechtanteil im Todesfall", Pos: 132, Len: 5, Kind: Numeric, Decimals: 2},       // 132-136 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Todesfall", Pos: 137, Len: 1, Table: "0052/1/18"},    // 137 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 138, Len: 118, Filler: true},                                      // 138-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                        // 256 number, no decimals
			},
		},
		// Record type 0220, part 7, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.13.7.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "7", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.13.7.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                    // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                    // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                      // 62-63 text
				{Name: "Nächste Auszahlungssumme in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric}, // 64-72 number, no decimals
				{Name: "Nächster Auszahlungstermin", Pos: 73, Len: 8, Kind: Date},                       // 73-80 date DDMMYYYY, unknown parts as 00
				{Name: "Auszahlungsweise", Pos: 81, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},   // 81-83 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Anzahl der Auszahlungen", Pos: 84, Len: 2, Kind: Numeric},                       // 84-85 number, no decimals
				{Name: "Leerstellen", Pos: 86, Len: 170, Filler: true},                                  // 86-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                   // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.13.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.13.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                       // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                       // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                         // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric},                    // 64-72 number, no decimals
				{Name: "Änderung der Todesfallleistung", Pos: 73, Len: 1, Table: "0220.010.13/8/13"},                       // 73 text, values in table 0220.010.13/8/13
				{Name: "Abstand der Todesfalländerungstermine", Pos: 74, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"}, // 74-76 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Todesfalländerungs-Prozentsatz", Pos: 77, Len: 5, Kind: Numeric, Decimals: 2},                      // 77-81 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 82, Len: 9, Kind: Numeric},            // 82-90 number, no decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 91, Len: 9, Kind: Numeric},                        // 91-99 number, no decimals
				{Name: "Beginndatum der nächsten Todesfall VS", Pos: 100, Len: 8, Kind: Date},                              // 100-107 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 108 (release 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Anfängliche Erlebensfall VS in Währungseinheiten", Pos: 108, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 108-116 number, decimal places not stated
				{Name: "Änderung der Erlebensfall VS", Pos: 117, Len: 1, Table: "0220.010.13/8/20"},                                 // 117 text, values in table 0220.010.13/8/20
				{Name: "Abstand der Erlebensfall VS-änderungstermine", Pos: 118, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},  // 118-120 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Erlebensfall VS-Änderungs-Prozentsatz", Pos: 121, Len: 5, Kind: Numeric, Decimals: 2},                       // 121-125 number, 2 decimals
				// Supplement S8 at position 126 (release 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Absolute Erlebensfall VS- in Währungseinheiten", Pos: 126, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 126-134 number, decimal places not stated
				// Supplement S8 at position 135 (release 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Nächste Erlebensfall VS in Währungseinheiten", Pos: 135, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 135-143 number, decimal places not stated
				{Name: "Beginndatum der nächsten Erlebensfall VS", Pos: 144, Len: 8, Kind: Date},                                // 144-151 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 152, Len: 104, Filler: true},                                                         // 152-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                           // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.13.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.13.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ürsprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.2.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.2.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                                                      // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                                                      // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                                                                             // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                                                                             // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                                                                           // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                                                                // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                                                                         // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},                                                                           // 90-101 number, 2 decimals
				{Name: "Tarifbezeichnung", Pos: 102, Len: 20},                                                                                             // 102-121 text
				{Name: "Status", Pos: 122, Len: 1, Table: "anlage-24"},                                                                                    // 122 text, values in table anlage-24
				{Name: "Gewinnverwendungsart", Pos: 123, Len: 1, Table: "anlage-71"},                                                                      // 123 text, values in table anlage-71
				{Name: "Überschuss gültig ab", Pos: 124, Len: 8, Kind: Date},                                                                              // 124-131 date DDMMYYYY, unknown parts as 00
				{Name: "Risikoeinschränkung", Pos: 132, Len: 1, Table: "0052/1/18"},                                                                       // 132 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 133, Len: 1, Table: "0052/1/18"},                                                                           // 133 text, values in table 0052/1/18
				{Name: "Dynamik %-Satz", Pos: 134, Len: 5, Kind: Numeric, Decimals: 2},                                                                    // 134-138 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 139, Len: 1, Table: "0210.684/1/14"},                                                                // 139 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 140, Len: 1, Table: "anlage-72"},                                                                      // 140 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 141, Len: 8, Kind: Date},                                                                                       // 141-148 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 149, Len: 8, Kind: Date},                                                               // 149-156 date DDMMYYYY, unknown parts as 00
				{Name: "Rückkaufswert in Währungseinheiten", Pos: 157, Len: 9, Kind: Numeric},                                                             // 157-165 number, no decimals
				{Name: "Rückkaufswert gültig ab", Pos: 166, Len: 6, Kind: Numeric},                                                                        // 166-171 number, no decimals
				{Name: "Guthaben Divid. Ansammlung in Währungseinheiten", Pos: 172, Len: 9, Kind: Numeric},                                                // 172-180 number, no decimals
				{Name: "Beginn der Rentenzahlung", Pos: 181, Len: 8, Kind: Date},                                                                          // 181-188 date DDMMYYYY, unknown parts as 00
				{Name: "Mindestlaufzeit", Pos: 189, Len: 2, Kind: Numeric},                                                                                // 189-190 number, no decimals
				{Name: "Rückgewähr bei Tod", Pos: 191, Len: 1, Table: "0052/1/18"},                                                                        // 191 text, values in table 0052/1/18
				{Name: "Jahresrente in Währungseinheiten", Pos: 192, Len: 12, Kind: Numeric, Decimals: 2},                                                 // 192-203 number, 2 decimals
				{Name: "Kapitalzahlungssumme in Währungseinheiten", Pos: 204, Len: 9, Kind: Numeric},                                                      // 204-212 number, no decimals
				{Name: "Witwen-/Witwerrente %", Pos: 213, Len: 5, Kind: Numeric, Decimals: 2},                                                             // 213-217 number, 2 decimals
				{Name: "technische Witwe/Witwer % (im Rahmen einer Gesellschafter/Gesschäftsführer-Vers.)", Pos: 218, Len: 5, Kind: Numeric, Decimals: 2}, // 218-222 number, 2 decimals
				{Name: "Waisenrente %", Pos: 223, Len: 5, Kind: Numeric, Decimals: 2},                                                                     // 223-227 number, 2 decimals
				{Name: "technische Waise % (im Rahmen einer Gesellschafter/Gesschäftsführer-Vers.)", Pos: 228, Len: 5, Kind: Numeric, Decimals: 2},        // 228-232 number, 2 decimals
				{Name: "Schlussalter des Waisen", Pos: 233, Len: 2, Kind: Numeric},                                                                        // 233-234 number, no decimals
				{Name: "Auslösung der Leistung", Pos: 235, Len: 1, Table: "0220.010.2/1/41"},                                                              // 235 text, values in table 0220.010.2/1/41
				{Name: "Zahlung der Witwen-/Witwerrente bis", Pos: 236, Len: 1, Table: "0220.010.2/1/42"},                                                 // 236 text, values in table 0220.010.2/1/42
				{Name: "Endalter", Pos: 237, Len: 3, Kind: Numeric},                                                                                       // 237-239 number, no decimals
				{Name: "Eintrittsalter", Pos: 240, Len: 2, Kind: Numeric},                                                                                 // 240-241 number, no decimals
				{Name: "Umtauschrecht", Pos: 242, Len: 1, Table: "0052/1/18"},                                                                             // 242 text, values in table 0052/1/18
				{Name: "Stundung", Pos: 243, Len: 1, Table: "0052/1/18"},                                                                                  // 243 text, values in table 0052/1/18
				{Name: "Beginn Abrufphase", Pos: 244, Len: 8, Kind: Date},                                                                                 // 244-251 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 252, Len: 4, Filler: true},                                                                                     // 252-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                                                     // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.2.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.2.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Abweichende Vertragslaufzeit", Pos: 62, Len: 3, Kind: Numeric},                                   // 62-64 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 65, Len: 8, Kind: Date},                                               // 65-72 date DDMMYYYY, unknown parts as 00
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 73, Len: 12, Kind: Numeric, Decimals: 2},                // 73-84 number, 2 decimals
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 85, Len: 12, Kind: Numeric, Decimals: 2},              // 85-96 number, 2 decimals
				{Name: "Rentenzahlweise", Pos: 97, Len: 1, Table: "anlage-14"},                                           // 97 text, values in table anlage-14
				{Name: "Beitragsrückgewähr", Pos: 98, Len: 1, Table: "0220.010.2/2/16"},                                  // 98 text, values in table 0220.010.2/2/16
				{Name: "Mitzuversichernde Person", Pos: 99, Len: 30},                                                     // 99-128 text
				{Name: "Geburtsdatum der mitzuversichernden Person", Pos: 129, Len: 8, Kind: Date},                       // 129-136 date DDMMYYYY, unknown parts as 00
				{Name: "Geschlecht der mitzuversichernden Person", Pos: 137, Len: 1, Table: "0100/1/25"},                 // 137 text, values in table 0100/1/25
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 138, Len: 30},                                            // 138-167 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 168, Len: 8, Kind: Date},                                 // 168-175 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag in Währungseinheiten", Pos: 176, Len: 12, Kind: Numeric, Decimals: 2},        // 176-187 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 188, Len: 30},                                                           // 188-217 text
				{Name: "Dynamikbeginn", Pos: 218, Len: 8, Kind: Date},                                                    // 218-225 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 226, Len: 3, Kind: Numeric},                                  // 226-228 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 229, Len: 9, Kind: Numeric},         // 229-237 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 238, Len: 5, Kind: Numeric, Decimals: 2},                    // 238-242 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 243, Len: 5, Kind: Numeric, Decimals: 2}, // 243-247 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 248, Len: 5, Kind: Numeric, Decimals: 2}, // 248-252 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 253, Len: 1, Kind: Numeric},                       // 253 number, no decimals
				{Name: "Leerstellen", Pos: 254, Len: 2, Filler: true},                                                    // 254-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                    // 256 number, no decimals
			},
		},
		// Record type 0220, part 3, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.2.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "3", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.2.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                                         // 61 text
				{Name: "Leistung bei schwerer Erkrankung", Pos: 62, Len: 1, Table: "0052/1/18"},                                              // 62 text, values in table 0052/1/18
				{Name: "Versicherte Erkrankungen", Pos: 63, Len: 30, Table: "0220.010.13/2/26"},                                              // 63-92 text, values in table 0220.010.13/2/26
				{Name: "Leistungsbeginn ab", Pos: 93, Len: 4},                                                                                // 93-96 text
				{Name: "Jahresrente in Währungseinheiten zum Beginn der Abrufphase", Pos: 97, Len: 14, Kind: Numeric, Decimals: 2},           // 97-110 number, 2 decimals
				{Name: "Kapitalzahlungssumme in Währungseinheiten zum Beginn der Abrufphase", Pos: 111, Len: 14, Kind: Numeric, Decimals: 2}, // 111-124 number, 2 decimals
				{Name: "Teilkapitalisierung", Pos: 125, Len: 1, Table: "0052/1/18"},                                                          // 125 text, values in table 0052/1/18
				{Name: "Todesfallleistung in Währungseinheiten", Pos: 126, Len: 14, Kind: Numeric, Decimals: 2},                              // 126-139 number, 2 decimals
				{Name: "Eingerechnete Zulage", Pos: 140, Len: 14, Kind: Numeric, Decimals: 2},                                                // 140-153 number, 2 decimals
				{Name: "Einrechnungsjahr", Pos: 154, Len: 4, Kind: Numeric},                                                                  // 154-157 number, no decimals
				// Supplement S8 at position 158 (release 2015): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Jahresrente inkl. Gewinnbeteiligung in WE", Pos: 158, Len: 14, Kind: Numeric, Decimals: 2}, // 158-171 number, 2 decimals
				// Supplement S8 at position 172 (release 2015): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Kapitalzahlungssumme inkl. Gewinnbeteiligung in WE", Pos: 172, Len: 14, Kind: Numeric, Decimals: 2}, // 172-185 number, 2 decimals
				{Name: "Termin der Berechnung", Pos: 186, Len: 6, Kind: Numeric},                                            // 186-191 number, no decimals
				// Supplement S8 at position 192 (release 2015): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Altersvorsorgevermögen", Pos: 192, Len: 14, Kind: Numeric, Decimals: 2}, // 192-205 number, 2 decimals
				{Name: "Dauerzulagenantrag", Pos: 206, Len: 1, Table: "0052/1/18"},              // 206 text, values in table 0052/1/18
				{Name: "Anzahl der Kinder", Pos: 207, Len: 2, Kind: Numeric},                    // 207-208 number, no decimals
				{Name: "Leerstellen", Pos: 209, Len: 47, Filler: true},                          // 209-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                           // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.2.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.2.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                         // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                           // 62-63 text
				{Name: "Bezugsberechtigt im Erlebensfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Erlebensfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Erlebensfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Erlebensfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Bezugsberechtigt im Todesfall", Pos: 101, Len: 1, Table: "0220.010.13/6/16"},         // 101 text, values in table 0220.010.13/6/16
				{Name: "Sonstiger Bezugsberechtigter im Todesfall", Pos: 102, Len: 30},                       // 102-131 text
				{Name: "Bezugsrechtanteil im Todesfall", Pos: 132, Len: 5, Kind: Numeric, Decimals: 2},       // 132-136 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Todesfall", Pos: 137, Len: 1, Table: "0052/1/18"},    // 137 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 138, Len: 118, Filler: true},                                      // 138-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                        // 256 number, no decimals
			},
		},
		// Record type 0220, part 7, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.2.7.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "7", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.2.7.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                    // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                    // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                      // 62-63 text
				{Name: "Nächste Auszahlungssumme in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric}, // 64-72 number, no decimals
				{Name: "Nächster Auszahlungstermin", Pos: 73, Len: 8, Kind: Date},                       // 73-80 date DDMMYYYY, unknown parts as 00
				{Name: "Auszahlungsweise", Pos: 81, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},   // 81-83 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Anzahl der Auszahlungen", Pos: 84, Len: 2, Kind: Numeric},                       // 84-85 number, no decimals
				{Name: "Leerstellen", Pos: 86, Len: 170, Filler: true},                                  // 86-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                   // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.2.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.2.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                              // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                              // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                                // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric},                           // 64-72 number, no decimals
				{Name: "Änderung der Todesfallleistung", Pos: 73, Len: 1, Table: "0220.010.13/8/13"},                              // 73 text, values in table 0220.010.13/8/13
				{Name: "Abstand der Todesfalländerungstermine", Pos: 74, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},        // 74-76 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Todesfalländerungs-Prozentsatz", Pos: 77, Len: 5, Kind: Numeric, Decimals: 2},                             // 77-81 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 82, Len: 9, Kind: Numeric},                   // 82-90 number, no decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 91, Len: 9, Kind: Numeric},                               // 91-99 number, no decimals
				{Name: "Beginndatum der nächsten Todesfall VS", Pos: 100, Len: 8, Kind: Date},                                     // 100-107 date DDMMYYYY, unknown parts as 00
				{Name: "Anfängliche Jahresrente in Währungseinheiten", Pos: 108, Len: 12, Kind: Numeric, Decimals: 2},             // 108-119 number, 2 decimals
				{Name: "Änderung der Jahresrente", Pos: 120, Len: 1, Table: "0220.010.2/8/20"},                                    // 120 text, values in table 0220.010.2/8/20
				{Name: "Abstand der Jahresrentenänderungstermine", Pos: 121, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},    // 121-123 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Jahresrentenänderungs-Prozentsatz", Pos: 124, Len: 5, Kind: Numeric, Decimals: 2},                         // 124-128 number, 2 decimals
				{Name: "Absolute Jahresrentenänderungssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Nächste Jahresrente in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2},                 // 141-152 number, 2 decimals
				{Name: "Beginndatum der nächsten Jahresrente", Pos: 153, Len: 8, Kind: Date},                                      // 153-160 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 161, Len: 95, Filler: true},                                                            // 161-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                             // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.2.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.2.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ürsprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.48.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.48.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"4", "8"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 4, 8 of this field (subtype 48 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                            // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                            // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                                                   // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                                                   // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                                                 // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                                      // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                                               // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag BU in Währungseinheiten", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},                         // 90-101 number, 2 decimals
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 102, Len: 12, Kind: Numeric, Decimals: 2},                      // 102-113 number, 2 decimals
				{Name: "Status", Pos: 114, Len: 1, Table: "anlage-24"},                                                          // 114 text, values in table anlage-24
				{Name: "Gewinnverwendungsart", Pos: 115, Len: 1, Table: "anlage-71"},                                            // 115 text, values in table anlage-71
				{Name: "Risikoeinschränkung", Pos: 116, Len: 1, Table: "0052/1/18"},                                             // 116 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 117, Len: 1, Table: "0220.010.48/1/21"},                                          // 117 text, values in table 0220.010.48/1/21
				{Name: "Dynamik %-Satz", Pos: 118, Len: 5, Kind: Numeric, Decimals: 2},                                          // 118-122 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 123, Len: 1, Table: "0210.684/1/14"},                                      // 123 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 124, Len: 1, Table: "anlage-72"},                                            // 124 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 125, Len: 8, Kind: Date},                                                             // 125-132 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 133, Len: 8, Kind: Date},                                     // 133-140 date DDMMYYYY, unknown parts as 00
				{Name: "Jahresrente in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2},                       // 141-152 number, 2 decimals
				{Name: "Endalter", Pos: 153, Len: 3, Kind: Numeric},                                                             // 153-155 number, no decimals
				{Name: "Eintrittsalter", Pos: 156, Len: 2, Kind: Numeric},                                                       // 156-157 number, no decimals
				{Name: "Einschluss %-Satz", Pos: 158, Len: 5, Kind: Numeric, Decimals: 2},                                       // 158-162 number, 2 decimals
				{Name: "Zwang zur BUZ", Pos: 163, Len: 1, Table: "0052/1/18"},                                                   // 163 text, values in table 0052/1/18
				{Name: "Leistungsdauer", Pos: 164, Len: 4, Kind: Numeric},                                                       // 164-167 number, no decimals
				{Name: "BUZ Verwendungsart", Pos: 168, Len: 1, Table: "0220.010.48/1/33"},                                       // 168 text, values in table 0220.010.48/1/33
				{Name: "Rente incl. Überschussbeteiligung in Währungseinheiten", Pos: 169, Len: 12, Kind: Numeric, Decimals: 2}, // 169-180 number, 2 decimals
				{Name: "BUZ Leistung von", Pos: 181, Len: 8, Kind: Date},                                                        // 181-188 date DDMMYYYY, unknown parts as 00
				{Name: "BUZ Leistung bis", Pos: 189, Len: 8, Kind: Date},                                                        // 189-196 date DDMMYYYY, unknown parts as 00
				{Name: "BUZ Prozent-Satz", Pos: 197, Len: 5, Kind: Numeric, Decimals: 2},                                        // 197-201 number, 2 decimals
				{Name: "Abweichende Vertragslaufzeit", Pos: 202, Len: 3, Kind: Numeric},                                         // 202-204 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 205, Len: 8, Kind: Date},                                                     // 205-212 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 213, Len: 12, Kind: Numeric, Decimals: 2},                    // 213-224 number, 2 decimals
				{Name: "Karenzzeit", Pos: 225, Len: 2, Kind: Numeric},                                                           // 225-226 number, no decimals
				{Name: "Abweichende Leistungsdauer", Pos: 227, Len: 2, Kind: Numeric},                                           // 227-228 number, no decimals
				// Supplement S8 at position 229 (release 2015): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Garantierter Steigerungssatz bei BU", Pos: 229, Len: 5, Kind: Numeric, Decimals: 2}, // 229-233 number, 2 decimals
				// Supplement S8 at position 234 (release 2015): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Steigerungssatz für BU-Rente", Pos: 234, Len: 5, Kind: Numeric, Decimals: 2}, // 234-238 number, 2 decimals
				{Name: "Leerstellen", Pos: 239, Len: 17, Filler: true},                               // 239-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.48.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.48.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"4", "8"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 4, 8 of this field (subtype 48 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Tarifbezeichnung", Pos: 62, Len: 30},                                                             // 62-91 text
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 92, Len: 30},                                             // 92-121 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 122, Len: 8, Kind: Date},                                 // 122-129 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag", Pos: 130, Len: 12, Kind: Numeric, Decimals: 2},                             // 130-141 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 142, Len: 30},                                                           // 142-171 text
				{Name: "Dynamikbeginn", Pos: 172, Len: 8, Kind: Date},                                                    // 172-179 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 180, Len: 3, Kind: Numeric},                                  // 180-182 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 183, Len: 9, Kind: Numeric},         // 183-191 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 192, Len: 5, Kind: Numeric, Decimals: 2},                    // 192-196 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 197, Len: 5, Kind: Numeric, Decimals: 2}, // 197-201 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 202, Len: 5, Kind: Numeric, Decimals: 2}, // 202-206 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 207, Len: 1, Kind: Numeric},                       // 207 number, no decimals
				{Name: "Leerstellen", Pos: 208, Len: 48, Filler: true},                                                   // 208-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                    // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.48.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.48.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"4", "8"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 4, 8 of this field (subtype 48 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                          // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                          // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                            // 62-63 text
				{Name: "Bezugsberechtigt im Leistungsfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Leistungsfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Leistungsfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Leistungsfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 101, Len: 155, Filler: true},                                       // 101-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                         // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.48.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.48.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"4", "8"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 4, 8 of this field (subtype 48 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Anfängliche Jahresrente in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},             // 64-75 number, 2 decimals
				{Name: "Änderung der Jahresrente", Pos: 76, Len: 1, Table: "0220.010.2/8/20"},                                    // 76 text, values in table 0220.010.2/8/20
				{Name: "Abstand der Jahresrentenänderungstermine", Pos: 77, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},    // 77-79 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Jahresrentenänderungs-Prozentsatz", Pos: 80, Len: 5, Kind: Numeric, Decimals: 2},                         // 80-84 number, 2 decimals
				{Name: "Absolute Jahresrentenänderungssumme in Währungseinheiten", Pos: 85, Len: 12, Kind: Numeric, Decimals: 2}, // 85-96 number, 2 decimals
				{Name: "Nächste Jahresrente in Währungseinheiten", Pos: 97, Len: 12, Kind: Numeric, Decimals: 2},                 // 97-108 number, 2 decimals
				{Name: "Beginndatum der nächsten Jahresrente", Pos: 109, Len: 8, Kind: Date},                                     // 109-116 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 117, Len: 139, Filler: true},                                                          // 117-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.48.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.48.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"4", "8"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 4, 8 of this field (subtype 48 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ürsprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.5.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.5.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                           // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                           // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                                                  // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                                                  // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                                                // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                                     // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                                              // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},                                                // 90-101 number, 2 decimals
				{Name: "Versicherungssumme in Währungseinheiten", Pos: 102, Len: 9, Kind: Numeric},                             // 102-110 number, no decimals
				{Name: "fallende Summe", Pos: 111, Len: 1, Table: "0220.010.5/1/18"},                                           // 111 text, values in table 0220.010.5/1/18
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 112, Len: 12, Kind: Numeric, Decimals: 2},                     // 112-123 number, 2 decimals
				{Name: "Status", Pos: 124, Len: 1, Table: "anlage-24"},                                                         // 124 text, values in table anlage-24
				{Name: "Gewinnverwendungsart", Pos: 125, Len: 1, Table: "anlage-71"},                                           // 125 text, values in table anlage-71
				{Name: "Risikoeinschränkung", Pos: 126, Len: 1, Table: "0052/1/18"},                                            // 126 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 127, Len: 1, Table: "0052/1/18"},                                                // 127 text, values in table 0052/1/18
				{Name: "Dynamik %-Satz", Pos: 128, Len: 5, Kind: Numeric, Decimals: 2},                                         // 128-132 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 133, Len: 1, Table: "0210.684/1/14"},                                     // 133 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 134, Len: 1, Table: "anlage-72"},                                           // 134 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 135, Len: 8, Kind: Date},                                                            // 135-142 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 143, Len: 8, Kind: Date},                                    // 143-150 date DDMMYYYY, unknown parts as 00
				{Name: "Jahresrente in Währungseinheiten", Pos: 151, Len: 12, Kind: Numeric, Decimals: 2},                      // 151-162 number, 2 decimals
				{Name: "Endalter", Pos: 163, Len: 3, Kind: Numeric},                                                            // 163-165 number, no decimals
				{Name: "Eintrittsalter", Pos: 166, Len: 2, Kind: Numeric},                                                      // 166-167 number, no decimals
				{Name: "Rente incl. Überschussanrechnung in Währungseinheiten", Pos: 168, Len: 12, Kind: Numeric, Decimals: 2}, // 168-179 number, 2 decimals
				{Name: "Umtauschrecht", Pos: 180, Len: 1, Table: "0052/1/18"},                                                  // 180 text, values in table 0052/1/18
				{Name: "Abweichende Vertragslaufzeit", Pos: 181, Len: 3, Kind: Numeric},                                        // 181-183 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 184, Len: 8, Kind: Date},                                                    // 184-191 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 192, Len: 12, Kind: Numeric, Decimals: 2},                   // 192-203 number, 2 decimals
				{Name: "Leerstellen", Pos: 204, Len: 52, Filler: true},                                                         // 204-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                          // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.5.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.5.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Tarifbezeichnung", Pos: 62, Len: 30},                                                             // 62-91 text
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 92, Len: 30},                                             // 92-121 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 122, Len: 8, Kind: Date},                                 // 122-129 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag", Pos: 130, Len: 12, Kind: Numeric, Decimals: 2},                             // 130-141 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 142, Len: 30},                                                           // 142-171 text
				{Name: "Dynamikbeginn", Pos: 172, Len: 8, Kind: Date},                                                    // 172-179 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 180, Len: 3, Kind: Numeric},                                  // 180-182 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 183, Len: 9, Kind: Numeric},         // 183-191 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 192, Len: 5, Kind: Numeric, Decimals: 2},                    // 192-196 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 197, Len: 5, Kind: Numeric, Decimals: 2}, // 197-201 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 202, Len: 5, Kind: Numeric, Decimals: 2}, // 202-206 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 207, Len: 1, Kind: Numeric},                       // 207 number, no decimals
				{Name: "Leerstellen", Pos: 208, Len: 48, Filler: true},                                                   // 208-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                    // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.5.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.5.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                      // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                      // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                        // 62-63 text
				{Name: "Bezugsberechtigt im Todesfall", Pos: 64, Len: 1, Table: "0220.010.13/6/16"},       // 64 text, values in table 0220.010.13/6/16
				{Name: "Sonstiger Bezugsberechtigter im Todesfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Todesfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Todesfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 101, Len: 155, Filler: true},                                   // 101-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                     // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.5.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.5.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                       // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                       // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                         // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric},                    // 64-72 number, no decimals
				{Name: "Änderung der Todesfallleistung", Pos: 73, Len: 1, Table: "0220.010.13/8/13"},                       // 73 text, values in table 0220.010.13/8/13
				{Name: "Abstand der Todesfalländerungstermine", Pos: 74, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"}, // 74-76 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Todesfalländerungs-Prozentsatz", Pos: 77, Len: 5, Kind: Numeric, Decimals: 2},                      // 77-81 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 82, Len: 9, Kind: Numeric},            // 82-90 number, no decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 91, Len: 9, Kind: Numeric},                        // 91-99 number, no decimals
				{Name: "Beginndatum der nächsten Todesfall VS", Pos: 100, Len: 8, Kind: Date},                              // 100-107 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 108, Len: 148, Filler: true},                                                    // 108-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                      // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.5.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.5.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ürsprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.6.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.6.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                       // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                       // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                              // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                              // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                            // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                 // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                          // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag Promille", Pos: 90, Len: 6, Kind: Numeric, Decimals: 2},                    // 90-95 number, 2 decimals
				{Name: "Unfallsumme in Währungseinheiten", Pos: 96, Len: 9, Kind: Numeric},                 // 96-104 number, no decimals
				{Name: "Status", Pos: 105, Len: 1, Table: "anlage-24"},                                     // 105 text, values in table anlage-24
				{Name: "Dynamik %-Satz", Pos: 106, Len: 5, Kind: Numeric, Decimals: 2},                     // 106-110 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 111, Len: 1, Table: "0210.684/1/14"},                 // 111 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 112, Len: 1, Table: "anlage-72"},                       // 112 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 113, Len: 8, Kind: Date},                                        // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 121, Len: 8, Kind: Date},                // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Endalter", Pos: 129, Len: 3, Kind: Numeric},                                        // 129-131 number, no decimals
				{Name: "Eintrittsalter", Pos: 132, Len: 2, Kind: Numeric},                                  // 132-133 number, no decimals
				{Name: "Einschluss %-Satz", Pos: 134, Len: 5, Kind: Numeric, Decimals: 2},                  // 134-138 number, 2 decimals
				{Name: "Beitrag in Währungseinheiten", Pos: 139, Len: 12, Kind: Numeric, Decimals: 2},      // 139-150 number, 2 decimals
				{Name: "Abweichende Vertragslaufzeit", Pos: 151, Len: 3, Kind: Numeric},                    // 151-153 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 154, Len: 8, Kind: Date},                                // 154-161 date DDMMYYYY, unknown parts as 00
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 162, Len: 12, Kind: Numeric, Decimals: 2}, // 162-173 number, 2 decimals
				{Name: "Risikozuschlag", Pos: 174, Len: 12, Kind: Numeric, Decimals: 2},                    // 174-185 number, 2 decimals
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                     // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                      // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.6.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.6.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Tarifbezeichnung", Pos: 62, Len: 30},                                                             // 62-91 text
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 92, Len: 30},                                             // 92-121 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 122, Len: 8, Kind: Date},                                 // 122-129 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag", Pos: 130, Len: 12, Kind: Numeric, Decimals: 2},                             // 130-141 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 142, Len: 30},                                                           // 142-171 text
				{Name: "Dynamikbeginn", Pos: 172, Len: 8, Kind: Date},                                                    // 172-179 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 180, Len: 3, Kind: Numeric},                                  // 180-182 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 183, Len: 9, Kind: Numeric},         // 183-191 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 192, Len: 5, Kind: Numeric, Decimals: 2},                    // 192-196 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 197, Len: 5, Kind: Numeric, Decimals: 2}, // 197-201 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 202, Len: 5, Kind: Numeric, Decimals: 2}, // 202-206 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 207, Len: 1, Kind: Numeric},                       // 207 number, no decimals
				{Name: "Leerstellen", Pos: 208, Len: 48, Filler: true},                                                   // 208-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                    // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.6.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.6.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                          // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                          // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                            // 62-63 text
				{Name: "Bezugsberechtigt im Leistungsfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Leistungsfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Leistungsfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Leistungsfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 101, Len: 155, Filler: true},                                       // 101-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                         // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.6.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.6.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                    // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                    // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                      // 62-63 text
				{Name: "Anfängliche Unfallsumme", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},                         // 64-75 number, 2 decimals
				{Name: "Änderung der Unfallleistung", Pos: 76, Len: 1, Table: "0220.010.6/8/13"},                        // 76 text, values in table 0220.010.6/8/13
				{Name: "Abstand der Unfalländerungstermine", Pos: 77, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"}, // 77-79 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Unfalländerungs-Prozentsatz", Pos: 80, Len: 5, Kind: Numeric, Decimals: 2},                      // 80-84 number, 2 decimals
				// Supplement S8 at position 85 (release 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Absolute Unfalländerungssumme in Währungseinheiten", Pos: 85, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 85-93 number, decimal places not stated
				// Supplement S8 at position 94 (release 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Nächste Unfallsumme in Währungseinheiten", Pos: 94, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 94-102 number, decimal places not stated
				{Name: "Beginndatum der nächsten Unfallsumme", Pos: 103, Len: 8, Kind: Date},                               // 103-110 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 111, Len: 145, Filler: true},                                                    // 111-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                      // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.6.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.6.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ursprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.7.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.7.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                        // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                        // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                               // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                               // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                             // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                  // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                           // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag in Währungseinheiten", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},        // 90-101 number, 2 decimals
				{Name: "Beitragssumme in Währungseinheiten", Pos: 102, Len: 9, Kind: Numeric},               // 102-110 number, no decimals
				{Name: "Todesfall VS in Währungseinheiten", Pos: 111, Len: 9, Kind: Numeric},                // 111-119 number, no decimals
				{Name: "fallende VS", Pos: 120, Len: 1, Table: "0052/1/18"},                                 // 120 text, values in table 0052/1/18
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 121, Len: 12, Kind: Numeric, Decimals: 2},  // 121-132 number, 2 decimals
				{Name: "Erlebensfall VS II in Währungseinheiten", Pos: 133, Len: 9, Kind: Numeric},          // 133-141 number, no decimals
				{Name: "Tarifbezeichnung", Pos: 142, Len: 20},                                               // 142-161 text
				{Name: "Status", Pos: 162, Len: 1, Table: "anlage-24"},                                      // 162 text, values in table anlage-24
				{Name: "Beitragsfreie Beitragssumme in Währungseinheiten", Pos: 163, Len: 9, Kind: Numeric}, // 163-171 number, no decimals
				{Name: "Beitragsfreie Todesfall VS in Währungseinheiten", Pos: 172, Len: 9, Kind: Numeric},  // 172-180 number, no decimals
				{Name: "Laufzeitverkürzung", Pos: 181, Len: 1, Table: "0052/1/18"},                          // 181 text, values in table 0052/1/18
				{Name: "Gewinnverwendungsart", Pos: 182, Len: 1, Table: "anlage-71"},                        // 182 text, values in table anlage-71
				{Name: "Überschuss gültig ab", Pos: 183, Len: 8, Kind: Date},                                // 183-190 date DDMMYYYY, unknown parts as 00
				{Name: "Risikoeinschränkung", Pos: 191, Len: 1, Table: "0052/1/18"},                         // 191 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 192, Len: 1, Table: "0052/1/18"},                             // 192 text, values in table 0052/1/18
				{Name: "Dynamik %-Satz", Pos: 193, Len: 5, Kind: Numeric, Decimals: 2},                      // 193-197 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 198, Len: 1, Table: "0210.684/1/14"},                  // 198 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 199, Len: 1, Table: "anlage-72"},                        // 199 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 200, Len: 8, Kind: Date},                                         // 200-207 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 208, Len: 8, Kind: Date},                 // 208-215 date DDMMYYYY, unknown parts as 00
				{Name: "Endalter", Pos: 216, Len: 3, Kind: Numeric},                                         // 216-218 number, no decimals
				{Name: "Eintrittsalter", Pos: 219, Len: 2, Kind: Numeric},                                   // 219-220 number, no decimals
				{Name: "Vertrag mit Zuwachsgarantie", Pos: 221, Len: 1, Table: "0052/1/18"},                 // 221 text, values in table 0052/1/18
				{Name: "Rückkaufswert in Währungseinheiten", Pos: 222, Len: 9, Kind: Numeric},               // 222-230 number, no decimals
				{Name: "Rückkaufswert gültig ab", Pos: 231, Len: 6, Kind: Numeric},                          // 231-236 number, no decimals
				{Name: "Todesfall-Leistung in %", Pos: 237, Len: 5, Kind: Numeric, Decimals: 2},             // 237-241 number, 2 decimals
				{Name: "Umtauschrecht", Pos: 242, Len: 1, Table: "0052/1/18"},                               // 242 text, values in table 0052/1/18
				{Name: "Sparvorgang", Pos: 243, Len: 1, Table: "0220.010.13/1/43"},                          // 243 text, values in table 0220.010.13/1/43
				{Name: "gestundet / ausgesetzt bis", Pos: 244, Len: 8, Kind: Date},                          // 244-251 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 252, Len: 4, Filler: true},                                       // 252-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                       // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.7.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.7.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Abweichende Vertragslaufzeit", Pos: 62, Len: 3, Kind: Numeric},                                   // 62-64 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 65, Len: 8, Kind: Date},                                               // 65-72 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 73, Len: 12, Kind: Numeric, Decimals: 2},              // 73-84 number, 2 decimals
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 85, Len: 30},                                             // 85-114 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 115, Len: 8, Kind: Date},                                 // 115-122 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag in Währungseinheiten", Pos: 123, Len: 12, Kind: Numeric, Decimals: 2},        // 123-134 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 135, Len: 30},                                                           // 135-164 text
				{Name: "Dynamikbeginn", Pos: 165, Len: 8, Kind: Date},                                                    // 165-172 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 173, Len: 3, Kind: Numeric},                                  // 173-175 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 176, Len: 9, Kind: Numeric},         // 176-184 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 185, Len: 5, Kind: Numeric, Decimals: 2},                    // 185-189 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 190, Len: 5, Kind: Numeric, Decimals: 2}, // 190-194 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 195, Len: 5, Kind: Numeric, Decimals: 2}, // 195-199 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 200, Len: 1, Kind: Numeric},                       // 200 number, no decimals
				{Name: "Leistung bei schwerer Erkrankung", Pos: 201, Len: 1, Table: "0052/1/18"},                         // 201 text, values in table 0052/1/18
				{Name: "Versicherte Erkrankungen", Pos: 202, Len: 30, Table: "0220.010.13/2/26"},                         // 202-231 text, values in table 0220.010.13/2/26
				{Name: "Leistungsbeginn ab", Pos: 232, Len: 4},                                                           // 232-235 text
				{Name: "Beginn Abrufphase", Pos: 236, Len: 8, Kind: Date},                                                // 236-243 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 244, Len: 12, Filler: true},                                                   // 244-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                   // 256 text
			},
		},
		// Record type 0220, part 3, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.7.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "3", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.7.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                         // 61 text
				{Name: "Anlagestrategie", Pos: 62, Len: 30},                                                  // 62-91 text
				{Name: "Erlebensfall VS in Währungseinheiten", Pos: 92, Len: 14, Kind: Numeric, Decimals: 2}, // 92-105 number, 2 decimals
				{Name: "Leerstellen", Pos: 106, Len: 150, Filler: true},                                      // 106-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                        // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.7.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.7.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                         // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                           // 62-63 text
				{Name: "Bezugsberechtigt im Erlebensfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Erlebensfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Erlebensfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Erlebensfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Bezugsberechtigt im Todesfall", Pos: 101, Len: 1, Table: "0220.010.13/6/16"},         // 101 text, values in table 0220.010.13/6/16
				{Name: "Sonstiger Bezugsberechtigter im Todesfall", Pos: 102, Len: 30},                       // 102-131 text
				{Name: "Bezugsrechtanteil im Todesfall", Pos: 132, Len: 5, Kind: Numeric, Decimals: 2},       // 132-136 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Todesfall", Pos: 137, Len: 1, Table: "0052/1/18"},    // 137 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 138, Len: 118, Filler: true},                                      // 138-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                        // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.7.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.7.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                       // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                       // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                         // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric},                    // 64-72 number, no decimals
				{Name: "Änderung der Todesfallleistung", Pos: 73, Len: 1, Table: "0220.010.13/8/13"},                       // 73 text, values in table 0220.010.13/8/13
				{Name: "Abstand der Todesfalländerungstermine", Pos: 74, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"}, // 74-76 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Todesfalländerungs-Prozentsatz", Pos: 77, Len: 5, Kind: Numeric, Decimals: 2},                      // 77-81 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 82, Len: 9, Kind: Numeric},            // 82-90 number, no decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 91, Len: 9, Kind: Numeric},                        // 91-99 number, no decimals
				{Name: "Beginndatum der nächsten Todesfall VS", Pos: 100, Len: 8, Kind: Date},                              // 100-107 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 108 (release 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Anfängliche Beitragssumme in Währungseinheiten", Pos: 108, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 108-116 number, decimal places not stated
				{Name: "Änderung der Beitragssumme", Pos: 117, Len: 1, Table: "0220.010.7/8/20"},                                  // 117 text, values in table 0220.010.7/8/20
				{Name: "Abstand der Beitragssummenänderungstermine", Pos: 118, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},  // 118-120 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Beitragssummenänderungs-Prozentsatz", Pos: 121, Len: 5, Kind: Numeric, Decimals: 2},                       // 121-125 number, 2 decimals
				// Supplement S8 at position 126 (release 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Absolute Beitragssummenänderungssumme in Währungseinheiten", Pos: 126, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 126-134 number, decimal places not stated
				// Supplement S8 at position 135 (release 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Nächste Beitragssumme in Währungseinheiten", Pos: 135, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 135-143 number, decimal places not stated
				{Name: "Beginndatum der nächsten Beitragssumme", Pos: 144, Len: 8, Kind: Date},                                // 144-151 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 152, Len: 104, Filler: true},                                                       // 152-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                         // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.7.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.7.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ürsprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.9.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.9.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                                                      // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                                                      // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                                                                             // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                                                                             // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                                                                           // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                                                                // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                                                                         // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},                                                                           // 90-101 number, 2 decimals
				{Name: "Tarifbezeichnung", Pos: 102, Len: 20},                                                                                             // 102-121 text
				{Name: "Status", Pos: 122, Len: 1, Table: "anlage-24"},                                                                                    // 122 text, values in table anlage-24
				{Name: "Gewinnverwendungsart", Pos: 123, Len: 1, Table: "anlage-71"},                                                                      // 123 text, values in table anlage-71
				{Name: "Überschuss gültig ab", Pos: 124, Len: 8, Kind: Date},                                                                              // 124-131 date DDMMYYYY, unknown parts as 00
				{Name: "Risikoeinschränkung", Pos: 132, Len: 1, Table: "0052/1/18"},                                                                       // 132 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 133, Len: 1, Table: "0052/1/18"},                                                                           // 133 text, values in table 0052/1/18
				{Name: "Dynamik %-Satz", Pos: 134, Len: 5, Kind: Numeric, Decimals: 2},                                                                    // 134-138 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 139, Len: 1, Table: "0210.684/1/14"},                                                                // 139 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 140, Len: 1, Table: "anlage-72"},                                                                      // 140 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 141, Len: 8, Kind: Date},                                                                                       // 141-148 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 149, Len: 8, Kind: Date},                                                               // 149-156 date DDMMYYYY, unknown parts as 00
				{Name: "Rückkaufswert in Währungseinheiten", Pos: 157, Len: 12, Kind: Numeric, Decimals: 2},                                               // 157-168 number, 2 decimals
				{Name: "Rückkaufswert gültig ab", Pos: 169, Len: 6, Kind: Numeric},                                                                        // 169-174 number, no decimals
				{Name: "Guthaben Divid. Ansammlung in Währungseinheiten", Pos: 175, Len: 12, Kind: Numeric, Decimals: 2},                                  // 175-186 number, 2 decimals
				{Name: "Beginn der Rentenzahlung", Pos: 187, Len: 8, Kind: Date},                                                                          // 187-194 date DDMMYYYY, unknown parts as 00
				{Name: "Mindestlaufzeit", Pos: 195, Len: 2, Kind: Numeric},                                                                                // 195-196 number, no decimals
				{Name: "Rückgewähr bei Tod", Pos: 197, Len: 1, Table: "0052/1/18"},                                                                        // 197 text, values in table 0052/1/18
				{Name: "Jahresrente in Währungseinheiten", Pos: 198, Len: 12, Kind: Numeric, Decimals: 2},                                                 // 198-209 number, 2 decimals
				{Name: "Kapitalzahlungssumme in Währungseinheiten", Pos: 210, Len: 12, Kind: Numeric, Decimals: 2},                                        // 210-221 number, 2 decimals
				{Name: "Witwen-/Witwerrente %", Pos: 222, Len: 5, Kind: Numeric, Decimals: 2},                                                             // 222-226 number, 2 decimals
				{Name: "technische Witwe/Witwer % (im Rahmen einer Gesellschafter/Gesschäftsführer-Vers.)", Pos: 227, Len: 5, Kind: Numeric, Decimals: 2}, // 227-231 number, 2 decimals
				{Name: "Waisenrente %", Pos: 232, Len: 5, Kind: Numeric, Decimals: 2},                                                                     // 232-236 number, 2 decimals
				{Name: "technische Waise % (im Rahmen einer Gesellschafter/Gesschäftsführer-Vers.)", Pos: 237, Len: 5, Kind: Numeric, Decimals: 2},        // 237-241 number, 2 decimals
				{Name: "Schlussalter des Waisen", Pos: 242, Len: 2, Kind: Numeric},                                                                        // 242-243 number, no decimals
				{Name: "Auslösung der Leistung", Pos: 244, Len: 1, Table: "0220.010.2/1/41"},                                                              // 244 text, values in table 0220.010.2/1/41
				{Name: "Zahlung der Witwen-/Witwerrente bis", Pos: 245, Len: 1, Table: "0220.010.2/1/42"},                                                 // 245 text, values in table 0220.010.2/1/42
				{Name: "Endalter", Pos: 246, Len: 3, Kind: Numeric},                                                                                       // 246-248 number, no decimals
				{Name: "Eintrittsalter", Pos: 249, Len: 2, Kind: Numeric},                                                                                 // 249-250 number, no decimals
				{Name: "Umtauschrecht", Pos: 251, Len: 1, Table: "0052/1/18"},                                                                             // 251 text, values in table 0052/1/18
				{Name: "Stundung", Pos: 252, Len: 1, Table: "0052/1/18"},                                                                                  // 252 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 253, Len: 3, Filler: true},                                                                                     // 253-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                                                     // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.9.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.9.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                           // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                           // 61 text
				{Name: "Abweichende Vertragslaufzeit", Pos: 62, Len: 3, Kind: Numeric},                                         // 62-64 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 65, Len: 8, Kind: Date},                                                     // 65-72 date DDMMYYYY, unknown parts as 00
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 73, Len: 12, Kind: Numeric, Decimals: 2},                      // 73-84 number, 2 decimals
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 85, Len: 12, Kind: Numeric, Decimals: 2},                    // 85-96 number, 2 decimals
				{Name: "Rentenzahlweise", Pos: 97, Len: 1, Table: "anlage-14"},                                                 // 97 text, values in table anlage-14
				{Name: "Beitragsrückgewähr", Pos: 98, Len: 1, Table: "0220.010.2/2/16"},                                        // 98 text, values in table 0220.010.2/2/16
				{Name: "Mitzuversichernde Person", Pos: 99, Len: 30},                                                           // 99-128 text
				{Name: "Geburtsdatum der mitzuversichernden Person", Pos: 129, Len: 8, Kind: Date},                             // 129-136 date DDMMYYYY, unknown parts as 00
				{Name: "Geschlecht der mitzuversichernden Person", Pos: 137, Len: 1, Table: "0100/1/25"},                       // 137 text, values in table 0100/1/25
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 138, Len: 30},                                                  // 138-167 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 168, Len: 8, Kind: Date},                                       // 168-175 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag in Währungseinheiten", Pos: 176, Len: 12, Kind: Numeric, Decimals: 2},              // 176-187 number, 2 decimals
				{Name: "Dynamikbeginn", Pos: 188, Len: 8, Kind: Date},                                                          // 188-195 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 196, Len: 3, Kind: Numeric},                                        // 196-198 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 199, Len: 12, Kind: Numeric, Decimals: 2}, // 199-210 number, 2 decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 211, Len: 5, Kind: Numeric, Decimals: 2},                          // 211-215 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 216, Len: 5, Kind: Numeric, Decimals: 2},       // 216-220 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 221, Len: 5, Kind: Numeric, Decimals: 2},       // 221-225 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 226, Len: 1, Kind: Numeric},                             // 226 number, no decimals
				{Name: "Beginn Abrufphase", Pos: 227, Len: 8, Kind: Date},                                                      // 227-234 date DDMMYYYY, unknown parts as 00
				{Name: "Jahresrente in Währungseinheiten", Pos: 235, Len: 14, Kind: Numeric, Decimals: 2},                      // 235-248 number, 2 decimals
				{Name: "Leerstellen", Pos: 249, Len: 7, Filler: true},                                                          // 249-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                          // 256 number, no decimals
			},
		},
		// Record type 0220, part 3, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.9.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "3", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.9.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                                         // 61 text
				{Name: "Vertragsbedingung", Pos: 62, Len: 30},                                                                                // 62-91 text
				{Name: "Leistung bei schwerer Erkrankung", Pos: 92, Len: 1, Table: "0052/1/18"},                                              // 92 text, values in table 0052/1/18
				{Name: "Versicherte Erkrankungen", Pos: 93, Len: 30, Table: "0220.010.13/2/26"},                                              // 93-122 text, values in table 0220.010.13/2/26
				{Name: "Leistungsbeginn ab", Pos: 123, Len: 4},                                                                               // 123-126 text
				{Name: "Kapitalzahlungssumme in Währungseinheiten zum Beginn der Abrufphase", Pos: 127, Len: 14, Kind: Numeric, Decimals: 2}, // 127-140 number, 2 decimals
				{Name: "Garantierte Fondsjahresrente zum Ablauf (inkl. Abrufphase)", Pos: 141, Len: 14, Kind: Numeric, Decimals: 2},          // 141-154 number, 2 decimals
				{Name: "Garantierte Fondsjahresrente zum Beginn der Abrufphase", Pos: 155, Len: 14, Kind: Numeric, Decimals: 2},              // 155-168 number, 2 decimals
				{Name: "Aktuelle Fondsjahresrente zum Ablauf (inkl. Abrufphase)", Pos: 169, Len: 14, Kind: Numeric, Decimals: 2},             // 169-182 number, 2 decimals
				{Name: "Aktuelle Fondsjahresrente zum Beginn der Abrufphase", Pos: 183, Len: 14, Kind: Numeric, Decimals: 2},                 // 183-196 number, 2 decimals
				{Name: "Anlagestrategie", Pos: 197, Len: 30},                                                                                 // 197-226 text
				{Name: "Beitragssumme in Währungseinheiten", Pos: 227, Len: 14, Kind: Numeric, Decimals: 2},                                  // 227-240 number, 2 decimals
				{Name: "Leerstellen", Pos: 241, Len: 15, Filler: true},                                                                       // 241-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                                       // 256 text
			},
		},
		// Record type 0220, part 4, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.9.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "4", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.9.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                           // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                           // 61 text
				{Name: "Teilkapitalisierung", Pos: 62, Len: 1, Table: "0052/1/18"},                             // 62 text, values in table 0052/1/18
				{Name: "Todesfallleistung in Währungseinheiten", Pos: 63, Len: 14, Kind: Numeric, Decimals: 2}, // 63-76 number, 2 decimals
				{Name: "Eingerechnete Zulage", Pos: 77, Len: 14, Kind: Numeric, Decimals: 2},                   // 77-90 number, 2 decimals
				{Name: "Einrechnungsjahr", Pos: 91, Len: 4, Kind: Numeric},                                     // 91-94 number, no decimals
				// Supplement S8 at position 95 (release 2015): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Jahresrente inkl. Gewinnbeteiligung in WE", Pos: 95, Len: 14, Kind: Numeric, Decimals: 2}, // 95-108 number, 2 decimals
				// Supplement S8 at position 109 (release 2015): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Kapitalzahlungssumme inkl. Gewinnbeteiligung in WE", Pos: 109, Len: 14, Kind: Numeric, Decimals: 2}, // 109-122 number, 2 decimals
				{Name: "Termin der Berechnung", Pos: 123, Len: 6, Kind: Numeric},                                            // 123-128 number, no decimals
				// Supplement S8 at position 129 (release 2015): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Altersvorsorgevermögen", Pos: 129, Len: 14, Kind: Numeric, Decimals: 2},     // 129-142 number, 2 decimals
				{Name: "Beitragsgarantie in Prozent", Pos: 143, Len: 5, Kind: Numeric, Decimals: 2}, // 143-147 number, 2 decimals
				{Name: "Dauerzulagenantrag", Pos: 148, Len: 1, Table: "0052/1/18"},                  // 148 text, values in table 0052/1/18
				{Name: "Anzahl der Kinder", Pos: 149, Len: 2, Kind: Numeric},                        // 149-150 number, no decimals
				{Name: "Leerstellen", Pos: 151, Len: 105, Filler: true},                             // 151-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                               // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.9.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.9.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                         // 60 text
				{Name: "lfd.Nummer zur Wagnisart", Pos: 61, Len: 1},                                          // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                           // 62-63 text
				{Name: "Bezugsberechtigt im Erlebensfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Erlebensfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Erlebensfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Erlebensfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Bezugsberechtigt im Todesfall", Pos: 101, Len: 1, Table: "0220.010.13/6/16"},         // 101 text, values in table 0220.010.13/6/16
				{Name: "Sonstiger Bezugsberechtigter im Todesfall", Pos: 102, Len: 30},                       // 102-131 text
				{Name: "Bezugsrechtanteil im Todesfall", Pos: 132, Len: 5, Kind: Numeric, Decimals: 2},       // 132-136 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Todesfall", Pos: 137, Len: 1, Table: "0052/1/18"},    // 137 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 138, Len: 118, Filler: true},                                      // 138-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                        // 256 number, no decimals
			},
		},
		// Record type 0220, part 7, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.9.7.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "7", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.9.7.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                  // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                  // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                    // 62-63 text
				{Name: "Nächste Auszahlungssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2}, // 64-75 number, 2 decimals
				{Name: "Nächster Auszahlungstermin", Pos: 76, Len: 8, Kind: Date},                                     // 76-83 date DDMMYYYY, unknown parts as 00
				{Name: "Auszahlungsweise", Pos: 84, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},                 // 84-86 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Anzahl der Auszahlungen", Pos: 87, Len: 2, Kind: Numeric},                                     // 87-88 number, no decimals
				{Name: "Leerstellen", Pos: 89, Len: 167, Filler: true},                                                // 89-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                 // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.9.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.9.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                              // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                              // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                                // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},             // 64-75 number, 2 decimals
				{Name: "Änderung der Todesfalleistung", Pos: 76, Len: 1, Table: "0220.010.13/8/13"},                               // 76 text, values in table 0220.010.13/8/13
				{Name: "Abstand der Todesfalländerungstermine", Pos: 77, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},        // 77-79 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Todesfalländerungs-Prozentsatz", Pos: 80, Len: 5, Kind: Numeric, Decimals: 2},                             // 80-84 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 85, Len: 12, Kind: Numeric, Decimals: 2},     // 85-96 number, 2 decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 97, Len: 12, Kind: Numeric, Decimals: 2},                 // 97-108 number, 2 decimals
				{Name: "Beginndatum der nächsten Todesfall VS", Pos: 109, Len: 8, Kind: Date},                                     // 109-116 date DDMMYYYY, unknown parts as 00
				{Name: "Anfängliche Jahresrente in Währungseinheiten", Pos: 117, Len: 12, Kind: Numeric, Decimals: 2},             // 117-128 number, 2 decimals
				{Name: "Änderung der Jahresrente", Pos: 129, Len: 1, Table: "0220.010.2/8/20"},                                    // 129 text, values in table 0220.010.2/8/20
				{Name: "Abstand der Jahresrentenänderungstermine", Pos: 130, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},    // 130-132 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Jahresrentenänderungs-Prozentsatz", Pos: 133, Len: 5, Kind: Numeric, Decimals: 2},                         // 133-137 number, 2 decimals
				{Name: "Absolute Jahresrentenänderungssumme in Währungseinheiten", Pos: 138, Len: 12, Kind: Numeric, Decimals: 2}, // 138-149 number, 2 decimals
				{Name: "Nächste Jahresrente in Währungseinheiten", Pos: 150, Len: 12, Kind: Numeric, Decimals: 2},                 // 150-161 number, 2 decimals
				{Name: "Beginndatum der nächsten Jahresrente", Pos: 162, Len: 8, Kind: Date},                                      // 162-169 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 170, Len: 86, Filler: true},                                                            // 170-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                             // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.1. Described in the releases 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.9.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.010.9.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2015): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Kopie von Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                    // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ürsprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.0.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.0.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"0"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 0 of this field (subtype 0 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                      // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                      // 61 text
				{Name: "Name der VP", Pos: 62, Len: 30},                                                   // 62-91 text
				{Name: "Vorname der VP", Pos: 92, Len: 30},                                                // 92-121 text
				{Name: "Geburtsdatum der VP", Pos: 122, Len: 8, Kind: Date},                               // 122-129 date DDMMYYYY, unknown parts as 00
				{Name: "Geschlecht der VP", Pos: 130, Len: 1, Table: "0100/1/25"},                         // 130 text, values in table 0100/1/25
				{Name: "Berufsschlüssel", Pos: 131, Len: 3, Kind: Numeric},                                // 131-133 number, no decimals
				{Name: "Beruf - Text", Pos: 134, Len: 30},                                                 // 134-163 text
				{Name: "Anzahl der versicherten Personen", Pos: 164, Len: 1, Kind: Numeric},               // 164 number, no decimals
				{Name: "Geburtsdatum der 2. VP", Pos: 165, Len: 8, Kind: Date},                            // 165-172 date DDMMYYYY, unknown parts as 00
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 173, Len: 17},                      // 173-189 text
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 190, Len: 17},                       // 190-206 text
				{Name: "Diensteintritt", Pos: 207, Len: 8, Kind: Date},                                    // 207-214 date DDMMYYYY, unknown parts as 00
				{Name: "Mitarbeiter-Status", Pos: 215, Len: 2, Kind: Numeric, Table: "anlage-79"},         // 215-216 number, no decimals, values in table anlage-79
				{Name: "Status seit", Pos: 217, Len: 8, Kind: Date},                                       // 217-224 date DDMMYYYY, unknown parts as 00
				{Name: "Sozialversicherung Nummer", Pos: 225, Len: 12},                                    // 225-236 text
				{Name: "Staatsangehörigkeit", Pos: 237, Len: 3, Table: "anlage-63"},                       // 237-239 text, values in table anlage-63
				{Name: "Unverfallbarkeit", Pos: 240, Len: 1, Table: "0052/1/18"},                          // 240 text, values in table 0052/1/18
				{Name: "Datum Unverfallbarkeit", Pos: 241, Len: 8, Kind: Date},                            // 241-248 date DDMMYYYY, unknown parts as 00
				{Name: "Art des Berufsschlüsselverzeichnisses", Pos: 249, Len: 1, Table: "0210.020/1/30"}, // 249 text, values in table 0210.020/1/30
				{Name: "Leerstellen", Pos: 250, Len: 6, Filler: true},                                     // 250-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                    // 256 text
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.13.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.13.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                          // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                          // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                                 // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                                 // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                               // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                    // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                             // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},                               // 90-101 number, 2 decimals
				{Name: "Erlebensfall VS in Währungseinheiten zum Ablauf", Pos: 102, Len: 9, Kind: Numeric},    // 102-110 number, no decimals
				{Name: "Todesfall VS in Währungseinheiten zum Ablauf", Pos: 111, Len: 9, Kind: Numeric},       // 111-119 number, no decimals
				{Name: "fallende VS", Pos: 120, Len: 1, Table: "0052/1/18"},                                   // 120 text, values in table 0052/1/18
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 121, Len: 12, Kind: Numeric, Decimals: 2},    // 121-132 number, 2 decimals
				{Name: "Erlebensfall VS II in Währungseinheiten zum Ablauf", Pos: 133, Len: 9, Kind: Numeric}, // 133-141 number, no decimals
				{Name: "Tarifbezeichnung", Pos: 142, Len: 20},                                                 // 142-161 text
				{Name: "Status", Pos: 162, Len: 1, Table: "anlage-24"},                                        // 162 text, values in table anlage-24
				{Name: "Beitragsfreie Erlebensfall VS in Währungseinheiten", Pos: 163, Len: 9, Kind: Numeric}, // 163-171 number, no decimals
				{Name: "Beitragsfreie Todesfall VS in Währungseinheiten", Pos: 172, Len: 9, Kind: Numeric},    // 172-180 number, no decimals
				{Name: "Laufzeitverkürzung", Pos: 181, Len: 1, Table: "0052/1/18"},                            // 181 text, values in table 0052/1/18
				{Name: "Gewinnverwendungsart", Pos: 182, Len: 1, Table: "anlage-71"},                          // 182 text, values in table anlage-71
				{Name: "Überschuss gültig ab", Pos: 183, Len: 8, Kind: Date},                                  // 183-190 date DDMMYYYY, unknown parts as 00
				{Name: "Risikoeinschränkung", Pos: 191, Len: 1, Table: "0052/1/18"},                           // 191 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 192, Len: 1, Table: "0052/1/18"},                               // 192 text, values in table 0052/1/18
				{Name: "Dynamik %-Satz", Pos: 193, Len: 5, Kind: Numeric, Decimals: 2},                        // 193-197 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 198, Len: 1, Table: "0210.684/1/14"},                    // 198 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 199, Len: 1, Table: "anlage-72"},                          // 199 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 200, Len: 8, Kind: Date},                                           // 200-207 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 208, Len: 8, Kind: Date},                   // 208-215 date DDMMYYYY, unknown parts as 00
				{Name: "Endalter", Pos: 216, Len: 3, Kind: Numeric},                                           // 216-218 number, no decimals
				{Name: "Eintrittsalter", Pos: 219, Len: 2, Kind: Numeric},                                     // 219-220 number, no decimals
				{Name: "Vertrag mit Zuwachsgarantie", Pos: 221, Len: 1, Table: "0052/1/18"},                   // 221 text, values in table 0052/1/18
				{Name: "Rückkaufswert in Währungseinheiten", Pos: 222, Len: 9, Kind: Numeric},                 // 222-230 number, no decimals
				{Name: "Rückkaufswert gültig ab", Pos: 231, Len: 6, Kind: Numeric},                            // 231-236 number, no decimals
				// Supplement S8 at position 237 (release 2013): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Guthaben Divid. Ansammlungen in Währungseinheiten", Pos: 237, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 237-245 number, decimal places not stated
				{Name: "Umtauschrecht", Pos: 246, Len: 1, Table: "0052/1/18"},                                                        // 246 text, values in table 0052/1/18
				{Name: "Sparvorgang", Pos: 247, Len: 1, Table: "0220.010.13/1/43"},                                                   // 247 text, values in table 0220.010.13/1/43
				{Name: "gestundet / ausgesetzt bis", Pos: 248, Len: 8, Kind: Date},                                                   // 248-255 date DDMMYYYY, unknown parts as 00
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                                // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.13.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.13.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Abweichende Vertragslaufzeit", Pos: 62, Len: 3, Kind: Numeric},                                   // 62-64 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 65, Len: 8, Kind: Date},                                               // 65-72 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 73, Len: 12, Kind: Numeric, Decimals: 2},              // 73-84 number, 2 decimals
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 85, Len: 30},                                             // 85-114 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 115, Len: 8, Kind: Date},                                 // 115-122 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag in Währungseinheiten", Pos: 123, Len: 12, Kind: Numeric, Decimals: 2},        // 123-134 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 135, Len: 30},                                                           // 135-164 text
				{Name: "Dynamikbeginn", Pos: 165, Len: 8, Kind: Date},                                                    // 165-172 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 173, Len: 3, Kind: Numeric},                                  // 173-175 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag", Pos: 176, Len: 9, Kind: Numeric},                              // 176-184 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 185, Len: 5, Kind: Numeric, Decimals: 2},                    // 185-189 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 190, Len: 5, Kind: Numeric, Decimals: 2}, // 190-194 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 195, Len: 5, Kind: Numeric, Decimals: 2}, // 195-199 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 200, Len: 1, Kind: Numeric},                       // 200 number, no decimals
				{Name: "Leistung bei schwerer Erkrankung", Pos: 201, Len: 1, Table: "0052/1/18"},                         // 201 text, values in table 0052/1/18
				{Name: "Versicherte Erkrankungen", Pos: 202, Len: 30, Table: "0220.010.13/2/26"},                         // 202-231 text, values in table 0220.010.13/2/26
				{Name: "Leistungsbeginn ab", Pos: 232, Len: 4},                                                           // 232-235 text
				{Name: "Beginn Abrufphase", Pos: 236, Len: 8, Kind: Date},                                                // 236-243 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 244, Len: 12, Filler: true},                                                   // 244-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                   // 256 text
			},
		},
		// Record type 0220, part 3, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.13.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "3", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.13.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                 // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1}, // 61 text
				{Name: "Erlebensfall VS in Währungseinheiten zum Beginn der Abrufphase", Pos: 62, Len: 14, Kind: Numeric, Decimals: 2},    // 62-75 number, 2 decimals
				{Name: "Todesfall VS in Währungseinheiten zum Beginn der Abrufphase", Pos: 76, Len: 14, Kind: Numeric, Decimals: 2},       // 76-89 number, 2 decimals
				{Name: "Erlebensfall VS II in Währungseinheiten zum Beginn der Abrufphase", Pos: 90, Len: 14, Kind: Numeric, Decimals: 2}, // 90-103 number, 2 decimals
				{Name: "Leerstellen", Pos: 104, Len: 152, Filler: true},                                                                   // 104-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                                     // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.13.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.13.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                         // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                           // 62-63 text
				{Name: "Bezugsberechtigt im Erlebensfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Erlebensfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Erlebensfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Erlebensfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Bezugsberechtigt im Todesfall", Pos: 101, Len: 1, Table: "0220.010.13/6/16"},         // 101 text, values in table 0220.010.13/6/16
				{Name: "Sonstiger Bezugsberechtigter im Todesfall", Pos: 102, Len: 30},                       // 102-131 text
				{Name: "Bezugsrechtanteil im Todesfall", Pos: 132, Len: 5, Kind: Numeric, Decimals: 2},       // 132-136 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Todesfall", Pos: 137, Len: 1, Table: "0052/1/18"},    // 137 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 138, Len: 118, Filler: true},                                      // 138-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                        // 256 number, no decimals
			},
		},
		// Record type 0220, part 7, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.13.7.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "7", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.13.7.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                    // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                    // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                      // 62-63 text
				{Name: "Nächste Auszahlungssumme in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric}, // 64-72 number, no decimals
				{Name: "Nächster Auszahlungstermin", Pos: 73, Len: 8, Kind: Date},                       // 73-80 date DDMMYYYY, unknown parts as 00
				{Name: "Auszahlungsweise", Pos: 81, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},   // 81-83 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Anzahl der Auszahlungen", Pos: 84, Len: 2, Kind: Numeric},                       // 84-85 number, no decimals
				{Name: "Leerstellen", Pos: 86, Len: 170, Filler: true},                                  // 86-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                   // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.13.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.13.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                       // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                       // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                         // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric},                    // 64-72 number, no decimals
				{Name: "Änderung der Todesfallleistung", Pos: 73, Len: 1, Table: "0220.010.13/8/13"},                       // 73 text, values in table 0220.010.13/8/13
				{Name: "Abstand der Todesfalländerungstermine", Pos: 74, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"}, // 74-76 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Todesfalländerungs-Prozentsatz", Pos: 77, Len: 5, Kind: Numeric, Decimals: 2},                      // 77-81 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 82, Len: 9, Kind: Numeric},            // 82-90 number, no decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 91, Len: 9, Kind: Numeric},                        // 91-99 number, no decimals
				{Name: "Beginndatum der nächsten Todesfall VS", Pos: 100, Len: 8, Kind: Date},                              // 100-107 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 108 (release 2013): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Anfängliche Erlebensfall VS in Währungseinheiten", Pos: 108, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 108-116 number, decimal places not stated
				{Name: "Änderung der Erlebensfall VS", Pos: 117, Len: 1, Table: "0220.010.13/8/20"},                                 // 117 text, values in table 0220.010.13/8/20
				{Name: "Abstand der Erlebensfall VS-änderungstermine", Pos: 118, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},  // 118-120 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Erlebensfall VS-Änderungs-Prozentsatz", Pos: 121, Len: 5, Kind: Numeric, Decimals: 2},                       // 121-125 number, 2 decimals
				// Supplement S8 at position 126 (release 2013): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Absolute Erlebensfall VS- in Währungseinheiten", Pos: 126, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 126-134 number, decimal places not stated
				// Supplement S8 at position 135 (release 2013): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Nächste Erlebensfall VS in Währungseinheiten", Pos: 135, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 135-143 number, decimal places not stated
				{Name: "Beginndatum der nächsten Erlebensfall VS", Pos: 144, Len: 8, Kind: Date},                                // 144-151 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 152, Len: 104, Filler: true},                                                         // 152-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                           // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.13.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.13.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"1", "3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 1, 3 of this field (subtype 13 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ürsprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.2.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.2.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                                                      // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                                                      // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                                                                             // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                                                                             // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                                                                           // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                                                                // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                                                                         // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},                                                                           // 90-101 number, 2 decimals
				{Name: "Tarifbezeichnung", Pos: 102, Len: 20},                                                                                             // 102-121 text
				{Name: "Status", Pos: 122, Len: 1, Table: "anlage-24"},                                                                                    // 122 text, values in table anlage-24
				{Name: "Gewinnverwendungsart", Pos: 123, Len: 1, Table: "anlage-71"},                                                                      // 123 text, values in table anlage-71
				{Name: "Überschuss gültig ab", Pos: 124, Len: 8, Kind: Date},                                                                              // 124-131 date DDMMYYYY, unknown parts as 00
				{Name: "Risikoeinschränkung", Pos: 132, Len: 1, Table: "0052/1/18"},                                                                       // 132 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 133, Len: 1, Table: "0052/1/18"},                                                                           // 133 text, values in table 0052/1/18
				{Name: "Dynamik %-Satz", Pos: 134, Len: 5, Kind: Numeric, Decimals: 2},                                                                    // 134-138 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 139, Len: 1, Table: "0210.684/1/14"},                                                                // 139 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 140, Len: 1, Table: "anlage-72"},                                                                      // 140 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 141, Len: 8, Kind: Date},                                                                                       // 141-148 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 149, Len: 8, Kind: Date},                                                               // 149-156 date DDMMYYYY, unknown parts as 00
				{Name: "Rückkaufswert in Währungseinheiten", Pos: 157, Len: 9, Kind: Numeric},                                                             // 157-165 number, no decimals
				{Name: "Rückkaufswert gültig ab", Pos: 166, Len: 6, Kind: Numeric},                                                                        // 166-171 number, no decimals
				{Name: "Guthaben Divid. Ansammlung in Währungseinheiten", Pos: 172, Len: 9, Kind: Numeric},                                                // 172-180 number, no decimals
				{Name: "Beginn der Rentenzahlung", Pos: 181, Len: 8, Kind: Date},                                                                          // 181-188 date DDMMYYYY, unknown parts as 00
				{Name: "Mindestlaufzeit", Pos: 189, Len: 2, Kind: Numeric},                                                                                // 189-190 number, no decimals
				{Name: "Rückgewähr bei Tod", Pos: 191, Len: 1, Table: "0052/1/18"},                                                                        // 191 text, values in table 0052/1/18
				{Name: "Jahresrente in Währungseinheiten", Pos: 192, Len: 12, Kind: Numeric, Decimals: 2},                                                 // 192-203 number, 2 decimals
				{Name: "Kapitalzahlungssumme in Währungseinheiten", Pos: 204, Len: 9, Kind: Numeric},                                                      // 204-212 number, no decimals
				{Name: "Witwen-/Witwerrente %", Pos: 213, Len: 5, Kind: Numeric, Decimals: 2},                                                             // 213-217 number, 2 decimals
				{Name: "technische Witwe/Witwer % (im Rahmen einer Gesellschafter/Gesschäftsführer-Vers.)", Pos: 218, Len: 5, Kind: Numeric, Decimals: 2}, // 218-222 number, 2 decimals
				{Name: "Waisenrente %", Pos: 223, Len: 5, Kind: Numeric, Decimals: 2},                                                                     // 223-227 number, 2 decimals
				{Name: "technische Waise % (im Rahmen einer Gesellschafter/Gesschäftsführer-Vers.)", Pos: 228, Len: 5, Kind: Numeric, Decimals: 2},        // 228-232 number, 2 decimals
				{Name: "Schlussalter des Waisen", Pos: 233, Len: 2, Kind: Numeric},                                                                        // 233-234 number, no decimals
				{Name: "Auslösung der Leistung", Pos: 235, Len: 1, Table: "0220.010.2/1/41"},                                                              // 235 text, values in table 0220.010.2/1/41
				{Name: "Zahlung der Witwen-/Witwerrente bis", Pos: 236, Len: 1, Table: "0220.010.2/1/42"},                                                 // 236 text, values in table 0220.010.2/1/42
				{Name: "Endalter", Pos: 237, Len: 3, Kind: Numeric},                                                                                       // 237-239 number, no decimals
				{Name: "Eintrittsalter", Pos: 240, Len: 2, Kind: Numeric},                                                                                 // 240-241 number, no decimals
				{Name: "Umtauschrecht", Pos: 242, Len: 1, Table: "0052/1/18"},                                                                             // 242 text, values in table 0052/1/18
				{Name: "Stundung", Pos: 243, Len: 1, Table: "0052/1/18"},                                                                                  // 243 text, values in table 0052/1/18
				{Name: "Beginn Abrufphase", Pos: 244, Len: 8, Kind: Date},                                                                                 // 244-251 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 252, Len: 4, Filler: true},                                                                                     // 252-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                                                     // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.2.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.2.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Abweichende Vertragslaufzeit", Pos: 62, Len: 3, Kind: Numeric},                                   // 62-64 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 65, Len: 8, Kind: Date},                                               // 65-72 date DDMMYYYY, unknown parts as 00
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 73, Len: 12, Kind: Numeric, Decimals: 2},                // 73-84 number, 2 decimals
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 85, Len: 12, Kind: Numeric, Decimals: 2},              // 85-96 number, 2 decimals
				{Name: "Rentenzahlweise", Pos: 97, Len: 1, Table: "anlage-14"},                                           // 97 text, values in table anlage-14
				{Name: "Beitragsrückgewähr", Pos: 98, Len: 1, Table: "0220.010.2/2/16"},                                  // 98 text, values in table 0220.010.2/2/16
				{Name: "Mitzuversichernde Person", Pos: 99, Len: 30},                                                     // 99-128 text
				{Name: "Geburtsdatum der mitzuversichernden Person", Pos: 129, Len: 8, Kind: Date},                       // 129-136 date DDMMYYYY, unknown parts as 00
				{Name: "Geschlecht der mitzuversichernden Person", Pos: 137, Len: 1, Table: "0100/1/25"},                 // 137 text, values in table 0100/1/25
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 138, Len: 30},                                            // 138-167 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 168, Len: 8, Kind: Date},                                 // 168-175 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag in Währungseinheiten", Pos: 176, Len: 12, Kind: Numeric, Decimals: 2},        // 176-187 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 188, Len: 30},                                                           // 188-217 text
				{Name: "Dynamikbeginn", Pos: 218, Len: 8, Kind: Date},                                                    // 218-225 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 226, Len: 3, Kind: Numeric},                                  // 226-228 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 229, Len: 9, Kind: Numeric},         // 229-237 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 238, Len: 5, Kind: Numeric, Decimals: 2},                    // 238-242 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 243, Len: 5, Kind: Numeric, Decimals: 2}, // 243-247 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 248, Len: 5, Kind: Numeric, Decimals: 2}, // 248-252 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 253, Len: 1, Kind: Numeric},                       // 253 number, no decimals
				{Name: "Leerstellen", Pos: 254, Len: 2, Filler: true},                                                    // 254-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                    // 256 number, no decimals
			},
		},
		// Record type 0220, part 3, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.2.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "3", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.2.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                                         // 61 text
				{Name: "Leistung bei schwerer Erkrankung", Pos: 62, Len: 1, Table: "0052/1/18"},                                              // 62 text, values in table 0052/1/18
				{Name: "Versicherte Erkrankungen", Pos: 63, Len: 30, Table: "0220.010.13/2/26"},                                              // 63-92 text, values in table 0220.010.13/2/26
				{Name: "Leistungsbeginn ab", Pos: 93, Len: 4},                                                                                // 93-96 text
				{Name: "Jahresrente in Währungseinheiten zum Beginn der Abrufphase", Pos: 97, Len: 14, Kind: Numeric, Decimals: 2},           // 97-110 number, 2 decimals
				{Name: "Kapitalzahlungssumme in Währungseinheiten zum Beginn der Abrufphase", Pos: 111, Len: 14, Kind: Numeric, Decimals: 2}, // 111-124 number, 2 decimals
				{Name: "Teilkapitalisierung", Pos: 125, Len: 1, Table: "0052/1/18"},                                                          // 125 text, values in table 0052/1/18
				{Name: "Todesfallleistung in Währungseinheiten", Pos: 126, Len: 14, Kind: Numeric, Decimals: 2},                              // 126-139 number, 2 decimals
				{Name: "Eingerechnete Zulage", Pos: 140, Len: 14, Kind: Numeric, Decimals: 2},                                                // 140-153 number, 2 decimals
				{Name: "Einrechnungsjahr", Pos: 154, Len: 4, Kind: Numeric},                                                                  // 154-157 number, no decimals
				// Supplement S8 at position 158 (release 2013): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Jahresrente inkl. Gewinnbeteiligung in WE", Pos: 158, Len: 14, Kind: Numeric, Decimals: 2}, // 158-171 number, 2 decimals
				// Supplement S8 at position 172 (release 2013): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Kapitalzahlungssumme inkl. Gewinnbeteiligung in WE", Pos: 172, Len: 14, Kind: Numeric, Decimals: 2}, // 172-185 number, 2 decimals
				{Name: "Termin der Berechnung", Pos: 186, Len: 6, Kind: Numeric},                                            // 186-191 number, no decimals
				// Supplement S8 at position 192 (release 2013): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Altersvorsorgevermögen", Pos: 192, Len: 14, Kind: Numeric, Decimals: 2}, // 192-205 number, 2 decimals
				{Name: "Dauerzulagenantrag", Pos: 206, Len: 1, Table: "0052/1/18"},              // 206 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 207, Len: 49, Filler: true},                          // 207-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                           // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.2.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.2.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                         // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                           // 62-63 text
				{Name: "Bezugsberechtigt im Erlebensfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Erlebensfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Erlebensfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Erlebensfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Bezugsberechtigt im Todesfall", Pos: 101, Len: 1, Table: "0220.010.13/6/16"},         // 101 text, values in table 0220.010.13/6/16
				{Name: "Sonstiger Bezugsberechtigter im Todesfall", Pos: 102, Len: 30},                       // 102-131 text
				{Name: "Bezugsrechtanteil im Todesfall", Pos: 132, Len: 5, Kind: Numeric, Decimals: 2},       // 132-136 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Todesfall", Pos: 137, Len: 1, Table: "0052/1/18"},    // 137 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 138, Len: 118, Filler: true},                                      // 138-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                        // 256 number, no decimals
			},
		},
		// Record type 0220, part 7, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.2.7.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "7", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.2.7.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                    // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                    // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                      // 62-63 text
				{Name: "Nächste Auszahlungssumme in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric}, // 64-72 number, no decimals
				{Name: "Nächster Auszahlungstermin", Pos: 73, Len: 8, Kind: Date},                       // 73-80 date DDMMYYYY, unknown parts as 00
				{Name: "Auszahlungsweise", Pos: 81, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},   // 81-83 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Anzahl der Auszahlungen", Pos: 84, Len: 2, Kind: Numeric},                       // 84-85 number, no decimals
				{Name: "Leerstellen", Pos: 86, Len: 170, Filler: true},                                  // 86-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                   // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.2.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.2.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                              // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                              // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                                // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric},                           // 64-72 number, no decimals
				{Name: "Änderung der Todesfallleistung", Pos: 73, Len: 1, Table: "0220.010.13/8/13"},                              // 73 text, values in table 0220.010.13/8/13
				{Name: "Abstand der Todesfalländerungstermine", Pos: 74, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},        // 74-76 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Todesfalländerungs-Prozentsatz", Pos: 77, Len: 5, Kind: Numeric, Decimals: 2},                             // 77-81 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 82, Len: 9, Kind: Numeric},                   // 82-90 number, no decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 91, Len: 9, Kind: Numeric},                               // 91-99 number, no decimals
				{Name: "Beginndatum der nächsten Todesfall VS", Pos: 100, Len: 8, Kind: Date},                                     // 100-107 date DDMMYYYY, unknown parts as 00
				{Name: "Anfängliche Jahresrente in Währungseinheiten", Pos: 108, Len: 12, Kind: Numeric, Decimals: 2},             // 108-119 number, 2 decimals
				{Name: "Änderung der Jahresrente", Pos: 120, Len: 1, Table: "0220.010.2/8/20"},                                    // 120 text, values in table 0220.010.2/8/20
				{Name: "Abstand der Jahresrentenänderungstermine", Pos: 121, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},    // 121-123 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Jahresrentenänderungs-Prozentsatz", Pos: 124, Len: 5, Kind: Numeric, Decimals: 2},                         // 124-128 number, 2 decimals
				{Name: "Absolute Jahresrentenänderungssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Nächste Jahresrente in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2},                 // 141-152 number, 2 decimals
				{Name: "Beginndatum der nächsten Jahresrente", Pos: 153, Len: 8, Kind: Date},                                      // 153-160 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 161, Len: 95, Filler: true},                                                            // 161-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                             // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.2.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.2.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ürsprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.48.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.48.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"4", "8"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 4, 8 of this field (subtype 48 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                            // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                            // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                                                   // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                                                   // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                                                 // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                                      // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                                               // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag BU in Währungseinheiten", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},                         // 90-101 number, 2 decimals
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 102, Len: 12, Kind: Numeric, Decimals: 2},                      // 102-113 number, 2 decimals
				{Name: "Status", Pos: 114, Len: 1, Table: "anlage-24"},                                                          // 114 text, values in table anlage-24
				{Name: "Gewinnverwendungsart", Pos: 115, Len: 1, Table: "anlage-71"},                                            // 115 text, values in table anlage-71
				{Name: "Risikoeinschränkung", Pos: 116, Len: 1, Table: "0052/1/18"},                                             // 116 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 117, Len: 1, Table: "0220.010.48/1/21"},                                          // 117 text, values in table 0220.010.48/1/21
				{Name: "Dynamik %-Satz", Pos: 118, Len: 5, Kind: Numeric, Decimals: 2},                                          // 118-122 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 123, Len: 1, Table: "0210.684/1/14"},                                      // 123 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 124, Len: 1, Table: "anlage-72"},                                            // 124 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 125, Len: 8, Kind: Date},                                                             // 125-132 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 133, Len: 8, Kind: Date},                                     // 133-140 date DDMMYYYY, unknown parts as 00
				{Name: "Jahresrente in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2},                       // 141-152 number, 2 decimals
				{Name: "Endalter", Pos: 153, Len: 3, Kind: Numeric},                                                             // 153-155 number, no decimals
				{Name: "Eintrittsalter", Pos: 156, Len: 2, Kind: Numeric},                                                       // 156-157 number, no decimals
				{Name: "Einschluss %-Satz", Pos: 158, Len: 5, Kind: Numeric, Decimals: 2},                                       // 158-162 number, 2 decimals
				{Name: "Zwang zur BUZ", Pos: 163, Len: 1, Table: "0052/1/18"},                                                   // 163 text, values in table 0052/1/18
				{Name: "Leistungsdauer", Pos: 164, Len: 4, Kind: Numeric},                                                       // 164-167 number, no decimals
				{Name: "BUZ Verwendungsart", Pos: 168, Len: 1, Table: "0220.010.48/1/33"},                                       // 168 text, values in table 0220.010.48/1/33
				{Name: "Rente incl. Überschussbeteiligung in Währungseinheiten", Pos: 169, Len: 12, Kind: Numeric, Decimals: 2}, // 169-180 number, 2 decimals
				{Name: "BUZ Leistung von", Pos: 181, Len: 8, Kind: Date},                                                        // 181-188 date DDMMYYYY, unknown parts as 00
				{Name: "BUZ Leistung bis", Pos: 189, Len: 8, Kind: Date},                                                        // 189-196 date DDMMYYYY, unknown parts as 00
				{Name: "BUZ Prozent-Satz", Pos: 197, Len: 5, Kind: Numeric, Decimals: 2},                                        // 197-201 number, 2 decimals
				{Name: "Abweichende Vertragslaufzeit", Pos: 202, Len: 3, Kind: Numeric},                                         // 202-204 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 205, Len: 8, Kind: Date},                                                     // 205-212 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 213, Len: 12, Kind: Numeric, Decimals: 2},                    // 213-224 number, 2 decimals
				{Name: "Karenzzeit", Pos: 225, Len: 2, Kind: Numeric},                                                           // 225-226 number, no decimals
				{Name: "Abweichende Leistungsdauer", Pos: 227, Len: 2, Kind: Numeric},                                           // 227-228 number, no decimals
				// Supplement S8 at position 229 (release 2013): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Garantierter Steigerungssatz bei BU", Pos: 229, Len: 5, Kind: Numeric, Decimals: 2}, // 229-233 number, 2 decimals
				// Supplement S8 at position 234 (release 2013): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Steigerungssatz für BU-Rente", Pos: 234, Len: 5, Kind: Numeric, Decimals: 2}, // 234-238 number, 2 decimals
				{Name: "Leerstellen", Pos: 239, Len: 17, Filler: true},                               // 239-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.48.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.48.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"4", "8"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 4, 8 of this field (subtype 48 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Tarifbezeichnung", Pos: 62, Len: 30},                                                             // 62-91 text
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 92, Len: 30},                                             // 92-121 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 122, Len: 8, Kind: Date},                                 // 122-129 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag", Pos: 130, Len: 12, Kind: Numeric, Decimals: 2},                             // 130-141 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 142, Len: 30},                                                           // 142-171 text
				{Name: "Dynamikbeginn", Pos: 172, Len: 8, Kind: Date},                                                    // 172-179 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 180, Len: 3, Kind: Numeric},                                  // 180-182 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 183, Len: 9, Kind: Numeric},         // 183-191 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 192, Len: 5, Kind: Numeric, Decimals: 2},                    // 192-196 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 197, Len: 5, Kind: Numeric, Decimals: 2}, // 197-201 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 202, Len: 5, Kind: Numeric, Decimals: 2}, // 202-206 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 207, Len: 1, Kind: Numeric},                       // 207 number, no decimals
				{Name: "Leerstellen", Pos: 208, Len: 48, Filler: true},                                                   // 208-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                    // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.48.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.48.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"4", "8"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 4, 8 of this field (subtype 48 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                          // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                          // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                            // 62-63 text
				{Name: "Bezugsberechtigt im Leistungsfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Leistungsfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Leistungsfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Leistungsfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 101, Len: 155, Filler: true},                                       // 101-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                         // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.48.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.48.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"4", "8"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 4, 8 of this field (subtype 48 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Anfängliche Jahresrente in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},             // 64-75 number, 2 decimals
				{Name: "Änderung der Jahresrente", Pos: 76, Len: 1, Table: "0220.010.2/8/20"},                                    // 76 text, values in table 0220.010.2/8/20
				{Name: "Abstand der Jahresrentenänderungstermine", Pos: 77, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},    // 77-79 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Jahresrentenänderungs-Prozentsatz", Pos: 80, Len: 5, Kind: Numeric, Decimals: 2},                         // 80-84 number, 2 decimals
				{Name: "Absolute Jahresrentenänderungssumme in Währungseinheiten", Pos: 85, Len: 12, Kind: Numeric, Decimals: 2}, // 85-96 number, 2 decimals
				{Name: "Nächste Jahresrente in Währungseinheiten", Pos: 97, Len: 12, Kind: Numeric, Decimals: 2},                 // 97-108 number, 2 decimals
				{Name: "Beginndatum der nächsten Jahresrente", Pos: 109, Len: 8, Kind: Date},                                     // 109-116 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 117, Len: 139, Filler: true},                                                          // 117-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.48.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.48.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"4", "8"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 4, 8 of this field (subtype 48 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ürsprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.5.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.5.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                           // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                           // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                                                  // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                                                  // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                                                // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                                     // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                                              // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},                                                // 90-101 number, 2 decimals
				{Name: "Versicherungssumme in Währungseinheiten", Pos: 102, Len: 9, Kind: Numeric},                             // 102-110 number, no decimals
				{Name: "fallende Summe", Pos: 111, Len: 1, Table: "0220.010.5/1/18"},                                           // 111 text, values in table 0220.010.5/1/18
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 112, Len: 12, Kind: Numeric, Decimals: 2},                     // 112-123 number, 2 decimals
				{Name: "Status", Pos: 124, Len: 1, Table: "anlage-24"},                                                         // 124 text, values in table anlage-24
				{Name: "Gewinnverwendungsart", Pos: 125, Len: 1, Table: "anlage-71"},                                           // 125 text, values in table anlage-71
				{Name: "Risikoeinschränkung", Pos: 126, Len: 1, Table: "0052/1/18"},                                            // 126 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 127, Len: 1, Table: "0052/1/18"},                                                // 127 text, values in table 0052/1/18
				{Name: "Dynamik %-Satz", Pos: 128, Len: 5, Kind: Numeric, Decimals: 2},                                         // 128-132 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 133, Len: 1, Table: "0210.684/1/14"},                                     // 133 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 134, Len: 1, Table: "anlage-72"},                                           // 134 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 135, Len: 8, Kind: Date},                                                            // 135-142 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 143, Len: 8, Kind: Date},                                    // 143-150 date DDMMYYYY, unknown parts as 00
				{Name: "Jahresrente in Währungseinheiten", Pos: 151, Len: 12, Kind: Numeric, Decimals: 2},                      // 151-162 number, 2 decimals
				{Name: "Endalter", Pos: 163, Len: 3, Kind: Numeric},                                                            // 163-165 number, no decimals
				{Name: "Eintrittsalter", Pos: 166, Len: 2, Kind: Numeric},                                                      // 166-167 number, no decimals
				{Name: "Rente incl. Überschussanrechnung in Währungseinheiten", Pos: 168, Len: 12, Kind: Numeric, Decimals: 2}, // 168-179 number, 2 decimals
				{Name: "Umtauschrecht", Pos: 180, Len: 1, Table: "0052/1/18"},                                                  // 180 text, values in table 0052/1/18
				{Name: "Abweichende Vertragslaufzeit", Pos: 181, Len: 3, Kind: Numeric},                                        // 181-183 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 184, Len: 8, Kind: Date},                                                    // 184-191 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 192, Len: 12, Kind: Numeric, Decimals: 2},                   // 192-203 number, 2 decimals
				{Name: "Leerstellen", Pos: 204, Len: 52, Filler: true},                                                         // 204-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                          // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.5.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.5.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Tarifbezeichnung", Pos: 62, Len: 30},                                                             // 62-91 text
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 92, Len: 30},                                             // 92-121 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 122, Len: 8, Kind: Date},                                 // 122-129 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag", Pos: 130, Len: 12, Kind: Numeric, Decimals: 2},                             // 130-141 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 142, Len: 30},                                                           // 142-171 text
				{Name: "Dynamikbeginn", Pos: 172, Len: 8, Kind: Date},                                                    // 172-179 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 180, Len: 3, Kind: Numeric},                                  // 180-182 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 183, Len: 9, Kind: Numeric},         // 183-191 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 192, Len: 5, Kind: Numeric, Decimals: 2},                    // 192-196 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 197, Len: 5, Kind: Numeric, Decimals: 2}, // 197-201 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 202, Len: 5, Kind: Numeric, Decimals: 2}, // 202-206 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 207, Len: 1, Kind: Numeric},                       // 207 number, no decimals
				{Name: "Leerstellen", Pos: 208, Len: 48, Filler: true},                                                   // 208-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                    // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.5.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.5.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                      // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                      // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                        // 62-63 text
				{Name: "Bezugsberechtigt im Todesfall", Pos: 64, Len: 1, Table: "0220.010.13/6/16"},       // 64 text, values in table 0220.010.13/6/16
				{Name: "Sonstiger Bezugsberechtigter im Todesfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Todesfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Todesfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 101, Len: 155, Filler: true},                                   // 101-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                     // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.5.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.5.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                       // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                       // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                         // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric},                    // 64-72 number, no decimals
				{Name: "Änderung der Todesfallleistung", Pos: 73, Len: 1, Table: "0220.010.13/8/13"},                       // 73 text, values in table 0220.010.13/8/13
				{Name: "Abstand der Todesfalländerungstermine", Pos: 74, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"}, // 74-76 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Todesfalländerungs-Prozentsatz", Pos: 77, Len: 5, Kind: Numeric, Decimals: 2},                      // 77-81 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 82, Len: 9, Kind: Numeric},            // 82-90 number, no decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 91, Len: 9, Kind: Numeric},                        // 91-99 number, no decimals
				{Name: "Beginndatum der nächsten Todesfall VS", Pos: 100, Len: 8, Kind: Date},                              // 100-107 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 108, Len: 148, Filler: true},                                                    // 108-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                      // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.5.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.5.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"5"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 5 of this field (subtype 5 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ürsprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.6.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.6.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                       // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                       // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                              // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                              // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                            // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                 // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                          // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag Promille", Pos: 90, Len: 6, Kind: Numeric, Decimals: 2},                    // 90-95 number, 2 decimals
				{Name: "Unfallsumme in Währungseinheiten", Pos: 96, Len: 9, Kind: Numeric},                 // 96-104 number, no decimals
				{Name: "Status", Pos: 105, Len: 1, Table: "anlage-24"},                                     // 105 text, values in table anlage-24
				{Name: "Dynamik %-Satz", Pos: 106, Len: 5, Kind: Numeric, Decimals: 2},                     // 106-110 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 111, Len: 1, Table: "0210.684/1/14"},                 // 111 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 112, Len: 1, Table: "anlage-72"},                       // 112 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 113, Len: 8, Kind: Date},                                        // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 121, Len: 8, Kind: Date},                // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Endalter", Pos: 129, Len: 3, Kind: Numeric},                                        // 129-131 number, no decimals
				{Name: "Eintrittsalter", Pos: 132, Len: 2, Kind: Numeric},                                  // 132-133 number, no decimals
				{Name: "Einschluss %-Satz", Pos: 134, Len: 5, Kind: Numeric, Decimals: 2},                  // 134-138 number, 2 decimals
				{Name: "Beitrag in Währungseinheiten", Pos: 139, Len: 12, Kind: Numeric, Decimals: 2},      // 139-150 number, 2 decimals
				{Name: "Abweichende Vertragslaufzeit", Pos: 151, Len: 3, Kind: Numeric},                    // 151-153 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 154, Len: 8, Kind: Date},                                // 154-161 date DDMMYYYY, unknown parts as 00
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 162, Len: 12, Kind: Numeric, Decimals: 2}, // 162-173 number, 2 decimals
				{Name: "Risikozuschlag", Pos: 174, Len: 12, Kind: Numeric, Decimals: 2},                    // 174-185 number, 2 decimals
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                     // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                      // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.6.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.6.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Tarifbezeichnung", Pos: 62, Len: 30},                                                             // 62-91 text
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 92, Len: 30},                                             // 92-121 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 122, Len: 8, Kind: Date},                                 // 122-129 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag", Pos: 130, Len: 12, Kind: Numeric, Decimals: 2},                             // 130-141 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 142, Len: 30},                                                           // 142-171 text
				{Name: "Dynamikbeginn", Pos: 172, Len: 8, Kind: Date},                                                    // 172-179 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 180, Len: 3, Kind: Numeric},                                  // 180-182 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 183, Len: 9, Kind: Numeric},         // 183-191 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 192, Len: 5, Kind: Numeric, Decimals: 2},                    // 192-196 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 197, Len: 5, Kind: Numeric, Decimals: 2}, // 197-201 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 202, Len: 5, Kind: Numeric, Decimals: 2}, // 202-206 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 207, Len: 1, Kind: Numeric},                       // 207 number, no decimals
				{Name: "Leerstellen", Pos: 208, Len: 48, Filler: true},                                                   // 208-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                    // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.6.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.6.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                          // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                          // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                            // 62-63 text
				{Name: "Bezugsberechtigt im Leistungsfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Leistungsfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Leistungsfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Leistungsfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 101, Len: 155, Filler: true},                                       // 101-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                         // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.6.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.6.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                    // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                    // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                      // 62-63 text
				{Name: "Anfängliche Unfallsumme", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},                         // 64-75 number, 2 decimals
				{Name: "Änderung der Unfallleistung", Pos: 76, Len: 1, Table: "0220.010.6/8/13"},                        // 76 text, values in table 0220.010.6/8/13
				{Name: "Abstand der Unfalländerungstermine", Pos: 77, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"}, // 77-79 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Unfalländerungs-Prozentsatz", Pos: 80, Len: 5, Kind: Numeric, Decimals: 2},                      // 80-84 number, 2 decimals
				// Supplement S8 at position 85 (release 2013): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Absolute Unfalländerungssumme in Währungseinheiten", Pos: 85, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 85-93 number, decimal places not stated
				// Supplement S8 at position 94 (release 2013): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Nächste Unfallsumme in Währungseinheiten", Pos: 94, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 94-102 number, decimal places not stated
				{Name: "Beginndatum der nächsten Unfallsumme", Pos: 103, Len: 8, Kind: Date},                               // 103-110 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 111, Len: 145, Filler: true},                                                    // 111-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                      // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.6.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.6.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"6"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 6 of this field (subtype 6 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ursprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.7.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.7.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                        // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                        // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                               // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                               // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                             // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                  // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                           // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag in Währungseinheiten", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},        // 90-101 number, 2 decimals
				{Name: "Beitragssumme in Währungseinheiten", Pos: 102, Len: 9, Kind: Numeric},               // 102-110 number, no decimals
				{Name: "Todesfall VS in Währungseinheiten", Pos: 111, Len: 9, Kind: Numeric},                // 111-119 number, no decimals
				{Name: "fallende VS", Pos: 120, Len: 1, Table: "0052/1/18"},                                 // 120 text, values in table 0052/1/18
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 121, Len: 12, Kind: Numeric, Decimals: 2},  // 121-132 number, 2 decimals
				{Name: "Erlebensfall VS II in Währungseinheiten", Pos: 133, Len: 9, Kind: Numeric},          // 133-141 number, no decimals
				{Name: "Tarifbezeichnung", Pos: 142, Len: 20},                                               // 142-161 text
				{Name: "Status", Pos: 162, Len: 1, Table: "anlage-24"},                                      // 162 text, values in table anlage-24
				{Name: "Beitragsfreie Beitragssumme in Währungseinheiten", Pos: 163, Len: 9, Kind: Numeric}, // 163-171 number, no decimals
				{Name: "Beitragsfreie Todesfall VS in Währungseinheiten", Pos: 172, Len: 9, Kind: Numeric},  // 172-180 number, no decimals
				{Name: "Laufzeitverkürzung", Pos: 181, Len: 1, Table: "0052/1/18"},                          // 181 text, values in table 0052/1/18
				{Name: "Gewinnverwendungsart", Pos: 182, Len: 1, Table: "anlage-71"},                        // 182 text, values in table anlage-71
				{Name: "Überschuss gültig ab", Pos: 183, Len: 8, Kind: Date},                                // 183-190 date DDMMYYYY, unknown parts as 00
				{Name: "Risikoeinschränkung", Pos: 191, Len: 1, Table: "0052/1/18"},                         // 191 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 192, Len: 1, Table: "0052/1/18"},                             // 192 text, values in table 0052/1/18
				{Name: "Dynamik %-Satz", Pos: 193, Len: 5, Kind: Numeric, Decimals: 2},                      // 193-197 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 198, Len: 1, Table: "0210.684/1/14"},                  // 198 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 199, Len: 1, Table: "anlage-72"},                        // 199 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 200, Len: 8, Kind: Date},                                         // 200-207 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 208, Len: 8, Kind: Date},                 // 208-215 date DDMMYYYY, unknown parts as 00
				{Name: "Endalter", Pos: 216, Len: 3, Kind: Numeric},                                         // 216-218 number, no decimals
				{Name: "Eintrittsalter", Pos: 219, Len: 2, Kind: Numeric},                                   // 219-220 number, no decimals
				{Name: "Vertrag mit Zuwachsgarantie", Pos: 221, Len: 1, Table: "0052/1/18"},                 // 221 text, values in table 0052/1/18
				{Name: "Rückkaufswert in Währungseinheiten", Pos: 222, Len: 9, Kind: Numeric},               // 222-230 number, no decimals
				{Name: "Rückkaufswert gültig ab", Pos: 231, Len: 6, Kind: Numeric},                          // 231-236 number, no decimals
				{Name: "Todesfall-Leistung in %", Pos: 237, Len: 5, Kind: Numeric, Decimals: 2},             // 237-241 number, 2 decimals
				{Name: "Umtauschrecht", Pos: 242, Len: 1, Table: "0052/1/18"},                               // 242 text, values in table 0052/1/18
				{Name: "Sparvorgang", Pos: 243, Len: 1, Table: "0220.010.13/1/43"},                          // 243 text, values in table 0220.010.13/1/43
				{Name: "gestundet / ausgesetzt bis", Pos: 244, Len: 8, Kind: Date},                          // 244-251 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 252, Len: 4, Filler: true},                                       // 252-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                       // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.7.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.7.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                     // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                     // 61 text
				{Name: "Abweichende Vertragslaufzeit", Pos: 62, Len: 3, Kind: Numeric},                                   // 62-64 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 65, Len: 8, Kind: Date},                                               // 65-72 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 73, Len: 12, Kind: Numeric, Decimals: 2},              // 73-84 number, 2 decimals
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 85, Len: 30},                                             // 85-114 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 115, Len: 8, Kind: Date},                                 // 115-122 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag in Währungseinheiten", Pos: 123, Len: 12, Kind: Numeric, Decimals: 2},        // 123-134 number, 2 decimals
				{Name: "Vertragsbedingung", Pos: 135, Len: 30},                                                           // 135-164 text
				{Name: "Dynamikbeginn", Pos: 165, Len: 8, Kind: Date},                                                    // 165-172 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 173, Len: 3, Kind: Numeric},                                  // 173-175 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 176, Len: 9, Kind: Numeric},         // 176-184 number, no decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 185, Len: 5, Kind: Numeric, Decimals: 2},                    // 185-189 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 190, Len: 5, Kind: Numeric, Decimals: 2}, // 190-194 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 195, Len: 5, Kind: Numeric, Decimals: 2}, // 195-199 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 200, Len: 1, Kind: Numeric},                       // 200 number, no decimals
				{Name: "Leistung bei schwerer Erkrankung", Pos: 201, Len: 1, Table: "0052/1/18"},                         // 201 text, values in table 0052/1/18
				{Name: "Versicherte Erkrankungen", Pos: 202, Len: 30, Table: "0220.010.13/2/26"},                         // 202-231 text, values in table 0220.010.13/2/26
				{Name: "Leistungsbeginn ab", Pos: 232, Len: 4},                                                           // 232-235 text
				{Name: "Beginn Abrufphase", Pos: 236, Len: 8, Kind: Date},                                                // 236-243 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 244, Len: 12, Filler: true},                                                   // 244-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                   // 256 text
			},
		},
		// Record type 0220, part 3, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.7.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "3", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.7.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                         // 61 text
				{Name: "Anlagestrategie", Pos: 62, Len: 30},                                                  // 62-91 text
				{Name: "Erlebensfall VS in Währungseinheiten", Pos: 92, Len: 14, Kind: Numeric, Decimals: 2}, // 92-105 number, 2 decimals
				{Name: "Leerstellen", Pos: 106, Len: 150, Filler: true},                                      // 106-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                        // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.7.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.7.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                         // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                           // 62-63 text
				{Name: "Bezugsberechtigt im Erlebensfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Erlebensfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Erlebensfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Erlebensfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Bezugsberechtigt im Todesfall", Pos: 101, Len: 1, Table: "0220.010.13/6/16"},         // 101 text, values in table 0220.010.13/6/16
				{Name: "Sonstiger Bezugsberechtigter im Todesfall", Pos: 102, Len: 30},                       // 102-131 text
				{Name: "Bezugsrechtanteil im Todesfall", Pos: 132, Len: 5, Kind: Numeric, Decimals: 2},       // 132-136 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Todesfall", Pos: 137, Len: 1, Table: "0052/1/18"},    // 137 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 138, Len: 118, Filler: true},                                      // 138-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                        // 256 number, no decimals
			},
		},
		// Record type 0220, part 8, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.7.8.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "8", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.7.8.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                       // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                       // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                         // 62-63 text
				{Name: "Anfängliche Todesfall VS in Währungseinheiten", Pos: 64, Len: 9, Kind: Numeric},                    // 64-72 number, no decimals
				{Name: "Änderung der Todesfallleistung", Pos: 73, Len: 1, Table: "0220.010.13/8/13"},                       // 73 text, values in table 0220.010.13/8/13
				{Name: "Abstand der Todesfalländerungstermine", Pos: 74, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"}, // 74-76 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Todesfalländerungs-Prozentsatz", Pos: 77, Len: 5, Kind: Numeric, Decimals: 2},                      // 77-81 number, 2 decimals
				{Name: "Absolute Todesfalländerungssumme in Währungseinheiten", Pos: 82, Len: 9, Kind: Numeric},            // 82-90 number, no decimals
				{Name: "Nächste Todesfall VS in Währungseinheiten", Pos: 91, Len: 9, Kind: Numeric},                        // 91-99 number, no decimals
				{Name: "Beginndatum der nächsten Todesfall VS", Pos: 100, Len: 8, Kind: Date},                              // 100-107 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 108 (release 2013): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Anfängliche Beitragssumme in Währungseinheiten", Pos: 108, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 108-116 number, decimal places not stated
				{Name: "Änderung der Beitragssumme", Pos: 117, Len: 1, Table: "0220.010.7/8/20"},                                  // 117 text, values in table 0220.010.7/8/20
				{Name: "Abstand der Beitragssummenänderungstermine", Pos: 118, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},  // 118-120 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Beitragssummenänderungs-Prozentsatz", Pos: 121, Len: 5, Kind: Numeric, Decimals: 2},                       // 121-125 number, 2 decimals
				// Supplement S8 at position 126 (release 2013): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Absolute Beitragssummenänderungssumme in Währungseinheiten", Pos: 126, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 126-134 number, decimal places not stated
				// Supplement S8 at position 135 (release 2013): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Nächste Beitragssumme in Währungseinheiten", Pos: 135, Len: 9, Kind: Numeric, DecimalsUnstated: true}, // 135-143 number, decimal places not stated
				{Name: "Beginndatum der nächsten Beitragssumme", Pos: 144, Len: 8, Kind: Date},                                // 144-151 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 152, Len: 104, Filler: true},                                                       // 152-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                         // 256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.7.9.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "9", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.7.9.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"7"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 7 of this field (subtype 7 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                             // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                             // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                               // 62-63 text
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2},  // 64-75 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 88, Len: 1, Table: "0220.010.13/9/14"},                                              // 88 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 89, Len: 2},                                                                        // 89-90 text
				{Name: "Buchungskennzeichen", Pos: 91, Len: 2, Table: "0220.010.13/9/16"},                                        // 91-92 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},               // 93-104 number, 2 decimals
				{Name: "Haftung ab", Pos: 105, Len: 8, Kind: Date},                                                               // 105-112 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 113, Len: 8, Kind: Date},                                                              // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Ürsprüngliches Haftungsbeginndatum", Pos: 121, Len: 8, Kind: Date},                                       // 121-128 date DDMMYYYY, unknown parts as 00
				{Name: "Provisionspflichtige Beitragssumme in Währungseinheiten", Pos: 129, Len: 12, Kind: Numeric, Decimals: 2}, // 129-140 number, 2 decimals
				{Name: "Provisionspflichtige Wertungssumme in Währungseinheiten", Pos: 141, Len: 12, Kind: Numeric, Decimals: 2}, // 141-152 number, 2 decimals
				{Name: "Wertungsbasis", Pos: 153, Len: 1, Table: "0220.010.13/9/14"},                                             // 153 text, values in table 0220.010.13/9/14
				{Name: "Wertungsmodell", Pos: 154, Len: 2},                                                                       // 154-155 text
				{Name: "Buchungskennzeichen", Pos: 156, Len: 2, Table: "0220.010.13/9/16"},                                       // 156-157 text, values in table 0220.010.13/9/16
				{Name: "Haftungswertungssumme in Währungseinheiten", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2},              // 158-169 number, 2 decimals
				{Name: "Haftung ab", Pos: 170, Len: 8, Kind: Date},                                                               // 170-177 date DDMMYYYY, unknown parts as 00
				{Name: "Haftung bis", Pos: 178, Len: 8, Kind: Date},                                                              // 178-185 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 186, Len: 70, Filler: true},                                                           // 186-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                            // 256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.9.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.9.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                                                      // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                                                      // 61 text
				{Name: "Beginn", Pos: 62, Len: 8, Kind: Date},                                                                                             // 62-69 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf", Pos: 70, Len: 8, Kind: Date},                                                                                             // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Änderung", Pos: 78, Len: 8, Kind: Date},                                                                                           // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Vertragslaufzeit", Pos: 86, Len: 3, Kind: Numeric},                                                                                // 86-88 number, no decimals
				{Name: "Vertragsart", Pos: 89, Len: 1, Table: "0220.010.13/1/15"},                                                                         // 89 text, values in table 0220.010.13/1/15
				{Name: "Beitrag", Pos: 90, Len: 12, Kind: Numeric, Decimals: 2},                                                                           // 90-101 number, 2 decimals
				{Name: "Tarifbezeichnung", Pos: 102, Len: 20},                                                                                             // 102-121 text
				{Name: "Status", Pos: 122, Len: 1, Table: "anlage-24"},                                                                                    // 122 text, values in table anlage-24
				{Name: "Gewinnverwendungsart", Pos: 123, Len: 1, Table: "anlage-71"},                                                                      // 123 text, values in table anlage-71
				{Name: "Überschuss gültig ab", Pos: 124, Len: 8, Kind: Date},                                                                              // 124-131 date DDMMYYYY, unknown parts as 00
				{Name: "Risikoeinschränkung", Pos: 132, Len: 1, Table: "0052/1/18"},                                                                       // 132 text, values in table 0052/1/18
				{Name: "Risikozuschläge", Pos: 133, Len: 1, Table: "0052/1/18"},                                                                           // 133 text, values in table 0052/1/18
				{Name: "Dynamik %-Satz", Pos: 134, Len: 5, Kind: Numeric, Decimals: 2},                                                                    // 134-138 number, 2 decimals
				{Name: "Erhöhungsbasis Dynamik", Pos: 139, Len: 1, Table: "0210.684/1/14"},                                                                // 139 text, values in table 0210.684/1/14
				{Name: "Erhöhungsart Dynamik", Pos: 140, Len: 1, Table: "anlage-72"},                                                                      // 140 text, values in table anlage-72
				{Name: "Dynamikstop", Pos: 141, Len: 8, Kind: Date},                                                                                       // 141-148 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der letzten positiven Dynamik", Pos: 149, Len: 8, Kind: Date},                                                               // 149-156 date DDMMYYYY, unknown parts as 00
				{Name: "Rückkaufswert in Währungseinheiten", Pos: 157, Len: 12, Kind: Numeric, Decimals: 2},                                               // 157-168 number, 2 decimals
				{Name: "Rückkaufswert gültig ab", Pos: 169, Len: 6, Kind: Numeric},                                                                        // 169-174 number, no decimals
				{Name: "Guthaben Divid. Ansammlung in Währungseinheiten", Pos: 175, Len: 12, Kind: Numeric, Decimals: 2},                                  // 175-186 number, 2 decimals
				{Name: "Beginn der Rentenzahlung", Pos: 187, Len: 8, Kind: Date},                                                                          // 187-194 date DDMMYYYY, unknown parts as 00
				{Name: "Mindestlaufzeit", Pos: 195, Len: 2, Kind: Numeric},                                                                                // 195-196 number, no decimals
				{Name: "Rückgewähr bei Tod", Pos: 197, Len: 1, Table: "0052/1/18"},                                                                        // 197 text, values in table 0052/1/18
				{Name: "Jahresrente in Währungseinheiten", Pos: 198, Len: 12, Kind: Numeric, Decimals: 2},                                                 // 198-209 number, 2 decimals
				{Name: "Kapitalzahlungssumme in Währungseinheiten", Pos: 210, Len: 12, Kind: Numeric, Decimals: 2},                                        // 210-221 number, 2 decimals
				{Name: "Witwen-/Witwerrente %", Pos: 222, Len: 5, Kind: Numeric, Decimals: 2},                                                             // 222-226 number, 2 decimals
				{Name: "technische Witwe/Witwer % (im Rahmen einer Gesellschafter/Gesschäftsführer-Vers.)", Pos: 227, Len: 5, Kind: Numeric, Decimals: 2}, // 227-231 number, 2 decimals
				{Name: "Waisenrente %", Pos: 232, Len: 5, Kind: Numeric, Decimals: 2},                                                                     // 232-236 number, 2 decimals
				{Name: "technische Waise % (im Rahmen einer Gesellschafter/Gesschäftsführer-Vers.)", Pos: 237, Len: 5, Kind: Numeric, Decimals: 2},        // 237-241 number, 2 decimals
				{Name: "Schlussalter des Waisen", Pos: 242, Len: 2, Kind: Numeric},                                                                        // 242-243 number, no decimals
				{Name: "Auslösung der Leistung", Pos: 244, Len: 1, Table: "0220.010.2/1/41"},                                                              // 244 text, values in table 0220.010.2/1/41
				{Name: "Zahlung der Witwen-/Witwerrente bis", Pos: 245, Len: 1, Table: "0220.010.2/1/42"},                                                 // 245 text, values in table 0220.010.2/1/42
				{Name: "Endalter", Pos: 246, Len: 3, Kind: Numeric},                                                                                       // 246-248 number, no decimals
				{Name: "Eintrittsalter", Pos: 249, Len: 2, Kind: Numeric},                                                                                 // 249-250 number, no decimals
				{Name: "Umtauschrecht", Pos: 251, Len: 1, Table: "0052/1/18"},                                                                             // 251 text, values in table 0052/1/18
				{Name: "Stundung", Pos: 252, Len: 1, Table: "0052/1/18"},                                                                                  // 252 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 253, Len: 3, Filler: true},                                                                                     // 253-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                                                     // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.9.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "2", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.9.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                           // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                           // 61 text
				{Name: "Abweichende Vertragslaufzeit", Pos: 62, Len: 3, Kind: Numeric},                                         // 62-64 number, no decimals
				{Name: "Abweichender Ablauf", Pos: 65, Len: 8, Kind: Date},                                                     // 65-72 date DDMMYYYY, unknown parts as 00
				{Name: "Nettobeitrag in Währungseinheiten", Pos: 73, Len: 12, Kind: Numeric, Decimals: 2},                      // 73-84 number, 2 decimals
				{Name: "Risikozuschlag in Währungseinheiten", Pos: 85, Len: 12, Kind: Numeric, Decimals: 2},                    // 85-96 number, 2 decimals
				{Name: "Rentenzahlweise", Pos: 97, Len: 1, Table: "anlage-14"},                                                 // 97 text, values in table anlage-14
				{Name: "Beitragsrückgewähr", Pos: 98, Len: 1, Table: "0220.010.2/2/16"},                                        // 98 text, values in table 0220.010.2/2/16
				{Name: "Mitzuversichernde Person", Pos: 99, Len: 30},                                                           // 99-128 text
				{Name: "Geburtsdatum der mitzuversichernden Person", Pos: 129, Len: 8, Kind: Date},                             // 129-136 date DDMMYYYY, unknown parts as 00
				{Name: "Geschlecht der mitzuversichernden Person", Pos: 137, Len: 1, Table: "0100/1/25"},                       // 137 text, values in table 0100/1/25
				{Name: "Tarifbezeichnung des Folgetarifs", Pos: 138, Len: 30},                                                  // 138-167 text
				{Name: "Umstellungsdatum des Folgetarifs", Pos: 168, Len: 8, Kind: Date},                                       // 168-175 date DDMMYYYY, unknown parts as 00
				{Name: "Zukünftiger Beitrag in Währungseinheiten", Pos: 176, Len: 12, Kind: Numeric, Decimals: 2},              // 176-187 number, 2 decimals
				{Name: "Dynamikbeginn", Pos: 188, Len: 8, Kind: Date},                                                          // 188-195 date DDMMYYYY, unknown parts as 00
				{Name: "Abweichendes Dynamikendalter", Pos: 196, Len: 3, Kind: Numeric},                                        // 196-198 number, no decimals
				{Name: "Absoluter Dynamikerhöhungsbetrag in Währungseinheiten", Pos: 199, Len: 12, Kind: Numeric, Decimals: 2}, // 199-210 number, 2 decimals
				{Name: "Anteiliger Dynamikprozentsatz", Pos: 211, Len: 5, Kind: Numeric, Decimals: 2},                          // 211-215 number, 2 decimals
				{Name: "Vereinbarter Dynamikmindestanpassungsprozentsatz", Pos: 216, Len: 5, Kind: Numeric, Decimals: 2},       // 216-220 number, 2 decimals
				{Name: "Vereinbarter Dynamikmaximalanpassungsprozentsatz", Pos: 221, Len: 5, Kind: Numeric, Decimals: 2},       // 221-225 number, 2 decimals
				{Name: "Anzahl verbleibende Dynamikwidersprüche", Pos: 226, Len: 1, Kind: Numeric},                             // 226 number, no decimals
				{Name: "Beginn Abrufphase", Pos: 227, Len: 8, Kind: Date},                                                      // 227-234 date DDMMYYYY, unknown parts as 00
				{Name: "Jahresrente in Währungseinheiten", Pos: 235, Len: 14, Kind: Numeric, Decimals: 2},                      // 235-248 number, 2 decimals
				{Name: "Leerstellen", Pos: 249, Len: 7, Filler: true},                                                          // 249-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                          // 256 number, no decimals
			},
		},
		// Record type 0220, part 3, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.9.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "3", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.9.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                                         // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                                         // 61 text
				{Name: "Vertragsbedingung", Pos: 62, Len: 30},                                                                                // 62-91 text
				{Name: "Leistung bei schwerer Erkrankung", Pos: 92, Len: 1, Table: "0052/1/18"},                                              // 92 text, values in table 0052/1/18
				{Name: "Versicherte Erkrankungen", Pos: 93, Len: 30, Table: "0220.010.13/2/26"},                                              // 93-122 text, values in table 0220.010.13/2/26
				{Name: "Leistungsbeginn ab", Pos: 123, Len: 4},                                                                               // 123-126 text
				{Name: "Kapitalzahlungssumme in Währungseinheiten zum Beginn der Abrufphase", Pos: 127, Len: 14, Kind: Numeric, Decimals: 2}, // 127-140 number, 2 decimals
				{Name: "Garantierte Fondsjahresrente zum Ablauf (inkl. Abrufphase)", Pos: 141, Len: 14, Kind: Numeric, Decimals: 2},          // 141-154 number, 2 decimals
				{Name: "Garantierte Fondsjahresrente zum Beginn der Abrufphase", Pos: 155, Len: 14, Kind: Numeric, Decimals: 2},              // 155-168 number, 2 decimals
				{Name: "Aktuelle Fondsjahresrente zum Ablauf (inkl. Abrufphase)", Pos: 169, Len: 14, Kind: Numeric, Decimals: 2},             // 169-182 number, 2 decimals
				{Name: "Aktuelle Fondsjahresrente zum Beginn der Abrufphase", Pos: 183, Len: 14, Kind: Numeric, Decimals: 2},                 // 183-196 number, 2 decimals
				{Name: "Anlagestrategie", Pos: 197, Len: 30},                                                                                 // 197-226 text
				{Name: "Beitragssumme in Währungseinheiten", Pos: 227, Len: 14, Kind: Numeric, Decimals: 2},                                  // 227-240 number, 2 decimals
				{Name: "Leerstellen", Pos: 241, Len: 15, Filler: true},                                                                       // 241-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                                       // 256 text
			},
		},
		// Record type 0220, part 4, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.9.1.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "4", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.9.1.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                           // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                           // 61 text
				{Name: "Teilkapitalisierung", Pos: 62, Len: 1, Table: "0052/1/18"},                             // 62 text, values in table 0052/1/18
				{Name: "Todesfallleistung in Währungseinheiten", Pos: 63, Len: 14, Kind: Numeric, Decimals: 2}, // 63-76 number, 2 decimals
				{Name: "Eingerechnete Zulage", Pos: 77, Len: 14, Kind: Numeric, Decimals: 2},                   // 77-90 number, 2 decimals
				{Name: "Einrechnungsjahr", Pos: 91, Len: 4, Kind: Numeric},                                     // 91-94 number, no decimals
				// Supplement S8 at position 95 (release 2013): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Jahresrente inkl. Gewinnbeteiligung in WE", Pos: 95, Len: 14, Kind: Numeric, Decimals: 2}, // 95-108 number, 2 decimals
				// Supplement S8 at position 109 (release 2013): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Kapitalzahlungssumme inkl. Gewinnbeteiligung in WE", Pos: 109, Len: 14, Kind: Numeric, Decimals: 2}, // 109-122 number, 2 decimals
				{Name: "Termin der Berechnung", Pos: 123, Len: 6, Kind: Numeric},                                            // 123-128 number, no decimals
				// Supplement S8 at position 129 (release 2013): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Altersvorsorgevermögen", Pos: 129, Len: 14, Kind: Numeric, Decimals: 2},     // 129-142 number, 2 decimals
				{Name: "Beitragsgarantie in Prozent", Pos: 143, Len: 5, Kind: Numeric, Decimals: 2}, // 143-147 number, 2 decimals
				{Name: "Dauerzulagenantrag", Pos: 148, Len: 1, Table: "0052/1/18"},                  // 148 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 149, Len: 107, Filler: true},                             // 149-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                               // 256 number, no decimals
			},
		},
		// Record type 0220, part 6, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.9.6.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "6", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.9.6.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                         // 60 text
				{Name: "lfd.Nummer zur Wagnisart", Pos: 61, Len: 1},                                          // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                           // 62-63 text
				{Name: "Bezugsberechtigt im Erlebensfall", Pos: 64, Len: 1, Table: "0220.010.13/6/12"},       // 64 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Erlebensfall", Pos: 65, Len: 30},                     // 65-94 text
				{Name: "Bezugsrechtanteil im Erlebensfall", Pos: 95, Len: 5, Kind: Numeric, Decimals: 2},     // 95-99 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Erlebensfall", Pos: 100, Len: 1, Table: "0052/1/18"}, // 100 text, values in table 0052/1/18
				{Name: "Bezugsberechtigt im Todesfall", Pos: 101, Len: 1, Table: "0220.010.13/6/16"},         // 101 text, values in table 0220.010.13/6/16
				{Name: "Sonstiger Bezugsberechtigter im Todesfall", Pos: 102, Len: 30},                       // 102-131 text
				{Name: "Bezugsrechtanteil im Todesfall", Pos: 132, Len: 5, Kind: Numeric, Decimals: 2},       // 132-136 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Todesfall", Pos: 137, Len: 1, Table: "0052/1/18"},    // 137 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 138, Len: 118, Filler: true},                                      // 138-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                        // 256 number, no decimals
			},
		},
		// Record type 0220, part 7, line of business 010, version 2.0. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.9.7.htm
		{
			RecordType: "0220", LineOfBusiness: "010", Part: "7", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.010.9.7.htm",
			Discriminators: []Discriminator{
				{Pos: 60, Values: []string{"9"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17}, // 43-59 text
				// Supplement S1 at position 60 (release 2013): values 9 of this field (subtype 9 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                                  // 60 text
				{Name: "lfd. Nummer zur Wagnisart", Pos: 61, Len: 1},                                                  // 61 text
				{Name: "Lfd. Nummer der Satzart", Pos: 62, Len: 2},                                                    // 62-63 text
				{Name: "Nächste Auszahlungssumme in Währungseinheiten", Pos: 64, Len: 12, Kind: Numeric, Decimals: 2}, // 64-75 number, 2 decimals
				{Name: "Nächster Auszahlungstermin", Pos: 76, Len: 8, Kind: Date},                                     // 76-83 date DDMMYYYY, unknown parts as 00
				{Name: "Auszahlungsweise", Pos: 84, Len: 3, Kind: Numeric, Table: "0220.010.13/7/14"},                 // 84-86 number, no decimals, values in table 0220.010.13/7/14
				{Name: "Anzahl der Auszahlungen", Pos: 87, Len: 2, Kind: Numeric},                                     // 87-88 number, no decimals
				{Name: "Leerstellen", Pos: 89, Len: 167, Filler: true},                                                // 89-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                 // 256 number, no decimals
			},
		},
	}
}

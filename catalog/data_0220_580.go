// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_580 returns the layouts of 0220_580 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_580() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 580, version 1.2. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.580.01.htm
		{
			RecordType: "0220", LineOfBusiness: "580", Part: "1", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.580.01.htm",
			Discriminators: []Discriminator{
				{Pos: 44, Values: []string{"0", "1"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10}, // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},     // 43 number, no decimals
				// Supplement S1 at position 44 (release 2023): values 0, 1 of this field (subtype 01 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Art", Pos: 44, Len: 1, Table: "0220.580.01/1/9"},                                          // 44 text, values in table 0220.580.01/1/9
				{Name: "Währungsschlüssel", Pos: 45, Len: 3, Table: "anlage-3"},                                   // 45-47 text, values in table anlage-3
				{Name: "Letzter Stichtag", Pos: 48, Len: 8, Kind: Date},                                           // 48-55 date DDMMYYYY, unknown parts as 00
				{Name: "Bewertungszahl letzter Stichtag", Pos: 56, Len: 7, Kind: Numeric, Decimals: 4},            // 56-62 number, 4 decimals
				{Name: "Bewertungszahl vorletzter Stichtag", Pos: 63, Len: 7, Kind: Numeric, Decimals: 4},         // 63-69 number, 4 decimals
				{Name: "BWZ-Zuwachs zum nächsten Stichtag", Pos: 70, Len: 7, Kind: Numeric, Decimals: 4},          // 70-76 number, 4 decimals
				{Name: "Regelsparbeitrag", Pos: 77, Len: 4, Kind: Numeric, Decimals: 2},                           // 77-80 number, 2 decimals
				{Name: "Besparung", Pos: 81, Len: 1, Table: "0220.580.01/1/16"},                                   // 81 text, values in table 0220.580.01/1/16
				{Name: "Anspargrad in Prozent", Pos: 82, Len: 5, Kind: Numeric, Decimals: 2},                      // 82-86 number, 2 decimals
				{Name: "Differenzbetrag bis zur Mindesansparung", Pos: 87, Len: 12, Kind: Numeric, Decimals: 2},   // 87-98 number, 2 decimals
				{Name: "Wohnungsbauprämie verbucht aufgelaufen", Pos: 99, Len: 7, Kind: Numeric, Decimals: 2},     // 99-105 number, 2 decimals
				{Name: "Wohnungsbauprämie Anspruch aufgelaufen", Pos: 106, Len: 7, Kind: Numeric, Decimals: 2},    // 106-112 number, 2 decimals
				{Name: "Jahr letzte gewährte Wohnungsbauprämie", Pos: 113, Len: 4, Kind: Numeric},                 // 113-116 number, no decimals
				{Name: "Mindestansparung erreicht", Pos: 117, Len: 8, Kind: Date},                                 // 117-124 date DDMMYYYY, unknown parts as 00
				{Name: "Zuteilung", Pos: 125, Len: 8, Kind: Date},                                                 // 125-132 date DDMMYYYY, unknown parts as 00
				{Name: "Zuteilungsangebot", Pos: 133, Len: 8, Kind: Date},                                         // 133-140 date DDMMYYYY, unknown parts as 00
				{Name: "Zuteilungsannahme", Pos: 141, Len: 8, Kind: Date},                                         // 141-148 date DDMMYYYY, unknown parts as 00
				{Name: "Zuteilungswiderruf", Pos: 149, Len: 8, Kind: Date},                                        // 149-156 date DDMMYYYY, unknown parts as 00
				{Name: "Zuteilungssperre", Pos: 157, Len: 8, Kind: Date},                                          // 157-164 date DDMMYYYY, unknown parts as 00
				{Name: "Tatsächliche Bewertungszahl bei Zuteilung", Pos: 165, Len: 7, Kind: Numeric, Decimals: 4}, // 165-171 number, 4 decimals
				{Name: "Ablauf Bindefrist WOP/VL", Pos: 172, Len: 8, Kind: Date},                                  // 172-179 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf steuerliche Bindung", Pos: 180, Len: 8, Kind: Date},                                // 180-187 date DDMMYYYY, unknown parts as 00
				{Name: "Vorgerechneter Zins für das laufende Jahr", Pos: 188, Len: 8, Kind: Numeric, Decimals: 2}, // 188-195 number, 2 decimals
				{Name: "Währungsschlüssel der Bewertung Zahlung", Pos: 196, Len: 3, Table: "anlage-3"},            // 196-198 text, values in table anlage-3
				{Name: "Zinsdifferenz zum Vorjahr", Pos: 199, Len: 8, Kind: Numeric, Decimals: 2},                 // 199-206 number, 2 decimals
				{Name: "Vorgerechnete Zinsdifferenz lfd. Jahr", Pos: 207, Len: 8, Kind: Numeric, Decimals: 2},     // 207-214 number, 2 decimals
				{Name: "Vertragsänderung", Pos: 215, Len: 8, Kind: Date},                                          // 215-222 date DDMMYYYY, unknown parts as 00
				{Name: "Art der Vertragsänderung", Pos: 223, Len: 1, Table: "0220.580.01/1/36"},                   // 223 text, values in table 0220.580.01/1/36
				{Name: "Leerstellen", Pos: 224, Len: 33, Filler: true},                                            // 224-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 580, version 1.2. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.580.01.htm
		{
			RecordType: "0220", LineOfBusiness: "580", Part: "2", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.580.01.htm",
			Discriminators: []Discriminator{
				{Pos: 44, Values: []string{"0", "1"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10}, // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},     // 43 number, no decimals
				// Supplement S1 at position 44 (release 2023): values 0, 1 of this field (subtype 01 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Art", Pos: 44, Len: 1, Table: "0220.580.01/1/9"},                                   // 44 text, values in table 0220.580.01/1/9
				{Name: "Währungsschlüssel", Pos: 45, Len: 3, Table: "anlage-3"},                            // 45-47 text, values in table anlage-3
				{Name: "Begünstigte Aufwendungen lfd. Jahr", Pos: 48, Len: 12, Kind: Numeric, Decimals: 2}, // 48-59 number, 2 decimals
				{Name: "Begünstigte Aufwendungen Vorjahr", Pos: 60, Len: 12, Kind: Numeric, Decimals: 2},   // 60-71 number, 2 decimals
				{Name: "Sparzahlungen lfd. Jahr", Pos: 72, Len: 12, Kind: Numeric, Decimals: 2},            // 72-83 number, 2 decimals
				{Name: "Name Abtretungsgläubiger", Pos: 84, Len: 30},                                       // 84-113 text
				{Name: "Zugeteiltes Guthaben", Pos: 114, Len: 12, Kind: Numeric, Decimals: 2},              // 114-125 number, 2 decimals
				{Name: "Ausgezahltes Guthaben", Pos: 126, Len: 12, Kind: Numeric, Decimals: 2},             // 126-137 number, 2 decimals
				{Name: "Restguthaben", Pos: 138, Len: 12, Kind: Numeric, Decimals: 2},                      // 138-149 number, 2 decimals
				{Name: "Leerstellen", Pos: 150, Len: 107, Filler: true},                                    // 150-256 filler, blank
			},
		},
		// Record type 0220, part 3, line of business 580, version 1.2. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.580.01.htm
		{
			RecordType: "0220", LineOfBusiness: "580", Part: "3", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.580.01.htm",
			Discriminators: []Discriminator{
				{Pos: 44, Values: []string{"0", "1"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10}, // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},     // 43 number, no decimals
				// Supplement S1 at position 44 (release 2023): values 0, 1 of this field (subtype 01 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Art", Pos: 44, Len: 1, Table: "0220.580.01/1/9"},                        // 44 text, values in table 0220.580.01/1/9
				{Name: "Berufsgruppe", Pos: 45, Len: 2, Kind: Numeric, Table: "anlage-90"},      // 45-46 number, no decimals, values in table anlage-90
				{Name: "gültig ab", Pos: 47, Len: 8, Kind: Date},                                // 47-54 date DDMMYYYY, unknown parts as 00
				{Name: "gültig bis", Pos: 55, Len: 8, Kind: Date},                               // 55-62 date DDMMYYYY, unknown parts as 00
				{Name: "Erteilter Freibetrag", Pos: 63, Len: 10, Kind: Numeric, Decimals: 2},    // 63-72 number, 2 decimals
				{Name: "Vertragsart", Pos: 73, Len: 30},                                         // 73-102 text
				{Name: "Produktvariante", Pos: 103, Len: 30},                                    // 103-132 text
				{Name: "Kontoart", Pos: 133, Len: 30},                                           // 133-162 text
				{Name: "VL Gesamt", Pos: 163, Len: 12, Kind: Numeric, Decimals: 2},              // 163-174 number, 2 decimals
				{Name: "Datum der Bewertungszahl", Pos: 175, Len: 8, Kind: Date},                // 175-182 date DDMMYYYY, unknown parts as 00
				{Name: "Bewertungszahl aktuell", Pos: 183, Len: 10, Kind: Numeric, Decimals: 4}, // 183-192 number, 4 decimals
				{Name: "Voraussichtlicher Zuteilungstermin", Pos: 193, Len: 8, Kind: Date},      // 193-200 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der Wiedergeltendmachung", Pos: 201, Len: 8, Kind: Date},          // 201-208 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der ersten Auszahlung", Pos: 209, Len: 8, Kind: Date},             // 209-216 date DDMMYYYY, unknown parts as 00
				{Name: "Effektivzins in Prozent", Pos: 217, Len: 5, Kind: Numeric, Decimals: 3}, // 217-221 number, 3 decimals
				{Name: "Leerstellen", Pos: 222, Len: 35, Filler: true},                          // 222-256 filler, blank
			},
		},
		// Record type 0220, part 4, line of business 580, version 1.2. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.580.01.htm
		{
			RecordType: "0220", LineOfBusiness: "580", Part: "4", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.580.01.htm",
			Discriminators: []Discriminator{
				{Pos: 44, Values: []string{"0", "1"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10}, // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},     // 43 number, no decimals
				// Supplement S1 at position 44 (release 2023): values 0, 1 of this field (subtype 01 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Art", Pos: 44, Len: 1, Table: "0220.580.01/1/9"},                                   // 44 text, values in table 0220.580.01/1/9
				{Name: "Monatlicher Sparbeitrag", Pos: 45, Len: 12, Kind: Numeric, Decimals: 2},            // 45-56 number, 2 decimals
				{Name: "Sondertilgung", Pos: 57, Len: 14, Kind: Numeric, Decimals: 2},                      // 57-70 number, 2 decimals
				{Name: "Mahnstufe", Pos: 71, Len: 1, Table: "0220.570/1/22"},                               // 71 text, values in table 0220.570/1/22
				{Name: "Kontostand Vorjahr", Pos: 72, Len: 14, Kind: Numeric, Decimals: 2},                 // 72-85 number, 2 decimals
				{Name: "Vorzeichen Kontostand Vorjahr", Pos: 86, Len: 1, Table: "0210.580/1/24"},           // 86 text, values in table 0210.580/1/24
				{Name: "Leistungsstand Tilgerkonto", Pos: 87, Len: 14, Kind: Numeric, Decimals: 2},         // 87-100 number, 2 decimals
				{Name: "Vorzeichen Leistungsstand Tilgerkonto", Pos: 101, Len: 1, Table: "0210.580/1/24"},  // 101 text, values in table 0210.580/1/24
				{Name: "erteilte Nichtveranlagungsbescheinigung gültig bis", Pos: 102, Len: 8, Kind: Date}, // 102-109 date DDMMYYYY, unknown parts as 00
				{Name: "Zinsrhythmus", Pos: 110, Len: 1, Kind: Numeric, Table: "0220.570/2/15"},            // 110 number, no decimals, values in table 0220.570/2/15
				{Name: "Zinsfälligkeit", Pos: 111, Len: 1, Kind: Numeric, Table: "0220.570/2/16"},          // 111 number, no decimals, values in table 0220.570/2/16
				{Name: "Tilgungsrhythmus", Pos: 112, Len: 1, Kind: Numeric, Table: "0220.570/2/15"},        // 112 number, no decimals, values in table 0220.570/2/15
				{Name: "Tilgungsfälligkeit", Pos: 113, Len: 1, Kind: Numeric, Table: "0220.570/2/16"},      // 113 number, no decimals, values in table 0220.570/2/16
				{Name: "Rückstand", Pos: 114, Len: 14, Kind: Numeric, Decimals: 2, AlwaysNegative: true},   // 114-127 number, 2 decimals, always negative
				{Name: "Mahnung / Kündigung", Pos: 128, Len: 30},                                           // 128-157 text
				{Name: "Risiko-LV-Nummer", Pos: 158, Len: 17},                                              // 158-174 text
				{Name: "Bereitgestelltes Darlehen", Pos: 175, Len: 14, Kind: Numeric, Decimals: 2},         // 175-188 number, 2 decimals
				{Name: "Kennzeichen Kontogebühr", Pos: 189, Len: 1, Table: "0052/1/18"},                    // 189 text, values in table 0052/1/18
				{Name: "Höhe der Kontogebühr / Jahr", Pos: 190, Len: 10, Kind: Numeric, Decimals: 2},       // 190-199 number, 2 decimals
				{Name: "Bezieher Kundenzeitschrift", Pos: 200, Len: 1, Table: "0052/1/18"},                 // 200 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 201, Len: 56, Filler: true},                                     // 201-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 580, version 1.2. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.580.2.htm
		{
			RecordType: "0220", LineOfBusiness: "580", Part: "1", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.580.2.htm",
			Discriminators: []Discriminator{
				{Pos: 44, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10}, // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},     // 43 number, no decimals
				// Supplement S1 at position 44 (release 2023): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Art", Pos: 44, Len: 1, Table: "0220.580.01/1/9"},                          // 44 text, values in table 0220.580.01/1/9
				{Name: "Währungsschlüssel", Pos: 45, Len: 3, Table: "anlage-3"},                   // 45-47 text, values in table anlage-3
				{Name: "Bereitstellungsbeginn", Pos: 48, Len: 8, Kind: Date},                      // 48-55 date DDMMYYYY, unknown parts as 00
				{Name: "Bereitstellungssumme", Pos: 56, Len: 12, Kind: Numeric, Decimals: 2},      // 56-67 number, 2 decimals
				{Name: "Bereitstellungszinssatz", Pos: 68, Len: 4, Kind: Numeric, Decimals: 2},    // 68-71 number, 2 decimals
				{Name: "Anfangsdarlehen", Pos: 72, Len: 12, Kind: Numeric, Decimals: 2},           // 72-83 number, 2 decimals
				{Name: "Zins- und Tilgungsrate", Pos: 84, Len: 9, Kind: Numeric, Decimals: 2},     // 84-92 number, 2 decimals
				{Name: "Tilgungsdynamik", Pos: 93, Len: 4, Kind: Numeric, Decimals: 2},            // 93-96 number, 2 decimals
				{Name: "Feste Tilgungsdynamik", Pos: 97, Len: 9, Kind: Numeric, Decimals: 2},      // 97-105 number, 2 decimals
				{Name: "Tilgungsbeginn", Pos: 106, Len: 8, Kind: Date},                            // 106-113 date DDMMYYYY, unknown parts as 00
				{Name: "Risikolebensversicherung", Pos: 114, Len: 1, Table: "0052/1/18"},          // 114 text, values in table 0052/1/18
				{Name: "Lebensversicherung abgetreten", Pos: 115, Len: 1, Table: "0052/1/18"},     // 115 text, values in table 0052/1/18
				{Name: "Disagio", Pos: 116, Len: 5, Kind: Numeric, Decimals: 3},                   // 116-120 number, 3 decimals
				{Name: "Darlehensgebühr", Pos: 121, Len: 5, Kind: Numeric, Decimals: 3},           // 121-125 number, 3 decimals
				{Name: "Ausgezahltes Darlehen", Pos: 126, Len: 12, Kind: Numeric, Decimals: 2},    // 126-137 number, 2 decimals
				{Name: "Restdarlehen", Pos: 138, Len: 12, Kind: Numeric, Decimals: 2},             // 138-149 number, 2 decimals
				{Name: "Beginn Tilgungsstreckung", Pos: 150, Len: 8, Kind: Date},                  // 150-157 date DDMMYYYY, unknown parts as 00
				{Name: "Betrag Tilgungsstreckung", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2}, // 158-169 number, 2 decimals
				{Name: "Grundpfandrechtliche Abtretung", Pos: 170, Len: 1, Table: "0052/1/18"},    // 170 text, values in table 0052/1/18
				{Name: "Art der Abtretung", Pos: 171, Len: 2, Table: "0220.580.2/1/28"},           // 171-172 text, values in table 0220.580.2/1/28
				{Name: "Leerstellen", Pos: 173, Len: 84, Filler: true},                            // 173-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 580, version 1.2. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.580.2.htm
		{
			RecordType: "0220", LineOfBusiness: "580", Part: "2", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.580.2.htm",
			Discriminators: []Discriminator{
				{Pos: 44, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10}, // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},     // 43 number, no decimals
				// Supplement S1 at position 44 (release 2023): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Art", Pos: 44, Len: 1, Table: "0220.580.01/1/9"},                        // 44 text, values in table 0220.580.01/1/9
				{Name: "Berufsgruppe", Pos: 45, Len: 2, Kind: Numeric, Table: "anlage-90"},      // 45-46 number, no decimals, values in table anlage-90
				{Name: "gültig ab", Pos: 47, Len: 8, Kind: Date},                                // 47-54 date DDMMYYYY, unknown parts as 00
				{Name: "gültig bis", Pos: 55, Len: 8, Kind: Date},                               // 55-62 date DDMMYYYY, unknown parts as 00
				{Name: "Erteilter Freibetrag", Pos: 63, Len: 10, Kind: Numeric, Decimals: 2},    // 63-72 number, 2 decimals
				{Name: "Vertragsart", Pos: 73, Len: 30},                                         // 73-102 text
				{Name: "Produktvariante", Pos: 103, Len: 30},                                    // 103-132 text
				{Name: "Kontoart", Pos: 133, Len: 30},                                           // 133-162 text
				{Name: "VL Gesamt", Pos: 163, Len: 12, Kind: Numeric, Decimals: 2},              // 163-174 number, 2 decimals
				{Name: "Datum der Bewertungszahl", Pos: 175, Len: 8, Kind: Date},                // 175-182 date DDMMYYYY, unknown parts as 00
				{Name: "Bewertungszahl aktuell", Pos: 183, Len: 10, Kind: Numeric, Decimals: 4}, // 183-192 number, 4 decimals
				{Name: "Voraussichtlicher Zuteilungstermin", Pos: 193, Len: 8, Kind: Date},      // 193-200 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der Wiedergeltendmachung", Pos: 201, Len: 8, Kind: Date},          // 201-208 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der ersten Auszahlung", Pos: 209, Len: 8, Kind: Date},             // 209-216 date DDMMYYYY, unknown parts as 00
				{Name: "Effektivzins", Pos: 217, Len: 5, Kind: Numeric, Decimals: 3},            // 217-221 number, 3 decimals
				{Name: "Leerstellen", Pos: 222, Len: 35, Filler: true},                          // 222-256 filler, blank
			},
		},
		// Record type 0220, part 3, line of business 580, version 1.2. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.580.2.htm
		{
			RecordType: "0220", LineOfBusiness: "580", Part: "3", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.580.2.htm",
			Discriminators: []Discriminator{
				{Pos: 44, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10}, // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},     // 43 number, no decimals
				// Supplement S1 at position 44 (release 2023): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Art", Pos: 44, Len: 1, Table: "0220.580.01/1/9"},                                   // 44 text, values in table 0220.580.01/1/9
				{Name: "Monatlicher Spartbeitrag", Pos: 45, Len: 12, Kind: Numeric, Decimals: 2},           // 45-56 number, 2 decimals
				{Name: "Sondertilgung", Pos: 57, Len: 14, Kind: Numeric, Decimals: 2},                      // 57-70 number, 2 decimals
				{Name: "Mahnstufe", Pos: 71, Len: 1, Table: "0220.570/1/22"},                               // 71 text, values in table 0220.570/1/22
				{Name: "Kontostand Vorjahr", Pos: 72, Len: 14, Kind: Numeric, Decimals: 2},                 // 72-85 number, 2 decimals
				{Name: "Vorzeichen Kontostand Vorjahr", Pos: 86, Len: 1, Table: "0210.580/1/24"},           // 86 text, values in table 0210.580/1/24
				{Name: "Leistungsstand Tilgerkonto", Pos: 87, Len: 14, Kind: Numeric, Decimals: 2},         // 87-100 number, 2 decimals
				{Name: "Vorzeichen Leistungsstand Tilgerkonto", Pos: 101, Len: 1, Table: "0210.580/1/24"},  // 101 text, values in table 0210.580/1/24
				{Name: "erteilte Nichtveranlagungsbescheinigung gültig bis", Pos: 102, Len: 8, Kind: Date}, // 102-109 date DDMMYYYY, unknown parts as 00
				{Name: "Zinsrhythmus", Pos: 110, Len: 1, Kind: Numeric, Table: "0220.570/2/15"},            // 110 number, no decimals, values in table 0220.570/2/15
				{Name: "Zinsfälligkeit", Pos: 111, Len: 1, Kind: Numeric, Table: "0220.570/2/16"},          // 111 number, no decimals, values in table 0220.570/2/16
				{Name: "Tilgungsrhythmus", Pos: 112, Len: 1, Kind: Numeric, Table: "0220.570/2/15"},        // 112 number, no decimals, values in table 0220.570/2/15
				{Name: "Tilgungsfälligkeit", Pos: 113, Len: 1, Kind: Numeric, Table: "0220.570/2/16"},      // 113 number, no decimals, values in table 0220.570/2/16
				{Name: "Rückstand", Pos: 114, Len: 14, Kind: Numeric, Decimals: 2, AlwaysNegative: true},   // 114-127 number, 2 decimals, always negative
				{Name: "Mahnung / Kündigung", Pos: 128, Len: 30},                                           // 128-157 text
				{Name: "Risiko-LV-Nummer", Pos: 158, Len: 17},                                              // 158-174 text
				{Name: "Bereitgestelltes Darlehen", Pos: 175, Len: 14, Kind: Numeric, Decimals: 2},         // 175-188 number, 2 decimals
				{Name: "Kennzeichen Kontogebühr", Pos: 189, Len: 1, Table: "0052/1/18"},                    // 189 text, values in table 0052/1/18
				{Name: "Höhe der Kontogebühr / Jahr", Pos: 190, Len: 10, Kind: Numeric, Decimals: 2},       // 190-199 number, 2 decimals
				{Name: "Bezieher Kundenzeitschrift", Pos: 200, Len: 1, Table: "0052/1/18"},                 // 200 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 201, Len: 56, Filler: true},                                     // 201-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 580, version 1.1. Described in the releases 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.580.01.htm
		{
			RecordType: "0220", LineOfBusiness: "580", Part: "1", PartPos: 43, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.580.01.htm",
			Discriminators: []Discriminator{
				{Pos: 44, Values: []string{"0", "1"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10}, // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},     // 43 number, no decimals
				// Supplement S1 at position 44 (release 2009, 2013, 2015, 2018): values 0, 1 of this field (subtype 01 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Art", Pos: 44, Len: 1, Table: "0220.580.01/1/9"},                                          // 44 text, values in table 0220.580.01/1/9
				{Name: "Währungsschlüssel", Pos: 45, Len: 3, Table: "anlage-3"},                                   // 45-47 text, values in table anlage-3
				{Name: "Letzter Stichtag", Pos: 48, Len: 8, Kind: Date},                                           // 48-55 date DDMMYYYY, unknown parts as 00
				{Name: "Bewertungszahl letzter Stichtag", Pos: 56, Len: 7, Kind: Numeric, Decimals: 4},            // 56-62 number, 4 decimals
				{Name: "Bewertungszahl vorletzter Stichtag", Pos: 63, Len: 7, Kind: Numeric, Decimals: 4},         // 63-69 number, 4 decimals
				{Name: "BWZ-Zuwachs zum nächsten Stichtag", Pos: 70, Len: 7, Kind: Numeric, Decimals: 4},          // 70-76 number, 4 decimals
				{Name: "Regelsparbeitrag", Pos: 77, Len: 4, Kind: Numeric, Decimals: 2},                           // 77-80 number, 2 decimals
				{Name: "Besparung", Pos: 81, Len: 1, Table: "0220.580.01/1/16"},                                   // 81 text, values in table 0220.580.01/1/16
				{Name: "Anspargrad in Prozent", Pos: 82, Len: 5, Kind: Numeric, Decimals: 2},                      // 82-86 number, 2 decimals
				{Name: "Differenzbetrag bis zur Mindesansparung", Pos: 87, Len: 12, Kind: Numeric, Decimals: 2},   // 87-98 number, 2 decimals
				{Name: "Wohnungsbauprämie verbucht aufgelaufen", Pos: 99, Len: 7, Kind: Numeric, Decimals: 2},     // 99-105 number, 2 decimals
				{Name: "Wohnungsbauprämie Anspruch aufgelaufen", Pos: 106, Len: 7, Kind: Numeric, Decimals: 2},    // 106-112 number, 2 decimals
				{Name: "Jahr letzte gewährte Wohnungsbauprämie", Pos: 113, Len: 4, Kind: Numeric},                 // 113-116 number, no decimals
				{Name: "Mindestansparung erreicht", Pos: 117, Len: 8, Kind: Date},                                 // 117-124 date DDMMYYYY, unknown parts as 00
				{Name: "Zuteilung", Pos: 125, Len: 8, Kind: Date},                                                 // 125-132 date DDMMYYYY, unknown parts as 00
				{Name: "Zuteilungsangebot", Pos: 133, Len: 8, Kind: Date},                                         // 133-140 date DDMMYYYY, unknown parts as 00
				{Name: "Zuteilungsannahme", Pos: 141, Len: 8, Kind: Date},                                         // 141-148 date DDMMYYYY, unknown parts as 00
				{Name: "Zuteilungswiderruf", Pos: 149, Len: 8, Kind: Date},                                        // 149-156 date DDMMYYYY, unknown parts as 00
				{Name: "Zuteilungssperre", Pos: 157, Len: 8, Kind: Date},                                          // 157-164 date DDMMYYYY, unknown parts as 00
				{Name: "Tatsächliche Bewertungszahl bei Zuteilung", Pos: 165, Len: 7, Kind: Numeric, Decimals: 4}, // 165-171 number, 4 decimals
				{Name: "Ablauf Bindefrist WOP/VL", Pos: 172, Len: 8, Kind: Date},                                  // 172-179 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf steuerliche Bindung", Pos: 180, Len: 8, Kind: Date},                                // 180-187 date DDMMYYYY, unknown parts as 00
				{Name: "Vorgerechneter Zins für das laufende Jahr", Pos: 188, Len: 8, Kind: Numeric, Decimals: 2}, // 188-195 number, 2 decimals
				{Name: "Währungsschlüssel der Bewertung Zahlung", Pos: 196, Len: 3, Table: "anlage-3"},            // 196-198 text, values in table anlage-3
				{Name: "Zinsdifferenz zum Vorjahr", Pos: 199, Len: 8, Kind: Numeric, Decimals: 2},                 // 199-206 number, 2 decimals
				{Name: "Vorgerechnete Zinsdifferenz lfd. Jahr", Pos: 207, Len: 8, Kind: Numeric, Decimals: 2},     // 207-214 number, 2 decimals
				{Name: "Vertragsänderung", Pos: 215, Len: 8, Kind: Date},                                          // 215-222 date DDMMYYYY, unknown parts as 00
				{Name: "Art der Vertragsänderung", Pos: 223, Len: 1, Table: "0220.580.01/1/36"},                   // 223 text, values in table 0220.580.01/1/36
				{Name: "Leerstellen", Pos: 224, Len: 33, Filler: true},                                            // 224-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 580, version 1.1. Described in the releases 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.580.01.htm
		{
			RecordType: "0220", LineOfBusiness: "580", Part: "2", PartPos: 43, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.580.01.htm",
			Discriminators: []Discriminator{
				{Pos: 44, Values: []string{"0", "1"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10}, // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},     // 43 number, no decimals
				// Supplement S1 at position 44 (release 2009, 2013, 2015, 2018): values 0, 1 of this field (subtype 01 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Art", Pos: 44, Len: 1, Table: "0220.580.01/1/9"},                                   // 44 text, values in table 0220.580.01/1/9
				{Name: "Währungsschlüssel", Pos: 45, Len: 3, Table: "anlage-3"},                            // 45-47 text, values in table anlage-3
				{Name: "Begünstigte Aufwendungen lfd. Jahr", Pos: 48, Len: 12, Kind: Numeric, Decimals: 2}, // 48-59 number, 2 decimals
				{Name: "Begünstigte Aufwendungen Vorjahr", Pos: 60, Len: 12, Kind: Numeric, Decimals: 2},   // 60-71 number, 2 decimals
				{Name: "Sparzahlungen lfd. Jahr", Pos: 72, Len: 12, Kind: Numeric, Decimals: 2},            // 72-83 number, 2 decimals
				{Name: "Name Abtretungsgläubiger", Pos: 84, Len: 30},                                       // 84-113 text
				{Name: "Zugeteiltes Guthaben", Pos: 114, Len: 12, Kind: Numeric, Decimals: 2},              // 114-125 number, 2 decimals
				{Name: "Ausgezahltes Guthaben", Pos: 126, Len: 12, Kind: Numeric, Decimals: 2},             // 126-137 number, 2 decimals
				{Name: "Restguthaben", Pos: 138, Len: 12, Kind: Numeric, Decimals: 2},                      // 138-149 number, 2 decimals
				{Name: "Leerstellen", Pos: 150, Len: 107, Filler: true},                                    // 150-256 filler, blank
			},
		},
		// Record type 0220, part 3, line of business 580, version 1.1. Described in the releases 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.580.01.htm
		{
			RecordType: "0220", LineOfBusiness: "580", Part: "3", PartPos: 43, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.580.01.htm",
			Discriminators: []Discriminator{
				{Pos: 44, Values: []string{"0", "1"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10}, // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},     // 43 number, no decimals
				// Supplement S1 at position 44 (release 2009, 2013, 2015, 2018): values 0, 1 of this field (subtype 01 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Art", Pos: 44, Len: 1, Table: "0220.580.01/1/9"},                        // 44 text, values in table 0220.580.01/1/9
				{Name: "Berufsgruppe", Pos: 45, Len: 2, Kind: Numeric, Table: "anlage-90"},      // 45-46 number, no decimals, values in table anlage-90
				{Name: "gültig ab", Pos: 47, Len: 8, Kind: Date},                                // 47-54 date DDMMYYYY, unknown parts as 00
				{Name: "gültig bis", Pos: 55, Len: 8, Kind: Date},                               // 55-62 date DDMMYYYY, unknown parts as 00
				{Name: "Erteilter Freibetrag", Pos: 63, Len: 10, Kind: Numeric, Decimals: 2},    // 63-72 number, 2 decimals
				{Name: "Vertragsart", Pos: 73, Len: 30},                                         // 73-102 text
				{Name: "Produktvariante", Pos: 103, Len: 30},                                    // 103-132 text
				{Name: "Kontoart", Pos: 133, Len: 30},                                           // 133-162 text
				{Name: "VL Gesamt", Pos: 163, Len: 12, Kind: Numeric, Decimals: 2},              // 163-174 number, 2 decimals
				{Name: "Datum der Bewertungszahl", Pos: 175, Len: 8, Kind: Date},                // 175-182 date DDMMYYYY, unknown parts as 00
				{Name: "Bewertungszahl aktuell", Pos: 183, Len: 10, Kind: Numeric, Decimals: 4}, // 183-192 number, 4 decimals
				{Name: "Voraussichtlicher Zuteilungstermin", Pos: 193, Len: 8, Kind: Date},      // 193-200 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der Wiedergeltendmachung", Pos: 201, Len: 8, Kind: Date},          // 201-208 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der ersten Auszahlung", Pos: 209, Len: 8, Kind: Date},             // 209-216 date DDMMYYYY, unknown parts as 00
				{Name: "Effektivzins in Prozent", Pos: 217, Len: 5, Kind: Numeric, Decimals: 3}, // 217-221 number, 3 decimals
				{Name: "Leerstellen", Pos: 222, Len: 35, Filler: true},                          // 222-256 filler, blank
			},
		},
		// Record type 0220, part 4, line of business 580, version 1.1. Described in the releases 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.580.01.htm
		{
			RecordType: "0220", LineOfBusiness: "580", Part: "4", PartPos: 43, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.580.01.htm",
			Discriminators: []Discriminator{
				{Pos: 44, Values: []string{"0", "1"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10}, // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},     // 43 number, no decimals
				// Supplement S1 at position 44 (release 2009, 2013, 2015, 2018): values 0, 1 of this field (subtype 01 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Art", Pos: 44, Len: 1, Table: "0220.580.01/1/9"},                                   // 44 text, values in table 0220.580.01/1/9
				{Name: "Monatlicher Sparbeitrag", Pos: 45, Len: 12, Kind: Numeric, Decimals: 2},            // 45-56 number, 2 decimals
				{Name: "Sondertilgung", Pos: 57, Len: 14, Kind: Numeric, Decimals: 2},                      // 57-70 number, 2 decimals
				{Name: "Mahnstufe", Pos: 71, Len: 1, Table: "0220.570/1/22"},                               // 71 text, values in table 0220.570/1/22
				{Name: "Kontostand Vorjahr", Pos: 72, Len: 14, Kind: Numeric, Decimals: 2},                 // 72-85 number, 2 decimals
				{Name: "Vorzeichen Kontostand Vorjahr", Pos: 86, Len: 1, Table: "0210.580/1/24"},           // 86 text, values in table 0210.580/1/24
				{Name: "Leistungsstand Tilgerkonto", Pos: 87, Len: 14, Kind: Numeric, Decimals: 2},         // 87-100 number, 2 decimals
				{Name: "Vorzeichen Leistungsstand Tilgerkonto", Pos: 101, Len: 1, Table: "0210.580/1/24"},  // 101 text, values in table 0210.580/1/24
				{Name: "erteilte Nichtveranlagungsbescheinigung gültig bis", Pos: 102, Len: 8, Kind: Date}, // 102-109 date DDMMYYYY, unknown parts as 00
				{Name: "Zinsrhythmus", Pos: 110, Len: 1, Kind: Numeric, Table: "0220.570/2/15"},            // 110 number, no decimals, values in table 0220.570/2/15
				{Name: "Zinsfälligkeit", Pos: 111, Len: 1, Kind: Numeric, Table: "0220.570/2/16"},          // 111 number, no decimals, values in table 0220.570/2/16
				{Name: "Tilgungsrhythmus", Pos: 112, Len: 1, Kind: Numeric, Table: "0220.570/2/15"},        // 112 number, no decimals, values in table 0220.570/2/15
				{Name: "Tilgungsfälligkeit", Pos: 113, Len: 1, Kind: Numeric, Table: "0220.570/2/16"},      // 113 number, no decimals, values in table 0220.570/2/16
				{Name: "Rückstand", Pos: 114, Len: 14, Kind: Numeric, Decimals: 2, AlwaysNegative: true},   // 114-127 number, 2 decimals, always negative
				{Name: "Mahnung / Kündigung", Pos: 128, Len: 30},                                           // 128-157 text
				{Name: "Risiko-LV-Nummer", Pos: 158, Len: 17},                                              // 158-174 text
				{Name: "Bereitgestelltes Darlehen", Pos: 175, Len: 14, Kind: Numeric, Decimals: 2},         // 175-188 number, 2 decimals
				{Name: "Kennzeichen Kontogebühr", Pos: 189, Len: 1, Table: "0052/1/18"},                    // 189 text, values in table 0052/1/18
				{Name: "Höhe der Kontogebühr / Jahr", Pos: 190, Len: 10, Kind: Numeric, Decimals: 2},       // 190-199 number, 2 decimals
				{Name: "Bezieher Kundenzeitschrift", Pos: 200, Len: 1, Table: "0052/1/18"},                 // 200 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 201, Len: 56, Filler: true},                                     // 201-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 580, version 1.1. Described in the releases 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.580.2.htm
		{
			RecordType: "0220", LineOfBusiness: "580", Part: "1", PartPos: 43, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.580.2.htm",
			Discriminators: []Discriminator{
				{Pos: 44, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10}, // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},     // 43 number, no decimals
				// Supplement S1 at position 44 (release 2009, 2013, 2015, 2018): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Art", Pos: 44, Len: 1, Table: "0220.580.01/1/9"},                          // 44 text, values in table 0220.580.01/1/9
				{Name: "Währungsschlüssel", Pos: 45, Len: 3, Table: "anlage-3"},                   // 45-47 text, values in table anlage-3
				{Name: "Bereitstellungsbeginn", Pos: 48, Len: 8, Kind: Date},                      // 48-55 date DDMMYYYY, unknown parts as 00
				{Name: "Bereitstellungssumme", Pos: 56, Len: 12, Kind: Numeric, Decimals: 2},      // 56-67 number, 2 decimals
				{Name: "Bereitstellungszinssatz", Pos: 68, Len: 4, Kind: Numeric, Decimals: 2},    // 68-71 number, 2 decimals
				{Name: "Anfangsdarlehen", Pos: 72, Len: 12, Kind: Numeric, Decimals: 2},           // 72-83 number, 2 decimals
				{Name: "Zins- und Tilgungsrate", Pos: 84, Len: 9, Kind: Numeric, Decimals: 2},     // 84-92 number, 2 decimals
				{Name: "Tilgungsdynamik", Pos: 93, Len: 4, Kind: Numeric, Decimals: 2},            // 93-96 number, 2 decimals
				{Name: "Feste Tilgungsdynamik", Pos: 97, Len: 9, Kind: Numeric, Decimals: 2},      // 97-105 number, 2 decimals
				{Name: "Tilgungsbeginn", Pos: 106, Len: 8, Kind: Date},                            // 106-113 date DDMMYYYY, unknown parts as 00
				{Name: "Risikolebensversicherung", Pos: 114, Len: 1, Table: "0052/1/18"},          // 114 text, values in table 0052/1/18
				{Name: "Lebensversicherung abgetreten", Pos: 115, Len: 1, Table: "0052/1/18"},     // 115 text, values in table 0052/1/18
				{Name: "Disagio", Pos: 116, Len: 5, Kind: Numeric, Decimals: 3},                   // 116-120 number, 3 decimals
				{Name: "Darlehensgebühr", Pos: 121, Len: 5, Kind: Numeric, Decimals: 3},           // 121-125 number, 3 decimals
				{Name: "Ausgezahltes Darlehen", Pos: 126, Len: 12, Kind: Numeric, Decimals: 2},    // 126-137 number, 2 decimals
				{Name: "Restdarlehen", Pos: 138, Len: 12, Kind: Numeric, Decimals: 2},             // 138-149 number, 2 decimals
				{Name: "Beginn Tilgungsstreckung", Pos: 150, Len: 8, Kind: Date},                  // 150-157 date DDMMYYYY, unknown parts as 00
				{Name: "Betrag Tilgungsstreckung", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2}, // 158-169 number, 2 decimals
				{Name: "Grundpfandrechtliche Abtretung", Pos: 170, Len: 1, Table: "0052/1/18"},    // 170 text, values in table 0052/1/18
				{Name: "Art der Abtretung", Pos: 171, Len: 2, Table: "0220.580.2/1/28"},           // 171-172 text, values in table 0220.580.2/1/28
				{Name: "Leerstellen", Pos: 173, Len: 84, Filler: true},                            // 173-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 580, version 1.1. Described in the releases 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.580.2.htm
		{
			RecordType: "0220", LineOfBusiness: "580", Part: "2", PartPos: 43, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.580.2.htm",
			Discriminators: []Discriminator{
				{Pos: 44, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                // 43 number, no decimals
				// Supplement S1 at position 44 (release 2009, 2013, 2015, 2018): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Art", Pos: 44, Len: 1, Table: "0220.580.01/1/9"},                        // 44 text, values in table 0220.580.01/1/9
				{Name: "Berufsgruppe", Pos: 45, Len: 2, Kind: Numeric, Table: "anlage-90"},      // 45-46 number, no decimals, values in table anlage-90
				{Name: "gültig ab", Pos: 47, Len: 8, Kind: Date},                                // 47-54 date DDMMYYYY, unknown parts as 00
				{Name: "gültig bis", Pos: 55, Len: 8, Kind: Date},                               // 55-62 date DDMMYYYY, unknown parts as 00
				{Name: "Erteilter Freibetrag", Pos: 63, Len: 10, Kind: Numeric, Decimals: 2},    // 63-72 number, 2 decimals
				{Name: "Vertragsart", Pos: 73, Len: 30},                                         // 73-102 text
				{Name: "Produktvariante", Pos: 103, Len: 30},                                    // 103-132 text
				{Name: "Kontoart", Pos: 133, Len: 30},                                           // 133-162 text
				{Name: "VL Gesamt", Pos: 163, Len: 12, Kind: Numeric, Decimals: 2},              // 163-174 number, 2 decimals
				{Name: "Datum der Bewertungszahl", Pos: 175, Len: 8, Kind: Date},                // 175-182 date DDMMYYYY, unknown parts as 00
				{Name: "Bewertungszahl aktuell", Pos: 183, Len: 10, Kind: Numeric, Decimals: 4}, // 183-192 number, 4 decimals
				{Name: "Voraussichtlicher Zuteilungstermin", Pos: 193, Len: 8, Kind: Date},      // 193-200 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der Wiedergeltendmachung", Pos: 201, Len: 8, Kind: Date},          // 201-208 date DDMMYYYY, unknown parts as 00
				{Name: "Datum der ersten Auszahlung", Pos: 209, Len: 8, Kind: Date},             // 209-216 date DDMMYYYY, unknown parts as 00
				{Name: "Effektivzins", Pos: 217, Len: 5, Kind: Numeric, Decimals: 3},            // 217-221 number, 3 decimals
				{Name: "Leerstellen", Pos: 222, Len: 35, Filler: true},                          // 222-256 filler, blank
			},
		},
		// Record type 0220, part 3, line of business 580, version 1.1. Described in the releases 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.580.2.htm
		{
			RecordType: "0220", LineOfBusiness: "580", Part: "3", PartPos: 43, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.580.2.htm",
			Discriminators: []Discriminator{
				{Pos: 44, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                // 43 number, no decimals
				// Supplement S1 at position 44 (release 2009, 2013, 2015, 2018): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Art", Pos: 44, Len: 1, Table: "0220.580.01/1/9"},                                   // 44 text, values in table 0220.580.01/1/9
				{Name: "Monatlicher Spartbeitrag", Pos: 45, Len: 12, Kind: Numeric, Decimals: 2},           // 45-56 number, 2 decimals
				{Name: "Sondertilgung", Pos: 57, Len: 14, Kind: Numeric, Decimals: 2},                      // 57-70 number, 2 decimals
				{Name: "Mahnstufe", Pos: 71, Len: 1, Table: "0220.570/1/22"},                               // 71 text, values in table 0220.570/1/22
				{Name: "Kontostand Vorjahr", Pos: 72, Len: 14, Kind: Numeric, Decimals: 2},                 // 72-85 number, 2 decimals
				{Name: "Vorzeichen Kontostand Vorjahr", Pos: 86, Len: 1, Table: "0210.580/1/24"},           // 86 text, values in table 0210.580/1/24
				{Name: "Leistungsstand Tilgerkonto", Pos: 87, Len: 14, Kind: Numeric, Decimals: 2},         // 87-100 number, 2 decimals
				{Name: "Vorzeichen Leistungsstand Tilgerkonto", Pos: 101, Len: 1, Table: "0210.580/1/24"},  // 101 text, values in table 0210.580/1/24
				{Name: "erteilte Nichtveranlagungsbescheinigung gültig bis", Pos: 102, Len: 8, Kind: Date}, // 102-109 date DDMMYYYY, unknown parts as 00
				{Name: "Zinsrhythmus", Pos: 110, Len: 1, Kind: Numeric, Table: "0220.570/2/15"},            // 110 number, no decimals, values in table 0220.570/2/15
				{Name: "Zinsfälligkeit", Pos: 111, Len: 1, Kind: Numeric, Table: "0220.570/2/16"},          // 111 number, no decimals, values in table 0220.570/2/16
				{Name: "Tilgungsrhythmus", Pos: 112, Len: 1, Kind: Numeric, Table: "0220.570/2/15"},        // 112 number, no decimals, values in table 0220.570/2/15
				{Name: "Tilgungsfälligkeit", Pos: 113, Len: 1, Kind: Numeric, Table: "0220.570/2/16"},      // 113 number, no decimals, values in table 0220.570/2/16
				{Name: "Rückstand", Pos: 114, Len: 14, Kind: Numeric, Decimals: 2, AlwaysNegative: true},   // 114-127 number, 2 decimals, always negative
				{Name: "Mahnung / Kündigung", Pos: 128, Len: 30},                                           // 128-157 text
				{Name: "Risiko-LV-Nummer", Pos: 158, Len: 17},                                              // 158-174 text
				{Name: "Bereitgestelltes Darlehen", Pos: 175, Len: 14, Kind: Numeric, Decimals: 2},         // 175-188 number, 2 decimals
				{Name: "Kennzeichen Kontogebühr", Pos: 189, Len: 1, Table: "0052/1/18"},                    // 189 text, values in table 0052/1/18
				{Name: "Höhe der Kontogebühr / Jahr", Pos: 190, Len: 10, Kind: Numeric, Decimals: 2},       // 190-199 number, 2 decimals
				{Name: "Bezieher Kundenzeitschrift", Pos: 200, Len: 1, Table: "0052/1/18"},                 // 200 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 201, Len: 56, Filler: true},                                     // 201-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 580, version 1.0. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.580.01.htm
		{
			RecordType: "0220", LineOfBusiness: "580", Part: "1", PartPos: 43, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.580.01.htm",
			Discriminators: []Discriminator{
				{Pos: 44, Values: []string{"0", "1"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10}, // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},     // 43 number, no decimals
				// Supplement S1 at position 44 (release 2005, 2007): values 0, 1 of this field (subtype 01 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Art", Pos: 44, Len: 1, Table: "0220.580.01/1/9"},                                          // 44 text, values in table 0220.580.01/1/9
				{Name: "Währungsschlüssel", Pos: 45, Len: 3, Table: "anlage-3"},                                   // 45-47 text, values in table anlage-3
				{Name: "Letzter Stichtag", Pos: 48, Len: 8, Kind: Date},                                           // 48-55 date DDMMYYYY, unknown parts as 00
				{Name: "Bewertungszahl letzter Stichtag", Pos: 56, Len: 7, Kind: Numeric, Decimals: 4},            // 56-62 number, 4 decimals
				{Name: "Bewertungszahl vorletzter Stichtag", Pos: 63, Len: 7, Kind: Numeric, Decimals: 4},         // 63-69 number, 4 decimals
				{Name: "BWZ-Zuwachs zum nächsten Stichtag", Pos: 70, Len: 7, Kind: Numeric, Decimals: 4},          // 70-76 number, 4 decimals
				{Name: "Regelsparbeitrag", Pos: 77, Len: 4, Kind: Numeric, Decimals: 2},                           // 77-80 number, 2 decimals
				{Name: "Besparung", Pos: 81, Len: 1, Table: "0220.580.01/1/16"},                                   // 81 text, values in table 0220.580.01/1/16
				{Name: "Anspargrad in Prozent", Pos: 82, Len: 5, Kind: Numeric, Decimals: 2},                      // 82-86 number, 2 decimals
				{Name: "Differenzbetrag bis zur Mindesansparung", Pos: 87, Len: 12, Kind: Numeric, Decimals: 2},   // 87-98 number, 2 decimals
				{Name: "Wohnungsbauprämie verbucht aufgelaufen", Pos: 99, Len: 7, Kind: Numeric, Decimals: 2},     // 99-105 number, 2 decimals
				{Name: "Wohnungsbauprämie Anspruch aufgelaufen", Pos: 106, Len: 7, Kind: Numeric, Decimals: 2},    // 106-112 number, 2 decimals
				{Name: "Jahr letzte gewährte Wohnungsbauprämie", Pos: 113, Len: 4, Kind: Numeric},                 // 113-116 number, no decimals
				{Name: "Mindestansparung erreicht", Pos: 117, Len: 8, Kind: Date},                                 // 117-124 date DDMMYYYY, unknown parts as 00
				{Name: "Zuteilung", Pos: 125, Len: 8, Kind: Date},                                                 // 125-132 date DDMMYYYY, unknown parts as 00
				{Name: "Zuteilungsangebot", Pos: 133, Len: 8, Kind: Date},                                         // 133-140 date DDMMYYYY, unknown parts as 00
				{Name: "Zuteilungsannahme", Pos: 141, Len: 8, Kind: Date},                                         // 141-148 date DDMMYYYY, unknown parts as 00
				{Name: "Zuteilungswiderruf", Pos: 149, Len: 8, Kind: Date},                                        // 149-156 date DDMMYYYY, unknown parts as 00
				{Name: "Zuteilungssperre", Pos: 157, Len: 8, Kind: Date},                                          // 157-164 date DDMMYYYY, unknown parts as 00
				{Name: "Tatsächliche Bewertungszahl bei Zuteilung", Pos: 165, Len: 7, Kind: Numeric, Decimals: 4}, // 165-171 number, 4 decimals
				{Name: "Ablauf Bindefrist WOP/VL", Pos: 172, Len: 8, Kind: Date},                                  // 172-179 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauf steuerliche Bindung", Pos: 180, Len: 8, Kind: Date},                                // 180-187 date DDMMYYYY, unknown parts as 00
				{Name: "Vorgerechneter Zins für das laufende Jahr", Pos: 188, Len: 8, Kind: Numeric, Decimals: 2}, // 188-195 number, 2 decimals
				{Name: "Währungsschlüssel der Bewertung Zahlung", Pos: 196, Len: 3, Table: "anlage-3"},            // 196-198 text, values in table anlage-3
				{Name: "Zinsdifferenz zum Vorjahr", Pos: 199, Len: 8, Kind: Numeric, Decimals: 2},                 // 199-206 number, 2 decimals
				{Name: "Vorgerechnete Zinsdifferenz lfd. Jahr", Pos: 207, Len: 8, Kind: Numeric, Decimals: 2},     // 207-214 number, 2 decimals
				{Name: "Vertragsänderung", Pos: 215, Len: 8, Kind: Date},                                          // 215-222 date DDMMYYYY, unknown parts as 00
				{Name: "Art der Vertragsänderung", Pos: 223, Len: 1, Table: "0220.580.01/1/36"},                   // 223 text, values in table 0220.580.01/1/36
				{Name: "Leerstellen", Pos: 224, Len: 33, Filler: true},                                            // 224-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 580, version 1.0. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.580.01.htm
		{
			RecordType: "0220", LineOfBusiness: "580", Part: "2", PartPos: 43, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.580.01.htm",
			Discriminators: []Discriminator{
				{Pos: 44, Values: []string{"0", "1"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10}, // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},     // 43 number, no decimals
				// Supplement S1 at position 44 (release 2005, 2007): values 0, 1 of this field (subtype 01 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Art", Pos: 44, Len: 1, Table: "0220.580.01/1/9"},                                   // 44 text, values in table 0220.580.01/1/9
				{Name: "Währungsschlüssel", Pos: 45, Len: 3, Table: "anlage-3"},                            // 45-47 text, values in table anlage-3
				{Name: "Begünstigte Aufwendungen lfd. Jahr", Pos: 48, Len: 12, Kind: Numeric, Decimals: 2}, // 48-59 number, 2 decimals
				{Name: "Begünstigte Aufwendungen Vorjahr", Pos: 60, Len: 12, Kind: Numeric, Decimals: 2},   // 60-71 number, 2 decimals
				{Name: "Sparzahlungen lfd. Jahr", Pos: 72, Len: 12, Kind: Numeric, Decimals: 2},            // 72-83 number, 2 decimals
				{Name: "Name Abtretungsgläubiger", Pos: 84, Len: 30},                                       // 84-113 text
				{Name: "Zugeteiltes Guthaben", Pos: 114, Len: 12, Kind: Numeric, Decimals: 2},              // 114-125 number, 2 decimals
				{Name: "Ausgezahltes Guthaben", Pos: 126, Len: 12, Kind: Numeric, Decimals: 2},             // 126-137 number, 2 decimals
				{Name: "Restguthaben", Pos: 138, Len: 12, Kind: Numeric, Decimals: 2},                      // 138-149 number, 2 decimals
				{Name: "Leerstellen", Pos: 150, Len: 107, Filler: true},                                    // 150-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 580, version 1.0. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.580.2.htm
		{
			RecordType: "0220", LineOfBusiness: "580", Part: "1", PartPos: 43, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.580.2.htm",
			Discriminators: []Discriminator{
				{Pos: 44, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},         // 1-4 number, no decimals
				{Name: "Bausparkassen-Nummer", Pos: 5, Len: 5},           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},         // 10 text
				{Name: "Produkt", Pos: 11, Len: 3, Kind: Numeric},        // 11-13 number, no decimals
				{Name: "Vertragsnummer", Pos: 14, Len: 17},               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10}, // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},     // 43 number, no decimals
				// Supplement S1 at position 44 (release 2005, 2007): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Art", Pos: 44, Len: 1, Table: "0220.580.01/1/9"},                          // 44 text, values in table 0220.580.01/1/9
				{Name: "Währungsschlüssel", Pos: 45, Len: 3, Table: "anlage-3"},                   // 45-47 text, values in table anlage-3
				{Name: "Bereitstellungsbeginn", Pos: 48, Len: 8, Kind: Date},                      // 48-55 date DDMMYYYY, unknown parts as 00
				{Name: "Bereitstellungssumme", Pos: 56, Len: 12, Kind: Numeric, Decimals: 2},      // 56-67 number, 2 decimals
				{Name: "Bereitstellungszinssatz", Pos: 68, Len: 4, Kind: Numeric, Decimals: 2},    // 68-71 number, 2 decimals
				{Name: "Anfangsdarlehen", Pos: 72, Len: 12, Kind: Numeric, Decimals: 2},           // 72-83 number, 2 decimals
				{Name: "Zins- und Tilgungsrate", Pos: 84, Len: 9, Kind: Numeric, Decimals: 2},     // 84-92 number, 2 decimals
				{Name: "Tilgungsdynamik", Pos: 93, Len: 4, Kind: Numeric, Decimals: 2},            // 93-96 number, 2 decimals
				{Name: "Feste Tilgungsdynamik", Pos: 97, Len: 9, Kind: Numeric, Decimals: 2},      // 97-105 number, 2 decimals
				{Name: "Tilgungsbeginn", Pos: 106, Len: 8, Kind: Date},                            // 106-113 date DDMMYYYY, unknown parts as 00
				{Name: "Risikolebensversicherung", Pos: 114, Len: 1, Table: "0052/1/18"},          // 114 text, values in table 0052/1/18
				{Name: "Lebensversicherung abgetreten", Pos: 115, Len: 1, Table: "0052/1/18"},     // 115 text, values in table 0052/1/18
				{Name: "Disagio", Pos: 116, Len: 5, Kind: Numeric, Decimals: 3},                   // 116-120 number, 3 decimals
				{Name: "Darlehensgebühr", Pos: 121, Len: 5, Kind: Numeric, Decimals: 3},           // 121-125 number, 3 decimals
				{Name: "Ausgezahltes Darlehen", Pos: 126, Len: 12, Kind: Numeric, Decimals: 2},    // 126-137 number, 2 decimals
				{Name: "Restdarlehen", Pos: 138, Len: 12, Kind: Numeric, Decimals: 2},             // 138-149 number, 2 decimals
				{Name: "Beginn Tilgungsstreckung", Pos: 150, Len: 8, Kind: Date},                  // 150-157 date DDMMYYYY, unknown parts as 00
				{Name: "Betrag Tilgungsstreckung", Pos: 158, Len: 12, Kind: Numeric, Decimals: 2}, // 158-169 number, 2 decimals
				{Name: "Grundpfandrechtliche Abtretung", Pos: 170, Len: 1, Table: "0052/1/18"},    // 170 text, values in table 0052/1/18
				{Name: "Art der Abtretung", Pos: 171, Len: 2, Table: "0220.580.2/1/28"},           // 171-172 text, values in table 0220.580.2/1/28
				{Name: "Leerstellen", Pos: 173, Len: 84, Filler: true},                            // 173-256 filler, blank
			},
		},
	}
}

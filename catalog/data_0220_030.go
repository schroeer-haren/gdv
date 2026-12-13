// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_030 returns the layouts of 0220_030 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_030() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 030, version 2.5. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "1", PartPos: 49, Version: "2.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"1"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric},                  // 43-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1},                                                                                // 49 text
				{Name: "Bezeichnung Personengruppe", Pos: 50, Len: 30},                                                               // 50-79 text
				{Name: "Anzahl der VP pro Personengruppe", Pos: 80, Len: 6, Kind: Numeric},                                           // 80-85 number, no decimals
				{Name: "Name der VP", Pos: 86, Len: 30},                                                                              // 86-115 text
				{Name: "Vorname der VP", Pos: 116, Len: 30},                                                                          // 116-145 text
				{Name: "Geburtsdatum der VP", Pos: 146, Len: 8, Kind: Date},                                                          // 146-153 date DDMMYYYY, unknown parts as 00
				{Name: "Geschlecht der VP", Pos: 154, Len: 1, Table: "0100/1/25"},                                                    // 154 text, values in table 0100/1/25
				{Name: "Berufsschlüssel", Pos: 155, Len: 3, Kind: Numeric},                                                           // 155-157 number, no decimals
				{Name: "Beruf - Text", Pos: 158, Len: 30},                                                                            // 158-187 text
				{Name: "Gefahrengruppe", Pos: 188, Len: 1, Table: "0102/1/11"},                                                       // 188 text, values in table 0102/1/11
				{Name: "Tarif", Pos: 189, Len: 1, Table: "0220.030/1/19"},                                                            // 189 text, values in table 0220.030/1/19
				{Name: "Deckungsumfang", Pos: 190, Len: 1, Table: "0220.030/1/20"},                                                   // 190 text, values in table 0220.030/1/20
				{Name: "Währungsschlüssel", Pos: 191, Len: 3, Table: "anlage-3"},                                                     // 191-193 text, values in table anlage-3
				{Name: "Zuschlag in %", Pos: 194, Len: 5, Kind: Numeric, Decimals: 2},                                                // 194-198 number, 2 decimals
				{Name: "Abschlag in %", Pos: 199, Len: 5, Kind: Numeric, Decimals: 2},                                                // 199-203 number, 2 decimals
				{Name: "Beitrag pro VP oder pro Personengruppe in Währungseinheiten", Pos: 204, Len: 12, Kind: Numeric, Decimals: 2}, // 204-215 number, 2 decimals
				{Name: "Einschlussdatum VP / Personengruppe", Pos: 216, Len: 8, Kind: Date},                                          // 216-223 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschlussdatum VP / Personengruppe", Pos: 224, Len: 8, Kind: Date},                                          // 224-231 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 232, Len: 8, Kind: Date},                                                               // 232-239 date DDMMYYYY, unknown parts as 00
				{Name: "Besondere Vereinbarungen zum Fluggastrisiko", Pos: 240, Len: 1, Table: "0052/1/18"},                          // 240 text, values in table 0052/1/18
				{Name: "passives Kriegsrisiko", Pos: 241, Len: 1, Table: "0220.030/1/29"},                                            // 241 text, values in table 0220.030/1/29
				{Name: "Kündigungsklausel VP/ Personengruppe gestrichen", Pos: 242, Len: 1, Table: "0052/1/18"},                      // 242 text, values in table 0052/1/18
				{Name: "Eintrittsalter der VP", Pos: 243, Len: 2, Kind: Numeric},                                                     // 243-244 number, no decimals
				{Name: "Altersgruppe", Pos: 245, Len: 2, Table: "0220.030/1/32"},                                                     // 245-246 text, values in table 0220.030/1/32
				{Name: "Leerstellen", Pos: 247, Len: 3},                                                                              // 247-249 text
				// Supplement S2 at position 250 (release 2023): the page describes it as a repetition or constant ("1"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},                                       // 250 text
				{Name: "Art des Berufsschlüsselverzeichnisses", Pos: 251, Len: 1, Table: "0210.020/1/30"}, // 251 text, values in table 0210.020/1/30
				{Name: "Leerstellen", Pos: 252, Len: 5, Filler: true},                                     // 252-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 030, version 2.5. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "2", PartPos: 49, Version: "2.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 256, Values: []string{"X"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                 // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                            // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric}, // 43-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1},                                                               // 49 text
				// Supplement S8 at position 50 (release 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Tod", Pos: 50, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 50-58 number, decimal places not stated
				{Name: "Tod-Beitragssatz", Pos: 59, Len: 7, Kind: Numeric, Decimals: 5}, // 59-65 number, 5 decimals
				// Supplement S8 at position 66 (release 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Invalidität", Pos: 66, Len: 9, Kind: Numeric, DecimalsUnstated: true},            // 66-74 number, decimal places not stated
				{Name: "Kennung Gliedertaxe", Pos: 75, Len: 1, Table: "0220.030/2/13"},                   // 75 text, values in table 0220.030/2/13
				{Name: "Kennung progressive Invalidität", Pos: 76, Len: 1, Table: "0052/1/18"},           // 76 text, values in table 0052/1/18
				{Name: "Invalidität-Beitragssatz", Pos: 77, Len: 7, Kind: Numeric, Decimals: 5},          // 77-83 number, 5 decimals
				{Name: "Tagegeld 1", Pos: 84, Len: 7, Kind: Numeric, Decimals: 1},                        // 84-90 number, 1 decimals
				{Name: "Beginn Tagegeld 1 ab Tag", Pos: 91, Len: 3, Kind: Numeric},                       // 91-93 number, no decimals
				{Name: "Tagegeld 1 Beitragssatz", Pos: 94, Len: 7, Kind: Numeric, Decimals: 5},           // 94-100 number, 5 decimals
				{Name: "Tagegeld 2", Pos: 101, Len: 7, Kind: Numeric, Decimals: 1},                       // 101-107 number, 1 decimals
				{Name: "Beginn Tagegeld 2 ab Tag", Pos: 108, Len: 3, Kind: Numeric},                      // 108-110 number, no decimals
				{Name: "Tagegeld 2 Beitragssatz", Pos: 111, Len: 7, Kind: Numeric, Decimals: 5},          // 111-117 number, 5 decimals
				{Name: "Krankenhaustagegeld", Pos: 118, Len: 7, Kind: Numeric, Decimals: 1},              // 118-124 number, 1 decimals
				{Name: "Krankenhaustagegeld Beitragssatz", Pos: 125, Len: 7, Kind: Numeric, Decimals: 5}, // 125-131 number, 5 decimals
				{Name: "Genesungsgeld", Pos: 132, Len: 7, Kind: Numeric, Decimals: 1},                    // 132-138 number, 1 decimals
				{Name: "Genesungsgeld Beitragssatz", Pos: 139, Len: 7, Kind: Numeric, Decimals: 5},       // 139-145 number, 5 decimals
				// Supplement S8 at position 146 (release 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Übergangsentschädigung", Pos: 146, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 146-154 number, decimal places not stated
				{Name: "Kennung Übergangsentschädigung", Pos: 155, Len: 1},                                  // 155 text
				{Name: "Übergangsentschädigung Beitragssatz", Pos: 156, Len: 7, Kind: Numeric, Decimals: 5}, // 156-162 number, 5 decimals
				// Supplement S8 at position 163 (release 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Heilkosten", Pos: 163, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 163-171 number, decimal places not stated
				{Name: "Art der Heilkosten", Pos: 172, Len: 1},                                  // 172 text
				{Name: "Heilkosten Beitragssatz", Pos: 173, Len: 7, Kind: Numeric, Decimals: 5}, // 173-179 number, 5 decimals
				// Supplement S8 at position 180 (release 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Feste Rente", Pos: 180, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 180-188 number, decimal places not stated
				{Name: "Feste Rente Beitragssatz", Pos: 189, Len: 7, Kind: Numeric, Decimals: 5}, // 189-195 number, 5 decimals
				// Supplement S8 at position 196 (release 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Kosmetische Operationen", Pos: 196, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 196-204 number, decimal places not stated
				{Name: "Kosmetische Operationen Beitragssatz", Pos: 205, Len: 7, Kind: Numeric, Decimals: 5}, // 205-211 number, 5 decimals
				// Supplement S8 at position 212 (release 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Kurkosten", Pos: 212, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 212-220 number, decimal places not stated
				{Name: "Kurkosten Beitragssatz", Pos: 221, Len: 7, Kind: Numeric, Decimals: 5}, // 221-227 number, 5 decimals
				// Supplement S8 at position 228 (release 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Bergungskosten", Pos: 228, Len: 9, Kind: Numeric, DecimalsUnstated: true},           // 228-236 number, decimal places not stated
				{Name: "Bergungskosten Beitragssatz", Pos: 237, Len: 7, Kind: Numeric, Decimals: 5},         // 237-243 number, 5 decimals
				{Name: "Überführungskosten", Pos: 244, Len: 1, Table: "0052/1/18"},                          // 244 text, values in table 0052/1/18
				{Name: "Rückführungskosten", Pos: 245, Len: 1, Table: "0052/1/18"},                          // 245 text, values in table 0052/1/18
				{Name: "Prozentsatz progressive Invalidität", Pos: 246, Len: 6, Kind: Numeric, Decimals: 2}, // 246-251 number, 2 decimals
				{Name: "Mehrleistungsklausel", Pos: 252, Len: 1, Table: "0052/1/18"},                        // 252 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 253, Len: 3, Filler: true},                                       // 253-255 filler, blank
				// Supplement S4 at position 256 (release 2023): the page describes it as a repetition or constant ("X"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Zusätzliche Satzkennung", Pos: 256, Len: 1}, // 256 text
			},
		},
		// Record type 0220, part 3, line of business 030, version 2.5. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "3", PartPos: 43, Version: "2.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"3"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1},                               // 43 text
				{Name: "VP-Personennummer des Versicherers", Pos: 44, Len: 17},      // 44-60 text
				{Name: "VP-Personennummer des Vermittlers", Pos: 61, Len: 17},       // 61-77 text
				// Supplement S8 at position 78 (release 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Serviceleistungen", Pos: 78, Len: 9, Kind: Numeric, DecimalsUnstated: true},                          // 78-86 number, decimal places not stated
				{Name: "Serviceleistungen Beitragssatz", Pos: 87, Len: 7, Kind: Numeric, Decimals: 5},                        // 87-93 number, 5 decimals
				{Name: "Beitrag Serviceleistungen in Währungseinheiten", Pos: 94, Len: 12, Kind: Numeric, Decimals: 2},       // 94-105 number, 2 decimals
				{Name: "Beitrag Tod in Währungseinheiten", Pos: 106, Len: 12, Kind: Numeric, Decimals: 2},                    // 106-117 number, 2 decimals
				{Name: "Beitrag Invalidität in Währungseinheiten", Pos: 118, Len: 12, Kind: Numeric, Decimals: 2},            // 118-129 number, 2 decimals
				{Name: "Beitrag Tagegeld 1 in Währungseinheiten", Pos: 130, Len: 12, Kind: Numeric, Decimals: 2},             // 130-141 number, 2 decimals
				{Name: "Beitrag Tagegeld 2 in Währungseinheiten", Pos: 142, Len: 12, Kind: Numeric, Decimals: 2},             // 142-153 number, 2 decimals
				{Name: "Beitrag Krankenhaustagegeld in Währungseinheiten", Pos: 154, Len: 12, Kind: Numeric, Decimals: 2},    // 154-165 number, 2 decimals
				{Name: "Beitrag Genesungsgeld in Währungseinheiten", Pos: 166, Len: 12, Kind: Numeric, Decimals: 2},          // 166-177 number, 2 decimals
				{Name: "Beitrag Übergangsentschädigung in Währungseinheiten", Pos: 178, Len: 12, Kind: Numeric, Decimals: 2}, // 178-189 number, 2 decimals
				{Name: "Beitrag Heilkosten in Währungseinheiten", Pos: 190, Len: 12, Kind: Numeric, Decimals: 2},             // 190-201 number, 2 decimals
				{Name: "Beitrag Feste Rente in Währungseinheiten", Pos: 202, Len: 12, Kind: Numeric, Decimals: 2},            // 202-213 number, 2 decimals
				{Name: "Beitrag Kosmetische Operation in Währungseinheiten", Pos: 214, Len: 12, Kind: Numeric, Decimals: 2},  // 214-225 number, 2 decimals
				{Name: "Beitrag Kurkosten in Währungseinheiten", Pos: 226, Len: 12, Kind: Numeric, Decimals: 2},              // 226-237 number, 2 decimals
				{Name: "Beitrag Bergungskosten in Währungseinheiten", Pos: 238, Len: 12, Kind: Numeric, Decimals: 2},         // 238-249 number, 2 decimals
				// Supplement S2 at position 250 (release 2023): the page describes it as a repetition or constant ("3"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},                                                  // 250 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 251, Len: 6, Kind: Numeric}, // 251-256 number, no decimals
			},
		},
		// Record type 0220, part 4, line of business 030, version 2.5. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "4", PartPos: 49, Version: "2.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 249, Values: []string{"4"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                                // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric},                     // 43-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1},                                                                                   // 49 text
				{Name: "Beitragszahlung bis", Pos: 50, Len: 8, Kind: Date},                                                              // 50-57 date DDMMYYYY, unknown parts as 00
				{Name: "Rückgewährdatum", Pos: 58, Len: 8, Kind: Date},                                                                  // 58-65 date DDMMYYYY, unknown parts as 00
				{Name: "Rückgewährsumme zum Ablauf in Währungseinheiten", Pos: 66, Len: 14, Kind: Numeric, Decimals: 2},                 // 66-79 number, 2 decimals
				{Name: "Ablaufleistung incl. Überschussanteile in Währungseinheiten", Pos: 80, Len: 14, Kind: Numeric, Decimals: 2},     // 80-93 number, 2 decimals
				{Name: "Kapitalertragssteuer bei Ablauf", Pos: 94, Len: 14, Kind: Numeric, Decimals: 2},                                 // 94-107 number, 2 decimals
				{Name: "Solidaritätszuschlag bei Ablauf", Pos: 108, Len: 14, Kind: Numeric, Decimals: 2},                                // 108-121 number, 2 decimals
				{Name: "Rückkaufswert zum Berechnugsstichtag in Währungseinheiten", Pos: 122, Len: 14, Kind: Numeric, Decimals: 2},      // 122-135 number, 2 decimals
				{Name: "Berechnungsstichtag zum Rückkaufswert", Pos: 136, Len: 8, Kind: Date},                                           // 136-143 date DDMMYYYY, unknown parts as 00
				{Name: "Kapitalertragssteuer bei Rückkauf zum Berechnungsstichtag", Pos: 144, Len: 14, Kind: Numeric, Decimals: 2},      // 144-157 number, 2 decimals
				{Name: "Solidaritätszuschlag bei Rückkauf zum Berechnungsstichtag", Pos: 158, Len: 14, Kind: Numeric, Decimals: 2},      // 158-171 number, 2 decimals
				{Name: "Überschussanteile zum Berechnungsstichtag in Währungseinheiten", Pos: 172, Len: 14, Kind: Numeric, Decimals: 2}, // 172-185 number, 2 decimals
				{Name: "Ende der Rentenzahlung", Pos: 186, Len: 8, Kind: Date},                                                          // 186-193 date DDMMYYYY, unknown parts as 00
				{Name: "Dauer des Rentenbezugs in Monaten", Pos: 194, Len: 3, Kind: Numeric},                                            // 194-196 number, no decimals
				{Name: "Leerstellen", Pos: 197, Len: 52},                                                                                // 197-248 text
				// Supplement S2 at position 249 (release 2023): the page describes it as a repetition or constant ("4"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 249, Len: 1},   // 249 text
				{Name: "Leerstellen", Pos: 250, Len: 7, Filler: true}, // 250-256 filler, blank
			},
		},
		// Record type 0220, part 9, line of business 030, version 2.5. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "9", PartPos: 60, Version: "2.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"9"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                             // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                          // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                             // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                          // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                       // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                        // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                     // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 17},        // 43-59 text
				{Name: "Satznummer", Pos: 60, Len: 1},                                                        // 60 text
				{Name: "Lfd. Nummer der Satzart", Pos: 61, Len: 2},                                           // 61-62 text
				{Name: "Bezugsberechtigt im Leistungsfall", Pos: 63, Len: 1, Table: "0220.010.13/6/12"},      // 63 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Leistungsfall", Pos: 64, Len: 30},                    // 64-93 text
				{Name: "Bezugsrechtanteil im Leistungsfall", Pos: 94, Len: 5, Kind: Numeric, Decimals: 2},    // 94-98 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Leistungsfall", Pos: 99, Len: 1, Table: "0052/1/18"}, // 99 text, values in table 0052/1/18
				{Name: "Referenznummer", Pos: 100, Len: 7},                                                   // 100-106 text
				{Name: "Geburtsdatum der bezugsberechtigten Person", Pos: 107, Len: 8, Kind: Date},           // 107-114 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 115, Len: 135, Filler: true},                                      // 115-249 filler, blank
				// Supplement S2 at position 250 (release 2023): the page describes it as a repetition or constant ("9"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},                                                  // 250 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 251, Len: 6, Kind: Numeric}, // 251-256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 030, version 2.4. Described in the releases 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "1", PartPos: 49, Version: "2.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"1"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric},                  // 43-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1},                                                                                // 49 text
				{Name: "Bezeichnung Personengruppe", Pos: 50, Len: 30},                                                               // 50-79 text
				{Name: "Anzahl der VP pro Personengruppe", Pos: 80, Len: 6, Kind: Numeric},                                           // 80-85 number, no decimals
				{Name: "Name der VP", Pos: 86, Len: 30},                                                                              // 86-115 text
				{Name: "Vorname der VP", Pos: 116, Len: 30},                                                                          // 116-145 text
				{Name: "Geburtsdatum der VP", Pos: 146, Len: 8, Kind: Date},                                                          // 146-153 date DDMMYYYY, unknown parts as 00
				{Name: "Geschlecht der VP", Pos: 154, Len: 1, Table: "0100/1/25"},                                                    // 154 text, values in table 0100/1/25
				{Name: "Berufsschlüssel", Pos: 155, Len: 3, Kind: Numeric},                                                           // 155-157 number, no decimals
				{Name: "Beruf - Text", Pos: 158, Len: 30},                                                                            // 158-187 text
				{Name: "Gefahrengruppe", Pos: 188, Len: 1, Table: "0102/1/11"},                                                       // 188 text, values in table 0102/1/11
				{Name: "Tarif", Pos: 189, Len: 1, Table: "0220.030/1/19"},                                                            // 189 text, values in table 0220.030/1/19
				{Name: "Deckungsumfang", Pos: 190, Len: 1, Table: "0220.030/1/20"},                                                   // 190 text, values in table 0220.030/1/20
				{Name: "Währungsschlüssel", Pos: 191, Len: 3, Table: "anlage-3"},                                                     // 191-193 text, values in table anlage-3
				{Name: "Zuschlag in %", Pos: 194, Len: 5, Kind: Numeric, Decimals: 2},                                                // 194-198 number, 2 decimals
				{Name: "Abschlag in %", Pos: 199, Len: 5, Kind: Numeric, Decimals: 2},                                                // 199-203 number, 2 decimals
				{Name: "Beitrag pro VP oder pro Personengruppe in Währungseinheiten", Pos: 204, Len: 12, Kind: Numeric, Decimals: 2}, // 204-215 number, 2 decimals
				{Name: "Einschlussdatum VP / Personengruppe", Pos: 216, Len: 8, Kind: Date},                                          // 216-223 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschlussdatum VP / Personengruppe", Pos: 224, Len: 8, Kind: Date},                                          // 224-231 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 232, Len: 8, Kind: Date},                                                               // 232-239 date DDMMYYYY, unknown parts as 00
				{Name: "Besondere Vereinbarungen zum Fluggastrisiko", Pos: 240, Len: 1, Table: "0052/1/18"},                          // 240 text, values in table 0052/1/18
				{Name: "passives Kriegsrisiko", Pos: 241, Len: 1, Table: "0220.030/1/29"},                                            // 241 text, values in table 0220.030/1/29
				{Name: "Kündigungsklausel VP/ Personengruppe gestrichen", Pos: 242, Len: 1, Table: "0052/1/18"},                      // 242 text, values in table 0052/1/18
				{Name: "Eintrittsalter der VP", Pos: 243, Len: 2, Kind: Numeric},                                                     // 243-244 number, no decimals
				{Name: "Altersgruppe", Pos: 245, Len: 2, Table: "0220.030/1/32"},                                                     // 245-246 text, values in table 0220.030/1/32
				{Name: "Leerstellen", Pos: 247, Len: 3},                                                                              // 247-249 text
				// Supplement S2 at position 250 (release 2018): the page describes it as a repetition or constant ("1"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},                                       // 250 text
				{Name: "Art des Berufsschlüsselverzeichnisses", Pos: 251, Len: 1, Table: "0210.020/1/30"}, // 251 text, values in table 0210.020/1/30
				{Name: "Leerstellen", Pos: 252, Len: 5, Filler: true},                                     // 252-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 030, version 2.4. Described in the releases 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "2", PartPos: 49, Version: "2.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 256, Values: []string{"X"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                 // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                            // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric}, // 43-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1},                                                               // 49 text
				// Supplement S8 at position 50 (release 2018): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Tod", Pos: 50, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 50-58 number, decimal places not stated
				{Name: "Tod-Beitragssatz", Pos: 59, Len: 7, Kind: Numeric, Decimals: 5}, // 59-65 number, 5 decimals
				// Supplement S8 at position 66 (release 2018): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Invalidität", Pos: 66, Len: 9, Kind: Numeric, DecimalsUnstated: true},            // 66-74 number, decimal places not stated
				{Name: "Kennung Gliedertaxe", Pos: 75, Len: 1, Table: "0220.030/2/13"},                   // 75 text, values in table 0220.030/2/13
				{Name: "Kennung progressive Invalidität", Pos: 76, Len: 1, Table: "0052/1/18"},           // 76 text, values in table 0052/1/18
				{Name: "Invalidität-Beitragssatz", Pos: 77, Len: 7, Kind: Numeric, Decimals: 5},          // 77-83 number, 5 decimals
				{Name: "Tagegeld 1", Pos: 84, Len: 7, Kind: Numeric, Decimals: 1},                        // 84-90 number, 1 decimals
				{Name: "Beginn Tagegeld 1 ab Tag", Pos: 91, Len: 3, Kind: Numeric},                       // 91-93 number, no decimals
				{Name: "Tagegeld 1 Beitragssatz", Pos: 94, Len: 7, Kind: Numeric, Decimals: 5},           // 94-100 number, 5 decimals
				{Name: "Tagegeld 2", Pos: 101, Len: 7, Kind: Numeric, Decimals: 1},                       // 101-107 number, 1 decimals
				{Name: "Beginn Tagegeld 2 ab Tag", Pos: 108, Len: 3, Kind: Numeric},                      // 108-110 number, no decimals
				{Name: "Tagegeld 2 Beitragssatz", Pos: 111, Len: 7, Kind: Numeric, Decimals: 5},          // 111-117 number, 5 decimals
				{Name: "Krankenhaustagegeld", Pos: 118, Len: 7, Kind: Numeric, Decimals: 1},              // 118-124 number, 1 decimals
				{Name: "Krankenhaustagegeld Beitragssatz", Pos: 125, Len: 7, Kind: Numeric, Decimals: 5}, // 125-131 number, 5 decimals
				{Name: "Genesungsgeld", Pos: 132, Len: 7, Kind: Numeric, Decimals: 1},                    // 132-138 number, 1 decimals
				{Name: "Genesungsgeld Beitragssatz", Pos: 139, Len: 7, Kind: Numeric, Decimals: 5},       // 139-145 number, 5 decimals
				// Supplement S8 at position 146 (release 2018): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Übergangsentschädigung", Pos: 146, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 146-154 number, decimal places not stated
				{Name: "Kennung Übergangsentschädigung", Pos: 155, Len: 1},                                  // 155 text
				{Name: "Übergangsentschädigung Beitragssatz", Pos: 156, Len: 7, Kind: Numeric, Decimals: 5}, // 156-162 number, 5 decimals
				// Supplement S8 at position 163 (release 2018): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Heilkosten", Pos: 163, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 163-171 number, decimal places not stated
				{Name: "Art der Heilkosten", Pos: 172, Len: 1},                                  // 172 text
				{Name: "Heilkosten Beitragssatz", Pos: 173, Len: 7, Kind: Numeric, Decimals: 5}, // 173-179 number, 5 decimals
				// Supplement S8 at position 180 (release 2018): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Feste Rente", Pos: 180, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 180-188 number, decimal places not stated
				{Name: "Feste Rente Beitragssatz", Pos: 189, Len: 7, Kind: Numeric, Decimals: 5}, // 189-195 number, 5 decimals
				// Supplement S8 at position 196 (release 2018): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Kosmetische Operationen", Pos: 196, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 196-204 number, decimal places not stated
				{Name: "Kosmetische Operationen Beitragssatz", Pos: 205, Len: 7, Kind: Numeric, Decimals: 5}, // 205-211 number, 5 decimals
				// Supplement S8 at position 212 (release 2018): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Kurkosten", Pos: 212, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 212-220 number, decimal places not stated
				{Name: "Kurkosten Beitragssatz", Pos: 221, Len: 7, Kind: Numeric, Decimals: 5}, // 221-227 number, 5 decimals
				// Supplement S8 at position 228 (release 2018): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Bergungskosten", Pos: 228, Len: 9, Kind: Numeric, DecimalsUnstated: true},           // 228-236 number, decimal places not stated
				{Name: "Bergungskosten Beitragssatz", Pos: 237, Len: 7, Kind: Numeric, Decimals: 5},         // 237-243 number, 5 decimals
				{Name: "Überführungskosten", Pos: 244, Len: 1, Table: "0052/1/18"},                          // 244 text, values in table 0052/1/18
				{Name: "Rückführungskosten", Pos: 245, Len: 1, Table: "0052/1/18"},                          // 245 text, values in table 0052/1/18
				{Name: "Prozentsatz progressive Invalidität", Pos: 246, Len: 6, Kind: Numeric, Decimals: 2}, // 246-251 number, 2 decimals
				{Name: "Mehrleistungsklausel", Pos: 252, Len: 1, Table: "0052/1/18"},                        // 252 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 253, Len: 3, Filler: true},                                       // 253-255 filler, blank
				// Supplement S4 at position 256 (release 2018): the page describes it as a repetition or constant ("X"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Zusätzliche Satzkennung", Pos: 256, Len: 1}, // 256 text
			},
		},
		// Record type 0220, part 3, line of business 030, version 2.4. Described in the releases 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "3", PartPos: 43, Version: "2.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"3"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1},                               // 43 text
				{Name: "VP-Personennummer des Versicherers", Pos: 44, Len: 17},      // 44-60 text
				{Name: "VP-Personennummer des Vermittlers", Pos: 61, Len: 17},       // 61-77 text
				// Supplement S8 at position 78 (release 2018): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Serviceleistungen", Pos: 78, Len: 9, Kind: Numeric, DecimalsUnstated: true},                          // 78-86 number, decimal places not stated
				{Name: "Serviceleistungen Beitragssatz", Pos: 87, Len: 7, Kind: Numeric, Decimals: 5},                        // 87-93 number, 5 decimals
				{Name: "Beitrag Serviceleistungen in Währungseinheiten", Pos: 94, Len: 12, Kind: Numeric, Decimals: 2},       // 94-105 number, 2 decimals
				{Name: "Beitrag Tod in Währungseinheiten", Pos: 106, Len: 12, Kind: Numeric, Decimals: 2},                    // 106-117 number, 2 decimals
				{Name: "Beitrag Invalidität in Währungseinheiten", Pos: 118, Len: 12, Kind: Numeric, Decimals: 2},            // 118-129 number, 2 decimals
				{Name: "Beitrag Tagegeld 1 in Währungseinheiten", Pos: 130, Len: 12, Kind: Numeric, Decimals: 2},             // 130-141 number, 2 decimals
				{Name: "Beitrag Tagegeld 2 in Währungseinheiten", Pos: 142, Len: 12, Kind: Numeric, Decimals: 2},             // 142-153 number, 2 decimals
				{Name: "Beitrag Krankenhaustagegeld in Währungseinheiten", Pos: 154, Len: 12, Kind: Numeric, Decimals: 2},    // 154-165 number, 2 decimals
				{Name: "Beitrag Genesungsgeld in Währungseinheiten", Pos: 166, Len: 12, Kind: Numeric, Decimals: 2},          // 166-177 number, 2 decimals
				{Name: "Beitrag Übergangsentschädigung in Währungseinheiten", Pos: 178, Len: 12, Kind: Numeric, Decimals: 2}, // 178-189 number, 2 decimals
				{Name: "Beitrag Heilkosten in Währungseinheiten", Pos: 190, Len: 12, Kind: Numeric, Decimals: 2},             // 190-201 number, 2 decimals
				{Name: "Beitrag Feste Rente in Währungseinheiten", Pos: 202, Len: 12, Kind: Numeric, Decimals: 2},            // 202-213 number, 2 decimals
				{Name: "Beitrag Kosmetische Operation in Währungseinheiten", Pos: 214, Len: 12, Kind: Numeric, Decimals: 2},  // 214-225 number, 2 decimals
				{Name: "Beitrag Kurkosten in Währungseinheiten", Pos: 226, Len: 12, Kind: Numeric, Decimals: 2},              // 226-237 number, 2 decimals
				{Name: "Beitrag Bergungskosten in Währungseinheiten", Pos: 238, Len: 12, Kind: Numeric, Decimals: 2},         // 238-249 number, 2 decimals
				// Supplement S2 at position 250 (release 2018): the page describes it as a repetition or constant ("3"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},                                                  // 250 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 251, Len: 6, Kind: Numeric}, // 251-256 number, no decimals
			},
		},
		// Record type 0220, part 4, line of business 030, version 2.4. Described in the releases 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "4", PartPos: 49, Version: "2.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 249, Values: []string{"4"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                                // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric},                     // 43-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1},                                                                                   // 49 text
				{Name: "Beitragszahlung bis", Pos: 50, Len: 8, Kind: Date},                                                              // 50-57 date DDMMYYYY, unknown parts as 00
				{Name: "Rückgewährdatum", Pos: 58, Len: 8, Kind: Date},                                                                  // 58-65 date DDMMYYYY, unknown parts as 00
				{Name: "Rückgewährsumme zum Ablauf in Währungseinheiten", Pos: 66, Len: 14, Kind: Numeric, Decimals: 2},                 // 66-79 number, 2 decimals
				{Name: "Ablaufleistung incl. Überschussanteile in Währungseinheiten", Pos: 80, Len: 14, Kind: Numeric, Decimals: 2},     // 80-93 number, 2 decimals
				{Name: "Kapitalertragssteuer bei Ablauf", Pos: 94, Len: 14, Kind: Numeric, Decimals: 2},                                 // 94-107 number, 2 decimals
				{Name: "Solidaritätszuschlag bei Ablauf", Pos: 108, Len: 14, Kind: Numeric, Decimals: 2},                                // 108-121 number, 2 decimals
				{Name: "Rückkaufswert zum Berechnugsstichtag in Währungseinheiten", Pos: 122, Len: 14, Kind: Numeric, Decimals: 2},      // 122-135 number, 2 decimals
				{Name: "Berechnungsstichtag zum Rückkaufswert", Pos: 136, Len: 8, Kind: Date},                                           // 136-143 date DDMMYYYY, unknown parts as 00
				{Name: "Kapitalertragssteuer bei Rückkauf zum Berechnungsstichtag", Pos: 144, Len: 14, Kind: Numeric, Decimals: 2},      // 144-157 number, 2 decimals
				{Name: "Solidaritätszuschlag bei Rückkauf zum Berechnungsstichtag", Pos: 158, Len: 14, Kind: Numeric, Decimals: 2},      // 158-171 number, 2 decimals
				{Name: "Überschussanteile zum Berechnungsstichtag in Währungseinheiten", Pos: 172, Len: 14, Kind: Numeric, Decimals: 2}, // 172-185 number, 2 decimals
				{Name: "Ende der Rentenzahlung", Pos: 186, Len: 8, Kind: Date},                                                          // 186-193 date DDMMYYYY, unknown parts as 00
				{Name: "Dauer des Rentenbezugs in Monaten", Pos: 194, Len: 3, Kind: Numeric},                                            // 194-196 number, no decimals
				{Name: "Leerstellen", Pos: 197, Len: 52},                                                                                // 197-248 text
				// Supplement S2 at position 249 (release 2018): the page describes it as a repetition or constant ("4"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 249, Len: 1},   // 249 text
				{Name: "Leerstellen", Pos: 250, Len: 7, Filler: true}, // 250-256 filler, blank
			},
		},
		// Record type 0220, part 9, line of business 030, version 2.4. Described in the releases 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "9", PartPos: 60, Version: "2.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"9"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                             // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                          // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                             // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                          // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                       // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                        // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                     // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 17},        // 43-59 text
				{Name: "Satznummer", Pos: 60, Len: 1},                                                        // 60 text
				{Name: "Lfd. Nummer der Satzart", Pos: 61, Len: 2},                                           // 61-62 text
				{Name: "Bezugsberechtigt im Leistungsfall", Pos: 63, Len: 1, Table: "0220.010.13/6/12"},      // 63 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Leistungsfall", Pos: 64, Len: 30},                    // 64-93 text
				{Name: "Bezugsrechtanteil im Leistungsfall", Pos: 94, Len: 5, Kind: Numeric, Decimals: 2},    // 94-98 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Leistungsfall", Pos: 99, Len: 1, Table: "0052/1/18"}, // 99 text, values in table 0052/1/18
				{Name: "Referenznummer", Pos: 100, Len: 7},                                                   // 100-106 text
				{Name: "Geburtsdatum der bezugsberechtigten Person", Pos: 107, Len: 8, Kind: Date},           // 107-114 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 115, Len: 135, Filler: true},                                      // 115-249 filler, blank
				// Supplement S2 at position 250 (release 2018): the page describes it as a repetition or constant ("9"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},                                                  // 250 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 251, Len: 6, Kind: Numeric}, // 251-256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 030, version 2.3. Described in the releases 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "1", PartPos: 49, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"1"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric},                  // 43-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1},                                                                                // 49 text
				{Name: "Bezeichnung Personengruppe", Pos: 50, Len: 30},                                                               // 50-79 text
				{Name: "Anzahl der VP pro Personengruppe", Pos: 80, Len: 6, Kind: Numeric},                                           // 80-85 number, no decimals
				{Name: "Name der VP", Pos: 86, Len: 30},                                                                              // 86-115 text
				{Name: "Vorname der VP", Pos: 116, Len: 30},                                                                          // 116-145 text
				{Name: "Geburtsdatum der VP", Pos: 146, Len: 8, Kind: Date},                                                          // 146-153 date DDMMYYYY, unknown parts as 00
				{Name: "Geschlecht der VP", Pos: 154, Len: 1, Table: "0100/1/25"},                                                    // 154 text, values in table 0100/1/25
				{Name: "Berufsschlüssel", Pos: 155, Len: 3, Kind: Numeric},                                                           // 155-157 number, no decimals
				{Name: "Beruf - Text", Pos: 158, Len: 30},                                                                            // 158-187 text
				{Name: "Gefahrengruppe", Pos: 188, Len: 1, Table: "0102/1/11"},                                                       // 188 text, values in table 0102/1/11
				{Name: "Tarif", Pos: 189, Len: 1, Table: "0220.030/1/19"},                                                            // 189 text, values in table 0220.030/1/19
				{Name: "Deckungsumfang", Pos: 190, Len: 1, Table: "0220.030/1/20"},                                                   // 190 text, values in table 0220.030/1/20
				{Name: "Währungsschlüssel", Pos: 191, Len: 3, Table: "anlage-3"},                                                     // 191-193 text, values in table anlage-3
				{Name: "Zuschlag in %", Pos: 194, Len: 5, Kind: Numeric, Decimals: 2},                                                // 194-198 number, 2 decimals
				{Name: "Abschlag in %", Pos: 199, Len: 5, Kind: Numeric, Decimals: 2},                                                // 199-203 number, 2 decimals
				{Name: "Beitrag pro VP oder pro Personengruppe in Währungseinheiten", Pos: 204, Len: 12, Kind: Numeric, Decimals: 2}, // 204-215 number, 2 decimals
				{Name: "Einschlussdatum VP / Personengruppe", Pos: 216, Len: 8, Kind: Date},                                          // 216-223 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschlussdatum VP / Personengruppe", Pos: 224, Len: 8, Kind: Date},                                          // 224-231 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 232, Len: 8, Kind: Date},                                                               // 232-239 date DDMMYYYY, unknown parts as 00
				{Name: "Besondere Vereinbarungen zum Fluggastrisiko", Pos: 240, Len: 1, Table: "0052/1/18"},                          // 240 text, values in table 0052/1/18
				{Name: "passives Kriegsrisiko", Pos: 241, Len: 1, Table: "0220.030/1/29"},                                            // 241 text, values in table 0220.030/1/29
				{Name: "Kündigungsklausel VP/ Personengruppe gestrichen", Pos: 242, Len: 1, Table: "0052/1/18"},                      // 242 text, values in table 0052/1/18
				{Name: "Eintrittsalter der VP", Pos: 243, Len: 2, Kind: Numeric},                                                     // 243-244 number, no decimals
				{Name: "Altersgruppe", Pos: 245, Len: 2, Table: "0220.030/1/32"},                                                     // 245-246 text, values in table 0220.030/1/32
				{Name: "Leerstellen", Pos: 247, Len: 3},                                                                              // 247-249 text
				// Supplement S2 at position 250 (release 2013, 2015): the page describes it as a repetition or constant ("1"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},                                       // 250 text
				{Name: "Art des Berufsschlüsselverzeichnisses", Pos: 251, Len: 1, Table: "0210.020/1/30"}, // 251 text, values in table 0210.020/1/30
				{Name: "Leerstellen", Pos: 252, Len: 5, Filler: true},                                     // 252-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 030, version 2.3. Described in the releases 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "2", PartPos: 49, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 256, Values: []string{"X"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                 // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                            // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric}, // 43-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1},                                                               // 49 text
				// Supplement S8 at position 50 (release 2013, 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Tod", Pos: 50, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 50-58 number, decimal places not stated
				{Name: "Tod-Beitragssatz", Pos: 59, Len: 7, Kind: Numeric, Decimals: 5}, // 59-65 number, 5 decimals
				// Supplement S8 at position 66 (release 2013, 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Invalidität", Pos: 66, Len: 9, Kind: Numeric, DecimalsUnstated: true},            // 66-74 number, decimal places not stated
				{Name: "Kennung Gliedertaxe", Pos: 75, Len: 1, Table: "0220.030/2/13"},                   // 75 text, values in table 0220.030/2/13
				{Name: "Kennung progressive Invalidität", Pos: 76, Len: 1, Table: "0052/1/18"},           // 76 text, values in table 0052/1/18
				{Name: "Invalidität-Beitragssatz", Pos: 77, Len: 7, Kind: Numeric, Decimals: 5},          // 77-83 number, 5 decimals
				{Name: "Tagegeld 1", Pos: 84, Len: 7, Kind: Numeric, Decimals: 1},                        // 84-90 number, 1 decimals
				{Name: "Beginn Tagegeld 1 ab Tag", Pos: 91, Len: 3, Kind: Numeric},                       // 91-93 number, no decimals
				{Name: "Tagegeld 1 Beitragssatz", Pos: 94, Len: 7, Kind: Numeric, Decimals: 5},           // 94-100 number, 5 decimals
				{Name: "Tagegeld 2", Pos: 101, Len: 7, Kind: Numeric, Decimals: 1},                       // 101-107 number, 1 decimals
				{Name: "Beginn Tagegeld 2 ab Tag", Pos: 108, Len: 3, Kind: Numeric},                      // 108-110 number, no decimals
				{Name: "Tagegeld 2 Beitragssatz", Pos: 111, Len: 7, Kind: Numeric, Decimals: 5},          // 111-117 number, 5 decimals
				{Name: "Krankenhaustagegeld", Pos: 118, Len: 7, Kind: Numeric, Decimals: 1},              // 118-124 number, 1 decimals
				{Name: "Krankenhaustagegeld Beitragssatz", Pos: 125, Len: 7, Kind: Numeric, Decimals: 5}, // 125-131 number, 5 decimals
				{Name: "Genesungsgeld", Pos: 132, Len: 7, Kind: Numeric, Decimals: 1},                    // 132-138 number, 1 decimals
				{Name: "Genesungsgeld Beitragssatz", Pos: 139, Len: 7, Kind: Numeric, Decimals: 5},       // 139-145 number, 5 decimals
				// Supplement S8 at position 146 (release 2013, 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Übergangsentschädigung", Pos: 146, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 146-154 number, decimal places not stated
				{Name: "Kennung Übergangsentschädigung", Pos: 155, Len: 1},                                  // 155 text
				{Name: "Übergangsentschädigung Beitragssatz", Pos: 156, Len: 7, Kind: Numeric, Decimals: 5}, // 156-162 number, 5 decimals
				// Supplement S8 at position 163 (release 2013, 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Heilkosten", Pos: 163, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 163-171 number, decimal places not stated
				{Name: "Art der Heilkosten", Pos: 172, Len: 1},                                  // 172 text
				{Name: "Heilkosten Beitragssatz", Pos: 173, Len: 7, Kind: Numeric, Decimals: 5}, // 173-179 number, 5 decimals
				// Supplement S8 at position 180 (release 2013, 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Feste Rente", Pos: 180, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 180-188 number, decimal places not stated
				{Name: "Feste Rente Beitragssatz", Pos: 189, Len: 7, Kind: Numeric, Decimals: 5}, // 189-195 number, 5 decimals
				// Supplement S8 at position 196 (release 2013, 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Kosmetische Operationen", Pos: 196, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 196-204 number, decimal places not stated
				{Name: "Kosmetische Operationen Beitragssatz", Pos: 205, Len: 7, Kind: Numeric, Decimals: 5}, // 205-211 number, 5 decimals
				// Supplement S8 at position 212 (release 2013, 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Kurkosten", Pos: 212, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 212-220 number, decimal places not stated
				{Name: "Kurkosten Beitragssatz", Pos: 221, Len: 7, Kind: Numeric, Decimals: 5}, // 221-227 number, 5 decimals
				// Supplement S8 at position 228 (release 2013, 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Bergungskosten", Pos: 228, Len: 9, Kind: Numeric, DecimalsUnstated: true},           // 228-236 number, decimal places not stated
				{Name: "Bergungskosten Beitragssatz", Pos: 237, Len: 7, Kind: Numeric, Decimals: 5},         // 237-243 number, 5 decimals
				{Name: "Überführungskosten", Pos: 244, Len: 1, Table: "0052/1/18"},                          // 244 text, values in table 0052/1/18
				{Name: "Rückführungskosten", Pos: 245, Len: 1, Table: "0052/1/18"},                          // 245 text, values in table 0052/1/18
				{Name: "Prozentsatz progressive Invalidität", Pos: 246, Len: 6, Kind: Numeric, Decimals: 2}, // 246-251 number, 2 decimals
				{Name: "Mehrleistungsklausel", Pos: 252, Len: 1, Table: "0052/1/18"},                        // 252 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 253, Len: 3, Filler: true},                                       // 253-255 filler, blank
				// Supplement S4 at position 256 (release 2013, 2015): the page describes it as a repetition or constant ("X"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Zusätzliche Satzkennung", Pos: 256, Len: 1}, // 256 text
			},
		},
		// Record type 0220, part 3, line of business 030, version 2.3. Described in the releases 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "3", PartPos: 43, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"3"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1},                               // 43 text
				{Name: "VP-Personennummer des Versicherers", Pos: 44, Len: 17},      // 44-60 text
				{Name: "VP-Personennummer des Vermittlers", Pos: 61, Len: 17},       // 61-77 text
				// Supplement S8 at position 78 (release 2013, 2015): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Serviceleistungen", Pos: 78, Len: 9, Kind: Numeric, DecimalsUnstated: true},                          // 78-86 number, decimal places not stated
				{Name: "Serviceleistungen Beitragssatz", Pos: 87, Len: 7, Kind: Numeric, Decimals: 5},                        // 87-93 number, 5 decimals
				{Name: "Beitrag Serviceleistungen in Währungseinheiten", Pos: 94, Len: 12, Kind: Numeric, Decimals: 2},       // 94-105 number, 2 decimals
				{Name: "Beitrag Tod in Währungseinheiten", Pos: 106, Len: 12, Kind: Numeric, Decimals: 2},                    // 106-117 number, 2 decimals
				{Name: "Beitrag Invalidität in Währungseinheiten", Pos: 118, Len: 12, Kind: Numeric, Decimals: 2},            // 118-129 number, 2 decimals
				{Name: "Beitrag Tagegeld 1 in Währungseinheiten", Pos: 130, Len: 12, Kind: Numeric, Decimals: 2},             // 130-141 number, 2 decimals
				{Name: "Beitrag Tagegeld 2 in Währungseinheiten", Pos: 142, Len: 12, Kind: Numeric, Decimals: 2},             // 142-153 number, 2 decimals
				{Name: "Beitrag Krankenhaustagegeld in Währungseinheiten", Pos: 154, Len: 12, Kind: Numeric, Decimals: 2},    // 154-165 number, 2 decimals
				{Name: "Beitrag Genesungsgeld in Währungseinheiten", Pos: 166, Len: 12, Kind: Numeric, Decimals: 2},          // 166-177 number, 2 decimals
				{Name: "Beitrag Übergangsentschädigung in Währungseinheiten", Pos: 178, Len: 12, Kind: Numeric, Decimals: 2}, // 178-189 number, 2 decimals
				{Name: "Beitrag Heilkosten in Währungseinheiten", Pos: 190, Len: 12, Kind: Numeric, Decimals: 2},             // 190-201 number, 2 decimals
				{Name: "Beitrag Feste Rente in Währungseinheiten", Pos: 202, Len: 12, Kind: Numeric, Decimals: 2},            // 202-213 number, 2 decimals
				{Name: "Beitrag Kosmetische Operation in Währungseinheiten", Pos: 214, Len: 12, Kind: Numeric, Decimals: 2},  // 214-225 number, 2 decimals
				{Name: "Beitrag Kurkosten in Währungseinheiten", Pos: 226, Len: 12, Kind: Numeric, Decimals: 2},              // 226-237 number, 2 decimals
				{Name: "Beitrag Bergungskosten in Währungseinheiten", Pos: 238, Len: 12, Kind: Numeric, Decimals: 2},         // 238-249 number, 2 decimals
				// Supplement S2 at position 250 (release 2013, 2015): the page describes it as a repetition or constant ("3"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},                                                  // 250 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 251, Len: 6, Kind: Numeric}, // 251-256 number, no decimals
			},
		},
		// Record type 0220, part 4, line of business 030, version 2.3. Described in the releases 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "4", PartPos: 49, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"4"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                                // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric},                     // 43-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1},                                                                                   // 49 text
				{Name: "Beitragszahlung bis", Pos: 50, Len: 8, Kind: Date},                                                              // 50-57 date DDMMYYYY, unknown parts as 00
				{Name: "Rückgewährdatum", Pos: 58, Len: 8, Kind: Date},                                                                  // 58-65 date DDMMYYYY, unknown parts as 00
				{Name: "Rückgewährsumme zum Ablauf in Währungseinheiten", Pos: 66, Len: 14, Kind: Numeric, Decimals: 2},                 // 66-79 number, 2 decimals
				{Name: "Ablaufleistung incl. Überschussanteile in Währungseinheiten", Pos: 80, Len: 14, Kind: Numeric, Decimals: 2},     // 80-93 number, 2 decimals
				{Name: "Kapitalertragssteuer bei Ablauf", Pos: 94, Len: 14, Kind: Numeric, Decimals: 2},                                 // 94-107 number, 2 decimals
				{Name: "Solidaritätszuschlag bei Ablauf", Pos: 108, Len: 14, Kind: Numeric, Decimals: 2},                                // 108-121 number, 2 decimals
				{Name: "Rückkaufswert zum Berechnugsstichtag in Währungseinheiten", Pos: 122, Len: 14, Kind: Numeric, Decimals: 2},      // 122-135 number, 2 decimals
				{Name: "Berechnungsstichtag zum Rückkaufswert", Pos: 136, Len: 8, Kind: Date},                                           // 136-143 date DDMMYYYY, unknown parts as 00
				{Name: "Kapitalertragssteuer bei Rückkauf zum Berechnungsstichtag", Pos: 144, Len: 14, Kind: Numeric, Decimals: 2},      // 144-157 number, 2 decimals
				{Name: "Solidaritätszuschlag bei Rückkauf zum Berechnungsstichtag", Pos: 158, Len: 14, Kind: Numeric, Decimals: 2},      // 158-171 number, 2 decimals
				{Name: "Überschussanteile zum Berechnungsstichtag in Währungseinheiten", Pos: 172, Len: 14, Kind: Numeric, Decimals: 2}, // 172-185 number, 2 decimals
				{Name: "Leerstellen", Pos: 186, Len: 64},                                                                                // 186-249 text
				// Supplement S2 at position 250 (release 2013, 2015): the page describes it as a repetition or constant ("4"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},   // 250 text
				{Name: "Leerstellen", Pos: 251, Len: 6, Filler: true}, // 251-256 filler, blank
			},
		},
		// Record type 0220, part 9, line of business 030, version 2.3. Described in the releases 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "9", PartPos: 60, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"9"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                             // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                          // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                             // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                          // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                       // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                        // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                     // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 17},        // 43-59 text
				{Name: "Satznummer", Pos: 60, Len: 1},                                                        // 60 text
				{Name: "Lfd. Nummer der Satzart", Pos: 61, Len: 2},                                           // 61-62 text
				{Name: "Bezugsberechtigt im Leistungsfall", Pos: 63, Len: 1, Table: "0220.010.13/6/12"},      // 63 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Leistungsfall", Pos: 64, Len: 30},                    // 64-93 text
				{Name: "Bezugsrechtanteil im Leistungsfall", Pos: 94, Len: 5, Kind: Numeric, Decimals: 2},    // 94-98 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Leistungsfall", Pos: 99, Len: 1, Table: "0052/1/18"}, // 99 text, values in table 0052/1/18
				{Name: "Referenznummer", Pos: 100, Len: 7},                                                   // 100-106 text
				{Name: "Geburtsdatum der bezugsberechtigten Person", Pos: 107, Len: 8, Kind: Date},           // 107-114 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 115, Len: 135, Filler: true},                                      // 115-249 filler, blank
				// Supplement S2 at position 250 (release 2013, 2015): the page describes it as a repetition or constant ("9"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},                                                  // 250 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 251, Len: 6, Kind: Numeric}, // 251-256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 030, version 2.2. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "1", PartPos: 49, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"1"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric},                  // 43-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1},                                                                                // 49 text
				{Name: "Bezeichnung Personengruppe", Pos: 50, Len: 30},                                                               // 50-79 text
				{Name: "Anzahl der VP pro Personengruppe", Pos: 80, Len: 6, Kind: Numeric},                                           // 80-85 number, no decimals
				{Name: "Name der VP", Pos: 86, Len: 30},                                                                              // 86-115 text
				{Name: "Vorname der VP", Pos: 116, Len: 30},                                                                          // 116-145 text
				{Name: "Geburtsdatum der VP", Pos: 146, Len: 8, Kind: Date},                                                          // 146-153 date DDMMYYYY, unknown parts as 00
				{Name: "Geschlecht der VP", Pos: 154, Len: 1, Table: "0100/1/25"},                                                    // 154 text, values in table 0100/1/25
				{Name: "Berufsschlüssel", Pos: 155, Len: 3, Kind: Numeric},                                                           // 155-157 number, no decimals
				{Name: "Beruf - Text", Pos: 158, Len: 30},                                                                            // 158-187 text
				{Name: "Gefahrengruppe", Pos: 188, Len: 1, Table: "0102/1/11"},                                                       // 188 text, values in table 0102/1/11
				{Name: "Tarif", Pos: 189, Len: 1, Table: "0220.030/1/19"},                                                            // 189 text, values in table 0220.030/1/19
				{Name: "Deckungsumfang", Pos: 190, Len: 1, Table: "0220.030/1/20"},                                                   // 190 text, values in table 0220.030/1/20
				{Name: "Währungsschlüssel", Pos: 191, Len: 3, Table: "anlage-3"},                                                     // 191-193 text, values in table anlage-3
				{Name: "Zuschlag in %", Pos: 194, Len: 5, Kind: Numeric, Decimals: 2},                                                // 194-198 number, 2 decimals
				{Name: "Abschlag in %", Pos: 199, Len: 5, Kind: Numeric, Decimals: 2},                                                // 199-203 number, 2 decimals
				{Name: "Beitrag pro VP oder pro Personengruppe in Währungseinheiten", Pos: 204, Len: 12, Kind: Numeric, Decimals: 2}, // 204-215 number, 2 decimals
				{Name: "Einschlussdatum VP / Personengruppe", Pos: 216, Len: 8, Kind: Date},                                          // 216-223 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschlussdatum VP / Personengruppe", Pos: 224, Len: 8, Kind: Date},                                          // 224-231 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 232, Len: 8, Kind: Date},                                                               // 232-239 date DDMMYYYY, unknown parts as 00
				{Name: "Besondere Vereinbarungen zum Fluggastrisiko", Pos: 240, Len: 1, Table: "0052/1/18"},                          // 240 text, values in table 0052/1/18
				{Name: "passives Kriegsrisiko", Pos: 241, Len: 1, Table: "0220.030/1/29"},                                            // 241 text, values in table 0220.030/1/29
				{Name: "Kündigungsklausel VP/ Personengruppe gestrichen", Pos: 242, Len: 1, Table: "0052/1/18"},                      // 242 text, values in table 0052/1/18
				{Name: "Eintrittsalter der VP", Pos: 243, Len: 2, Kind: Numeric},                                                     // 243-244 number, no decimals
				{Name: "Altersgruppe", Pos: 245, Len: 2, Table: "0220.030/1/32"},                                                     // 245-246 text, values in table 0220.030/1/32
				{Name: "Leerstellen", Pos: 247, Len: 3},                                                                              // 247-249 text
				// Supplement S2 at position 250 (release 2009): the page describes it as a repetition or constant ("1"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},   // 250 text
				{Name: "Leerstellen", Pos: 251, Len: 6, Filler: true}, // 251-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 030, version 2.2. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "2", PartPos: 49, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 256, Values: []string{"X"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                 // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                            // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric}, // 43-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1},                                                               // 49 text
				// Supplement S8 at position 50 (release 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Tod", Pos: 50, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 50-58 number, decimal places not stated
				{Name: "Tod-Beitragssatz", Pos: 59, Len: 7, Kind: Numeric, Decimals: 5}, // 59-65 number, 5 decimals
				// Supplement S8 at position 66 (release 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Invalidität", Pos: 66, Len: 9, Kind: Numeric, DecimalsUnstated: true},            // 66-74 number, decimal places not stated
				{Name: "Kennung Gliedertaxe", Pos: 75, Len: 1, Table: "0220.030/2/13"},                   // 75 text, values in table 0220.030/2/13
				{Name: "Kennung progressive Invalidität", Pos: 76, Len: 1, Table: "0052/1/18"},           // 76 text, values in table 0052/1/18
				{Name: "Invalidität-Beitragssatz", Pos: 77, Len: 7, Kind: Numeric, Decimals: 5},          // 77-83 number, 5 decimals
				{Name: "Tagegeld 1", Pos: 84, Len: 7, Kind: Numeric, Decimals: 1},                        // 84-90 number, 1 decimals
				{Name: "Beginn Tagegeld 1 ab Tag", Pos: 91, Len: 3, Kind: Numeric},                       // 91-93 number, no decimals
				{Name: "Tagegeld 1 Beitragssatz", Pos: 94, Len: 7, Kind: Numeric, Decimals: 5},           // 94-100 number, 5 decimals
				{Name: "Tagegeld 2", Pos: 101, Len: 7, Kind: Numeric, Decimals: 1},                       // 101-107 number, 1 decimals
				{Name: "Beginn Tagegeld 2 ab Tag", Pos: 108, Len: 3, Kind: Numeric},                      // 108-110 number, no decimals
				{Name: "Tagegeld 2 Beitragssatz", Pos: 111, Len: 7, Kind: Numeric, Decimals: 5},          // 111-117 number, 5 decimals
				{Name: "Krankenhaustagegeld", Pos: 118, Len: 7, Kind: Numeric, Decimals: 1},              // 118-124 number, 1 decimals
				{Name: "Krankenhaustagegeld Beitragssatz", Pos: 125, Len: 7, Kind: Numeric, Decimals: 5}, // 125-131 number, 5 decimals
				{Name: "Genesungsgeld", Pos: 132, Len: 7, Kind: Numeric, Decimals: 1},                    // 132-138 number, 1 decimals
				{Name: "Genesungsgeld Beitragssatz", Pos: 139, Len: 7, Kind: Numeric, Decimals: 5},       // 139-145 number, 5 decimals
				// Supplement S8 at position 146 (release 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Übergangsentschädigung", Pos: 146, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 146-154 number, decimal places not stated
				{Name: "Kennung Übergangsentschädigung", Pos: 155, Len: 1},                                  // 155 text
				{Name: "Übergangsentschädigung Beitragssatz", Pos: 156, Len: 7, Kind: Numeric, Decimals: 5}, // 156-162 number, 5 decimals
				// Supplement S8 at position 163 (release 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Heilkosten", Pos: 163, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 163-171 number, decimal places not stated
				{Name: "Art der Heilkosten", Pos: 172, Len: 1},                                  // 172 text
				{Name: "Heilkosten Beitragssatz", Pos: 173, Len: 7, Kind: Numeric, Decimals: 5}, // 173-179 number, 5 decimals
				// Supplement S8 at position 180 (release 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Feste Rente", Pos: 180, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 180-188 number, decimal places not stated
				{Name: "Feste Rente Beitragssatz", Pos: 189, Len: 7, Kind: Numeric, Decimals: 5}, // 189-195 number, 5 decimals
				// Supplement S8 at position 196 (release 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Kosmetische Operationen", Pos: 196, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 196-204 number, decimal places not stated
				{Name: "Kosmetische Operationen Beitragssatz", Pos: 205, Len: 7, Kind: Numeric, Decimals: 5}, // 205-211 number, 5 decimals
				// Supplement S8 at position 212 (release 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Kurkosten", Pos: 212, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 212-220 number, decimal places not stated
				{Name: "Kurkosten Beitragssatz", Pos: 221, Len: 7, Kind: Numeric, Decimals: 5}, // 221-227 number, 5 decimals
				// Supplement S8 at position 228 (release 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Bergungskosten", Pos: 228, Len: 9, Kind: Numeric, DecimalsUnstated: true},           // 228-236 number, decimal places not stated
				{Name: "Bergungskosten Beitragssatz", Pos: 237, Len: 7, Kind: Numeric, Decimals: 5},         // 237-243 number, 5 decimals
				{Name: "Überführungskosten", Pos: 244, Len: 1, Table: "0052/1/18"},                          // 244 text, values in table 0052/1/18
				{Name: "Rückführungskosten", Pos: 245, Len: 1, Table: "0052/1/18"},                          // 245 text, values in table 0052/1/18
				{Name: "Prozentsatz progressive Invalidität", Pos: 246, Len: 6, Kind: Numeric, Decimals: 2}, // 246-251 number, 2 decimals
				{Name: "Mehrleistungsklausel", Pos: 252, Len: 1, Table: "0052/1/18"},                        // 252 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 253, Len: 3, Filler: true},                                       // 253-255 filler, blank
				// Supplement S4 at position 256 (release 2009): the page describes it as a repetition or constant ("X"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Zusätzliche Satzkennung", Pos: 256, Len: 1}, // 256 text
			},
		},
		// Record type 0220, part 3, line of business 030, version 2.2. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "3", PartPos: 43, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"3"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1},                               // 43 text
				{Name: "VP-Personennummer des Versicherers", Pos: 44, Len: 17},      // 44-60 text
				{Name: "VP-Personennummer des Vermittlers", Pos: 61, Len: 17},       // 61-77 text
				// Supplement S8 at position 78 (release 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Serviceleistungen", Pos: 78, Len: 9, Kind: Numeric, DecimalsUnstated: true},                          // 78-86 number, decimal places not stated
				{Name: "Serviceleistungen Beitragssatz", Pos: 87, Len: 7, Kind: Numeric, Decimals: 5},                        // 87-93 number, 5 decimals
				{Name: "Beitrag Serviceleistungen in Währungseinheiten", Pos: 94, Len: 12, Kind: Numeric, Decimals: 2},       // 94-105 number, 2 decimals
				{Name: "Beitrag Tod in Währungseinheiten", Pos: 106, Len: 12, Kind: Numeric, Decimals: 2},                    // 106-117 number, 2 decimals
				{Name: "Beitrag Invalidität in Währungseinheiten", Pos: 118, Len: 12, Kind: Numeric, Decimals: 2},            // 118-129 number, 2 decimals
				{Name: "Beitrag Tagegeld 1 in Währungseinheiten", Pos: 130, Len: 12, Kind: Numeric, Decimals: 2},             // 130-141 number, 2 decimals
				{Name: "Beitrag Tagegeld 2 in Währungseinheiten", Pos: 142, Len: 12, Kind: Numeric, Decimals: 2},             // 142-153 number, 2 decimals
				{Name: "Beitrag Krankenhaustagegeld in Währungseinheiten", Pos: 154, Len: 12, Kind: Numeric, Decimals: 2},    // 154-165 number, 2 decimals
				{Name: "Beitrag Genesungsgeld in Währungseinheiten", Pos: 166, Len: 12, Kind: Numeric, Decimals: 2},          // 166-177 number, 2 decimals
				{Name: "Beitrag Übergangsentschädigung in Währungseinheiten", Pos: 178, Len: 12, Kind: Numeric, Decimals: 2}, // 178-189 number, 2 decimals
				{Name: "Beitrag Heilkosten in Währungseinheiten", Pos: 190, Len: 12, Kind: Numeric, Decimals: 2},             // 190-201 number, 2 decimals
				{Name: "Beitrag Feste Rente in Währungseinheiten", Pos: 202, Len: 12, Kind: Numeric, Decimals: 2},            // 202-213 number, 2 decimals
				{Name: "Beitrag Kosmetische Operation in Währungseinheiten", Pos: 214, Len: 12, Kind: Numeric, Decimals: 2},  // 214-225 number, 2 decimals
				{Name: "Beitrag Kurkosten in Währungseinheiten", Pos: 226, Len: 12, Kind: Numeric, Decimals: 2},              // 226-237 number, 2 decimals
				{Name: "Beitrag Bergungskosten in Währungseinheiten", Pos: 238, Len: 12, Kind: Numeric, Decimals: 2},         // 238-249 number, 2 decimals
				// Supplement S2 at position 250 (release 2009): the page describes it as a repetition or constant ("3"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},                                                  // 250 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 251, Len: 6, Kind: Numeric}, // 251-256 number, no decimals
			},
		},
		// Record type 0220, part 4, line of business 030, version 2.2. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "4", PartPos: 49, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"4"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                        // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                     // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                        // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                     // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                  // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                   // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                                // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric},                     // 43-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1},                                                                                   // 49 text
				{Name: "Beitragszahlung bis", Pos: 50, Len: 8, Kind: Date},                                                              // 50-57 date DDMMYYYY, unknown parts as 00
				{Name: "Rückgewährdatum", Pos: 58, Len: 8, Kind: Date},                                                                  // 58-65 date DDMMYYYY, unknown parts as 00
				{Name: "Rückgewährsumme zum Ablauf in Währungseinheiten", Pos: 66, Len: 14, Kind: Numeric, Decimals: 2},                 // 66-79 number, 2 decimals
				{Name: "Ablaufleistung incl. Überschussanteile in Währungseinheiten", Pos: 80, Len: 14, Kind: Numeric, Decimals: 2},     // 80-93 number, 2 decimals
				{Name: "Kapitalertragssteuer bei Ablauf", Pos: 94, Len: 14, Kind: Numeric, Decimals: 2},                                 // 94-107 number, 2 decimals
				{Name: "Solidaritätszuschlag bei Ablauf", Pos: 108, Len: 14, Kind: Numeric, Decimals: 2},                                // 108-121 number, 2 decimals
				{Name: "Rückkaufswert zum Berechnugsstichtag in Währungseinheiten", Pos: 122, Len: 14, Kind: Numeric, Decimals: 2},      // 122-135 number, 2 decimals
				{Name: "Berechnungsstichtag zum Rückkaufswert", Pos: 136, Len: 8, Kind: Date},                                           // 136-143 date DDMMYYYY, unknown parts as 00
				{Name: "Kapitalertragssteuer bei Rückkauf zum Berechnungsstichtag", Pos: 144, Len: 14, Kind: Numeric, Decimals: 2},      // 144-157 number, 2 decimals
				{Name: "Solidaritätszuschlag bei Rückkauf zum Berechnungsstichtag", Pos: 158, Len: 14, Kind: Numeric, Decimals: 2},      // 158-171 number, 2 decimals
				{Name: "Überschussanteile zum Berechnungsstichtag in Währungseinheiten", Pos: 172, Len: 14, Kind: Numeric, Decimals: 2}, // 172-185 number, 2 decimals
				{Name: "Leerstellen", Pos: 186, Len: 64},                                                                                // 186-249 text
				// Supplement S2 at position 250 (release 2009): the page describes it as a repetition or constant ("4"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},   // 250 text
				{Name: "Leerstellen", Pos: 251, Len: 6, Filler: true}, // 251-256 filler, blank
			},
		},
		// Record type 0220, part 9, line of business 030, version 2.2. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "9", PartPos: 60, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"9"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                             // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                          // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                             // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                          // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                       // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                        // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                     // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 17},        // 43-59 text
				{Name: "Satznummer", Pos: 60, Len: 1},                                                        // 60 text
				{Name: "Lfd. Nummer der Satzart", Pos: 61, Len: 2},                                           // 61-62 text
				{Name: "Bezugsberechtigt im Leistungsfall", Pos: 63, Len: 1, Table: "0220.010.13/6/12"},      // 63 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Leistungsfall", Pos: 64, Len: 30},                    // 64-93 text
				{Name: "Bezugsrechtanteil im Leistungsfall", Pos: 94, Len: 5, Kind: Numeric, Decimals: 2},    // 94-98 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Leistungsfall", Pos: 99, Len: 1, Table: "0052/1/18"}, // 99 text, values in table 0052/1/18
				{Name: "Referenznummer", Pos: 100, Len: 7},                                                   // 100-106 text
				{Name: "Geburtsdatum der bezugsberechtigten Person", Pos: 107, Len: 8, Kind: Date},           // 107-114 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 115, Len: 135, Filler: true},                                      // 115-249 filler, blank
				// Supplement S2 at position 250 (release 2009): the page describes it as a repetition or constant ("9"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},                                                  // 250 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 251, Len: 6, Kind: Numeric}, // 251-256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 030, version 2.1. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "1", PartPos: 49, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"1"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                             // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 43, Len: 6, Kind: Numeric},                  // 43-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1},                                                                                // 49 text
				{Name: "Bezeichnung Personengruppe", Pos: 50, Len: 30},                                                               // 50-79 text
				{Name: "Anzahl der VP pro Personengruppe", Pos: 80, Len: 6, Kind: Numeric},                                           // 80-85 number, no decimals
				{Name: "Name der VP", Pos: 86, Len: 30},                                                                              // 86-115 text
				{Name: "Vorname der VP", Pos: 116, Len: 30},                                                                          // 116-145 text
				{Name: "Geburtsdatum der VP", Pos: 146, Len: 8, Kind: Date},                                                          // 146-153 date DDMMYYYY, unknown parts as 00
				{Name: "Geschlecht der VP", Pos: 154, Len: 1, Table: "0100/1/25"},                                                    // 154 text, values in table 0100/1/25
				{Name: "Berufsschlüssel", Pos: 155, Len: 3, Kind: Numeric},                                                           // 155-157 number, no decimals
				{Name: "Beruf - Text", Pos: 158, Len: 30},                                                                            // 158-187 text
				{Name: "Gefahrengruppe", Pos: 188, Len: 1, Table: "0102/1/11"},                                                       // 188 text, values in table 0102/1/11
				{Name: "Tarif", Pos: 189, Len: 1, Table: "0220.030/1/19"},                                                            // 189 text, values in table 0220.030/1/19
				{Name: "Deckungsumfang", Pos: 190, Len: 1, Table: "0220.030/1/20"},                                                   // 190 text, values in table 0220.030/1/20
				{Name: "Währungsschlüssel", Pos: 191, Len: 3, Table: "anlage-3"},                                                     // 191-193 text, values in table anlage-3
				{Name: "Zuschlag in %", Pos: 194, Len: 5, Kind: Numeric, Decimals: 2},                                                // 194-198 number, 2 decimals
				{Name: "Abschlag in %", Pos: 199, Len: 5, Kind: Numeric, Decimals: 2},                                                // 199-203 number, 2 decimals
				{Name: "Beitrag pro VP oder pro Personengruppe in Währungseinheiten", Pos: 204, Len: 12, Kind: Numeric, Decimals: 2}, // 204-215 number, 2 decimals
				{Name: "Einschlussdatum VP / Personengruppe", Pos: 216, Len: 8, Kind: Date},                                          // 216-223 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschlussdatum VP / Personengruppe", Pos: 224, Len: 8, Kind: Date},                                          // 224-231 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 232, Len: 8, Kind: Date},                                                               // 232-239 date DDMMYYYY, unknown parts as 00
				{Name: "Besondere Vereinbarungen zum Fluggastrisiko", Pos: 240, Len: 1, Table: "0052/1/18"},                          // 240 text, values in table 0052/1/18
				{Name: "passives Kriegsrisiko", Pos: 241, Len: 1, Table: "0220.030/1/29"},                                            // 241 text, values in table 0220.030/1/29
				{Name: "Kündigungsklausel VP/ Personengruppe gestrichen", Pos: 242, Len: 1, Table: "0052/1/18"},                      // 242 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 243, Len: 7},                                                                              // 243-249 text
				// Supplement S2 at position 250 (release 2005, 2007): the page describes it as a repetition or constant ("1"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},   // 250 text
				{Name: "Leerstellen", Pos: 251, Len: 6, Filler: true}, // 251-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 030, version 2.1. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "2", PartPos: 49, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 256, Values: []string{"X"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                              // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                           // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                              // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},           // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                        // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                         // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                      // 33-42 text
				{Name: "Lfd. Nummer der VP / Personengruppe", Pos: 43, Len: 6, Kind: Numeric}, // 43-48 number, no decimals
				{Name: "Satznummer", Pos: 49, Len: 1},                                         // 49 text
				// Supplement S8 at position 50 (release 2005, 2007): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Tod", Pos: 50, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 50-58 number, decimal places not stated
				{Name: "Tod-Beitragssatz", Pos: 59, Len: 7, Kind: Numeric, Decimals: 5}, // 59-65 number, 5 decimals
				// Supplement S8 at position 66 (release 2005, 2007): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Invalidität", Pos: 66, Len: 9, Kind: Numeric, DecimalsUnstated: true},            // 66-74 number, decimal places not stated
				{Name: "Kennung Gliedertaxe", Pos: 75, Len: 1, Table: "0220.030/2/13"},                   // 75 text, values in table 0220.030/2/13
				{Name: "Kennung progressive Invalidität", Pos: 76, Len: 1, Table: "0052/1/18"},           // 76 text, values in table 0052/1/18
				{Name: "Invalidität-Beitragssatz", Pos: 77, Len: 7, Kind: Numeric, Decimals: 5},          // 77-83 number, 5 decimals
				{Name: "Tagegeld 1", Pos: 84, Len: 7, Kind: Numeric, Decimals: 1},                        // 84-90 number, 1 decimals
				{Name: "Beginn Tagegeld 1 ab Tag", Pos: 91, Len: 3, Kind: Numeric},                       // 91-93 number, no decimals
				{Name: "Tagegeld 1 Beitragssatz", Pos: 94, Len: 7, Kind: Numeric, Decimals: 5},           // 94-100 number, 5 decimals
				{Name: "Tagegeld 2", Pos: 101, Len: 7, Kind: Numeric, Decimals: 1},                       // 101-107 number, 1 decimals
				{Name: "Beginn Tagegeld 2 ab Tag", Pos: 108, Len: 3, Kind: Numeric},                      // 108-110 number, no decimals
				{Name: "Tagegeld 2 Beitragssatz", Pos: 111, Len: 7, Kind: Numeric, Decimals: 5},          // 111-117 number, 5 decimals
				{Name: "Krankenhaustagegeld", Pos: 118, Len: 7, Kind: Numeric, Decimals: 1},              // 118-124 number, 1 decimals
				{Name: "Krankenhaustagegeld Beitragssatz", Pos: 125, Len: 7, Kind: Numeric, Decimals: 5}, // 125-131 number, 5 decimals
				{Name: "Genesungsgeld", Pos: 132, Len: 7, Kind: Numeric, Decimals: 1},                    // 132-138 number, 1 decimals
				{Name: "Genesungsgeld Beitragssatz", Pos: 139, Len: 7, Kind: Numeric, Decimals: 5},       // 139-145 number, 5 decimals
				// Supplement S8 at position 146 (release 2005, 2007): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Übergangsentschädigung", Pos: 146, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 146-154 number, decimal places not stated
				{Name: "Kennung Übergangsentschädigung", Pos: 155, Len: 1},                                  // 155 text
				{Name: "Übergangsentschädigung Beitragssatz", Pos: 156, Len: 7, Kind: Numeric, Decimals: 5}, // 156-162 number, 5 decimals
				// Supplement S8 at position 163 (release 2005, 2007): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Heilkosten", Pos: 163, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 163-171 number, decimal places not stated
				{Name: "Art der Heilkosten", Pos: 172, Len: 1},                                  // 172 text
				{Name: "Heilkosten Beitragssatz", Pos: 173, Len: 7, Kind: Numeric, Decimals: 5}, // 173-179 number, 5 decimals
				// Supplement S8 at position 180 (release 2005, 2007): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Feste Rente", Pos: 180, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 180-188 number, decimal places not stated
				{Name: "Feste Rente Beitragssatz", Pos: 189, Len: 7, Kind: Numeric, Decimals: 5}, // 189-195 number, 5 decimals
				// Supplement S8 at position 196 (release 2005, 2007): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Kosmetische Operationen", Pos: 196, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 196-204 number, decimal places not stated
				{Name: "Kosmetische Operationen Beitragssatz", Pos: 205, Len: 7, Kind: Numeric, Decimals: 5}, // 205-211 number, 5 decimals
				// Supplement S8 at position 212 (release 2005, 2007): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Kurkosten", Pos: 212, Len: 9, Kind: Numeric, DecimalsUnstated: true},   // 212-220 number, decimal places not stated
				{Name: "Kurkosten Beitragssatz", Pos: 221, Len: 7, Kind: Numeric, Decimals: 5}, // 221-227 number, 5 decimals
				// Supplement S8 at position 228 (release 2005, 2007): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Bergungskosten", Pos: 228, Len: 9, Kind: Numeric, DecimalsUnstated: true},           // 228-236 number, decimal places not stated
				{Name: "Bergungskosten Beitragssatz", Pos: 237, Len: 7, Kind: Numeric, Decimals: 5},         // 237-243 number, 5 decimals
				{Name: "Überführungskosten", Pos: 244, Len: 1, Table: "0052/1/18"},                          // 244 text, values in table 0052/1/18
				{Name: "Rückführungskosten", Pos: 245, Len: 1, Table: "0052/1/18"},                          // 245 text, values in table 0052/1/18
				{Name: "Prozentsatz progressive Invalidität", Pos: 246, Len: 6, Kind: Numeric, Decimals: 2}, // 246-251 number, 2 decimals
				{Name: "Mehrleistungsklausel", Pos: 252, Len: 1, Table: "0052/1/18"},                        // 252 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 253, Len: 3, Filler: true},                                       // 253-255 filler, blank
				// Supplement S4 at position 256 (release 2005, 2007): the page describes it as a repetition or constant ("X"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Zusätzliche Satzkennung", Pos: 256, Len: 1}, // 256 text
			},
		},
		// Record type 0220, part 3, line of business 030, version 2.1. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "3", PartPos: 43, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"3"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1},                               // 43 text
				{Name: "VP-Personennummer des Versicherers", Pos: 44, Len: 17},      // 44-60 text
				{Name: "VP-Personennummer des Vermittlers", Pos: 61, Len: 17},       // 61-77 text
				// Supplement S8 at position 78 (release 2005, 2007): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Serviceleistungen", Pos: 78, Len: 9, Kind: Numeric, DecimalsUnstated: true},                          // 78-86 number, decimal places not stated
				{Name: "Serviceleistungen Beitragssatz", Pos: 87, Len: 7, Kind: Numeric, Decimals: 5},                        // 87-93 number, 5 decimals
				{Name: "Beitrag Serviceleistungen in Währungseinheiten", Pos: 94, Len: 12, Kind: Numeric, Decimals: 2},       // 94-105 number, 2 decimals
				{Name: "Beitrag Tod in Währungseinheiten", Pos: 106, Len: 12, Kind: Numeric, Decimals: 2},                    // 106-117 number, 2 decimals
				{Name: "Beitrag Invalidität in Währungseinheiten", Pos: 118, Len: 12, Kind: Numeric, Decimals: 2},            // 118-129 number, 2 decimals
				{Name: "Beitrag Tagegeld 1 in Währungseinheiten", Pos: 130, Len: 12, Kind: Numeric, Decimals: 2},             // 130-141 number, 2 decimals
				{Name: "Beitrag Tagegeld 2 in Währungseinheiten", Pos: 142, Len: 12, Kind: Numeric, Decimals: 2},             // 142-153 number, 2 decimals
				{Name: "Beitrag Krankenhaustagegeld in Währungseinheiten", Pos: 154, Len: 12, Kind: Numeric, Decimals: 2},    // 154-165 number, 2 decimals
				{Name: "Beitrag Genesungsgeld in Währungseinheiten", Pos: 166, Len: 12, Kind: Numeric, Decimals: 2},          // 166-177 number, 2 decimals
				{Name: "Beitrag Übergangsentschädigung in Währungseinheiten", Pos: 178, Len: 12, Kind: Numeric, Decimals: 2}, // 178-189 number, 2 decimals
				{Name: "Beitrag Heilkosten in Währungseinheiten", Pos: 190, Len: 12, Kind: Numeric, Decimals: 2},             // 190-201 number, 2 decimals
				{Name: "Beitrag Feste Rente in Währungseinheiten", Pos: 202, Len: 12, Kind: Numeric, Decimals: 2},            // 202-213 number, 2 decimals
				{Name: "Beitrag Kosmetische Operation in Währungseinheiten", Pos: 214, Len: 12, Kind: Numeric, Decimals: 2},  // 214-225 number, 2 decimals
				{Name: "Beitrag Kurkosten in Währungseinheiten", Pos: 226, Len: 12, Kind: Numeric, Decimals: 2},              // 226-237 number, 2 decimals
				{Name: "Beitrag Bergungskosten in Währungseinheiten", Pos: 238, Len: 12, Kind: Numeric, Decimals: 2},         // 238-249 number, 2 decimals
				// Supplement S2 at position 250 (release 2005, 2007): the page describes it as a repetition or constant ("3"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},                                                  // 250 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 251, Len: 6, Kind: Numeric}, // 251-256 number, no decimals
			},
		},
		// Record type 0220, part 9, line of business 030, version 2.1. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.030.htm
		{
			RecordType: "0220", LineOfBusiness: "030", Part: "9", PartPos: 60, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.030.htm",
			Discriminators: []Discriminator{
				{Pos: 250, Values: []string{"9"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                             // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                          // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                             // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                          // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                       // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                        // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                     // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17},                         // 43-59 text
				{Name: "Satznummer", Pos: 60, Len: 1},                                                        // 60 text
				{Name: "Lfd. Nummer der Satzart", Pos: 61, Len: 2},                                           // 61-62 text
				{Name: "Bezugsberechtigt im Leistungsfall", Pos: 63, Len: 1, Table: "0220.010.13/6/12"},      // 63 text, values in table 0220.010.13/6/12
				{Name: "Sonstiger Bezugsberechtigter im Leistungsfall", Pos: 64, Len: 30},                    // 64-93 text
				{Name: "Bezugsrechtanteil im Leistungsfall", Pos: 94, Len: 5, Kind: Numeric, Decimals: 2},    // 94-98 number, 2 decimals
				{Name: "Unwiderrufliches Bezugsrecht im Leistungsfall", Pos: 99, Len: 1, Table: "0052/1/18"}, // 99 text, values in table 0052/1/18
				{Name: "Referenznummer", Pos: 100, Len: 7},                                                   // 100-106 text
				{Name: "Leerstellen", Pos: 107, Len: 143, Filler: true},                                      // 107-249 filler, blank
				// Supplement S2 at position 250 (release 2005, 2007): the page describes it as a repetition or constant ("9"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummernwiederholung", Pos: 250, Len: 1},                                                  // 250 text
				{Name: "Lfd. Nummer der versicherten Person (VP) / Personengruppe", Pos: 251, Len: 6, Kind: Numeric}, // 251-256 number, no decimals
			},
		},
	}
}

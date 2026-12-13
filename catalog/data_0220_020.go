// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_020 returns the layouts of 0220_020 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_020() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 020, version 1.6. Described in the releases 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.020.1.htm
		{
			RecordType: "0220", LineOfBusiness: "020", Part: "1", PartPos: NoPartNumber, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.020.1.htm",
			Discriminators: []Discriminator{
				{Pos: 48, Values: []string{"1"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Lfd. Personen-Nr. / Unternummer", Pos: 43, Len: 2, Kind: Numeric}, // 43-44 number, no decimals
				{Name: "Lfd. Nummer Tarif", Pos: 45, Len: 3},                              // 45-47 text
				// Supplement S1 at position 48 (release 2015, 2018, 2023): values 1 of this field (subtype 1 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folge-Nr. zur laufenden Personen-Nummer/Unternummer/laufende Nummer Tarif", Pos: 48, Len: 1},           // 48 text
				{Name: "Vertragsform", Pos: 49, Len: 1, Table: "0210.020/1/8"},                                                 // 49 text, values in table 0210.020/1/8
				{Name: "Personenstatus", Pos: 50, Len: 1, Table: "anlage-24"},                                                  // 50 text, values in table anlage-24
				{Name: "Name der versicherten Person (VP)", Pos: 51, Len: 30},                                                  // 51-80 text
				{Name: "Vorname der versicherten Person (VP)", Pos: 81, Len: 30},                                               // 81-110 text
				{Name: "Titel der VP", Pos: 111, Len: 20},                                                                      // 111-130 text
				{Name: "Geburtsdatum der VP", Pos: 131, Len: 8, Kind: Date},                                                    // 131-138 date DDMMYYYY, unknown parts as 00
				{Name: "Staatsangehörigkeit", Pos: 139, Len: 3, Table: "anlage-63"},                                            // 139-141 text, values in table anlage-63
				{Name: "Geschlechtskennzeichen", Pos: 142, Len: 1, Table: "0100/1/25"},                                         // 142 text, values in table 0100/1/25
				{Name: "Berufsschlüssel der VP", Pos: 143, Len: 3, Kind: Numeric},                                              // 143-145 number, no decimals
				{Name: "Beruf - Text", Pos: 146, Len: 30},                                                                      // 146-175 text
				{Name: "Kennzeichen Klinik Card", Pos: 176, Len: 1, Table: "0220.020.1/1/21"},                                  // 176 text, values in table 0220.020.1/1/21
				{Name: "Beihilfeträger", Pos: 177, Len: 3, Table: "anlage-17"},                                                 // 177-179 text, values in table anlage-17
				{Name: "Beihilfestatus", Pos: 180, Len: 1, Kind: Numeric},                                                      // 180 number, no decimals
				{Name: "Versicherungsbeginn der VP / Ursprungsbeginn", Pos: 181, Len: 8, Kind: Date},                           // 181-188 date DDMMYYYY, unknown parts as 00
				{Name: "Referenz-Versicherungsschein-Nummer bei Vertragstrennung/-zusammenlegung", Pos: 189, Len: 17},          // 189-205 text
				{Name: "Währungsschlüssel", Pos: 206, Len: 3, Table: "anlage-3"},                                               // 206-208 text, values in table anlage-3
				{Name: "Gesamtbeitrag VP in Währungseinheiten", Pos: 209, Len: 12, Kind: Numeric, Decimals: 2},                 // 209-220 number, 2 decimals
				{Name: "Versicherungsschutz", Pos: 221, Len: 1, Table: "0220.020.1/1/28"},                                      // 221 text, values in table 0220.020.1/1/28
				{Name: "Summe Vorsorgezuschlag", Pos: 222, Len: 12, Kind: Numeric, Decimals: 2},                                // 222-233 number, 2 decimals
				{Name: "Widerspruch Vorsorgezuschlag", Pos: 234, Len: 1, Table: "0210.020/1/16"},                               // 234 text, values in table 0210.020/1/16
				{Name: "Art des Berufsschlüsselverzeichnisses", Pos: 235, Len: 1, Table: "0210.020/1/30"},                      // 235 text, values in table 0210.020/1/30
				{Name: "Gesamtbeitrag VP in Währungseinheiten gemäß Zahlweise", Pos: 236, Len: 12, Kind: Numeric, Decimals: 2}, // 236-247 number, 2 decimals
				{Name: "Leerstellen", Pos: 248, Len: 9, Filler: true},                                                          // 248-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 020, version 1.6. Described in the releases 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.020.2.htm
		{
			RecordType: "0220", LineOfBusiness: "020", Part: "1", PartPos: NoPartNumber, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.020.2.htm",
			Discriminators: []Discriminator{
				{Pos: 48, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Lfd. Personen-Nr. / Unternummer", Pos: 43, Len: 2, Kind: Numeric}, // 43-44 number, no decimals
				{Name: "Laufende Nummer Tarif", Pos: 45, Len: 3},                          // 45-47 text
				// Supplement S1 at position 48 (release 2015, 2018, 2023): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgenummer zur laufenden Personen-Nr. / Unternummer bzw. laufenden Nummer Tarif", Pos: 48, Len: 1},         // 48 text
				{Name: "Vertragsform", Pos: 49, Len: 1, Table: "0210.020/1/8"},                                                      // 49 text, values in table 0210.020/1/8
				{Name: "Status Tarif", Pos: 50, Len: 1, Table: "anlage-24"},                                                         // 50 text, values in table anlage-24
				{Name: "Tarif", Pos: 51, Len: 20},                                                                                   // 51-70 text
				{Name: "Tarifleistung", Pos: 71, Len: 20},                                                                           // 71-90 text
				{Name: "Leistungsbeginn ab", Pos: 91, Len: 4},                                                                       // 91-94 text
				{Name: "Leistungsdauer bis", Pos: 95, Len: 4},                                                                       // 95-98 text
				{Name: "Kennzeichen Anpassungsverzicht", Pos: 99, Len: 1, Table: "0220.020.2/1/17"},                                 // 99 text, values in table 0220.020.2/1/17
				{Name: "Sondervereinbarung 1", Pos: 100, Len: 3},                                                                    // 100-102 text
				{Name: "Sondervereinbarung 2", Pos: 103, Len: 3},                                                                    // 103-105 text
				{Name: "Sondervereinbarung 3", Pos: 106, Len: 3},                                                                    // 106-108 text
				{Name: "Erweiterung des Geltungsbereiches", Pos: 109, Len: 1, Table: "0052/1/18"},                                   // 109 text, values in table 0052/1/18
				{Name: "Versicherungsbeginn / Ursprungsbeginn der Tarifart", Pos: 110, Len: 8, Kind: Date},                          // 110-117 date DDMMYYYY, unknown parts as 00
				{Name: "Versicherungsbeginn des Tarifes", Pos: 118, Len: 8, Kind: Date},                                             // 118-125 date DDMMYYYY, unknown parts as 00
				{Name: "Technischer Vers.-Beginn des Tarifes", Pos: 126, Len: 8, Kind: Date},                                        // 126-133 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsgrund", Pos: 134, Len: 2, Table: "anlage-6"},                                                       // 134-135 text, values in table anlage-6
				{Name: "Änderungsdatum", Pos: 136, Len: 8, Kind: Date},                                                              // 136-143 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauftermin", Pos: 144, Len: 8, Kind: Date},                                                                // 144-151 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 152, Len: 3, Table: "anlage-3"},                                                    // 152-154 text, values in table anlage-3
				{Name: "Gesamtbeitrag Tarif in Währungseinheiten", Pos: 155, Len: 12, Kind: Numeric, Decimals: 2},                   // 155-166 number, 2 decimals
				{Name: "Risikozuschlagsbetrag in Währungseinheiten", Pos: 167, Len: 12, Kind: Numeric, Decimals: 2},                 // 167-178 number, 2 decimals
				{Name: "Sonstige Zuschlagsbeträge in Währungseinheiten", Pos: 179, Len: 12, Kind: Numeric, Decimals: 2},             // 179-190 number, 2 decimals
				{Name: "Sonstige Abschlagsbeträge in Währungseinheiten", Pos: 191, Len: 12, Kind: Numeric, Decimals: 2},             // 191-202 number, 2 decimals
				{Name: "Anrechnungsbetrag / Umstellungsbetrag in Währungseinheiten", Pos: 203, Len: 12, Kind: Numeric, Decimals: 2}, // 203-214 number, 2 decimals
				{Name: "Abgangsgrund", Pos: 215, Len: 2, Table: "anlage-5"},                                                         // 215-216 text, values in table anlage-5
				{Name: "Abgangsdatum", Pos: 217, Len: 8, Kind: Date},                                                                // 217-224 date DDMMYYYY, unknown parts as 00
				{Name: "Abschlussprovision", Pos: 225, Len: 5, Kind: Numeric, Decimals: 2},                                          // 225-229 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 230, Len: 1, Table: "0052/1/18"},                      // 230 text, values in table 0052/1/18
				{Name: "Bestandspflegeprovision", Pos: 231, Len: 5, Kind: Numeric, Decimals: 2},                                     // 231-235 number, 2 decimals
				{Name: "Kennzeichen für abweichende Bestandspflegeprovision", Pos: 236, Len: 1, Table: "0052/1/18"},                 // 236 text, values in table 0052/1/18
				{Name: "Gesamtbeitrag Tarif in Währungseinheiten gemäß Zahlweise", Pos: 237, Len: 12, Kind: Numeric, Decimals: 2},   // 237-248 number, 2 decimals
				{Name: "Leerstellen", Pos: 249, Len: 8, Filler: true},                                                               // 249-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 020, version 1.6. Described in the releases 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.020.3.htm
		{
			RecordType: "0220", LineOfBusiness: "020", Part: "1", PartPos: NoPartNumber, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.020.3.htm",
			Discriminators: []Discriminator{
				{Pos: 48, Values: []string{"3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Lfd. Personen-Nr. / Unternummer", Pos: 43, Len: 2, Kind: Numeric}, // 43-44 number, no decimals
				{Name: "Laufende Nummer Tarif", Pos: 45, Len: 3},                          // 45-47 text
				// Supplement S1 at position 48 (release 2015, 2018, 2023): values 3 of this field (subtype 3 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgenummer zur laufenden Personen-Nr. / Unternummer bzw. laufenden Nummer Tarif", Pos: 48, Len: 1}, // 48 text
				{Name: "Vertragsform", Pos: 49, Len: 1, Table: "0210.020/1/8"},                                              // 49 text, values in table 0210.020/1/8
				// Supplement S8 at position 50 (release 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Risikozuschlag 1 in Prozent", Pos: 50, Len: 3, Kind: Numeric, DecimalsUnstated: true}, // 50-52 number, decimal places not stated
				{Name: "Risikozuschlag 1 ab", Pos: 53, Len: 8, Kind: Date},                                    // 53-60 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag 1 bis", Pos: 61, Len: 8, Kind: Date},                                   // 61-68 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 69 (release 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Risikozuschlag 2 in Prozent", Pos: 69, Len: 3, Kind: Numeric, DecimalsUnstated: true}, // 69-71 number, decimal places not stated
				{Name: "Risikozuschlag 2 ab", Pos: 72, Len: 8, Kind: Date},                                    // 72-79 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag 2 bis", Pos: 80, Len: 8, Kind: Date},                                   // 80-87 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 88 (release 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Risikozuschlag 3 in Prozent", Pos: 88, Len: 3, Kind: Numeric, DecimalsUnstated: true},               // 88-90 number, decimal places not stated
				{Name: "Risikozuschlag 3 ab", Pos: 91, Len: 8, Kind: Date},                                                  // 91-98 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag 3 bis", Pos: 99, Len: 8, Kind: Date},                                                 // 99-106 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 1 ab", Pos: 107, Len: 8, Kind: Date},                                            // 107-114 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 1 bis", Pos: 115, Len: 8, Kind: Date},                                           // 115-122 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 2 ab", Pos: 123, Len: 8, Kind: Date},                                            // 123-130 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 2 bis", Pos: 131, Len: 8, Kind: Date},                                           // 131-138 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 3 ab", Pos: 139, Len: 8, Kind: Date},                                            // 139-146 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 3 bis", Pos: 147, Len: 8, Kind: Date},                                           // 147-154 date DDMMYYYY, unknown parts as 00
				{Name: "Kennzeichen Berufsunfallrisiko eingeschlossen", Pos: 155, Len: 1, Table: "0052/1/18"},               // 155 text, values in table 0052/1/18
				{Name: "Kennzeichen Wartezeiterlass", Pos: 156, Len: 1, Table: "0220.020.3/1/28"},                           // 156 text, values in table 0220.020.3/1/28
				{Name: "Währungsschlüssel", Pos: 157, Len: 3, Table: "anlage-3"},                                            // 157-159 text, values in table anlage-3
				{Name: "Beitragsrückerstattungsbetrag in Währungseinheiten", Pos: 160, Len: 12, Kind: Numeric, Decimals: 2}, // 160-171 number, 2 decimals
				{Name: "BRE-Jahr", Pos: 172, Len: 4, Kind: Numeric},                                                         // 172-175 number, no decimals
				{Name: "BRE-Staffel", Pos: 176, Len: 4},                                                                     // 176-179 text
				{Name: "Anwartschaftsgrund", Pos: 180, Len: 2, Table: "anlage-75"},                                          // 180-181 text, values in table anlage-75
				{Name: "Beginn der Anwartschaft", Pos: 182, Len: 8, Kind: Date},                                             // 182-189 date DDMMYYYY, unknown parts as 00
				{Name: "Ende der Anwartschaft", Pos: 190, Len: 8, Kind: Date},                                               // 190-197 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 198 (release 2015, 2018, 2023): decimals set to 1: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Prozentsatz Vorsorgezuschlag", Pos: 198, Len: 3, Kind: Numeric, Decimals: 1}, // 198-200 number, 1 decimals
				{Name: "Betrag Vorsorgezuschlag", Pos: 201, Len: 12, Kind: Numeric, Decimals: 2},     // 201-212 number, 2 decimals
				{Name: "Selbstbeteiligung in Prozent", Pos: 213, Len: 5, Kind: Numeric, Decimals: 2}, // 213-217 number, 2 decimals
				{Name: "Selbstbeteiligung in WE", Pos: 218, Len: 12, Kind: Numeric, Decimals: 2},     // 218-229 number, 2 decimals
				{Name: "Leerstellen", Pos: 230, Len: 27, Filler: true},                               // 230-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 020, version 1.5. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.020.1.htm
		{
			RecordType: "0220", LineOfBusiness: "020", Part: "1", PartPos: NoPartNumber, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.020.1.htm",
			Discriminators: []Discriminator{
				{Pos: 48, Values: []string{"1"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Lfd. Personen-Nr. / Unternummer", Pos: 43, Len: 2, Kind: Numeric}, // 43-44 number, no decimals
				{Name: "Lfd. Nummer Tarif", Pos: 45, Len: 3},                              // 45-47 text
				// Supplement S1 at position 48 (release 2013): values 1 of this field (subtype 1 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folge-Nr. zur laufenden Personen-Nummer/Unternummer/laufende Nummer Tarif", Pos: 48, Len: 1},  // 48 text
				{Name: "Vertragsform", Pos: 49, Len: 1, Table: "0210.020/1/8"},                                        // 49 text, values in table 0210.020/1/8
				{Name: "Personenstatus", Pos: 50, Len: 1, Table: "anlage-24"},                                         // 50 text, values in table anlage-24
				{Name: "Name der versicherten Person (VP)", Pos: 51, Len: 30},                                         // 51-80 text
				{Name: "Vorname der versicherten Person (VP)", Pos: 81, Len: 30},                                      // 81-110 text
				{Name: "Titel der VP", Pos: 111, Len: 20},                                                             // 111-130 text
				{Name: "Geburtsdatum der VP", Pos: 131, Len: 8, Kind: Date},                                           // 131-138 date DDMMYYYY, unknown parts as 00
				{Name: "Staatsangehörigkeit", Pos: 139, Len: 3, Table: "anlage-63"},                                   // 139-141 text, values in table anlage-63
				{Name: "Geschlechtskennzeichen", Pos: 142, Len: 1, Table: "0100/1/25"},                                // 142 text, values in table 0100/1/25
				{Name: "Berufsschlüssel der VP", Pos: 143, Len: 3, Kind: Numeric},                                     // 143-145 number, no decimals
				{Name: "Beruf - Text", Pos: 146, Len: 30},                                                             // 146-175 text
				{Name: "Kennzeichen Klinik Card", Pos: 176, Len: 1, Table: "0220.020.1/1/21"},                         // 176 text, values in table 0220.020.1/1/21
				{Name: "Beihilfeträger", Pos: 177, Len: 3, Table: "anlage-17"},                                        // 177-179 text, values in table anlage-17
				{Name: "Beihilfestatus", Pos: 180, Len: 1, Kind: Numeric},                                             // 180 number, no decimals
				{Name: "Versicherungsbeginn der VP / Ursprungsbeginn", Pos: 181, Len: 8, Kind: Date},                  // 181-188 date DDMMYYYY, unknown parts as 00
				{Name: "Referenz-Versicherungsschein-Nummer bei Vertragstrennung/-zusammenlegung", Pos: 189, Len: 17}, // 189-205 text
				{Name: "Währungsschlüssel", Pos: 206, Len: 3, Table: "anlage-3"},                                      // 206-208 text, values in table anlage-3
				{Name: "Gesamtbeitrag VP in Währungseinheiten", Pos: 209, Len: 12, Kind: Numeric, Decimals: 2},        // 209-220 number, 2 decimals
				{Name: "Versicherungsschutz", Pos: 221, Len: 1, Table: "0220.020.1/1/28"},                             // 221 text, values in table 0220.020.1/1/28
				{Name: "Summe Vorsorgezuschlag", Pos: 222, Len: 12, Kind: Numeric, Decimals: 2},                       // 222-233 number, 2 decimals
				{Name: "Widerspruch Vorsorgezuschlag", Pos: 234, Len: 1, Table: "0210.020/1/16"},                      // 234 text, values in table 0210.020/1/16
				{Name: "Art des Berufsschlüsselverzeichnisses", Pos: 235, Len: 1, Table: "0210.020/1/30"},             // 235 text, values in table 0210.020/1/30
				{Name: "Leerstellen", Pos: 236, Len: 21, Filler: true},                                                // 236-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 020, version 1.5. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.020.2.htm
		{
			RecordType: "0220", LineOfBusiness: "020", Part: "1", PartPos: NoPartNumber, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.020.2.htm",
			Discriminators: []Discriminator{
				{Pos: 48, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Lfd. Personen-Nr. / Unternummer", Pos: 43, Len: 2, Kind: Numeric}, // 43-44 number, no decimals
				{Name: "Laufende Nummer Tarif", Pos: 45, Len: 3},                          // 45-47 text
				// Supplement S1 at position 48 (release 2013): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgenummer zur laufenden Personen-Nr. / Unternummer bzw. laufenden Nummer Tarif", Pos: 48, Len: 1},         // 48 text
				{Name: "Vertragsform", Pos: 49, Len: 1, Table: "0210.020/1/8"},                                                      // 49 text, values in table 0210.020/1/8
				{Name: "Status Tarif", Pos: 50, Len: 1, Table: "anlage-24"},                                                         // 50 text, values in table anlage-24
				{Name: "Tarif", Pos: 51, Len: 20},                                                                                   // 51-70 text
				{Name: "Tarifleistung", Pos: 71, Len: 20},                                                                           // 71-90 text
				{Name: "Leistungsbeginn ab", Pos: 91, Len: 4},                                                                       // 91-94 text
				{Name: "Leistungsdauer bis", Pos: 95, Len: 4},                                                                       // 95-98 text
				{Name: "Kennzeichen Anpassungsverzicht", Pos: 99, Len: 1, Table: "0220.020.2/1/17"},                                 // 99 text, values in table 0220.020.2/1/17
				{Name: "Sondervereinbarung 1", Pos: 100, Len: 3},                                                                    // 100-102 text
				{Name: "Sondervereinbarung 2", Pos: 103, Len: 3},                                                                    // 103-105 text
				{Name: "Sondervereinbarung 3", Pos: 106, Len: 3},                                                                    // 106-108 text
				{Name: "Erweiterung des Geltungsbereiches", Pos: 109, Len: 1, Table: "0052/1/18"},                                   // 109 text, values in table 0052/1/18
				{Name: "Versicherungsbeginn / Ursprungsbeginn der Tarifart", Pos: 110, Len: 8, Kind: Date},                          // 110-117 date DDMMYYYY, unknown parts as 00
				{Name: "Versicherungsbeginn des Tarifes", Pos: 118, Len: 8, Kind: Date},                                             // 118-125 date DDMMYYYY, unknown parts as 00
				{Name: "Technischer Vers.-Beginn des Tarifes", Pos: 126, Len: 8, Kind: Date},                                        // 126-133 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsgrund", Pos: 134, Len: 2, Table: "anlage-6"},                                                       // 134-135 text, values in table anlage-6
				{Name: "Änderungsdatum", Pos: 136, Len: 8, Kind: Date},                                                              // 136-143 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauftermin", Pos: 144, Len: 8, Kind: Date},                                                                // 144-151 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 152, Len: 3, Table: "anlage-3"},                                                    // 152-154 text, values in table anlage-3
				{Name: "Gesamtbeitrag Tarif in Währungseinheiten", Pos: 155, Len: 12, Kind: Numeric, Decimals: 2},                   // 155-166 number, 2 decimals
				{Name: "Risikozuschlagsbetrag in Währungseinheiten", Pos: 167, Len: 12, Kind: Numeric, Decimals: 2},                 // 167-178 number, 2 decimals
				{Name: "Sonstige Zuschlagsbeträge in Währungseinheiten", Pos: 179, Len: 12, Kind: Numeric, Decimals: 2},             // 179-190 number, 2 decimals
				{Name: "Sonstige Abschlagsbeträge in Währungseinheiten", Pos: 191, Len: 12, Kind: Numeric, Decimals: 2},             // 191-202 number, 2 decimals
				{Name: "Anrechnungsbetrag / Umstellungsbetrag in Währungseinheiten", Pos: 203, Len: 12, Kind: Numeric, Decimals: 2}, // 203-214 number, 2 decimals
				{Name: "Abgangsgrund", Pos: 215, Len: 2, Table: "anlage-5"},                                                         // 215-216 text, values in table anlage-5
				{Name: "Abgangsdatum", Pos: 217, Len: 8, Kind: Date},                                                                // 217-224 date DDMMYYYY, unknown parts as 00
				{Name: "Abschlussprovision", Pos: 225, Len: 5, Kind: Numeric, Decimals: 2},                                          // 225-229 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 230, Len: 1, Table: "0052/1/18"},                      // 230 text, values in table 0052/1/18
				{Name: "Bestandspflegeprovision", Pos: 231, Len: 5, Kind: Numeric, Decimals: 2},                                     // 231-235 number, 2 decimals
				{Name: "Kennzeichen für abweichende Bestandspflegeprovision", Pos: 236, Len: 1, Table: "0052/1/18"},                 // 236 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 237, Len: 20, Filler: true},                                                              // 237-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 020, version 1.5. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.020.3.htm
		{
			RecordType: "0220", LineOfBusiness: "020", Part: "1", PartPos: NoPartNumber, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0220.020.3.htm",
			Discriminators: []Discriminator{
				{Pos: 48, Values: []string{"3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Lfd. Personen-Nr. / Unternummer", Pos: 43, Len: 2, Kind: Numeric}, // 43-44 number, no decimals
				{Name: "Laufende Nummer Tarif", Pos: 45, Len: 3},                          // 45-47 text
				// Supplement S1 at position 48 (release 2013): values 3 of this field (subtype 3 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgenummer zur laufenden Personen-Nr. / Unternummer bzw. laufenden Nummer Tarif", Pos: 48, Len: 1}, // 48 text
				{Name: "Vertragsform", Pos: 49, Len: 1, Table: "0210.020/1/8"},                                              // 49 text, values in table 0210.020/1/8
				// Supplement S8 at position 50 (release 2013): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Risikozuschlag 1 in Prozent", Pos: 50, Len: 3, Kind: Numeric, DecimalsUnstated: true}, // 50-52 number, decimal places not stated
				{Name: "Risikozuschlag 1 ab", Pos: 53, Len: 8, Kind: Date},                                    // 53-60 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag 1 bis", Pos: 61, Len: 8, Kind: Date},                                   // 61-68 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 69 (release 2013): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Risikozuschlag 2 in Prozent", Pos: 69, Len: 3, Kind: Numeric, DecimalsUnstated: true}, // 69-71 number, decimal places not stated
				{Name: "Risikozuschlag 2 ab", Pos: 72, Len: 8, Kind: Date},                                    // 72-79 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag 2 bis", Pos: 80, Len: 8, Kind: Date},                                   // 80-87 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 88 (release 2013): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Risikozuschlag 3 in Prozent", Pos: 88, Len: 3, Kind: Numeric, DecimalsUnstated: true},               // 88-90 number, decimal places not stated
				{Name: "Risikozuschlag 3 ab", Pos: 91, Len: 8, Kind: Date},                                                  // 91-98 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag 3 bis", Pos: 99, Len: 8, Kind: Date},                                                 // 99-106 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 1 ab", Pos: 107, Len: 8, Kind: Date},                                            // 107-114 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 1 bis", Pos: 115, Len: 8, Kind: Date},                                           // 115-122 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 2 ab", Pos: 123, Len: 8, Kind: Date},                                            // 123-130 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 2 bis", Pos: 131, Len: 8, Kind: Date},                                           // 131-138 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 3 ab", Pos: 139, Len: 8, Kind: Date},                                            // 139-146 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 3 bis", Pos: 147, Len: 8, Kind: Date},                                           // 147-154 date DDMMYYYY, unknown parts as 00
				{Name: "Kennzeichen Berufsunfallrisiko eingeschlossen", Pos: 155, Len: 1, Table: "0052/1/18"},               // 155 text, values in table 0052/1/18
				{Name: "Kennzeichen Wartezeiterlass", Pos: 156, Len: 1, Table: "0220.020.3/1/28"},                           // 156 text, values in table 0220.020.3/1/28
				{Name: "Währungsschlüssel", Pos: 157, Len: 3, Table: "anlage-3"},                                            // 157-159 text, values in table anlage-3
				{Name: "Beitragsrückerstattungsbetrag in Währungseinheiten", Pos: 160, Len: 12, Kind: Numeric, Decimals: 2}, // 160-171 number, 2 decimals
				{Name: "BRE-Jahr", Pos: 172, Len: 4, Kind: Numeric},                                                         // 172-175 number, no decimals
				{Name: "BRE-Staffel", Pos: 176, Len: 4},                                                                     // 176-179 text
				{Name: "Anwartschaftsgrund", Pos: 180, Len: 2, Table: "anlage-75"},                                          // 180-181 text, values in table anlage-75
				{Name: "Beginn der Anwartschaft", Pos: 182, Len: 8, Kind: Date},                                             // 182-189 date DDMMYYYY, unknown parts as 00
				{Name: "Ende der Anwartschaft", Pos: 190, Len: 8, Kind: Date},                                               // 190-197 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 198 (release 2013): decimals set to 1: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Prozentsatz Vorsorgezuschlag", Pos: 198, Len: 3, Kind: Numeric, Decimals: 1}, // 198-200 number, 1 decimals
				{Name: "Betrag Vorsorgezuschlag", Pos: 201, Len: 12, Kind: Numeric, Decimals: 2},     // 201-212 number, 2 decimals
				{Name: "Selbstbeteiligung in Prozent", Pos: 213, Len: 5, Kind: Numeric, Decimals: 2}, // 213-217 number, 2 decimals
				{Name: "Selbstbeteiligung in WE", Pos: 218, Len: 12, Kind: Numeric, Decimals: 2},     // 218-229 number, 2 decimals
				{Name: "Leerstellen", Pos: 230, Len: 27, Filler: true},                               // 230-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 020, version 1.4. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.020.1.htm
		{
			RecordType: "0220", LineOfBusiness: "020", Part: "1", PartPos: NoPartNumber, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.020.1.htm",
			Discriminators: []Discriminator{
				{Pos: 48, Values: []string{"1"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Lfd. Personen-Nr. / Unternummer", Pos: 43, Len: 2, Kind: Numeric}, // 43-44 number, no decimals
				{Name: "Lfd. Nummer Tarif", Pos: 45, Len: 3},                              // 45-47 text
				// Supplement S1 at position 48 (release 2009): values 1 of this field (subtype 1 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folge-Nr. zur laufenden Personen-Nummer/Unternummer/laufende Nummer Tarif", Pos: 48, Len: 1},  // 48 text
				{Name: "Vertragsform", Pos: 49, Len: 1, Table: "0210.020/1/8"},                                        // 49 text, values in table 0210.020/1/8
				{Name: "Personenstatus", Pos: 50, Len: 1, Table: "anlage-24"},                                         // 50 text, values in table anlage-24
				{Name: "Name der versicherten Person (VP)", Pos: 51, Len: 30},                                         // 51-80 text
				{Name: "Vorname der versicherten Person (VP)", Pos: 81, Len: 30},                                      // 81-110 text
				{Name: "Titel der VP", Pos: 111, Len: 20},                                                             // 111-130 text
				{Name: "Geburtsdatum der VP", Pos: 131, Len: 8, Kind: Date},                                           // 131-138 date DDMMYYYY, unknown parts as 00
				{Name: "Staatsangehörigkeit", Pos: 139, Len: 3, Table: "anlage-63"},                                   // 139-141 text, values in table anlage-63
				{Name: "Geschlechtskennzeichen", Pos: 142, Len: 1, Table: "0100/1/25"},                                // 142 text, values in table 0100/1/25
				{Name: "Berufsschlüssel der VP", Pos: 143, Len: 3, Kind: Numeric},                                     // 143-145 number, no decimals
				{Name: "Beruf - Text", Pos: 146, Len: 30},                                                             // 146-175 text
				{Name: "Kennzeichen Klinik Card", Pos: 176, Len: 1, Table: "0220.020.1/1/21"},                         // 176 text, values in table 0220.020.1/1/21
				{Name: "Beihilfeträger", Pos: 177, Len: 3, Table: "anlage-17"},                                        // 177-179 text, values in table anlage-17
				{Name: "Beihilfestatus", Pos: 180, Len: 1, Kind: Numeric},                                             // 180 number, no decimals
				{Name: "Versicherungsbeginn der VP / Ursprungsbeginn", Pos: 181, Len: 8, Kind: Date},                  // 181-188 date DDMMYYYY, unknown parts as 00
				{Name: "Referenz-Versicherungsschein-Nummer bei Vertragstrennung/-zusammenlegung", Pos: 189, Len: 17}, // 189-205 text
				{Name: "Währungsschlüssel", Pos: 206, Len: 3, Table: "anlage-3"},                                      // 206-208 text, values in table anlage-3
				{Name: "Gesamtbeitrag VP in Währungseinheiten", Pos: 209, Len: 12, Kind: Numeric, Decimals: 2},        // 209-220 number, 2 decimals
				{Name: "Versicherungsschutz", Pos: 221, Len: 1, Table: "0220.020.1/1/28"},                             // 221 text, values in table 0220.020.1/1/28
				{Name: "Leerstellen", Pos: 222, Len: 35, Filler: true},                                                // 222-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 020, version 1.4. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.020.2.htm
		{
			RecordType: "0220", LineOfBusiness: "020", Part: "1", PartPos: NoPartNumber, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.020.2.htm",
			Discriminators: []Discriminator{
				{Pos: 48, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Lfd. Personen-Nr. / Unternummer", Pos: 43, Len: 2, Kind: Numeric}, // 43-44 number, no decimals
				{Name: "Laufende Nummer Tarif", Pos: 45, Len: 3},                          // 45-47 text
				// Supplement S1 at position 48 (release 2009): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgenummer zur laufenden Personen-Nr. / Unternummer bzw. laufenden Nummer Tarif", Pos: 48, Len: 1},         // 48 text
				{Name: "Vertragsform", Pos: 49, Len: 1, Table: "0210.020/1/8"},                                                      // 49 text, values in table 0210.020/1/8
				{Name: "Status Tarif", Pos: 50, Len: 1, Table: "anlage-24"},                                                         // 50 text, values in table anlage-24
				{Name: "Tarif", Pos: 51, Len: 20},                                                                                   // 51-70 text
				{Name: "Tarifleistung", Pos: 71, Len: 20},                                                                           // 71-90 text
				{Name: "Leistungsbeginn ab", Pos: 91, Len: 4},                                                                       // 91-94 text
				{Name: "Leistungsdauer bis", Pos: 95, Len: 4},                                                                       // 95-98 text
				{Name: "Kennzeichen Anpassungsverzicht", Pos: 99, Len: 1, Table: "0220.020.2/1/17"},                                 // 99 text, values in table 0220.020.2/1/17
				{Name: "Sondervereinbarung 1", Pos: 100, Len: 3},                                                                    // 100-102 text
				{Name: "Sondervereinbarung 2", Pos: 103, Len: 3},                                                                    // 103-105 text
				{Name: "Sondervereinbarung 3", Pos: 106, Len: 3},                                                                    // 106-108 text
				{Name: "Erweiterung des Geltungsbereiches", Pos: 109, Len: 1, Table: "0052/1/18"},                                   // 109 text, values in table 0052/1/18
				{Name: "Versicherungsbeginn / Ursprungsbeginn der Tarifart", Pos: 110, Len: 8, Kind: Date},                          // 110-117 date DDMMYYYY, unknown parts as 00
				{Name: "Versicherungsbeginn des Tarifes", Pos: 118, Len: 8, Kind: Date},                                             // 118-125 date DDMMYYYY, unknown parts as 00
				{Name: "Technischer Vers.-Beginn des Tarifes", Pos: 126, Len: 8, Kind: Date},                                        // 126-133 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsgrund", Pos: 134, Len: 2, Table: "anlage-6"},                                                       // 134-135 text, values in table anlage-6
				{Name: "Änderungsdatum", Pos: 136, Len: 8, Kind: Date},                                                              // 136-143 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauftermin", Pos: 144, Len: 8, Kind: Date},                                                                // 144-151 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 152, Len: 3, Table: "anlage-3"},                                                    // 152-154 text, values in table anlage-3
				{Name: "Gesamtbeitrag Tarif in Währungseinheiten", Pos: 155, Len: 12, Kind: Numeric, Decimals: 2},                   // 155-166 number, 2 decimals
				{Name: "Risikozuschlagsbetrag in Währungseinheiten", Pos: 167, Len: 12, Kind: Numeric, Decimals: 2},                 // 167-178 number, 2 decimals
				{Name: "Sonstige Zuschlagsbeträge in Währungseinheiten", Pos: 179, Len: 12, Kind: Numeric, Decimals: 2},             // 179-190 number, 2 decimals
				{Name: "Sonstige Abschlagsbeträge in Währungseinheiten", Pos: 191, Len: 12, Kind: Numeric, Decimals: 2},             // 191-202 number, 2 decimals
				{Name: "Anrechnungsbetrag / Umstellungsbetrag in Währungseinheiten", Pos: 203, Len: 12, Kind: Numeric, Decimals: 2}, // 203-214 number, 2 decimals
				{Name: "Abgangsgrund", Pos: 215, Len: 2, Table: "anlage-5"},                                                         // 215-216 text, values in table anlage-5
				{Name: "Abgangsdatum", Pos: 217, Len: 8, Kind: Date},                                                                // 217-224 date DDMMYYYY, unknown parts as 00
				{Name: "Abschlussprovision", Pos: 225, Len: 5, Kind: Numeric, Decimals: 2},                                          // 225-229 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 230, Len: 1, Table: "0052/1/18"},                      // 230 text, values in table 0052/1/18
				{Name: "Bestandspflegeprovision", Pos: 231, Len: 5, Kind: Numeric, Decimals: 2},                                     // 231-235 number, 2 decimals
				{Name: "Kennzeichen für abweichende Bestandspflegeprovision", Pos: 236, Len: 1, Table: "0052/1/18"},                 // 236 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 237, Len: 20, Filler: true},                                                              // 237-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 020, version 1.4. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.020.3.htm
		{
			RecordType: "0220", LineOfBusiness: "020", Part: "1", PartPos: NoPartNumber, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.020.3.htm",
			Discriminators: []Discriminator{
				{Pos: 48, Values: []string{"3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Lfd. Personen-Nr. / Unternummer", Pos: 43, Len: 2, Kind: Numeric}, // 43-44 number, no decimals
				{Name: "Laufende Nummer Tarif", Pos: 45, Len: 3},                          // 45-47 text
				// Supplement S1 at position 48 (release 2009): values 3 of this field (subtype 3 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgenummer zur laufenden Personen-Nr. / Unternummer bzw. laufenden Nummer Tarif", Pos: 48, Len: 1}, // 48 text
				{Name: "Vertragsform", Pos: 49, Len: 1, Table: "0210.020/1/8"},                                              // 49 text, values in table 0210.020/1/8
				// Supplement S8 at position 50 (release 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Risikozuschlag 1 in Prozent", Pos: 50, Len: 3, Kind: Numeric, DecimalsUnstated: true}, // 50-52 number, decimal places not stated
				{Name: "Risikozuschlag 1 ab", Pos: 53, Len: 8, Kind: Date},                                    // 53-60 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag 1 bis", Pos: 61, Len: 8, Kind: Date},                                   // 61-68 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 69 (release 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Risikozuschlag 2 in Prozent", Pos: 69, Len: 3, Kind: Numeric, DecimalsUnstated: true}, // 69-71 number, decimal places not stated
				{Name: "Risikozuschlag 2 ab", Pos: 72, Len: 8, Kind: Date},                                    // 72-79 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag 2 bis", Pos: 80, Len: 8, Kind: Date},                                   // 80-87 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 88 (release 2009): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Risikozuschlag 3 in Prozent", Pos: 88, Len: 3, Kind: Numeric, DecimalsUnstated: true},               // 88-90 number, decimal places not stated
				{Name: "Risikozuschlag 3 ab", Pos: 91, Len: 8, Kind: Date},                                                  // 91-98 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag 3 bis", Pos: 99, Len: 8, Kind: Date},                                                 // 99-106 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 1 ab", Pos: 107, Len: 8, Kind: Date},                                            // 107-114 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 1 bis", Pos: 115, Len: 8, Kind: Date},                                           // 115-122 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 2 ab", Pos: 123, Len: 8, Kind: Date},                                            // 123-130 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 2 bis", Pos: 131, Len: 8, Kind: Date},                                           // 131-138 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 3 ab", Pos: 139, Len: 8, Kind: Date},                                            // 139-146 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 3 bis", Pos: 147, Len: 8, Kind: Date},                                           // 147-154 date DDMMYYYY, unknown parts as 00
				{Name: "Kennzeichen Berufsunfallrisiko eingeschlossen", Pos: 155, Len: 1, Table: "0052/1/18"},               // 155 text, values in table 0052/1/18
				{Name: "Kennzeichen Wartezeiterlass", Pos: 156, Len: 1, Table: "0220.020.3/1/28"},                           // 156 text, values in table 0220.020.3/1/28
				{Name: "Währungsschlüssel", Pos: 157, Len: 3, Table: "anlage-3"},                                            // 157-159 text, values in table anlage-3
				{Name: "Beitragsrückerstattungsbetrag in Währungseinheiten", Pos: 160, Len: 12, Kind: Numeric, Decimals: 2}, // 160-171 number, 2 decimals
				{Name: "BRE-Jahr", Pos: 172, Len: 4, Kind: Numeric},                                                         // 172-175 number, no decimals
				{Name: "BRE-Staffel", Pos: 176, Len: 4},                                                                     // 176-179 text
				{Name: "Anwartschaftsgrund", Pos: 180, Len: 2, Table: "anlage-75"},                                          // 180-181 text, values in table anlage-75
				{Name: "Beginn der Anwartschaft", Pos: 182, Len: 8, Kind: Date},                                             // 182-189 date DDMMYYYY, unknown parts as 00
				{Name: "Ende der Anwartschaft", Pos: 190, Len: 8, Kind: Date},                                               // 190-197 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 198, Len: 59, Filler: true},                                                      // 198-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 020, version 1.3. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.020.1.htm
		{
			RecordType: "0220", LineOfBusiness: "020", Part: "1", PartPos: NoPartNumber, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.020.1.htm",
			Discriminators: []Discriminator{
				{Pos: 48, Values: []string{"1"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Lfd. Personen-Nr. / Unternummer", Pos: 43, Len: 2, Kind: Numeric}, // 43-44 number, no decimals
				{Name: "Lfd. Nummer Tarif", Pos: 45, Len: 3},                              // 45-47 text
				// Supplement S1 at position 48 (release 2005, 2007): values 1 of this field (subtype 1 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folge-Nr. zur laufenden Personen-Nummer/Unternummer/laufende Nummer Tarif", Pos: 48, Len: 1},  // 48 text
				{Name: "Vertragsform", Pos: 49, Len: 1, Table: "0210.020/1/8"},                                        // 49 text, values in table 0210.020/1/8
				{Name: "Personenstatus", Pos: 50, Len: 1, Table: "anlage-24"},                                         // 50 text, values in table anlage-24
				{Name: "Name der versicherten Person (VP)", Pos: 51, Len: 30},                                         // 51-80 text
				{Name: "Vorname der versicherten Person (VP)", Pos: 81, Len: 30},                                      // 81-110 text
				{Name: "Titel der VP", Pos: 111, Len: 20},                                                             // 111-130 text
				{Name: "Geburtsdatum der VP", Pos: 131, Len: 8, Kind: Date},                                           // 131-138 date DDMMYYYY, unknown parts as 00
				{Name: "Staatsangehörigkeit", Pos: 139, Len: 3, Table: "anlage-63"},                                   // 139-141 text, values in table anlage-63
				{Name: "Geschlechtskennzeichen", Pos: 142, Len: 1, Table: "0100/1/25"},                                // 142 text, values in table 0100/1/25
				{Name: "Berufsschlüssel der VP", Pos: 143, Len: 3, Kind: Numeric},                                     // 143-145 number, no decimals
				{Name: "Beruf - Text", Pos: 146, Len: 30},                                                             // 146-175 text
				{Name: "Kennzeichen Klinik Card", Pos: 176, Len: 1, Table: "0220.020.1/1/21"},                         // 176 text, values in table 0220.020.1/1/21
				{Name: "Beihilfeträger", Pos: 177, Len: 3, Table: "anlage-17"},                                        // 177-179 text, values in table anlage-17
				{Name: "Beihilfestatus", Pos: 180, Len: 1, Kind: Numeric},                                             // 180 number, no decimals
				{Name: "Versicherungsbeginn der VP / Ursprungsbeginn", Pos: 181, Len: 8, Kind: Date},                  // 181-188 date DDMMYYYY, unknown parts as 00
				{Name: "Referenz-Versicherungsschein-Nummer bei Vertragstrennung/-zusammenlegung", Pos: 189, Len: 17}, // 189-205 text
				{Name: "Währungsschlüssel", Pos: 206, Len: 3, Table: "anlage-3"},                                      // 206-208 text, values in table anlage-3
				{Name: "Gesamtbeitrag VP in Währungseinheiten", Pos: 209, Len: 12, Kind: Numeric, Decimals: 2},        // 209-220 number, 2 decimals
				{Name: "Leerstellen", Pos: 221, Len: 36, Filler: true},                                                // 221-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 020, version 1.3. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.020.2.htm
		{
			RecordType: "0220", LineOfBusiness: "020", Part: "1", PartPos: NoPartNumber, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.020.2.htm",
			Discriminators: []Discriminator{
				{Pos: 48, Values: []string{"2"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Lfd. Personen-Nr. / Unternummer", Pos: 43, Len: 2, Kind: Numeric}, // 43-44 number, no decimals
				{Name: "Laufende Nummer Tarif", Pos: 45, Len: 3},                          // 45-47 text
				// Supplement S1 at position 48 (release 2005, 2007): values 2 of this field (subtype 2 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgenummer zur laufenden Personen-Nr. / Unternummer bzw. laufenden Nummer Tarif", Pos: 48, Len: 1},         // 48 text
				{Name: "Vertragsform", Pos: 49, Len: 1, Table: "0210.020/1/8"},                                                      // 49 text, values in table 0210.020/1/8
				{Name: "Status Tarif", Pos: 50, Len: 1, Table: "anlage-24"},                                                         // 50 text, values in table anlage-24
				{Name: "Tarif", Pos: 51, Len: 20},                                                                                   // 51-70 text
				{Name: "Tarifleistung", Pos: 71, Len: 20},                                                                           // 71-90 text
				{Name: "Leistungsbeginn ab", Pos: 91, Len: 4},                                                                       // 91-94 text
				{Name: "Leistungsdauer bis", Pos: 95, Len: 4},                                                                       // 95-98 text
				{Name: "Kennzeichen Anpassungsverzicht", Pos: 99, Len: 1, Table: "0220.020.2/1/17"},                                 // 99 text, values in table 0220.020.2/1/17
				{Name: "Sondervereinbarung 1", Pos: 100, Len: 3},                                                                    // 100-102 text
				{Name: "Sondervereinbarung 2", Pos: 103, Len: 3},                                                                    // 103-105 text
				{Name: "Sondervereinbarung 3", Pos: 106, Len: 3},                                                                    // 106-108 text
				{Name: "Erweiterung des Geltungsbereiches", Pos: 109, Len: 1, Table: "0052/1/18"},                                   // 109 text, values in table 0052/1/18
				{Name: "Versicherungsbeginn / Ursprungsbeginn der Tarifart", Pos: 110, Len: 8, Kind: Date},                          // 110-117 date DDMMYYYY, unknown parts as 00
				{Name: "Versicherungsbeginn des Tarifes", Pos: 118, Len: 8, Kind: Date},                                             // 118-125 date DDMMYYYY, unknown parts as 00
				{Name: "Technischer Vers.-Beginn des Tarifes", Pos: 126, Len: 8, Kind: Date},                                        // 126-133 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsgrund", Pos: 134, Len: 2, Table: "anlage-6"},                                                       // 134-135 text, values in table anlage-6
				{Name: "Änderungsdatum", Pos: 136, Len: 8, Kind: Date},                                                              // 136-143 date DDMMYYYY, unknown parts as 00
				{Name: "Ablauftermin", Pos: 144, Len: 8, Kind: Date},                                                                // 144-151 date DDMMYYYY, unknown parts as 00
				{Name: "Währungsschlüssel", Pos: 152, Len: 3, Table: "anlage-3"},                                                    // 152-154 text, values in table anlage-3
				{Name: "Gesamtbeitrag Tarif in Währungseinheiten", Pos: 155, Len: 12, Kind: Numeric, Decimals: 2},                   // 155-166 number, 2 decimals
				{Name: "Risikozuschlagsbetrag in Währungseinheiten", Pos: 167, Len: 12, Kind: Numeric, Decimals: 2},                 // 167-178 number, 2 decimals
				{Name: "Sonstige Zuschlagsbeträge in Währungseinheiten", Pos: 179, Len: 12, Kind: Numeric, Decimals: 2},             // 179-190 number, 2 decimals
				{Name: "Sonstige Abschlagsbeträge in Währungseinheiten", Pos: 191, Len: 12, Kind: Numeric, Decimals: 2},             // 191-202 number, 2 decimals
				{Name: "Anrechnungsbetrag / Umstellungsbetrag in Währungseinheiten", Pos: 203, Len: 12, Kind: Numeric, Decimals: 2}, // 203-214 number, 2 decimals
				{Name: "Abgangsgrund", Pos: 215, Len: 2, Table: "anlage-5"},                                                         // 215-216 text, values in table anlage-5
				{Name: "Abgangsdatum", Pos: 217, Len: 8, Kind: Date},                                                                // 217-224 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 225 (release 2005, 2007): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Abschlussprovision", Pos: 225, Len: 5, Kind: Numeric, Decimals: 2},                     // 225-229 number, 2 decimals
				{Name: "Kennzeichen für abweichende Abschlussprovision", Pos: 230, Len: 1, Table: "0052/1/18"}, // 230 text, values in table 0052/1/18
				// Supplement S8 at position 231 (release 2005, 2007): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Bestandspflegeprovision", Pos: 231, Len: 5, Kind: Numeric, Decimals: 2},                     // 231-235 number, 2 decimals
				{Name: "Kennzeichen für abweichende Bestandspflegeprovision", Pos: 236, Len: 1, Table: "0052/1/18"}, // 236 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 237, Len: 20, Filler: true},                                              // 237-256 filler, blank
			},
		},
		// Record type 0220, part 1, line of business 020, version 1.3. Described in the releases 2005, 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.020.3.htm
		{
			RecordType: "0220", LineOfBusiness: "020", Part: "1", PartPos: NoPartNumber, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0220.020.3.htm",
			Discriminators: []Discriminator{
				{Pos: 48, Values: []string{"3"}},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                       // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                    // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Lfd. Personen-Nr. / Unternummer", Pos: 43, Len: 2, Kind: Numeric}, // 43-44 number, no decimals
				{Name: "Laufende Nummer Tarif", Pos: 45, Len: 3},                          // 45-47 text
				// Supplement S1 at position 48 (release 2005, 2007): values 3 of this field (subtype 3 of the page address). Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Folgenummer zur laufenden Personen-Nr. / Unternummer bzw. laufenden Nummer Tarif", Pos: 48, Len: 1}, // 48 text
				{Name: "Vertragsform", Pos: 49, Len: 1, Table: "0210.020/1/8"},                                              // 49 text, values in table 0210.020/1/8
				// Supplement S8 at position 50 (release 2005, 2007): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Risikozuschlag 1 in Prozent", Pos: 50, Len: 3, Kind: Numeric, DecimalsUnstated: true}, // 50-52 number, decimal places not stated
				{Name: "Risikozuschlag 1 ab", Pos: 53, Len: 8, Kind: Date},                                    // 53-60 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag 1 bis", Pos: 61, Len: 8, Kind: Date},                                   // 61-68 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 69 (release 2005, 2007): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Risikozuschlag 2 in Prozent", Pos: 69, Len: 3, Kind: Numeric, DecimalsUnstated: true}, // 69-71 number, decimal places not stated
				{Name: "Risikozuschlag 2 ab", Pos: 72, Len: 8, Kind: Date},                                    // 72-79 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag 2 bis", Pos: 80, Len: 8, Kind: Date},                                   // 80-87 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 88 (release 2005, 2007): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Risikozuschlag 3 in Prozent", Pos: 88, Len: 3, Kind: Numeric, DecimalsUnstated: true},               // 88-90 number, decimal places not stated
				{Name: "Risikozuschlag 3 ab", Pos: 91, Len: 8, Kind: Date},                                                  // 91-98 date DDMMYYYY, unknown parts as 00
				{Name: "Risikozuschlag 3 bis", Pos: 99, Len: 8, Kind: Date},                                                 // 99-106 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 1 ab", Pos: 107, Len: 8, Kind: Date},                                            // 107-114 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 1 bis", Pos: 115, Len: 8, Kind: Date},                                           // 115-122 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 2 ab", Pos: 123, Len: 8, Kind: Date},                                            // 123-130 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 2 bis", Pos: 131, Len: 8, Kind: Date},                                           // 131-138 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 3 ab", Pos: 139, Len: 8, Kind: Date},                                            // 139-146 date DDMMYYYY, unknown parts as 00
				{Name: "Leistungsausschluss 3 bis", Pos: 147, Len: 8, Kind: Date},                                           // 147-154 date DDMMYYYY, unknown parts as 00
				{Name: "Kennzeichen Berufsunfallrisiko eingeschlossen", Pos: 155, Len: 1, Table: "0052/1/18"},               // 155 text, values in table 0052/1/18
				{Name: "Kennzeichen Wartezeiterlass", Pos: 156, Len: 1, Table: "0220.020.3/1/28"},                           // 156 text, values in table 0220.020.3/1/28
				{Name: "Währungsschlüssel", Pos: 157, Len: 3, Table: "anlage-3"},                                            // 157-159 text, values in table anlage-3
				{Name: "Beitragsrückerstattungsbetrag in Währungseinheiten", Pos: 160, Len: 12, Kind: Numeric, Decimals: 2}, // 160-171 number, 2 decimals
				{Name: "BRE-Jahr", Pos: 172, Len: 4, Kind: Numeric},                                                         // 172-175 number, no decimals
				{Name: "BRE-Staffel", Pos: 176, Len: 4},                                                                     // 176-179 text
				{Name: "Anwartschaftsgrund", Pos: 180, Len: 2, Table: "anlage-75"},                                          // 180-181 text, values in table anlage-75
				{Name: "Beginn der Anwartschaft", Pos: 182, Len: 8, Kind: Date},                                             // 182-189 date DDMMYYYY, unknown parts as 00
				{Name: "Ende der Anwartschaft", Pos: 190, Len: 8, Kind: Date},                                               // 190-197 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 198, Len: 59, Filler: true},                                                      // 198-256 filler, blank
			},
		},
	}
}

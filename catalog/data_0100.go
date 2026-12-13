// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0100 returns the layouts of 0100 (a record type, with its line of business if the record type did not fit one file).
func layouts0100() []LayoutData {
	return []LayoutData{
		// Record type 0100, part 1, version 2.3. Described in the releases 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0100.htm
		{
			RecordType: "0100", Part: "1", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                  // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                               // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                  // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                               // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                            // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                             // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                          // 33-42 text
				{Name: "Anredeschlüssel", Pos: 43, Len: 1, Table: "0100/1/8"},                                     // 43 text, values in table 0100/1/8
				{Name: "Name 1", Pos: 44, Len: 30},                                                                // 44-73 text
				{Name: "Name 2", Pos: 74, Len: 30},                                                                // 74-103 text
				{Name: "Name 3", Pos: 104, Len: 30},                                                               // 104-133 text
				{Name: "Titel", Pos: 134, Len: 20},                                                                // 134-153 text
				{Name: "Länderkennzeichen", Pos: 154, Len: 3, Table: "anlage-63"},                                 // 154-156 text, values in table anlage-63
				{Name: "Postleitzahl", Pos: 157, Len: 6},                                                          // 157-162 text
				{Name: "Ort", Pos: 163, Len: 25},                                                                  // 163-187 text
				{Name: "Straße", Pos: 188, Len: 30},                                                               // 188-217 text
				{Name: "Postfach", Pos: 218, Len: 8},                                                              // 218-225 text
				{Name: "Geburtsdatum", Pos: 226, Len: 8, Kind: Date},                                              // 226-233 date DDMMYYYY, unknown parts as 00
				{Name: "Staatsangehörigkeit", Pos: 234, Len: 3, Table: "anlage-63"},                               // 234-236 text, values in table anlage-63
				{Name: "Adresskennzeichen", Pos: 237, Len: 2, Table: "anlage-7"},                                  // 237-238 text, values in table anlage-7
				{Name: "Aktenzeichen des Sicherungsgläubigers", Pos: 239, Len: 12},                                // 239-250 text
				{Name: "Zielgruppenschlüssel", Pos: 251, Len: 2, Table: "anlage-18"},                              // 251-252 text, values in table anlage-18
				{Name: "Aufsichtsfreier Versicherungsnehmer (Großrisiken)", Pos: 253, Len: 1, Table: "0052/1/18"}, // 253 text, values in table 0052/1/18
				{Name: "postalisches Kennzeichen", Pos: 254, Len: 1},                                              // 254 text
				{Name: "Geschlecht", Pos: 255, Len: 1, Table: "0100/1/25"},                                        // 255 text, values in table 0100/1/25
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                             // 256 number, no decimals
			},
		},
		// Record type 0100, part 2, version 2.3. Described in the releases 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0100.htm
		{
			RecordType: "0100", Part: "2", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 43, Len: 17}, // 43-59 text
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 60, Len: 17},  // 60-76 text
				{Name: "Kundengruppe", Pos: 77, Len: 30},                            // 77-106 text
				{Name: "Kontonummer 1", Pos: 107, Len: 12},                          // 107-118 text
				{Name: "Bankleitzahl 1", Pos: 119, Len: 8},                          // 119-126 text
				{Name: "Abweichender Kontoinhaber 1", Pos: 127, Len: 30},            // 127-156 text
				{Name: "Kommunikationstyp 1", Pos: 157, Len: 2, Table: "anlage-76"}, // 157-158 text, values in table anlage-76
				{Name: "Kommunikationsnummer 1", Pos: 159, Len: 20},                 // 159-178 text
				{Name: "Kommunikationstyp 2", Pos: 179, Len: 2, Table: "anlage-76"}, // 179-180 text, values in table anlage-76
				{Name: "Kommunikationsnummer 2", Pos: 181, Len: 20},                 // 181-200 text
				{Name: "Kommunikationstyp 3", Pos: 201, Len: 2, Table: "anlage-76"}, // 201-202 text, values in table anlage-76
				{Name: "Kommunikationsnummer 3", Pos: 203, Len: 20},                 // 203-222 text
				{Name: "Kommunikationstyp 4", Pos: 223, Len: 2, Table: "anlage-76"}, // 223-224 text, values in table anlage-76
				{Name: "Kommunikationsnummer 4", Pos: 225, Len: 20},                 // 225-244 text
				{Name: "Zahlungsart /-weg", Pos: 245, Len: 1, Table: "0100/2/22"},   // 245 text, values in table 0100/2/22
				{Name: "Familienstand", Pos: 246, Len: 1, Table: "0100/2/23"},       // 246 text, values in table 0100/2/23
				{Name: "Leerstellen", Pos: 247, Len: 3, Filler: true},               // 247-249 filler, blank
				{Name: "Lfd. Personennummer", Pos: 250, Len: 6, Kind: Numeric},      // 250-255 number, no decimals
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},               // 256 number, no decimals
			},
		},
		// Record type 0100, part 3, version 2.3. Described in the releases 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0100.htm
		{
			RecordType: "0100", Part: "3", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Kommunikationstyp 5", Pos: 43, Len: 2, Table: "anlage-76"},  // 43-44 text, values in table anlage-76
				{Name: "Kommunikationsnummer 5", Pos: 45, Len: 60},                  // 45-104 text
				{Name: "Kommunikationstyp 6", Pos: 105, Len: 2, Table: "anlage-76"}, // 105-106 text, values in table anlage-76
				{Name: "Kommunikationsnummer 6", Pos: 107, Len: 60},                 // 107-166 text
				{Name: "Kommunikationstyp 7", Pos: 167, Len: 2, Table: "anlage-76"}, // 167-168 text, values in table anlage-76
				{Name: "Kommunikationsnummer 7", Pos: 169, Len: 60},                 // 169-228 text
				{Name: "Rechtsform", Pos: 229, Len: 2, Table: "0100/3/14"},          // 229-230 text, values in table 0100/3/14
				{Name: "Leerstellen", Pos: 231, Len: 25, Filler: true},              // 231-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},               // 256 number, no decimals
			},
		},
		// Record type 0100, part 4, version 2.3. Described in the releases 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0100.htm
		{
			RecordType: "0100", Part: "4", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                      // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                         // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},      // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                   // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                 // 33-42 text
				{Name: "Geburtsname", Pos: 43, Len: 30},                                  // 43-72 text
				{Name: "Name des Kreditinstituts 1", Pos: 73, Len: 30},                   // 73-102 text
				{Name: "Typ der Bankverbindung 1", Pos: 103, Len: 2, Table: "0100/4/10"}, // 103-104 text, values in table 0100/4/10
				{Name: "Typ der Bankverbindung 2", Pos: 105, Len: 2, Table: "0100/4/10"}, // 105-106 text, values in table 0100/4/10
				{Name: "Kontonummer 2", Pos: 107, Len: 12},                               // 107-118 text
				{Name: "Bankleitzahl 2", Pos: 119, Len: 8},                               // 119-126 text
				{Name: "Abweichender Kontoinhaber 2", Pos: 127, Len: 30},                 // 127-156 text
				{Name: "Name des Kreditinstituts 2", Pos: 157, Len: 30},                  // 157-186 text
				{Name: "BIC 1", Pos: 187, Len: 11},                                       // 187-197 text
				{Name: "BIC 2", Pos: 198, Len: 11},                                       // 198-208 text
				{Name: "IBAN 1", Pos: 209, Len: 34},                                      // 209-242 text
				{Name: "Leerstellen", Pos: 243, Len: 13, Filler: true},                   // 243-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                    // 256 number, no decimals
			},
		},
		// Record type 0100, part 5, version 2.3. Described in the releases 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0100.htm
		{
			RecordType: "0100", Part: "5", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                             // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                        // 33-42 text
				{Name: "IBAN 2", Pos: 43, Len: 34},                                                              // 43-76 text
				{Name: "Geburtsort", Pos: 77, Len: 30},                                                          // 77-106 text
				{Name: "Geburtsland", Pos: 107, Len: 3, Table: "anlage-63"},                                     // 107-109 text, values in table anlage-63
				{Name: "Steuernummer bei juristischen Personen", Pos: 110, Len: 17},                             // 110-126 text
				{Name: "Umsatzsteuer-Identifikationsnummer", Pos: 127, Len: 17},                                 // 127-143 text
				{Name: "Vorsteuerabszugsberechtigung Ja/Nein", Pos: 144, Len: 1, Table: "0052/1/18"},            // 144 text, values in table 0052/1/18
				{Name: "Vorsteuerabszugsberechtigung in Prozent", Pos: 145, Len: 5, Kind: Numeric, Decimals: 2}, // 145-149 number, 2 decimals
				{Name: "Sparte", Pos: 150, Len: 3, Kind: Numeric, Table: "anlage-1"},                            // 150-152 number, no decimals, values in table anlage-1
				{Name: "Referenznummer", Pos: 153, Len: 7},                                                      // 153-159 text
				{Name: "SEPA-Gläubigeridentifikationsnummer", Pos: 160, Len: 35},                                // 160-194 text
				{Name: "SEPA-Mandat Referenznummer", Pos: 195, Len: 35},                                         // 195-229 text
				{Name: "SEPA-Mandat Ausstellungsdatum", Pos: 230, Len: 8, Kind: Date},                           // 230-237 date DDMMYYYY, unknown parts as 00
				{Name: "SEPA-Mandat Kontoreferenz", Pos: 238, Len: 1, Table: "0100/5/20"},                       // 238 text, values in table 0100/5/20
				{Name: "SEPA-Mandat einmalig/wiederkehrend", Pos: 239, Len: 1, Table: "0100/5/21"},              // 239 text, values in table 0100/5/21
				{Name: "SEPA-Mandat Basis-/Firmenlastschrift", Pos: 240, Len: 1, Table: "0100/5/22"},            // 240 text, values in table 0100/5/22
				{Name: "SEPA-Ablaufdatum oder erloschen am", Pos: 241, Len: 8, Kind: Date},                      // 241-248 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 249, Len: 7, Filler: true},                                           // 249-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                          // 256 text
			},
		},
		// Record type 0100, part 1, version 2.2. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0100.htm
		{
			RecordType: "0100", Part: "1", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                  // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                               // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                  // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                               // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                            // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                             // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                          // 33-42 text
				{Name: "Anredeschlüssel", Pos: 43, Len: 1, Table: "0100/1/8"},                                     // 43 text, values in table 0100/1/8
				{Name: "Name 1", Pos: 44, Len: 30},                                                                // 44-73 text
				{Name: "Name 2", Pos: 74, Len: 30},                                                                // 74-103 text
				{Name: "Name 3", Pos: 104, Len: 30},                                                               // 104-133 text
				{Name: "Titel", Pos: 134, Len: 20},                                                                // 134-153 text
				{Name: "Länderkennzeichen", Pos: 154, Len: 3, Table: "anlage-63"},                                 // 154-156 text, values in table anlage-63
				{Name: "Postleitzahl", Pos: 157, Len: 6},                                                          // 157-162 text
				{Name: "Ort", Pos: 163, Len: 25},                                                                  // 163-187 text
				{Name: "Straße", Pos: 188, Len: 30},                                                               // 188-217 text
				{Name: "Postfach", Pos: 218, Len: 8},                                                              // 218-225 text
				{Name: "Geburtsdatum", Pos: 226, Len: 8, Kind: Date},                                              // 226-233 date DDMMYYYY, unknown parts as 00
				{Name: "Staatsangehörigkeit", Pos: 234, Len: 3, Table: "anlage-63"},                               // 234-236 text, values in table anlage-63
				{Name: "Adresskennzeichen", Pos: 237, Len: 2, Table: "anlage-7"},                                  // 237-238 text, values in table anlage-7
				{Name: "Aktenzeichen des Sicherungsgläubigers", Pos: 239, Len: 12},                                // 239-250 text
				{Name: "Zielgruppenschlüssel", Pos: 251, Len: 2, Table: "anlage-18"},                              // 251-252 text, values in table anlage-18
				{Name: "Aufsichtsfreier Versicherungsnehmer (Großrisiken)", Pos: 253, Len: 1, Table: "0052/1/18"}, // 253 text, values in table 0052/1/18
				{Name: "postalisches Kennzeichen", Pos: 254, Len: 1},                                              // 254 text
				{Name: "Geschlecht", Pos: 255, Len: 1, Table: "0100/1/25"},                                        // 255 text, values in table 0100/1/25
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                             // 256 number, no decimals
			},
		},
		// Record type 0100, part 2, version 2.2. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0100.htm
		{
			RecordType: "0100", Part: "2", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 43, Len: 17}, // 43-59 text
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 60, Len: 17},  // 60-76 text
				{Name: "Kundengruppe", Pos: 77, Len: 30},                            // 77-106 text
				{Name: "Kontonummer 1", Pos: 107, Len: 12},                          // 107-118 text
				{Name: "Bankleitzahl 1", Pos: 119, Len: 8},                          // 119-126 text
				{Name: "Abweichender Kontoinhaber 1", Pos: 127, Len: 30},            // 127-156 text
				{Name: "Kommunikationstyp 1", Pos: 157, Len: 2, Table: "anlage-76"}, // 157-158 text, values in table anlage-76
				{Name: "Kommunikationsnummer 1", Pos: 159, Len: 20},                 // 159-178 text
				{Name: "Kommunikationstyp 2", Pos: 179, Len: 2, Table: "anlage-76"}, // 179-180 text, values in table anlage-76
				{Name: "Kommunikationsnummer 2", Pos: 181, Len: 20},                 // 181-200 text
				{Name: "Kommunikationstyp 3", Pos: 201, Len: 2, Table: "anlage-76"}, // 201-202 text, values in table anlage-76
				{Name: "Kommunikationsnummer 3", Pos: 203, Len: 20},                 // 203-222 text
				{Name: "Kommunikationstyp 4", Pos: 223, Len: 2, Table: "anlage-76"}, // 223-224 text, values in table anlage-76
				{Name: "Kommunikationsnummer 4", Pos: 225, Len: 20},                 // 225-244 text
				{Name: "Zahlungsart /-weg", Pos: 245, Len: 1, Table: "0100/2/22"},   // 245 text, values in table 0100/2/22
				{Name: "Familienstand", Pos: 246, Len: 1, Table: "0100/2/23"},       // 246 text, values in table 0100/2/23
				{Name: "Leerstellen", Pos: 247, Len: 3, Filler: true},               // 247-249 filler, blank
				{Name: "Lfd. Personennummer", Pos: 250, Len: 6, Kind: Numeric},      // 250-255 number, no decimals
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},               // 256 number, no decimals
			},
		},
		// Record type 0100, part 3, version 2.2. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0100.htm
		{
			RecordType: "0100", Part: "3", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Kommunikationstyp 5", Pos: 43, Len: 2, Table: "anlage-76"},  // 43-44 text, values in table anlage-76
				{Name: "Kommunikationsnummer 5", Pos: 45, Len: 60},                  // 45-104 text
				{Name: "Kommunikationstyp 6", Pos: 105, Len: 2, Table: "anlage-76"}, // 105-106 text, values in table anlage-76
				{Name: "Kommunikationsnummer 6", Pos: 107, Len: 60},                 // 107-166 text
				{Name: "Kommunikationstyp 7", Pos: 167, Len: 2, Table: "anlage-76"}, // 167-168 text, values in table anlage-76
				{Name: "Kommunikationsnummer 7", Pos: 169, Len: 60},                 // 169-228 text
				{Name: "Rechtsform", Pos: 229, Len: 2, Table: "0100/3/14"},          // 229-230 text, values in table 0100/3/14
				{Name: "Leerstellen", Pos: 231, Len: 25, Filler: true},              // 231-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},               // 256 number, no decimals
			},
		},
		// Record type 0100, part 4, version 2.2. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0100.htm
		{
			RecordType: "0100", Part: "4", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                      // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                         // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},      // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                   // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                 // 33-42 text
				{Name: "Geburtsname", Pos: 43, Len: 30},                                  // 43-72 text
				{Name: "Name des Kreditinstituts 1", Pos: 73, Len: 30},                   // 73-102 text
				{Name: "Typ der Bankverbindung 1", Pos: 103, Len: 2, Table: "0100/4/10"}, // 103-104 text, values in table 0100/4/10
				{Name: "Typ der Bankverbindung 2", Pos: 105, Len: 2, Table: "0100/4/10"}, // 105-106 text, values in table 0100/4/10
				{Name: "Kontonummer 2", Pos: 107, Len: 12},                               // 107-118 text
				{Name: "Bankleitzahl 2", Pos: 119, Len: 8},                               // 119-126 text
				{Name: "Abweichender Kontoinhaber 2", Pos: 127, Len: 30},                 // 127-156 text
				{Name: "Name des Kreditinstituts 2", Pos: 157, Len: 30},                  // 157-186 text
				{Name: "BIC 1", Pos: 187, Len: 11},                                       // 187-197 text
				{Name: "BIC 2", Pos: 198, Len: 11},                                       // 198-208 text
				{Name: "IBAN 1", Pos: 209, Len: 34},                                      // 209-242 text
				{Name: "Leerstellen", Pos: 243, Len: 13, Filler: true},                   // 243-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                    // 256 number, no decimals
			},
		},
		// Record type 0100, part 5, version 2.2. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0100.htm
		{
			RecordType: "0100", Part: "5", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                             // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                        // 33-42 text
				{Name: "IBAN 2", Pos: 43, Len: 34},                                                              // 43-76 text
				{Name: "Geburtsort", Pos: 77, Len: 30},                                                          // 77-106 text
				{Name: "Geburtsland", Pos: 107, Len: 3, Table: "anlage-63"},                                     // 107-109 text, values in table anlage-63
				{Name: "Steuernummer bei juristischen Personen", Pos: 110, Len: 17},                             // 110-126 text
				{Name: "Umsatzsteuer-Identifikationsnummer", Pos: 127, Len: 17},                                 // 127-143 text
				{Name: "Vorsteuerabszugsberechtigung Ja/Nein", Pos: 144, Len: 1, Table: "0052/1/18"},            // 144 text, values in table 0052/1/18
				{Name: "Vorsteuerabszugsberechtigung in Prozent", Pos: 145, Len: 5, Kind: Numeric, Decimals: 2}, // 145-149 number, 2 decimals
				{Name: "Sparte", Pos: 150, Len: 3, Kind: Numeric, Table: "anlage-1"},                            // 150-152 number, no decimals, values in table anlage-1
				{Name: "Referenznummer", Pos: 153, Len: 7},                                                      // 153-159 text
				{Name: "SEPA-Gläubigeridentifikationsnummer", Pos: 160, Len: 35},                                // 160-194 text
				{Name: "SEPA-Mandat Referenznummer", Pos: 195, Len: 35},                                         // 195-229 text
				{Name: "SEPA-Mandat Ausstellungsdatum", Pos: 230, Len: 8, Kind: Date},                           // 230-237 date DDMMYYYY, unknown parts as 00
				{Name: "SEPA-Mandat Kontoreferenz", Pos: 238, Len: 1, Table: "0100/5/20"},                       // 238 text, values in table 0100/5/20
				{Name: "Leerstellen", Pos: 239, Len: 17, Filler: true},                                          // 239-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                          // 256 text
			},
		},
		// Record type 0100, part 1, version 2.1. Described in the releases 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0100.htm
		{
			RecordType: "0100", Part: "1", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                  // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                               // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                  // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                               // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                            // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                             // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                          // 33-42 text
				{Name: "Anredeschlüssel", Pos: 43, Len: 1, Table: "0100/1/8"},                                     // 43 text, values in table 0100/1/8
				{Name: "Name 1", Pos: 44, Len: 30},                                                                // 44-73 text
				{Name: "Name 2", Pos: 74, Len: 30},                                                                // 74-103 text
				{Name: "Name 3", Pos: 104, Len: 30},                                                               // 104-133 text
				{Name: "Titel", Pos: 134, Len: 20},                                                                // 134-153 text
				{Name: "Länderkennzeichen", Pos: 154, Len: 3, Table: "anlage-63"},                                 // 154-156 text, values in table anlage-63
				{Name: "Postleitzahl", Pos: 157, Len: 6},                                                          // 157-162 text
				{Name: "Ort", Pos: 163, Len: 25},                                                                  // 163-187 text
				{Name: "Straße", Pos: 188, Len: 30},                                                               // 188-217 text
				{Name: "Postfach", Pos: 218, Len: 8},                                                              // 218-225 text
				{Name: "Geburtsdatum", Pos: 226, Len: 8, Kind: Date},                                              // 226-233 date DDMMYYYY, unknown parts as 00
				{Name: "Staatsangehörigkeit", Pos: 234, Len: 3, Table: "anlage-63"},                               // 234-236 text, values in table anlage-63
				{Name: "Adresskennzeichen", Pos: 237, Len: 2, Table: "anlage-7"},                                  // 237-238 text, values in table anlage-7
				{Name: "Aktenzeichen des Sicherungsgläubigers", Pos: 239, Len: 12},                                // 239-250 text
				{Name: "Zielgruppenschlüssel", Pos: 251, Len: 2, Table: "anlage-18"},                              // 251-252 text, values in table anlage-18
				{Name: "Aufsichtsfreier Versicherungsnehmer (Großrisiken)", Pos: 253, Len: 1, Table: "0052/1/18"}, // 253 text, values in table 0052/1/18
				{Name: "postalisches Kennzeichen", Pos: 254, Len: 1},                                              // 254 text
				{Name: "Geschlecht", Pos: 255, Len: 1, Table: "0100/1/25"},                                        // 255 text, values in table 0100/1/25
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                             // 256 number, no decimals
			},
		},
		// Record type 0100, part 2, version 2.1. Described in the releases 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0100.htm
		{
			RecordType: "0100", Part: "2", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 43, Len: 17}, // 43-59 text
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 60, Len: 17},  // 60-76 text
				{Name: "Kundengruppe", Pos: 77, Len: 30},                            // 77-106 text
				{Name: "Kontonummer 1", Pos: 107, Len: 12},                          // 107-118 text
				{Name: "Bankleitzahl 1", Pos: 119, Len: 8},                          // 119-126 text
				{Name: "Abweichender Kontoinhaber 1", Pos: 127, Len: 30},            // 127-156 text
				{Name: "Kommunikationstyp 1", Pos: 157, Len: 2, Table: "anlage-76"}, // 157-158 text, values in table anlage-76
				{Name: "Kommunikationsnummer 1", Pos: 159, Len: 20},                 // 159-178 text
				{Name: "Kommunikationstyp 2", Pos: 179, Len: 2, Table: "anlage-76"}, // 179-180 text, values in table anlage-76
				{Name: "Kommunikationsnummer 2", Pos: 181, Len: 20},                 // 181-200 text
				{Name: "Kommunikationstyp 3", Pos: 201, Len: 2, Table: "anlage-76"}, // 201-202 text, values in table anlage-76
				{Name: "Kommunikationsnummer 3", Pos: 203, Len: 20},                 // 203-222 text
				{Name: "Kommunikationstyp 4", Pos: 223, Len: 2, Table: "anlage-76"}, // 223-224 text, values in table anlage-76
				{Name: "Kommunikationsnummer 4", Pos: 225, Len: 20},                 // 225-244 text
				{Name: "Zahlungsart /-weg", Pos: 245, Len: 1, Table: "0100/2/22"},   // 245 text, values in table 0100/2/22
				{Name: "Familienstand", Pos: 246, Len: 1, Table: "0100/2/23"},       // 246 text, values in table 0100/2/23
				{Name: "Leerstellen", Pos: 247, Len: 3, Filler: true},               // 247-249 filler, blank
				{Name: "Lfd. Personennummer", Pos: 250, Len: 6, Kind: Numeric},      // 250-255 number, no decimals
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},               // 256 number, no decimals
			},
		},
		// Record type 0100, part 3, version 2.1. Described in the releases 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0100.htm
		{
			RecordType: "0100", Part: "3", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Kommunikationstyp 5", Pos: 43, Len: 2, Table: "anlage-76"},  // 43-44 text, values in table anlage-76
				{Name: "Kommunikationsnummer 5", Pos: 45, Len: 60},                  // 45-104 text
				{Name: "Kommunikationstyp 6", Pos: 105, Len: 2, Table: "anlage-76"}, // 105-106 text, values in table anlage-76
				{Name: "Kommunikationsnummer 6", Pos: 107, Len: 60},                 // 107-166 text
				{Name: "Kommunikationstyp 7", Pos: 167, Len: 2, Table: "anlage-76"}, // 167-168 text, values in table anlage-76
				{Name: "Kommunikationsnummer 7", Pos: 169, Len: 60},                 // 169-228 text
				{Name: "Rechtsform", Pos: 229, Len: 2, Table: "0100/3/14"},          // 229-230 text, values in table 0100/3/14
				{Name: "Leerstellen", Pos: 231, Len: 25, Filler: true},              // 231-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},               // 256 number, no decimals
			},
		},
		// Record type 0100, part 4, version 2.1. Described in the releases 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0100.htm
		{
			RecordType: "0100", Part: "4", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                      // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                         // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},      // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                   // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                 // 33-42 text
				{Name: "Geburtsname", Pos: 43, Len: 30},                                  // 43-72 text
				{Name: "Name des Kreditinstituts 1", Pos: 73, Len: 30},                   // 73-102 text
				{Name: "Typ der Bankverbindung 1", Pos: 103, Len: 2, Table: "0100/4/10"}, // 103-104 text, values in table 0100/4/10
				{Name: "Typ der Bankverbindung 2", Pos: 105, Len: 2, Table: "0100/4/10"}, // 105-106 text, values in table 0100/4/10
				{Name: "Kontonummer 2", Pos: 107, Len: 12},                               // 107-118 text
				{Name: "Bankleitzahl 2", Pos: 119, Len: 8},                               // 119-126 text
				{Name: "Abweichender Kontoinhaber 2", Pos: 127, Len: 30},                 // 127-156 text
				{Name: "Name des Kreditinstituts 2", Pos: 157, Len: 30},                  // 157-186 text
				{Name: "BIC 1", Pos: 187, Len: 11},                                       // 187-197 text
				{Name: "BIC 2", Pos: 198, Len: 11},                                       // 198-208 text
				{Name: "IBAN 1", Pos: 209, Len: 34},                                      // 209-242 text
				{Name: "Leerstellen", Pos: 243, Len: 13, Filler: true},                   // 243-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                    // 256 number, no decimals
			},
		},
		// Record type 0100, part 5, version 2.1. Described in the releases 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0100.htm
		{
			RecordType: "0100", Part: "5", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                             // 33-42 text
				{Name: "IBAN 2", Pos: 43, Len: 34},                                                   // 43-76 text
				{Name: "Geburtsort", Pos: 77, Len: 30},                                               // 77-106 text
				{Name: "Geburtsland", Pos: 107, Len: 3, Table: "anlage-63"},                          // 107-109 text, values in table anlage-63
				{Name: "Steuernummer bei juristischen Personen", Pos: 110, Len: 17},                  // 110-126 text
				{Name: "Umsatzsteuer-Identifikationsnummer", Pos: 127, Len: 17},                      // 127-143 text
				{Name: "Vorsteuerabszugsberechtigung Ja/Nein", Pos: 144, Len: 1, Table: "0052/1/18"}, // 144 text, values in table 0052/1/18
				// Supplement S8 at position 145 (release 2007): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Vorsteuerabszugsberechtigung in Prozent", Pos: 145, Len: 5, Kind: Numeric, Decimals: 2}, // 145-149 number, 2 decimals
				{Name: "Leerstellen", Pos: 150, Len: 106, Filler: true},                                         // 150-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                          // 256 text
			},
		},
		// Record type 0100, part 1, version 2.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0100.htm
		{
			RecordType: "0100", Part: "1", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                  // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                               // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                  // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                               // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                            // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                             // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                          // 33-42 text
				{Name: "Anredeschlüssel", Pos: 43, Len: 1, Table: "0100/1/8"},                                     // 43 text, values in table 0100/1/8
				{Name: "Name 1", Pos: 44, Len: 30},                                                                // 44-73 text
				{Name: "Name 2", Pos: 74, Len: 30},                                                                // 74-103 text
				{Name: "Name 3", Pos: 104, Len: 30},                                                               // 104-133 text
				{Name: "Titel", Pos: 134, Len: 20},                                                                // 134-153 text
				{Name: "Länderkennzeichen", Pos: 154, Len: 3, Table: "anlage-63"},                                 // 154-156 text, values in table anlage-63
				{Name: "Postleitzahl", Pos: 157, Len: 6},                                                          // 157-162 text
				{Name: "Ort", Pos: 163, Len: 25},                                                                  // 163-187 text
				{Name: "Straße", Pos: 188, Len: 30},                                                               // 188-217 text
				{Name: "Postfach", Pos: 218, Len: 8},                                                              // 218-225 text
				{Name: "Geburtsdatum", Pos: 226, Len: 8, Kind: Date},                                              // 226-233 date DDMMYYYY, unknown parts as 00
				{Name: "Staatsangehörigkeit", Pos: 234, Len: 3},                                                   // 234-236 text
				{Name: "Adresskennzeichen", Pos: 237, Len: 2, Table: "anlage-7"},                                  // 237-238 text, values in table anlage-7
				{Name: "Aktenzeichen des Sicherungsgläubigers", Pos: 239, Len: 12},                                // 239-250 text
				{Name: "Zielgruppenschlüssel", Pos: 251, Len: 2, Table: "anlage-18"},                              // 251-252 text, values in table anlage-18
				{Name: "Aufsichtsfreier Versicherungsnehmer (Großrisiken)", Pos: 253, Len: 1, Table: "0052/1/18"}, // 253 text, values in table 0052/1/18
				{Name: "postalisches Kennzeichen", Pos: 254, Len: 1},                                              // 254 text
				{Name: "Geschlecht", Pos: 255, Len: 1, Table: "0100/1/25"},                                        // 255 text, values in table 0100/1/25
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                             // 256 number, no decimals
			},
		},
		// Record type 0100, part 2, version 2.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0100.htm
		{
			RecordType: "0100", Part: "2", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},               // 33-42 text
				{Name: "Personen-/Kundennummer des Versicherers", Pos: 43, Len: 17},    // 43-59 text
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 60, Len: 17},     // 60-76 text
				{Name: "Kundengruppe", Pos: 77, Len: 30},                               // 77-106 text
				{Name: "Kontonummer", Pos: 107, Len: 12},                               // 107-118 text
				{Name: "Bankleitzahl", Pos: 119, Len: 8},                               // 119-126 text
				{Name: "Abweichender Kontoinhaber", Pos: 127, Len: 30},                 // 127-156 text
				{Name: "Kommunikationstyp 1", Pos: 157, Len: 2, Table: "anlage-76"},    // 157-158 text, values in table anlage-76
				{Name: "Kommunikationsnummer 1", Pos: 159, Len: 20},                    // 159-178 text
				{Name: "Kommunikationstyp 2", Pos: 179, Len: 2, Table: "anlage-76"},    // 179-180 text, values in table anlage-76
				{Name: "Kommunikationsnummer 2", Pos: 181, Len: 20},                    // 181-200 text
				{Name: "Kommunikationstyp 3", Pos: 201, Len: 2, Table: "anlage-76"},    // 201-202 text, values in table anlage-76
				{Name: "Kommunikationsnummer 3", Pos: 203, Len: 20},                    // 203-222 text
				{Name: "Kommunikationstyp 4", Pos: 223, Len: 2, Table: "anlage-76"},    // 223-224 text, values in table anlage-76
				{Name: "Kommunikationsnummer 4", Pos: 225, Len: 20},                    // 225-244 text
				{Name: "Zahlungsart /-weg", Pos: 245, Len: 1, Table: "0100/2/22"},      // 245 text, values in table 0100/2/22
				{Name: "Familienstand", Pos: 246, Len: 1, Table: "0100/2/23"},          // 246 text, values in table 0100/2/23
				{Name: "Leerstellen", Pos: 247, Len: 3, Filler: true},                  // 247-249 filler, blank
				{Name: "Lfd. Personennummer im GeVo", Pos: 250, Len: 6, Kind: Numeric}, // 250-255 number, no decimals
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                  // 256 number, no decimals
			},
		},
		// Record type 0100, part 3, version 2.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0100.htm
		{
			RecordType: "0100", Part: "3", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Kommunikationstyp 5", Pos: 43, Len: 2, Table: "anlage-76"},  // 43-44 text, values in table anlage-76
				{Name: "Kommunikationsnummer 5", Pos: 45, Len: 60},                  // 45-104 text
				{Name: "Kommunikationstyp 6", Pos: 105, Len: 2, Table: "anlage-76"}, // 105-106 text, values in table anlage-76
				{Name: "Kommunikationsnummer 6", Pos: 107, Len: 60},                 // 107-166 text
				{Name: "Kommunikationstyp 7", Pos: 167, Len: 2, Table: "anlage-76"}, // 167-168 text, values in table anlage-76
				{Name: "Kommunikationsnummer 7", Pos: 169, Len: 60},                 // 169-228 text
				{Name: "Rechtsform", Pos: 229, Len: 2, Table: "0100/3/14"},          // 229-230 text, values in table 0100/3/14
				{Name: "Leerstellen", Pos: 231, Len: 25, Filler: true},              // 231-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},               // 256 number, no decimals
			},
		},
		// Record type 0100, part 4, version 2.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0100.htm
		{
			RecordType: "0100", Part: "4", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0100.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                      // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                         // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},      // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                   // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                 // 33-42 text
				{Name: "Geburtsname", Pos: 43, Len: 30},                                  // 43-72 text
				{Name: "Name des Kreditinstituts 1", Pos: 73, Len: 30},                   // 73-102 text
				{Name: "Typ der Bankverbindung 1", Pos: 103, Len: 2, Table: "0100/4/10"}, // 103-104 text, values in table 0100/4/10
				{Name: "Typ der Bankverbindung 2", Pos: 105, Len: 2, Table: "0100/4/10"}, // 105-106 text, values in table 0100/4/10
				{Name: "Kontonummer 2", Pos: 107, Len: 12},                               // 107-118 text
				{Name: "Bankleitzahl 2", Pos: 119, Len: 8},                               // 119-126 text
				{Name: "Abweichender Kontoinhaber 2", Pos: 127, Len: 30},                 // 127-156 text
				{Name: "Name des Kreditinstituts 2", Pos: 157, Len: 30},                  // 157-186 text
				{Name: "Leerstellen", Pos: 187, Len: 69, Filler: true},                   // 187-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                    // 256 number, no decimals
			},
		},
	}
}

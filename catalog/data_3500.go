// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts3500 returns the layouts of 3500 (a record type, with its line of business if the record type did not fit one file).
func layouts3500() []LayoutData {
	return []LayoutData{
		// Record type 3500, part 1, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3500.htm
		{
			RecordType: "3500", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3500.htm",
			Discriminators: []Discriminator{
				{Pos: 66, Values: []string{"1"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "abrechnung-anlage-1"},  // 11-13 number, no decimals, values in table abrechnung-anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                        // 33-42 text
				{Name: "Schadennummer des VU", Pos: 43, Len: 20},                                // 43-62 text
				{Name: "Lfd. Nummer des Bearbeitungsvorganges", Pos: 63, Len: 3, Kind: Numeric}, // 63-65 number, no decimals
				// Supplement T1 at position 66 (release 2005): the page describes it as a repetition or constant ("1"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummer", Pos: 66, Len: 1, Kind: Numeric},                // 66 number, no decimals
				{Name: "Lieferart", Pos: 67, Len: 1, Table: "abrechnung-anlage-51"}, // 67 text, values in table abrechnung-anlage-51
				{Name: "Bearbeitungsdatum", Pos: 68, Len: 8, Kind: Date},            // 68-75 date DDMMYYYY, unknown parts as 00
				{Name: "Schadennummer des Vermittlers", Pos: 76, Len: 20},           // 76-95 text
				{Name: "A, F, B", Pos: 96, Len: 1, Table: "3400/2/16"},              // 96 text, values in table 3400/2/16
				// Supplement T2 at position 97 (release 2005): decimals set to 3: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Anteil in %", Pos: 97, Len: 5, Kind: Numeric, Decimals: 3},                                     // 97-101 number, 3 decimals
				{Name: "Schadendatum", Pos: 102, Len: 8, Kind: Date},                                                   // 102-109 date DDMMYYYY, unknown parts as 00
				{Name: "Schadenmeldedatum", Pos: 110, Len: 8, Kind: Date},                                              // 110-117 date DDMMYYYY, unknown parts as 00
				{Name: "Risiko-Beginn-Datum/Zeichnungsjahr", Pos: 118, Len: 8, Kind: Date},                             // 118-125 date DDMMYYYY, unknown parts as 00
				{Name: "Schadensparte", Pos: 126, Len: 3, Kind: Numeric, Table: "abrechnung-anlage-1"},                 // 126-128 number, no decimals, values in table abrechnung-anlage-1
				{Name: "Schadenursache", Pos: 129, Len: 3},                                                             // 129-131 text
				{Name: "Regulierungsart", Pos: 132, Len: 1, Table: "3500/1/21"},                                        // 132 text, values in table 3500/1/21
				{Name: "Zahlungsempfänger", Pos: 133, Len: 2, Table: "3500/1/22"},                                      // 133-134 text, values in table 3500/1/22
				{Name: "Währungsschlüssel", Pos: 135, Len: 3, Table: "abrechnung-anlage-3"},                            // 135-137 text, values in table abrechnung-anlage-3
				{Name: "Zahlungsart / Zahlungsgrund", Pos: 138, Len: 2, Table: "abrechnung-anlage-65"},                 // 138-139 text, values in table abrechnung-anlage-65
				{Name: "Betrag in Währungseinheiten gemäß Zahlungsart", Pos: 140, Len: 13, Kind: Numeric, Decimals: 2}, // 140-152 number, 2 decimals
				{Name: "Vorzeichen", Pos: 153, Len: 1, Table: "3400/1/21"},                                             // 153 text, values in table 3400/1/21
				// Supplement T2 at position 154 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Schadenbearbeitungskosten in Währungseinheiten", Pos: 154, Len: 13, Kind: Numeric, Decimals: 2}, // 154-166 number, 2 decimals
				{Name: "Vorzeichen", Pos: 167, Len: 1, Table: "3400/1/21"},                                              // 167 text, values in table 3400/1/21
				{Name: "Selbstbehalt", Pos: 168, Len: 1, Table: "3100/1/23"},                                            // 168 text, values in table 3100/1/23
				{Name: "Franchisenbetrag in Währungseinheiten", Pos: 169, Len: 13, Kind: Numeric, Decimals: 2},          // 169-181 number, 2 decimals
				{Name: "Vorzeichen", Pos: 182, Len: 1, Table: "3400/1/21"},                                              // 182 text, values in table 3400/1/21
				{Name: "Teilungsabkommen", Pos: 183, Len: 1, Table: "3500/1/32"},                                        // 183 text, values in table 3500/1/32
				{Name: "Erledigter Schaden", Pos: 184, Len: 1, Table: "3500/1/33"},                                      // 184 text, values in table 3500/1/33
				{Name: "Sachverständiger", Pos: 185, Len: 1, Table: "3100/1/23"},                                        // 185 text, values in table 3100/1/23
				{Name: "Mehrzweckfeld", Pos: 186, Len: 30},                                                              // 186-215 text
				{Name: "Risikoinformationen", Pos: 216, Len: 20},                                                        // 216-235 text
				{Name: "Neuanlage", Pos: 236, Len: 1, Table: "3500/1/37"},                                               // 236 text, values in table 3500/1/37
				{Name: "Ordnungsbegriff", Pos: 237, Len: 17},                                                            // 237-253 text
				{Name: "Leerstellen", Pos: 254, Len: 2, Filler: true},                                                   // 254-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                   // 256 number, no decimals
			},
		},
		// Record type 3500, part 2, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3500.htm
		{
			RecordType: "3500", Part: "2", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3500.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "abrechnung-anlage-1"},       // 11-13 number, no decimals, values in table abrechnung-anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                             // 33-42 text
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 43, Len: 17},                   // 43-59 text
				{Name: "Name Versicherungsnehmer", Pos: 60, Len: 30},                                 // 60-89 text
				{Name: "Sollstellungsreferenznummer Versicherer", Pos: 90, Len: 17},                  // 90-106 text
				{Name: "Sollstellungsreferenznummer Vermittler", Pos: 107, Len: 17},                  // 107-123 text
				{Name: "Versichertes Risiko", Pos: 124, Len: 30},                                     // 124-153 text
				{Name: "Retouren- / Meldungsgrund", Pos: 154, Len: 2, Table: "abrechnung-anlage-68"}, // 154-155 text, values in table abrechnung-anlage-68
				{Name: "Posten-Kennzeichnung", Pos: 156, Len: 1, Kind: Numeric, Table: "3400/2/20"},  // 156 number, no decimals, values in table 3400/2/20
				{Name: "Leerstellen", Pos: 157, Len: 99, Filler: true},                               // 157-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                // 256 number, no decimals
			},
		},
	}
}

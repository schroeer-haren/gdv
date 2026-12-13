// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts3550 returns the layouts of 3550 (a record type, with its line of business if the record type did not fit one file).
func layouts3550() []LayoutData {
	return []LayoutData{
		// Record type 3550, part 1, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3550.htm
		{
			RecordType: "3550", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3550.htm",
			Discriminators: []Discriminator{
				{Pos: 66, Values: []string{"1"}, Weak: true},
			},
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                 // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                              // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                 // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "abrechnung-anlage-1"},   // 11-13 number, no decimals, values in table abrechnung-anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                            // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                         // 33-42 text
				{Name: "Schadennummer des VU", Pos: 43, Len: 20},                                 // 43-62 text
				{Name: "Lfd. Nummer des Bearbeitungs vorganges", Pos: 63, Len: 3, Kind: Numeric}, // 63-65 number, no decimals
				// Supplement T1 at position 66 (release 2005): the page describes it as a repetition or constant ("1"); used as a weak discriminator to tell parts apart. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Satznummer", Pos: 66, Len: 1, Kind: Numeric},                                             // 66 number, no decimals
				{Name: "Art der Vermittlernummer", Pos: 67, Len: 1, Table: "3550/1/11"},                          // 67 text, values in table 3550/1/11
				{Name: "Vermittlernummer", Pos: 68, Len: 17},                                                     // 68-84 text
				{Name: "Versicherungsscheinnummer des Vermittlers", Pos: 85, Len: 17},                            // 85-101 text
				{Name: "Schadennummer des Vermittlers", Pos: 102, Len: 20},                                       // 102-121 text
				{Name: "Lfd. Nummer der Deklaration", Pos: 122, Len: 8, Kind: Numeric},                           // 122-129 number, no decimals
				{Name: "Zeichnungsjahr", Pos: 130, Len: 4, Kind: Numeric},                                        // 130-133 number, no decimals
				{Name: "Risiko- / Transportbeginndatum", Pos: 134, Len: 8, Kind: Date},                           // 134-141 date DDMMYYYY, unknown parts as 00
				{Name: "Schadendatum", Pos: 142, Len: 8, Kind: Date},                                             // 142-149 date DDMMYYYY, unknown parts as 00
				{Name: "Schadenmeldedatum", Pos: 150, Len: 8, Kind: Date},                                        // 150-157 date DDMMYYYY, unknown parts as 00
				{Name: "Schadensparte", Pos: 158, Len: 3},                                                        // 158-160 text
				{Name: "Schadenursache", Pos: 161, Len: 3},                                                       // 161-163 text
				{Name: "Währungsschlüssel", Pos: 164, Len: 3, Table: "abrechnung-anlage-3"},                      // 164-166 text, values in table abrechnung-anlage-3
				{Name: "Schadenbetrag 100% in Währungseinheiten", Pos: 167, Len: 11, Kind: Numeric, Decimals: 2}, // 167-177 number, 2 decimals
				{Name: "Vorzeichen", Pos: 178, Len: 1, Table: "3400/1/21"},                                       // 178 text, values in table 3400/1/21
				{Name: "Leistungsart", Pos: 179, Len: 2, Kind: Numeric, Table: "abrechnung-anlage-59"},           // 179-180 number, no decimals, values in table abrechnung-anlage-59
				{Name: "A, F, B", Pos: 181, Len: 1, Table: "3400/2/16"},                                          // 181 text, values in table 3400/2/16
				// Supplement T2 at position 182 (release 2005): decimals set to 3: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Anteil in %", Pos: 182, Len: 6, Kind: Numeric, Decimals: 3},                                    // 182-187 number, 3 decimals
				{Name: "anteiliger Schadenbetrag in Währungseinheiten", Pos: 188, Len: 11, Kind: Numeric, Decimals: 2}, // 188-198 number, 2 decimals
				{Name: "Vorzeichen", Pos: 199, Len: 1, Table: "3400/1/21"},                                             // 199 text, values in table 3400/1/21
				{Name: "Schadenbeschreibung", Pos: 200, Len: 30},                                                       // 200-229 text
				{Name: "Risikoinformation", Pos: 230, Len: 20},                                                         // 230-249 text
				{Name: "Schadenerledigung", Pos: 250, Len: 1, Table: "3100/1/23"},                                      // 250 text, values in table 3100/1/23
				{Name: "Leerstellen", Pos: 251, Len: 5, Filler: true},                                                  // 251-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                  // 256 number, no decimals
			},
		},
		// Record type 3550, part 2, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3550.htm
		{
			RecordType: "3550", Part: "2", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3550.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                     // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                  // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "abrechnung-anlage-1"},       // 11-13 number, no decimals, values in table abrechnung-anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                               // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                             // 33-42 text
				{Name: "Ordnungsbegriff", Pos: 43, Len: 17},                                          // 43-59 text
				{Name: "Personen-/Kundennummer des Vermittlers", Pos: 60, Len: 17},                   // 60-76 text
				{Name: "Name Versicherungsnehmer", Pos: 77, Len: 30},                                 // 77-106 text
				{Name: "Sollstellungsreferenznummer Versicherer", Pos: 107, Len: 17},                 // 107-123 text
				{Name: "Sollstellungsreferenznummer Vermittler", Pos: 124, Len: 17},                  // 124-140 text
				{Name: "Versichertes Risiko", Pos: 141, Len: 30},                                     // 141-170 text
				{Name: "Retouren- / Meldungsgrund", Pos: 171, Len: 2, Table: "abrechnung-anlage-68"}, // 171-172 text, values in table abrechnung-anlage-68
				{Name: "Posten-Kennzeichnung", Pos: 173, Len: 1, Kind: Numeric, Table: "3400/2/20"},  // 173 number, no decimals, values in table 3400/2/20
				{Name: "Mehrzweckfeld", Pos: 174, Len: 30},                                           // 174-203 text
				{Name: "Leerstellen", Pos: 204, Len: 52, Filler: true},                               // 204-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                // 256 number, no decimals
			},
		},
	}
}

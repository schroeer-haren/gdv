// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts3010 returns the layouts of 3010 (a record type, with its line of business if the record type did not fit one file).
func layouts3010() []LayoutData {
	return []LayoutData{
		// Record type 3010, part 1, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3010.htm
		{
			RecordType: "3010", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3010.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "abrechnung-anlage-1"},         // 11-13 number, no decimals, values in table abrechnung-anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                               // 33-42 text
				{Name: "Geschäftsfeld", Pos: 43, Len: 2, Kind: Numeric, Table: "abrechnung-anlage-78"}, // 43-44 number, no decimals, values in table abrechnung-anlage-78
				{Name: "Adress-Kennzeichen", Pos: 45, Len: 2, Table: "abrechnung-anlage-7"},            // 45-46 text, values in table abrechnung-anlage-7
				{Name: "Anredeschlüssel", Pos: 47, Len: 1, Table: "3010/1/10"},                         // 47 text, values in table 3010/1/10
				{Name: "Name 1", Pos: 48, Len: 30},                                                     // 48-77 text
				{Name: "Name 2", Pos: 78, Len: 30},                                                     // 78-107 text
				{Name: "Name 3", Pos: 108, Len: 30},                                                    // 108-137 text
				{Name: "Titel", Pos: 138, Len: 20},                                                     // 138-157 text
				{Name: "Länderkennzeichen", Pos: 158, Len: 3, Table: "abrechnung-anlage-63"},           // 158-160 text, values in table abrechnung-anlage-63
				{Name: "Postleitzahl", Pos: 161, Len: 6},                                               // 161-166 text
				{Name: "Ort", Pos: 167, Len: 25},                                                       // 167-191 text
				{Name: "Straße", Pos: 192, Len: 30},                                                    // 192-221 text
				{Name: "Postfach", Pos: 222, Len: 8},                                                   // 222-229 text
				{Name: "Postleitzahl Postfach", Pos: 230, Len: 6},                                      // 230-235 text
				{Name: "Ort Postfach", Pos: 236, Len: 20},                                              // 236-255 text
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                  // 256 number, no decimals
			},
		},
		// Record type 3010, part 2, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3010.htm
		{
			RecordType: "3010", Part: "2", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3010.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "abrechnung-anlage-1"}, // 11-13 number, no decimals, values in table abrechnung-anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                       // 33-42 text
				{Name: "Kommunikationstyp 1", Pos: 43, Len: 2, Table: "abrechnung-anlage-76"},  // 43-44 text, values in table abrechnung-anlage-76
				{Name: "Kommunikationsnummer 1", Pos: 45, Len: 20},                             // 45-64 text
				{Name: "Kommunikationstyp 2", Pos: 65, Len: 2, Table: "abrechnung-anlage-76"},  // 65-66 text, values in table abrechnung-anlage-76
				{Name: "Kommunikationsnummer 2", Pos: 67, Len: 20},                             // 67-86 text
				{Name: "Kommunikationstyp 3", Pos: 87, Len: 2, Table: "abrechnung-anlage-76"},  // 87-88 text, values in table abrechnung-anlage-76
				{Name: "Kommunikationsnummer 3", Pos: 89, Len: 20},                             // 89-108 text
				{Name: "Kommunikationstyp 4", Pos: 109, Len: 2, Table: "abrechnung-anlage-76"}, // 109-110 text, values in table abrechnung-anlage-76
				{Name: "Kommunikationsnummer 4", Pos: 111, Len: 20},                            // 111-130 text
				{Name: "Kommunikationstyp 5", Pos: 131, Len: 2, Table: "abrechnung-anlage-76"}, // 131-132 text, values in table abrechnung-anlage-76
				{Name: "Kommunikationsnummer 5", Pos: 133, Len: 60},                            // 133-192 text
				{Name: "Kommunikationstyp 6", Pos: 193, Len: 2, Table: "abrechnung-anlage-76"}, // 193-194 text, values in table abrechnung-anlage-76
				{Name: "Kommunikationsnummer 6", Pos: 195, Len: 60},                            // 195-254 text
				{Name: "Leerstellen", Pos: 255, Len: 1, Filler: true},                          // 255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                          // 256 number, no decimals
			},
		},
		// Record type 3010, part 3, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3010.htm
		{
			RecordType: "3010", Part: "3", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3010.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "abrechnung-anlage-1"},        // 11-13 number, no decimals, values in table abrechnung-anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                              // 33-42 text
				{Name: "Gültig ab", Pos: 43, Len: 8, Kind: Date},                                      // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "Gültig bis", Pos: 51, Len: 8, Kind: Date},                                     // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "Information Zahlungsweg", Pos: 59, Len: 1, Kind: Numeric, Table: "3010/3/10"}, // 59 number, no decimals, values in table 3010/3/10
				{Name: "Name des Kreditinstituts", Pos: 60, Len: 30},                                  // 60-89 text
				{Name: "Kontonummer", Pos: 90, Len: 12},                                               // 90-101 text
				{Name: "Bankleitzahl", Pos: 102, Len: 8},                                              // 102-109 text
				{Name: "Kontoinhaber", Pos: 110, Len: 30},                                             // 110-139 text
				{Name: "Leerstellen", Pos: 140, Len: 116, Filler: true},                               // 140-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                 // 256 number, no decimals
			},
		},
	}
}

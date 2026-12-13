// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts3355 returns the layouts of 3355 (a record type, with its line of business if the record type did not fit one file).
func layouts3355() []LayoutData {
	return []LayoutData{
		// Record type 3355, part 1, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3355.htm
		{
			RecordType: "3355", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3355.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "abrechnung-anlage-1"}, // 11-13 number, no decimals, values in table abrechnung-anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                       // 33-42 text
				{Name: "Kennzeichen", Pos: 43, Len: 2, Kind: Numeric, Table: "3355/1/8"},       // 43-44 number, no decimals, values in table 3355/1/8
				{Name: "Name 1 - Ansprechpartner", Pos: 45, Len: 30},                           // 45-74 text
				{Name: "Name 2 - Ansprechpartner", Pos: 75, Len: 30},                           // 75-104 text
				{Name: "Kommunikationstyp 1", Pos: 105, Len: 2, Table: "abrechnung-anlage-76"}, // 105-106 text, values in table abrechnung-anlage-76
				{Name: "Kommunikationsnummer 1", Pos: 107, Len: 20},                            // 107-126 text
				{Name: "Kommunikationstyp 2", Pos: 127, Len: 2, Table: "abrechnung-anlage-76"}, // 127-128 text, values in table abrechnung-anlage-76
				{Name: "Kommunikationsnummer 2", Pos: 129, Len: 20},                            // 129-148 text
				{Name: "Kommunikationstyp 3", Pos: 149, Len: 2, Table: "abrechnung-anlage-76"}, // 149-150 text, values in table abrechnung-anlage-76
				{Name: "Kommunikationsnummer 3", Pos: 151, Len: 20},                            // 151-170 text
				{Name: "Leerstellen", Pos: 171, Len: 85, Filler: true},                         // 171-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                          // 256 number, no decimals
			},
		},
		// Record type 3355, part 2, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3355.htm
		{
			RecordType: "3355", Part: "2", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3355.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "abrechnung-anlage-1"}, // 11-13 number, no decimals, values in table abrechnung-anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                       // 33-42 text
				{Name: "Kommunikationstyp 4", Pos: 43, Len: 2, Table: "abrechnung-anlage-76"},  // 43-44 text, values in table abrechnung-anlage-76
				{Name: "Kommunikationsnummer 4", Pos: 45, Len: 20},                             // 45-64 text
				{Name: "Kommunikationstyp 5", Pos: 65, Len: 2, Table: "abrechnung-anlage-76"},  // 65-66 text, values in table abrechnung-anlage-76
				{Name: "Kommunikationsnummer 5", Pos: 67, Len: 60},                             // 67-126 text
				{Name: "Leerstellen", Pos: 127, Len: 129, Filler: true},                        // 127-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                          // 256 number, no decimals
			},
		},
	}
}

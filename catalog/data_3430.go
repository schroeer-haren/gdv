// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts3430 returns the layouts of 3430 (a record type, with its line of business if the record type did not fit one file).
func layouts3430() []LayoutData {
	return []LayoutData{
		// Record type 3430, part 1, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3430.htm
		{
			RecordType: "3430", Part: "1", PartPos: NoPartNumber, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3430.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                            // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                               // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "abrechnung-anlage-1"}, // 11-13 number, no decimals, values in table abrechnung-anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                         // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                          // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                       // 33-42 text
				{Name: "Textart 1", Pos: 43, Len: 1, Table: "3430/1/8"},                        // 43 text, values in table 3430/1/8
				{Name: "Text 1", Pos: 44, Len: 50},                                             // 44-93 text
				{Name: "Textart 2", Pos: 94, Len: 1, Table: "3430/1/8"},                        // 94 text, values in table 3430/1/8
				{Name: "Text 2", Pos: 95, Len: 50},                                             // 95-144 text
				{Name: "Textart 3", Pos: 145, Len: 1, Table: "3430/1/8"},                       // 145 text, values in table 3430/1/8
				{Name: "Text 3", Pos: 146, Len: 50},                                            // 146-195 text
				{Name: "Textart 4", Pos: 196, Len: 1, Table: "3430/1/8"},                       // 196 text, values in table 3430/1/8
				{Name: "Text 4", Pos: 197, Len: 50},                                            // 197-246 text
				{Name: "Leerstellen", Pos: 247, Len: 10, Filler: true},                         // 247-256 filler, blank
			},
		},
	}
}

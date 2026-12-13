// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0202 returns the layouts of 0202 (a record type, with its line of business if the record type did not fit one file).
func layouts0202() []LayoutData {
	return []LayoutData{
		// Record type 0202, part 1, version 1.0. Described in the releases 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0202.htm
		{
			RecordType: "0202", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0202.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                   // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                   // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                             // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                              // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                           // 33-42 text
				{Name: "Einwilligung zur Datenschutzklausel liegt vor", Pos: 43, Len: 1, Table: "0052/1/18"},       // 43 text, values in table 0052/1/18
				{Name: "Einwilligung zur Entbindung von der Schweigepflicht", Pos: 44, Len: 1, Table: "0052/1/18"}, // 44 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 45, Len: 211, Filler: true},                                             // 45-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                             // 256 text
			},
		},
	}
}

// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0225 returns the layouts of 0225 (a record type, with its line of business if the record type did not fit one file).
func layouts0225() []LayoutData {
	return []LayoutData{
		// Record type 0225, part 1, line of business 010, version 1.0. Described in the releases 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0225.010.htm
		{
			RecordType: "0225", LineOfBusiness: "010", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0225.010.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                              // 33-42 text
				{Name: "Lfd. Nummer der versicherten Person (VP)", Pos: 43, Len: 17},                  // 43-59 text
				{Name: "Wagnisart", Pos: 60, Len: 1},                                                  // 60 text
				{Name: "lfd. Nr. zur Wagnisart", Pos: 61, Len: 1},                                     // 61 text
				{Name: "Art der Leistung", Pos: 62, Len: 3, Kind: Numeric, Table: "anlage-80"},        // 62-64 number, no decimals, values in table anlage-80
				{Name: "Bezeichnung der Leistung", Pos: 65, Len: 50},                                  // 65-114 text
				{Name: "Laufende Nummer zur Art der Leistung", Pos: 115, Len: 3, Kind: Numeric},       // 115-117 number, no decimals
				{Name: "Art der Auszahlung", Pos: 118, Len: 2, Kind: Numeric, Table: "0225.010/1/14"}, // 118-119 number, no decimals, values in table 0225.010/1/14
				{Name: "Leistungszahlungsweise", Pos: 120, Len: 1, Table: "0225.010/1/15"},            // 120 text, values in table 0225.010/1/15
				{Name: "Beginn der Zahlung ab Tag", Pos: 121, Len: 3, Kind: Numeric},                  // 121-123 number, no decimals
				{Name: "Leistung in WE", Pos: 124, Len: 14, Kind: Numeric, Decimals: 2},               // 124-137 number, 2 decimals
				{Name: "In Leistung", Pos: 138, Len: 1, Table: "0052/1/18"},                           // 138 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 139, Len: 117, Filler: true},                               // 139-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                // 256 text
			},
		},
	}
}

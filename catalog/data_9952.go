// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts9952 returns the layouts of 9952 (a record type, with its line of business if the record type did not fit one file).
func layouts9952() []LayoutData {
	return []LayoutData{
		// Record type 9952, part 1, version 1.1. Described in the releases 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds9952.htm
		{
			RecordType: "9952", Part: "1", PartPos: 256, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds9952.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Vorgangsnummer VU", Pos: 43, Len: 17},                       // 43-59 text
				{Name: "Vorgangsnummer VM (Vermittler)", Pos: 60, Len: 17},          // 60-76 text
				{Name: "Vorgangsnummer VU Teil 2", Pos: 77, Len: 18},                // 77-94 text
				{Name: "Vorgangsnummer VM (Vermittler) Teil 2", Pos: 95, Len: 18},   // 95-112 text
				{Name: "Leerstellen", Pos: 113, Len: 143, Filler: true},             // 113-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},               // 256 number, no decimals
			},
		},
		// Record type 9952, part 1, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2015/ds9952.htm
		{
			RecordType: "9952", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2015/ds9952.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Vorgangsnummer VU", Pos: 43, Len: 17},                       // 43-59 text
				{Name: "Vorgangsnummer VM (Vermittler)", Pos: 60, Len: 17},          // 60-76 text
				{Name: "Sollstellung-/ Buchungssnummer VU", Pos: 77, Len: 17},       // 77-93 text
				{Name: "Sollstellung-/ Buchungssnummer VM", Pos: 94, Len: 17},       // 94-110 text
				{Name: "Leerstellen", Pos: 111, Len: 145, Filler: true},             // 111-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},               // 256 number, no decimals
			},
		},
	}
}

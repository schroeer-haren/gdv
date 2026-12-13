// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0102 returns the layouts of 0102 (a record type, with its line of business if the record type did not fit one file).
func layouts0102() []LayoutData {
	return []LayoutData{
		// Record type 0102, part 1, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0102.htm
		{
			RecordType: "0102", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0102.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},              // 33-42 text
				{Name: "Lfd. Personennummer im GeVo", Pos: 43, Len: 6, Kind: Numeric}, // 43-48 number, no decimals
				{Name: "Berufsschlüssel", Pos: 49, Len: 3, Kind: Numeric},             // 49-51 number, no decimals
				{Name: "Beruf - Text (Berufliche Stellung)", Pos: 52, Len: 30},        // 52-81 text
				{Name: "Gefahrengruppe", Pos: 82, Len: 1, Table: "0102/1/11"},         // 82 text, values in table 0102/1/11
				{Name: "Tätigkeit", Pos: 83, Len: 30},                                 // 83-112 text
				{Name: "Bezug zu VN", Pos: 113, Len: 2, Table: "0102/1/13"},           // 113-114 text, values in table 0102/1/13
				{Name: "Leerstellen", Pos: 115, Len: 141, Filler: true},               // 115-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                 // 256 number, no decimals
			},
		},
	}
}

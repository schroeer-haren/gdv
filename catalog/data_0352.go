// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0352 returns the layouts of 0352 (a record type, with its line of business if the record type did not fit one file).
func layouts0352() []LayoutData {
	return []LayoutData{
		// Record type 0352, part 1, version 1.1. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0352.htm
		{
			RecordType: "0352", Part: "1", PartPos: 256, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0352.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                  // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                               // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                  // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},               // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                            // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                             // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                          // 33-42 text
				{Name: "Bausteinschlüssel", Pos: 43, Len: 20},                                     // 43-62 text
				{Name: "Bausteinbezeichnung", Pos: 63, Len: 30},                                   // 63-92 text
				{Name: "Beginn der Vorläufigen Deckung", Pos: 93, Len: 8, Kind: Date},             // 93-100 date DDMMYYYY, unknown parts as 00
				{Name: "Art der Vorläufigen Deckung", Pos: 101, Len: 1, Table: "0352/1/11"},       // 101 text, values in table 0352/1/11
				{Name: "Ablauf der Vorläufigen Deckung", Pos: 102, Len: 8, Kind: Date},            // 102-109 date DDMMYYYY, unknown parts as 00
				{Name: "Vorläufige Deckung", Pos: 110, Len: 2, Kind: Numeric, Table: "0352/1/13"}, // 110-111 number, no decimals, values in table 0352/1/13
				{Name: "Leerstellen", Pos: 112, Len: 100},                                         // 112-211 text
				{Name: "Lfd. Nummer der Person", Pos: 212, Len: 17},                               // 212-228 text
				{Name: "Lfd. Nummer Tarif", Pos: 229, Len: 3},                                     // 229-231 text
				{Name: "Wagnisart", Pos: 232, Len: 1},                                             // 232 text
				{Name: "Lfd. Nummer zur Wagnisart", Pos: 233, Len: 1},                             // 233 text
				{Name: "Referenznummer", Pos: 234, Len: 7},                                        // 234-240 text
				{Name: "Lfd. Personennummer im GeVo", Pos: 241, Len: 6, Kind: Numeric},            // 241-246 number, no decimals
				{Name: "Leerstellen", Pos: 247, Len: 5, Filler: true},                             // 247-251 filler, blank
				{Name: "Bezug zur Satzart", Pos: 252, Len: 4, Kind: Numeric},                      // 252-255 number, no decimals
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                             // 256 number, no decimals
			},
		},
		// Record type 0352, part 1, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0352.htm
		{
			RecordType: "0352", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0352.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                  // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                               // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                  // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},               // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                            // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                             // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                          // 33-42 text
				{Name: "Bausteinschlüssel", Pos: 43, Len: 20},                                     // 43-62 text
				{Name: "Bausteinbezeichnung", Pos: 63, Len: 30},                                   // 63-92 text
				{Name: "Beginn der Vorläufigen Deckung", Pos: 93, Len: 8, Kind: Date},             // 93-100 date DDMMYYYY, unknown parts as 00
				{Name: "Art der Vorläufigen Deckung", Pos: 101, Len: 1, Table: "0352/1/11"},       // 101 text, values in table 0352/1/11
				{Name: "Ablauf der Vorläufigen Deckung", Pos: 102, Len: 8, Kind: Date},            // 102-109 date DDMMYYYY, unknown parts as 00
				{Name: "Vorläufige Deckung", Pos: 110, Len: 2, Kind: Numeric, Table: "0352/1/13"}, // 110-111 number, no decimals, values in table 0352/1/13
				{Name: "Leerstellen", Pos: 112, Len: 100},                                         // 112-211 text
				{Name: "Lfd. Nummer der Person", Pos: 212, Len: 17},                               // 212-228 text
				{Name: "Lfd. Nummer Tarif", Pos: 229, Len: 3},                                     // 229-231 text
				{Name: "Wagnisart", Pos: 232, Len: 1},                                             // 232 text
				{Name: "Lfd. Nummer zur Wagnisart", Pos: 233, Len: 1},                             // 233 text
				{Name: "Referenznummer", Pos: 234, Len: 7},                                        // 234-240 text
				{Name: "Lfd. Personennummer im GeVo", Pos: 241, Len: 6, Kind: Numeric},            // 241-246 number, no decimals
				{Name: "Leerstellen", Pos: 247, Len: 5, Filler: true},                             // 247-251 filler, blank
				{Name: "Bezug zur Satzart", Pos: 252, Len: 4, Kind: Numeric},                      // 252-255 number, no decimals
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                             // 256 number, no decimals
			},
		},
	}
}

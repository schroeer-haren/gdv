// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_059 returns the layouts of 0220_059 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_059() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 059, version 2.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.059.htm
		{
			RecordType: "0220", LineOfBusiness: "059", Part: "1", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.059.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Gepäck-Beginn", Pos: 43, Len: 8, Kind: Date},                // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "Gepäck-Ausschluss", Pos: 51, Len: 8, Kind: Date},            // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "Gepäck-Änderungsdatum", Pos: 59, Len: 8, Kind: Date},        // 59-66 date DDMMYYYY, unknown parts as 00
				// Supplement S8 at position 67 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Gepäckversicherungssumme in Tausend Währungseinheiten", Pos: 67, Len: 4, Kind: Numeric, DecimalsUnstated: true},   // 67-70 number, decimal places not stated
				{Name: "Gepäck-Beitrag in Währungseinheiten", Pos: 71, Len: 8, Kind: Numeric, Decimals: 1},                                // 71-78 number, 1 decimals
				{Name: "Gültige AKB", Pos: 79, Len: 4, Kind: Numeric},                                                                     // 79-82 number, no decimals
				{Name: "Provision", Pos: 83, Len: 4, Kind: Numeric, Decimals: 2},                                                          // 83-86 number, 2 decimals
				{Name: "Kennzeichen für abweichende Provision", Pos: 87, Len: 1, Table: "0052/1/18"},                                      // 87 text, values in table 0052/1/18
				{Name: "Tarifbeitrag 100 % für Kraftfahrt-Gepäckvers. in Währungseinheiten", Pos: 88, Len: 8, Kind: Numeric, Decimals: 1}, // 88-95 number, 1 decimals
				{Name: "Referenznummer", Pos: 96, Len: 7},                                                                                 // 96-102 text
				{Name: "Lfd. Nummer", Pos: 103, Len: 4},                                                                                   // 103-106 text
				{Name: "Tarif", Pos: 107, Len: 10},                                                                                        // 107-116 text
				{Name: "Personennummer / lfd. Nummer", Pos: 117, Len: 17},                                                                 // 117-133 text
				{Name: "Leerstellen", Pos: 134, Len: 122, Filler: true},                                                                   // 134-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                                                     // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 059, version 2.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.059.htm
		{
			RecordType: "0220", LineOfBusiness: "059", Part: "2", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.059.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Produktkennung", Pos: 43, Len: 20},                          // 43-62 text
				{Name: "Versicherte Gefahren", Pos: 63, Len: 30},                    // 63-92 text
				{Name: "Geltungsbereich", Pos: 93, Len: 30},                         // 93-122 text
				{Name: "Geltungsbereicheinschränkung", Pos: 123, Len: 30},           // 123-152 text
				{Name: "Leerstellen", Pos: 153, Len: 103, Filler: true},             // 153-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                              // 256 text
			},
		},
	}
}

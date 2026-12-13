// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0280 returns the layouts of 0280 (a record type, with its line of business if the record type did not fit one file).
func layouts0280() []LayoutData {
	return []LayoutData{
		// Record type 0280, part 1, line of business 550, version 1.2. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0280.550.htm
		{
			RecordType: "0280", LineOfBusiness: "550", Part: "1", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0280.550.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                     // 1-4 number, no decimals
				{Name: "KAG-Nummer", Pos: 5, Len: 5},                                                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                                                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                             // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                                 // 43 number, no decimals
				{Name: "Programm / Variante", Pos: 44, Len: 20},                                                      // 44-63 text
				{Name: "Gruppierungskennzeichen", Pos: 64, Len: 4, Kind: Numeric},                                    // 64-67 number, no decimals
				{Name: "Depotnummer", Pos: 68, Len: 17},                                                              // 68-84 text
				{Name: "Fondskennung", Pos: 85, Len: 10},                                                             // 85-94 text
				{Name: "Wertpapier-Kennnummer", Pos: 95, Len: 8},                                                     // 95-102 text
				{Name: "Valuta", Pos: 103, Len: 8, Kind: Date},                                                       // 103-110 date DDMMYYYY, unknown parts as 00
				{Name: "Referenznummer", Pos: 111, Len: 17},                                                          // 111-127 text
				{Name: "Provisionsbetrag", Pos: 128, Len: 12, Kind: Numeric, Decimals: 2},                            // 128-139 number, 2 decimals
				{Name: "Vorzeichen", Pos: 140, Len: 1, Table: "0210.580/1/24"},                                       // 140 text, values in table 0210.580/1/24
				{Name: "Währungsschlüssel", Pos: 141, Len: 3, Table: "anlage-3"},                                     // 141-143 text, values in table anlage-3
				{Name: "Provisionsbetrag in Währung des Vermittlers", Pos: 144, Len: 12, Kind: Numeric, Decimals: 2}, // 144-155 number, 2 decimals
				{Name: "Vorzeichen", Pos: 156, Len: 1, Table: "0210.580/1/24"},                                       // 156 text, values in table 0210.580/1/24
				{Name: "Währungsschlüssel", Pos: 157, Len: 3, Table: "anlage-3"},                                     // 157-159 text, values in table anlage-3
				{Name: "Provisionssatz", Pos: 160, Len: 5, Kind: Numeric, Decimals: 3},                               // 160-164 number, 3 decimals
				{Name: "Provisionsschlüssel", Pos: 165, Len: 4, Table: "anlage-69"},                                  // 165-168 text, values in table anlage-69
				{Name: "Mehrzweckfeld", Pos: 169, Len: 30},                                                           // 169-198 text
				{Name: "ISIN-Nr.", Pos: 199, Len: 12},                                                                // 199-210 text
				{Name: "Leerstellen", Pos: 211, Len: 46, Filler: true},                                               // 211-256 filler, blank
			},
		},
	}
}

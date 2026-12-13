// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_550 returns the layouts of 0220_550 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_550() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 550, version 1.2. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.550.htm
		{
			RecordType: "0220", LineOfBusiness: "550", Part: "1", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.550.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                          // 1-4 number, no decimals
				{Name: "KAG-Nummer", Pos: 5, Len: 5},                                                      // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                  // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                      // 43 number, no decimals
				{Name: "Programm / Variante", Pos: 44, Len: 20},                                           // 44-63 text
				{Name: "Gruppierungskennzeichen", Pos: 64, Len: 4, Kind: Numeric},                         // 64-67 number, no decimals
				{Name: "Depotnummer", Pos: 68, Len: 17},                                                   // 68-84 text
				{Name: "Fondskennung", Pos: 85, Len: 10},                                                  // 85-94 text
				{Name: "Wertpapierkennnummer", Pos: 95, Len: 8},                                           // 95-102 text
				{Name: "Fondsname", Pos: 103, Len: 30},                                                    // 103-132 text
				{Name: "Stichtag", Pos: 133, Len: 8, Kind: Date},                                          // 133-140 date DDMMYYYY, unknown parts as 00
				{Name: "Anteile", Pos: 141, Len: 14, Kind: Numeric, Decimals: 4},                          // 141-154 number, 4 decimals
				{Name: "Bewertung in Währung Zahlung", Pos: 155, Len: 12, Kind: Numeric, Decimals: 2},     // 155-166 number, 2 decimals
				{Name: "Währungsschlüssel der Bewertung Zahlung", Pos: 167, Len: 3, Table: "anlage-3"},    // 167-169 text, values in table anlage-3
				{Name: "Bewertung in Währung Vermittler", Pos: 170, Len: 12, Kind: Numeric, Decimals: 2},  // 170-181 number, 2 decimals
				{Name: "Währungsschlüssel der Bewertung Vermittler", Pos: 182, Len: 3, Table: "anlage-3"}, // 182-184 text, values in table anlage-3
				{Name: "Überlauf Indikator", Pos: 185, Len: 1, Table: "0052/1/18"},                        // 185 text, values in table 0052/1/18
				{Name: "Überlaufbetrag", Pos: 186, Len: 12, Kind: Numeric, Decimals: 2},                   // 186-197 number, 2 decimals
				{Name: "Währungsschlüssel Überlaufbetrag", Pos: 198, Len: 3, Table: "anlage-3"},           // 198-200 text, values in table anlage-3
				{Name: "Änderungsgrund", Pos: 201, Len: 2, Table: "anlage-6"},                             // 201-202 text, values in table anlage-6
				{Name: "Änderungsdatum", Pos: 203, Len: 8, Kind: Date},                                    // 203-210 date DDMMYYYY, unknown parts as 00
				{Name: "Sparrate", Pos: 211, Len: 12, Kind: Numeric, Decimals: 2},                         // 211-222 number, 2 decimals
				{Name: "Währungsschlüssel Sparrate", Pos: 223, Len: 3, Table: "anlage-3"},                 // 223-225 text, values in table anlage-3
				{Name: "ISIN-Nr.", Pos: 226, Len: 12},                                                     // 226-237 text
				{Name: "Leerstellen", Pos: 238, Len: 19, Filler: true},                                    // 238-256 filler, blank
			},
		},
	}
}

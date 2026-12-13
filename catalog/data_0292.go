// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0292 returns the layouts of 0292 (a record type, with its line of business if the record type did not fit one file).
func layouts0292() []LayoutData {
	return []LayoutData{
		// Record type 0292, part 1, line of business 550, version 1.2. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0292.550.htm
		{
			RecordType: "0292", LineOfBusiness: "550", Part: "1", PartPos: 43, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0292.550.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                          // 1-4 number, no decimals
				{Name: "KAG-Nummer der absendenden Gesellschaft", Pos: 5, Len: 5},         // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                          // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},       // 11-13 number, no decimals, values in table anlage-1
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                     // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                  // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                      // 43 number, no decimals
				{Name: "Nummer der Kapitalanlagegesellschaft", Pos: 44, Len: 5},           // 44-48 text
				{Name: "Fondskennung", Pos: 49, Len: 10},                                  // 49-58 text
				{Name: "Wertpapier-Kennnummer", Pos: 59, Len: 8},                          // 59-66 text
				{Name: "Fondsname", Pos: 67, Len: 30},                                     // 67-96 text
				{Name: "Ausschüttungstermin", Pos: 97, Len: 4, Kind: Numeric},             // 97-100 number, no decimals
				{Name: "Fonds Art Globalschlüssel", Pos: 101, Len: 2, Table: "anlage-70"}, // 101-102 text, values in table anlage-70
				{Name: "Fonds Art Schlüssel", Pos: 103, Len: 2, Table: "anlage-70"},       // 103-104 text, values in table anlage-70
				{Name: "Fonds Art Global", Pos: 105, Len: 30},                             // 105-134 text
				{Name: "Fonds Art", Pos: 135, Len: 30},                                    // 135-164 text
				{Name: "Steuer-Termin", Pos: 165, Len: 4, Kind: Numeric},                  // 165-168 number, no decimals
				{Name: "Thesaur", Pos: 169, Len: 1, Table: "0052/1/18"},                   // 169 text, values in table 0052/1/18
				{Name: "Währungsschlüssel", Pos: 170, Len: 3, Table: "anlage-3"},          // 170-172 text, values in table anlage-3
				{Name: "Laufzeit Ende", Pos: 173, Len: 8, Kind: Date},                     // 173-180 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsgrund", Pos: 181, Len: 2, Table: "anlage-6"},             // 181-182 text, values in table anlage-6
				{Name: "Änderungsdatum", Pos: 183, Len: 8, Kind: Date},                    // 183-190 date DDMMYYYY, unknown parts as 00
				{Name: "ISIN-Nr.", Pos: 191, Len: 12},                                     // 191-202 text
				{Name: "Leerstellen", Pos: 203, Len: 54, Filler: true},                    // 203-256 filler, blank
			},
		},
	}
}

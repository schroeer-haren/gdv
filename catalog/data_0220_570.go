// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_570 returns the layouts of 0220_570 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_570() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 570, version 1.0. Described in the releases 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.570.htm
		{
			RecordType: "0220", LineOfBusiness: "570", Part: "1", PartPos: 43, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.570.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                // 1-4 number, no decimals
				{Name: "Unternehmens-Nummer", Pos: 5, Len: 5},                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},             // 11-13 number, no decimals, values in table anlage-1
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                                      // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                        // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                            // 43 number, no decimals
				{Name: "Währungsschlüssel", Pos: 44, Len: 3, Table: "anlage-3"},                 // 44-46 text, values in table anlage-3
				{Name: "Zins- und Tilgungsrate", Pos: 47, Len: 14, Kind: Numeric, Decimals: 2},  // 47-60 number, 2 decimals
				{Name: "Tilgungsdynamik", Pos: 61, Len: 1, Table: "0052/1/18"},                  // 61 text, values in table 0052/1/18
				{Name: "Feste Tilgungsdynamik", Pos: 62, Len: 14, Kind: Numeric, Decimals: 2},   // 62-75 number, 2 decimals
				{Name: "Risikolebensversicherung", Pos: 76, Len: 1, Table: "0052/1/18"},         // 76 text, values in table 0052/1/18
				{Name: "Lebensversicherung abgetreten", Pos: 77, Len: 1, Table: "0052/1/18"},    // 77 text, values in table 0052/1/18
				{Name: "Darlehensgebühr", Pos: 78, Len: 6, Kind: Numeric, Decimals: 3},          // 78-83 number, 3 decimals
				{Name: "Restdarlehen", Pos: 84, Len: 14, Kind: Numeric, Decimals: 2},            // 84-97 number, 2 decimals
				{Name: "Beginn Tilgungsstrecke", Pos: 98, Len: 8, Kind: Date},                   // 98-105 date DDMMYYYY, unknown parts as 00
				{Name: "Betrag Tilgungsstrecke", Pos: 106, Len: 14, Kind: Numeric, Decimals: 2}, // 106-119 number, 2 decimals
				{Name: "Grundpfandrechtliche Abtretung", Pos: 120, Len: 1, Table: "0052/1/18"},  // 120 text, values in table 0052/1/18
				{Name: "Rückstand", Pos: 121, Len: 14, Kind: Numeric, Decimals: 2},              // 121-134 number, 2 decimals
				{Name: "Mahnung / Kündigung", Pos: 135, Len: 30},                                // 135-164 text
				{Name: "Mahnstufe", Pos: 165, Len: 1, Table: "0220.570/1/22"},                   // 165 text, values in table 0220.570/1/22
				{Name: "Bereitstellungsdatum", Pos: 166, Len: 8, Kind: Date},                    // 166-173 date DDMMYYYY, unknown parts as 00
				{Name: "Risiko-LV-Nummer", Pos: 174, Len: 17},                                   // 174-190 text
				{Name: "Leerstellen", Pos: 191, Len: 66, Filler: true},                          // 191-256 filler, blank
			},
		},
		// Record type 0220, part 2, line of business 570, version 1.0. Described in the releases 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.570.htm
		{
			RecordType: "0220", LineOfBusiness: "570", Part: "2", PartPos: 43, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.570.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                     // 1-4 number, no decimals
				{Name: "Unternehmens-Nummer", Pos: 5, Len: 5},                                        // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                     // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                  // 11-13 number, no decimals, values in table anlage-1
				{Name: "Vertragsnummer", Pos: 14, Len: 17},                                           // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                             // 33-42 text
				{Name: "Satznummer", Pos: 43, Len: 1, Kind: Numeric},                                 // 43 number, no decimals
				{Name: "Nominalzins", Pos: 44, Len: 5, Kind: Numeric, Decimals: 3},                   // 44-48 number, 3 decimals
				{Name: "Zinszuschlag", Pos: 49, Len: 5, Kind: Numeric, Decimals: 3},                  // 49-53 number, 3 decimals
				{Name: "Disagio", Pos: 54, Len: 5, Kind: Numeric, Decimals: 3},                       // 54-58 number, 3 decimals
				{Name: "Effektivzins", Pos: 59, Len: 5, Kind: Numeric, Decimals: 3},                  // 59-63 number, 3 decimals
				{Name: "Zinsen fest bis", Pos: 64, Len: 8, Kind: Date},                               // 64-71 date DDMMYYYY, unknown parts as 00
				{Name: "Tilgungsart", Pos: 72, Len: 10},                                              // 72-81 text
				{Name: "Zinsrhythmus", Pos: 82, Len: 1, Kind: Numeric, Table: "0220.570/2/15"},       // 82 number, no decimals, values in table 0220.570/2/15
				{Name: "Zinsfälligkeit", Pos: 83, Len: 1, Kind: Numeric, Table: "0220.570/2/16"},     // 83 number, no decimals, values in table 0220.570/2/16
				{Name: "Tilgungsrhythmus", Pos: 84, Len: 1, Kind: Numeric, Table: "0220.570/2/15"},   // 84 number, no decimals, values in table 0220.570/2/15
				{Name: "Tilgungsfälligkeit", Pos: 85, Len: 1, Kind: Numeric, Table: "0220.570/2/16"}, // 85 number, no decimals, values in table 0220.570/2/16
				{Name: "Tilgungsbeginn", Pos: 86, Len: 8, Kind: Date},                                // 86-93 date DDMMYYYY, unknown parts as 00
				{Name: "Sondertilgung", Pos: 94, Len: 14, Kind: Numeric, Decimals: 2},                // 94-107 number, 2 decimals
				{Name: "Bereitstellungszins", Pos: 108, Len: 5, Kind: Numeric, Decimals: 3},          // 108-112 number, 3 decimals
				{Name: "Bereitstellungszins ab", Pos: 113, Len: 8, Kind: Date},                       // 113-120 date DDMMYYYY, unknown parts as 00
				{Name: "Saldo", Pos: 121, Len: 14, Kind: Numeric, Decimals: 2},                       // 121-134 number, 2 decimals
				{Name: "Vorzeichen", Pos: 135, Len: 1, Table: "0210.580/1/24"},                       // 135 text, values in table 0210.580/1/24
				{Name: "Saldo", Pos: 136, Len: 14, Kind: Numeric, Decimals: 2},                       // 136-149 number, 2 decimals
				{Name: "Vorzeichen", Pos: 150, Len: 1, Table: "0210.580/1/24"},                       // 150 text, values in table 0210.580/1/24
				{Name: "Saldo", Pos: 151, Len: 14, Kind: Numeric, Decimals: 2},                       // 151-164 number, 2 decimals
				{Name: "Vorzeichen", Pos: 165, Len: 1, Table: "0210.580/1/24"},                       // 165 text, values in table 0210.580/1/24
				{Name: "Betrag", Pos: 166, Len: 14, Kind: Numeric, Decimals: 2},                      // 166-179 number, 2 decimals
				{Name: "Vorzeichen", Pos: 180, Len: 1, Table: "0210.580/1/24"},                       // 180 text, values in table 0210.580/1/24
				{Name: "Saldo", Pos: 181, Len: 14, Kind: Numeric, Decimals: 2},                       // 181-194 number, 2 decimals
				{Name: "Vorzeichen", Pos: 195, Len: 1, Table: "0210.580/1/24"},                       // 195 text, values in table 0210.580/1/24
				{Name: "Überzahlung", Pos: 196, Len: 14, Kind: Numeric, Decimals: 2},                 // 196-209 number, 2 decimals
				{Name: "Leerstellen", Pos: 210, Len: 47, Filler: true},                               // 210-256 filler, blank
			},
		},
	}
}

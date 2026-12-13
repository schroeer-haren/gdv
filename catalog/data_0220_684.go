// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_684 returns the layouts of 0220_684 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_684() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 684, version 1.0. Described in the releases 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.684.htm
		{
			RecordType: "0220", LineOfBusiness: "684", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.684.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                               // 33-42 text
				{Name: "Laufende Nummer des versicherten Tieres", Pos: 43, Len: 4, Kind: Numeric},                      // 43-46 number, no decimals
				{Name: "Einschlussdatum", Pos: 47, Len: 8, Kind: Date},                                                 // 47-54 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschlussdatum", Pos: 55, Len: 8, Kind: Date},                                                 // 55-62 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 63, Len: 8, Kind: Date},                                                  // 63-70 date DDMMYYYY, unknown parts as 00
				{Name: "Tierart", Pos: 71, Len: 2, Kind: Numeric, Table: "0220.684/1/12"},                              // 71-72 number, no decimals, values in table 0220.684/1/12
				{Name: "Tierart (Sonstige)", Pos: 73, Len: 20},                                                         // 73-92 text
				{Name: "Anzahl der versicherten Tiere ohne Namensangabe (Tiergruppe)", Pos: 93, Len: 6, Kind: Numeric}, // 93-98 number, no decimals
				{Name: "Risiko Ort", Pos: 99, Len: 25},                                                                 // 99-123 text
				{Name: "Risiko Postleitzahl", Pos: 124, Len: 6},                                                        // 124-129 text
				{Name: "Risiko Straße", Pos: 130, Len: 30},                                                             // 130-159 text
				{Name: "Risiko Länderkennzeichen", Pos: 160, Len: 3, Table: "anlage-63"},                               // 160-162 text, values in table anlage-63
				{Name: "Auslandsdeckung", Pos: 163, Len: 1, Table: "0052/1/18"},                                        // 163 text, values in table 0052/1/18
				{Name: "Wartezeit", Pos: 164, Len: 8, Kind: Date},                                                      // 164-171 date DDMMYYYY, unknown parts as 00
				{Name: "Name des Tieres", Pos: 172, Len: 30},                                                           // 172-201 text
				{Name: "Geburtsdatum des Tieres", Pos: 202, Len: 8, Kind: Date},                                        // 202-209 date DDMMYYYY, unknown parts as 00
				{Name: "Leerstellen", Pos: 210, Len: 46, Filler: true},                                                 // 210-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                                 // 256 text
			},
		},
		// Record type 0220, part 2, line of business 684, version 1.0. Described in the releases 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.684.htm
		{
			RecordType: "0220", LineOfBusiness: "684", Part: "2", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.684.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                   // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                   // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                             // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                              // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                           // 33-42 text
				{Name: "Laufende Nummer des versicherten Tieres", Pos: 43, Len: 4, Kind: Numeric},                  // 43-46 number, no decimals
				{Name: "Rasse", Pos: 47, Len: 50},                                                                  // 47-96 text
				{Name: "Geschlecht", Pos: 97, Len: 1, Kind: Numeric, Table: "0220.684/2/10"},                       // 97 number, no decimals, values in table 0220.684/2/10
				{Name: "Sterilisation / Kastration", Pos: 98, Len: 1, Table: "0052/1/18"},                          // 98 text, values in table 0052/1/18
				{Name: "Art der Tierkennzeichnung", Pos: 99, Len: 1, Kind: Numeric, Table: "0220.684/2/12"},        // 99 number, no decimals, values in table 0220.684/2/12
				{Name: "Tierkennzeichnungsdetails", Pos: 100, Len: 25},                                             // 100-124 text
				{Name: "Art der Haltung", Pos: 125, Len: 1, Kind: Numeric, Table: "0220.684/2/14"},                 // 125 number, no decimals, values in table 0220.684/2/14
				{Name: "Verwendungszweck", Pos: 126, Len: 20},                                                      // 126-145 text
				{Name: "Tarifwahl / Versicherungsumfang", Pos: 146, Len: 2, Kind: Numeric, Table: "0220.684/2/16"}, // 146-147 number, no decimals, values in table 0220.684/2/16
				{Name: "Zusatzversicherung zur Tierkranken", Pos: 148, Len: 20},                                    // 148-167 text
				{Name: "Gültige AVB", Pos: 168, Len: 6, Kind: Numeric},                                             // 168-173 number, no decimals
				{Name: "Erstattung OP", Pos: 174, Len: 1, Kind: Numeric, Table: "0220.684/2/19"},                   // 174 number, no decimals, values in table 0220.684/2/19
				{Name: "Selbstbehalt in WE", Pos: 175, Len: 12, Kind: Numeric, Decimals: 2},                        // 175-186 number, 2 decimals
				{Name: "Selbstbehalt in %", Pos: 187, Len: 5, Kind: Numeric, Decimals: 2},                          // 187-191 number, 2 decimals
				{Name: "Art des Selbstbehalts", Pos: 192, Len: 1, Kind: Numeric, Table: "0210.684/1/20"},           // 192 number, no decimals, values in table 0210.684/1/20
				{Name: "Altersdynamik", Pos: 193, Len: 1, Table: "0052/1/18"},                                      // 193 text, values in table 0052/1/18
				{Name: "Währungsschlüssel", Pos: 194, Len: 3, Table: "anlage-3"},                                   // 194-196 text, values in table anlage-3
				// Supplement S8 at position 197 (release 2009, 2013, 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Versicherungssumme in WE", Pos: 197, Len: 14, Kind: Numeric, DecimalsUnstated: true}, // 197-210 number, decimal places not stated
				{Name: "Beitrag in WE", Pos: 211, Len: 14, Kind: Numeric, Decimals: 2},                       // 211-224 number, 2 decimals
				{Name: "Leerstellen", Pos: 225, Len: 31, Filler: true},                                       // 225-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1},                                                       // 256 text
			},
		},
	}
}

// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0550 returns the layouts of 0550 (a record type, with its line of business if the record type did not fit one file).
func layouts0550() []LayoutData {
	return []LayoutData{
		// Record type 0550, part 1, version 1.4. Described in the releases 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0550.htm
		{
			RecordType: "0550", Part: "1", PartPos: 66, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0550.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                               // 33-42 text
				{Name: "Schadennummer des VU", Pos: 43, Len: 20},                                                       // 43-62 text
				{Name: "lfd. Nummer des Bearbeitungs vorganges", Pos: 63, Len: 3, Kind: Numeric},                       // 63-65 number, no decimals
				{Name: "Satznummer", Pos: 66, Len: 1, Kind: Numeric},                                                   // 66 number, no decimals
				{Name: "Art der Vermittlernummer", Pos: 67, Len: 1, Table: "0210.190/1/10"},                            // 67 text, values in table 0210.190/1/10
				{Name: "Vermittlernummer", Pos: 68, Len: 17},                                                           // 68-84 text
				{Name: "Versicherungsscheinnummer des Vermittlers", Pos: 85, Len: 17},                                  // 85-101 text
				{Name: "Schadennummer des Vermittlers", Pos: 102, Len: 20},                                             // 102-121 text
				{Name: "Lfd. Nummer der Deklaration", Pos: 122, Len: 8, Kind: Numeric},                                 // 122-129 number, no decimals
				{Name: "Zeichnungsjahr", Pos: 130, Len: 4, Kind: Numeric},                                              // 130-133 number, no decimals
				{Name: "Risiko- / Transportbeginndatum", Pos: 134, Len: 8, Kind: Date},                                 // 134-141 date DDMMYYYY, unknown parts as 00
				{Name: "Schadendatum", Pos: 142, Len: 8, Kind: Date},                                                   // 142-149 date DDMMYYYY, unknown parts as 00
				{Name: "Schadenmeldedatum", Pos: 150, Len: 8, Kind: Date},                                              // 150-157 date DDMMYYYY, unknown parts as 00
				{Name: "Schadensparte", Pos: 158, Len: 3},                                                              // 158-160 text
				{Name: "Schadenursache", Pos: 161, Len: 3, Table: "anlage-58"},                                         // 161-163 text, values in table anlage-58
				{Name: "Währungsschlüssel", Pos: 164, Len: 3, Table: "anlage-3"},                                       // 164-166 text, values in table anlage-3
				{Name: "Schadenbetrag 100% in Währungseinheiten", Pos: 167, Len: 11, Kind: Numeric, Decimals: 2},       // 167-177 number, 2 decimals
				{Name: "Vorzeichen", Pos: 178, Len: 1, Table: "0210.580/1/24"},                                         // 178 text, values in table 0210.580/1/24
				{Name: "Leistungsart", Pos: 179, Len: 2, Kind: Numeric, Table: "anlage-59"},                            // 179-180 number, no decimals, values in table anlage-59
				{Name: "A, F, B", Pos: 181, Len: 1, Table: "0200/1/18"},                                                // 181 text, values in table 0200/1/18
				{Name: "Anteil in Prozent", Pos: 182, Len: 6, Kind: Numeric, Decimals: 3},                              // 182-187 number, 3 decimals
				{Name: "anteiliger Schadenbetrag in Währungseinheiten", Pos: 188, Len: 11, Kind: Numeric, Decimals: 2}, // 188-198 number, 2 decimals
				{Name: "Vorzeichen", Pos: 199, Len: 1, Table: "0210.580/1/24"},                                         // 199 text, values in table 0210.580/1/24
				{Name: "Schadenbeschreibung", Pos: 200, Len: 30},                                                       // 200-229 text
				{Name: "Risikoinformation", Pos: 230, Len: 20},                                                         // 230-249 text
				{Name: "Schadenerledigung", Pos: 250, Len: 1, Table: "0052/1/18"},                                      // 250 text, values in table 0052/1/18
				{Name: "Schadenursache - alle Sparten", Pos: 251, Len: 4, Table: "anlage-132"},                         // 251-254 text, values in table anlage-132
				{Name: "Leerstellen", Pos: 255, Len: 2, Filler: true},                                                  // 255-256 filler, blank
			},
		},
		// Record type 0550, part 1, version 1.3. Described in the releases 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0550.htm
		{
			RecordType: "0550", Part: "1", PartPos: 66, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0550.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                               // 33-42 text
				{Name: "Schadennummer des VU", Pos: 43, Len: 20},                                                       // 43-62 text
				{Name: "lfd. Nummer des Bearbeitungs vorganges", Pos: 63, Len: 3, Kind: Numeric},                       // 63-65 number, no decimals
				{Name: "Satznummer", Pos: 66, Len: 1, Kind: Numeric},                                                   // 66 number, no decimals
				{Name: "Art der Vermittlernummer", Pos: 67, Len: 1, Table: "0210.190/1/10"},                            // 67 text, values in table 0210.190/1/10
				{Name: "Vermittlernummer", Pos: 68, Len: 17},                                                           // 68-84 text
				{Name: "Versicherungsscheinnummer des Vermittlers", Pos: 85, Len: 17},                                  // 85-101 text
				{Name: "Schadennummer des Vermittlers", Pos: 102, Len: 20},                                             // 102-121 text
				{Name: "Lfd. Nummer der Deklaration", Pos: 122, Len: 8, Kind: Numeric},                                 // 122-129 number, no decimals
				{Name: "Zeichnungsjahr", Pos: 130, Len: 4, Kind: Numeric},                                              // 130-133 number, no decimals
				{Name: "Risiko- / Transportbeginndatum", Pos: 134, Len: 8, Kind: Date},                                 // 134-141 date DDMMYYYY, unknown parts as 00
				{Name: "Schadendatum", Pos: 142, Len: 8, Kind: Date},                                                   // 142-149 date DDMMYYYY, unknown parts as 00
				{Name: "Schadenmeldedatum", Pos: 150, Len: 8, Kind: Date},                                              // 150-157 date DDMMYYYY, unknown parts as 00
				{Name: "Schadensparte", Pos: 158, Len: 3},                                                              // 158-160 text
				{Name: "Schadenursache", Pos: 161, Len: 3, Table: "anlage-58"},                                         // 161-163 text, values in table anlage-58
				{Name: "Währungsschlüssel", Pos: 164, Len: 3, Table: "anlage-3"},                                       // 164-166 text, values in table anlage-3
				{Name: "Schadenbetrag 100% in Währungseinheiten", Pos: 167, Len: 11, Kind: Numeric, Decimals: 2},       // 167-177 number, 2 decimals
				{Name: "Vorzeichen", Pos: 178, Len: 1, Table: "0210.580/1/24"},                                         // 178 text, values in table 0210.580/1/24
				{Name: "Leistungsart", Pos: 179, Len: 2, Kind: Numeric, Table: "anlage-59"},                            // 179-180 number, no decimals, values in table anlage-59
				{Name: "A, F, B", Pos: 181, Len: 1, Table: "0200/1/18"},                                                // 181 text, values in table 0200/1/18
				{Name: "Anteil in Prozent", Pos: 182, Len: 6, Kind: Numeric, Decimals: 3},                              // 182-187 number, 3 decimals
				{Name: "anteiliger Schadenbetrag in Währungseinheiten", Pos: 188, Len: 11, Kind: Numeric, Decimals: 2}, // 188-198 number, 2 decimals
				{Name: "Vorzeichen", Pos: 199, Len: 1, Table: "0210.580/1/24"},                                         // 199 text, values in table 0210.580/1/24
				{Name: "Schadenbeschreibung", Pos: 200, Len: 30},                                                       // 200-229 text
				{Name: "Risikoinformation", Pos: 230, Len: 20},                                                         // 230-249 text
				{Name: "Schadenerledigung", Pos: 250, Len: 1, Table: "0052/1/18"},                                      // 250 text, values in table 0052/1/18
				{Name: "Schadenursache - alle Sparten", Pos: 251, Len: 4, Table: "anlage-132"},                         // 251-254 text, values in table anlage-132
				{Name: "Leerstellen", Pos: 255, Len: 2, Filler: true},                                                  // 255-256 filler, blank
			},
		},
		// Record type 0550, part 1, version 1.2. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0550.htm
		{
			RecordType: "0550", Part: "1", PartPos: 66, Version: "1.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0550.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                               // 33-42 text
				{Name: "Schadennummer des VU", Pos: 43, Len: 20},                                                       // 43-62 text
				{Name: "lfd. Nummer des Bearbeitungs vorganges", Pos: 63, Len: 3, Kind: Numeric},                       // 63-65 number, no decimals
				{Name: "Satznummer", Pos: 66, Len: 1, Kind: Numeric},                                                   // 66 number, no decimals
				{Name: "Art der Vermittlernummer", Pos: 67, Len: 1, Table: "0210.190/1/10"},                            // 67 text, values in table 0210.190/1/10
				{Name: "Vermittlernummer", Pos: 68, Len: 17},                                                           // 68-84 text
				{Name: "Versicherungsscheinnummer des Vermittlers", Pos: 85, Len: 17},                                  // 85-101 text
				{Name: "Schadennummer des Vermittlers", Pos: 102, Len: 20},                                             // 102-121 text
				{Name: "Lfd. Nummer der Deklaration", Pos: 122, Len: 8, Kind: Numeric},                                 // 122-129 number, no decimals
				{Name: "Zeichnungsjahr", Pos: 130, Len: 4, Kind: Numeric},                                              // 130-133 number, no decimals
				{Name: "Risiko- / Transportbeginndatum", Pos: 134, Len: 8, Kind: Date},                                 // 134-141 date DDMMYYYY, unknown parts as 00
				{Name: "Schadendatum", Pos: 142, Len: 8, Kind: Date},                                                   // 142-149 date DDMMYYYY, unknown parts as 00
				{Name: "Schadenmeldedatum", Pos: 150, Len: 8, Kind: Date},                                              // 150-157 date DDMMYYYY, unknown parts as 00
				{Name: "Schadensparte", Pos: 158, Len: 3},                                                              // 158-160 text
				{Name: "Schadenursache", Pos: 161, Len: 3},                                                             // 161-163 text
				{Name: "Währungsschlüssel", Pos: 164, Len: 3, Table: "anlage-3"},                                       // 164-166 text, values in table anlage-3
				{Name: "Schadenbetrag 100% in Währungseinheiten", Pos: 167, Len: 11, Kind: Numeric, Decimals: 2},       // 167-177 number, 2 decimals
				{Name: "Vorzeichen", Pos: 178, Len: 1, Table: "0210.580/1/24"},                                         // 178 text, values in table 0210.580/1/24
				{Name: "Leistungsart", Pos: 179, Len: 2, Kind: Numeric, Table: "anlage-59"},                            // 179-180 number, no decimals, values in table anlage-59
				{Name: "A, F, B", Pos: 181, Len: 1, Table: "0200/1/18"},                                                // 181 text, values in table 0200/1/18
				{Name: "Anteil in Prozent", Pos: 182, Len: 6, Kind: Numeric, Decimals: 3},                              // 182-187 number, 3 decimals
				{Name: "anteiliger Schadenbetrag in Währungseinheiten", Pos: 188, Len: 11, Kind: Numeric, Decimals: 2}, // 188-198 number, 2 decimals
				{Name: "Vorzeichen", Pos: 199, Len: 1, Table: "0210.580/1/24"},                                         // 199 text, values in table 0210.580/1/24
				{Name: "Schadenbeschreibung", Pos: 200, Len: 30},                                                       // 200-229 text
				{Name: "Risikoinformation", Pos: 230, Len: 20},                                                         // 230-249 text
				{Name: "Schadenerledigung", Pos: 250, Len: 1, Table: "0052/1/18"},                                      // 250 text, values in table 0052/1/18
				{Name: "Leerstellen", Pos: 251, Len: 6, Filler: true},                                                  // 251-256 filler, blank
			},
		},
	}
}

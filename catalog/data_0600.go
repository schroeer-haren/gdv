// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0600 returns the layouts of 0600 (a record type, with its line of business if the record type did not fit one file).
func layouts0600() []LayoutData {
	return []LayoutData{
		// Record type 0600, part 1, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0600.htm
		{
			RecordType: "0600", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0600.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Schlüsselpflegende Stelle", Pos: 43, Len: 30},               // 43-72 text
				{Name: "Feldidentifikation", Pos: 73, Len: 10},                      // 73-82 text
				{Name: "Versions-Nr.", Pos: 83, Len: 3},                             // 83-85 text
				{Name: "Versions-Datum", Pos: 86, Len: 8, Kind: Date},               // 86-93 date DDMMYYYY, unknown parts as 00
				{Name: "Feldidentifikation - Klartext", Pos: 94, Len: 30},           // 94-123 text
				{Name: "Laufende Nummer des Wertebereiches", Pos: 124, Len: 2},      // 124-125 text
				{Name: "Gültig ab", Pos: 126, Len: 8, Kind: Date},                   // 126-133 date DDMMYYYY, unknown parts as 00
				{Name: "Gültig bis", Pos: 134, Len: 8, Kind: Date},                  // 134-141 date DDMMYYYY, unknown parts as 00
				{Name: "Produktform", Pos: 142, Len: 5},                             // 142-146 text
				{Name: "Produktform gültig ab", Pos: 147, Len: 6, Kind: Numeric},    // 147-152 number, no decimals
				{Name: "Bezugsfeldart", Pos: 153, Len: 1, Table: "0600/1/18"},       // 153 text, values in table 0600/1/18
				{Name: "BezugsObjekt-ID", Pos: 154, Len: 20},                        // 154-173 text
				{Name: "Übermittlungs-Satzart", Pos: 174, Len: 4, Kind: Numeric},    // 174-177 number, no decimals
				{Name: "Feldname", Pos: 178, Len: 30},                               // 178-207 text
				{Name: "Feldlänge", Pos: 208, Len: 3, Kind: Numeric},                // 208-210 number, no decimals
				{Name: "Feldtyp", Pos: 211, Len: 3},                                 // 211-213 text
				{Name: "Formatdefinition", Pos: 214, Len: 8},                        // 214-221 text
				{Name: "Optionalität", Pos: 222, Len: 1, Table: "0600/1/25"},        // 222 text, values in table 0600/1/25
				{Name: "Feldart", Pos: 223, Len: 3},                                 // 223-225 text
				{Name: "Leerstellen", Pos: 226, Len: 30, Filler: true},              // 226-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},               // 256 number, no decimals
			},
		},
		// Record type 0600, part 2, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0600.htm
		{
			RecordType: "0600", Part: "2", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0600.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Schlüsselpflegende Stelle", Pos: 43, Len: 30},               // 43-72 text
				{Name: "Feldidentifikation", Pos: 73, Len: 10},                      // 73-82 text
				{Name: "Versions-Nr.", Pos: 83, Len: 3},                             // 83-85 text
				{Name: "Feldbeschreibung", Pos: 86, Len: 170},                       // 86-255 text
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},               // 256 number, no decimals
			},
		},
		// Record type 0600, part 3, version 1.0. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0600.htm
		{
			RecordType: "0600", Part: "3", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0600.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                    // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                 // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                    // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"}, // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},              // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},               // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},            // 33-42 text
				{Name: "Schlüsselpflegende Stelle", Pos: 43, Len: 30},               // 43-72 text
				{Name: "Feldidentifikation", Pos: 73, Len: 10},                      // 73-82 text
				{Name: "Versions-Nr.", Pos: 83, Len: 3},                             // 83-85 text
				{Name: "Wertebereich", Pos: 86, Len: 168},                           // 86-253 text
				{Name: "Laufende Nummer des Wertebereiches", Pos: 254, Len: 2},      // 254-255 text
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},               // 256 number, no decimals
			},
		},
	}
}

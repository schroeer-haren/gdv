// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts9999 returns the layouts of 9999 (a record type, with its line of business if the record type did not fit one file).
func layouts9999() []LayoutData {
	return []LayoutData{
		// Record type 9999, part 1, version 1.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds9999.htm
		{
			RecordType: "9999", Part: "1", PartPos: NoPartNumber, Version: "1.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds9999.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                      // 1-4 number, no decimals
				{Name: "Anzahl der Sätze", Pos: 5, Len: 10, Kind: Numeric},            // 5-14 number, no decimals
				{Name: "Geschäftsstelle/Vermittler", Pos: 15, Len: 10},                // 15-24 text
				{Name: "Gesamtbeitrag", Pos: 25, Len: 15, Kind: Numeric, Decimals: 2}, // 25-39 number, 2 decimals
				// Supplement S8 at position 40 (release 2023): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Gesamtbeitrag-Brutto(Inkasso)", Pos: 40, Len: 14, Kind: Numeric, Decimals: 2}, // 40-53 number, 2 decimals
				{Name: "Vorzeichen", Pos: 54, Len: 1, Table: "0210.580/1/24"},                         // 54 text, values in table 0210.580/1/24
				{Name: "Gesamtprovisions-Betrag", Pos: 55, Len: 14, Kind: Numeric, Decimals: 2},       // 55-68 number, 2 decimals
				{Name: "Vorzeichen", Pos: 69, Len: 1, Table: "0210.580/1/24"},                         // 69 text, values in table 0210.580/1/24
				// Supplement S8 at position 70 (release 2023): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Versicherungsleistungen", Pos: 70, Len: 14, Kind: Numeric, Decimals: 2}, // 70-83 number, 2 decimals
				{Name: "Vorzeichen", Pos: 84, Len: 1, Table: "0210.580/1/24"},                   // 84 text, values in table 0210.580/1/24
				// Supplement S8 at position 85 (release 2023): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Schadenbearbeitungskosten", Pos: 85, Len: 14, Kind: Numeric, Decimals: 2}, // 85-98 number, 2 decimals
				{Name: "Vorzeichen", Pos: 99, Len: 1, Table: "0210.580/1/24"},                     // 99 text, values in table 0210.580/1/24
				{Name: "Leerstellen", Pos: 100, Len: 157, Filler: true},                           // 100-256 filler, blank
			},
		},
	}
}

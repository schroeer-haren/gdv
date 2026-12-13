// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts3999 returns the layouts of 3999 (a record type, with its line of business if the record type did not fit one file).
func layouts3999() []LayoutData {
	return []LayoutData{
		// Record type 3999, part 1, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3999.htm
		{
			RecordType: "3999", Part: "1", PartPos: NoPartNumber, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3999.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},           // 1-4 number, no decimals
				{Name: "Anzahl der Sätze", Pos: 5, Len: 10, Kind: Numeric}, // 5-14 number, no decimals
				{Name: "Geschäftsstelle/Vermittler", Pos: 15, Len: 10},     // 15-24 text
				// Supplement T2 at position 25 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Gesamtbeitrag-Brutto (Inkasso)", Pos: 25, Len: 14, Kind: Numeric, Decimals: 2}, // 25-38 number, 2 decimals
				{Name: "Vorzeichen", Pos: 39, Len: 1, Table: "3400/1/21"},                              // 39 text, values in table 3400/1/21
				// Supplement T2 at position 40 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Gesamtprovisions-Betrag", Pos: 40, Len: 14, Kind: Numeric, Decimals: 2}, // 40-53 number, 2 decimals
				{Name: "Vorzeichen", Pos: 54, Len: 1, Table: "3400/1/21"},                       // 54 text, values in table 3400/1/21
				{Name: "Versicherungsleistungen", Pos: 55, Len: 14, Kind: Numeric, Decimals: 2}, // 55-68 number, 2 decimals
				{Name: "Vorzeichen", Pos: 69, Len: 1, Table: "3400/1/21"},                       // 69 text, values in table 3400/1/21
				// Supplement T2 at position 70 (release 2005): decimals set to 2: the page states none in a form the builder reads, or states different numbers. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Schadenbearbeitungskosten", Pos: 70, Len: 14, Kind: Numeric, Decimals: 2}, // 70-83 number, 2 decimals
				{Name: "Vorzeichen", Pos: 84, Len: 1, Table: "3400/1/21"},                         // 84 text, values in table 3400/1/21
				{Name: "Betrag Kosten / Zuschüsse", Pos: 85, Len: 11, Kind: Numeric, Decimals: 2}, // 85-95 number, 2 decimals
				{Name: "Vorzeichen", Pos: 96, Len: 1, Table: "3400/1/21"},                         // 96 text, values in table 3400/1/21
				{Name: "Leerstellen", Pos: 97, Len: 160, Filler: true},                            // 97-256 filler, blank
			},
		},
	}
}

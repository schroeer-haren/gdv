// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0350 returns the layouts of 0350 (a record type, with its line of business if the record type did not fit one file).
func layouts0350() []LayoutData {
	return []LayoutData{
		// Record type 0350, part 1, version 1.3. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0350.htm
		{
			RecordType: "0350", Part: "1", PartPos: 256, Version: "1.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0350.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                      // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                   // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                      // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},   // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                 // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},              // 33-42 text
				{Name: "Bausteinschlüssel", Pos: 43, Len: 20},                         // 43-62 text
				{Name: "Bausteinbezeichnung", Pos: 63, Len: 30},                       // 63-92 text
				{Name: "Laufende Nummer der Klausel", Pos: 93, Len: 3, Kind: Numeric}, // 93-95 number, no decimals
				{Name: "Klauselnummer / Tarifbestimmungsnummer", Pos: 96, Len: 20},    // 96-115 text
				{Name: "Klauseltext / Tarifbestimmungstext", Pos: 116, Len: 30},       // 116-145 text
				{Name: "Zusatzangabe", Pos: 146, Len: 30},                             // 146-175 text
				{Name: "Formularbezeichnung", Pos: 176, Len: 30},                      // 176-205 text
				{Name: "Fassung", Pos: 206, Len: 6, Kind: Numeric},                    // 206-211 number, no decimals
				{Name: "Lfd. Nummer der Person", Pos: 212, Len: 17},                   // 212-228 text
				{Name: "Lfd. Nummer Tarif", Pos: 229, Len: 3},                         // 229-231 text
				{Name: "Wagnisart", Pos: 232, Len: 1},                                 // 232 text
				{Name: "Lfd. Nummer zur Wagnisart", Pos: 233, Len: 1},                 // 233 text
				{Name: "Referenznummer", Pos: 234, Len: 7},                            // 234-240 text
				{Name: "Lfd. Personennummer", Pos: 241, Len: 6, Kind: Numeric},        // 241-246 number, no decimals
				{Name: "Leerstellen", Pos: 247, Len: 5, Filler: true},                 // 247-251 filler, blank
				{Name: "Bezug zur Satzart", Pos: 252, Len: 4, Kind: Numeric},          // 252-255 number, no decimals
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                 // 256 number, no decimals
			},
		},
	}
}

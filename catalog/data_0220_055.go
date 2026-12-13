// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_055 returns the layouts of 0220_055 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_055() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 055, version 2.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.055.htm
		{
			RecordType: "0220", LineOfBusiness: "055", Part: "1", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.055.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                             // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},             // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                          // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                           // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                        // 33-42 text
				{Name: "Bausteinschlüssel", Pos: 43, Len: 20},                                   // 43-62 text
				{Name: "Bausteinbezeichnung", Pos: 63, Len: 30},                                 // 63-92 text
				{Name: "Baustein-Beginn", Pos: 93, Len: 8, Kind: Date},                          // 93-100 date DDMMYYYY, unknown parts as 00
				{Name: "Baustein-Ausschluss", Pos: 101, Len: 8, Kind: Date},                     // 101-108 date DDMMYYYY, unknown parts as 00
				{Name: "Baustein-Änderungsdatum", Pos: 109, Len: 8, Kind: Date},                 // 109-116 date DDMMYYYY, unknown parts as 00
				{Name: "Tarifierungsmerkmal", Pos: 117, Len: 10},                                // 117-126 text
				{Name: "Selbstbehalt in Währungseinheiten", Pos: 127, Len: 10, Kind: Numeric},   // 127-136 number, no decimals
				{Name: "Währungsschlüssel", Pos: 137, Len: 3, Table: "anlage-3"},                // 137-139 text, values in table anlage-3
				{Name: "Selbstbehalt in Prozent", Pos: 140, Len: 5, Kind: Numeric, Decimals: 2}, // 140-144 number, 2 decimals
				{Name: "Rabattgrundjahr", Pos: 145, Len: 4, Kind: Numeric},                      // 145-148 number, no decimals
				{Name: "SF/S-Klasse", Pos: 149, Len: 5},                                         // 149-153 text
				// Supplement S8 at position 154 (release 2005, 2007, 2009, 2013, 2015, 2018, 2023): the page states no decimal places and no other page states them for this field; DecimalsUnstated. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Beitragssatz", Pos: 154, Len: 3, Kind: Numeric, DecimalsUnstated: true},                 // 154-156 number, decimal places not stated
				{Name: "Beitrag in Währungseinheiten", Pos: 157, Len: 8, Kind: Numeric, Decimals: 1},            // 157-164 number, 1 decimals
				{Name: "Währungsschlüssel", Pos: 165, Len: 3, Table: "anlage-3"},                                // 165-167 text, values in table anlage-3
				{Name: "Baustein-Zuschläge in %", Pos: 168, Len: 5, Kind: Numeric, Decimals: 2},                 // 168-172 number, 2 decimals
				{Name: "Baustein-Abschläge in %", Pos: 173, Len: 5, Kind: Numeric, Decimals: 2},                 // 173-177 number, 2 decimals
				{Name: "Baustein-Zuschläge in Währungseinheiten", Pos: 178, Len: 6, Kind: Numeric, Decimals: 2}, // 178-183 number, 2 decimals
				{Name: "Baustein-Abschläge in Währungseinheiten", Pos: 184, Len: 6, Kind: Numeric, Decimals: 2}, // 184-189 number, 2 decimals
				{Name: "Gültige AKB", Pos: 190, Len: 4, Kind: Numeric},                                          // 190-193 number, no decimals
				{Name: "Provision", Pos: 194, Len: 4, Kind: Numeric, Decimals: 2},                               // 194-197 number, 2 decimals
				{Name: "Kennzeichen für abweichende Provision", Pos: 198, Len: 1, Table: "0052/1/18"},           // 198 text, values in table 0052/1/18
				{Name: "Schäden aus Rückstufung", Pos: 199, Len: 2, Kind: Numeric},                              // 199-200 number, no decimals
				{Name: "Typklasse", Pos: 201, Len: 3},                                                           // 201-203 text
				{Name: "Produktkennung", Pos: 204, Len: 20},                                                     // 204-223 text
				{Name: "Referenznummer", Pos: 224, Len: 7},                                                      // 224-230 text
				{Name: "Lfd. Nummer", Pos: 231, Len: 4},                                                         // 231-234 text
				{Name: "Tarif", Pos: 235, Len: 10},                                                              // 235-244 text
				{Name: "Bezug zur Teilsparte", Pos: 245, Len: 3, Kind: Numeric},                                 // 245-247 number, no decimals
				{Name: "Leerstellen", Pos: 248, Len: 8, Filler: true},                                           // 248-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                           // 256 number, no decimals
			},
		},
		// Record type 0220, part 2, line of business 055, version 2.1. Described in the releases 2005, 2007, 2009, 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.055.htm
		{
			RecordType: "0220", LineOfBusiness: "055", Part: "2", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.055.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                      // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                         // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                      // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                   // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                    // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                 // 33-42 text
				{Name: "Personennummer / lfd. Nummer", Pos: 43, Len: 17},                                 // 43-59 text
				{Name: "Bezug zur Teilsparte", Pos: 60, Len: 3, Kind: Numeric},                           // 60-62 number, no decimals
				{Name: "Versicherte Gefahren", Pos: 63, Len: 30},                                         // 63-92 text
				{Name: "Geltungsbereich", Pos: 93, Len: 30},                                              // 93-122 text
				{Name: "Geltungsbereicheinschränkung", Pos: 123, Len: 30},                                // 123-152 text
				{Name: "Deckungs-/Versicherungssumme", Pos: 153, Len: 12, Kind: Numeric, Decimals: 2},    // 153-164 number, 2 decimals
				{Name: "Selbstbeteiligung in %", Pos: 165, Len: 5, Kind: Numeric, Decimals: 2},           // 165-169 number, 2 decimals
				{Name: "Selbstbeteiligung in WE (mind.)", Pos: 170, Len: 12, Kind: Numeric, Decimals: 2}, // 170-181 number, 2 decimals
				{Name: "Selbstbeteiligung in WE (max.)", Pos: 182, Len: 12, Kind: Numeric, Decimals: 2},  // 182-193 number, 2 decimals
				{Name: "Leerstellen", Pos: 194, Len: 62, Filler: true},                                   // 194-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                    // 256 number, no decimals
			},
		},
	}
}

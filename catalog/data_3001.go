// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts3001 returns the layouts of 3001 (a record type, with its line of business if the record type did not fit one file).
func layouts3001() []LayoutData {
	return []LayoutData{
		// Record type 3001, part 1, version 1.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3001.htm
		{
			RecordType: "3001", Part: "1", PartPos: 256, Version: "1.0",
			Source: "https://www.gdv-online.de/vuvm/vmabrech/rel2005/ds3001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                               // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                            // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},                                                           // 10-39 text
				{Name: "Empfänger / Adressat", Pos: 40, Len: 30},                                               // 40-69 text
				{Name: "Erstellungs-Datum Zeitraum vom", Pos: 70, Len: 8, Kind: Date},                          // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Erstellungs-Datum Zeitraum bis", Pos: 78, Len: 8, Kind: Date},                          // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Geschäftsstelle/Vermittler", Pos: 86, Len: 10},                                         // 86-95 text
				{Name: "Zusätzliche Geschäftsstelle/Vermittler", Pos: 96, Len: 10, Kind: Numeric},              // 96-105 number, no decimals
				{Name: "Art des Absenders", Pos: 106, Len: 1, Table: "3001/1/9"},                               // 106 text, values in table 3001/1/9
				{Name: "Art des Empfängers / Adressaten", Pos: 107, Len: 1, Table: "3001/1/9"},                 // 107 text, values in table 3001/1/9
				{Name: "VU-Abrechnungsstelle", Pos: 108, Len: 2},                                               // 108-109 text
				{Name: "VM-Abrechnungsstelle", Pos: 110, Len: 2},                                               // 110-111 text
				{Name: "Bestandsführende Geschäftsstelle", Pos: 112, Len: 2},                                   // 112-113 text
				{Name: "Kennung Abrechnungsart", Pos: 114, Len: 1, Table: "3001/1/14"},                         // 114 text, values in table 3001/1/14
				{Name: "Abrechnungsstichtag", Pos: 115, Len: 8, Kind: Date},                                    // 115-122 date DDMMYYYY, unknown parts as 00
				{Name: "Abrechnungsnummer", Pos: 123, Len: 10},                                                 // 123-132 text
				{Name: "Abrechnungsgrundlage", Pos: 133, Len: 1, Kind: Numeric, Table: "3001/1/17"},            // 133 number, no decimals, values in table 3001/1/17
				{Name: "Nummer zur Abrechnungsgrundlage", Pos: 134, Len: 2, Kind: Numeric},                     // 134-135 number, no decimals
				{Name: "Datum der Abrechnungsgrundlage", Pos: 136, Len: 8, Kind: Date},                         // 136-143 date DDMMYYYY, unknown parts as 00
				{Name: "Satzart 3001", Pos: 144, Len: 3},                                                       // 144-146 text
				{Name: "Satzart 3010", Pos: 147, Len: 3},                                                       // 147-149 text
				{Name: "Satzart 3100", Pos: 150, Len: 3},                                                       // 150-152 text
				{Name: "Satzart 3355", Pos: 153, Len: 3},                                                       // 153-155 text
				{Name: "Allgemeine Inkasso-Daten Satzart 3400", Pos: 156, Len: 3},                              // 156-158 text
				{Name: "Inkasso Teilsparte Satzart 3410", Pos: 159, Len: 3},                                    // 159-161 text
				{Name: "Versicherungsteuerabrechnungssatz gemäß EG-Richtlinie Satzart 3420", Pos: 162, Len: 3}, // 162-164 text
				{Name: "Allgemeine Inkasso-Daten Satzart 3430", Pos: 165, Len: 3},                              // 165-167 text
				{Name: "Inkasso Abrechnungssatz Transport Satzart 3450", Pos: 168, Len: 3},                     // 168-170 text
				{Name: "Schadeninformationssatz Satzart 3500", Pos: 171, Len: 3},                               // 171-173 text
				{Name: "Schadenabrechnungssatz Satzart 3550", Pos: 174, Len: 3},                                // 174-176 text
				{Name: "Nachsatz Satzart 3999", Pos: 177, Len: 3},                                              // 177-179 text
				{Name: "Leerstellen", Pos: 180, Len: 76, Filler: true},                                         // 180-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                          // 256 number, no decimals
			},
		},
	}
}

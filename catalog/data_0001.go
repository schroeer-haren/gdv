// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0001 returns the layouts of 0001 (a record type, with its line of business if the record type did not fit one file).
func layouts0001() []LayoutData {
	return []LayoutData{
		// Record type 0001, part 1, version 2.5. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0001.htm
		{
			RecordType: "0001", Part: "1", PartPos: 256, Version: "2.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric}, // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},              // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},             // 10-39 text
				{Name: "Adressat", Pos: 40, Len: 30},             // 40-69 text
				// Supplement S12 at position 70 (release 2023): the page writes 2 values of 8 bytes as one field; split into 2 fields. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Zeitraum vom", Pos: 70, Len: 8, Kind: Date},                                            // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Zeitraum bis", Pos: 78, Len: 8, Kind: Date},                                            // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Geschäftsstelle/Vermittler", Pos: 86, Len: 10},                                         // 86-95 text
				{Name: "Satzart 0001", Pos: 96, Len: 3},                                                        // 96-98 text
				{Name: "Satzart 0100", Pos: 99, Len: 3},                                                        // 99-101 text
				{Name: "Satzart 0200", Pos: 102, Len: 3},                                                       // 102-104 text
				{Name: "Satzart 0210 050", Pos: 105, Len: 3},                                                   // 105-107 text
				{Name: "Satzart 0220 051", Pos: 108, Len: 3},                                                   // 108-110 text
				{Name: "Satzart 0220 052", Pos: 111, Len: 3},                                                   // 111-113 text
				{Name: "Satzart 0220 053", Pos: 114, Len: 3},                                                   // 114-116 text
				{Name: "Satzart 0220 054", Pos: 117, Len: 3},                                                   // 117-119 text
				{Name: "Satzart 0220 059", Pos: 120, Len: 3},                                                   // 120-122 text
				{Name: "Satzart 0210 040", Pos: 123, Len: 3},                                                   // 123-125 text
				{Name: "Satzart 0220 040", Pos: 126, Len: 3},                                                   // 126-128 text
				{Name: "Satzart 0210 030", Pos: 129, Len: 3},                                                   // 129-131 text
				{Name: "Satzart 0220 030", Pos: 132, Len: 3},                                                   // 132-134 text
				{Name: "Satzart 0210 010", Pos: 135, Len: 3},                                                   // 135-137 text
				{Name: "Satzart 0220 010", Pos: 138, Len: 3},                                                   // 138-140 text
				{Name: "Satzart 0210 130", Pos: 141, Len: 3},                                                   // 141-143 text
				{Name: "Satzart 0220 130", Pos: 144, Len: 3},                                                   // 144-146 text
				{Name: "Satzart 0210 110", Pos: 147, Len: 3},                                                   // 147-149 text
				{Name: "Satzart 0220 110", Pos: 150, Len: 3},                                                   // 150-152 text
				{Name: "Satzart 0210 140", Pos: 153, Len: 3},                                                   // 153-155 text
				{Name: "Satzart 0220 140", Pos: 156, Len: 3},                                                   // 156-158 text
				{Name: "Satzart 0210 020", Pos: 159, Len: 3},                                                   // 159-161 text
				{Name: "Satzart 0220 020", Pos: 162, Len: 3},                                                   // 162-164 text
				{Name: "Satzart 0210 070", Pos: 165, Len: 3},                                                   // 165-167 text
				{Name: "Satzart 0220 070", Pos: 168, Len: 3},                                                   // 168-170 text
				{Name: "Satzart 0210", Pos: 171, Len: 3},                                                       // 171-173 text
				{Name: "Satzart 0220", Pos: 174, Len: 3},                                                       // 174-176 text
				{Name: "Satzart 0210 510", Pos: 177, Len: 3},                                                   // 177-179 text
				{Name: "Satzart 0220 510", Pos: 180, Len: 3},                                                   // 180-182 text
				{Name: "Satzart 0210", Pos: 183, Len: 3},                                                       // 183-185 text
				{Name: "Satzart 0220", Pos: 186, Len: 3},                                                       // 186-188 text
				{Name: "Satzart 0210", Pos: 189, Len: 3},                                                       // 189-191 text
				{Name: "Satzart 0220", Pos: 192, Len: 3},                                                       // 192-194 text
				{Name: "Satzart 0250 Einzelanmeldung", Pos: 195, Len: 3},                                       // 195-197 text
				{Name: "Satzart 0260 Umsatzanmeldung", Pos: 198, Len: 3},                                       // 198-200 text
				{Name: "Satzart 0210", Pos: 201, Len: 3},                                                       // 201-203 text
				{Name: "Satzart 0220", Pos: 204, Len: 3},                                                       // 204-206 text
				{Name: "Kfz-Baustein", Pos: 207, Len: 3},                                                       // 207-209 text
				{Name: "Beteiligungs-Informationssatz Satzart 0300", Pos: 210, Len: 3},                         // 210-212 text
				{Name: "Allgemeine Inkasso-Daten Satzart 0400", Pos: 213, Len: 3},                              // 213-215 text
				{Name: "Inkasso Teilsparte Satzart 0410", Pos: 216, Len: 3},                                    // 216-218 text
				{Name: "Allgemeine Inkasso-Daten Satzart 0430", Pos: 219, Len: 3},                              // 219-221 text
				{Name: "Schadeninformationssatz Satzart 0500", Pos: 222, Len: 3},                               // 222-224 text
				{Name: "Nachsatz Satzart 9999", Pos: 225, Len: 3},                                              // 225-227 text
				{Name: "Versicherungsteuerabrechnungssatz gemäß EG-Richtlinie Satzart 0420", Pos: 228, Len: 3}, // 228-230 text
				{Name: "Inkasso Abrechnungssatz Transport Satzart 0450", Pos: 231, Len: 3},                     // 231-233 text
				{Name: "Schadenabrechnungssatz Satzart 0550", Pos: 234, Len: 3},                                // 234-236 text
				{Name: "Art des Absenders", Pos: 237, Len: 1, Table: "0001/1/54"},                              // 237 text, values in table 0001/1/54
				{Name: "Art des Adressaten", Pos: 238, Len: 1},                                                 // 238 text
				{Name: "VU-Abrechnungsstelle", Pos: 239, Len: 2},                                               // 239-240 text
				{Name: "Bestandsführende Geschäftsstelle", Pos: 241, Len: 2},                                   // 241-242 text
				{Name: "Klausel-Datensatz Satzart 0350", Pos: 243, Len: 3},                                     // 243-245 text
				{Name: "Leerstellen", Pos: 246, Len: 10, Filler: true},                                         // 246-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                          // 256 number, no decimals
			},
		},
		// Record type 0001, part 2, version 2.5. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0001.htm
		{
			RecordType: "0001", Part: "2", PartPos: 256, Version: "2.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                      // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},                                                     // 10-39 text
				{Name: "Adressat", Pos: 40, Len: 30},                                                     // 40-69 text
				{Name: "Erstellungs-Datum, Zeitraum vom, Zeitraum bis", Pos: 70, Len: 16, Kind: Numeric}, // 70-85 number, no decimals
				{Name: "Geschäftsstelle/Vermittler", Pos: 86, Len: 10},                                   // 86-95 text
				{Name: "Satzart 0211 050", Pos: 96, Len: 3},                                              // 96-98 text
				{Name: "Satzart 0221 051", Pos: 99, Len: 3},                                              // 99-101 text
				{Name: "Satzart 0221 052", Pos: 102, Len: 3},                                             // 102-104 text
				{Name: "Satzart 0221 053", Pos: 105, Len: 3},                                             // 105-107 text
				{Name: "Satzart 0221 054", Pos: 108, Len: 3},                                             // 108-110 text
				{Name: "Satzart 0221 059", Pos: 111, Len: 3},                                             // 111-113 text
				{Name: "Satzart 0221 055", Pos: 114, Len: 3},                                             // 114-116 text
				{Name: "Satzart 0211 040", Pos: 117, Len: 3},                                             // 117-119 text
				{Name: "Satzart 0221 040", Pos: 120, Len: 3},                                             // 120-122 text
				{Name: "Satzart 0221 030", Pos: 123, Len: 3},                                             // 123-125 text
				{Name: "Satzart 0211 010", Pos: 126, Len: 3},                                             // 126-128 text
				{Name: "Satzart 0221 010", Pos: 129, Len: 3},                                             // 129-131 text
				{Name: "Satzart 0211 130", Pos: 132, Len: 3},                                             // 132-134 text
				{Name: "Satzart 0221 130", Pos: 135, Len: 3},                                             // 135-137 text
				{Name: "Satzart 0211 110", Pos: 138, Len: 3},                                             // 138-140 text
				{Name: "Satzart 0221 110", Pos: 141, Len: 3},                                             // 141-143 text
				{Name: "Satzart 0211 140", Pos: 144, Len: 3},                                             // 144-146 text
				{Name: "Satzart 0221 140", Pos: 147, Len: 3},                                             // 147-149 text
				{Name: "Satzart 0221 070", Pos: 150, Len: 3},                                             // 150-152 text
				{Name: "Satzart 0211", Pos: 153, Len: 3},                                                 // 153-155 text
				{Name: "Satzart 0221", Pos: 156, Len: 3},                                                 // 156-158 text
				{Name: "Satzart 0221 510", Pos: 159, Len: 3},                                             // 159-161 text
				{Name: "Satzart 0211", Pos: 162, Len: 3},                                                 // 162-164 text
				{Name: "Satzart 0221", Pos: 165, Len: 3},                                                 // 165-167 text
				{Name: "Satzart 0211", Pos: 168, Len: 3},                                                 // 168-170 text
				{Name: "Satzart 0221", Pos: 171, Len: 3},                                                 // 171-173 text
				{Name: "Satzart 0251 Einzelanmeldung", Pos: 174, Len: 3},                                 // 174-176 text
				{Name: "Satzart 0211", Pos: 177, Len: 3},                                                 // 177-179 text
				{Name: "Satzart 0221", Pos: 180, Len: 3},                                                 // 180-182 text
				{Name: "Satzart 0210 550", Pos: 183, Len: 3},                                             // 183-185 text
				{Name: "Satzart 0220 550", Pos: 186, Len: 3},                                             // 186-188 text
				{Name: "Satzart 0270 550", Pos: 189, Len: 3},                                             // 189-191 text
				{Name: "Satzart 0280 550", Pos: 192, Len: 3},                                             // 192-194 text
				{Name: "Satzart 0291 550", Pos: 195, Len: 3},                                             // 195-197 text
				{Name: "Satzart 0292 550", Pos: 198, Len: 3},                                             // 198-200 text
				{Name: "Satzart 0293 550", Pos: 201, Len: 3},                                             // 201-203 text
				{Name: "Satzart 0294 550", Pos: 204, Len: 3},                                             // 204-206 text
				{Name: "Satzart 0295 550", Pos: 207, Len: 3},                                             // 207-209 text
				{Name: "Satzart 0052", Pos: 210, Len: 3},                                                 // 210-212 text
				{Name: "Satzart 0102", Pos: 213, Len: 3},                                                 // 213-215 text
				{Name: "Satzart 0212", Pos: 216, Len: 3},                                                 // 216-218 text
				{Name: "Satzart 0352", Pos: 219, Len: 3},                                                 // 219-221 text
				{Name: "Satzart 0362", Pos: 222, Len: 3},                                                 // 222-224 text
				{Name: "Satzart 0382", Pos: 225, Len: 3},                                                 // 225-227 text
				{Name: "Satzart 9950", Pos: 228, Len: 3},                                                 // 228-230 text
				{Name: "Satzart 9952", Pos: 231, Len: 3},                                                 // 231-233 text
				{Name: "Satzart 0210 580", Pos: 234, Len: 3},                                             // 234-236 text
				{Name: "Satzart 0220 580", Pos: 237, Len: 3},                                             // 237-239 text
				{Name: "Produktspezifische Antragsdaten 0372", Pos: 240, Len: 3},                         // 240-242 text
				{Name: "Produktspezifische Stammdaten 0600", Pos: 243, Len: 3},                           // 243-245 text
				{Name: "Leerstellen", Pos: 246, Len: 10, Filler: true},                                   // 246-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                    // 256 number, no decimals
			},
		},
		// Record type 0001, part 3, version 2.5. Described in the releases 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0001.htm
		{
			RecordType: "0001", Part: "3", PartPos: 256, Version: "2.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                      // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},                                                     // 10-39 text
				{Name: "Adressat", Pos: 40, Len: 30},                                                     // 40-69 text
				{Name: "Erstellungs-Datum, Zeitraum vom, Zeitraum bis", Pos: 70, Len: 16, Kind: Numeric}, // 70-85 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 86, Len: 10},                                 // 86-95 text
				{Name: "eVB-Nummer 0392", Pos: 96, Len: 3},                                               // 96-98 text
				{Name: "Fondsdatensatz - Leben 0230", Pos: 99, Len: 3},                                   // 99-101 text
				{Name: "Allgemeine Antragsdaten 0202", Pos: 102, Len: 3},                                 // 102-104 text
				{Name: "Unfallspezifische Antragsdaten 0222", Pos: 105, Len: 3},                          // 105-107 text
				{Name: "Unfall Leistungsarten 0230", Pos: 108, Len: 3},                                   // 108-110 text
				{Name: "Rabatte und Zuschläge 0390", Pos: 111, Len: 3},                                   // 111-113 text
				{Name: "Begleitdokumente und Signaturen 0342", Pos: 114, Len: 3},                         // 114-116 text
				{Name: "MIME-Datei 9951", Pos: 117, Len: 3},                                              // 117-119 text
				{Name: "Satzart 0210 560", Pos: 120, Len: 3},                                             // 120-122 text
				{Name: "Satzart 0220 560", Pos: 123, Len: 3},                                             // 123-125 text
				{Name: "Satzart 0210 570", Pos: 126, Len: 3},                                             // 126-128 text
				{Name: "Satzart 0220 570", Pos: 129, Len: 3},                                             // 129-131 text
				{Name: "Satzart 0210 684", Pos: 132, Len: 3},                                             // 132-134 text
				{Name: "Satzart 0220 684", Pos: 135, Len: 3},                                             // 135-137 text
				{Name: "KFZ - Wechselkennzeichen W-AKZ", Pos: 138, Len: 3},                               // 138-140 text
				{Name: "Verbundene Gebäude - Versicherte Sachen und Kosten", Pos: 141, Len: 3},           // 141-143 text
				{Name: "Leben/Rente-Leistungsarten", Pos: 144, Len: 3},                                   // 144-146 text
				{Name: "Leerstellen", Pos: 147, Len: 109, Filler: true},                                  // 147-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                    // 256 number, no decimals
			},
		},
		// Record type 0001, part 1, version 2.4. Described in the releases 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0001.htm
		{
			RecordType: "0001", Part: "1", PartPos: 256, Version: "2.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric}, // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},              // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},             // 10-39 text
				{Name: "Adressat", Pos: 40, Len: 30},             // 40-69 text
				// Supplement S12 at position 70 (release 2015, 2018): the page writes 2 values of 8 bytes as one field; split into 2 fields. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Zeitraum vom", Pos: 70, Len: 8, Kind: Date},                                            // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Zeitraum bis", Pos: 78, Len: 8, Kind: Date},                                            // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Geschäftsstelle/Vermittler", Pos: 86, Len: 10},                                         // 86-95 text
				{Name: "Satzart 0001", Pos: 96, Len: 3},                                                        // 96-98 text
				{Name: "Satzart 0100", Pos: 99, Len: 3},                                                        // 99-101 text
				{Name: "Satzart 0200", Pos: 102, Len: 3},                                                       // 102-104 text
				{Name: "Satzart 0210 050", Pos: 105, Len: 3},                                                   // 105-107 text
				{Name: "Satzart 0220 051", Pos: 108, Len: 3},                                                   // 108-110 text
				{Name: "Satzart 0220 052", Pos: 111, Len: 3},                                                   // 111-113 text
				{Name: "Satzart 0220 053", Pos: 114, Len: 3},                                                   // 114-116 text
				{Name: "Satzart 0220 054", Pos: 117, Len: 3},                                                   // 117-119 text
				{Name: "Satzart 0220 059", Pos: 120, Len: 3},                                                   // 120-122 text
				{Name: "Satzart 0210 040", Pos: 123, Len: 3},                                                   // 123-125 text
				{Name: "Satzart 0220 040", Pos: 126, Len: 3},                                                   // 126-128 text
				{Name: "Satzart 0210 030", Pos: 129, Len: 3},                                                   // 129-131 text
				{Name: "Satzart 0220 030", Pos: 132, Len: 3},                                                   // 132-134 text
				{Name: "Satzart 0210 010", Pos: 135, Len: 3},                                                   // 135-137 text
				{Name: "Satzart 0220 010", Pos: 138, Len: 3},                                                   // 138-140 text
				{Name: "Satzart 0210 130", Pos: 141, Len: 3},                                                   // 141-143 text
				{Name: "Satzart 0220 130", Pos: 144, Len: 3},                                                   // 144-146 text
				{Name: "Satzart 0210 110", Pos: 147, Len: 3},                                                   // 147-149 text
				{Name: "Satzart 0220 110", Pos: 150, Len: 3},                                                   // 150-152 text
				{Name: "Satzart 0210 140", Pos: 153, Len: 3},                                                   // 153-155 text
				{Name: "Satzart 0220 140", Pos: 156, Len: 3},                                                   // 156-158 text
				{Name: "Satzart 0210 020", Pos: 159, Len: 3},                                                   // 159-161 text
				{Name: "Satzart 0220 020", Pos: 162, Len: 3},                                                   // 162-164 text
				{Name: "Satzart 0210 070", Pos: 165, Len: 3},                                                   // 165-167 text
				{Name: "Satzart 0220 070", Pos: 168, Len: 3},                                                   // 168-170 text
				{Name: "Satzart 0210", Pos: 171, Len: 3},                                                       // 171-173 text
				{Name: "Satzart 0220", Pos: 174, Len: 3},                                                       // 174-176 text
				{Name: "Satzart 0210 510", Pos: 177, Len: 3},                                                   // 177-179 text
				{Name: "Satzart 0220 510", Pos: 180, Len: 3},                                                   // 180-182 text
				{Name: "Satzart 0210", Pos: 183, Len: 3},                                                       // 183-185 text
				{Name: "Satzart 0220", Pos: 186, Len: 3},                                                       // 186-188 text
				{Name: "Satzart 0210", Pos: 189, Len: 3},                                                       // 189-191 text
				{Name: "Satzart 0220", Pos: 192, Len: 3},                                                       // 192-194 text
				{Name: "Satzart 0250 Einzelanmeldung", Pos: 195, Len: 3},                                       // 195-197 text
				{Name: "Satzart 0260 Umsatzanmeldung", Pos: 198, Len: 3},                                       // 198-200 text
				{Name: "Satzart 0210", Pos: 201, Len: 3},                                                       // 201-203 text
				{Name: "Satzart 0220", Pos: 204, Len: 3},                                                       // 204-206 text
				{Name: "Kfz-Baustein", Pos: 207, Len: 3},                                                       // 207-209 text
				{Name: "Beteiligungs-Informationssatz Satzart 0300", Pos: 210, Len: 3},                         // 210-212 text
				{Name: "Allgemeine Inkasso-Daten Satzart 0400", Pos: 213, Len: 3},                              // 213-215 text
				{Name: "Inkasso Teilsparte Satzart 0410", Pos: 216, Len: 3},                                    // 216-218 text
				{Name: "Allgemeine Inkasso-Daten Satzart 0430", Pos: 219, Len: 3},                              // 219-221 text
				{Name: "Schadeninformationssatz Satzart 0500", Pos: 222, Len: 3},                               // 222-224 text
				{Name: "Nachsatz Satzart 9999", Pos: 225, Len: 3},                                              // 225-227 text
				{Name: "Versicherungsteuerabrechnungssatz gemäß EG-Richtlinie Satzart 0420", Pos: 228, Len: 3}, // 228-230 text
				{Name: "Inkasso Abrechnungssatz Transport Satzart 0450", Pos: 231, Len: 3},                     // 231-233 text
				{Name: "Schadenabrechnungssatz Satzart 0550", Pos: 234, Len: 3},                                // 234-236 text
				{Name: "Art des Absenders", Pos: 237, Len: 1, Table: "0001/1/54"},                              // 237 text, values in table 0001/1/54
				{Name: "Art des Adressaten", Pos: 238, Len: 1},                                                 // 238 text
				{Name: "VU-Abrechnungsstelle", Pos: 239, Len: 2},                                               // 239-240 text
				{Name: "Bestandsführende Geschäftsstelle", Pos: 241, Len: 2},                                   // 241-242 text
				{Name: "Klausel-Datensatz Satzart 0350", Pos: 243, Len: 3},                                     // 243-245 text
				{Name: "Leerstellen", Pos: 246, Len: 10, Filler: true},                                         // 246-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                          // 256 number, no decimals
			},
		},
		// Record type 0001, part 2, version 2.4. Described in the releases 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0001.htm
		{
			RecordType: "0001", Part: "2", PartPos: 256, Version: "2.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                      // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},                                                     // 10-39 text
				{Name: "Adressat", Pos: 40, Len: 30},                                                     // 40-69 text
				{Name: "Erstellungs-Datum, Zeitraum von, Zeitraum bis", Pos: 70, Len: 16, Kind: Numeric}, // 70-85 number, no decimals
				{Name: "Geschäftsstelle/Vermittler", Pos: 86, Len: 10},                                   // 86-95 text
				{Name: "Satzart 0211 050", Pos: 96, Len: 3},                                              // 96-98 text
				{Name: "Satzart 0221 051", Pos: 99, Len: 3},                                              // 99-101 text
				{Name: "Satzart 0221 052", Pos: 102, Len: 3},                                             // 102-104 text
				{Name: "Satzart 0221 053", Pos: 105, Len: 3},                                             // 105-107 text
				{Name: "Satzart 0221 054", Pos: 108, Len: 3},                                             // 108-110 text
				{Name: "Satzart 0221 059", Pos: 111, Len: 3},                                             // 111-113 text
				{Name: "Satzart 0221 055", Pos: 114, Len: 3},                                             // 114-116 text
				{Name: "Satzart 0211 040", Pos: 117, Len: 3},                                             // 117-119 text
				{Name: "Satzart 0221 040", Pos: 120, Len: 3},                                             // 120-122 text
				{Name: "Satzart 0221 030", Pos: 123, Len: 3},                                             // 123-125 text
				{Name: "Satzart 0211 010", Pos: 126, Len: 3},                                             // 126-128 text
				{Name: "Satzart 0221 010", Pos: 129, Len: 3},                                             // 129-131 text
				{Name: "Satzart 0211 130", Pos: 132, Len: 3},                                             // 132-134 text
				{Name: "Satzart 0221 130", Pos: 135, Len: 3},                                             // 135-137 text
				{Name: "Satzart 0211 110", Pos: 138, Len: 3},                                             // 138-140 text
				{Name: "Satzart 0221 110", Pos: 141, Len: 3},                                             // 141-143 text
				{Name: "Satzart 0211 140", Pos: 144, Len: 3},                                             // 144-146 text
				{Name: "Satzart 0221 140", Pos: 147, Len: 3},                                             // 147-149 text
				{Name: "Satzart 0221 070", Pos: 150, Len: 3},                                             // 150-152 text
				{Name: "Satzart 0211", Pos: 153, Len: 3},                                                 // 153-155 text
				{Name: "Satzart 0221", Pos: 156, Len: 3},                                                 // 156-158 text
				{Name: "Satzart 0221 510", Pos: 159, Len: 3},                                             // 159-161 text
				{Name: "Satzart 0211", Pos: 162, Len: 3},                                                 // 162-164 text
				{Name: "Satzart 0221", Pos: 165, Len: 3},                                                 // 165-167 text
				{Name: "Satzart 0211", Pos: 168, Len: 3},                                                 // 168-170 text
				{Name: "Satzart 0221", Pos: 171, Len: 3},                                                 // 171-173 text
				{Name: "Satzart 0251 Einzelanmeldung", Pos: 174, Len: 3},                                 // 174-176 text
				{Name: "Satzart 0211", Pos: 177, Len: 3},                                                 // 177-179 text
				{Name: "Satzart 0221", Pos: 180, Len: 3},                                                 // 180-182 text
				{Name: "Satzart 0210 550", Pos: 183, Len: 3},                                             // 183-185 text
				{Name: "Satzart 0220 550", Pos: 186, Len: 3},                                             // 186-188 text
				{Name: "Satzart 0270 550", Pos: 189, Len: 3},                                             // 189-191 text
				{Name: "Satzart 0280 550", Pos: 192, Len: 3},                                             // 192-194 text
				{Name: "Satzart 0291 550", Pos: 195, Len: 3},                                             // 195-197 text
				{Name: "Satzart 0292 550", Pos: 198, Len: 3},                                             // 198-200 text
				{Name: "Satzart 0293 550", Pos: 201, Len: 3},                                             // 201-203 text
				{Name: "Satzart 0294 550", Pos: 204, Len: 3},                                             // 204-206 text
				{Name: "Satzart 0295 550", Pos: 207, Len: 3},                                             // 207-209 text
				{Name: "Satzart 0052", Pos: 210, Len: 3},                                                 // 210-212 text
				{Name: "Satzart 0102", Pos: 213, Len: 3},                                                 // 213-215 text
				{Name: "Satzart 0212", Pos: 216, Len: 3},                                                 // 216-218 text
				{Name: "Satzart 0352", Pos: 219, Len: 3},                                                 // 219-221 text
				{Name: "Satzart 0362", Pos: 222, Len: 3},                                                 // 222-224 text
				{Name: "Satzart 0382", Pos: 225, Len: 3},                                                 // 225-227 text
				{Name: "Satzart 9950", Pos: 228, Len: 3},                                                 // 228-230 text
				{Name: "Satzart 9952", Pos: 231, Len: 3},                                                 // 231-233 text
				{Name: "Satzart 0210 580", Pos: 234, Len: 3},                                             // 234-236 text
				{Name: "Satzart 0220 580", Pos: 237, Len: 3},                                             // 237-239 text
				{Name: "Produktspezifische Antragsdaten 0372", Pos: 240, Len: 3},                         // 240-242 text
				{Name: "Produktspezifische Stammdaten 0600", Pos: 243, Len: 3},                           // 243-245 text
				{Name: "Leerstellen", Pos: 246, Len: 10, Filler: true},                                   // 246-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                    // 256 number, no decimals
			},
		},
		// Record type 0001, part 3, version 2.4. Described in the releases 2015, 2018.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2018/ds0001.htm
		{
			RecordType: "0001", Part: "3", PartPos: 256, Version: "2.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2018/ds0001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                      // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},                                                     // 10-39 text
				{Name: "Adressat", Pos: 40, Len: 30},                                                     // 40-69 text
				{Name: "Erstellungs-Datum, Zeitraum von, Zeitraum bis", Pos: 70, Len: 16, Kind: Numeric}, // 70-85 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 86, Len: 10},                                 // 86-95 text
				{Name: "eVB-Nummer 0392", Pos: 96, Len: 3},                                               // 96-98 text
				{Name: "Fondsdatensatz - Leben 0230", Pos: 99, Len: 3},                                   // 99-101 text
				{Name: "Allgemeine Antragsdaten 0202", Pos: 102, Len: 3},                                 // 102-104 text
				{Name: "Unfallspezifische Antragsdaten 0222", Pos: 105, Len: 3},                          // 105-107 text
				{Name: "Unfall Leistungsarten 0230", Pos: 108, Len: 3},                                   // 108-110 text
				{Name: "Rabatte und Zuschläge 0390", Pos: 111, Len: 3},                                   // 111-113 text
				{Name: "Begleitdokumente und Signaturen 0342", Pos: 114, Len: 3},                         // 114-116 text
				{Name: "MIME-Datei 9951", Pos: 117, Len: 3},                                              // 117-119 text
				{Name: "Satzart 0210 560", Pos: 120, Len: 3},                                             // 120-122 text
				{Name: "Satzart 0220 560", Pos: 123, Len: 3},                                             // 123-125 text
				{Name: "Satzart 0210 570", Pos: 126, Len: 3},                                             // 126-128 text
				{Name: "Satzart 0220 570", Pos: 129, Len: 3},                                             // 129-131 text
				{Name: "Satzart 0210 684", Pos: 132, Len: 3},                                             // 132-134 text
				{Name: "Satzart 0220 684", Pos: 135, Len: 3},                                             // 135-137 text
				{Name: "KFZ - Wechselkennzeichen W-AKZ", Pos: 138, Len: 3},                               // 138-140 text
				{Name: "Verbundene Gebäude - Versicherte Sachen und Kosten", Pos: 141, Len: 3},           // 141-143 text
				{Name: "Leben/Rente-Leistungsarten", Pos: 144, Len: 3},                                   // 144-146 text
				{Name: "Leerstellen", Pos: 147, Len: 109, Filler: true},                                  // 147-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                    // 256 number, no decimals
			},
		},
		// Record type 0001, part 1, version 2.3. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0001.htm
		{
			RecordType: "0001", Part: "1", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric}, // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},              // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},             // 10-39 text
				{Name: "Adressat", Pos: 40, Len: 30},             // 40-69 text
				// Supplement S12 at position 70 (release 2013): the page writes 2 values of 8 bytes as one field; split into 2 fields. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Zeitraum vom", Pos: 70, Len: 8, Kind: Date},                                            // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Zeitraum bis", Pos: 78, Len: 8, Kind: Date},                                            // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Geschäftsstelle/Vermittler", Pos: 86, Len: 10},                                         // 86-95 text
				{Name: "Satzart 0001", Pos: 96, Len: 3},                                                        // 96-98 text
				{Name: "Satzart 0100", Pos: 99, Len: 3},                                                        // 99-101 text
				{Name: "Satzart 0200", Pos: 102, Len: 3},                                                       // 102-104 text
				{Name: "Satzart 0210 050", Pos: 105, Len: 3},                                                   // 105-107 text
				{Name: "Satzart 0220 051", Pos: 108, Len: 3},                                                   // 108-110 text
				{Name: "Satzart 0220 052", Pos: 111, Len: 3},                                                   // 111-113 text
				{Name: "Satzart 0220 053", Pos: 114, Len: 3},                                                   // 114-116 text
				{Name: "Satzart 0220 054", Pos: 117, Len: 3},                                                   // 117-119 text
				{Name: "Satzart 0220 059", Pos: 120, Len: 3},                                                   // 120-122 text
				{Name: "Satzart 0210 040", Pos: 123, Len: 3},                                                   // 123-125 text
				{Name: "Satzart 0220 040", Pos: 126, Len: 3},                                                   // 126-128 text
				{Name: "Satzart 0210 030", Pos: 129, Len: 3},                                                   // 129-131 text
				{Name: "Satzart 0220 030", Pos: 132, Len: 3},                                                   // 132-134 text
				{Name: "Satzart 0210 010", Pos: 135, Len: 3},                                                   // 135-137 text
				{Name: "Satzart 0220 010", Pos: 138, Len: 3},                                                   // 138-140 text
				{Name: "Satzart 0210 130", Pos: 141, Len: 3},                                                   // 141-143 text
				{Name: "Satzart 0220 130", Pos: 144, Len: 3},                                                   // 144-146 text
				{Name: "Satzart 0210 110", Pos: 147, Len: 3},                                                   // 147-149 text
				{Name: "Satzart 0220 110", Pos: 150, Len: 3},                                                   // 150-152 text
				{Name: "Satzart 0210 140", Pos: 153, Len: 3},                                                   // 153-155 text
				{Name: "Satzart 0220 140", Pos: 156, Len: 3},                                                   // 156-158 text
				{Name: "Satzart 0210 020", Pos: 159, Len: 3},                                                   // 159-161 text
				{Name: "Satzart 0220 020", Pos: 162, Len: 3},                                                   // 162-164 text
				{Name: "Satzart 0210 070", Pos: 165, Len: 3},                                                   // 165-167 text
				{Name: "Satzart 0220 070", Pos: 168, Len: 3},                                                   // 168-170 text
				{Name: "Satzart 0210", Pos: 171, Len: 3},                                                       // 171-173 text
				{Name: "Satzart 0220", Pos: 174, Len: 3},                                                       // 174-176 text
				{Name: "Satzart 0210 510", Pos: 177, Len: 3},                                                   // 177-179 text
				{Name: "Satzart 0220 510", Pos: 180, Len: 3},                                                   // 180-182 text
				{Name: "Satzart 0210", Pos: 183, Len: 3},                                                       // 183-185 text
				{Name: "Satzart 0220", Pos: 186, Len: 3},                                                       // 186-188 text
				{Name: "Satzart 0210", Pos: 189, Len: 3},                                                       // 189-191 text
				{Name: "Satzart 0220", Pos: 192, Len: 3},                                                       // 192-194 text
				{Name: "Satzart 0250 Einzelanmeldung", Pos: 195, Len: 3},                                       // 195-197 text
				{Name: "Satzart 0260 Umsatzanmeldung", Pos: 198, Len: 3},                                       // 198-200 text
				{Name: "Satzart 0210", Pos: 201, Len: 3},                                                       // 201-203 text
				{Name: "Satzart 0220", Pos: 204, Len: 3},                                                       // 204-206 text
				{Name: "Kfz-Baustein", Pos: 207, Len: 3},                                                       // 207-209 text
				{Name: "Beteiligungs-Informationssatz Satzart 0300", Pos: 210, Len: 3},                         // 210-212 text
				{Name: "Allgemeine Inkasso-Daten Satzart 0400", Pos: 213, Len: 3},                              // 213-215 text
				{Name: "Inkasso Teilsparte Satzart 0410", Pos: 216, Len: 3},                                    // 216-218 text
				{Name: "Allgemeine Inkasso-Daten Satzart 0430", Pos: 219, Len: 3},                              // 219-221 text
				{Name: "Schadeninformationssatz Satzart 0500", Pos: 222, Len: 3},                               // 222-224 text
				{Name: "Nachsatz Satzart 9999", Pos: 225, Len: 3},                                              // 225-227 text
				{Name: "Versicherungsteuerabrechnungssatz gemäß EG-Richtlinie Satzart 0420", Pos: 228, Len: 3}, // 228-230 text
				{Name: "Inkasso Abrechnungssatz Transport Satzart 0450", Pos: 231, Len: 3},                     // 231-233 text
				{Name: "Schadenabrechnungssatz Satzart 0550", Pos: 234, Len: 3},                                // 234-236 text
				{Name: "Art des Absenders", Pos: 237, Len: 1, Table: "0001/1/54"},                              // 237 text, values in table 0001/1/54
				{Name: "Art des Adressaten", Pos: 238, Len: 1},                                                 // 238 text
				{Name: "VU-Abrechnungsstelle", Pos: 239, Len: 2},                                               // 239-240 text
				{Name: "Bestandsführende Geschäftsstelle", Pos: 241, Len: 2},                                   // 241-242 text
				{Name: "Klausel-Datensatz Satzart 0350", Pos: 243, Len: 3},                                     // 243-245 text
				{Name: "Leerstellen", Pos: 246, Len: 10, Filler: true},                                         // 246-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                          // 256 number, no decimals
			},
		},
		// Record type 0001, part 2, version 2.3. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0001.htm
		{
			RecordType: "0001", Part: "2", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                      // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},                                                     // 10-39 text
				{Name: "Adressat", Pos: 40, Len: 30},                                                     // 40-69 text
				{Name: "Erstellungs-Datum, Zeitraum von, Zeitraum bis", Pos: 70, Len: 16, Kind: Numeric}, // 70-85 number, no decimals
				{Name: "Geschäftsstelle/Vermittler", Pos: 86, Len: 10},                                   // 86-95 text
				{Name: "Satzart 0211 050", Pos: 96, Len: 3},                                              // 96-98 text
				{Name: "Satzart 0221 051", Pos: 99, Len: 3},                                              // 99-101 text
				{Name: "Satzart 0221 052", Pos: 102, Len: 3},                                             // 102-104 text
				{Name: "Satzart 0221 053", Pos: 105, Len: 3},                                             // 105-107 text
				{Name: "Satzart 0221 054", Pos: 108, Len: 3},                                             // 108-110 text
				{Name: "Satzart 0221 059", Pos: 111, Len: 3},                                             // 111-113 text
				{Name: "Satzart 0221 055", Pos: 114, Len: 3},                                             // 114-116 text
				{Name: "Satzart 0211 040", Pos: 117, Len: 3},                                             // 117-119 text
				{Name: "Satzart 0221 040", Pos: 120, Len: 3},                                             // 120-122 text
				{Name: "Satzart 0221 030", Pos: 123, Len: 3},                                             // 123-125 text
				{Name: "Satzart 0211 010", Pos: 126, Len: 3},                                             // 126-128 text
				{Name: "Satzart 0221 010", Pos: 129, Len: 3},                                             // 129-131 text
				{Name: "Satzart 0211 130", Pos: 132, Len: 3},                                             // 132-134 text
				{Name: "Satzart 0221 130", Pos: 135, Len: 3},                                             // 135-137 text
				{Name: "Satzart 0211 110", Pos: 138, Len: 3},                                             // 138-140 text
				{Name: "Satzart 0221 110", Pos: 141, Len: 3},                                             // 141-143 text
				{Name: "Satzart 0211 140", Pos: 144, Len: 3},                                             // 144-146 text
				{Name: "Satzart 0221 140", Pos: 147, Len: 3},                                             // 147-149 text
				{Name: "Satzart 0221 070", Pos: 150, Len: 3},                                             // 150-152 text
				{Name: "Satzart 0211", Pos: 153, Len: 3},                                                 // 153-155 text
				{Name: "Satzart 0221", Pos: 156, Len: 3},                                                 // 156-158 text
				{Name: "Satzart 0221 510", Pos: 159, Len: 3},                                             // 159-161 text
				{Name: "Satzart 0211", Pos: 162, Len: 3},                                                 // 162-164 text
				{Name: "Satzart 0221", Pos: 165, Len: 3},                                                 // 165-167 text
				{Name: "Satzart 0211", Pos: 168, Len: 3},                                                 // 168-170 text
				{Name: "Satzart 0221", Pos: 171, Len: 3},                                                 // 171-173 text
				{Name: "Satzart 0251 Einzelanmeldung", Pos: 174, Len: 3},                                 // 174-176 text
				{Name: "Satzart 0211", Pos: 177, Len: 3},                                                 // 177-179 text
				{Name: "Satzart 0221", Pos: 180, Len: 3},                                                 // 180-182 text
				{Name: "Satzart 0210 550", Pos: 183, Len: 3},                                             // 183-185 text
				{Name: "Satzart 0220 550", Pos: 186, Len: 3},                                             // 186-188 text
				{Name: "Satzart 0270 550", Pos: 189, Len: 3},                                             // 189-191 text
				{Name: "Satzart 0280 550", Pos: 192, Len: 3},                                             // 192-194 text
				{Name: "Satzart 0291 550", Pos: 195, Len: 3},                                             // 195-197 text
				{Name: "Satzart 0292 550", Pos: 198, Len: 3},                                             // 198-200 text
				{Name: "Satzart 0293 550", Pos: 201, Len: 3},                                             // 201-203 text
				{Name: "Satzart 0294 550", Pos: 204, Len: 3},                                             // 204-206 text
				{Name: "Satzart 0295 550", Pos: 207, Len: 3},                                             // 207-209 text
				{Name: "Satzart 0052", Pos: 210, Len: 3},                                                 // 210-212 text
				{Name: "Satzart 0102", Pos: 213, Len: 3},                                                 // 213-215 text
				{Name: "Satzart 0212", Pos: 216, Len: 3},                                                 // 216-218 text
				{Name: "Satzart 0352", Pos: 219, Len: 3},                                                 // 219-221 text
				{Name: "Satzart 0362", Pos: 222, Len: 3},                                                 // 222-224 text
				{Name: "Satzart 0382", Pos: 225, Len: 3},                                                 // 225-227 text
				{Name: "Satzart 9950", Pos: 228, Len: 3},                                                 // 228-230 text
				{Name: "Satzart 9952", Pos: 231, Len: 3},                                                 // 231-233 text
				{Name: "Satzart 0210 580", Pos: 234, Len: 3},                                             // 234-236 text
				{Name: "Satzart 0220 580", Pos: 237, Len: 3},                                             // 237-239 text
				{Name: "Produktspezifische Antragsdaten 0372", Pos: 240, Len: 3},                         // 240-242 text
				{Name: "Produktspezifische Stammdaten 0600", Pos: 243, Len: 3},                           // 243-245 text
				{Name: "Leerstellen", Pos: 246, Len: 10, Filler: true},                                   // 246-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                    // 256 number, no decimals
			},
		},
		// Record type 0001, part 3, version 2.3. Described in the releases 2013.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2013/ds0001.htm
		{
			RecordType: "0001", Part: "3", PartPos: 256, Version: "2.3",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2013/ds0001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                      // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},                                                     // 10-39 text
				{Name: "Adressat", Pos: 40, Len: 30},                                                     // 40-69 text
				{Name: "Erstellungs-Datum, Zeitraum von, Zeitraum bis", Pos: 70, Len: 16, Kind: Numeric}, // 70-85 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 86, Len: 10},                                 // 86-95 text
				{Name: "eVB-Nummer 0392", Pos: 96, Len: 3},                                               // 96-98 text
				{Name: "Fondsdatensatz - Leben 0230", Pos: 99, Len: 3},                                   // 99-101 text
				{Name: "Allgemeine Antragsdaten 0202", Pos: 102, Len: 3},                                 // 102-104 text
				{Name: "Unfallspezifische Antragsdaten 0222", Pos: 105, Len: 3},                          // 105-107 text
				{Name: "Unfall Leistungsarten 0230", Pos: 108, Len: 3},                                   // 108-110 text
				{Name: "Rabatte und Zuschläge 0390", Pos: 111, Len: 3},                                   // 111-113 text
				{Name: "Begleitdokumente und Signaturen 0342", Pos: 114, Len: 3},                         // 114-116 text
				{Name: "MIME-Datei 9951", Pos: 117, Len: 3},                                              // 117-119 text
				{Name: "Satzart 0210 560", Pos: 120, Len: 3},                                             // 120-122 text
				{Name: "Satzart 0220 560", Pos: 123, Len: 3},                                             // 123-125 text
				{Name: "Satzart 0210 570", Pos: 126, Len: 3},                                             // 126-128 text
				{Name: "Satzart 0220 570", Pos: 129, Len: 3},                                             // 129-131 text
				{Name: "Satzart 0210 684", Pos: 132, Len: 3},                                             // 132-134 text
				{Name: "Satzart 0220 684", Pos: 135, Len: 3},                                             // 135-137 text
				{Name: "KFZ - Wechselkennzeichen W-AKZ", Pos: 138, Len: 3},                               // 138-140 text
				{Name: "Verbundene Gebäude - Versicherte Sachen und Kosten", Pos: 141, Len: 3},           // 141-143 text
				{Name: "Leerstellen", Pos: 144, Len: 112, Filler: true},                                  // 144-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                    // 256 number, no decimals
			},
		},
		// Record type 0001, part 1, version 2.2. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0001.htm
		{
			RecordType: "0001", Part: "1", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric}, // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},              // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},             // 10-39 text
				{Name: "Adressat", Pos: 40, Len: 30},             // 40-69 text
				// Supplement S12 at position 70 (release 2009): the page writes 2 values of 8 bytes as one field; split into 2 fields. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Zeitraum vom", Pos: 70, Len: 8, Kind: Date},                                            // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Zeitraum bis", Pos: 78, Len: 8, Kind: Date},                                            // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Geschäftsstelle/Vermittler", Pos: 86, Len: 10},                                         // 86-95 text
				{Name: "Satzart 0001", Pos: 96, Len: 3},                                                        // 96-98 text
				{Name: "Satzart 0100", Pos: 99, Len: 3},                                                        // 99-101 text
				{Name: "Satzart 0200", Pos: 102, Len: 3},                                                       // 102-104 text
				{Name: "Satzart 0210 050", Pos: 105, Len: 3},                                                   // 105-107 text
				{Name: "Satzart 0220 051", Pos: 108, Len: 3},                                                   // 108-110 text
				{Name: "Satzart 0220 052", Pos: 111, Len: 3},                                                   // 111-113 text
				{Name: "Satzart 0220 053", Pos: 114, Len: 3},                                                   // 114-116 text
				{Name: "Satzart 0220 054", Pos: 117, Len: 3},                                                   // 117-119 text
				{Name: "Satzart 0220 059", Pos: 120, Len: 3},                                                   // 120-122 text
				{Name: "Satzart 0210 040", Pos: 123, Len: 3},                                                   // 123-125 text
				{Name: "Satzart 0220 040", Pos: 126, Len: 3},                                                   // 126-128 text
				{Name: "Satzart 0210 030", Pos: 129, Len: 3},                                                   // 129-131 text
				{Name: "Satzart 0220 030", Pos: 132, Len: 3},                                                   // 132-134 text
				{Name: "Satzart 0210 010", Pos: 135, Len: 3},                                                   // 135-137 text
				{Name: "Satzart 0220 010", Pos: 138, Len: 3},                                                   // 138-140 text
				{Name: "Satzart 0210 130", Pos: 141, Len: 3},                                                   // 141-143 text
				{Name: "Satzart 0220 130", Pos: 144, Len: 3},                                                   // 144-146 text
				{Name: "Satzart 0210 110", Pos: 147, Len: 3},                                                   // 147-149 text
				{Name: "Satzart 0220 110", Pos: 150, Len: 3},                                                   // 150-152 text
				{Name: "Satzart 0210 140", Pos: 153, Len: 3},                                                   // 153-155 text
				{Name: "Satzart 0220 140", Pos: 156, Len: 3},                                                   // 156-158 text
				{Name: "Satzart 0210 020", Pos: 159, Len: 3},                                                   // 159-161 text
				{Name: "Satzart 0220 020", Pos: 162, Len: 3},                                                   // 162-164 text
				{Name: "Satzart 0210 070", Pos: 165, Len: 3},                                                   // 165-167 text
				{Name: "Satzart 0220 070", Pos: 168, Len: 3},                                                   // 168-170 text
				{Name: "Satzart 0210", Pos: 171, Len: 3},                                                       // 171-173 text
				{Name: "Satzart 0220", Pos: 174, Len: 3},                                                       // 174-176 text
				{Name: "Satzart 0210 510", Pos: 177, Len: 3},                                                   // 177-179 text
				{Name: "Satzart 0220 510", Pos: 180, Len: 3},                                                   // 180-182 text
				{Name: "Satzart 0210", Pos: 183, Len: 3},                                                       // 183-185 text
				{Name: "Satzart 0220", Pos: 186, Len: 3},                                                       // 186-188 text
				{Name: "Satzart 0210", Pos: 189, Len: 3},                                                       // 189-191 text
				{Name: "Satzart 0220", Pos: 192, Len: 3},                                                       // 192-194 text
				{Name: "Satzart 0250 Einzelanmeldung", Pos: 195, Len: 3},                                       // 195-197 text
				{Name: "Satzart 0260 Umsatzanmeldung", Pos: 198, Len: 3},                                       // 198-200 text
				{Name: "Satzart 0210", Pos: 201, Len: 3},                                                       // 201-203 text
				{Name: "Satzart 0220", Pos: 204, Len: 3},                                                       // 204-206 text
				{Name: "Kfz-Baustein", Pos: 207, Len: 3},                                                       // 207-209 text
				{Name: "Beteiligungs-Informationssatz Satzart 0300", Pos: 210, Len: 3},                         // 210-212 text
				{Name: "Allgemeine Inkasso-Daten Satzart 0400", Pos: 213, Len: 3},                              // 213-215 text
				{Name: "Inkasso Teilsparte Satzart 0410", Pos: 216, Len: 3},                                    // 216-218 text
				{Name: "Allgemeine Inkasso-Daten Satzart 0430", Pos: 219, Len: 3},                              // 219-221 text
				{Name: "Schadeninformationssatz Satzart 0500", Pos: 222, Len: 3},                               // 222-224 text
				{Name: "Nachsatz Satzart 9999", Pos: 225, Len: 3},                                              // 225-227 text
				{Name: "Versicherungsteuerabrechnungssatz gemäß EG-Richtlinie Satzart 0420", Pos: 228, Len: 3}, // 228-230 text
				{Name: "Inkasso Abrechnungssatz Transport Satzart 0450", Pos: 231, Len: 3},                     // 231-233 text
				{Name: "Schadenabrechnungssatz Satzart 0550", Pos: 234, Len: 3},                                // 234-236 text
				{Name: "Art des Absenders", Pos: 237, Len: 1, Table: "0001/1/54"},                              // 237 text, values in table 0001/1/54
				{Name: "Art des Adressaten", Pos: 238, Len: 1},                                                 // 238 text
				{Name: "VU-Abrechnungsstelle", Pos: 239, Len: 2},                                               // 239-240 text
				{Name: "Bestandsführende Geschäftsstelle", Pos: 241, Len: 2},                                   // 241-242 text
				{Name: "Klausel-Datensatz Satzart 0350", Pos: 243, Len: 3},                                     // 243-245 text
				{Name: "Leerstellen", Pos: 246, Len: 10, Filler: true},                                         // 246-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                          // 256 number, no decimals
			},
		},
		// Record type 0001, part 2, version 2.2. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0001.htm
		{
			RecordType: "0001", Part: "2", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                      // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},                                                     // 10-39 text
				{Name: "Adressat", Pos: 40, Len: 30},                                                     // 40-69 text
				{Name: "Erstellungs-Datum, Zeitraum von, Zeitraum bis", Pos: 70, Len: 16, Kind: Numeric}, // 70-85 number, no decimals
				{Name: "Geschäftsstelle/Vermittler", Pos: 86, Len: 10},                                   // 86-95 text
				{Name: "Satzart 0211 050", Pos: 96, Len: 3},                                              // 96-98 text
				{Name: "Satzart 0221 051", Pos: 99, Len: 3},                                              // 99-101 text
				{Name: "Satzart 0221 052", Pos: 102, Len: 3},                                             // 102-104 text
				{Name: "Satzart 0221 053", Pos: 105, Len: 3},                                             // 105-107 text
				{Name: "Satzart 0221 054", Pos: 108, Len: 3},                                             // 108-110 text
				{Name: "Satzart 0221 059", Pos: 111, Len: 3},                                             // 111-113 text
				{Name: "Satzart 0221 055", Pos: 114, Len: 3},                                             // 114-116 text
				{Name: "Satzart 0211 040", Pos: 117, Len: 3},                                             // 117-119 text
				{Name: "Satzart 0221 040", Pos: 120, Len: 3},                                             // 120-122 text
				{Name: "Satzart 0221 030", Pos: 123, Len: 3},                                             // 123-125 text
				{Name: "Satzart 0211 010", Pos: 126, Len: 3},                                             // 126-128 text
				{Name: "Satzart 0221 010", Pos: 129, Len: 3},                                             // 129-131 text
				{Name: "Satzart 0211 130", Pos: 132, Len: 3},                                             // 132-134 text
				{Name: "Satzart 0221 130", Pos: 135, Len: 3},                                             // 135-137 text
				{Name: "Satzart 0211 110", Pos: 138, Len: 3},                                             // 138-140 text
				{Name: "Satzart 0221 110", Pos: 141, Len: 3},                                             // 141-143 text
				{Name: "Satzart 0211 140", Pos: 144, Len: 3},                                             // 144-146 text
				{Name: "Satzart 0221 140", Pos: 147, Len: 3},                                             // 147-149 text
				{Name: "Satzart 0221 070", Pos: 150, Len: 3},                                             // 150-152 text
				{Name: "Satzart 0211", Pos: 153, Len: 3},                                                 // 153-155 text
				{Name: "Satzart 0221", Pos: 156, Len: 3},                                                 // 156-158 text
				{Name: "Satzart 0221 510", Pos: 159, Len: 3},                                             // 159-161 text
				{Name: "Satzart 0211", Pos: 162, Len: 3},                                                 // 162-164 text
				{Name: "Satzart 0221", Pos: 165, Len: 3},                                                 // 165-167 text
				{Name: "Satzart 0211", Pos: 168, Len: 3},                                                 // 168-170 text
				{Name: "Satzart 0221", Pos: 171, Len: 3},                                                 // 171-173 text
				{Name: "Satzart 0251 Einzelanmeldung", Pos: 174, Len: 3},                                 // 174-176 text
				{Name: "Satzart 0211", Pos: 177, Len: 3},                                                 // 177-179 text
				{Name: "Satzart 0221", Pos: 180, Len: 3},                                                 // 180-182 text
				{Name: "Satzart 0210 550", Pos: 183, Len: 3},                                             // 183-185 text
				{Name: "Satzart 0220 550", Pos: 186, Len: 3},                                             // 186-188 text
				{Name: "Satzart 0270 550", Pos: 189, Len: 3},                                             // 189-191 text
				{Name: "Satzart 0280 550", Pos: 192, Len: 3},                                             // 192-194 text
				{Name: "Satzart 0291 550", Pos: 195, Len: 3},                                             // 195-197 text
				{Name: "Satzart 0292 550", Pos: 198, Len: 3},                                             // 198-200 text
				{Name: "Satzart 0293 550", Pos: 201, Len: 3},                                             // 201-203 text
				{Name: "Satzart 0294 550", Pos: 204, Len: 3},                                             // 204-206 text
				{Name: "Satzart 0295 550", Pos: 207, Len: 3},                                             // 207-209 text
				{Name: "Satzart 0052", Pos: 210, Len: 3},                                                 // 210-212 text
				{Name: "Satzart 0102", Pos: 213, Len: 3},                                                 // 213-215 text
				{Name: "Satzart 0212", Pos: 216, Len: 3},                                                 // 216-218 text
				{Name: "Satzart 0352", Pos: 219, Len: 3},                                                 // 219-221 text
				{Name: "Satzart 0362", Pos: 222, Len: 3},                                                 // 222-224 text
				{Name: "Satzart 0382", Pos: 225, Len: 3},                                                 // 225-227 text
				{Name: "Satzart 9950", Pos: 228, Len: 3},                                                 // 228-230 text
				{Name: "Satzart 9952", Pos: 231, Len: 3},                                                 // 231-233 text
				{Name: "Satzart 0210 580", Pos: 234, Len: 3},                                             // 234-236 text
				{Name: "Satzart 0220 580", Pos: 237, Len: 3},                                             // 237-239 text
				{Name: "Produktspezifische Antragsdaten 0372", Pos: 240, Len: 3},                         // 240-242 text
				{Name: "Produktspezifische Stammdaten 0600", Pos: 243, Len: 3},                           // 243-245 text
				{Name: "Leerstellen", Pos: 246, Len: 10, Filler: true},                                   // 246-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                    // 256 number, no decimals
			},
		},
		// Record type 0001, part 3, version 2.2. Described in the releases 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0001.htm
		{
			RecordType: "0001", Part: "3", PartPos: 256, Version: "2.2",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                      // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},                                                     // 10-39 text
				{Name: "Adressat", Pos: 40, Len: 30},                                                     // 40-69 text
				{Name: "Erstellungs-Datum, Zeitraum von, Zeitraum bis", Pos: 70, Len: 16, Kind: Numeric}, // 70-85 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 86, Len: 10},                                 // 86-95 text
				{Name: "eVB-Nummer 0392", Pos: 96, Len: 3},                                               // 96-98 text
				{Name: "Fondsdatensatz - Leben 0230", Pos: 99, Len: 3},                                   // 99-101 text
				{Name: "Allgemeine Antragsdaten 0202", Pos: 102, Len: 3},                                 // 102-104 text
				{Name: "Unfallspezifische Antragsdaten 0222", Pos: 105, Len: 3},                          // 105-107 text
				{Name: "Unfall Leistungsarten 0230", Pos: 108, Len: 3},                                   // 108-110 text
				{Name: "Rabatte und Zuschläge 0390", Pos: 111, Len: 3},                                   // 111-113 text
				{Name: "Begleitdokumente und Signaturen 0342", Pos: 114, Len: 3},                         // 114-116 text
				{Name: "MIME-Datei 9951", Pos: 117, Len: 3},                                              // 117-119 text
				{Name: "Satzart 0210 560", Pos: 120, Len: 3},                                             // 120-122 text
				{Name: "Satzart 0220 560", Pos: 123, Len: 3},                                             // 123-125 text
				{Name: "Satzart 0210 570", Pos: 126, Len: 3},                                             // 126-128 text
				{Name: "Satzart 0220 570", Pos: 129, Len: 3},                                             // 129-131 text
				{Name: "Satzart 0210 684", Pos: 132, Len: 3},                                             // 132-134 text
				{Name: "Satzart 0220 684", Pos: 135, Len: 3},                                             // 135-137 text
				{Name: "Leerstellen", Pos: 138, Len: 118, Filler: true},                                  // 138-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                    // 256 number, no decimals
			},
		},
		// Record type 0001, part 1, version 2.1. Described in the releases 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0001.htm
		{
			RecordType: "0001", Part: "1", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric}, // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},              // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},             // 10-39 text
				{Name: "Adressat", Pos: 40, Len: 30},             // 40-69 text
				// Supplement S12 at position 70 (release 2007): the page writes 2 values of 8 bytes as one field; split into 2 fields. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Zeitraum vom", Pos: 70, Len: 8, Kind: Date},                                            // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Zeitraum bis", Pos: 78, Len: 8, Kind: Date},                                            // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Geschäftsstelle/Vermittler", Pos: 86, Len: 10},                                         // 86-95 text
				{Name: "Satzart 0001", Pos: 96, Len: 3},                                                        // 96-98 text
				{Name: "Satzart 0100", Pos: 99, Len: 3},                                                        // 99-101 text
				{Name: "Satzart 0200", Pos: 102, Len: 3},                                                       // 102-104 text
				{Name: "Satzart 0210 050", Pos: 105, Len: 3},                                                   // 105-107 text
				{Name: "Satzart 0220 051", Pos: 108, Len: 3},                                                   // 108-110 text
				{Name: "Satzart 0220 052", Pos: 111, Len: 3},                                                   // 111-113 text
				{Name: "Satzart 0220 053", Pos: 114, Len: 3},                                                   // 114-116 text
				{Name: "Satzart 0220 054", Pos: 117, Len: 3},                                                   // 117-119 text
				{Name: "Satzart 0220 059", Pos: 120, Len: 3},                                                   // 120-122 text
				{Name: "Satzart 0210 040", Pos: 123, Len: 3},                                                   // 123-125 text
				{Name: "Satzart 0220 040", Pos: 126, Len: 3},                                                   // 126-128 text
				{Name: "Satzart 0210 030", Pos: 129, Len: 3},                                                   // 129-131 text
				{Name: "Satzart 0220 030", Pos: 132, Len: 3},                                                   // 132-134 text
				{Name: "Satzart 0210 010", Pos: 135, Len: 3},                                                   // 135-137 text
				{Name: "Satzart 0220 010", Pos: 138, Len: 3},                                                   // 138-140 text
				{Name: "Satzart 0210 130", Pos: 141, Len: 3},                                                   // 141-143 text
				{Name: "Satzart 0220 130", Pos: 144, Len: 3},                                                   // 144-146 text
				{Name: "Satzart 0210 110", Pos: 147, Len: 3},                                                   // 147-149 text
				{Name: "Satzart 0220 110", Pos: 150, Len: 3},                                                   // 150-152 text
				{Name: "Satzart 0210 140", Pos: 153, Len: 3},                                                   // 153-155 text
				{Name: "Satzart 0220 140", Pos: 156, Len: 3},                                                   // 156-158 text
				{Name: "Satzart 0210 020", Pos: 159, Len: 3},                                                   // 159-161 text
				{Name: "Satzart 0220 020", Pos: 162, Len: 3},                                                   // 162-164 text
				{Name: "Satzart 0210 070", Pos: 165, Len: 3},                                                   // 165-167 text
				{Name: "Satzart 0220 070", Pos: 168, Len: 3},                                                   // 168-170 text
				{Name: "Satzart 0210", Pos: 171, Len: 3},                                                       // 171-173 text
				{Name: "Satzart 0220", Pos: 174, Len: 3},                                                       // 174-176 text
				{Name: "Satzart 0210 510", Pos: 177, Len: 3},                                                   // 177-179 text
				{Name: "Satzart 0220 510", Pos: 180, Len: 3},                                                   // 180-182 text
				{Name: "Satzart 0210", Pos: 183, Len: 3},                                                       // 183-185 text
				{Name: "Satzart 0220", Pos: 186, Len: 3},                                                       // 186-188 text
				{Name: "Satzart 0210", Pos: 189, Len: 3},                                                       // 189-191 text
				{Name: "Satzart 0220", Pos: 192, Len: 3},                                                       // 192-194 text
				{Name: "Satzart 0250 Einzelanmeldung", Pos: 195, Len: 3},                                       // 195-197 text
				{Name: "Satzart 0260 Umsatzanmeldung", Pos: 198, Len: 3},                                       // 198-200 text
				{Name: "Satzart 0210", Pos: 201, Len: 3},                                                       // 201-203 text
				{Name: "Satzart 0220", Pos: 204, Len: 3},                                                       // 204-206 text
				{Name: "Kfz-Baustein", Pos: 207, Len: 3},                                                       // 207-209 text
				{Name: "Beteiligungs-Informationssatz Satzart 0300", Pos: 210, Len: 3},                         // 210-212 text
				{Name: "Allgemeine Inkasso-Daten Satzart 0400", Pos: 213, Len: 3},                              // 213-215 text
				{Name: "Inkasso Teilsparte Satzart 0410", Pos: 216, Len: 3},                                    // 216-218 text
				{Name: "Allgemeine Inkasso-Daten Satzart 0430", Pos: 219, Len: 3},                              // 219-221 text
				{Name: "Schadeninformationssatz Satzart 0500", Pos: 222, Len: 3},                               // 222-224 text
				{Name: "Nachsatz Satzart 9999", Pos: 225, Len: 3},                                              // 225-227 text
				{Name: "Versicherungsteuerabrechnungssatz gemäß EG-Richtlinie Satzart 0420", Pos: 228, Len: 3}, // 228-230 text
				{Name: "Inkasso Abrechnungssatz Transport Satzart 0450", Pos: 231, Len: 3},                     // 231-233 text
				{Name: "Schadenabrechnungssatz Satzart 0550", Pos: 234, Len: 3},                                // 234-236 text
				{Name: "Art des Absenders", Pos: 237, Len: 1, Table: "0001/1/54"},                              // 237 text, values in table 0001/1/54
				{Name: "Art des Adressaten", Pos: 238, Len: 1},                                                 // 238 text
				{Name: "VU-Abrechnungsstelle", Pos: 239, Len: 2},                                               // 239-240 text
				{Name: "Bestandsführende Geschäftsstelle", Pos: 241, Len: 2},                                   // 241-242 text
				{Name: "Klausel-Datensatz Satzart 0350", Pos: 243, Len: 3},                                     // 243-245 text
				{Name: "Leerstellen", Pos: 246, Len: 10, Filler: true},                                         // 246-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                          // 256 number, no decimals
			},
		},
		// Record type 0001, part 2, version 2.1. Described in the releases 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0001.htm
		{
			RecordType: "0001", Part: "2", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                      // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},                                                     // 10-39 text
				{Name: "Adressat", Pos: 40, Len: 30},                                                     // 40-69 text
				{Name: "Erstellungs-Datum, Zeitraum von, Zeitraum bis", Pos: 70, Len: 16, Kind: Numeric}, // 70-85 number, no decimals
				{Name: "Geschäftsstelle/Vermittler", Pos: 86, Len: 10},                                   // 86-95 text
				{Name: "Satzart 0211 050", Pos: 96, Len: 3},                                              // 96-98 text
				{Name: "Satzart 0221 051", Pos: 99, Len: 3},                                              // 99-101 text
				{Name: "Satzart 0221 052", Pos: 102, Len: 3},                                             // 102-104 text
				{Name: "Satzart 0221 053", Pos: 105, Len: 3},                                             // 105-107 text
				{Name: "Satzart 0221 054", Pos: 108, Len: 3},                                             // 108-110 text
				{Name: "Satzart 0221 059", Pos: 111, Len: 3},                                             // 111-113 text
				{Name: "Satzart 0221 055", Pos: 114, Len: 3},                                             // 114-116 text
				{Name: "Satzart 0211 040", Pos: 117, Len: 3},                                             // 117-119 text
				{Name: "Satzart 0221 040", Pos: 120, Len: 3},                                             // 120-122 text
				{Name: "Satzart 0221 030", Pos: 123, Len: 3},                                             // 123-125 text
				{Name: "Satzart 0211 010", Pos: 126, Len: 3},                                             // 126-128 text
				{Name: "Satzart 0221 010", Pos: 129, Len: 3},                                             // 129-131 text
				{Name: "Satzart 0211 130", Pos: 132, Len: 3},                                             // 132-134 text
				{Name: "Satzart 0221 130", Pos: 135, Len: 3},                                             // 135-137 text
				{Name: "Satzart 0211 110", Pos: 138, Len: 3},                                             // 138-140 text
				{Name: "Satzart 0221 110", Pos: 141, Len: 3},                                             // 141-143 text
				{Name: "Satzart 0211 140", Pos: 144, Len: 3},                                             // 144-146 text
				{Name: "Satzart 0221 140", Pos: 147, Len: 3},                                             // 147-149 text
				{Name: "Satzart 0221 070", Pos: 150, Len: 3},                                             // 150-152 text
				{Name: "Satzart 0211", Pos: 153, Len: 3},                                                 // 153-155 text
				{Name: "Satzart 0221", Pos: 156, Len: 3},                                                 // 156-158 text
				{Name: "Satzart 0221 510", Pos: 159, Len: 3},                                             // 159-161 text
				{Name: "Satzart 0211", Pos: 162, Len: 3},                                                 // 162-164 text
				{Name: "Satzart 0221", Pos: 165, Len: 3},                                                 // 165-167 text
				{Name: "Satzart 0211", Pos: 168, Len: 3},                                                 // 168-170 text
				{Name: "Satzart 0221", Pos: 171, Len: 3},                                                 // 171-173 text
				{Name: "Satzart 0251 Einzelanmeldung", Pos: 174, Len: 3},                                 // 174-176 text
				{Name: "Satzart 0211", Pos: 177, Len: 3},                                                 // 177-179 text
				{Name: "Satzart 0221", Pos: 180, Len: 3},                                                 // 180-182 text
				{Name: "Satzart 0210 550", Pos: 183, Len: 3},                                             // 183-185 text
				{Name: "Satzart 0220 550", Pos: 186, Len: 3},                                             // 186-188 text
				{Name: "Satzart 0270 550", Pos: 189, Len: 3},                                             // 189-191 text
				{Name: "Satzart 0280 550", Pos: 192, Len: 3},                                             // 192-194 text
				{Name: "Satzart 0291 550", Pos: 195, Len: 3},                                             // 195-197 text
				{Name: "Satzart 0292 550", Pos: 198, Len: 3},                                             // 198-200 text
				{Name: "Satzart 0293 550", Pos: 201, Len: 3},                                             // 201-203 text
				{Name: "Satzart 0294 550", Pos: 204, Len: 3},                                             // 204-206 text
				{Name: "Satzart 0295 550", Pos: 207, Len: 3},                                             // 207-209 text
				{Name: "Satzart 0052", Pos: 210, Len: 3},                                                 // 210-212 text
				{Name: "Satzart 0102", Pos: 213, Len: 3},                                                 // 213-215 text
				{Name: "Satzart 0212", Pos: 216, Len: 3},                                                 // 216-218 text
				{Name: "Satzart 0352", Pos: 219, Len: 3},                                                 // 219-221 text
				{Name: "Satzart 0362", Pos: 222, Len: 3},                                                 // 222-224 text
				{Name: "Satzart 0382", Pos: 225, Len: 3},                                                 // 225-227 text
				{Name: "Satzart 9950", Pos: 228, Len: 3},                                                 // 228-230 text
				{Name: "Satzart 9952", Pos: 231, Len: 3},                                                 // 231-233 text
				{Name: "Satzart 0210 580", Pos: 234, Len: 3},                                             // 234-236 text
				{Name: "Satzart 0220 580", Pos: 237, Len: 3},                                             // 237-239 text
				{Name: "Produktspezifische Antragsdaten 0372", Pos: 240, Len: 3},                         // 240-242 text
				{Name: "Produktspezifische Stammdaten 0600", Pos: 243, Len: 3},                           // 243-245 text
				{Name: "Leerstellen", Pos: 246, Len: 10, Filler: true},                                   // 246-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                    // 256 number, no decimals
			},
		},
		// Record type 0001, part 3, version 2.1. Described in the releases 2007.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2007/ds0001.htm
		{
			RecordType: "0001", Part: "3", PartPos: 256, Version: "2.1",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2007/ds0001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                      // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},                                                     // 10-39 text
				{Name: "Adressat", Pos: 40, Len: 30},                                                     // 40-69 text
				{Name: "Erstellungs-Datum, Zeitraum von, Zeitraum bis", Pos: 70, Len: 16, Kind: Numeric}, // 70-85 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 86, Len: 10},                                 // 86-95 text
				{Name: "eVB-Nummer 0392", Pos: 96, Len: 3},                                               // 96-98 text
				{Name: "Fondsdatensatz - Leben 0230", Pos: 99, Len: 3},                                   // 99-101 text
				{Name: "Leerstellen", Pos: 102, Len: 154, Filler: true},                                  // 102-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                    // 256 number, no decimals
			},
		},
		// Record type 0001, part 1, version 2.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0001.htm
		{
			RecordType: "0001", Part: "1", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric}, // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},              // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},             // 10-39 text
				{Name: "Adressat", Pos: 40, Len: 30},             // 40-69 text
				// Supplement S12 at position 70 (release 2005): the page writes 2 values of 8 bytes as one field; split into 2 fields. Evidence: docs/edge-cases.md, "Official description (supplements)".
				{Name: "Zeitraum vom", Pos: 70, Len: 8, Kind: Date},                                            // 70-77 date DDMMYYYY, unknown parts as 00
				{Name: "Zeitraum bis", Pos: 78, Len: 8, Kind: Date},                                            // 78-85 date DDMMYYYY, unknown parts as 00
				{Name: "Geschäftsstelle/Vermittler", Pos: 86, Len: 10},                                         // 86-95 text
				{Name: "Satzart 0001", Pos: 96, Len: 3},                                                        // 96-98 text
				{Name: "Satzart 0100", Pos: 99, Len: 3},                                                        // 99-101 text
				{Name: "Satzart 0200", Pos: 102, Len: 3},                                                       // 102-104 text
				{Name: "Satzart 0210 050", Pos: 105, Len: 3},                                                   // 105-107 text
				{Name: "Satzart 0220 051", Pos: 108, Len: 3},                                                   // 108-110 text
				{Name: "Satzart 0220 052", Pos: 111, Len: 3},                                                   // 111-113 text
				{Name: "Satzart 0220 053", Pos: 114, Len: 3},                                                   // 114-116 text
				{Name: "Satzart 0220 054", Pos: 117, Len: 3},                                                   // 117-119 text
				{Name: "Satzart 0220 059", Pos: 120, Len: 3},                                                   // 120-122 text
				{Name: "Satzart 0210 040", Pos: 123, Len: 3},                                                   // 123-125 text
				{Name: "Satzart 0220 040", Pos: 126, Len: 3},                                                   // 126-128 text
				{Name: "Satzart 0210 030", Pos: 129, Len: 3},                                                   // 129-131 text
				{Name: "Satzart 0220 030", Pos: 132, Len: 3},                                                   // 132-134 text
				{Name: "Satzart 0210 010", Pos: 135, Len: 3},                                                   // 135-137 text
				{Name: "Satzart 0220 010", Pos: 138, Len: 3},                                                   // 138-140 text
				{Name: "Satzart 0210 130", Pos: 141, Len: 3},                                                   // 141-143 text
				{Name: "Satzart 0220 130", Pos: 144, Len: 3},                                                   // 144-146 text
				{Name: "Satzart 0210 110", Pos: 147, Len: 3},                                                   // 147-149 text
				{Name: "Satzart 0220 110", Pos: 150, Len: 3},                                                   // 150-152 text
				{Name: "Satzart 0210 140", Pos: 153, Len: 3},                                                   // 153-155 text
				{Name: "Satzart 0220 140", Pos: 156, Len: 3},                                                   // 156-158 text
				{Name: "Satzart 0210 020", Pos: 159, Len: 3},                                                   // 159-161 text
				{Name: "Satzart 0220 020", Pos: 162, Len: 3},                                                   // 162-164 text
				{Name: "Satzart 0210 070", Pos: 165, Len: 3},                                                   // 165-167 text
				{Name: "Satzart 0220 070", Pos: 168, Len: 3},                                                   // 168-170 text
				{Name: "Satzart 0210", Pos: 171, Len: 3},                                                       // 171-173 text
				{Name: "Satzart 0220", Pos: 174, Len: 3},                                                       // 174-176 text
				{Name: "Satzart 0210 510", Pos: 177, Len: 3},                                                   // 177-179 text
				{Name: "Satzart 0220 510", Pos: 180, Len: 3},                                                   // 180-182 text
				{Name: "Satzart 0210", Pos: 183, Len: 3},                                                       // 183-185 text
				{Name: "Satzart 0220", Pos: 186, Len: 3},                                                       // 186-188 text
				{Name: "Satzart 0210", Pos: 189, Len: 3},                                                       // 189-191 text
				{Name: "Satzart 0220", Pos: 192, Len: 3},                                                       // 192-194 text
				{Name: "Satzart 0250 Einzelanmeldung", Pos: 195, Len: 3},                                       // 195-197 text
				{Name: "Satzart 0260 Umsatzanmeldung", Pos: 198, Len: 3},                                       // 198-200 text
				{Name: "Satzart 0210", Pos: 201, Len: 3},                                                       // 201-203 text
				{Name: "Satzart 0220", Pos: 204, Len: 3},                                                       // 204-206 text
				{Name: "Kfz-Baustein", Pos: 207, Len: 3},                                                       // 207-209 text
				{Name: "Beteiligungs-Informationssatz Satzart 0300", Pos: 210, Len: 3},                         // 210-212 text
				{Name: "Allgemeine Inkasso-Daten Satzart 0400", Pos: 213, Len: 3},                              // 213-215 text
				{Name: "Inkasso Teilsparte Satzart 0410", Pos: 216, Len: 3},                                    // 216-218 text
				{Name: "Allgemeine Inkasso-Daten Satzart 0430", Pos: 219, Len: 3},                              // 219-221 text
				{Name: "Schadeninformationssatz Satzart 0500", Pos: 222, Len: 3},                               // 222-224 text
				{Name: "Nachsatz Satzart 9999", Pos: 225, Len: 3},                                              // 225-227 text
				{Name: "Versicherungsteuerabrechnungssatz gemäß EG-Richtlinie Satzart 0420", Pos: 228, Len: 3}, // 228-230 text
				{Name: "Inkasso Abrechnungssatz Transport Satzart 0450", Pos: 231, Len: 3},                     // 231-233 text
				{Name: "Schadenabrechnungssatz Satzart 0550", Pos: 234, Len: 3},                                // 234-236 text
				{Name: "Art des Absenders", Pos: 237, Len: 1, Table: "0001/1/54"},                              // 237 text, values in table 0001/1/54
				{Name: "Art des Adressaten", Pos: 238, Len: 1},                                                 // 238 text
				{Name: "VU-Abrechnungsstelle", Pos: 239, Len: 2},                                               // 239-240 text
				{Name: "Bestandsführende Geschäftsstelle", Pos: 241, Len: 2},                                   // 241-242 text
				{Name: "Klausel-Datensatz Satzart 0350", Pos: 243, Len: 3},                                     // 243-245 text
				{Name: "Leerstellen", Pos: 246, Len: 10, Filler: true},                                         // 246-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                          // 256 number, no decimals
			},
		},
		// Record type 0001, part 2, version 2.0. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0001.htm
		{
			RecordType: "0001", Part: "2", PartPos: 256, Version: "2.0",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0001.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                         // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                      // 5-9 text
				{Name: "Absender", Pos: 10, Len: 30},                                                     // 10-39 text
				{Name: "Adressat", Pos: 40, Len: 30},                                                     // 40-69 text
				{Name: "Erstellungs-Datum, Zeitraum von, Zeitraum bis", Pos: 70, Len: 16, Kind: Numeric}, // 70-85 number, no decimals
				{Name: "Geschäftsstelle/Vermittler", Pos: 86, Len: 10},                                   // 86-95 text
				{Name: "Satzart 0211 050", Pos: 96, Len: 3},                                              // 96-98 text
				{Name: "Satzart 0221 051", Pos: 99, Len: 3},                                              // 99-101 text
				{Name: "Satzart 0221 052", Pos: 102, Len: 3},                                             // 102-104 text
				{Name: "Satzart 0221 053", Pos: 105, Len: 3},                                             // 105-107 text
				{Name: "Satzart 0221 054", Pos: 108, Len: 3},                                             // 108-110 text
				{Name: "Satzart 0221 059", Pos: 111, Len: 3},                                             // 111-113 text
				{Name: "Satzart 0221 055", Pos: 114, Len: 3},                                             // 114-116 text
				{Name: "Satzart 0211 040", Pos: 117, Len: 3},                                             // 117-119 text
				{Name: "Satzart 0221 040", Pos: 120, Len: 3},                                             // 120-122 text
				{Name: "Satzart 0221 030", Pos: 123, Len: 3},                                             // 123-125 text
				{Name: "Satzart 0211 010", Pos: 126, Len: 3},                                             // 126-128 text
				{Name: "Satzart 0221 010", Pos: 129, Len: 3},                                             // 129-131 text
				{Name: "Satzart 0211 130", Pos: 132, Len: 3},                                             // 132-134 text
				{Name: "Satzart 0221 130", Pos: 135, Len: 3},                                             // 135-137 text
				{Name: "Satzart 0211 110", Pos: 138, Len: 3},                                             // 138-140 text
				{Name: "Satzart 0221 110", Pos: 141, Len: 3},                                             // 141-143 text
				{Name: "Satzart 0211 140", Pos: 144, Len: 3},                                             // 144-146 text
				{Name: "Satzart 0221 140", Pos: 147, Len: 3},                                             // 147-149 text
				{Name: "Satzart 0221 070", Pos: 150, Len: 3},                                             // 150-152 text
				{Name: "Satzart 0211", Pos: 153, Len: 3},                                                 // 153-155 text
				{Name: "Satzart 0221", Pos: 156, Len: 3},                                                 // 156-158 text
				{Name: "Satzart 0221 510", Pos: 159, Len: 3},                                             // 159-161 text
				{Name: "Satzart 0211", Pos: 162, Len: 3},                                                 // 162-164 text
				{Name: "Satzart 0221", Pos: 165, Len: 3},                                                 // 165-167 text
				{Name: "Satzart 0211", Pos: 168, Len: 3},                                                 // 168-170 text
				{Name: "Satzart 0221", Pos: 171, Len: 3},                                                 // 171-173 text
				{Name: "Satzart 0251 Einzelanmeldung", Pos: 174, Len: 3},                                 // 174-176 text
				{Name: "Satzart 0211", Pos: 177, Len: 3},                                                 // 177-179 text
				{Name: "Satzart 0221", Pos: 180, Len: 3},                                                 // 180-182 text
				{Name: "Satzart 0210 550", Pos: 183, Len: 3},                                             // 183-185 text
				{Name: "Satzart 0220 550", Pos: 186, Len: 3},                                             // 186-188 text
				{Name: "Satzart 0270 550", Pos: 189, Len: 3},                                             // 189-191 text
				{Name: "Satzart 0280 550", Pos: 192, Len: 3},                                             // 192-194 text
				{Name: "Satzart 0291 550", Pos: 195, Len: 3},                                             // 195-197 text
				{Name: "Satzart 0292 550", Pos: 198, Len: 3},                                             // 198-200 text
				{Name: "Satzart 0293 550", Pos: 201, Len: 3},                                             // 201-203 text
				{Name: "Satzart 0294 550", Pos: 204, Len: 3},                                             // 204-206 text
				{Name: "Satzart 0295 550", Pos: 207, Len: 3},                                             // 207-209 text
				{Name: "Satzart 0052", Pos: 210, Len: 3},                                                 // 210-212 text
				{Name: "Satzart 0102", Pos: 213, Len: 3},                                                 // 213-215 text
				{Name: "Satzart 0212", Pos: 216, Len: 3},                                                 // 216-218 text
				{Name: "Satzart 0352", Pos: 219, Len: 3},                                                 // 219-221 text
				{Name: "Satzart 0362", Pos: 222, Len: 3},                                                 // 222-224 text
				{Name: "Satzart 0382", Pos: 225, Len: 3},                                                 // 225-227 text
				{Name: "Satzart 9950", Pos: 228, Len: 3},                                                 // 228-230 text
				{Name: "Satzart 9952", Pos: 231, Len: 3},                                                 // 231-233 text
				{Name: "Satzart 0210 580", Pos: 234, Len: 3},                                             // 234-236 text
				{Name: "Satzart 0220 580", Pos: 237, Len: 3},                                             // 237-239 text
				{Name: "Produktspezifische Antragsdaten 0372", Pos: 240, Len: 3},                         // 240-242 text
				{Name: "Produktspezifische Stammdaten 0600", Pos: 243, Len: 3},                           // 243-245 text
				{Name: "Leerstellen", Pos: 246, Len: 10, Filler: true},                                   // 246-255 filler, blank
				{Name: "Satznummer", Pos: 256, Len: 1, Kind: Numeric},                                    // 256 number, no decimals
			},
		},
	}
}

// SPDX-License-Identifier: MIT

// Transferred once on 2026-12-13 from the public pages of the GDV description (releases 2005, 2007, 2009, 2013, 2015, 2018, 2023; the index pages are listed in data_index.go)
// and maintained by hand since. Where a supplement corrected or completed the description, a comment at the place says what and why;
// a change needs a comment with its source or evidence and a test.

package catalog

// layouts0220_130 returns the layouts of 0220_130 (a record type, with its line of business if the record type did not fit one file).
func layouts0220_130() []LayoutData {
	return []LayoutData{
		// Record type 0220, part 1, line of business 130, version 1.6. Described in the releases 2013, 2015, 2018, 2023.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.130.htm
		{
			RecordType: "0220", LineOfBusiness: "130", Part: "1", PartPos: NoPartNumber, Version: "1.6",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2023/ds0220.130.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                               // 33-42 text
				{Name: "Beginn", Pos: 43, Len: 8, Kind: Date},                                                                          // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 51, Len: 8, Kind: Date},                                                                      // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 59, Len: 8, Kind: Date},                                                                  // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "Art der Summe", Pos: 67, Len: 3, Table: "anlage-13"},                                                           // 67-69 text, values in table anlage-13
				{Name: "aktueller Promille-Satz für Versicherungs-Summe", Pos: 70, Len: 6, Kind: Numeric, Decimals: 3},                 // 70-75 number, 3 decimals
				{Name: "Versicherungssumme/ Entschädigungsgrenze in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric},               // 76-87 number, no decimals
				{Name: "Erhöhte Entschädigungsgrenze in Prozent der Gesamt-Vers.- Summe", Pos: 88, Len: 5, Kind: Numeric, Decimals: 2}, // 88-92 number, 2 decimals
				{Name: "Zuschlag in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},                                  // 93-104 number, 2 decimals
				{Name: "Abschlag in Währungseinheiten", Pos: 105, Len: 12, Kind: Numeric, Decimals: 2},                                 // 105-116 number, 2 decimals
				{Name: "Beitrag in Währungseinheiten", Pos: 117, Len: 12, Kind: Numeric, Decimals: 2},                                  // 117-128 number, 2 decimals
				{Name: "Selbstbeteiligung", Pos: 129, Len: 4, Kind: Numeric, Decimals: 2},                                              // 129-132 number, 2 decimals
				{Name: "Selbstbeteiligung in Währungseinheiten", Pos: 133, Len: 12, Kind: Numeric, Decimals: 2},                        // 133-144 number, 2 decimals
				{Name: "KZ-Summenanpassung - vereinbart -", Pos: 145, Len: 1, Table: "0220.130/1/20"},                                  // 145 text, values in table 0220.130/1/20
				{Name: "Summenanpassung - vereinbart -", Pos: 146, Len: 5, Kind: Numeric, Decimals: 3},                                 // 146-150 number, 3 decimals
				{Name: "Datum der letzten Summenanpassung - vereinbart -", Pos: 151, Len: 8, Kind: Date},                               // 151-158 date DDMMYYYY, unknown parts as 00
				{Name: "KZ-Summenanpassung - individuell -", Pos: 159, Len: 1, Table: "0220.130/1/20"},                                 // 159 text, values in table 0220.130/1/20
				{Name: "Summenanpassung - individuell -", Pos: 160, Len: 5, Kind: Numeric, Decimals: 3},                                // 160-164 number, 3 decimals
				{Name: "Datum der letzten Summenanpassung - individuell -", Pos: 165, Len: 8, Kind: Date},                              // 165-172 date DDMMYYYY, unknown parts as 00
				{Name: "KZ für zusätzliche Risikoanschrift", Pos: 173, Len: 1, Table: "0052/1/18"},                                     // 173 text, values in table 0052/1/18
				{Name: "Prämienanpassungsklausel gemäß § 16 VHB 84", Pos: 174, Len: 1, Table: "0052/1/18"},                             // 174 text, values in table 0052/1/18
				{Name: "Ermässigung der Prämienanpassung in Prozent", Pos: 175, Len: 4, Kind: Numeric, Decimals: 2},                    // 175-178 number, 2 decimals
				{Name: "Erhöhung der Prämienanpassung in Prozent", Pos: 179, Len: 4, Kind: Numeric, Decimals: 2},                       // 179-182 number, 2 decimals
				{Name: "Datum der letzten Prämienanpassung", Pos: 183, Len: 8, Kind: Date},                                             // 183-190 date DDMMYYYY, unknown parts as 00
				{Name: "Gefahren lfd. Nummer", Pos: 191, Len: 6},                                                                       // 191-196 text
				{Name: "Referenznummer", Pos: 197, Len: 7},                                                                             // 197-203 text
				{Name: "Bezeichnung der Zusatzdeckung", Pos: 204, Len: 30},                                                             // 204-233 text
				{Name: "Leerstellen", Pos: 234, Len: 18, Filler: true},                                                                 // 234-251 filler, blank
				{Name: "Objektnummer", Pos: 252, Len: 5, Kind: Numeric},                                                                // 252-256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 130, version 1.5. Described in the releases 2007, 2009.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.130.htm
		{
			RecordType: "0220", LineOfBusiness: "130", Part: "1", PartPos: NoPartNumber, Version: "1.5",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2009/ds0220.130.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                               // 33-42 text
				{Name: "Beginn", Pos: 43, Len: 8, Kind: Date},                                                                          // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 51, Len: 8, Kind: Date},                                                                      // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 59, Len: 8, Kind: Date},                                                                  // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "Art der Summe", Pos: 67, Len: 3, Table: "anlage-13"},                                                           // 67-69 text, values in table anlage-13
				{Name: "aktueller Promille-Satz für Versicherungs-Summe", Pos: 70, Len: 6, Kind: Numeric, Decimals: 3},                 // 70-75 number, 3 decimals
				{Name: "Versicherungssumme/ Entschädigungsgrenze in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric},               // 76-87 number, no decimals
				{Name: "Erhöhte Entschädigungsgrenze in Prozent der Gesamt-Vers.- Summe", Pos: 88, Len: 5, Kind: Numeric, Decimals: 2}, // 88-92 number, 2 decimals
				{Name: "Zuschlag in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},                                  // 93-104 number, 2 decimals
				{Name: "Abschlag in Währungseinheiten", Pos: 105, Len: 12, Kind: Numeric, Decimals: 2},                                 // 105-116 number, 2 decimals
				{Name: "Beitrag in Währungseinheiten", Pos: 117, Len: 12, Kind: Numeric, Decimals: 2},                                  // 117-128 number, 2 decimals
				{Name: "Selbstbeteiligung", Pos: 129, Len: 4, Kind: Numeric, Decimals: 2},                                              // 129-132 number, 2 decimals
				{Name: "Selbstbeteiligung in Währungseinheiten", Pos: 133, Len: 12, Kind: Numeric, Decimals: 2},                        // 133-144 number, 2 decimals
				{Name: "KZ-Summenanpassung - vereinbart -", Pos: 145, Len: 1, Table: "0220.130/1/20"},                                  // 145 text, values in table 0220.130/1/20
				{Name: "Summenanpassung - vereinbart -", Pos: 146, Len: 5, Kind: Numeric, Decimals: 3},                                 // 146-150 number, 3 decimals
				{Name: "Datum der letzten Summenanpassung - vereinbart -", Pos: 151, Len: 8, Kind: Date},                               // 151-158 date DDMMYYYY, unknown parts as 00
				{Name: "KZ-Summenanpassung - individuell -", Pos: 159, Len: 1, Table: "0220.130/1/20"},                                 // 159 text, values in table 0220.130/1/20
				{Name: "Summenanpassung - individuell -", Pos: 160, Len: 5, Kind: Numeric, Decimals: 3},                                // 160-164 number, 3 decimals
				{Name: "Datum der letzten Summenanpassung - individuell -", Pos: 165, Len: 8, Kind: Date},                              // 165-172 date DDMMYYYY, unknown parts as 00
				{Name: "KZ für zusätzliche Risikoanschrift", Pos: 173, Len: 1, Table: "0052/1/18"},                                     // 173 text, values in table 0052/1/18
				{Name: "Prämienanpassungsklausel gemäß § 16 VHB 84", Pos: 174, Len: 1, Table: "0052/1/18"},                             // 174 text, values in table 0052/1/18
				{Name: "Ermässigung der Prämienanpassung in Prozent", Pos: 175, Len: 4, Kind: Numeric, Decimals: 2},                    // 175-178 number, 2 decimals
				{Name: "Erhöhung der Prämienanpassung in Prozent", Pos: 179, Len: 4, Kind: Numeric, Decimals: 2},                       // 179-182 number, 2 decimals
				{Name: "Datum der letzten Prämienanpassung", Pos: 183, Len: 8, Kind: Date},                                             // 183-190 date DDMMYYYY, unknown parts as 00
				{Name: "Gefahren lfd. Nummer", Pos: 191, Len: 6},                                                                       // 191-196 text
				{Name: "Referenznummer", Pos: 197, Len: 7},                                                                             // 197-203 text
				{Name: "Leerstellen", Pos: 204, Len: 48, Filler: true},                                                                 // 204-251 filler, blank
				{Name: "Objektnummer", Pos: 252, Len: 5, Kind: Numeric},                                                                // 252-256 number, no decimals
			},
		},
		// Record type 0220, part 1, line of business 130, version 1.4. Described in the releases 2005.
		// Source (the newest of them): https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.130.htm
		{
			RecordType: "0220", LineOfBusiness: "130", Part: "1", PartPos: NoPartNumber, Version: "1.4",
			Source: "https://www.gdv-online.de/vuvm/bestand/rel2005/ds0220.130.htm",
			Fields: []Field{
				{Name: "Satzart", Pos: 1, Len: 4, Kind: Numeric},                                                                       // 1-4 number, no decimals
				{Name: "VU-Nummer", Pos: 5, Len: 5},                                                                                    // 5-9 text
				{Name: "Bündelungskennzeichen", Pos: 10, Len: 1},                                                                       // 10 text
				{Name: "Sparte", Pos: 11, Len: 3, Kind: Numeric, Table: "anlage-1"},                                                    // 11-13 number, no decimals, values in table anlage-1
				{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17},                                                                 // 14-30 text
				{Name: "Folgenummer", Pos: 31, Len: 2, Kind: Numeric},                                                                  // 31-32 number, no decimals
				{Name: "Geschäftsstelle / Vermittler", Pos: 33, Len: 10},                                                               // 33-42 text
				{Name: "Beginn", Pos: 43, Len: 8, Kind: Date},                                                                          // 43-50 date DDMMYYYY, unknown parts as 00
				{Name: "Ausschluss", Pos: 51, Len: 8, Kind: Date},                                                                      // 51-58 date DDMMYYYY, unknown parts as 00
				{Name: "Änderungsdatum", Pos: 59, Len: 8, Kind: Date},                                                                  // 59-66 date DDMMYYYY, unknown parts as 00
				{Name: "Art der Summe", Pos: 67, Len: 3, Table: "anlage-13"},                                                           // 67-69 text, values in table anlage-13
				{Name: "aktueller Promille-Satz für Versicherungs-Summe", Pos: 70, Len: 6, Kind: Numeric, Decimals: 3},                 // 70-75 number, 3 decimals
				{Name: "Versicherungssumme/ Entschädigungsgrenze in Währungseinheiten", Pos: 76, Len: 12, Kind: Numeric, Decimals: 2},  // 76-87 number, 2 decimals
				{Name: "Erhöhte Entschädigungsgrenze in Prozent der Gesamt-Vers.- Summe", Pos: 88, Len: 5, Kind: Numeric, Decimals: 2}, // 88-92 number, 2 decimals
				{Name: "Zuschlag in Währungseinheiten", Pos: 93, Len: 12, Kind: Numeric, Decimals: 2},                                  // 93-104 number, 2 decimals
				{Name: "Abschlag in Währungseinheiten", Pos: 105, Len: 12, Kind: Numeric, Decimals: 2},                                 // 105-116 number, 2 decimals
				{Name: "Beitrag in Währungseinheiten", Pos: 117, Len: 12, Kind: Numeric, Decimals: 2},                                  // 117-128 number, 2 decimals
				{Name: "Selbstbeteiligung", Pos: 129, Len: 4, Kind: Numeric, Decimals: 2},                                              // 129-132 number, 2 decimals
				{Name: "Selbstbeteiligung in Währungseinheiten", Pos: 133, Len: 12, Kind: Numeric, Decimals: 2},                        // 133-144 number, 2 decimals
				{Name: "KZ-Summenanpassung - vereinbart -", Pos: 145, Len: 1, Table: "0220.130/1/20"},                                  // 145 text, values in table 0220.130/1/20
				{Name: "Summenanpassung - vereinbart -", Pos: 146, Len: 5, Kind: Numeric, Decimals: 3},                                 // 146-150 number, 3 decimals
				{Name: "Datum der letzten Summenanpassung - vereinbart -", Pos: 151, Len: 8, Kind: Date},                               // 151-158 date DDMMYYYY, unknown parts as 00
				{Name: "KZ-Summenanpassung - individuell -", Pos: 159, Len: 1, Table: "0220.130/1/20"},                                 // 159 text, values in table 0220.130/1/20
				{Name: "Summenanpassung - individuell -", Pos: 160, Len: 5, Kind: Numeric, Decimals: 3},                                // 160-164 number, 3 decimals
				{Name: "Datum der letzten Summenanpassung - individuell -", Pos: 165, Len: 8, Kind: Date},                              // 165-172 date DDMMYYYY, unknown parts as 00
				{Name: "KZ für zusätzliche Risikoanschrift", Pos: 173, Len: 1, Table: "0052/1/18"},                                     // 173 text, values in table 0052/1/18
				{Name: "Prämienanpassungsklausel gemäß § 16 VHB 84", Pos: 174, Len: 1, Table: "0052/1/18"},                             // 174 text, values in table 0052/1/18
				{Name: "Ermässigung der Prämienanpassung in Prozent", Pos: 175, Len: 4, Kind: Numeric, Decimals: 2},                    // 175-178 number, 2 decimals
				{Name: "Erhöhung der Prämienanpassung in Prozent", Pos: 179, Len: 4, Kind: Numeric, Decimals: 2},                       // 179-182 number, 2 decimals
				{Name: "Datum der letzten Prämienanpassung", Pos: 183, Len: 8, Kind: Date},                                             // 183-190 date DDMMYYYY, unknown parts as 00
				{Name: "Gefahren lfd. Nummer", Pos: 191, Len: 6},                                                                       // 191-196 text
				{Name: "Leerstellen", Pos: 197, Len: 55, Filler: true},                                                                 // 197-251 filler, blank
				{Name: "Objektnummer", Pos: 252, Len: 5, Kind: Numeric},                                                                // 252-256 number, no decimals
			},
		},
	}
}

// SPDX-License-Identifier: MIT

package xportdiff

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

// The XML is put together as XmlFormatter of gdv.xport writes it (attributes with padded numbers and names), with invented text.
func xmlOf(body string) []byte {
	return []byte("<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>\n<datenpaket>\n" + body + "</datenpaket>\n")
}

func feld(from, to int, name, value string) string {
	return "<feld bytes=\"" + padNum(from) + "-" + padNum(to) + "\" bezeichnung=\"" + name + "\">" + value + "</feld>\n"
}

// padNum is "%3d" of Java.
func padNum(n int) string {
	return strings.Repeat(" ", max(0, 3-len(strconv.Itoa(n)))) + strconv.Itoa(n)
}

func satz(attrs string, parts ...string) string {
	s := "<satz " + attrs + ">\n"
	for i, p := range parts {
		s += "<teildatensatz nr=\"" + strconv.Itoa(i+1) + "\">\n" + p + "</teildatensatz>\n"
	}
	return s + "</satz>\n"
}

func TestParseTheirsReadsTypePartSparteAndFields(t *testing.T) {
	x := xmlOf(`<satz satzart="0200" sparte="030">
<teildatensatz nr="2">
` + feld(1, 4, "Satzart", "0200") + feld(5, 6, "Leerstellen                   ", "  ") + `</teildatensatz>
</satz>
`)
	recs, err := ParseTheirs(x)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 1 {
		t.Fatalf("%d records, want 1", len(recs))
	}
	r := recs[0]
	if r.Type != "0200" || r.Part != "2" || !r.HasSparte || r.Sparte != "030" {
		t.Errorf("key: %+v", r)
	}
	want := []Field{
		{Pos: 1, Len: 4, Hash: Hash([]byte("0200"))},
		{Pos: 5, Len: 2, Hash: Hash([]byte("  ")), Filler: true},
	}
	if len(r.Fields) != len(want) || r.Fields[0] != want[0] || r.Fields[1] != want[1] {
		t.Errorf("fields: %+v, want %+v", r.Fields, want)
	}
	if r.Line != Hash([]byte("0200  ")) {
		t.Error("the line is the fields one after the other")
	}
}

func TestParseTheirsKeepsTheBytesOfAField(t *testing.T) {
	// entities and character references of the writer, a control character it leaves as it is, a byte above 0x7F
	x := xmlOf(satz(`satzart="0100" sparte="010"`, feld(1, 14, "Name", "A&amp;B&lt;&gt;&quot;&apos;&#13;&#x41;&#999;\x00\xfc")))
	recs, err := ParseTheirs(x)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := recs[0].Fields[0].Hash, Hash([]byte("A&B<>\"'\rA&#999;\x00\xfc")); got != want {
		t.Errorf("hash of the field %s, want %s", got, want)
	}
}

func TestParseTheirsDoesNotDecodeTwice(t *testing.T) {
	recs, err := ParseTheirs(xmlOf(satz(`satzart="0100"`, feld(1, 5, "N", "&amp;lt;"))))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := recs[0].Fields[0].Hash, Hash([]byte("&lt;")); got != want {
		t.Error("&amp;lt; is the text &lt;, not <")
	}
}

func TestParseTheirsTakesEveryTeildatensatzAsARecordOfItsSatz(t *testing.T) {
	x := xmlOf(satz(`satzart="0220" sparte="040"`, feld(1, 4, "S", "0220"), feld(1, 4, "S", "0220")) +
		satz(`satzart="9999"`, feld(1, 4, "S", "9999")))
	recs, err := ParseTheirs(x)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 3 || recs[1].Type != "0220" || recs[1].Part != "2" || !recs[1].HasSparte || recs[2].HasSparte {
		t.Errorf("records: %+v", recs)
	}
}

func TestParseTheirsHasNoLineForAGapInTheFields(t *testing.T) {
	recs, err := ParseTheirs(xmlOf(satz(`satzart="0100"`, feld(1, 4, "S", "0100")+feld(6, 7, "G", "ab"))))
	if err != nil {
		t.Fatal(err)
	}
	if recs[0].Line != "" {
		t.Error("a gap leaves the line unknown")
	}
}

func TestParseTheirsRefusesWhatIsNoPackage(t *testing.T) {
	for name, in := range map[string]string{"empty": "", "no satz": string(xmlOf("")), "text": "Exception in thread main"} {
		if _, err := ParseTheirs([]byte(in)); !errors.Is(err, ErrNoPackage) {
			t.Errorf("%s: %v, want ErrNoPackage", name, err)
		}
	}
	bad := xmlOf(satz(`satzart="0100"`, "<feld bytes=\"  9-  3\" bezeichnung=\"x\">abc</feld>\n"))
	if _, err := ParseTheirs(bad); err == nil {
		t.Error("a byte range that ends before it starts is an error")
	}
}

// The XML is foreign input: what is no digit never reaches a record, and so never a report.
func TestParseTheirsKeepsNoTextOfTheXMLInTypePartOrSparte(t *testing.T) {
	x := xmlOf(`<satz satzart="Meier" sparte="Hans"><teildatensatz nr="Hans">` + feld(1, 4, "S", "abcd") + `</teildatensatz></satz>`)
	recs, err := ParseTheirs(x)
	if err != nil {
		t.Fatal(err)
	}
	r := recs[0]
	if r.Type != "????" || r.Part != "" || r.Sparte != "???" {
		t.Errorf("type %q part %q sparte %q: text of the XML got into the key", r.Type, r.Part, r.Sparte)
	}
}

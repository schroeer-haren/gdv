// SPDX-License-Identifier: MIT

package gdv_test

import (
	"bytes"
	"errors"
	"io"
	"iter"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/iotest"

	"golang.org/x/text/encoding/charmap"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/portfolio"
)

// rec builds an invented record of 256 bytes: the record type, then blanks.
func rec(recordType string) string {
	return recordType + strings.Repeat(" ", gdvRecordLen-len(recordType))
}

const gdvRecordLen = 256

type result struct {
	rec *gdv.Record
	err error
}

func collect(seq iter.Seq2[*gdv.Record, error]) []result {
	var out []result
	for r, err := range seq {
		out = append(out, result{r, err})
	}
	return out
}

func TestReaderLineEndings(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"CRLF":                 rec("0001") + "\r\n" + rec("9999") + "\r\n",
		"LF":                   rec("0001") + "\n" + rec("9999") + "\n",
		"no final line ending": rec("0001") + "\r\n" + rec("9999"),
		"mixed line endings":   rec("0001") + "\n" + rec("9999") + "\r\n",
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := collect(gdv.NewReader(strings.NewReader(input), gdv.WithCatalog(new(catalog.Catalog))).Records())
			if len(got) != 2 {
				t.Fatalf("records = %d, want 2", len(got))
			}
			for i, want := range []string{"0001", "9999"} {
				if got[i].err != nil {
					t.Fatalf("record %d: %v", i, got[i].err)
				}
				if got[i].rec.RecordType() != want || got[i].rec.Line() != i+1 {
					t.Errorf("record %d = type %q line %d", i, got[i].rec.RecordType(), got[i].rec.Line())
				}
				if !bytes.Equal(got[i].rec.Raw(), []byte(rec(want))) {
					t.Errorf("record %d: payload differs from the input", i)
				}
			}
		})
	}
}

func TestReaderEmptyInput(t *testing.T) {
	t.Parallel()
	if got := collect(gdv.NewReader(strings.NewReader(""), gdv.WithCatalog(new(catalog.Catalog))).Records()); len(got) != 0 {
		t.Errorf("records = %d, want 0", len(got))
	}
}

func TestReaderRawReturnsCopy(t *testing.T) {
	t.Parallel()
	got := collect(gdv.NewReader(strings.NewReader(rec("0200")), gdv.WithCatalog(new(catalog.Catalog))).Records())
	got[0].rec.Raw()[0] = 'X'
	if got[0].rec.RecordType() != "0200" {
		t.Error("changing the copy changed the record")
	}
}

func TestReaderRecordsDoNotShareBuffers(t *testing.T) {
	t.Parallel()
	got := collect(gdv.NewReader(strings.NewReader(rec("0001")+"\n"+rec("9999")), gdv.WithCatalog(new(catalog.Catalog))).Records())
	if got[0].rec.RecordType() != "0001" {
		t.Errorf("first record changed to %q after reading the second", got[0].rec.RecordType())
	}
}

// kinds lists the kinds of the issues of a record.
func kinds(r *gdv.Record) []gdv.IssueKind {
	var out []gdv.IssueKind
	for _, i := range r.Issues() {
		out = append(out, i.Kind)
	}
	return out
}

func TestReaderWrongLengthIsAnIssueNotAnError(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		line    string
		payload int
		want    []gdv.IssueKind
	}{
		"short":      {"9999 short", 10, []gdv.IssueKind{gdv.RecordTooShort}},
		"empty line": {"", 0, []gdv.IssueKind{gdv.RecordTooShort, gdv.RecordTypeInvalid}},
		"long":       {rec("0200") + "X", 257, []gdv.IssueKind{gdv.RecordTooLong}},
		"exact":      {rec("0200"), 256, nil},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			input := rec("0001") + "\n" + tc.line + "\n" + rec("9999")
			got := collect(gdv.NewReader(strings.NewReader(input), gdv.WithCatalog(new(catalog.Catalog))).Records())
			if len(got) != 3 {
				t.Fatalf("results = %v, want 3 records", got)
			}
			for i, g := range got {
				if g.err != nil {
					t.Fatalf("record %d: %v", i, g.err)
				}
			}
			if n := len(got[1].rec.Raw()); n != tc.payload {
				t.Errorf("payload = %d bytes, want %d", n, tc.payload)
			}
			if k := kinds(got[1].rec); !slices.Equal(k, tc.want) {
				t.Errorf("issues = %v, want %v", k, tc.want)
			}
			if got[2].rec.RecordType() != "9999" || got[2].rec.Line() != 3 {
				t.Errorf("the record after it is type %q line %d, want 9999 on line 3", got[2].rec.RecordType(), got[2].rec.Line())
			}
			if len(kinds(got[0].rec)) != 0 {
				t.Errorf("a record of 256 bytes has issues %v", kinds(got[0].rec))
			}
		})
	}
}

func TestIssueNamesTheLineButNotTheContent(t *testing.T) {
	t.Parallel()
	got := collect(gdv.NewReader(strings.NewReader(rec("0001")+"\n"+"Secret Name\n"), gdv.WithCatalog(new(catalog.Catalog))).Records())
	issues := got[1].rec.Issues()
	if len(issues) != 2 || issues[0].Kind != gdv.RecordTooShort || issues[1].Kind != gdv.RecordTypeInvalid || issues[0].Line != 2 || issues[1].Line != 2 || issues[0].RecordType != "" || issues[1].RecordType != "" {
		t.Errorf("issues = %+v, want RecordTooShort and RecordTypeInvalid on line 2 without record type", issues)
	}
}

func TestReaderIOErrorIsReportedOnce(t *testing.T) {
	t.Parallel()
	boom := errors.New("disk gone")
	r := io.MultiReader(strings.NewReader(rec("0001")+"\n"), iotest.ErrReader(boom))
	got := collect(gdv.NewReader(r, gdv.WithCatalog(new(catalog.Catalog))).Records())
	if len(got) != 2 || got[0].err != nil || !errors.Is(got[1].err, boom) {
		t.Errorf("results = %v, want one record, then the I/O error", got)
	}
}

func TestReaderContinuesAfterBreakWithRightLineNumbers(t *testing.T) {
	t.Parallel()
	rd := gdv.NewReader(strings.NewReader(rec("0001")+"\n"+rec("0002")+"\n"+rec("0003")), gdv.WithCatalog(new(catalog.Catalog)))
	for r, err := range rd.Records() {
		if err != nil || r.RecordType() != "0001" {
			t.Fatalf("first record = %v, %v", r, err)
		}
		break
	}
	var types []string
	var lines []int
	for r, err := range rd.Records() {
		if err != nil {
			t.Fatal(err)
		}
		types = append(types, r.RecordType())
		lines = append(lines, r.Line())
	}
	if !slices.Equal(types, []string{"0002", "0003"}) || !slices.Equal(lines, []int{2, 3}) {
		t.Errorf("after the break: types %v, lines %v; want 0002, 0003 on lines 2, 3", types, lines)
	}
}

func TestReaderSplitsLinesOverFourKiBWithoutLoss(t *testing.T) {
	t.Parallel()
	long := "0100" + strings.Repeat("A", 4092) + strings.Repeat("B", 4096) + "C"
	got := collect(gdv.NewReader(strings.NewReader(rec("0001")+"\r\n"+long+"\r\n"+rec("9999")), gdv.WithCatalog(new(catalog.Catalog))).Records())
	if len(got) != 5 {
		t.Fatalf("records = %d, want 5 (one, three chunks, one)", len(got))
	}
	var joined []byte
	wantKinds := [][]gdv.IssueKind{
		{gdv.RecordTooLong},
		{gdv.RecordTooLong, gdv.LineCut},
		{gdv.RecordTooShort, gdv.LineCut},
	}
	for i, g := range got[1:4] {
		if g.err != nil || !slices.Equal(kinds(g.rec), wantKinds[i]) {
			t.Fatalf("piece %d: %v, issues %v, want %v", i+1, g.err, kinds(g.rec), wantKinds[i])
		}
		if g.rec.Line() != 2 {
			t.Errorf("a chunk is on line %d, want the line it was cut from (2)", g.rec.Line())
		}
		joined = append(joined, g.rec.Raw()...)
	}
	if string(joined) != long || got[4].rec.Line() != 3 {
		t.Errorf("the chunks do not add up to the line, or the next record is on line %d", got[4].rec.Line())
	}
	if n := len(got[3].rec.Raw()); n != 1 {
		t.Errorf("last chunk = %d bytes, want 1", n)
	}
}

func TestReaderTakesTheEndOfTheFileIntoTheLastRecord(t *testing.T) {
	t.Parallel()
	blanks := strings.Repeat("\r\n", 600) // more than the reader looks ahead: some become records, none is lost
	tests := map[string]struct {
		input   string
		records int
	}{
		"Ctrl-Z after the last ending":  {rec("0001") + "\r\n" + rec("9999") + "\r\n\x1a", 2},
		"Ctrl-Z without a last ending":  {rec("0001") + "\r\n" + rec("9999") + "\x1a", 2},
		"Ctrl-Z before the last ending": {rec("0001") + "\r\n" + rec("9999") + "\x1a\r\n", 2},
		"trailing blank lines":          {rec("0001") + "\r\n" + rec("9999") + "\r\n\r\n\n\r\n", 2},
		"blank lines then Ctrl-Z":       {rec("0001") + "\n" + rec("9999") + "\n\n\x1a", 2},
		"only blank lines and Ctrl-Z":   {"\r\n\x1a", 1},
		"blank line inside the file":    {rec("0001") + "\r\n\r\n" + rec("9999") + "\r\n", 3},
		"very many blank lines":         {rec("0001") + "\r\n" + blanks, -1},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := collect(gdv.NewReader(strings.NewReader(tc.input), gdv.WithCatalog(new(catalog.Catalog))).Records())
			if tc.records >= 0 && len(got) != tc.records {
				t.Fatalf("records = %d, want %d", len(got), tc.records)
			}
			if tc.records == 2 && (len(got[1].rec.Raw()) != 256 || len(got[1].rec.Issues()) != 0) {
				t.Errorf("the last record has %d bytes and issues %v, want 256 and none", len(got[1].rec.Raw()), kinds(got[1].rec))
			}
			if out := roundTrip(t, tc.input); out != tc.input {
				t.Error("the bytes read are not the bytes written")
			}
		})
	}
}

func TestReaderChoosesTheLayoutWithoutTheEndOfTheFile(t *testing.T) {
	t.Parallel()
	c := miniCatalog(t)
	record := put("0100", map[int]string{256: "1"})
	for name, input := range map[string]string{"Ctrl-Z glued to the record": record + "\x1a", "after the ending": record + "\r\n\x1a"} {
		if got := readOne(t, c, input); got.Layout() == nil {
			t.Errorf("%s: the last record has no layout", name)
		}
	}
}

const bom = "\xef\xbb\xbf"

func TestReaderSkipsTheByteOrderMarkAndKeepsIt(t *testing.T) {
	t.Parallel()
	c := miniCatalog(t)
	record := put("0100", map[int]string{256: "1"})
	for name, input := range map[string]string{
		"line mode":  bom + record + "\r\n" + rec("9999") + "\r\n",
		"block mode": bom + record + rec("9999"),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := collect(gdv.NewReader(strings.NewReader(input), gdv.WithCatalog(orZero(c))).Records())
			if len(got) != 2 {
				t.Fatalf("records = %d, want 2", len(got))
			}
			first := got[0].rec
			if first.RecordType() != "0100" || first.Layout() == nil || len(first.Raw()) != 256 || len(first.Issues()) != 0 {
				t.Errorf("first record: type %q, %d bytes, issues %v; the mark must not count", first.RecordType(), len(first.Raw()), kinds(first))
			}
			if got[1].rec.RecordType() != "9999" {
				t.Errorf("second record is %q", got[1].rec.RecordType())
			}
			if out := roundTrip(t, input); out != input {
				t.Error("the mark is lost when writing")
			}
		})
	}
	if out := roundTrip(t, bom); out != bom {
		t.Error("a file of only the mark is not written back")
	}
}

func TestReaderReadsBlocksWithoutLineEndings(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		input string
		sizes []int
	}{
		"two records":                        {rec("0001") + rec("9999"), []int{256, 256}},
		"line ending at the very end":        {rec("0001") + rec("9999") + "\r\n", []int{256, 256}},
		"Ctrl-Z at the very end":             {rec("0001") + rec("9999") + "\r\n\x1a", []int{256, 256}},
		"last block short":                   {rec("0001") + strings.Repeat("x", 100), []int{256, 100}},
		"one record with a long line":        {rec("0001") + "ü\n", []int{256, 2}}, // a short file is block mode, see Reader
		"ending at byte 4096 does not count": {strings.Repeat("A", 4096) + "\n" + strings.Repeat("B", 100), append(slices.Repeat([]int{256}, 16), 101)},
		"ending at byte 4095 counts":         {strings.Repeat("A", 4095) + "\n" + strings.Repeat("B", 100), []int{4095, 100}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := collect(gdv.NewReader(strings.NewReader(tc.input), gdv.WithCatalog(new(catalog.Catalog))).Records())
			var sizes []int
			for _, g := range got {
				if g.err != nil {
					t.Fatal(g.err)
				}
				sizes = append(sizes, len(g.rec.Raw()))
			}
			if !slices.Equal(sizes, tc.sizes) {
				t.Errorf("record sizes = %v, want %v", sizes, tc.sizes)
			}
			if out := roundTrip(t, tc.input); out != tc.input {
				t.Error("the bytes read are not the bytes written")
			}
		})
	}
}

func TestReaderNumbersBlocksByRecord(t *testing.T) {
	t.Parallel()
	got := collect(gdv.NewReader(strings.NewReader(rec("0001")+rec("0200")+rec("9999")), gdv.WithCatalog(new(catalog.Catalog))).Records())
	if len(got) != 3 {
		t.Fatalf("records = %d, want 3", len(got))
	}
	for i, g := range got {
		if g.rec.Line() != i+1 {
			t.Errorf("record %d has line %d", i+1, g.rec.Line())
		}
	}
}

// mime builds a record of type 9951 or 9950 of exactly 256 bytes, with sequence number and part
// number as the GDV describes them, whose content holds the given line breaks at the 1-based positions.
func mime(recordType string, breaks map[int]string) string {
	b := []byte(rec(recordType))
	copy(b[247:], "00000001") // the sequence number, bytes 248 to 255
	b[255] = '1'              // the part number
	for pos, s := range breaks {
		copy(b[pos-1:], s)
	}
	return string(b)
}

func TestReaderKeepsLineBreaksInsideMimeRecords(t *testing.T) {
	t.Parallel()
	crlf := mime("9951", map[int]string{100: "\r\n"})
	twice := mime("9950", map[int]string{20: "\n", 90: "\r\n"})
	tests := map[string]struct {
		input string
		sizes []int
		lines []int
	}{
		"CRLF inside":                 {rec("0001") + "\r\n" + crlf + "\r\n" + rec("9999") + "\r\n", []int{256, 256, 256}, []int{1, 2, 4}},
		"two breaks":                  {twice + "\n" + rec("9999") + "\n", []int{256, 256}, []int{1, 4}},
		"last record":                 {rec("0001") + "\n" + crlf, []int{256, 256}, []int{1, 2}},
		"too short, no ending":        {rec("0001") + "\n" + "9951 abc", []int{256, 8}, []int{1, 2}},
		"too short, then a long line": {"9951 abc\n" + strings.Repeat("A", 5000), []int{8, 4096, 904}, []int{1, 2, 2}},
		"too short":                   {rec("0001") + "\n" + "9951 abc\n" + rec("9999") + "\n", []int{256, 8, 256}, []int{1, 2, 3}},
		"other type":                  {rec("0001") + "\n" + mime("0200", map[int]string{100: "\r\n"}) + "\n", []int{256, 99, 155}, []int{1, 2, 3}},
		"does not add up":             {rec("0001") + "\n" + "9951 abc\n" + rec("0200") + "\n" + rec("9999"), []int{256, 8, 256, 256}, []int{1, 2, 3, 4}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var sizes, lines []int
			for _, g := range collect(gdv.NewReader(strings.NewReader(tc.input), gdv.WithCatalog(new(catalog.Catalog))).Records()) {
				if g.err != nil {
					t.Fatal(g.err)
				}
				sizes = append(sizes, len(g.rec.Raw()))
				lines = append(lines, g.rec.Line())
			}
			if !slices.Equal(sizes, tc.sizes) || !slices.Equal(lines, tc.lines) {
				t.Errorf("record sizes %v on lines %v, want %v on %v", sizes, lines, tc.sizes, tc.lines)
			}
			if out := roundTrip(t, tc.input); out != tc.input {
				t.Error("the bytes read are not the bytes written")
			}
		})
	}
}

// textAt reads the 10 bytes of the Name field of a record that holds b there.
func textAt(t *testing.T, b []byte, opt ...gdv.Option) string {
	t.Helper()
	record := []byte(put("0100", map[int]string{256: "1"}))
	copy(record[43:], b)
	for r, err := range gdv.NewReader(bytes.NewReader(record), append([]gdv.Option{gdv.WithCatalog(miniCatalog(t))}, opt...)...).Records() {
		if err != nil {
			t.Fatal(err)
		}
		v, err := r.Field("Name")
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(v.Raw()[:len(b)], b) {
			t.Fatal("Raw changed with the encoding")
		}
		return v.Text()
	}
	return ""
}

// A file delivered in EBCDIC (an insurer's file transfer, see docs/edge-cases.md) has
// no line ending, so it is read in blocks of 256 bytes: nothing is lost and it is
// written back unchanged, the record type is the raw bytes 0xF0 to 0xF9 and no record
// gets a layout. What is reported depends on the character set and on the content, so
// the file is made from a whole invented fixture (lower case, umlauts) and read with
// the real catalog in two sets. IBM037 stands in for the code page the insurer uses,
// which no source names. Every record reports RecordTypeInvalid in both sets (that
// report does not depend on the set or the catalog); the other reports depend on the set.
func TestAnEbcdicFileIsKeptWholeAndWhatIsReportedIsMeasuredPerCharacterSet(t *testing.T) {
	t.Parallel()
	c := needRealCatalog(t)
	src, err := os.ReadFile(filepath.Join("testdata", "fixtures", "common.gdv"))
	if err != nil {
		t.Fatal(err)
	}
	var latin1 []byte
	for _, got := range collect(gdv.NewReader(bytes.NewReader(src), gdv.WithCatalog(new(catalog.Catalog))).Records()) {
		if got.err != nil {
			t.Fatal(got.err)
		}
		latin1 = append(latin1, got.rec.Raw()...)
	}
	utf8, err := charmap.ISO8859_1.NewDecoder().Bytes(latin1)
	if err != nil {
		t.Fatal(err)
	}
	ebcdic, err := charmap.CodePage037.NewEncoder().Bytes(utf8)
	if err != nil {
		t.Fatal(err)
	}
	for name, enc := range map[string]gdv.Encoding{"ISO-8859-1": gdv.Latin1, "CP850": gdv.CP850} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			w := gdv.NewWriter(&out)
			var records, suspect int
			for _, got := range collect(gdv.NewReader(bytes.NewReader(ebcdic), gdv.WithCatalog(orZero(c)), gdv.WithEncoding(enc)).Records()) {
				if got.err != nil {
					t.Fatal(got.err)
				}
				records++
				if got.rec.Layout() != nil || len(got.rec.Raw()) != gdvRecordLen {
					t.Errorf("record %d has a layout or is not 256 bytes", got.rec.Line())
				}
				if rt := got.rec.RecordType(); len(rt) != 4 || rt[0] < 0xF0 {
					t.Errorf("record %d: type %q is not the four raw EBCDIC digits", got.rec.Line(), rt)
				}
				if slices.ContainsFunc(got.rec.Issues(), func(i gdv.Issue) bool { return i.Kind == gdv.SuspectCharacters }) {
					suspect++
				}
				// whatever the set and the catalog: no record of this file has a type
				bad := slices.IndexFunc(got.rec.Issues(), func(i gdv.Issue) bool { return i.Kind == gdv.RecordTypeInvalid })
				if bad < 0 {
					t.Errorf("record %d reports no RecordTypeInvalid", got.rec.Line())
				} else if is := got.rec.Issues()[bad]; is.RecordType != "" || is.Part != "" {
					t.Errorf("record %d: the issue names type %q part %q taken from EBCDIC bytes", got.rec.Line(), is.RecordType, is.Part)
				}
				if err := w.Write(got.rec); err != nil {
					t.Fatal(err)
				}
			}
			if records != len(latin1)/gdvRecordLen || !bytes.Equal(out.Bytes(), ebcdic) {
				t.Errorf("%d records, written back equal: %v; want the %d records of the file, unchanged", records, bytes.Equal(out.Bytes(), ebcdic), len(latin1)/gdvRecordLen)
			}
			// EBCDIC lower case (0x81 to 0xA9) are C1 controls in ISO-8859-1; CP850 gives every byte a letter
			if enc == gdv.Latin1 && suspect == 0 {
				t.Error("no record reports SuspectCharacters in ISO-8859-1")
			}
			if enc == gdv.CP850 && suspect != 0 {
				t.Errorf("%d records report SuspectCharacters in CP850, which maps every byte from 0x80 on", suspect)
			}
		})
	}
	var kinds []portfolio.IssueKind
	for p, err := range portfolio.Packages(gdv.NewReader(bytes.NewReader(ebcdic), gdv.WithCatalog(orZero(c))).Records()) {
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range p.Issues() {
			kinds = append(kinds, i.Kind)
			if i.RecordType != "" {
				t.Errorf("the portfolio issue %v names type %q, foreign bytes", i.Kind, i.RecordType)
			}
		}
	}
	for _, want := range []portfolio.IssueKind{portfolio.MissingHeader, portfolio.MissingTrailer} {
		if !slices.Contains(kinds, want) {
			t.Errorf("the portfolio does not report %v for an EBCDIC file: %v", want, kinds)
		}
	}
}

func TestWithEncodingDecodesText(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		enc  gdv.Encoding
		in   []byte
		want string
	}{
		"ISO-8859-1 is the default, 0xE4 is a-umlaut": {gdv.Latin1, []byte{'M', 0xe4, 'x'}, "Mäx"},
		"CP850: 0x84 is a-umlaut":                     {gdv.CP850, []byte{'M', 0x84, 'x'}, "Mäx"},
		"CP850: 0x9B is o-slash":                      {gdv.CP850, []byte{0x9b}, "ø"},
		"CP437: 0x9B is cent":                         {gdv.CP437, []byte{0x9b}, "¢"},
		"ISO-8859-15: 0xA4 is euro":                   {gdv.Latin9, []byte{0xa4}, "€"},
		"ISO-8859-1: 0xA4 is the currency sign":       {gdv.Latin1, []byte{0xa4}, "¤"},
		"Windows-1252: 0x80 is euro":                  {gdv.Windows1252, []byte{0x80}, "€"},
		"Windows-1252: 0x93 is a quotation mark":      {gdv.Windows1252, []byte{0x93}, "“"},
		"control characters become blanks":            {gdv.CP850, []byte{'A', 0x01, 'B'}, "A B"},
		"unknown encoding is the default":             {gdv.Encoding(99), []byte{0xe4}, "ä"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := textAt(t, tc.in, gdv.WithEncoding(tc.enc)); got != tc.want {
				t.Errorf("Text = %q, want %q", got, tc.want)
			}
		})
	}
	if got := textAt(t, []byte{0x84}); got != "" {
		t.Errorf("without an option 0x84 is a C1 control and reads as %q, want nothing", got)
	}
}

func TestIssuesReportControlCharactersPerEncoding(t *testing.T) {
	t.Parallel()
	suspect := func(enc gdv.Encoding, b byte) bool {
		record := []byte(rec("0001"))
		record[100] = b
		got := collect(gdv.NewReader(bytes.NewReader(record), gdv.WithCatalog(new(catalog.Catalog)), gdv.WithEncoding(enc)).Records())
		return slices.Contains(kinds(got[0].rec), gdv.SuspectCharacters)
	}
	// 0x01 is a C0 control, 0x84 a C1 control in the ISO sets and a letter or quote elsewhere,
	// 0x81 is unassigned in Windows-1252.
	tests := []struct {
		enc              gdv.Encoding
		c0, c1, unmapped bool
	}{
		{gdv.Latin1, true, true, true},
		{gdv.Latin9, true, true, true},
		{gdv.CP850, true, false, false},
		{gdv.CP437, true, false, false},
		{gdv.Windows1252, true, false, true},
	}
	for _, tc := range tests {
		if got := suspect(tc.enc, 0x01); got != tc.c0 {
			t.Errorf("%v: 0x01 suspect = %v, want %v", tc.enc, got, tc.c0)
		}
		if got := suspect(tc.enc, 0x84); got != tc.c1 {
			t.Errorf("%v: 0x84 suspect = %v, want %v", tc.enc, got, tc.c1)
		}
		if got := suspect(tc.enc, 0x81); got != tc.unmapped {
			t.Errorf("%v: 0x81 suspect = %v, want %v", tc.enc, got, tc.unmapped)
		}
		if suspect(tc.enc, 0xe4) {
			t.Errorf("%v: 0xE4 is suspect", tc.enc)
		}
	}
	if got := textAt(t, []byte{'A', 0x81, 'B'}, gdv.WithEncoding(gdv.Windows1252)); got != "A B" {
		t.Errorf("an unassigned byte reads as %q in Text, want a blank", got)
	}
}

func TestIssuesIgnoreLineBreaksInsideMimeRecords(t *testing.T) {
	t.Parallel()
	got := collect(gdv.NewReader(strings.NewReader(rec("0001")+"\n"+mime("9951", map[int]string{100: "\r\n"})+"\n"), gdv.WithCatalog(new(catalog.Catalog))).Records())
	if len(got) != 2 || len(kinds(got[1].rec)) != 0 {
		t.Errorf("results %v, issues %v; want the joined record without issues", len(got), kinds(got[len(got)-1].rec))
	}
}

func TestStringNames(t *testing.T) {
	t.Parallel()
	for got, want := range map[string]string{
		gdv.RecordTooShort.String(): "RecordTooShort", gdv.RecordTooLong.String(): "RecordTooLong",
		gdv.SuspectCharacters.String(): "SuspectCharacters", gdv.LineCut.String(): "LineCut", gdv.LayoutAmbiguous.String(): "LayoutAmbiguous", gdv.NumberEmpty.String(): "NumberEmpty",
		gdv.DiscriminatorMismatch.String(): "DiscriminatorMismatch", gdv.FallbackUsed.String(): "FallbackUsed", gdv.RecordUnknown.String(): "RecordUnknown", gdv.VersionUnknown.String(): "VersionUnknown", gdv.RecordTypeInvalid.String(): "RecordTypeInvalid", gdv.IssueKind(99).String(): "IssueKind(99)",
		gdv.Latin1.String(): "ISO-8859-1", gdv.Latin9.String(): "ISO-8859-15", gdv.CP850.String(): "CP850",
		gdv.CP437.String(): "CP437", gdv.Windows1252.String(): "Windows-1252", gdv.Encoding(99).String(): "Encoding(99)",
	} {
		if got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	}
}

func TestIssuesCombineLengthAndCharacters(t *testing.T) {
	t.Parallel()
	got := collect(gdv.NewReader(strings.NewReader("0001\x00\n"), gdv.WithCatalog(new(catalog.Catalog))).Records())
	if k := kinds(got[0].rec); !slices.Equal(k, []gdv.IssueKind{gdv.RecordTooShort, gdv.SuspectCharacters}) {
		t.Errorf("issues = %v, want too short, then suspect characters", k)
	}
}

func TestReaderReportsAnIOErrorInTheMiddleOfABlockOrALine(t *testing.T) {
	t.Parallel()
	boom := errors.New("disk gone")
	for name, head := range map[string]string{"block mode": strings.Repeat("x", 100), "line mode": "abc\ndef"} {
		got := collect(gdv.NewReader(io.MultiReader(strings.NewReader(head), iotest.ErrReader(boom)), gdv.WithCatalog(new(catalog.Catalog))).Records())
		if last := got[len(got)-1]; !errors.Is(last.err, boom) {
			t.Errorf("%s: results = %v, want the I/O error at the end", name, got)
		}
	}
}

func TestShortRecordReadsMissingFieldsAsBlanks(t *testing.T) {
	t.Parallel()
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{{
		RecordType: "0001", Part: "1", PartPos: 5, Fields: []catalog.Field{{Name: "Name", Pos: 44, Len: 10}, {Name: "Early", Pos: 6, Len: 4}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	r := readOne(t, c, "00011ABCD")
	if r.Layout() == nil {
		t.Fatal("a short record has no layout; it must be read as if padded with blanks")
	}
	name, err := r.Field("Name")
	if err != nil || !name.IsEmpty() || string(name.Raw()) != strings.Repeat(" ", 10) {
		t.Errorf("field beyond the end: %q, empty %v, error %v; want blanks", name.Raw(), name.IsEmpty(), err)
	}
	if early, _ := r.Field("Early"); early.Text() != "ABCD" {
		t.Errorf("field inside the record = %q", early.Text())
	}
	if is := r.Issues(); len(is) != 1 || is[0].Kind != gdv.RecordTooShort || is[0].RecordType != "0001" {
		t.Errorf("issues = %+v, want RecordTooShort with the record type the layout knows", is)
	}
}

func TestReaderLimitsOfTheLookAhead(t *testing.T) {
	t.Parallel()
	count := func(input string) int {
		return len(collect(gdv.NewReader(strings.NewReader(input), gdv.WithCatalog(new(catalog.Catalog))).Records()))
	}
	// The last record's own ending and 1024 bytes after it close the file; one more and the first of them is a record.
	if n := count(rec("0001") + "\n" + rec("0200") + strings.Repeat("\n", 1025)); n != 2 {
		t.Errorf("1025 line endings after the last record: %d records, want 2", n)
	}
	if n := count(rec("0001") + "\n" + rec("0200") + strings.Repeat("\n", 1026)); n != 3 {
		t.Errorf("1026 line endings after the last record: %d records, want 3", n)
	}
	// A line of 4096 bytes is one record, one of 4097 is cut.
	sizes := func(line string) []int {
		var out []int
		for _, g := range collect(gdv.NewReader(strings.NewReader(rec("0001")+"\n"+line+rec("9999")), gdv.WithCatalog(new(catalog.Catalog))).Records()) {
			out = append(out, len(g.rec.Raw()))
		}
		return out[1:] // without the record that makes it line mode
	}
	for name, tc := range map[string]struct {
		line  string
		sizes []int
	}{
		"4096 with LF":   {strings.Repeat("A", 4096) + "\n", []int{4096, 256}},
		"4096 with CRLF": {strings.Repeat("A", 4096) + "\r\n", []int{4096, 256}},
		"4097 with LF":   {strings.Repeat("A", 4097) + "\n", []int{4096, 1, 256}},
	} {
		if got := sizes(tc.line); !slices.Equal(got, tc.sizes) {
			t.Errorf("%s: record sizes %v, want %v", name, got, tc.sizes)
		}
	}
}

// onceReader returns its data together with an error, and after that only EOF: the
// I/O error is reported exactly once, as some readers do.
type onceReader struct {
	data []byte
	err  error
	done bool
}

func (o *onceReader) Read(p []byte) (int, error) {
	if o.done {
		return 0, io.EOF
	}
	o.done = true
	return copy(p, o.data), o.err
}

func TestReaderDoesNotLoseAnIOErrorThatWasReportedOnce(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"line mode":          rec("0001") + "\r\n" + rec("0200") + "\r\n" + "partial",
		"block mode":         rec("0001") + rec("0200") + "partial",
		"tiny file":          "abc",
		"end of file tail":   rec("0001") + "\r\n",
		"complete in window": rec("0001") + "\n" + rec("0200") + "\n",
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := collect(gdv.NewReader(&onceReader{data: []byte(input), err: io.ErrUnexpectedEOF}, gdv.WithCatalog(new(catalog.Catalog))).Records())
			if len(got) == 0 || !errors.Is(got[len(got)-1].err, io.ErrUnexpectedEOF) {
				t.Fatalf("results = %v, want the error at the end", got)
			}
			for _, g := range got[:len(got)-1] {
				if g.err != nil {
					t.Errorf("error %v before the end", g.err)
				}
			}
		})
	}
}

func TestPiecesOfACutLineHaveNoLayout(t *testing.T) {
	t.Parallel()
	// The second piece is a valid record by its bytes, but it does not start at a record boundary.
	valid := put("0100", map[int]string{256: "1"})
	input := rec("0001") + "\n" + strings.Repeat("A", 4096) + valid + "\n" + valid + "\n"
	got := collect(gdv.NewReader(strings.NewReader(input), gdv.WithCatalog(miniCatalog(t))).Records())
	if len(got) != 4 {
		t.Fatalf("records = %d, want 4", len(got))
	}
	if got[2].rec.Layout() != nil || !slices.Contains(kinds(got[2].rec), gdv.LineCut) {
		t.Errorf("the piece after the cut: layout %v, issues %v; want none and LineCut", got[2].rec.Layout(), kinds(got[2].rec))
	}
	if got[3].rec.Layout() == nil || len(kinds(got[3].rec)) != 0 {
		t.Errorf("the record after the line is cut: layout %v, issues %v; want a layout and no issue", got[3].rec.Layout(), kinds(got[3].rec))
	}
}

func TestReaderKeepsTheLastByteOfAFullLastRecord(t *testing.T) {
	t.Parallel()
	for name, last := range map[string]string{"Ctrl-Z": "\x1a", "CR": "\r"} {
		record := rec("9999")[:255] + last
		for mode, input := range map[string]string{"line mode": rec("0001") + "\n" + record, "block mode": rec("0001") + record} {
			got := collect(gdv.NewReader(strings.NewReader(input), gdv.WithCatalog(new(catalog.Catalog))).Records())
			if n := len(got[len(got)-1].rec.Raw()); n != 256 {
				t.Errorf("%s, %s: last record has %d bytes, want 256", name, mode, n)
			}
		}
	}
	// A shorter record, though, loses the end-of-file mark: it was not content.
	got := collect(gdv.NewReader(strings.NewReader(rec("0001")+"\n9999 abc\x1a"), gdv.WithCatalog(new(catalog.Catalog))).Records())
	if n := len(got[1].rec.Raw()); n != 8 {
		t.Errorf("short last record has %d bytes, want 8", n)
	}
}

func TestReaderChoosesTheFramingByTheFirstLineEnding(t *testing.T) {
	t.Parallel()
	sizes := func(input string) []int {
		var out []int
		for _, g := range collect(gdv.NewReader(strings.NewReader(input), gdv.WithCatalog(new(catalog.Catalog))).Records()) {
			out = append(out, len(g.rec.Raw()))
		}
		return out
	}
	mimeBlock := mime("9951", map[int]string{100: "\n"})
	tests := map[string]struct {
		input string
		sizes []int
	}{
		"block file with an LF inside a MIME record": {rec("0001") + mimeBlock + rec("9999"), []int{256, 256, 256}},
		"the same file in line mode would be wrong":  {rec("0001") + rec("0200") + mimeBlock + rec("9999"), []int{256, 256, 256, 256}},
		"block file, LF early in the first record":   {mime("9951", map[int]string{50: "\n"}) + rec("0001") + rec("9999"), []int{256, 256, 256}},
		"LF early, then no record type":              {mime("9951", map[int]string{100: "\n"}) + rec("ABCD"), []int{99, 156 + 256}},
		"LF early, third block has no record type":   {mime("9951", map[int]string{100: "\n"}) + rec("0001") + rec("ABCD"), []int{99, 156 + 256 + 256}},
		"LF early, the file ends after four bytes":   {mime("9951", map[int]string{100: "\n"}) + "ABCD", []int{99, 160}},
		"the file starts with an LF":                 {"\n0001 abc\n", []int{0, 8}},
		"first LF at byte 257":                       {rec("0001") + "\n" + rec("9999"), []int{256, 256}},
		"first LF at byte 258 after CR":              {rec("0001") + "\r\n" + rec("9999"), []int{256, 256}},
		// 257 to 259 bytes: the probe cannot see a record type behind the LF yet,
		// so the LF is not a line ending (block mode); from 260 bytes it is.
		"a record, an LF and one byte (258 bytes)":  {rec("0001") + "\nx", []int{256, 2}},
		"a record, an LF and two bytes (259 bytes)": {rec("0001") + "\nxy", []int{256, 3}},
		"a record, an LF and three bytes (260)":     {rec("0001") + "\nxyz", []int{256, 3}},
		// an LF that ends the file does not count for the probe; this one is at byte 510, the last but one of its stretch
		"a record, a short one and an LF that ends the file": {rec("0001") + rec("0002")[:254] + "\n", []int{256, 254}},
		"short lines are lines":                              {"abc\ndef\n", []int{3, 3}},
		"short lines that start with digits":                 {"0001 abc\n0002 def\n" + rec("9999"), []int{8, 8, 256}},
		"CR-only line endings are no line endings":           {"ab\rcd\r", []int{5}},
		"CR-only records are cut as blocks":                  {rec("0001") + "\r" + rec("9999"), []int{256, 256, 1}},
	}
	for name, tc := range tests {
		if got := sizes(tc.input); !slices.Equal(got, tc.sizes) {
			t.Errorf("%s: record sizes %v, want %v", name, got, tc.sizes)
		}
		if out := roundTrip(t, tc.input); out != tc.input {
			t.Errorf("%s: the bytes read are not the bytes written", name)
		}
	}
}

func TestReaderJoinsMimeLinesOnlyIfTheEndLooksLikeTheRecord(t *testing.T) {
	t.Parallel()
	good := mime("9951", map[int]string{100: "\r\n"})
	tests := map[string]string{
		"blanks instead of the sequence number": good[:247] + "        " + good[255:],
		"letters in the sequence number":        good[:247] + "0000000A" + good[255:],
		"letter in its first byte":              good[:247] + "A0000001" + good[255:],
		"no part number":                        good[:255] + " ",
	}
	for name, record := range tests {
		got := collect(gdv.NewReader(strings.NewReader(rec("0001")+"\n"+record+"\n"), gdv.WithCatalog(new(catalog.Catalog))).Records())
		if len(got) != 3 {
			t.Errorf("%s: %d records, want the line kept as two (3 in all)", name, len(got))
		}
	}
	if got := collect(gdv.NewReader(strings.NewReader(rec("0001")+"\n"+good+"\n"), gdv.WithCatalog(new(catalog.Catalog))).Records()); len(got) != 2 {
		t.Errorf("a proper MIME record: %d records, want 2", len(got))
	}
}

func TestReaderCutsAFinalLineOverFourKiBToo(t *testing.T) {
	t.Parallel()
	got := collect(gdv.NewReader(strings.NewReader(rec("0001")+"\n"+strings.Repeat("A", 4097)), gdv.WithCatalog(new(catalog.Catalog))).Records())
	var sizes []int
	for _, g := range got {
		sizes = append(sizes, len(g.rec.Raw()))
	}
	if !slices.Equal(sizes, []int{256, 4096, 1}) {
		t.Errorf("record sizes %v, want [256 4096 1]", sizes)
	}
}

// issuesCatalog has one record type for each way a layout choice can turn out.
func issuesCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	weak := func(v string) []catalog.Discriminator {
		return []catalog.Discriminator{{Pos: 100, Values: []string{v}, Weak: true}}
	}
	c, err := catalog.New(catalog.Data{Layouts: []catalog.LayoutData{
		{RecordType: "0100", Part: "1", PartPos: 256},
		{RecordType: "0100", Part: "2", PartPos: 256},
		{RecordType: "0300", Part: "1", PartPos: 256},
		{RecordType: "0400", Part: "1", PartPos: 256, Discriminators: weak("A")},
		{RecordType: "0400", Part: "1", PartPos: 256, Discriminators: weak("B")},
		{RecordType: "0500", Part: "1", PartPos: 256, Discriminators: weak("A")},
		{RecordType: "0210", LineOfBusiness: catalog.Fallback, Part: "1", PartPos: 256},
		{RecordType: "0210", LineOfBusiness: "050", Part: "1", PartPos: 256},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestIssuesFollowTheLayoutChoice(t *testing.T) {
	t.Parallel()
	c := issuesCatalog(t)
	tests := map[string]struct {
		record string
		want   []gdv.IssueKind
	}{
		"certain":                       {put("0100", map[int]string{256: "1"}), nil},
		"unknown part of a known type":  {put("0100", map[int]string{256: "7"}), []gdv.IssueKind{gdv.RecordUnknown}},
		"unknown record type":           {put("0999", map[int]string{256: "1"}), nil},
		"empty number, first part":      {put("0300", nil), []gdv.IssueKind{gdv.NumberEmpty}},
		"ambiguous":                     {put("0400", map[int]string{256: "1"}), []gdv.IssueKind{gdv.LayoutAmbiguous}},
		"weak discriminator mismatch":   {put("0500", map[int]string{256: "1", 100: "B"}), []gdv.IssueKind{gdv.DiscriminatorMismatch}},
		"fallback":                      {put("0210", map[int]string{11: "999", 256: "1"}), []gdv.IssueKind{gdv.FallbackUsed}},
		"own line of business":          {put("0210", map[int]string{11: "050", 256: "1"}), nil},
		"too long: no unknown, no hint": {put("0100", map[int]string{256: "7"}) + "x", []gdv.IssueKind{gdv.RecordTooLong}},
	}
	for name, tc := range tests {
		got := collect(gdv.NewReader(strings.NewReader(rec("0001")+"\n"+tc.record+"\n"), gdv.WithCatalog(orZero(c))).Records())[1].rec
		if k := kinds(got); !slices.Equal(k, tc.want) {
			t.Errorf("%s: issues = %v, want %v", name, k, tc.want)
		}
	}
	// A piece of a cut line is not at a record boundary: no layout, and no RecordUnknown on top of LineCut.
	piece := rec("0001") + "\n" + strings.Repeat("A", 4096) + put("0100", map[int]string{256: "7"}) + "\n"
	if k := kinds(collect(gdv.NewReader(strings.NewReader(piece), gdv.WithCatalog(orZero(c))).Records())[2].rec); !slices.Equal(k, []gdv.IssueKind{gdv.LineCut}) {
		t.Errorf("piece of a cut line: issues = %v, want [LineCut]", k)
	}
	if is := readOne(t, c, put("0100", map[int]string{256: "7"})).Issues(); is[0].RecordType != "0100" || is[0].Part != "" {
		t.Errorf("RecordUnknown names %+v, want the record type the catalog knows and no part", is[0])
	}
}

// A line the directory does not list (041 of real files) is not read with the
// fallback layouts: the reader says so with FallbackUsed (they were looked at)
// and RecordUnknown (none was chosen).
func TestIssuesOfALineTheDirectoryDoesNotList(t *testing.T) {
	t.Parallel()
	c, err := catalog.New(catalog.Data{
		Layouts: []catalog.LayoutData{
			{RecordType: "0210", LineOfBusiness: catalog.Fallback, Part: "1", PartPos: 256},
			{RecordType: "0210", LineOfBusiness: "050", Part: "1", PartPos: 256},
		},
		LinesOfBusiness: []catalog.LineOfBusinessData{{Code: "050"}, {Code: "296"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for line, want := range map[string][]gdv.IssueKind{
		"041": {gdv.RecordUnknown, gdv.FallbackUsed},
		"296": {gdv.FallbackUsed},
		"050": nil,
	} {
		r := readOne(t, c, put("0210", map[int]string{11: line, 256: "1"}))
		if got := kinds(r); !slices.Equal(got, want) {
			t.Errorf("line %s: issues = %v, want %v", line, got, want)
		}
		if line == "041" && r.Choice().Layout != nil {
			t.Error("line 041 got a layout")
		}
	}
}

func TestWritingARecordFromAsGivesTheOriginalBytes(t *testing.T) {
	t.Parallel()
	c := issuesCatalog(t)
	input := bom + put("0400", map[int]string{256: "1"}) + "\r\n" + rec("9999") + "\n"
	var out bytes.Buffer
	w := gdv.NewWriter(&out)
	for r, err := range gdv.NewReader(strings.NewReader(input), gdv.WithCatalog(orZero(c))).Records() {
		if err != nil {
			t.Fatal(err)
		}
		if cands := r.Candidates(); len(cands) > 0 {
			as, err := r.As(cands[0])
			if err != nil {
				t.Fatal(err)
			}
			r = as
		}
		if err := w.Write(r); err != nil {
			t.Fatal(err)
		}
	}
	if out.String() != input {
		t.Errorf("wrote %d bytes that differ from the %d bytes read", out.Len(), len(input))
	}
}

func TestReaderReadsLinesOfAnyLengthNearTheRecordLengthAsLines(t *testing.T) {
	t.Parallel()
	// Lines of digits only: the check for the start of a record type cannot tell them from blocks, only the
	// place of the line endings can.
	for _, length := range []int{254, 255, 256, 257} {
		for name, ending := range map[string]string{"LF": "\n", "CRLF": "\r\n"} {
			line := strings.Repeat("0", length) + ending
			got := collect(gdv.NewReader(strings.NewReader(strings.Repeat(line, 4)), gdv.WithCatalog(new(catalog.Catalog))).Records())
			if len(got) != 4 || len(got[0].rec.Raw()) != length {
				t.Errorf("%d bytes + %s: %d records, first of %d bytes; want 4 lines of %d", length, name, len(got), len(got[0].rec.Raw()), length)
			}
		}
	}
}

func TestIssuesOfRecordsOutsideTheChoiceNameNoRecordType(t *testing.T) {
	t.Parallel()
	c := issuesCatalog(t)
	long := put("0100", map[int]string{256: "1"}) + "x"
	piece := strings.Repeat("A", 4096) + put("0100", map[int]string{256: "7"})
	for name, input := range map[string]string{"too long": long, "piece of a cut line": piece} {
		got := collect(gdv.NewReader(strings.NewReader(rec("0001")+"\n"+input+"\n"+rec("0001")+"\n"), gdv.WithCatalog(orZero(c))).Records())
		for _, g := range got[1 : len(got)-1] {
			for _, is := range g.rec.Issues() {
				if is.RecordType != "" || is.Part != "" {
					t.Errorf("%s: issue %v names record type %q part %q taken from bytes that are not at a record start", name, is.Kind, is.RecordType, is.Part)
				}
			}
		}
	}
}

// A zero Reader and a Reader of a nil source have nothing to read: Records says so with one error and
// ends, without a panic.
func TestReaderWithoutASourceIsAnInvalidOption(t *testing.T) {
	t.Parallel()
	for name, r := range map[string]*gdv.Reader{
		"zero value":             {},
		"nil source":             gdv.NewReader(nil, gdv.WithCatalog(new(catalog.Catalog))),
		"nil source with option": gdv.NewReader(nil, gdv.WithCatalog(new(catalog.Catalog)), gdv.WithEncoding(gdv.CP850)),
	} {
		var errs []error
		for rec, err := range r.Records() {
			if rec != nil {
				t.Errorf("%s: a record came out of nothing", name)
			}
			errs = append(errs, err)
		}
		if len(errs) != 1 || !errors.Is(errs[0], gdv.ErrInvalidOption) {
			t.Errorf("%s: errors = %v, want one ErrInvalidOption", name, errs)
		}
	}
}

// SPDX-License-Identifier: MIT

package catalog

import (
	"slices"
	"strconv"

	"github.com/schroeer-haren/gdv/internal/wire"
)

// ChoiceKind says whether a layout was chosen.
type ChoiceKind uint8

const (
	// Unknown means no layout applies. It is the zero value.
	Unknown ChoiceKind = iota
	// Certain means exactly one layout applies; the flags of the Choice name the
	// assumptions made on the way.
	Certain
	// Ambiguous means several layouts apply and none is chosen: wrong fields
	// are worse than none.
	Ambiguous
)

var choiceKindNames = [...]string{Unknown: "Unknown", Certain: "Certain", Ambiguous: "Ambiguous"}

// String returns the name of the kind.
func (k ChoiceKind) String() string {
	if int(k) < len(choiceKindNames) {
		return choiceKindNames[k]
	}
	return "ChoiceKind(" + strconv.Itoa(int(k)) + ")"
}

// Origin says where the layouts a choice was made from come from: whose layouts
// the record was measured against, whatever the outcome. A caller that shows a
// layout to a user asks it, not the line of business of the layout.
type Origin uint8

const (
	// OriginNone means no layouts were considered: the record type is unknown, or
	// the line of business has none and no fallback applies. It is the zero value.
	OriginNone Origin = iota
	// OriginOwn means the layouts of the record's own line of business, or of its
	// record type if that has no lines of business.
	OriginOwn
	// OriginGroup means the layouts of the line whose records the record's line
	// uses (LineOfBusinessData.Group).
	OriginGroup
	// OriginFallback means the layouts of the line Fallback: the record's line has
	// none of its own.
	OriginFallback
	// OriginMainLine means the layouts of the main line of a subline that has none
	// of its own (LineOfBusinessData.MainLine). They are never more than
	// Candidates.
	OriginMainLine
)

var originNames = [...]string{OriginNone: "None", OriginOwn: "Own", OriginGroup: "Group", OriginFallback: "Fallback", OriginMainLine: "MainLine"}

// String returns the name of the origin.
func (o Origin) String() string {
	if int(o) < len(originNames) {
		return originNames[o]
	}
	return "Origin(" + strconv.Itoa(int(o)) + ")"
}

// Choice is the result of Choose.
type Choice struct {
	// Layout is set only for Certain.
	Layout *Layout
	Kind   ChoiceKind
	// Candidates are the layouts whose hard discriminators hold, set for
	// Ambiguous; for Unknown when the part number is empty at the number
	// position of every layout of the group; and for Unknown when the layouts
	// are only offered, never chosen from: those of the fallback for a line the
	// directory does not list, and those of the main line of a subline (Origin
	// says which; the Layout.LineOfBusiness of a candidate is then not the
	// record's). They are empty for Certain, for an unknown record type and for
	// a part number that is filled but unknown.
	Candidates []*Layout
	// NoNumber is set if the part number is empty and the first part was
	// assumed, which happens only in groups with a single layout and in groups
	// known to deliver the number empty.
	NoNumber bool
	// Origin is where the layouts considered come from: the record's line, the
	// line whose records it uses, the fallback or the main line of a subline.
	Origin Origin
	// WeakMismatch is set if the chosen layout is the only one that fits but a
	// weak discriminator (a repetition of the part number) finds another,
	// non-blank value. A blank one is no mismatch.
	WeakMismatch bool
	// KnownType is set if the catalog has layouts for the record's type, whatever
	// the outcome: it tells an unknown part number of a known type from a type the
	// catalog does not describe. It is not set for a record over RecordLen bytes.
	KnownType bool
	// Version is the version of the layouts the choice was made from: the
	// version of the chosen layout, or of the layouts that did not fit. "" if the
	// catalog knows no version for them, or the record type is unknown.
	Version string
	// VersionGuessed is set if the record's version was not read from the header
	// but inferred: from the other versions in the header, or because there was
	// no header and several versions of the layouts fit. A record that fits only
	// one version is not a guess.
	VersionGuessed bool
	// VersionUnknown is set on a header record 0001 if one of its slots holds
	// bytes that are no version, or a version that the catalog does not describe
	// for the record type and line. It is the evidence for the whole package and
	// reported once, there; the records after it, whose version the header names
	// wrongly, are only VersionGuessed (they are read with the newest version
	// below the one named, or the newest).
	VersionUnknown bool

	group []*Layout // the layouts the choice was made from; see Admits
}

// Admits reports whether l belongs to the layouts the record could have: those
// of its record type and line of business, of the line whose records it uses, or
// of the fallback where it applies, whichever the choice was made from.
func (c Choice) Admits(l *Layout) bool { return slices.Contains(c.group, l) }

// Fallback is the line of business of a layout that holds for every line of
// business that has no layout of its own in the record type (0210, 0211, 0220 and
// 0221 of the GDV have such a "000" layout).
const Fallback = "000"

// group is the set of layouts a record can belong to: the layouts of its record
// type, and if the type has lines of business, of its line, of the line whose
// records it uses, or of the fallback.
type group struct {
	layouts []*Layout
	key     groupKey
	origin  Origin
	// refused marks layouts that are only candidates, and no layout is chosen from
	// them: the fallback layouts of a line the directory does not list, and the
	// layouts of the main line of a subline.
	refused bool
}

// groupKey names a group: the record type and, if the type has lines of
// business, the line whose layouts the group holds ("" if it has none).
type groupKey struct{ recordType, line string }

// occupiedGroups are the groups in which real deliveries leave the part number
// empty and are known to mean the first part: motor 0220.051 to 0220.054 and
// household contents 0210.130. The proof is the sample file of the GDV (11 of its
// 165 records, and a corrected version sets the number to 1 every time).
var occupiedGroups = map[groupKey]bool{
	{"0220", "051"}: true, {"0220", "052"}: true, {"0220", "053"}: true, {"0220", "054"}: true,
	{"0210", "130"}: true,
}

// Choose finds the layout of a record.
//
// The group of a record is its record type; if the type has lines of business,
// the record type and the line of business, or the line whose records it uses
// (LineOfBusinessData.Group). A layout of the record's exact line beats the
// group's. Choice.Origin says which of these the layouts came from.
//
// A record whose line, and whose group, has no layout in any of 0210, 0211, 0220
// and 0221 falls back to the layouts of Fallback, but only in these four types,
// only for a line the directory lists and not for a line marked NoLineRecords;
// once the line has a layout in any of them, no fallback applies, not even for a
// part the line lacks: wrong fields are worse than none. A line the directory
// does not list (a catalog without a directory lists none and gives the
// fallback to every line) is Unknown with the fallback layouts as its candidates:
// the general layout would read its fields wrongly without a sign.
//
// A subline (LineOfBusinessData.MainLine: 041 of 040, 029 of 020) that has no
// layout of its own is Unknown, with the layouts of its main line that fit the
// record as Candidates and an Origin of OriginMainLine, in any record type that
// has lines of business: nothing in the description says its records are laid out
// like the main line's, so no layout is chosen. Record.As reads the record with
// one of them. Without a version from the header, the candidates of every version
// that fits are offered, newest first, and the version is a guess.
//
// A catalog can hold several versions of a layout, as the GDV changes a record
// type from release to release. The version comes from the header of the
// package (Catalog.Header), whose slot for the record type and line holds it:
// those layouts are used, and only those, because a part another version has
// is not read with the fields of this one. A version the catalog does not
// describe takes the newest below it (the newest if there is none). A blank
// slot, or none, is inferred from the other slots of the header: the release
// that agrees with most of them, the newest on a tie, says which version it
// had. Without a header, without a release that agrees with any slot, or for a
// record type the releases do not know, the newest version in which a layout
// fits is chosen. Whatever was not read from a slot sets VersionGuessed. The
// header records 0001 themselves are always read without a header, and they
// carry VersionUnknown for the whole package.
//
// A record longer than RecordLen bytes has no layout: after a multi-byte
// character every position is wrong. A shorter one is read as if blanks followed.
func (c *Catalog) Choose(h Header, record []byte) Choice {
	if len(record) > RecordLen {
		return Choice{}
	}
	record = padded(record)
	g := c.groupOf(record)
	choice := c.decideVersion(g, h, record)
	if g.key.recordType == headerType && choice.Kind == Certain {
		choice.VersionUnknown = c.namesUnknown(record, choice.Layout.Part())
	}
	choice.group = g.layouts
	choice.KnownType = c.types[string(record[:wire.RecordTypeLen])]
	return choice
}

// padded returns the record extended with blanks to RecordLen bytes.
func padded(record []byte) []byte {
	if len(record) == RecordLen {
		return record
	}
	out := make([]byte, RecordLen)
	n := copy(out, record)
	for i := n; i < RecordLen; i++ {
		out[i] = ' '
	}
	return out
}

// decide picks the layout of the group that fits the record. A layout fits if
// its part number and hard discriminators hold. Weak discriminators only rule
// out: a layout whose weak discriminator finds another, non-blank value drops
// out, unless it is the only one that fits (then WeakMismatch is set). A blank
// weak position rules out nothing, and a weak discriminator that holds does not
// beat a blank one: writers leave repetitions blank, and the blank one may be
// the right part.
func (g group) decide(record []byte) Choice {
	var fit, kept []*Layout
	for _, l := range g.layouts {
		if !l.hasPart(record) || !l.holdsHard(record) {
			continue
		}
		fit = append(fit, l)
		if !l.contradicted(record) {
			kept = append(kept, l)
		}
	}
	if g.refused {
		return Choice{Candidates: fit, Origin: g.origin}
	}
	switch {
	case len(fit) == 0:
		return g.withoutNumber(record)
	case len(fit) == 1:
		return g.chosen(fit[0], len(kept) == 0)
	case len(kept) == 1:
		return g.chosen(kept[0], false)
	default:
		return Choice{Kind: Ambiguous, Candidates: fit, Origin: g.origin}
	}
}

// withoutNumber handles a record that fits no layout by its part number: only if
// the number is empty everywhere is the first part assumed, and only in groups
// where that is proven or the only choice.
func (g group) withoutNumber(record []byte) Choice {
	var candidates []*Layout
	for _, l := range g.layouts {
		if l.data.PartPos != NoPartNumber && !isBlank(l.number(record)) {
			return Choice{Origin: g.origin} // a number that is filled but unknown is not an empty one
		}
		if l.holdsHard(record) {
			candidates = append(candidates, l)
		}
	}
	if first := firstPart(candidates); first != nil && (len(g.layouts) == 1 || occupiedGroups[g.key]) {
		c := g.chosen(first, false)
		c.NoNumber = true
		return c
	}
	return Choice{Candidates: candidates, Origin: g.origin}
}

// firstPart returns the layout with the lowest part number, or nil if there is none
// or several have it.
func firstPart(layouts []*Layout) *Layout {
	var first *Layout
	unique := false
	for _, l := range layouts {
		switch {
		case first == nil || l.data.Part < first.data.Part:
			first, unique = l, true
		case l.data.Part == first.data.Part:
			unique = false
		}
	}
	if !unique {
		return nil
	}
	return first
}

func (g group) chosen(l *Layout, weakMismatch bool) Choice {
	return Choice{Layout: l, Kind: Certain, Origin: g.origin, WeakMismatch: weakMismatch}
}

// groupOf returns the layouts the record can belong to.
func (c *Catalog) groupOf(record []byte) group {
	recordType := string(record[wire.RecordTypePos-1 : wire.RecordTypePos-1+wire.RecordTypeLen])
	lob := string(record[wire.LineOfBusinessPos-1 : wire.LineOfBusinessPos-1+wire.LineOfBusinessLen])
	var ofType []*Layout
	for _, l := range c.layouts {
		if l.data.RecordType == recordType {
			ofType = append(ofType, l)
		}
	}
	if len(ofType) == 0 || ofType[0].data.LineOfBusiness == "" {
		origin := OriginOwn
		if len(ofType) == 0 {
			origin = OriginNone
		}
		return group{layouts: ofType, key: groupKey{recordType: recordType}, origin: origin}
	}
	for _, line := range []string{lob, c.definingLine(lob)} {
		if own := withLine(ofType, line); len(own) > 0 {
			origin := OriginOwn
			if line != lob {
				origin = OriginGroup
			}
			return group{layouts: own, key: groupKey{recordType, line}, origin: origin}
		}
	}
	// a subline without layouts of its own: the layouts of its main line are
	// candidates, in every record type that has lines, not only the four with a fallback
	if main := c.lines[lob].MainLine; main != "" {
		if layouts := withLine(ofType, main); len(layouts) > 0 {
			return group{layouts: layouts, key: groupKey{recordType, main}, origin: OriginMainLine, refused: true}
		}
	}
	if wire.HasFallback(recordType) && !c.lines[lob].NoLineRecords && !c.hasFallbackLayoutFor(lob) {
		return group{layouts: withLine(ofType, Fallback), key: groupKey{recordType, Fallback}, origin: OriginFallback, refused: !c.listsLine(lob)}
	}
	return group{}
}

// listsLine reports whether the line of business is in the directory. A catalog
// without a directory lists no line and cannot say that one is missing.
func (c *Catalog) listsLine(lob string) bool {
	_, ok := c.lines[lob]
	return ok || len(c.lines) == 0
}

// hasFallbackLayoutFor reports whether the line of business, or the line whose
// records it uses, has a layout of its own in one of the fallback record types.
func (c *Catalog) hasFallbackLayoutFor(lob string) bool {
	for _, l := range c.layouts {
		if wire.HasFallback(l.data.RecordType) && l.data.LineOfBusiness != Fallback &&
			(l.data.LineOfBusiness == lob || l.data.LineOfBusiness == c.definingLine(lob)) {
			return true
		}
	}
	return false
}

func withLine(layouts []*Layout, line string) []*Layout {
	var out []*Layout
	for _, l := range layouts {
		if l.data.LineOfBusiness == line {
			out = append(out, l)
		}
	}
	return out
}

// hasPart reports whether the record carries the layout's part number at the
// layout's position; a part without a number always has it.
func (l *Layout) hasPart(record []byte) bool {
	return l.data.PartPos == NoPartNumber || string(l.number(record)) == l.data.Part
}

// number returns the bytes at the layout's part number position.
func (l *Layout) number(record []byte) []byte {
	return record[l.data.PartPos-1 : l.data.PartPos-1+partLen]
}

// holdsHard reports whether the hard discriminators hold.
func (l *Layout) holdsHard(record []byte) bool {
	for _, d := range l.data.Discriminators {
		if !d.Weak && !d.holds(record) {
			return false
		}
	}
	return true
}

// contradicted reports whether a weak discriminator finds another value than
// its own. Blanks are no value: they say nothing about the part.
func (l *Layout) contradicted(record []byte) bool {
	for _, d := range l.data.Discriminators {
		if got := d.at(record); d.Weak && !d.holds(record) && !isBlank(got) {
			return true
		}
	}
	return false
}

// at returns the bytes of the record the discriminator looks at. New made sure
// that every value has the length of the first.
func (d Discriminator) at(record []byte) []byte {
	return record[d.Pos-1 : d.Pos-1+len(d.Values[0])]
}

// holds reports whether the bytes at the position are one of the values.
func (d Discriminator) holds(record []byte) bool {
	return slices.Contains(d.Values, string(d.at(record)))
}

func isBlank(b []byte) bool {
	for _, c := range b {
		if c != ' ' {
			return false
		}
	}
	return true
}

// definingLine returns the line of business whose layouts the records of lob
// use: its group in the line-of-business directory, or lob itself.
func (c *Catalog) definingLine(lob string) string {
	if g := c.lines[lob].Group; g != "" {
		return g
	}
	return lob
}

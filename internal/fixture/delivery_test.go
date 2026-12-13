// SPDX-License-Identifier: MIT

package fixture

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/schroeer-haren/gdv/internal/wire"

	"github.com/schroeer-haren/gdv"
	"github.com/schroeer-haren/gdv/catalog"
	"github.com/schroeer-haren/gdv/portfolio"
)

// specOf lists the records of layouts as runs.
func specOf(layouts []*catalog.Layout) []RecordSpec {
	var out []RecordSpec
	for _, l := range layouts {
		out = append(out, RecordSpec{RecordType: l.RecordType(), Line: l.LineOfBusiness(), Part: l.Part(), Repeat: 1})
	}
	return out
}

// slotsOf returns the slots of a header as the release of the date names them.
func slotsOf(g *Gen, headerVersion, date string) []string {
	rel, _ := g.Cat.Release(date)
	named := map[[2]string]string{}
	for _, v := range rel.Versions {
		named[[2]string{v.RecordType, v.Line}] = v.Version
	}
	var out []string
	for _, s := range g.Cat.HeaderSlots(headerVersion) {
		out = append(out, named[[2]string{s.RecordType, s.Line}])
	}
	return out
}

// newestSpec is a delivery of the newest release: two packages, each with two contracts of line 040.
func newestSpec(t *testing.T, g *Gen) Delivery {
	t.Helper()
	rel := newest(t, g)
	_, headerVersion := g.versionsOf("", "")
	slots := slotsOf(g, headerVersion, "")
	contracts := []ContractSpec{
		{Line: lineA, Records: specOf(plans(rel, lineA)[1].layouts)},
		{Line: lineA, Records: append(specOf(plans(rel, lineA)[2].layouts), RecordSpec{"0200", "", "1", 3})},
	}
	return Delivery{Name: "delivery/test", Packages: []PackageSpec{
		{HeaderVersion: headerVersion, Slots: slots, Contracts: contracts},
		{HeaderVersion: headerVersion, Slots: slots, Contracts: contracts[:1]},
	}}
}

// triples lists the (record type, line, part) of the records of a contract as runs.
func triples(c portfolio.Contract) []RecordSpec {
	var out []RecordSpec
	for _, r := range c.Records() {
		l := r.Layout()
		if l == nil {
			continue
		}
		rs := RecordSpec{l.RecordType(), l.LineOfBusiness(), l.Part(), 1}
		if n := len(out); n > 0 && out[n-1].RecordType == rs.RecordType && out[n-1].Line == rs.Line && out[n-1].Part == rs.Part {
			out[n-1].Repeat++
			continue
		}
		out = append(out, rs)
	}
	return out
}

func runs(in []RecordSpec) []RecordSpec {
	var out []RecordSpec
	for _, r := range in {
		if n := len(out); n > 0 && out[n-1].RecordType == r.RecordType && out[n-1].Line == r.Line && out[n-1].Part == r.Part {
			out[n-1].Repeat += r.Repeat
			continue
		}
		out = append(out, r)
	}
	return out
}

func TestRealDeliveryWritesThePackagesAndContractsOfItsSpec(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	spec := newestSpec(t, g)
	data, err := g.Delivery(spec)
	if err != nil {
		t.Fatal(err)
	}
	_, packages := readPackages(t, g.Cat, data)
	if len(packages) != len(spec.Packages) {
		t.Fatalf("%d packages, want %d", len(packages), len(spec.Packages))
	}
	keys := map[portfolio.Key]bool{}
	for i, p := range packages {
		for _, c := range p.Contracts() {
			if keys[c.Key()] {
				t.Errorf("package %d: a policy number is used twice in the file", i)
			}
			keys[c.Key()] = true
		}
		if len(p.Issues()) != 0 {
			t.Errorf("package %d has issues %v", i, p.Issues())
		}
		contracts := p.Contracts()
		if len(contracts) != len(spec.Packages[i].Contracts) {
			t.Fatalf("package %d: %d contracts, want %d", i, len(contracts), len(spec.Packages[i].Contracts))
		}
		for j, c := range contracts {
			got, want := triples(c), runs(spec.Packages[i].Contracts[j].Records)
			if len(got) != len(want) {
				t.Errorf("package %d contract %d: %d runs, want %d", i, j, len(got), len(want))
				continue
			}
			for k := range want {
				if got[k] != want[k] {
					t.Errorf("package %d contract %d run %d: %+v, want %+v", i, j, k, got[k], want[k])
				}
			}
		}
	}
}

func TestRealDeliveryIsDeterministicAndFollowsTheSalt(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	spec := newestSpec(t, g)
	a, _ := g.Delivery(spec)
	b, _ := g.Delivery(spec)
	other, _ := (&Gen{Cat: g.Cat, Salt: "other/"}).Delivery(spec)
	renamed := spec
	renamed.Name = "delivery/other"
	c, _ := g.Delivery(renamed)
	if len(a) == 0 || !bytes.Equal(a, b) {
		t.Error("two runs differ, or are empty")
	}
	if bytes.Equal(a, other) || bytes.Equal(a, c) {
		t.Error("another salt or name gave the same bytes")
	}
}

// The slots of the header say which version each record type has: a filled slot names the version
// the records are written with, a blank one stays blank and the reader infers, an unknown one is
// bytes no version of the catalog has.
func TestRealDeliveryWritesTheVersionSlotsOfTheHeader(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	spec := newestSpec(t, g)
	_, headerVersion := g.versionsOf("", "")
	slots := g.Cat.HeaderSlots(headerVersion)
	oldVersions, _ := g.versionsOf("2013-07-01", lineA)
	newVersions, _ := g.versionsOf("", lineA)
	// the slots of line 040 take the versions of 2013; one of them differs between the two releases
	older := slotsOf(g, headerVersion, "")
	target, blank := -1, -1
	for i, s := range slots {
		switch {
		case s.Line == lineA && oldVersions[s.RecordType] != "":
			older[i] = oldVersions[s.RecordType]
			if oldVersions[s.RecordType] != newVersions[s.RecordType] && target < 0 {
				target = i
			}
		case s.Line != lineA && s.Line != "" && blank < 0:
			blank = i
		}
	}
	if target < 0 || blank < 0 {
		t.Fatalf("no slot of line 040 changed between 2013 and 2023 (%d), or no slot of another line (%d)", target, blank)
	}
	older[blank] = ""
	unknown := slotsOf(g, headerVersion, "")
	unknown[target] = "?"
	spec.Packages[0].Slots, spec.Packages[1].Slots = older, unknown
	data, err := g.Delivery(spec)
	if err != nil {
		t.Fatal(err)
	}
	_, packages := readPackages(t, g.Cat, data)
	slotBytes := func(p *portfolio.Package, i int) string {
		for _, h := range p.Header() {
			if h.Part() == slots[i].Part {
				return string(h.Raw()[slots[i].Pos-1 : slots[i].Pos-1+wire.VersionSlotLen])
			}
		}
		t.Fatalf("no header part %s", slots[i].Part)
		return ""
	}
	if got := slotBytes(packages[0], target); got != older[target] {
		t.Errorf("slot %d holds %q, want %q", target, got, older[target])
	}
	if got := slotBytes(packages[0], blank); got != "   " {
		t.Errorf("a blank slot holds %q", got)
	}
	if got := slotBytes(packages[1], target); got != unknownSlot {
		t.Errorf("an unknown slot holds %q, want %q", got, unknownSlot)
	}
	unknownSeen := false
	for _, h := range packages[1].Header() {
		unknownSeen = unknownSeen || h.Choice().VersionUnknown
	}
	if !unknownSeen {
		t.Error("the reader does not call the version of the unknown slot unknown")
	}
	old := 0
	for _, r := range packages[0].Records() {
		l := r.Layout()
		if l == nil || l.LineOfBusiness() != lineA || oldVersions[l.RecordType()] == "" {
			continue
		}
		if l.Version() != oldVersions[l.RecordType()] {
			t.Errorf("%s %s is written with version %s, the slot says %s", l.RecordType(), l.Part(), l.Version(), oldVersions[l.RecordType()])
		}
		if oldVersions[l.RecordType()] != newVersions[l.RecordType()] {
			old++
		}
	}
	if old == 0 {
		t.Error("no record of line 040 is written with a version of 2013 that differs from 2023")
	}
}

func TestRealDeliveryFramesTheFile(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	base := newestSpec(t, g)
	for _, c := range []struct {
		name  string
		mod   func(*Delivery)
		check func(t *testing.T, data []byte)
	}{
		{"lf", func(d *Delivery) { d.Ending = gdv.LF }, func(t *testing.T, data []byte) {
			t.Helper()
			if bytes.Contains(data, []byte("\r\n")) || !bytes.Contains(data, []byte("\n")) {
				t.Error("not a file of line feeds")
			}
		}},
		{"block", func(d *Delivery) { d.Ending = gdv.NoLineEnding }, func(t *testing.T, data []byte) {
			t.Helper()
			if len(data)%256 != 0 || bytes.ContainsAny(data, "\r\n") {
				t.Errorf("%d bytes with line endings, want blocks of 256", len(data))
			}
		}},
		{"cp850", func(d *Delivery) { d.Encoding = gdv.CP850 }, func(t *testing.T, data []byte) {
			t.Helper()
			latin, err := g.Delivery(base)
			if err != nil || len(latin) != len(data) || bytes.Equal(latin, data) {
				t.Errorf("a CP850 file is the Latin1 file with other bytes for the umlauts (%v)", err)
			}
		}},
		{"bom", func(d *Delivery) { d.BOM = true }, func(t *testing.T, data []byte) {
			t.Helper()
			if !bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
				t.Error("no byte order mark")
			}
		}},
		{"eof", func(d *Delivery) { d.EOF = true }, func(t *testing.T, data []byte) {
			t.Helper()
			if data[len(data)-1] != 0x1A {
				t.Error("no end-of-file character")
			}
		}},
		{"utf8", func(d *Delivery) { d.UTF8 = true }, func(t *testing.T, data []byte) {
			t.Helper()
			if !utf8.Valid(data) {
				t.Error("not UTF-8")
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := base
			c.mod(&d)
			data, err := g.Delivery(d)
			if err != nil {
				t.Fatal(err)
			}
			c.check(t, data)
			if c.name != "utf8" {
				opts := []gdv.Option{}
				if d.Encoding == gdv.CP850 {
					opts = append(opts, gdv.WithEncoding(gdv.CP850))
				}
				if _, packages := readPackages(t, g.Cat, data, opts...); len(packages) != 2 {
					t.Errorf("%d packages read, want 2", len(packages))
				}
			}
		})
	}
}

func TestRealDeliveryRefusesWhatTheCatalogDoesNotFit(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	for _, c := range []struct {
		name string
		mod  func(*Delivery)
		want string
	}{
		{"needs a package", func(d *Delivery) { d.Packages = nil }, "needs a package"},
		{"header version of no release", func(d *Delivery) { d.Packages[0].HeaderVersion = "9.9" }, "header version"},
		{"too few slots", func(d *Delivery) { d.Packages[0].Slots = d.Packages[0].Slots[1:] }, "slots"},
		{"record of no layout", func(d *Delivery) { d.Packages[0].Contracts[0].Records[0].Part = "Z" }, "no layout"},
		{"repeat of zero", func(d *Delivery) { d.Packages[0].Contracts[0].Records[0].Repeat = 0 }, "repeat"},
		{"encoding the builder does not know", func(d *Delivery) { d.Encoding = gdv.Encoding(99) }, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := newestSpec(t, g)
			c.mod(&d)
			_, err := g.Delivery(d)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want an error naming %q", err, c.want)
			}
		})
	}
}

// The Plan of the delivery reaches every record.
func TestRealDeliveryAppliesThePlan(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	spec := newestSpec(t, g)
	spec.Plan = func(l *catalog.Layout, f catalog.Field, _ *Stream) FieldPlan {
		if l.RecordType() == typePerson && f.Pos == 44 {
			return FieldPlan{Treatment: TreatZeros}
		}
		return FieldPlan{}
	}
	data, err := g.Delivery(spec)
	if err != nil {
		t.Fatal(err)
	}
	records, _ := readPackages(t, g.Cat, data)
	seen := 0
	for _, r := range records {
		if r.RecordType() == typePerson && r.Part() == "1" {
			seen++
			if got := string(r.Raw()[43:73]); got != strings.Repeat("0", 30) {
				t.Errorf("the planned field holds %q", got)
			}
		}
	}
	if seen == 0 {
		t.Fatal("no person record")
	}
}

// A record the release of the header does not describe is written with the newest version that has it
// (whichever of those records the header lets the writer read back).
func TestRealDeliveryTakesTheNewestVersionOfARecordTheHeaderReleaseLacks(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	oldRel, err := g.release("2005-02-16")
	if err != nil {
		t.Fatal(err)
	}
	newestOf := map[[3]string]string{}
	for l := range g.Cat.Layouts() {
		k := [3]string{l.RecordType(), l.LineOfBusiness(), l.Part()}
		if v, ok := newestOf[k]; !ok || catalog.CompareVersions(l.Version(), v) > 0 {
			newestOf[k] = l.Version()
		}
	}
	inOld := map[[3]string]bool{}
	for _, o := range oldRel.layouts {
		inOld[[3]string{o.RecordType(), o.LineOfBusiness(), o.Part()}] = true
	}
	_, hv := g.versionsOf("2005-02-16", "")
	written := 0
	for l := range g.Cat.Layouts() {
		k := [3]string{l.RecordType(), l.LineOfBusiness(), l.Part()}
		if inOld[k] || l.RecordType()[0] != '0' || l.LineOfBusiness() == "" || l.Version() != newestOf[k] {
			continue
		}
		d := Delivery{Name: "delivery/lack", Packages: []PackageSpec{{
			HeaderVersion: hv, Slots: slotsOf(g, hv, "2005-02-16"),
			Contracts: []ContractSpec{{Line: l.LineOfBusiness(), Records: append(specOf(plans(oldRel, lineA)[2].layouts[:2]), RecordSpec{k[0], k[1], k[2], 1})}},
		}}}
		data, err := g.Delivery(d)
		if err != nil {
			continue // the header of 2005 lets the writer read some of them back, not all
		}
		records, _ := readPackages(t, g.Cat, data)
		for _, r := range records {
			if rl := r.Layout(); rl != nil && rl.RecordType() == k[0] && rl.LineOfBusiness() == k[1] && rl.Part() == k[2] && rl.Version() != newestOf[k] {
				t.Errorf("%v is written with version %s, the newest is %s", k, rl.Version(), newestOf[k])
			}
		}
		written++
	}
	if written == 0 {
		t.Fatal("no record that 2005 lacks could be written")
	}
}

// Without slots the header is what NewHeader writes: the versions of the release of the header.
func TestRealDeliveryWithoutSlotsWritesTheVersionsOfTheRelease(t *testing.T) {
	g := &Gen{Cat: needRealCatalog(t)}
	spec := newestSpec(t, g)
	for i := range spec.Packages {
		spec.Packages[i].Slots = nil
	}
	data, err := g.Delivery(spec)
	if err != nil {
		t.Fatal(err)
	}
	_, packages := readPackages(t, g.Cat, data)
	_, hv := g.versionsOf("", "")
	want := slotsOf(g, hv, "")
	for i, s := range g.Cat.HeaderSlots(hv) {
		for _, h := range packages[0].Header() {
			if h.Part() == s.Part {
				if got := string(h.Raw()[s.Pos-1 : s.Pos-1+wire.VersionSlotLen]); got != want[i] {
					t.Errorf("slot %d holds %q, the release names %q", i, got, want[i])
				}
			}
		}
	}
}

// SPDX-License-Identifier: MIT

package fixture

import "github.com/schroeer-haren/gdv/catalog"

// Treatment says what the bytes of a field are: the value classes that real files show.
type Treatment uint8

// The treatments; the zero value is "none given": the Filler decides by its share.
const (
	TreatBlank       Treatment = iota + 1 // all blanks: the field is not set
	TreatZeros                            // all "0"
	TreatValid                            // a value of the kind of the field
	TreatPadded                           // a number with blanks in front of its digits
	TreatLeftAligned                      // a number with blanks behind its digits
	TreatInvalid                          // bytes that read as nothing
)

var treatmentNames = [...]string{"", "blank", "zeros", "valid", "padded", "leftaligned", "invalid"}

// String returns the name of the treatment as the profile writes it.
func (t Treatment) String() string {
	if int(t) < len(treatmentNames) {
		return treatmentNames[t]
	}
	return ""
}

// ParseTreatment returns the treatment of a name, false if there is none.
func ParseTreatment(name string) (Treatment, bool) {
	for t := TreatBlank; int(t) < len(treatmentNames); t++ {
		if treatmentNames[t] == name {
			return t, true
		}
	}
	return 0, false
}

// FieldPlan says how the Filler fills one field. The zero plan says nothing: the share decides.
type FieldPlan struct {
	Treatment Treatment
	// Quarter limits the length of a text that has no table to that quarter of the field (1 to 4); 0 is no limit.
	Quarter int
	// Sign is '+' or '-' for the sign field of an amount and says which the amount gets; 0 is the
	// Filler's own choice.
	Sign byte
}

// Planner decides how one field of a layout is filled; it may draw from the stream, which is then
// the stream of the file, so a plan stays deterministic.
type Planner func(l *catalog.Layout, f catalog.Field, s *Stream) FieldPlan

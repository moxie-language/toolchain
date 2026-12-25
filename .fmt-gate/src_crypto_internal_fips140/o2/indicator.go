package fips140

import "moxieout/moxierun"

type indicatorState struct {
	v uint8
}

var _indicator indicatorState

func (s *indicatorState) get() (v uint8) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fips140.(*indicatorState).get called on nil"))
	}
	return s.v
}

func (s *indicatorState) set(v uint8) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fips140.(*indicatorState).set called on nil"))
	}
	s.v = v
}

func getIndicator() (v uint8) { return _indicator.get() }

func setIndicator(v uint8) { _indicator.set(v) }

const (
	indicatorUnset uint8 = 0
	indicatorFalse       = uint8(1)
	indicatorTrue        = uint8(2)
)

func ResetServiceIndicator() { setIndicator(indicatorUnset) }

func ServiceIndicator() (approved bool) {
	return getIndicator() == indicatorTrue
}

func RecordApproved() {
	if getIndicator() == indicatorUnset {
		setIndicator(indicatorTrue)
	}
}

func RecordNonApproved() { setIndicator(indicatorFalse) }
//mxtogo:generated stringer
func (v indicatorState) String() string {
	return string(moxierun.Render(v))
}

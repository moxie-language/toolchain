package unicode

import "moxieout/moxierun"

var MaxRune = '\U0010FFFF'

var ReplacementChar = '\uFFFD'

var MaxASCII = '\u007F'

var MaxLatin1 = '\u00FF'

type RangeTable struct {
	R16         []Range16
	R32         []Range32
	LatinOffset int32
}

type Range16 struct {
	Lo     uint16
	Hi     uint16
	Stride uint16
}

type Range32 struct {
	Lo     uint32
	Hi     uint32
	Stride uint32
}

type CaseRange struct {
	Lo    uint32
	Hi    uint32
	Delta d
}

const (
	UpperCase = 0
	LowerCase = 1
	TitleCase = 2
	MaxCase   = 3
)

type d struct {
	upper rune
	lower rune
	title rune
}

func (v *d) at(c int32) (r rune) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*d).at called on nil"))
	}
	switch c {
	case UpperCase:
		return v.upper
	case LowerCase:
		return v.lower
	}
	return v.title
}

var UpperLower = MaxRune + 1

var linearMax int32 = 18

func is16(ranges []Range16, r uint16) (ok bool) {
	if int32(len(ranges)) <= linearMax || r <= uint16(MaxLatin1) {
		for __moxie_i := range ranges {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			range_ := &ranges[i]
			_ = range_
			if r < range_.Lo {
				return false
			}
			if r <= range_.Hi {
				return range_.Stride == 1 || (r-range_.Lo)%range_.Stride == 0
			}
		}
		return false
	}
	var lo int32 = 0
	_ = lo
	var hi int32 = int32(len(ranges))
	_ = hi
	for lo < hi {
		m := int32(uint32(lo+hi) >> 1)
		_ = m
		range_ := &ranges[m]
		_ = range_
		if range_.Lo <= r && r <= range_.Hi {
			return range_.Stride == 1 || (r-range_.Lo)%range_.Stride == 0
		}
		if r < range_.Lo {
			hi = m
		} else {
			lo = m + 1
		}
	}
	return false
}

func is32(ranges []Range32, r uint32) (ok bool) {
	if int32(len(ranges)) <= linearMax {
		for __moxie_i := range ranges {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			range_ := &ranges[i]
			_ = range_
			if r < range_.Lo {
				return false
			}
			if r <= range_.Hi {
				return range_.Stride == 1 || (r-range_.Lo)%range_.Stride == 0
			}
		}
		return false
	}
	var lo int32 = 0
	_ = lo
	var hi int32 = int32(len(ranges))
	_ = hi
	for lo < hi {
		m := int32(uint32(lo+hi) >> 1)
		_ = m
		range_ := ranges[m]
		_ = range_
		if range_.Lo <= r && r <= range_.Hi {
			return range_.Stride == 1 || (r-range_.Lo)%range_.Stride == 0
		}
		if r < range_.Lo {
			hi = m
		} else {
			lo = m + 1
		}
	}
	return false
}

func Is(rangeTab *RangeTable, r rune) (ok bool) {
	r16 := rangeTab.R16
	_ = r16

	if int32(len(r16)) > 0 && uint32(r) <= uint32(r16[int32(len(r16))-1].Hi) {
		return is16(r16, uint16(r))
	}
	r32 := rangeTab.R32
	_ = r32
	if int32(len(r32)) > 0 && r >= rune(r32[0].Lo) {
		return is32(r32, uint32(r))
	}
	return false
}

func isExcludingLatin(rangeTab *RangeTable, r rune) (ok bool) {
	r16 := rangeTab.R16
	_ = r16

	if off := rangeTab.LatinOffset; int32(len(r16)) > off && uint32(r) <= uint32(r16[int32(len(r16))-1].Hi) {
		return is16(moxierun.Reslice(r16, int32(off), int32(len(r16))), uint16(r))
	}
	r32 := rangeTab.R32
	_ = r32
	if int32(len(r32)) > 0 && r >= rune(r32[0].Lo) {
		return is32(r32, uint32(r))
	}
	return false
}

func (t *Tables) IsUpper(r rune) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).IsUpper called on nil"))
	}
	if uint32(r) <= uint32(MaxLatin1) {
		return t.props[uint8(r)]&pLmask == pLu
	}
	return isExcludingLatin(t.upper, r)
}

func (t *Tables) IsLower(r rune) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).IsLower called on nil"))
	}
	if uint32(r) <= uint32(MaxLatin1) {
		return t.props[uint8(r)]&pLmask == pLl
	}
	return isExcludingLatin(t.lower, r)
}

func (t *Tables) IsTitle(r rune) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).IsTitle called on nil"))
	}
	if r <= MaxLatin1 {
		return false
	}
	return isExcludingLatin(t.title, r)
}

func lookupCaseRange(r rune, caseRange []CaseRange) (found *CaseRange) {
	var lo int32 = 0
	_ = lo
	var hi int32 = int32(len(caseRange))
	_ = hi
	for lo < hi {
		m := int32(uint32(lo+hi) >> 1)
		_ = m
		cr := &caseRange[m]
		_ = cr
		if rune(cr.Lo) <= r && r <= rune(cr.Hi) {
			return cr
		}
		if r < rune(cr.Lo) {
			hi = m
		} else {
			lo = m + 1
		}
	}
	return nil
}

func convertCase(_case int32, r rune, cr *CaseRange) (out rune) {
	delta := cr.Delta.at(_case)
	_ = delta
	if delta > MaxRune {

		return rune(cr.Lo) + ((r-rune(cr.Lo))&^1 | rune(_case&1))
	}
	return r + delta
}

func to(_case int32, r rune, caseRange []CaseRange) (mappedRune rune, foundMapping bool) {
	if _case < 0 || MaxCase <= _case {
		return ReplacementChar, false
	}
	if cr := lookupCaseRange(r, caseRange); cr != nil {
		return convertCase(_case, r, cr), true
	}
	return r, false
}

func (t *Tables) To(_case int32, r rune) (out rune) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).To called on nil"))
	}
	r, _ = to(_case, r, t.caseRanges)
	return r
}

func (t *Tables) ToUpper(r rune) (out rune) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).ToUpper called on nil"))
	}
	if r <= MaxASCII {
		if 'a' <= r && r <= 'z' {
			r -= 'a' - 'A'
		}
		return r
	}
	return t.To(UpperCase, r)
}

func (t *Tables) ToLower(r rune) (out rune) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).ToLower called on nil"))
	}
	if r <= MaxASCII {
		if 'A' <= r && r <= 'Z' {
			r += 'a' - 'A'
		}
		return r
	}
	return t.To(LowerCase, r)
}

func (t *Tables) ToTitle(r rune) (out rune) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).ToTitle called on nil"))
	}
	if r <= MaxASCII {
		if 'a' <= r && r <= 'z' {
			r -= 'a' - 'A'
		}
		return r
	}
	return t.To(TitleCase, r)
}

func SpecialCaseToUpper(special []CaseRange, r rune) (out rune) {
	r1, hadMapping := to(UpperCase, r, special)
	_ = r1
	_ = hadMapping
	if r1 == r && !hadMapping {
		if r <= MaxASCII {
			if 'a' <= r && r <= 'z' {
				r -= 'a' - 'A'
			}
			return r
		}
		r1, _ = to(UpperCase, r, _caseRangesTable)
	}
	return r1
}

func SpecialCaseToTitle(special []CaseRange, r rune) (out rune) {
	r1, hadMapping := to(TitleCase, r, special)
	_ = r1
	_ = hadMapping
	if r1 == r && !hadMapping {
		if r <= MaxASCII {
			if 'a' <= r && r <= 'z' {
				r -= 'a' - 'A'
			}
			return r
		}
		r1, _ = to(TitleCase, r, _caseRangesTable)
	}
	return r1
}

func SpecialCaseToLower(special []CaseRange, r rune) (out rune) {
	r1, hadMapping := to(LowerCase, r, special)
	_ = r1
	_ = hadMapping
	if r1 == r && !hadMapping {
		if r <= MaxASCII {
			if 'A' <= r && r <= 'Z' {
				r += 'a' - 'A'
			}
			return r
		}
		r1, _ = to(LowerCase, r, _caseRangesTable)
	}
	return r1
}

type foldPair struct {
	From uint16
	To   uint16
}

type Tables struct {
	upper      *RangeTable
	lower      *RangeTable
	title      *RangeTable
	letter     *RangeTable
	mark       *RangeTable
	number     *RangeTable
	digit      *RangeTable
	punct      *RangeTable
	symbol     *RangeTable
	whiteSpace *RangeTable
	zs         *RangeTable
	props      []uint8
	caseRanges []CaseRange
	asciiFold  []uint16
	caseOrbit  []foldPair
}

func NewTables() (t *Tables) {
	return &Tables{upper: _Lu(), lower: _Ll(), title: _Lt(), letter: _L(), mark: _M(), number: _N(), digit: _Nd(), punct: _P(), symbol: _S(), whiteSpace: _White_Space(), zs: _Zs(), props: _properties(), caseRanges: _caseRangesTable, asciiFold: _asciiFold(), caseOrbit: _caseOrbitTable}
}

func (t *Tables) SimpleFold(r rune) (out rune) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).SimpleFold called on nil"))
	}
	if r < 0 || r > MaxRune {
		return r
	}
	if int32(r) < int32(len(t.asciiFold)) {
		return rune(t.asciiFold[r])
	}
	var lo int32 = 0
	_ = lo
	var hi int32 = int32(len(t.caseOrbit))
	_ = hi
	for lo < hi {
		m := int32(uint32(lo+hi) >> 1)
		_ = m
		if rune(t.caseOrbit[m].From) < r {
			lo = m + 1
		} else {
			hi = m
		}
	}
	if lo < int32(len(t.caseOrbit)) && rune(t.caseOrbit[lo].From) == r {
		return rune(t.caseOrbit[lo].To)
	}
	if cr := lookupCaseRange(r, t.caseRanges); cr != nil {
		if l := convertCase(LowerCase, r, cr); l != r {
			return l
		}
		return convertCase(UpperCase, r, cr)
	}
	return r
}
//mxtogo:generated stringer
func (v RangeTable) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Range16) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Range32) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v CaseRange) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v d) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v foldPair) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Tables) String() string {
	return string(moxierun.Render(v))
}

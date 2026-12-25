package unicode

import "moxieout/moxierun"

const (
	pC  = 1 << 0
	pP  = 1 << 1
	pN  = 1 << 2
	pS  = 1 << 3
	pZ  = 1 << 4
	pLu = 1 << 5
	pLl = 1 << 6
	pp  = 1 << 7
)

var pg uint8 = pp | pZ

var pLo uint8 = pLl | pLu

var pLmask uint8 = pLo

func (t *Tables) IsGraphic(r rune) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).IsGraphic called on nil"))
	}
	if uint32(r) <= uint32(MaxLatin1) {
		return t.props[uint8(r)]&pg != 0
	}
	return In(r, t.letter, t.mark, t.number, t.punct, t.symbol, t.zs)
}

func (t *Tables) IsPrint(r rune) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).IsPrint called on nil"))
	}
	if uint32(r) <= uint32(MaxLatin1) {
		return t.props[uint8(r)]&pp != 0
	}
	return In(r, t.letter, t.mark, t.number, t.punct, t.symbol)
}

func IsOneOf(ranges []*RangeTable, r rune) (ok bool) {
	for _, inside := range ranges {
		_ = inside
		if Is(inside, r) {
			return true
		}
	}
	return false
}

func In(r rune, ranges ...*RangeTable) (ok bool) {
	for _, inside := range ranges {
		_ = inside
		if Is(inside, r) {
			return true
		}
	}
	return false
}

func (t *Tables) IsControl(r rune) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).IsControl called on nil"))
	}
	if uint32(r) <= uint32(MaxLatin1) {
		return t.props[uint8(r)]&pC != 0
	}
	return false
}

func (t *Tables) IsLetter(r rune) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).IsLetter called on nil"))
	}
	if uint32(r) <= uint32(MaxLatin1) {
		return t.props[uint8(r)]&(pLmask) != 0
	}
	return isExcludingLatin(t.letter, r)
}

func (t *Tables) IsMark(r rune) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).IsMark called on nil"))
	}
	return isExcludingLatin(t.mark, r)
}

func (t *Tables) IsNumber(r rune) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).IsNumber called on nil"))
	}
	if uint32(r) <= uint32(MaxLatin1) {
		return t.props[uint8(r)]&pN != 0
	}
	return isExcludingLatin(t.number, r)
}

func (t *Tables) IsPunct(r rune) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).IsPunct called on nil"))
	}
	if uint32(r) <= uint32(MaxLatin1) {
		return t.props[uint8(r)]&pP != 0
	}
	return Is(t.punct, r)
}

func (t *Tables) IsSpace(r rune) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).IsSpace called on nil"))
	}
	if uint32(r) <= uint32(MaxLatin1) {
		switch r {
		case '\t', '\n', '\v', '\f', '\r', ' ', 0x85, 0xA0:
			return true
		}
		return false
	}
	return isExcludingLatin(t.whiteSpace, r)
}

func (t *Tables) IsSymbol(r rune) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unicode.(*Tables).IsSymbol called on nil"))
	}
	if uint32(r) <= uint32(MaxLatin1) {
		return t.props[uint8(r)]&pS != 0
	}
	return isExcludingLatin(t.symbol, r)
}

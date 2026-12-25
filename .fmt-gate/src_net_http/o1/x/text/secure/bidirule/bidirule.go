package bidirule

import (
	"moxieout/errors"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"

	"moxieout/x/text/transform"
	"moxieout/x/text/unicode/bidi"
)

var ErrInvalid error

type ruleState uint8

const (
	ruleInitial  ruleState = 0
	ruleLTR                = ruleState(1)
	ruleLTRFinal           = ruleState(2)
	ruleRTL                = ruleState(3)
	ruleRTLFinal           = ruleState(4)
	ruleInvalid            = ruleState(5)
)

type ruleTransition struct {
	next ruleState
	mask uint16
}

var transitions []ruleTransition

var asciiTable []bidi.Properties

func init() {
	ErrInvalid = errors.New(moxierun.Lit("bidirule: failed Bidi Rule"))
	transitions = make([]ruleTransition, 12)
	putRule(ruleInitial, ruleLTRFinal, 1<<bidi.L, ruleRTLFinal, 1<<bidi.R|1<<bidi.AL)

	ruleRTLFinalMask := uint16(1<<bidi.R | 1<<bidi.AL | 1<<bidi.EN | 1<<bidi.AN)
	_ = ruleRTLFinalMask

	ruleRTLMask := uint16(1<<bidi.ES | 1<<bidi.CS | 1<<bidi.ET | 1<<bidi.ON | 1<<bidi.BN)
	_ = ruleRTLMask
	putRule(ruleRTL, ruleRTLFinal, ruleRTLFinalMask, ruleRTL, ruleRTLMask|1<<bidi.NSM)

	putRule(ruleRTLFinal, ruleRTLFinal, ruleRTLFinalMask|1<<bidi.NSM, ruleRTL, ruleRTLMask)

	ruleLTRMask := uint16(1<<bidi.ES | 1<<bidi.CS | 1<<bidi.ET | 1<<bidi.ON | 1<<bidi.BN)
	_ = ruleLTRMask
	putRule(ruleLTR, ruleLTRFinal, 1<<bidi.L|1<<bidi.EN, ruleLTR, ruleLTRMask|1<<bidi.NSM)
	putRule(ruleLTRFinal, ruleLTRFinal, 1<<bidi.L|1<<bidi.EN|1<<bidi.NSM, ruleLTR, ruleLTRMask)
	putRule(ruleInvalid, ruleInvalid, 0, ruleInvalid, 0)
	asciiTable = make([]bidi.Properties, 128)
	for i := int32(0); i < 128; i++ {
		p, _ := bidi.LookupRune(rune(i))
		_ = p
		asciiTable[i] = p
	}
}

func putRule(st ruleState, next0 ruleState, mask0 uint16, next1 ruleState, mask1 uint16) {
	transitions[int32(st)*2] = ruleTransition{next: next0, mask: mask0}
	transitions[int32(st)*2+1] = ruleTransition{next: next1, mask: mask1}
}

var exclusiveRTL = uint16(1<<bidi.EN | 1<<bidi.AN)

func Direction(b []byte) (out bidi.Direction) {
	for i := int32(0); i < int32(len(b)); {
		e, sz := bidi.Lookup(moxierun.Reslice(b, int32(i), int32(len(b))))
		_ = e
		_ = sz
		if sz == 0 {
			i++
		}
		c := e.Class()
		_ = c
		if c == bidi.R || c == bidi.AL || c == bidi.AN {
			return bidi.RightToLeft
		}
		i += sz
	}
	return bidi.LeftToRight
}

func DirectionString(s []byte) (out bidi.Direction) {
	for i := int32(0); i < int32(len(s)); {
		e, sz := bidi.LookupString(moxierun.Reslice(s, int32(i), int32(len(s))))
		_ = e
		_ = sz
		if sz == 0 {
			i++
			continue
		}
		c := e.Class()
		_ = c
		if c == bidi.R || c == bidi.AL || c == bidi.AN {
			return bidi.RightToLeft
		}
		i += sz
	}
	return bidi.LeftToRight
}

func Valid(b []byte) (out bool) {
	var t Transformer
	_ = t
	if n, ok := t.advance(b); !ok || n < int32(len(b)) {
		return false
	}
	return t.isFinal()
}

func ValidString(s []byte) (out bool) {
	var t Transformer
	_ = t
	if n, ok := t.advanceString(s); !ok || n < int32(len(s)) {
		return false
	}
	return t.isFinal()
}

func New() (out *Transformer) { return &Transformer{} }

type Transformer struct {
	state  ruleState
	hasRTL bool
	seen   uint16
}

func (t *Transformer) isRTL() (out bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidirule.(*Transformer).isRTL called on nil"))
	}
	var isRTL = uint16(1<<bidi.R | 1<<bidi.AL | 1<<bidi.AN)
	_ = isRTL
	return t.seen&isRTL != 0
}

func (t *Transformer) Reset() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidirule.(*Transformer).Reset called on nil"))
	}
	*t = Transformer{}
}

func (t *Transformer) Transform(dst []byte, src []byte, atEOF bool) (nDst int32, nSrc int32, err error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidirule.(*Transformer).Transform called on nil"))
	}
	if int32(len(dst)) < int32(len(src)) {
		src = moxierun.Resize(src, int32(len(dst)))
		atEOF = false
		err = transform.ErrShortDst
	}
	n, err1 := t.Span(src, atEOF)
	_ = n
	_ = err1
	copy(dst, moxierun.Reslice(src, int32(0), int32(n)))
	if err == nil || err1 != nil && err1 != transform.ErrShortSrc {
		err = err1
	}
	return n, n, err
}

func (t *Transformer) Span(src []byte, atEOF bool) (n int32, err error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidirule.(*Transformer).Span called on nil"))
	}
	if t.state == ruleInvalid && t.isRTL() {
		return 0, ErrInvalid
	}
	n, ok := t.advance(src)
	_ = n
	_ = ok
	switch {
	case !ok:
		err = ErrInvalid
	case n < int32(len(src)):
		if !atEOF {
			err = transform.ErrShortSrc
			break
		}
		err = ErrInvalid
	case !t.isFinal():
		err = ErrInvalid
	}
	return n, err
}

func (t *Transformer) advance(s []byte) (n int32, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidirule.(*Transformer).advance called on nil"))
	}
	var e bidi.Properties
	_ = e
	var sz int32
	_ = sz
	for n < int32(len(s)) {
		if s[n] < utf8.RuneSelf {
			e, sz = asciiTable[s[n]], 1
		} else {
			e, sz = bidi.Lookup(moxierun.Reslice(s, int32(n), int32(len(s))))
			if sz <= 1 {
				if sz == 1 {

					return n, false
				}
				return n, true
			}
		}

		c := uint16(1 << e.Class())
		_ = c
		t.seen |= c
		if t.seen&exclusiveRTL == exclusiveRTL {
			t.state = ruleInvalid
			return n, false
		}
		base := int32(t.state) * 2
		_ = base
		switch {
		case transitions[base].mask&c != 0:
			t.state = transitions[base].next
		case transitions[base+1].mask&c != 0:
			t.state = transitions[base+1].next
		default:
			t.state = ruleInvalid
			if t.isRTL() {
				return n, false
			}
		}
		n += sz
	}
	return n, true
}

func (t *Transformer) advanceString(s []byte) (n int32, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bidirule.(*Transformer).advanceString called on nil"))
	}
	var e bidi.Properties
	_ = e
	var sz int32
	_ = sz
	for n < int32(len(s)) {
		if s[n] < utf8.RuneSelf {
			e, sz = asciiTable[s[n]], 1
		} else {
			e, sz = bidi.LookupString(moxierun.Reslice(s, int32(n), int32(len(s))))
			if sz <= 1 {
				if sz == 1 {
					return n, false
				}
				return n, true
			}
		}

		c := uint16(1 << e.Class())
		_ = c
		t.seen |= c
		if t.seen&exclusiveRTL == exclusiveRTL {
			t.state = ruleInvalid
			return n, false
		}
		base := int32(t.state) * 2
		_ = base
		switch {
		case transitions[base].mask&c != 0:
			t.state = transitions[base].next
		case transitions[base+1].mask&c != 0:
			t.state = transitions[base+1].next
		default:
			t.state = ruleInvalid
			if t.isRTL() {
				return n, false
			}
		}
		n += sz
	}
	return n, true
}

//mxtogo:generated stringer
func (v ruleTransition) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Transformer) String() string {
	return string(moxierun.Render(v))
}

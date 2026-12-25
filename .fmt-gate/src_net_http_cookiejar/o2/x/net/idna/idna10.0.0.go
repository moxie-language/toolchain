package idna

import (
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"

	"moxieout/x/text/secure/bidirule"
	"moxieout/x/text/unicode/bidi"
	"moxieout/x/text/unicode/norm"
)

func ToASCII(s []byte) (out []byte, res error) {
	p := Punycode()
	_ = p
	return p.process(s, true)
}

func ToUnicode(s []byte) (out []byte, res error) {
	p := Punycode()
	_ = p
	return p.process(s, false)
}

type Option interface {
	applyTo(o *options)
}

type optionBool struct {
	set func(o *options, v bool)
	v   bool
}

func (x *optionBool) applyTo(o *options) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: idna.(*optionBool).applyTo called on nil"))
	}
	x.set(o, x.v)
}

type optionBidiRule struct {
}

func (x optionBidiRule) applyTo(o *options) {
	o.bidirule = bidirule.ValidString
}

type optionValidateForRegistration struct {
}

type optionMapForLookup struct {
}

func Transitional(transitional bool) (out Option) {
	return func() Option {
		__moxie_iface_tmp := optionBool{set: _setTransitional, v: transitional}
		return &__moxie_iface_tmp
	}()
}

func _setTransitional(o *options, v bool) { o.transitional = v }

func VerifyDNSLength(verify bool) (out Option) {
	return func() Option {
		__moxie_iface_tmp := optionBool{set: _setVerifyDNSLength, v: verify}
		return &__moxie_iface_tmp
	}()
}

func _setVerifyDNSLength(o *options, v bool) { o.verifyDNSLength = v }

func RemoveLeadingDots(remove bool) (out Option) {
	return func() Option {
		__moxie_iface_tmp := optionBool{set: _setRemoveLeadingDots, v: remove}
		return &__moxie_iface_tmp
	}()
}

func _setRemoveLeadingDots(o *options, v bool) { o.removeLeadingDots = v }

func ValidateLabels(enable bool) (out Option) {
	return func() Option {
		__moxie_iface_tmp := optionValidateLabels{v: enable}
		return &__moxie_iface_tmp
	}()
}

type optionValidateLabels struct {
	v bool
}

func (x *optionValidateLabels) applyTo(o *options) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: idna.(*optionValidateLabels).applyTo called on nil"))
	}

	if o.mapping == nil && x.v {
		o.mapping = normalize
	}
	o.trie = _trie()
	o.checkJoiners = x.v
	o.checkHyphens = x.v
	if x.v {
		o.fromPuny = validateFromPunycode
	} else {
		o.fromPuny = nil
	}
}

func CheckHyphens(enable bool) (out Option) {
	return func() Option {
		__moxie_iface_tmp := optionBool{set: _setCheckHyphens, v: enable}
		return &__moxie_iface_tmp
	}()
}

func _setCheckHyphens(o *options, v bool) { o.checkHyphens = v }

func CheckJoiners(enable bool) (out Option) {
	return func() Option {
		__moxie_iface_tmp := optionCheckJoiners{v: enable}
		return &__moxie_iface_tmp
	}()
}

type optionCheckJoiners struct {
	v bool
}

func (x *optionCheckJoiners) applyTo(o *options) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: idna.(*optionCheckJoiners).applyTo called on nil"))
	}
	o.trie = _trie()
	o.checkJoiners = x.v
}

func StrictDomainName(use bool) (out Option) {
	return func() Option {
		__moxie_iface_tmp := optionBool{set: _setStrictDomainName, v: use}
		return &__moxie_iface_tmp
	}()
}

func _setStrictDomainName(o *options, v bool) { o.useSTD3Rules = v }

func BidiRule() (out Option) {
	return func() Option {
		__moxie_iface_tmp := optionBidiRule{}
		return &__moxie_iface_tmp
	}()
}

func ValidateForRegistration() (out Option) {
	return func() Option {
		__moxie_iface_tmp := optionValidateForRegistration{}
		return &__moxie_iface_tmp
	}()
}

func (x optionValidateForRegistration) applyTo(o *options) {
	o.mapping = validateRegistration
	StrictDomainName(true).applyTo(o)
	ValidateLabels(true).applyTo(o)
	VerifyDNSLength(true).applyTo(o)
	BidiRule().applyTo(o)
}

func MapForLookup() (out Option) {
	return func() Option {
		__moxie_iface_tmp := optionMapForLookup{}
		return &__moxie_iface_tmp
	}()
}

func (x optionMapForLookup) applyTo(o *options) {
	o.mapping = validateAndMap
	StrictDomainName(true).applyTo(o)
	ValidateLabels(true).applyTo(o)
}

type options struct {
	transitional      bool
	useSTD3Rules      bool
	checkHyphens      bool
	checkJoiners      bool
	verifyDNSLength   bool
	removeLeadingDots bool
	trie              *idnaTrie
	fromPuny          func(p *Profile, s []byte) error
	mapping           func(p *Profile, s []byte) (out []byte, isBidi bool, err error)
	bidirule          func(s []byte) bool
}

type Profile struct {
	options
}

func apply(o *options, opts []Option) {
	for _, f := range opts {
		_ = f
		f.applyTo(o)
	}
}

func New(o ...Option) (out *Profile) {
	p := &Profile{}
	_ = p
	apply(&p.options, o)
	return p
}

func (p *Profile) ToASCII(s []byte) (out []byte, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: idna.(*Profile).ToASCII called on nil"))
	}
	return p.process(s, true)
}

func (p *Profile) ToUnicode(s []byte) (out []byte, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: idna.(*Profile).ToUnicode called on nil"))
	}
	pp := *p
	_ = pp
	pp.transitional = false
	return pp.process(s, false)
}

func (p Profile) String() (out string) {
	s := moxierun.Lit("")
	_ = s
	if p.transitional {
		s = moxierun.Lit("Transitional")
	} else {
		s = moxierun.Lit("NonTransitional")
	}
	if p.useSTD3Rules {
		s = moxierun.Concat([]byte(s), moxierun.Lit(":UseSTD3Rules"))
	}
	if p.checkHyphens {
		s = moxierun.Concat([]byte(s), moxierun.Lit(":CheckHyphens"))
	}
	if p.checkJoiners {
		s = moxierun.Concat([]byte(s), moxierun.Lit(":CheckJoiners"))
	}
	if p.verifyDNSLength {
		s = moxierun.Concat([]byte(s), moxierun.Lit(":VerifyDNSLength"))
	}
	return string(s)
}

func Punycode() (out *Profile) { return &Profile{} }

func Lookup() (out *Profile) {
	return &Profile{options{transitional: transitionalLookup, useSTD3Rules: true, checkHyphens: true, checkJoiners: true, trie: _trie(), fromPuny: validateFromPunycode, mapping: validateAndMap, bidirule: bidirule.ValidString}}
}

func Display() (out *Profile) {
	return &Profile{options{useSTD3Rules: true, checkHyphens: true, checkJoiners: true, trie: _trie(), fromPuny: validateFromPunycode, mapping: validateAndMap, bidirule: bidirule.ValidString}}
}

func Registration() (out *Profile) {
	return &Profile{options{useSTD3Rules: true, verifyDNSLength: true, checkHyphens: true, checkJoiners: true, trie: _trie(), fromPuny: validateFromPunycode, mapping: validateRegistration, bidirule: bidirule.ValidString}}
}

type labelError struct {
	label []byte
	code_ []byte
}

func (e *labelError) code() (out []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: idna.(*labelError).code called on nil"))
	}
	return []byte(e.code_)
}

func (e labelError) Error() (out string) {
	return string(fmt.Sprintf(moxierun.Lit("idna: invalid label %q"), e.label))
}

func (e labelError) String() (out string) { return string(e.Error()) }

type runeError rune

func (e runeError) code() (out []byte) { return moxierun.Lit("P1") }

func (e runeError) Error() (out string) {
	return string(fmt.Sprintf(moxierun.Lit("idna: disallowed rune %U"), e))
}

func (e runeError) String() (out string) { return string(e.Error()) }

func (p *Profile) process(s []byte, toASCII bool) (out []byte, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: idna.(*Profile).process called on nil"))
	}
	var err error
	_ = err
	var isBidi bool
	_ = isBidi
	if p.mapping != nil {
		s, isBidi, err = p.mapping(p, s)
	}

	if p.removeLeadingDots {
		for ; int32(len(s)) > 0 && s[0] == '.'; s = moxierun.Reslice(s, int32(1), int32(len(s))) {
		}
	}

	if err == nil && p.verifyDNSLength && int32(len(s)) == 0 {
		err = &labelError{s, moxierun.Lit("A4")}
	}
	labels := labelIter{orig: s}
	_ = labels
	for ; !labels.done(); labels.next() {
		label := labels.label()
		_ = label
		if int32(len(label)) == 0 {

			if err == nil && p.verifyDNSLength {
				err = &labelError{s, moxierun.Lit("A4")}
			}
			continue
		}
		if bytes.HasPrefix(label, acePrefix) {
			u, err2 := decode(moxierun.Reslice(label, int32(int32(len(acePrefix))), int32(len(label))))
			_ = u
			_ = err2
			if err2 != nil {
				if err == nil {
					err = err2
				}

				continue
			}
			isBidi = isBidi || bidirule.DirectionString([]byte(u)) != bidi.LeftToRight
			labels.set([]byte(u))
			if err == nil && p.fromPuny != nil {
				err = p.fromPuny(p, []byte(u))
			}
			if err == nil {

				err = p.validateLabel([]byte(u))
			}
		} else if err == nil {
			err = p.validateLabel(label)
		}
	}
	if isBidi && p.bidirule != nil && err == nil {
		for labels.reset(); !labels.done(); labels.next() {
			if !p.bidirule(labels.label()) {
				err = &labelError{s, moxierun.Lit("B")}
				break
			}
		}
	}
	if toASCII {
		for labels.reset(); !labels.done(); labels.next() {
			label := labels.label()
			_ = label
			if !ascii(label) {
				a, err2 := encode(acePrefix, label)
				_ = a
				_ = err2
				if err == nil {
					err = err2
				}
				label = []byte(a)
				labels.set([]byte(a))
			}
			var n int32 = int32(len(label))
			_ = n
			if p.verifyDNSLength && err == nil && (n == 0 || n > 63) {
				err = &labelError{label, moxierun.Lit("A4")}
			}
		}
	}
	s = labels.result()
	if toASCII && p.verifyDNSLength && err == nil {
		var n int32 = int32(len(s))
		_ = n
		if n > 0 && s[n-1] == '.' {
			n--
		}
		if int32(len(s)) < 1 || n > 253 {
			err = &labelError{s, moxierun.Lit("A4")}
		}
	}
	return []byte(s), err
}

func normalize(p *Profile, s []byte) (normed []byte, isBidi bool, err error) {

	normed = []byte(norm.NFC.String(s))
	isBidi = bidirule.DirectionString(normed) == bidi.RightToLeft
	return []byte(normed), isBidi, nil
}

func validateRegistration(p *Profile, s []byte) (idem []byte, isBidi bool, err error) {

	if !norm.NFC.IsNormalString(s) {
		return []byte(s), false, &labelError{s, moxierun.Lit("V1")}
	}
	for i := int32(0); i < int32(len(s)); {
		v, sz := func() (uint16, int32) {
			__moxie_recv := _trie()
			_ = __moxie_recv
			return __moxie_recv.lookupString(moxierun.Reslice(s, int32(i), int32(len(s))))
		}()
		_ = v
		_ = sz
		if sz == 0 {
			return []byte(s), isBidi, func() error {
				__moxie_iface := runeError(utf8.RuneError)
				return &__moxie_iface
			}()
		}
		isBidi = isBidi || func() bool {
			__moxie_recv := info(v)
			_ = __moxie_recv
			return __moxie_recv.isBidi(moxierun.Reslice(s, int32(i), int32(len(s))))
		}()

		switch p.simplify(func() category {
			__moxie_recv := info(v)
			_ = __moxie_recv
			return __moxie_recv.category()
		}()) {

		case valid, deviation:
		case disallowed, mapped, unknown, ignored:
			r, _ := utf8.DecodeRuneInString(moxierun.Reslice(s, int32(i), int32(len(s))))
			return []byte(s), isBidi, func() error {
				__moxie_iface := runeError(r)
				return &__moxie_iface
			}()
		}
		i += sz
	}
	return []byte(s), isBidi, nil
}

func (c info) isBidi(s []byte) (out bool) {
	if !c.isMapped() {
		return c&attributesMask == rtl
	}

	p, _ := bidi.LookupString(s)
	_ = p
	switch p.Class() {
	case bidi.R, bidi.AL, bidi.AN:
		return true
	}
	return false
}

func validateAndMap(p *Profile, s []byte) (vm []byte, isBidi bool, err error) {
	var (
		b []byte
		k int32
	)
	_ = b
	_ = k

	var combinedInfoBits info
	_ = combinedInfoBits
	for i := int32(0); i < int32(len(s)); {
		v, sz := func() (uint16, int32) {
			__moxie_recv := _trie()
			_ = __moxie_recv
			return __moxie_recv.lookupString(moxierun.Reslice(s, int32(i), int32(len(s))))
		}()
		_ = v
		_ = sz
		if sz == 0 {
			b = moxierun.Push(b, moxierun.Reslice(s, int32(k), int32(i))...)
			b = moxierun.Push(b, moxierun.Lit("\ufffd")...)
			k = int32(len(s))
			if err == nil {
				err = runeError(utf8.RuneError)
			}
			break
		}
		combinedInfoBits |= info(v)
		isBidi = isBidi || func() bool {
			__moxie_recv := info(v)
			_ = __moxie_recv
			return __moxie_recv.isBidi(moxierun.Reslice(s, int32(i), int32(len(s))))
		}()
		var start int32 = i
		_ = start
		i += sz

		switch p.simplify(func() category {
			__moxie_recv := info(v)
			_ = __moxie_recv
			return __moxie_recv.category()
		}()) {
		case valid:
			continue
		case disallowed:
			if err == nil {
				r, _ := utf8.DecodeRuneInString(moxierun.Reslice(s, int32(start), int32(len(s))))
				_ = r
				err = runeError(r)
			}
			continue
		case mapped, deviation:
			b = moxierun.Push(b, moxierun.Reslice(s, int32(k), int32(start))...)
			b = func() []byte {
				__moxie_recv := info(v)
				_ = __moxie_recv
				return __moxie_recv.appendMapping(b, moxierun.Reslice(s, int32(start), int32(i)))
			}()
		case ignored:
			b = moxierun.Push(b, moxierun.Reslice(s, int32(k), int32(start))...)

		case unknown:
			b = moxierun.Push(b, moxierun.Reslice(s, int32(k), int32(start))...)
			b = moxierun.Push(b, moxierun.Lit("\ufffd")...)
		}
		k = i
	}
	if k == 0 {

		if combinedInfoBits&info(mayNeedNorm) != 0 {
			s = []byte(norm.NFC.String(s))
		}
	} else {
		b = moxierun.Push(b, moxierun.Reslice(s, int32(k), int32(len(s)))...)
		if norm.NFC.QuickSpan(b) != int32(len(b)) {
			b = norm.NFC.Bytes(b)
		}

		s = []byte(b)
	}
	return []byte(s), isBidi, err
}

type labelIter struct {
	orig     []byte
	slice    [][]byte
	curStart int32
	curEnd   int32
	i        int32
}

func (l *labelIter) reset() {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: idna.(*labelIter).reset called on nil"))
	}
	l.curStart = 0
	l.curEnd = 0
	l.i = 0
}

func (l *labelIter) done() (out bool) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: idna.(*labelIter).done called on nil"))
	}
	return l.curStart >= int32(len(l.orig))
}

func (l *labelIter) result() (out []byte) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: idna.(*labelIter).result called on nil"))
	}
	if l.slice != nil {
		return []byte(bytes.Join(l.slice, moxierun.Lit(".")))
	}
	return []byte(l.orig)
}

func (l *labelIter) label() (out []byte) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: idna.(*labelIter).label called on nil"))
	}
	if l.slice != nil {
		return []byte(l.slice[l.i])
	}
	p := bytes.IndexByte(moxierun.Reslice(l.orig, int32(l.curStart), int32(len(l.orig))), '.')
	_ = p
	l.curEnd = l.curStart + p
	if p == -1 {
		l.curEnd = int32(len(l.orig))
	}
	return []byte(moxierun.Reslice(l.orig, int32(l.curStart), int32(l.curEnd)))
}

func (l *labelIter) next() {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: idna.(*labelIter).next called on nil"))
	}
	l.i++
	if l.slice != nil {
		if l.i >= int32(len(l.slice)) || l.i == int32(len(l.slice))-1 && int32(len(l.slice[l.i])) == 0 {
			l.curStart = int32(len(l.orig))
		}
	} else {
		l.curStart = l.curEnd + 1
		if l.curStart == int32(len(l.orig))-1 && l.orig[l.curStart] == '.' {
			l.curStart = int32(len(l.orig))
		}
	}
}

func (l *labelIter) set(s []byte) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: idna.(*labelIter).set called on nil"))
	}
	if l.slice == nil {
		l.slice = bytes.Split(l.orig, moxierun.Lit("."))
	}
	l.slice[l.i] = s
}

var acePrefix = moxierun.Lit("xn--")

func (p *Profile) simplify(cat category) (out category) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: idna.(*Profile).simplify called on nil"))
	}
	switch cat {
	case disallowedSTD3Mapped:
		if p.useSTD3Rules {
			cat = disallowed
		} else {
			cat = mapped
		}
	case disallowedSTD3Valid:
		if p.useSTD3Rules {
			cat = disallowed
		} else {
			cat = valid
		}
	case deviation:
		if !p.transitional {
			cat = valid
		}
	case validNV8, validXV8:

		cat = valid
	}
	return cat
}

func validateFromPunycode(p *Profile, s []byte) (out error) {
	if !norm.NFC.IsNormalString(s) {
		return &labelError{s, moxierun.Lit("V1")}
	}

	for i := int32(0); i < int32(len(s)); {
		v, sz := func() (uint16, int32) {
			__moxie_recv := _trie()
			_ = __moxie_recv
			return __moxie_recv.lookupString(moxierun.Reslice(s, int32(i), int32(len(s))))
		}()
		_ = v
		_ = sz
		if sz == 0 {
			return func() error {
				__moxie_iface := runeError(utf8.RuneError)
				return &__moxie_iface
			}()
		}
		if c := p.simplify(func() category {
			__moxie_recv := info(v)
			_ = __moxie_recv
			return __moxie_recv.category()
		}()); c != valid && c != deviation {
			return &labelError{s, moxierun.Lit("V6")}
		}
		i += sz
	}
	return nil
}

var zwnj = moxierun.Lit("\u200c")

var zwj = moxierun.Lit("\u200d")

type joinState int8

const (
	stateStart        joinState = 0
	stateVirama                 = joinState(1)
	stateBefore                 = joinState(2)
	stateBeforeVirama           = joinState(3)
	stateAfter                  = joinState(4)
	stateFAIL                   = joinState(5)
)

var joinStates = buildJoinStates()

func buildJoinStates() (out []joinState) {
	out = make([]joinState, int32(numJoinTypes)*int32(stateFAIL)+int32(numJoinTypes))

	setJoinState(out, stateStart, joiningL, stateBefore)
	setJoinState(out, stateStart, joiningD, stateBefore)
	setJoinState(out, stateStart, joinZWNJ, stateFAIL)
	setJoinState(out, stateStart, joinZWJ, stateFAIL)
	setJoinState(out, stateStart, joinVirama, stateVirama)

	setJoinState(out, stateVirama, joiningL, stateBefore)
	setJoinState(out, stateVirama, joiningD, stateBefore)

	setJoinState(out, stateBefore, joiningL, stateBefore)
	setJoinState(out, stateBefore, joiningD, stateBefore)
	setJoinState(out, stateBefore, joiningT, stateBefore)
	setJoinState(out, stateBefore, joinZWNJ, stateAfter)
	setJoinState(out, stateBefore, joinZWJ, stateFAIL)
	setJoinState(out, stateBefore, joinVirama, stateBeforeVirama)

	setJoinState(out, stateBeforeVirama, joiningL, stateBefore)
	setJoinState(out, stateBeforeVirama, joiningD, stateBefore)
	setJoinState(out, stateBeforeVirama, joiningT, stateBefore)

	setJoinState(out, stateAfter, joiningL, stateFAIL)
	setJoinState(out, stateAfter, joiningD, stateBefore)
	setJoinState(out, stateAfter, joiningT, stateAfter)
	setJoinState(out, stateAfter, joiningR, stateStart)
	setJoinState(out, stateAfter, joinZWNJ, stateFAIL)
	setJoinState(out, stateAfter, joinZWJ, stateFAIL)
	setJoinState(out, stateAfter, joinVirama, stateAfter)

	setJoinState(out, stateFAIL, 0, stateFAIL)
	setJoinState(out, stateFAIL, joiningL, stateFAIL)
	setJoinState(out, stateFAIL, joiningD, stateFAIL)
	setJoinState(out, stateFAIL, joiningT, stateFAIL)
	setJoinState(out, stateFAIL, joiningR, stateFAIL)
	setJoinState(out, stateFAIL, joinZWNJ, stateFAIL)
	setJoinState(out, stateFAIL, joinZWJ, stateFAIL)
	setJoinState(out, stateFAIL, joinVirama, stateFAIL)
	return out
}

func setJoinState(t []joinState, st joinState, jt int32, v joinState) {
	t[int32(st)*int32(numJoinTypes)+jt] = v
}

func joinStateOf(st joinState, jt int32) (out joinState) {
	return joinStates[int32(st)*int32(numJoinTypes)+jt]
}

func (p *Profile) validateLabel(s []byte) (err error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: idna.(*Profile).validateLabel called on nil"))
	}
	if int32(len(s)) == 0 {
		if p.verifyDNSLength {
			return &labelError{s, moxierun.Lit("A4")}
		}
		return nil
	}
	if p.checkHyphens {
		if int32(len(s)) > 4 && s[2] == '-' && s[3] == '-' {
			return &labelError{s, moxierun.Lit("V2")}
		}
		if s[0] == '-' || s[int32(len(s))-1] == '-' {
			return &labelError{s, moxierun.Lit("V3")}
		}
	}
	if !p.checkJoiners {
		return nil
	}
	trie := p.trie
	_ = trie
	_ = trie

	v, sz := func() (uint16, int32) {
		__moxie_recv := _trie()
		_ = __moxie_recv
		return __moxie_recv.lookupString(s)
	}()
	_ = v
	_ = sz
	x := info(v)
	_ = x
	if x.isModifier() {
		return &labelError{s, moxierun.Lit("V5")}
	}

	if bytes.Index(s, zwj) == -1 && bytes.Index(s, zwnj) == -1 {
		return nil
	}
	st := stateStart
	_ = st
	for i := int32(0); ; {
		jt := x.joinType()
		_ = jt
		if moxierun.BytesEqual(moxierun.Reslice(s, int32(i), int32(i+sz)), zwj) {
			jt = joinZWJ
		} else if moxierun.BytesEqual(moxierun.Reslice(s, int32(i), int32(i+sz)), zwnj) {
			jt = joinZWNJ
		}
		st = joinStateOf(st, int32(jt))
		if x.isViramaModifier() {
			st = joinStateOf(st, int32(joinVirama))
		}
		if i += sz; i == int32(len(s)) {
			break
		}
		v, sz = func() (uint16, int32) {
			__moxie_recv := _trie()
			_ = __moxie_recv
			return __moxie_recv.lookupString(moxierun.Reslice(s, int32(i), int32(len(s))))
		}()
		x = info(v)
	}
	if st == stateFAIL || st == stateAfter {
		return &labelError{s, moxierun.Lit("C")}
	}
	return nil
}

func ascii(s []byte) (out bool) {
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

//mxtogo:generated stringer
func (v optionBool) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v optionBidiRule) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v optionValidateForRegistration) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v optionMapForLookup) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v optionValidateLabels) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v optionCheckJoiners) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v options) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v labelIter) String() string {
	return string(moxierun.Render(v))
}

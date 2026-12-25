package dnsmessage

import (
	"moxieout/errors"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type Type uint16

var TypeA Type = 1

var TypeNS Type = 2

var TypeCNAME Type = 5

var TypeSOA Type = 6

var TypePTR Type = 12

var TypeMX Type = 15

var TypeTXT Type = 16

var TypeAAAA Type = 28

var TypeSRV Type = 33

var TypeOPT Type = 41

var TypeWKS Type = 11

var TypeHINFO Type = 13

var TypeMINFO Type = 14

var TypeAXFR Type = 252

var TypeALL Type = 255

func _typeNames() map[Type][]byte {
	return map[Type][]byte{1: moxierun.Lit("TypeA"), 2: moxierun.Lit("TypeNS"), 5: moxierun.Lit("TypeCNAME"), 6: moxierun.Lit("TypeSOA"), 12: moxierun.Lit("TypePTR"), 15: moxierun.Lit("TypeMX"), 16: moxierun.Lit("TypeTXT"), 28: moxierun.Lit("TypeAAAA"), 33: moxierun.Lit("TypeSRV"), 41: moxierun.Lit("TypeOPT"), 11: moxierun.Lit("TypeWKS"), 13: moxierun.Lit("TypeHINFO"), 14: moxierun.Lit("TypeMINFO"), 252: moxierun.Lit("TypeAXFR"), 255: moxierun.Lit("TypeALL")}
}

func (t Type) String() (out string) {
	if n, ok := _typeNames()[t]; ok {
		return string(n)
	}
	return string(printUint16(uint16(t)))
}

func (t Type) GoString() (out []byte) {
	if n, ok := _typeNames()[t]; ok {
		return []byte(moxierun.Concat(moxierun.Lit("dnsmessage."), []byte(n)))
	}
	return []byte(printUint16(uint16(t)))
}

type Class uint16

var ClassINET Class = 1

var ClassCSNET Class = 2

var ClassCHAOS Class = 3

var ClassHESIOD Class = 4

var ClassANY Class = 255

func _classNames() map[Class][]byte {
	return map[Class][]byte{1: moxierun.Lit("ClassINET"), 2: moxierun.Lit("ClassCSNET"), 3: moxierun.Lit("ClassCHAOS"), 4: moxierun.Lit("ClassHESIOD"), 255: moxierun.Lit("ClassANY")}
}

func (c Class) String() (out string) {
	if n, ok := _classNames()[c]; ok {
		return string(n)
	}
	return string(printUint16(uint16(c)))
}

func (c Class) GoString() (out []byte) {
	if n, ok := _classNames()[c]; ok {
		return []byte(moxierun.Concat(moxierun.Lit("dnsmessage."), []byte(n)))
	}
	return []byte(printUint16(uint16(c)))
}

type OpCode uint16

func (o OpCode) GoString() (out []byte) { return []byte(printUint16(uint16(o))) }

type RCode uint16

var RCodeSuccess RCode = 0

var RCodeFormatError RCode = 1

var RCodeServerFailure RCode = 2

var RCodeNameError RCode = 3

var RCodeNotImplemented RCode = 4

var RCodeRefused RCode = 5

func _rCodeNames() map[RCode][]byte {
	return map[RCode][]byte{0: moxierun.Lit("RCodeSuccess"), 1: moxierun.Lit("RCodeFormatError"), 2: moxierun.Lit("RCodeServerFailure"), 3: moxierun.Lit("RCodeNameError"), 4: moxierun.Lit("RCodeNotImplemented"), 5: moxierun.Lit("RCodeRefused")}
}

func (r RCode) String() (out string) {
	if n, ok := _rCodeNames()[r]; ok {
		return string(n)
	}
	return string(printUint16(uint16(r)))
}

func (r RCode) GoString() (out []byte) {
	if n, ok := _rCodeNames()[r]; ok {
		return []byte(moxierun.Concat(moxierun.Lit("dnsmessage."), []byte(n)))
	}
	return []byte(printUint16(uint16(r)))
}

func printPaddedUint8(i uint8) (out []byte) {
	b := byte(i)
	_ = b
	return []byte([]byte{b/100 + '0', b/10%10 + '0', b%10 + '0'})
}

func printUint8Bytes(buf []byte, i uint8) (out []byte) {
	b := byte(i)
	_ = b
	if i >= 100 {
		buf = moxierun.Push(buf, b/100+'0')
	}
	if i >= 10 {
		buf = moxierun.Push(buf, b/10%10+'0')
	}
	return []byte(moxierun.Push(buf, b%10+'0'))
}

func printByteSlice(b []byte) (out []byte) {
	if int32(len(b)) == 0 {
		return moxierun.Lit("")
	}
	buf := make([]byte, 0, 5*int32(len(b)))
	_ = buf
	buf = printUint8Bytes(buf, uint8(b[0]))
	for _, n := range moxierun.Reslice(b, int32(1), int32(len(b))) {
		_ = n
		buf = moxierun.Push(buf, ',', ' ')
		buf = printUint8Bytes(buf, uint8(n))
	}
	return []byte(buf)
}

var hexDigits = moxierun.Lit("0123456789abcdef")

func printString(str []byte) (out []byte) {
	buf := make([]byte, 0, int32(len(str)))
	_ = buf
	for i := int32(0); i < int32(len(str)); i++ {
		c := str[i]
		_ = c
		if c == '.' || c == '-' || c == ' ' || 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' {
			buf = moxierun.Push(buf, c)
			continue
		}
		upper := c >> 4
		_ = upper
		lower := (c << 4) >> 4
		_ = lower
		buf = moxierun.Push(buf, '\\', 'x', hexDigits[upper], hexDigits[lower])
	}
	return []byte(buf)
}

func printUint16(i uint16) (out []byte) { return []byte(printUint32(uint32(i))) }

func printUint32(i uint32) (out []byte) {

	buf := make([]byte, 10)
	_ = buf
	for b, d := buf, uint32(1000000000); d > 0; d /= 10 {
		b[0] = byte(i/d%10 + '0')
		if b[0] == '0' && int32(len(b)) == int32(len(buf)) && int32(len(buf)) > 1 {
			buf = moxierun.Reslice(buf, int32(1), int32(len(buf)))
		}
		b = moxierun.Reslice(b, int32(1), int32(len(b)))
		i %= d
	}
	return []byte(buf)
}

func printBool(b bool) (out []byte) {
	if b {
		return moxierun.Lit("true")
	}
	return moxierun.Lit("false")
}

var packStartingCap int32 = 512

var uint16Len int32 = 2

var uint32Len int32 = 4

var headerLen int32 = 6 * uint16Len

type nestedError struct {
	s   []byte
	err error
}

func (e nestedError) Error() (out string) {
	return string(moxierun.ConcatN([][]byte{[]byte(e.s), moxierun.Lit(": "), []byte(e.err.Error())}))
}

func (e nestedError) String() (out string) { return string(e.Error()) }

type Header struct {
	ID                 uint16
	Response           bool
	OpCode             OpCode
	Authoritative      bool
	Truncated          bool
	RecursionDesired   bool
	RecursionAvailable bool
	AuthenticData      bool
	CheckingDisabled   bool
	RCode              RCode
}

func (m *Header) pack() (id uint16, bits uint16) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Header).pack called on nil"))
	}
	id = m.ID
	bits = uint16(m.OpCode)<<11 | uint16(m.RCode)
	if m.RecursionAvailable {
		bits |= headerBitRA
	}
	if m.RecursionDesired {
		bits |= headerBitRD
	}
	if m.Truncated {
		bits |= headerBitTC
	}
	if m.Authoritative {
		bits |= headerBitAA
	}
	if m.Response {
		bits |= headerBitQR
	}
	if m.AuthenticData {
		bits |= headerBitAD
	}
	if m.CheckingDisabled {
		bits |= headerBitCD
	}
	return id, bits
}

func (m *Header) GoString() (out []byte) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Header).GoString called on nil"))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(moxierun.Concat(moxierun.Lit("dnsmessage.Header{"), moxierun.Lit("ID: "))), []byte(printUint16(m.ID)), moxierun.Lit(", "), moxierun.Lit("Response: "), []byte(printBool(m.Response)), moxierun.Lit(", "), moxierun.Lit("OpCode: "), []byte(m.OpCode.GoString()), moxierun.Lit(", "), moxierun.Lit("Authoritative: "), []byte(printBool(m.Authoritative)), moxierun.Lit(", "), moxierun.Lit("Truncated: "), []byte(printBool(m.Truncated)), moxierun.Lit(", "), moxierun.Lit("RecursionDesired: "), []byte(printBool(m.RecursionDesired)), moxierun.Lit(", "), moxierun.Lit("RecursionAvailable: "), []byte(printBool(m.RecursionAvailable)), moxierun.Lit(", "), moxierun.Lit("AuthenticData: "), []byte(printBool(m.AuthenticData)), moxierun.Lit(", "), moxierun.Lit("CheckingDisabled: "), []byte(printBool(m.CheckingDisabled)), moxierun.Lit(", "), moxierun.Lit("RCode: "), []byte(m.RCode.GoString()), moxierun.Lit("}")}))
}

type Message struct {
	Header
	Questions   []Question
	Answers     []Resource
	Authorities []Resource
	Additionals []Resource
}

type section uint8

const (
	sectionNotStarted  section = 0
	sectionHeader              = section(1)
	sectionQuestions           = section(2)
	sectionAnswers             = section(3)
	sectionAuthorities         = section(4)
	sectionAdditionals         = section(5)
	sectionDone                = section(6)
)

var headerBitQR uint16 = 1 << 15

var headerBitAA uint16 = 1 << 10

var headerBitTC uint16 = 1 << 9

var headerBitRD uint16 = 1 << 8

var headerBitRA uint16 = 1 << 7

var headerBitAD uint16 = 1 << 5

var headerBitCD uint16 = 1 << 4

func _sectionNames() map[section][]byte {
	return map[section][]byte{section(1): moxierun.Lit("header"), section(2): moxierun.Lit("Question"), section(3): moxierun.Lit("Answer"), section(4): moxierun.Lit("Authority"), section(5): moxierun.Lit("Additional")}
}

type header struct {
	id          uint16
	bits        uint16
	questions   uint16
	answers     uint16
	authorities uint16
	additionals uint16
}

func (h *header) count(sec section) (out uint16) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*header).count called on nil"))
	}
	switch sec {
	case sectionQuestions:
		return h.questions
	case sectionAnswers:
		return h.answers
	case sectionAuthorities:
		return h.authorities
	case sectionAdditionals:
		return h.additionals
	}
	return 0
}

func (h *header) packAppend(msg []byte) (out []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*header).packAppend called on nil"))
	}
	msg = moxierun.Push(msg, byte(h.id>>8), byte(h.id))
	msg = moxierun.Push(msg, byte(h.bits>>8), byte(h.bits))
	msg = moxierun.Push(msg, byte(h.questions>>8), byte(h.questions))
	msg = moxierun.Push(msg, byte(h.answers>>8), byte(h.answers))
	msg = moxierun.Push(msg, byte(h.authorities>>8), byte(h.authorities))
	return []byte(moxierun.Push(msg, byte(h.additionals>>8), byte(h.additionals)))
}

func (h *header) pack(msg []byte, off int32) (noff int32) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*header).pack called on nil"))
	}
	off = packUint16At(msg, off, h.id)
	off = packUint16At(msg, off, h.bits)
	off = packUint16At(msg, off, h.questions)
	off = packUint16At(msg, off, h.answers)
	off = packUint16At(msg, off, h.authorities)
	return packUint16At(msg, off, h.additionals)
}

func (h *header) unpack(msg []byte, off int32) (out int32, res error) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*header).unpack called on nil"))
	}
	newOff := off
	_ = newOff
	var err error
	_ = err
	if h.id, newOff, err = unpackUint16(msg, newOff); err != nil {
		return off, &nestedError{moxierun.Lit("id"), err}
	}
	if h.bits, newOff, err = unpackUint16(msg, newOff); err != nil {
		return off, &nestedError{moxierun.Lit("bits"), err}
	}
	if h.questions, newOff, err = unpackUint16(msg, newOff); err != nil {
		return off, &nestedError{moxierun.Lit("questions"), err}
	}
	if h.answers, newOff, err = unpackUint16(msg, newOff); err != nil {
		return off, &nestedError{moxierun.Lit("answers"), err}
	}
	if h.authorities, newOff, err = unpackUint16(msg, newOff); err != nil {
		return off, &nestedError{moxierun.Lit("authorities"), err}
	}
	if h.additionals, newOff, err = unpackUint16(msg, newOff); err != nil {
		return off, &nestedError{moxierun.Lit("additionals"), err}
	}
	return newOff, nil
}

func (h *header) header() (out Header) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*header).header called on nil"))
	}
	return Header{ID: h.id, Response: (h.bits & headerBitQR) != 0, OpCode: OpCode(h.bits>>11) & 0xF, Authoritative: (h.bits & headerBitAA) != 0, Truncated: (h.bits & headerBitTC) != 0, RecursionDesired: (h.bits & headerBitRD) != 0, RecursionAvailable: (h.bits & headerBitRA) != 0, AuthenticData: (h.bits & headerBitAD) != 0, CheckingDisabled: (h.bits & headerBitCD) != 0, RCode: RCode(h.bits & 0xF)}
}

type Resource struct {
	Header ResourceHeader
	Body   ResourceBody
}

func (r *Resource) GoString() (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Resource).GoString called on nil"))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(moxierun.Concat(moxierun.Lit("dnsmessage.Resource{"), moxierun.Lit("Header: "))), []byte(r.Header.GoString()), moxierun.Lit(", Body: &"), []byte(r.Body.GoString()), moxierun.Lit("}")}))
}

type ResourceBody interface {
	pack(msg []byte, compression map[string]uint16, compressionOff int32) ([]byte, error)
	realType() Type
	GoString() []byte
}

func (r *Resource) pack(msg []byte, compression map[string]uint16, compressionOff int32) (out []byte, res error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Resource).pack called on nil"))
	}
	if r.Body == nil {
		return []byte(msg), errNilResouceBody
	}
	oldMsg := msg
	_ = oldMsg
	r.Header.Type = r.Body.realType()
	msg, lenOff, err := r.Header.pack(msg, compression, compressionOff)
	_ = msg
	_ = lenOff
	_ = err
	if err != nil {
		return []byte(msg), &nestedError{moxierun.Lit("ResourceHeader"), err}
	}
	var preLen int32 = int32(len(msg))
	_ = preLen
	msg, err = r.Body.pack(msg, compression, compressionOff)
	if err != nil {
		return []byte(msg), &nestedError{moxierun.Lit("content"), err}
	}
	if fixErr := r.Header.fixLen(msg, lenOff, preLen); fixErr != nil {
		return []byte(oldMsg), fixErr
	}
	return []byte(msg), nil
}

type Parser struct {
	msg             []byte
	header          header
	section         section
	off             int32
	index           int32
	resHeaderValid  bool
	resHeaderOffset int32
	resHeaderType   Type
	resHeaderLength uint16
}

func (p *Parser) Start(msg []byte) (out Header, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).Start called on nil"))
	}
	if !moxierun.BytesEqual(p.msg, nil) {
		*p = Parser{}
	}
	p.msg = msg
	var err error
	_ = err
	if p.off, err = p.header.unpack(msg, 0); err != nil {
		return Header{}, &nestedError{moxierun.Lit("unpacking header"), err}
	}
	p.section = sectionQuestions
	return p.header.header(), nil
}

func (p *Parser) checkAdvance(sec section) (out error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).checkAdvance called on nil"))
	}
	if p.section < sec {
		return ErrNotStarted
	}
	if p.section > sec {
		return ErrSectionDone
	}
	p.resHeaderValid = false
	if p.index == int32(p.header.count(sec)) {
		p.index = 0
		p.section++
		return ErrSectionDone
	}
	return nil
}

func (p *Parser) resource(sec section) (out Resource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).resource called on nil"))
	}
	var r Resource
	_ = r
	var err error
	_ = err
	r.Header, err = p.resourceHeader(sec)
	if err != nil {
		return moxierun.Clone(r), err
	}
	p.resHeaderValid = false
	r.Body, p.off, err = unpackResourceBody(p.msg, p.off, r.Header)
	if err != nil {
		return moxierun.Clone(Resource{}), &nestedError{moxierun.Concat(moxierun.Lit("unpacking "), []byte(_sectionNames()[sec])), err}
	}
	p.index++
	return moxierun.Clone(r), nil
}

func (p *Parser) resourceHeader(sec section) (out ResourceHeader, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).resourceHeader called on nil"))
	}
	if p.resHeaderValid {
		p.off = p.resHeaderOffset
	}
	if advErr := p.checkAdvance(sec); advErr != nil {
		return moxierun.Clone(ResourceHeader{}), advErr
	}
	var hdr ResourceHeader
	_ = hdr
	off, err := hdr.unpack(p.msg, p.off)
	_ = off
	_ = err
	if err != nil {
		return moxierun.Clone(ResourceHeader{}), err
	}
	p.resHeaderValid = true
	p.resHeaderOffset = p.off
	p.resHeaderType = hdr.Type
	p.resHeaderLength = hdr.Length
	p.off = off
	return moxierun.Clone(hdr), nil
}

func (p *Parser) skipResource(sec section) (out error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).skipResource called on nil"))
	}
	if p.resHeaderValid && p.section == sec {
		newOff := p.off + int32(p.resHeaderLength)
		_ = newOff
		if newOff > int32(len(p.msg)) {
			return errResourceLen
		}
		p.off = newOff
		p.resHeaderValid = false
		p.index++
		return nil
	}
	if advErr := p.checkAdvance(sec); advErr != nil {
		return advErr
	}
	var err error
	_ = err
	p.off, err = skipResource(p.msg, p.off)
	if err != nil {
		return &nestedError{moxierun.Concat(moxierun.Lit("skipping: "), []byte(_sectionNames()[sec])), err}
	}
	p.index++
	return nil
}

func (p *Parser) Question() (out Question, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).Question called on nil"))
	}
	if advErr := p.checkAdvance(sectionQuestions); advErr != nil {
		return moxierun.Clone(Question{}), advErr
	}
	var name Name
	_ = name
	off, err := name.unpack(p.msg, p.off)
	_ = off
	_ = err
	if err != nil {
		return moxierun.Clone(Question{}), &nestedError{moxierun.Lit("unpacking Question.Name"), err}
	}
	typ, off, err := unpackType(p.msg, off)
	_ = typ
	_ = off
	_ = err
	if err != nil {
		return moxierun.Clone(Question{}), &nestedError{moxierun.Lit("unpacking Question.Type"), err}
	}
	class, off, err := unpackClass(p.msg, off)
	_ = class
	_ = off
	_ = err
	if err != nil {
		return moxierun.Clone(Question{}), &nestedError{moxierun.Lit("unpacking Question.Class"), err}
	}
	p.off = off
	p.index++
	return moxierun.Clone(Question{name, typ, class}), nil
}

func (p *Parser) AllQuestions() (out []Question, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).AllQuestions called on nil"))
	}

	qs := []Question{}
	_ = qs

	var q Question
	_ = q
	var err error
	_ = err
	for {
		q, err = p.Question()
		if err == ErrSectionDone {
			return moxierun.Clone(qs), nil
		}
		if err != nil {
			return nil, err
		}
		qs = moxierun.Push(qs, q)
	}
	panic("moxie: unreachable")
}

func (p *Parser) SkipQuestion() (out error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).SkipQuestion called on nil"))
	}
	if advErr := p.checkAdvance(sectionQuestions); advErr != nil {
		return advErr
	}
	off, err := skipName(p.msg, p.off)
	_ = off
	_ = err
	if err != nil {
		return &nestedError{moxierun.Lit("skipping Question Name"), err}
	}
	if off, err = skipType(p.msg, off); err != nil {
		return &nestedError{moxierun.Lit("skipping Question Type"), err}
	}
	if off, err = skipClass(p.msg, off); err != nil {
		return &nestedError{moxierun.Lit("skipping Question Class"), err}
	}
	p.off = off
	p.index++
	return nil
}

func (p *Parser) SkipAllQuestions() (out error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).SkipAllQuestions called on nil"))
	}
	for {
		if err := p.SkipQuestion(); err == ErrSectionDone {
			return nil
		} else if err != nil {
			return err
		}
	}
	panic("moxie: unreachable")
}

func (p *Parser) AnswerHeader() (out ResourceHeader, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).AnswerHeader called on nil"))
	}
	return p.resourceHeader(sectionAnswers)
}

func (p *Parser) Answer() (out Resource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).Answer called on nil"))
	}
	return p.resource(sectionAnswers)
}

func (p *Parser) AllAnswers() (out []Resource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).AllAnswers called on nil"))
	}

	n := int32(p.header.answers)
	_ = n
	if n > 20 {
		n = 20
	}
	as := make([]Resource, 0, n)
	_ = as
	var a Resource
	_ = a
	var err error
	_ = err
	for {
		a, err = p.Answer()
		if err == ErrSectionDone {
			return moxierun.Clone(as), nil
		}
		if err != nil {
			return nil, err
		}
		as = moxierun.Push(as, a)
	}
	panic("moxie: unreachable")
}

func (p *Parser) SkipAnswer() (out error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).SkipAnswer called on nil"))
	}
	return p.skipResource(sectionAnswers)
}

func (p *Parser) SkipAllAnswers() (out error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).SkipAllAnswers called on nil"))
	}
	for {
		if err := p.SkipAnswer(); err == ErrSectionDone {
			return nil
		} else if err != nil {
			return err
		}
	}
	panic("moxie: unreachable")
}

func (p *Parser) AuthorityHeader() (out ResourceHeader, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).AuthorityHeader called on nil"))
	}
	return p.resourceHeader(sectionAuthorities)
}

func (p *Parser) Authority() (out Resource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).Authority called on nil"))
	}
	return p.resource(sectionAuthorities)
}

func (p *Parser) AllAuthorities() (out []Resource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).AllAuthorities called on nil"))
	}

	n := int32(p.header.authorities)
	_ = n
	if n > 10 {
		n = 10
	}
	as := make([]Resource, 0, n)
	_ = as
	var a Resource
	_ = a
	var err error
	_ = err
	for {
		a, err = p.Authority()
		if err == ErrSectionDone {
			return moxierun.Clone(as), nil
		}
		if err != nil {
			return nil, err
		}
		as = moxierun.Push(as, a)
	}
	panic("moxie: unreachable")
}

func (p *Parser) SkipAuthority() (out error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).SkipAuthority called on nil"))
	}
	return p.skipResource(sectionAuthorities)
}

func (p *Parser) SkipAllAuthorities() (out error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).SkipAllAuthorities called on nil"))
	}
	for {
		if err := p.SkipAuthority(); err == ErrSectionDone {
			return nil
		} else if err != nil {
			return err
		}
	}
	panic("moxie: unreachable")
}

func (p *Parser) AdditionalHeader() (out ResourceHeader, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).AdditionalHeader called on nil"))
	}
	return p.resourceHeader(sectionAdditionals)
}

func (p *Parser) Additional() (out Resource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).Additional called on nil"))
	}
	return p.resource(sectionAdditionals)
}

func (p *Parser) AllAdditionals() (out []Resource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).AllAdditionals called on nil"))
	}

	n := int32(p.header.additionals)
	_ = n
	if n > 10 {
		n = 10
	}
	as := make([]Resource, 0, n)
	_ = as
	var a Resource
	_ = a
	var err error
	_ = err
	for {
		a, err = p.Additional()
		if err == ErrSectionDone {
			return moxierun.Clone(as), nil
		}
		if err != nil {
			return nil, err
		}
		as = moxierun.Push(as, a)
	}
	panic("moxie: unreachable")
}

func (p *Parser) SkipAdditional() (out error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).SkipAdditional called on nil"))
	}
	return p.skipResource(sectionAdditionals)
}

func (p *Parser) SkipAllAdditionals() (out error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).SkipAllAdditionals called on nil"))
	}
	for {
		if err := p.SkipAdditional(); err == ErrSectionDone {
			return nil
		} else if err != nil {
			return err
		}
	}
	panic("moxie: unreachable")
}

func (p *Parser) CNAMEResource() (out CNAMEResource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).CNAMEResource called on nil"))
	}
	if !p.resHeaderValid || p.resHeaderType != TypeCNAME {
		return moxierun.Clone(CNAMEResource{}), ErrNotStarted
	}
	r, err := unpackCNAMEResource(p.msg, p.off)
	_ = r
	_ = err
	if err != nil {
		return moxierun.Clone(CNAMEResource{}), err
	}
	p.off += int32(p.resHeaderLength)
	p.resHeaderValid = false
	p.index++
	return moxierun.Clone(r), nil
}

func (p *Parser) MXResource() (out MXResource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).MXResource called on nil"))
	}
	if !p.resHeaderValid || p.resHeaderType != TypeMX {
		return moxierun.Clone(MXResource{}), ErrNotStarted
	}
	r, err := unpackMXResource(p.msg, p.off)
	_ = r
	_ = err
	if err != nil {
		return moxierun.Clone(MXResource{}), err
	}
	p.off += int32(p.resHeaderLength)
	p.resHeaderValid = false
	p.index++
	return moxierun.Clone(r), nil
}

func (p *Parser) NSResource() (out NSResource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).NSResource called on nil"))
	}
	if !p.resHeaderValid || p.resHeaderType != TypeNS {
		return moxierun.Clone(NSResource{}), ErrNotStarted
	}
	r, err := unpackNSResource(p.msg, p.off)
	_ = r
	_ = err
	if err != nil {
		return moxierun.Clone(NSResource{}), err
	}
	p.off += int32(p.resHeaderLength)
	p.resHeaderValid = false
	p.index++
	return moxierun.Clone(r), nil
}

func (p *Parser) PTRResource() (out PTRResource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).PTRResource called on nil"))
	}
	if !p.resHeaderValid || p.resHeaderType != TypePTR {
		return moxierun.Clone(PTRResource{}), ErrNotStarted
	}
	r, err := unpackPTRResource(p.msg, p.off)
	_ = r
	_ = err
	if err != nil {
		return moxierun.Clone(PTRResource{}), err
	}
	p.off += int32(p.resHeaderLength)
	p.resHeaderValid = false
	p.index++
	return moxierun.Clone(r), nil
}

func (p *Parser) SOAResource() (out SOAResource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).SOAResource called on nil"))
	}
	if !p.resHeaderValid || p.resHeaderType != TypeSOA {
		return moxierun.Clone(SOAResource{}), ErrNotStarted
	}
	r, err := unpackSOAResource(p.msg, p.off)
	_ = r
	_ = err
	if err != nil {
		return moxierun.Clone(SOAResource{}), err
	}
	p.off += int32(p.resHeaderLength)
	p.resHeaderValid = false
	p.index++
	return moxierun.Clone(r), nil
}

func (p *Parser) TXTResource() (out TXTResource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).TXTResource called on nil"))
	}
	if !p.resHeaderValid || p.resHeaderType != TypeTXT {
		return moxierun.Clone(TXTResource{}), ErrNotStarted
	}
	r, err := unpackTXTResource(p.msg, p.off, p.resHeaderLength)
	_ = r
	_ = err
	if err != nil {
		return moxierun.Clone(TXTResource{}), err
	}
	p.off += int32(p.resHeaderLength)
	p.resHeaderValid = false
	p.index++
	return moxierun.Clone(r), nil
}

func (p *Parser) SRVResource() (out SRVResource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).SRVResource called on nil"))
	}
	if !p.resHeaderValid || p.resHeaderType != TypeSRV {
		return moxierun.Clone(SRVResource{}), ErrNotStarted
	}
	r, err := unpackSRVResource(p.msg, p.off)
	_ = r
	_ = err
	if err != nil {
		return moxierun.Clone(SRVResource{}), err
	}
	p.off += int32(p.resHeaderLength)
	p.resHeaderValid = false
	p.index++
	return moxierun.Clone(r), nil
}

func (p *Parser) AResource() (out AResource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).AResource called on nil"))
	}
	if !p.resHeaderValid || p.resHeaderType != TypeA {
		return moxierun.Clone(AResource{}), ErrNotStarted
	}
	r, err := unpackAResource(p.msg, p.off)
	_ = r
	_ = err
	if err != nil {
		return moxierun.Clone(AResource{}), err
	}
	p.off += int32(p.resHeaderLength)
	p.resHeaderValid = false
	p.index++
	return moxierun.Clone(r), nil
}

func (p *Parser) AAAAResource() (out AAAAResource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).AAAAResource called on nil"))
	}
	if !p.resHeaderValid || p.resHeaderType != TypeAAAA {
		return moxierun.Clone(AAAAResource{}), ErrNotStarted
	}
	r, err := unpackAAAAResource(p.msg, p.off)
	_ = r
	_ = err
	if err != nil {
		return moxierun.Clone(AAAAResource{}), err
	}
	p.off += int32(p.resHeaderLength)
	p.resHeaderValid = false
	p.index++
	return moxierun.Clone(r), nil
}

func (p *Parser) OPTResource() (out OPTResource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).OPTResource called on nil"))
	}
	if !p.resHeaderValid || p.resHeaderType != TypeOPT {
		return moxierun.Clone(OPTResource{}), ErrNotStarted
	}
	r, err := unpackOPTResource(p.msg, p.off, p.resHeaderLength)
	_ = r
	_ = err
	if err != nil {
		return moxierun.Clone(OPTResource{}), err
	}
	p.off += int32(p.resHeaderLength)
	p.resHeaderValid = false
	p.index++
	return moxierun.Clone(r), nil
}

func (p *Parser) UnknownResource() (out UnknownResource, res error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Parser).UnknownResource called on nil"))
	}
	if !p.resHeaderValid {
		return moxierun.Clone(UnknownResource{}), ErrNotStarted
	}
	r, err := unpackUnknownResource(p.resHeaderType, p.msg, p.off, p.resHeaderLength)
	_ = r
	_ = err
	if err != nil {
		return moxierun.Clone(UnknownResource{}), err
	}
	p.off += int32(p.resHeaderLength)
	p.resHeaderValid = false
	p.index++
	return moxierun.Clone(r), nil
}

func (m *Message) Unpack(msg []byte) (out error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Message).Unpack called on nil"))
	}
	var p Parser
	_ = p
	var err error
	_ = err
	if m.Header, err = p.Start(msg); err != nil {
		return err
	}
	if m.Questions, err = p.AllQuestions(); err != nil {
		return err
	}
	if m.Answers, err = p.AllAnswers(); err != nil {
		return err
	}
	if m.Authorities, err = p.AllAuthorities(); err != nil {
		return err
	}
	if m.Additionals, err = p.AllAdditionals(); err != nil {
		return err
	}
	return nil
}

func (m *Message) Pack() (out []byte, res error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Message).Pack called on nil"))
	}
	return m.AppendPack(make([]byte, 0, packStartingCap))
}

func (m *Message) AppendPack(b []byte) (out []byte, res error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Message).AppendPack called on nil"))
	}

	if int32(len(m.Questions)) > int32(^uint16(0)) {
		return nil, errTooManyQuestions
	}
	if int32(len(m.Answers)) > int32(^uint16(0)) {
		return nil, errTooManyAnswers
	}
	if int32(len(m.Authorities)) > int32(^uint16(0)) {
		return nil, errTooManyAuthorities
	}
	if int32(len(m.Additionals)) > int32(^uint16(0)) {
		return nil, errTooManyAdditionals
	}
	var h header
	_ = h
	h.id, h.bits = m.Header.pack()
	h.questions = uint16(int32(len(m.Questions)))
	h.answers = uint16(int32(len(m.Answers)))
	h.authorities = uint16(int32(len(m.Authorities)))
	h.additionals = uint16(int32(len(m.Additionals)))
	var compressionOff int32 = int32(len(b))
	_ = compressionOff
	msg := h.packAppend(b)
	_ = msg

	compression := map[string]uint16{}
	_ = compression
	for __moxie_i := range m.Questions {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		var err error
		_ = err
		if msg, err = m.Questions[i].pack(msg, compression, compressionOff); err != nil {
			return nil, &nestedError{moxierun.Lit("packing Question"), err}
		}
	}
	for __moxie_i := range m.Answers {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		var err error
		_ = err
		if msg, err = m.Answers[i].pack(msg, compression, compressionOff); err != nil {
			return nil, &nestedError{moxierun.Lit("packing Answer"), err}
		}
	}
	for __moxie_i := range m.Authorities {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		var err error
		_ = err
		if msg, err = m.Authorities[i].pack(msg, compression, compressionOff); err != nil {
			return nil, &nestedError{moxierun.Lit("packing Authority"), err}
		}
	}
	for __moxie_i := range m.Additionals {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		var err error
		_ = err
		if msg, err = m.Additionals[i].pack(msg, compression, compressionOff); err != nil {
			return nil, &nestedError{moxierun.Lit("packing Additional"), err}
		}
	}
	return []byte(msg), nil
}

func (m *Message) GoString() (out []byte) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Message).GoString called on nil"))
	}
	s := moxierun.ConcatN([][]byte{moxierun.Lit("dnsmessage.Message{Header: "), []byte(m.Header.GoString()), moxierun.Lit(", "), moxierun.Lit("Questions: []dnsmessage.Question{")})
	_ = s
	if int32(len(m.Questions)) > 0 {
		s = moxierun.Concat([]byte(s), []byte(m.Questions[0].GoString()))
		for _, q := range moxierun.Reslice(m.Questions, int32(1), int32(len(m.Questions))) {
			_ = q
			s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(", "), []byte(q.GoString())})
		}
	}
	s = moxierun.Concat([]byte(s), moxierun.Lit("}, Answers: []dnsmessage.Resource{"))
	if int32(len(m.Answers)) > 0 {
		s = moxierun.Concat([]byte(s), []byte(m.Answers[0].GoString()))
		for _, a := range moxierun.Reslice(m.Answers, int32(1), int32(len(m.Answers))) {
			_ = a
			s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(", "), []byte(a.GoString())})
		}
	}
	s = moxierun.Concat([]byte(s), moxierun.Lit("}, Authorities: []dnsmessage.Resource{"))
	if int32(len(m.Authorities)) > 0 {
		s = moxierun.Concat([]byte(s), []byte(m.Authorities[0].GoString()))
		for _, a := range moxierun.Reslice(m.Authorities, int32(1), int32(len(m.Authorities))) {
			_ = a
			s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(", "), []byte(a.GoString())})
		}
	}
	s = moxierun.Concat([]byte(s), moxierun.Lit("}, Additionals: []dnsmessage.Resource{"))
	if int32(len(m.Additionals)) > 0 {
		s = moxierun.Concat([]byte(s), []byte(m.Additionals[0].GoString()))
		for _, a := range moxierun.Reslice(m.Additionals, int32(1), int32(len(m.Additionals))) {
			_ = a
			s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(", "), []byte(a.GoString())})
		}
	}
	return []byte(moxierun.Concat([]byte(s), moxierun.Lit("}}")))
}

type Builder struct {
	msg         []byte
	section     section
	header      header
	start       int32
	compression map[string]uint16
}

func NewBuilder(buf []byte, h Header) (out Builder) {
	if moxierun.BytesEqual(buf, nil) {
		buf = make([]byte, 0, packStartingCap)
	}
	b := Builder{msg: buf, start: int32(len(buf))}
	_ = b
	b.header.id, b.header.bits = h.pack()
	hb := make([]byte, headerLen)
	_ = hb
	b.msg = moxierun.Push(b.msg, moxierun.Reslice(hb, int32(0), int32(len(hb)))...)
	b.section = sectionHeader
	return b
}

func (b *Builder) EnableCompression() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).EnableCompression called on nil"))
	}
	b.compression = map[string]uint16{}
}

func (b *Builder) startCheck(s section) (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).startCheck called on nil"))
	}
	if b.section <= sectionNotStarted {
		return ErrNotStarted
	}
	if b.section > s {
		return ErrSectionDone
	}
	return nil
}

func (b *Builder) StartQuestions() (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).StartQuestions called on nil"))
	}
	if err := b.startCheck(sectionQuestions); err != nil {
		return err
	}
	b.section = sectionQuestions
	return nil
}

func (b *Builder) StartAnswers() (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).StartAnswers called on nil"))
	}
	if err := b.startCheck(sectionAnswers); err != nil {
		return err
	}
	b.section = sectionAnswers
	return nil
}

func (b *Builder) StartAuthorities() (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).StartAuthorities called on nil"))
	}
	if err := b.startCheck(sectionAuthorities); err != nil {
		return err
	}
	b.section = sectionAuthorities
	return nil
}

func (b *Builder) StartAdditionals() (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).StartAdditionals called on nil"))
	}
	if err := b.startCheck(sectionAdditionals); err != nil {
		return err
	}
	b.section = sectionAdditionals
	return nil
}

func (b *Builder) incrementSectionCount() (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).incrementSectionCount called on nil"))
	}
	var count *uint16
	_ = count
	var err error
	_ = err
	switch b.section {
	case sectionQuestions:
		count = &b.header.questions
		err = errTooManyQuestions
	case sectionAnswers:
		count = &b.header.answers
		err = errTooManyAnswers
	case sectionAuthorities:
		count = &b.header.authorities
		err = errTooManyAuthorities
	case sectionAdditionals:
		count = &b.header.additionals
		err = errTooManyAdditionals
	}
	if *count == ^uint16(0) {
		return err
	}
	*count++
	return nil
}

func (b *Builder) Question(q Question) (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).Question called on nil"))
	}
	if b.section < sectionQuestions {
		return ErrNotStarted
	}
	if b.section > sectionQuestions {
		return ErrSectionDone
	}
	msg, err := q.pack(b.msg, b.compression, b.start)
	_ = msg
	_ = err
	if err != nil {
		return err
	}
	if cntErr := b.incrementSectionCount(); cntErr != nil {
		return cntErr
	}
	b.msg = msg
	return nil
}

func (b *Builder) checkResourceSection() (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).checkResourceSection called on nil"))
	}
	if b.section < sectionAnswers {
		return ErrNotStarted
	}
	if b.section > sectionAdditionals {
		return ErrSectionDone
	}
	return nil
}

func (b *Builder) CNAMEResource(h ResourceHeader, r CNAMEResource) (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).CNAMEResource called on nil"))
	}
	if secErr := b.checkResourceSection(); secErr != nil {
		return secErr
	}
	h.Type = r.realType()
	msg, lenOff, err := h.pack(b.msg, b.compression, b.start)
	_ = msg
	_ = lenOff
	_ = err
	if err != nil {
		return &nestedError{moxierun.Lit("ResourceHeader"), err}
	}
	var preLen int32 = int32(len(msg))
	_ = preLen
	if msg, err = r.pack(msg, b.compression, b.start); err != nil {
		return &nestedError{moxierun.Lit("CNAMEResource body"), err}
	}
	if fixErr := h.fixLen(msg, lenOff, preLen); fixErr != nil {
		return fixErr
	}
	if cntErr := b.incrementSectionCount(); cntErr != nil {
		return cntErr
	}
	b.msg = msg
	return nil
}

func (b *Builder) MXResource(h ResourceHeader, r MXResource) (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).MXResource called on nil"))
	}
	if secErr := b.checkResourceSection(); secErr != nil {
		return secErr
	}
	h.Type = r.realType()
	msg, lenOff, err := h.pack(b.msg, b.compression, b.start)
	_ = msg
	_ = lenOff
	_ = err
	if err != nil {
		return &nestedError{moxierun.Lit("ResourceHeader"), err}
	}
	var preLen int32 = int32(len(msg))
	_ = preLen
	if msg, err = r.pack(msg, b.compression, b.start); err != nil {
		return &nestedError{moxierun.Lit("MXResource body"), err}
	}
	if fixErr := h.fixLen(msg, lenOff, preLen); fixErr != nil {
		return fixErr
	}
	if cntErr := b.incrementSectionCount(); cntErr != nil {
		return cntErr
	}
	b.msg = msg
	return nil
}

func (b *Builder) NSResource(h ResourceHeader, r NSResource) (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).NSResource called on nil"))
	}
	if secErr := b.checkResourceSection(); secErr != nil {
		return secErr
	}
	h.Type = r.realType()
	msg, lenOff, err := h.pack(b.msg, b.compression, b.start)
	_ = msg
	_ = lenOff
	_ = err
	if err != nil {
		return &nestedError{moxierun.Lit("ResourceHeader"), err}
	}
	var preLen int32 = int32(len(msg))
	_ = preLen
	if msg, err = r.pack(msg, b.compression, b.start); err != nil {
		return &nestedError{moxierun.Lit("NSResource body"), err}
	}
	if fixErr := h.fixLen(msg, lenOff, preLen); fixErr != nil {
		return fixErr
	}
	if cntErr := b.incrementSectionCount(); cntErr != nil {
		return cntErr
	}
	b.msg = msg
	return nil
}

func (b *Builder) PTRResource(h ResourceHeader, r PTRResource) (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).PTRResource called on nil"))
	}
	if secErr := b.checkResourceSection(); secErr != nil {
		return secErr
	}
	h.Type = r.realType()
	msg, lenOff, err := h.pack(b.msg, b.compression, b.start)
	_ = msg
	_ = lenOff
	_ = err
	if err != nil {
		return &nestedError{moxierun.Lit("ResourceHeader"), err}
	}
	var preLen int32 = int32(len(msg))
	_ = preLen
	if msg, err = r.pack(msg, b.compression, b.start); err != nil {
		return &nestedError{moxierun.Lit("PTRResource body"), err}
	}
	if fixErr := h.fixLen(msg, lenOff, preLen); fixErr != nil {
		return fixErr
	}
	if cntErr := b.incrementSectionCount(); cntErr != nil {
		return cntErr
	}
	b.msg = msg
	return nil
}

func (b *Builder) SOAResource(h ResourceHeader, r SOAResource) (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).SOAResource called on nil"))
	}
	if secErr := b.checkResourceSection(); secErr != nil {
		return secErr
	}
	h.Type = r.realType()
	msg, lenOff, err := h.pack(b.msg, b.compression, b.start)
	_ = msg
	_ = lenOff
	_ = err
	if err != nil {
		return &nestedError{moxierun.Lit("ResourceHeader"), err}
	}
	var preLen int32 = int32(len(msg))
	_ = preLen
	if msg, err = r.pack(msg, b.compression, b.start); err != nil {
		return &nestedError{moxierun.Lit("SOAResource body"), err}
	}
	if fixErr := h.fixLen(msg, lenOff, preLen); fixErr != nil {
		return fixErr
	}
	if cntErr := b.incrementSectionCount(); cntErr != nil {
		return cntErr
	}
	b.msg = msg
	return nil
}

func (b *Builder) TXTResource(h ResourceHeader, r TXTResource) (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).TXTResource called on nil"))
	}
	if secErr := b.checkResourceSection(); secErr != nil {
		return secErr
	}
	h.Type = r.realType()
	msg, lenOff, err := h.pack(b.msg, b.compression, b.start)
	_ = msg
	_ = lenOff
	_ = err
	if err != nil {
		return &nestedError{moxierun.Lit("ResourceHeader"), err}
	}
	var preLen int32 = int32(len(msg))
	_ = preLen
	if msg, err = r.pack(msg, b.compression, b.start); err != nil {
		return &nestedError{moxierun.Lit("TXTResource body"), err}
	}
	if fixErr := h.fixLen(msg, lenOff, preLen); fixErr != nil {
		return fixErr
	}
	if cntErr := b.incrementSectionCount(); cntErr != nil {
		return cntErr
	}
	b.msg = msg
	return nil
}

func (b *Builder) SRVResource(h ResourceHeader, r SRVResource) (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).SRVResource called on nil"))
	}
	if secErr := b.checkResourceSection(); secErr != nil {
		return secErr
	}
	h.Type = r.realType()
	msg, lenOff, err := h.pack(b.msg, b.compression, b.start)
	_ = msg
	_ = lenOff
	_ = err
	if err != nil {
		return &nestedError{moxierun.Lit("ResourceHeader"), err}
	}
	var preLen int32 = int32(len(msg))
	_ = preLen
	if msg, err = r.pack(msg, b.compression, b.start); err != nil {
		return &nestedError{moxierun.Lit("SRVResource body"), err}
	}
	if fixErr := h.fixLen(msg, lenOff, preLen); fixErr != nil {
		return fixErr
	}
	if cntErr := b.incrementSectionCount(); cntErr != nil {
		return cntErr
	}
	b.msg = msg
	return nil
}

func (b *Builder) AResource(h ResourceHeader, r AResource) (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).AResource called on nil"))
	}
	if secErr := b.checkResourceSection(); secErr != nil {
		return secErr
	}
	h.Type = r.realType()
	msg, lenOff, err := h.pack(b.msg, b.compression, b.start)
	_ = msg
	_ = lenOff
	_ = err
	if err != nil {
		return &nestedError{moxierun.Lit("ResourceHeader"), err}
	}
	var preLen int32 = int32(len(msg))
	_ = preLen
	if msg, err = r.pack(msg, b.compression, b.start); err != nil {
		return &nestedError{moxierun.Lit("AResource body"), err}
	}
	if fixErr := h.fixLen(msg, lenOff, preLen); fixErr != nil {
		return fixErr
	}
	if cntErr := b.incrementSectionCount(); cntErr != nil {
		return cntErr
	}
	b.msg = msg
	return nil
}

func (b *Builder) AAAAResource(h ResourceHeader, r AAAAResource) (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).AAAAResource called on nil"))
	}
	if secErr := b.checkResourceSection(); secErr != nil {
		return secErr
	}
	h.Type = r.realType()
	msg, lenOff, err := h.pack(b.msg, b.compression, b.start)
	_ = msg
	_ = lenOff
	_ = err
	if err != nil {
		return &nestedError{moxierun.Lit("ResourceHeader"), err}
	}
	var preLen int32 = int32(len(msg))
	_ = preLen
	if msg, err = r.pack(msg, b.compression, b.start); err != nil {
		return &nestedError{moxierun.Lit("AAAAResource body"), err}
	}
	if fixErr := h.fixLen(msg, lenOff, preLen); fixErr != nil {
		return fixErr
	}
	if cntErr := b.incrementSectionCount(); cntErr != nil {
		return cntErr
	}
	b.msg = msg
	return nil
}

func (b *Builder) OPTResource(h ResourceHeader, r OPTResource) (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).OPTResource called on nil"))
	}
	if secErr := b.checkResourceSection(); secErr != nil {
		return secErr
	}
	h.Type = r.realType()
	msg, lenOff, err := h.pack(b.msg, b.compression, b.start)
	_ = msg
	_ = lenOff
	_ = err
	if err != nil {
		return &nestedError{moxierun.Lit("ResourceHeader"), err}
	}
	var preLen int32 = int32(len(msg))
	_ = preLen
	if msg, err = r.pack(msg, b.compression, b.start); err != nil {
		return &nestedError{moxierun.Lit("OPTResource body"), err}
	}
	if fixErr := h.fixLen(msg, lenOff, preLen); fixErr != nil {
		return fixErr
	}
	if cntErr := b.incrementSectionCount(); cntErr != nil {
		return cntErr
	}
	b.msg = msg
	return nil
}

func (b *Builder) UnknownResource(h ResourceHeader, r UnknownResource) (out error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).UnknownResource called on nil"))
	}
	if secErr := b.checkResourceSection(); secErr != nil {
		return secErr
	}
	h.Type = r.realType()
	msg, lenOff, err := h.pack(b.msg, b.compression, b.start)
	_ = msg
	_ = lenOff
	_ = err
	if err != nil {
		return &nestedError{moxierun.Lit("ResourceHeader"), err}
	}
	var preLen int32 = int32(len(msg))
	_ = preLen
	if msg, err = r.pack(msg, b.compression, b.start); err != nil {
		return &nestedError{moxierun.Lit("UnknownResource body"), err}
	}
	if fixErr := h.fixLen(msg, lenOff, preLen); fixErr != nil {
		return fixErr
	}
	if cntErr := b.incrementSectionCount(); cntErr != nil {
		return cntErr
	}
	b.msg = msg
	return nil
}

func (b *Builder) Finish() (out []byte, res error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Builder).Finish called on nil"))
	}
	if b.section < sectionHeader {
		return nil, ErrNotStarted
	}
	b.section = sectionDone

	b.header.pack(b.msg, int32(b.start))
	return []byte(b.msg), nil
}

type ResourceHeader struct {
	Name   Name
	Type   Type
	Class  Class
	TTL    uint32
	Length uint16
}

func (h *ResourceHeader) GoString() (out []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*ResourceHeader).GoString called on nil"))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(moxierun.Concat(moxierun.Lit("dnsmessage.ResourceHeader{"), moxierun.Lit("Name: "))), []byte(h.Name.GoString()), moxierun.Lit(", "), moxierun.Lit("Type: "), []byte(h.Type.GoString()), moxierun.Lit(", "), moxierun.Lit("Class: "), []byte(h.Class.GoString()), moxierun.Lit(", "), moxierun.Lit("TTL: "), []byte(printUint32(h.TTL)), moxierun.Lit(", "), moxierun.Lit("Length: "), []byte(printUint16(h.Length)), moxierun.Lit("}")}))
}

func (h *ResourceHeader) pack(oldMsg []byte, compression map[string]uint16, compressionOff int32) (msg []byte, lenOff int32, err error) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*ResourceHeader).pack called on nil"))
	}
	msg = oldMsg
	if msg, err = h.Name.pack(msg, compression, compressionOff); err != nil {
		return []byte(oldMsg), 0, &nestedError{moxierun.Lit("Name"), err}
	}
	msg = packType(msg, h.Type)
	msg = packClass(msg, h.Class)
	msg = packUint32(msg, h.TTL)
	lenOff = int32(len(msg))
	msg = packUint16(msg, h.Length)
	return []byte(msg), lenOff, nil
}

func (h *ResourceHeader) unpack(msg []byte, off int32) (out int32, res error) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*ResourceHeader).unpack called on nil"))
	}
	newOff := off
	_ = newOff
	var err error
	_ = err
	if newOff, err = h.Name.unpack(msg, newOff); err != nil {
		return off, &nestedError{moxierun.Lit("Name"), err}
	}
	if h.Type, newOff, err = unpackType(msg, newOff); err != nil {
		return off, &nestedError{moxierun.Lit("Type"), err}
	}
	if h.Class, newOff, err = unpackClass(msg, newOff); err != nil {
		return off, &nestedError{moxierun.Lit("Class"), err}
	}
	if h.TTL, newOff, err = unpackUint32(msg, newOff); err != nil {
		return off, &nestedError{moxierun.Lit("TTL"), err}
	}
	if h.Length, newOff, err = unpackUint16(msg, newOff); err != nil {
		return off, &nestedError{moxierun.Lit("Length"), err}
	}
	return newOff, nil
}

func (h *ResourceHeader) fixLen(msg []byte, lenOff int32, preLen int32) (res error) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*ResourceHeader).fixLen called on nil"))
	}
	var conLen int32 = int32(len(msg)) - preLen
	_ = conLen

	if conLen > 65535 {
		return errResTooLong
	}

	packUint16At(msg, lenOff, uint16(conLen))
	h.Length = uint16(conLen)
	return nil
}

var edns0Version uint32 = 0

var edns0DNSSECOK uint32 = 0x00008000

var ednsVersionMask uint32 = 0x00ff0000

var edns0DNSSECOKMask uint32 = 0x00ff8000

func (h *ResourceHeader) SetEDNS0(udpPayloadLen int32, extRCode RCode, dnssecOK bool) (out error) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*ResourceHeader).SetEDNS0 called on nil"))
	}
	h.Name = Name{Data: []byte{'.'}, Length: 1}
	h.Type = TypeOPT
	h.Class = Class(udpPayloadLen)
	h.TTL = uint32(extRCode) >> 4 << 24
	if dnssecOK {
		h.TTL |= edns0DNSSECOK
	}
	return nil
}

func (h *ResourceHeader) DNSSECAllowed() (out bool) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*ResourceHeader).DNSSECAllowed called on nil"))
	}
	return h.TTL&edns0DNSSECOKMask == edns0DNSSECOK
}

func (h *ResourceHeader) ExtendedRCode(rcode RCode) (out RCode) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*ResourceHeader).ExtendedRCode called on nil"))
	}
	if h.TTL&ednsVersionMask == edns0Version {

		return RCode(h.TTL>>24<<4) | rcode
	}
	return rcode
}

func skipResource(msg []byte, off int32) (out int32, res error) {
	newOff, err := skipName(msg, off)
	_ = newOff
	_ = err
	if err != nil {
		return off, &nestedError{moxierun.Lit("Name"), err}
	}
	if newOff, err = skipType(msg, newOff); err != nil {
		return off, &nestedError{moxierun.Lit("Type"), err}
	}
	if newOff, err = skipClass(msg, newOff); err != nil {
		return off, &nestedError{moxierun.Lit("Class"), err}
	}
	if newOff, err = skipUint32(msg, newOff); err != nil {
		return off, &nestedError{moxierun.Lit("TTL"), err}
	}
	length, newOff, err := unpackUint16(msg, newOff)
	_ = length
	_ = newOff
	_ = err
	if err != nil {
		return off, &nestedError{moxierun.Lit("Length"), err}
	}
	if newOff += int32(length); newOff > int32(len(msg)) {
		return off, errResourceLen
	}
	return newOff, nil
}

func packUint16(msg []byte, field uint16) (out []byte) {
	return []byte(moxierun.Push(msg, byte(field>>8), byte(field)))
}

func packUint16At(msg []byte, off int32, field uint16) (noff int32) {
	msg[off] = byte(field >> 8)
	msg[off+1] = byte(field)
	return off + 2
}

func packUint32At(msg []byte, off int32, field uint32) (noff int32) {
	msg[off] = byte(field >> 24)
	msg[off+1] = byte(field >> 16)
	msg[off+2] = byte(field >> 8)
	msg[off+3] = byte(field)
	return off + 4
}

func unpackUint16(msg []byte, off int32) (out uint16, res int32, ret error) {
	if off+uint16Len > int32(len(msg)) {
		return 0, off, errBaseLen
	}
	return uint16(msg[off])<<8 | uint16(msg[off+1]), off + uint16Len, nil
}

func skipUint16(msg []byte, off int32) (out int32, res error) {
	if off+uint16Len > int32(len(msg)) {
		return off, errBaseLen
	}
	return off + uint16Len, nil
}

func packType(msg []byte, field Type) (out []byte) {
	return []byte(packUint16(msg, uint16(field)))
}

func unpackType(msg []byte, off int32) (out Type, res int32, ret error) {
	t, o, err := unpackUint16(msg, off)
	_ = t
	_ = o
	_ = err
	return Type(t), o, err
}

func skipType(msg []byte, off int32) (out int32, res error) {
	return skipUint16(msg, off)
}

func packClass(msg []byte, field Class) (out []byte) {
	return []byte(packUint16(msg, uint16(field)))
}

func unpackClass(msg []byte, off int32) (out Class, res int32, ret error) {
	c, o, err := unpackUint16(msg, off)
	_ = c
	_ = o
	_ = err
	return Class(c), o, err
}

func skipClass(msg []byte, off int32) (out int32, res error) {
	return skipUint16(msg, off)
}

func packUint32(msg []byte, field uint32) (out []byte) {
	return []byte(moxierun.Push(msg, byte(field>>24), byte(field>>16), byte(field>>8), byte(field)))
}

func unpackUint32(msg []byte, off int32) (out uint32, res int32, ret error) {
	if off+uint32Len > int32(len(msg)) {
		return 0, off, errBaseLen
	}
	v := uint32(msg[off])<<24 | uint32(msg[off+1])<<16 | uint32(msg[off+2])<<8 | uint32(msg[off+3])
	_ = v
	return v, off + uint32Len, nil
}

func skipUint32(msg []byte, off int32) (out int32, res error) {
	if off+uint32Len > int32(len(msg)) {
		return off, errBaseLen
	}
	return off + uint32Len, nil
}

func packText(msg []byte, field []byte) (out []byte, res error) {
	var l int32 = int32(len(field))
	_ = l
	if l > 255 {
		return nil, errStringTooLong
	}
	msg = moxierun.Push(msg, byte(l))
	msg = moxierun.Push(msg, []byte(field)...)
	return []byte(msg), nil
}

func unpackText(msg []byte, off int32) (out []byte, res int32, ret error) {
	if off >= int32(len(msg)) {
		return moxierun.Lit(""), off, errBaseLen
	}
	beginOff := off + 1
	_ = beginOff
	endOff := beginOff + int32(msg[off])
	_ = endOff
	if endOff > int32(len(msg)) {
		return moxierun.Lit(""), off, errCalcLen
	}
	return []byte(moxierun.Reslice(msg, int32(beginOff), int32(endOff))), endOff, nil
}

func packBytes(msg []byte, field []byte) (out []byte) {
	return []byte(moxierun.Push(msg, field...))
}

func unpackBytes(msg []byte, off int32, field []byte) (out int32, res error) {
	newOff := off + int32(len(field))
	_ = newOff
	if newOff > int32(len(msg)) {
		return off, errBaseLen
	}
	copy(field, moxierun.Reslice(msg, int32(off), int32(newOff)))
	return newOff, nil
}

var nonEncodedNameMax int32 = 254

var nameDataMax int32 = 255

type Name struct {
	Data   []byte
	Length uint8
}

func NewName(name []byte) (out Name, res error) {
	if int32(len(name)) > nameDataMax {
		return moxierun.Clone(Name{}), errCalcLen
	}
	n := Name{Length: uint8(int32(len(name)))}
	_ = n
	n.Data = make([]byte, int32(len(name)))
	copy(n.Data, name)
	return moxierun.Clone(n), nil
}

func MustNewName(name []byte) (out Name) {
	n, err := NewName([]byte(name))
	_ = n
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Concat(moxierun.Lit("creating name: "), []byte(err.Error())))
	}
	return n
}

func (n Name) String() (rs string) {
	l := int32(n.Length)
	_ = l
	if l > int32(int32(len(n.Data))) {

		l = int32(int32(len(n.Data)))
	}
	return string(moxierun.Reslice(n.Data, int32(0), int32(l)))
}

func (n *Name) GoString() (out []byte) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Name).GoString called on nil"))
	}
	return []byte(moxierun.ConcatN([][]byte{moxierun.Lit(`dnsmessage.MustNewName("`), []byte(printString([]byte(n.String()))), moxierun.Lit(`")`)}))
}

func (n *Name) pack(msg []byte, compression map[string]uint16, compressionOff int32) (out []byte, res error) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Name).pack called on nil"))
	}
	oldMsg := msg
	_ = oldMsg
	if n.Length > uint8(nonEncodedNameMax) {
		return nil, errNameTooLong
	}

	if int32(n.Length) > int32(int32(len(n.Data))) {
		return []byte(oldMsg), errCalcLen
	}

	if n.Length == 0 || n.Data[n.Length-1] != '.' {
		return []byte(oldMsg), errNonCanonicalName
	}

	if n.Data[0] == '.' && n.Length == 1 {
		return []byte(moxierun.Push(msg, 0)), nil
	}
	var nameAsStr []byte
	_ = nameAsStr

	for i, begin := int32(0), int32(0); i < int32(n.Length); i++ {

		if n.Data[i] == '.' {

			if i-begin >= 1<<6 {
				return []byte(oldMsg), errSegTooLong
			}

			if i-begin == 0 {
				return []byte(oldMsg), errZeroSegLen
			}
			msg = moxierun.Push(msg, byte(i-begin))
			for j := int32(begin); j < i; j++ {
				msg = moxierun.Push(msg, n.Data[j])
			}
			begin = i + 1
			continue
		}

		if (i == 0 || n.Data[i-1] == '.') && compression != nil {
			if ptr, ok := compression[string(moxierun.Reslice(n.Data, int32(i), int32(n.Length)))]; ok {

				return []byte(moxierun.Push(msg, byte(ptr>>8|0xC0), byte(ptr))), nil
			}
			var newPtr int32 = int32(len(msg)) - compressionOff
			_ = newPtr
			if newPtr <= int32(^uint16(0)>>2) {
				if int32(len(nameAsStr)) == 0 {

					nameAsStr = moxierun.Reslice(n.Data, int32(0), int32(n.Length))
				}
				compression[string(nameAsStr[i:])] = uint16(newPtr)
			}
		}
	}
	return []byte(moxierun.Push(msg, 0)), nil
}

func (n *Name) unpack(msg []byte, off int32) (out int32, res error) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Name).unpack called on nil"))
	}

	currOff := off
	_ = currOff

	newOff := off
	_ = newOff

	var ptr int32
	_ = ptr

	n.Data = make([]byte, nameDataMax)
	di := int32(0)
	_ = di

	var c int32
	_ = c
	var endOff int32
	_ = endOff
	var c1 byte
	_ = c1
Loop:
	for {
		if currOff >= int32(len(msg)) {
			return off, errBaseLen
		}
		c = int32(msg[currOff])
		currOff++
		switch c & 0xC0 {
		case 0x00:
			if c == 0x00 {

				break Loop
			}
			endOff = currOff + c
			if endOff > int32(len(msg)) {
				return off, errCalcLen
			}

			for _, v := range moxierun.Reslice(msg, int32(currOff), int32(endOff)) {
				_ = v
				if v == '.' {
					return off, errInvalidName
				}
			}
			if di+int32(c)+1 > nonEncodedNameMax {
				return off, errNameTooLong
			}
			for k := currOff; k < endOff; k++ {
				n.Data[di] = msg[k]
				di++
			}
			n.Data[di] = '.'
			di++
			currOff = endOff
		case 0xC0:
			if currOff >= int32(len(msg)) {
				return off, errInvalidPtr
			}
			c1 = msg[currOff]
			currOff++
			if ptr == 0 {
				newOff = currOff
			}

			if ptr++; ptr > 10 {
				return off, errTooManyPtr
			}
			currOff = (c^0xC0)<<8 | int32(c1)
		default:

			return off, errReserved
		}
	}
	if di == 0 {

		n.Data[0] = '.'
		di = 1
	}
	if di > nonEncodedNameMax {
		return off, errNameTooLong
	}
	n.Length = uint8(di)
	if ptr == 0 {
		newOff = currOff
	}
	return newOff, nil
}

func skipName(msg []byte, off int32) (out int32, res error) {

	newOff := off
	_ = newOff
Loop:
	for {
		if newOff >= int32(len(msg)) {
			return off, errBaseLen
		}
		c := int32(msg[newOff])
		_ = c
		newOff++
		switch c & 0xC0 {
		case 0x00:
			if c == 0x00 {

				break Loop
			}

			newOff += c
			if newOff > int32(len(msg)) {
				return off, errCalcLen
			}
		case 0xC0:

			newOff++

			break Loop
		default:

			return off, errReserved
		}
	}
	return newOff, nil
}

type Question struct {
	Name  Name
	Type  Type
	Class Class
}

func (q *Question) pack(msg []byte, compression map[string]uint16, compressionOff int32) (out []byte, res error) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Question).pack called on nil"))
	}
	msg, err := q.Name.pack(msg, compression, compressionOff)
	_ = msg
	_ = err
	if err != nil {
		return []byte(msg), &nestedError{moxierun.Lit("Name"), err}
	}
	msg = packType(msg, q.Type)
	return []byte(packClass(msg, q.Class)), nil
}

func (q *Question) GoString() (out []byte) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Question).GoString called on nil"))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(moxierun.Concat(moxierun.Lit("dnsmessage.Question{"), moxierun.Lit("Name: "))), []byte(q.Name.GoString()), moxierun.Lit(", "), moxierun.Lit("Type: "), []byte(q.Type.GoString()), moxierun.Lit(", "), moxierun.Lit("Class: "), []byte(q.Class.GoString()), moxierun.Lit("}")}))
}

func unpackResourceBody(msg []byte, off int32, hdr ResourceHeader) (out ResourceBody, res int32, ret error) {
	var (
		r    ResourceBody
		err  error
		name []byte
	)
	_ = r
	_ = err
	_ = name

	switch hdr.Type {
	case TypeA:
		var rb AResource
		rb, err = unpackAResource(msg, off)
		r = &rb
		name = moxierun.Lit("A")
	case TypeNS:
		var rb NSResource
		rb, err = unpackNSResource(msg, off)
		r = &rb
		name = moxierun.Lit("NS")
	case TypeCNAME:
		var rb CNAMEResource
		rb, err = unpackCNAMEResource(msg, off)
		r = &rb
		name = moxierun.Lit("CNAME")
	case TypeSOA:
		var rb SOAResource
		rb, err = unpackSOAResource(msg, off)
		r = &rb
		name = moxierun.Lit("SOA")
	case TypePTR:
		var rb PTRResource
		rb, err = unpackPTRResource(msg, off)
		r = &rb
		name = moxierun.Lit("PTR")
	case TypeMX:
		var rb MXResource
		rb, err = unpackMXResource(msg, off)
		r = &rb
		name = moxierun.Lit("MX")
	case TypeTXT:
		var rb TXTResource
		rb, err = unpackTXTResource(msg, off, hdr.Length)
		r = &rb
		name = moxierun.Lit("TXT")
	case TypeAAAA:
		var rb AAAAResource
		rb, err = unpackAAAAResource(msg, off)
		r = &rb
		name = moxierun.Lit("AAAA")
	case TypeSRV:
		var rb SRVResource
		rb, err = unpackSRVResource(msg, off)
		r = &rb
		name = moxierun.Lit("SRV")
	case TypeOPT:
		var rb OPTResource
		rb, err = unpackOPTResource(msg, off, hdr.Length)
		r = &rb
		name = moxierun.Lit("OPT")
	default:
		var rb UnknownResource
		rb, err = unpackUnknownResource(hdr.Type, msg, off, hdr.Length)
		r = &rb
		name = moxierun.Lit("Unknown")
	}
	if err != nil {
		return nil, off, &nestedError{moxierun.Concat([]byte(name), moxierun.Lit(" record")), err}
	}
	return moxierun.Clone(r), off + int32(hdr.Length), nil
}

type CNAMEResource struct {
	CNAME Name
}

func (r *CNAMEResource) realType() (out Type) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*CNAMEResource).realType called on nil"))
	}
	return TypeCNAME
}

func (r *CNAMEResource) pack(msg []byte, compression map[string]uint16, compressionOff int32) (out []byte, res error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*CNAMEResource).pack called on nil"))
	}
	return r.CNAME.pack(msg, compression, compressionOff)
}

func (r *CNAMEResource) GoString() (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*CNAMEResource).GoString called on nil"))
	}
	return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("dnsmessage.CNAMEResource{CNAME: "), []byte(r.CNAME.GoString()), moxierun.Lit("}")}))
}

func unpackCNAMEResource(msg []byte, off int32) (out CNAMEResource, res error) {
	var cname Name
	_ = cname
	if _, err := cname.unpack(msg, off); err != nil {
		return moxierun.Clone(CNAMEResource{}), err
	}
	return moxierun.Clone(CNAMEResource{cname}), nil
}

type MXResource struct {
	Pref uint16
	MX   Name
}

func (r *MXResource) realType() (out Type) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*MXResource).realType called on nil"))
	}
	return TypeMX
}

func (r *MXResource) pack(msg []byte, compression map[string]uint16, compressionOff int32) (out []byte, res error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*MXResource).pack called on nil"))
	}
	oldMsg := msg
	_ = oldMsg
	msg = packUint16(msg, r.Pref)
	msg, err := r.MX.pack(msg, compression, compressionOff)
	_ = msg
	_ = err
	if err != nil {
		return []byte(oldMsg), &nestedError{moxierun.Lit("MXResource.MX"), err}
	}
	return []byte(msg), nil
}

func (r *MXResource) GoString() (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*MXResource).GoString called on nil"))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(moxierun.Concat(moxierun.Lit("dnsmessage.MXResource{"), moxierun.Lit("Pref: "))), []byte(printUint16(r.Pref)), moxierun.Lit(", "), moxierun.Lit("MX: "), []byte(r.MX.GoString()), moxierun.Lit("}")}))
}

func unpackMXResource(msg []byte, off int32) (out MXResource, res error) {
	pref, off, err := unpackUint16(msg, off)
	_ = pref
	_ = off
	_ = err
	if err != nil {
		return moxierun.Clone(MXResource{}), &nestedError{moxierun.Lit("Pref"), err}
	}
	var mx Name
	_ = mx
	if _, upErr := mx.unpack(msg, off); upErr != nil {
		return moxierun.Clone(MXResource{}), &nestedError{moxierun.Lit("MX"), upErr}
	}
	return moxierun.Clone(MXResource{pref, mx}), nil
}

type NSResource struct {
	NS Name
}

func (r *NSResource) realType() (out Type) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*NSResource).realType called on nil"))
	}
	return TypeNS
}

func (r *NSResource) pack(msg []byte, compression map[string]uint16, compressionOff int32) (out []byte, res error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*NSResource).pack called on nil"))
	}
	return r.NS.pack(msg, compression, compressionOff)
}

func (r *NSResource) GoString() (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*NSResource).GoString called on nil"))
	}
	return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("dnsmessage.NSResource{NS: "), []byte(r.NS.GoString()), moxierun.Lit("}")}))
}

func unpackNSResource(msg []byte, off int32) (out NSResource, res error) {
	var ns Name
	_ = ns
	if _, err := ns.unpack(msg, off); err != nil {
		return moxierun.Clone(NSResource{}), err
	}
	return moxierun.Clone(NSResource{ns}), nil
}

type PTRResource struct {
	PTR Name
}

func (r *PTRResource) realType() (out Type) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*PTRResource).realType called on nil"))
	}
	return TypePTR
}

func (r *PTRResource) pack(msg []byte, compression map[string]uint16, compressionOff int32) (out []byte, res error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*PTRResource).pack called on nil"))
	}
	return r.PTR.pack(msg, compression, compressionOff)
}

func (r *PTRResource) GoString() (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*PTRResource).GoString called on nil"))
	}
	return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("dnsmessage.PTRResource{PTR: "), []byte(r.PTR.GoString()), moxierun.Lit("}")}))
}

func unpackPTRResource(msg []byte, off int32) (out PTRResource, res error) {
	var ptr Name
	_ = ptr
	if _, err := ptr.unpack(msg, off); err != nil {
		return moxierun.Clone(PTRResource{}), err
	}
	return moxierun.Clone(PTRResource{ptr}), nil
}

type SOAResource struct {
	NS      Name
	MBox    Name
	Serial  uint32
	Refresh uint32
	Retry   uint32
	Expire  uint32
	MinTTL  uint32
}

func (r *SOAResource) realType() (out Type) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*SOAResource).realType called on nil"))
	}
	return TypeSOA
}

func (r *SOAResource) pack(msg []byte, compression map[string]uint16, compressionOff int32) (out []byte, res error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*SOAResource).pack called on nil"))
	}
	oldMsg := msg
	_ = oldMsg
	msg, err := r.NS.pack(msg, compression, compressionOff)
	_ = msg
	_ = err
	if err != nil {
		return []byte(oldMsg), &nestedError{moxierun.Lit("SOAResource.NS"), err}
	}
	msg, err = r.MBox.pack(msg, compression, compressionOff)
	if err != nil {
		return []byte(oldMsg), &nestedError{moxierun.Lit("SOAResource.MBox"), err}
	}
	msg = packUint32(msg, r.Serial)
	msg = packUint32(msg, r.Refresh)
	msg = packUint32(msg, r.Retry)
	msg = packUint32(msg, r.Expire)
	return []byte(packUint32(msg, r.MinTTL)), nil
}

func (r *SOAResource) GoString() (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*SOAResource).GoString called on nil"))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(moxierun.Concat(moxierun.Lit("dnsmessage.SOAResource{"), moxierun.Lit("NS: "))), []byte(r.NS.GoString()), moxierun.Lit(", "), moxierun.Lit("MBox: "), []byte(r.MBox.GoString()), moxierun.Lit(", "), moxierun.Lit("Serial: "), []byte(printUint32(r.Serial)), moxierun.Lit(", "), moxierun.Lit("Refresh: "), []byte(printUint32(r.Refresh)), moxierun.Lit(", "), moxierun.Lit("Retry: "), []byte(printUint32(r.Retry)), moxierun.Lit(", "), moxierun.Lit("Expire: "), []byte(printUint32(r.Expire)), moxierun.Lit(", "), moxierun.Lit("MinTTL: "), []byte(printUint32(r.MinTTL)), moxierun.Lit("}")}))
}

func unpackSOAResource(msg []byte, off int32) (out SOAResource, res error) {
	var ns Name
	_ = ns
	off, err := ns.unpack(msg, off)
	_ = off
	_ = err
	if err != nil {
		return moxierun.Clone(SOAResource{}), &nestedError{moxierun.Lit("NS"), err}
	}
	var mbox Name
	_ = mbox
	if off, err = mbox.unpack(msg, off); err != nil {
		return moxierun.Clone(SOAResource{}), &nestedError{moxierun.Lit("MBox"), err}
	}
	serial, off, err := unpackUint32(msg, off)
	_ = serial
	_ = off
	_ = err
	if err != nil {
		return moxierun.Clone(SOAResource{}), &nestedError{moxierun.Lit("Serial"), err}
	}
	refresh, off, err := unpackUint32(msg, off)
	_ = refresh
	_ = off
	_ = err
	if err != nil {
		return moxierun.Clone(SOAResource{}), &nestedError{moxierun.Lit("Refresh"), err}
	}
	retry, off, err := unpackUint32(msg, off)
	_ = retry
	_ = off
	_ = err
	if err != nil {
		return moxierun.Clone(SOAResource{}), &nestedError{moxierun.Lit("Retry"), err}
	}
	expire, off, err := unpackUint32(msg, off)
	_ = expire
	_ = off
	_ = err
	if err != nil {
		return moxierun.Clone(SOAResource{}), &nestedError{moxierun.Lit("Expire"), err}
	}
	minTTL, _, err := unpackUint32(msg, off)
	_ = minTTL
	_ = err
	if err != nil {
		return moxierun.Clone(SOAResource{}), &nestedError{moxierun.Lit("MinTTL"), err}
	}
	return moxierun.Clone(SOAResource{ns, mbox, serial, refresh, retry, expire, minTTL}), nil
}

type TXTResource struct {
	TXT [][]byte
}

func (r *TXTResource) realType() (out Type) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*TXTResource).realType called on nil"))
	}
	return TypeTXT
}

func (r *TXTResource) pack(msg []byte, compression map[string]uint16, compressionOff int32) (out []byte, res error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*TXTResource).pack called on nil"))
	}
	oldMsg := msg
	_ = oldMsg
	for _, s := range r.TXT {
		_ = s
		var err error
		_ = err
		msg, err = packText(msg, s)
		if err != nil {
			return []byte(oldMsg), err
		}
	}
	return []byte(msg), nil
}

func (r *TXTResource) GoString() (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*TXTResource).GoString called on nil"))
	}
	s := moxierun.Lit("dnsmessage.TXTResource{TXT: [][]byte{")
	_ = s
	if int32(len(r.TXT)) == 0 {
		return []byte(moxierun.Concat([]byte(s), moxierun.Lit("}}")))
	}
	s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(`"`), []byte(printString([]byte(r.TXT[0])))})
	for _, t := range moxierun.Reslice(r.TXT, int32(1), int32(len(r.TXT))) {
		_ = t
		s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(`", "`), []byte(printString([]byte(t)))})
	}
	return []byte(moxierun.Concat([]byte(s), moxierun.Lit(`"}}`)))
}

func unpackTXTResource(msg []byte, off int32, length uint16) (out TXTResource, res error) {
	txts := make([][]byte, 0, 1)
	_ = txts
	for n := uint16(0); n < length; {
		var t []byte
		_ = t
		var err error
		_ = err
		if t, off, err = unpackText(msg, off); err != nil {
			return moxierun.Clone(TXTResource{}), &nestedError{moxierun.Lit("text"), err}
		}

		if length-n < uint16(int32(len(t)))+1 {
			return moxierun.Clone(TXTResource{}), errCalcLen
		}
		n += uint16(int32(len(t))) + 1
		txts = moxierun.Push(txts, []byte(t))
	}
	return moxierun.Clone(TXTResource{txts}), nil
}

type SRVResource struct {
	Priority uint16
	Weight   uint16
	Port     uint16
	Target   Name
}

func (r *SRVResource) realType() (out Type) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*SRVResource).realType called on nil"))
	}
	return TypeSRV
}

func (r *SRVResource) pack(msg []byte, compression map[string]uint16, compressionOff int32) (out []byte, res error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*SRVResource).pack called on nil"))
	}
	oldMsg := msg
	_ = oldMsg
	msg = packUint16(msg, r.Priority)
	msg = packUint16(msg, r.Weight)
	msg = packUint16(msg, r.Port)
	msg, err := r.Target.pack(msg, nil, compressionOff)
	_ = msg
	_ = err
	if err != nil {
		return []byte(oldMsg), &nestedError{moxierun.Lit("SRVResource.Target"), err}
	}
	return []byte(msg), nil
}

func (r *SRVResource) GoString() (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*SRVResource).GoString called on nil"))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(moxierun.Concat(moxierun.Lit("dnsmessage.SRVResource{"), moxierun.Lit("Priority: "))), []byte(printUint16(r.Priority)), moxierun.Lit(", "), moxierun.Lit("Weight: "), []byte(printUint16(r.Weight)), moxierun.Lit(", "), moxierun.Lit("Port: "), []byte(printUint16(r.Port)), moxierun.Lit(", "), moxierun.Lit("Target: "), []byte(r.Target.GoString()), moxierun.Lit("}")}))
}

func unpackSRVResource(msg []byte, off int32) (out SRVResource, res error) {
	priority, off, err := unpackUint16(msg, off)
	_ = priority
	_ = off
	_ = err
	if err != nil {
		return moxierun.Clone(SRVResource{}), &nestedError{moxierun.Lit("Priority"), err}
	}
	weight, off, err := unpackUint16(msg, off)
	_ = weight
	_ = off
	_ = err
	if err != nil {
		return moxierun.Clone(SRVResource{}), &nestedError{moxierun.Lit("Weight"), err}
	}
	port, off, err := unpackUint16(msg, off)
	_ = port
	_ = off
	_ = err
	if err != nil {
		return moxierun.Clone(SRVResource{}), &nestedError{moxierun.Lit("Port"), err}
	}
	var target Name
	_ = target
	if _, upErr := target.unpack(msg, off); upErr != nil {
		return moxierun.Clone(SRVResource{}), &nestedError{moxierun.Lit("Target"), upErr}
	}
	return moxierun.Clone(SRVResource{priority, weight, port, target}), nil
}

type AResource struct {
	A []byte
}

func NewAResource(addr []byte) (r AResource, err error) {
	if int32(len(addr)) != 4 {
		return moxierun.Clone(AResource{}), errors.New(moxierun.Lit("dnsmessage: AResource needs 4 address bytes"))
	}
	r.A = make([]byte, 4)
	copy(r.A, addr)
	return moxierun.Clone(r), nil
}

func newAResource() (r AResource) {
	r.A = make([]byte, 4)
	return r
}

func (r *AResource) realType() (out Type) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*AResource).realType called on nil"))
	}
	return TypeA
}

func (r *AResource) pack(msg []byte, compression map[string]uint16, compressionOff int32) (out []byte, res error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*AResource).pack called on nil"))
	}
	return []byte(packBytes(msg, r.A)), nil
}

func (r *AResource) GoString() (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*AResource).GoString called on nil"))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(moxierun.Concat(moxierun.Lit("dnsmessage.AResource{"), moxierun.Lit("A: []byte{"))), []byte(printByteSlice(r.A)), moxierun.Lit("}}")}))
}

func unpackAResource(msg []byte, off int32) (out AResource, res error) {
	r := newAResource()
	_ = r
	if _, err := unpackBytes(msg, off, r.A); err != nil {
		return moxierun.Clone(AResource{}), err
	}
	return moxierun.Clone(r), nil
}

type AAAAResource struct {
	AAAA []byte
}

func NewAAAAResource(addr []byte) (r AAAAResource, err error) {
	if int32(len(addr)) != 16 {
		return moxierun.Clone(AAAAResource{}), errors.New(moxierun.Lit("dnsmessage: AAAAResource needs 16 address bytes"))
	}
	r.AAAA = make([]byte, 16)
	copy(r.AAAA, addr)
	return moxierun.Clone(r), nil
}

func newAAAAResource() (r AAAAResource) {
	r.AAAA = make([]byte, 16)
	return r
}

func (r *AAAAResource) realType() (out Type) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*AAAAResource).realType called on nil"))
	}
	return TypeAAAA
}

func (r *AAAAResource) GoString() (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*AAAAResource).GoString called on nil"))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(moxierun.Concat(moxierun.Lit("dnsmessage.AAAAResource{"), moxierun.Lit("AAAA: []byte{"))), []byte(printByteSlice(r.AAAA)), moxierun.Lit("}}")}))
}

func (r *AAAAResource) pack(msg []byte, compression map[string]uint16, compressionOff int32) (out []byte, res error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*AAAAResource).pack called on nil"))
	}
	return []byte(packBytes(msg, r.AAAA)), nil
}

func unpackAAAAResource(msg []byte, off int32) (out AAAAResource, res error) {
	r := newAAAAResource()
	_ = r
	if _, err := unpackBytes(msg, off, r.AAAA); err != nil {
		return moxierun.Clone(AAAAResource{}), err
	}
	return moxierun.Clone(r), nil
}

type OPTResource struct {
	Options []Option
}

type Option struct {
	Code uint16
	Data []byte
}

func (o *Option) GoString() (out []byte) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*Option).GoString called on nil"))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(moxierun.Concat(moxierun.Lit("dnsmessage.Option{"), moxierun.Lit("Code: "))), []byte(printUint16(o.Code)), moxierun.Lit(", "), moxierun.Lit("Data: []byte{"), []byte(printByteSlice(o.Data)), moxierun.Lit("}}")}))
}

func (r *OPTResource) realType() (out Type) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*OPTResource).realType called on nil"))
	}
	return TypeOPT
}

func (r *OPTResource) pack(msg []byte, compression map[string]uint16, compressionOff int32) (out []byte, res error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*OPTResource).pack called on nil"))
	}
	for _, opt := range r.Options {
		_ = opt
		msg = packUint16(msg, opt.Code)
		l := uint16(int32(len(opt.Data)))
		_ = l
		msg = packUint16(msg, l)
		msg = packBytes(msg, opt.Data)
	}
	return []byte(msg), nil
}

func (r *OPTResource) GoString() (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*OPTResource).GoString called on nil"))
	}
	s := moxierun.Lit("dnsmessage.OPTResource{Options: []dnsmessage.Option{")
	_ = s
	if int32(len(r.Options)) == 0 {
		return []byte(moxierun.Concat([]byte(s), moxierun.Lit("}}")))
	}
	s = moxierun.Concat([]byte(s), []byte(r.Options[0].GoString()))
	for _, o := range moxierun.Reslice(r.Options, int32(1), int32(len(r.Options))) {
		_ = o
		s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(", "), []byte(o.GoString())})
	}
	return []byte(moxierun.Concat([]byte(s), moxierun.Lit("}}")))
}

func unpackOPTResource(msg []byte, off int32, length uint16) (out OPTResource, res error) {
	var opts []Option
	_ = opts
	for oldOff := off; off < oldOff+int32(length); {
		var err error
		_ = err
		var o Option
		_ = o
		o.Code, off, err = unpackUint16(msg, off)
		if err != nil {
			return moxierun.Clone(OPTResource{}), &nestedError{moxierun.Lit("Code"), err}
		}
		var l uint16
		_ = l
		l, off, err = unpackUint16(msg, off)
		if err != nil {
			return moxierun.Clone(OPTResource{}), &nestedError{moxierun.Lit("Data"), err}
		}
		o.Data = make([]byte, l)
		if mxutil.CopyFrom(o.Data, msg, off) != int32(l) {
			return moxierun.Clone(OPTResource{}), &nestedError{moxierun.Lit("Data"), errCalcLen}
		}
		off += int32(l)
		opts = moxierun.Push(opts, o)
	}
	return moxierun.Clone(OPTResource{opts}), nil
}

type UnknownResource struct {
	Type Type
	Data []byte
}

func (r *UnknownResource) realType() (out Type) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*UnknownResource).realType called on nil"))
	}
	return r.Type
}

func (r *UnknownResource) pack(msg []byte, compression map[string]uint16, compressionOff int32) (out []byte, res error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*UnknownResource).pack called on nil"))
	}
	return []byte(packBytes(msg, r.Data)), nil
}

func (r *UnknownResource) GoString() (out []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dnsmessage.(*UnknownResource).GoString called on nil"))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(moxierun.Concat(moxierun.Lit("dnsmessage.UnknownResource{"), moxierun.Lit("Type: "))), []byte(r.Type.GoString()), moxierun.Lit(", "), moxierun.Lit("Data: []byte{"), []byte(printByteSlice(r.Data)), moxierun.Lit("}}")}))
}

func unpackUnknownResource(recordType Type, msg []byte, off int32, length uint16) (out UnknownResource, res error) {
	parsed := UnknownResource{Type: recordType, Data: make([]byte, length)}
	_ = parsed
	if _, err := unpackBytes(msg, off, parsed.Data); err != nil {
		return moxierun.Clone(UnknownResource{}), err
	}
	return moxierun.Clone(parsed), nil
}

var ErrNotStarted error

var ErrSectionDone error

var errBaseLen error

var errCalcLen error

var errInvalidName error

var errInvalidPtr error

var errNameTooLong error

var errNilResouceBody error

var errNonCanonicalName error

var errResTooLong error

var errReserved error

var errResourceLen error

var errSegTooLong error

var errStringTooLong error

var errTooManyAdditionals error

var errTooManyAnswers error

var errTooManyAuthorities error

var errTooManyPtr error

var errTooManyQuestions error

var errZeroSegLen error

func init() {
	ErrNotStarted = errors.New(moxierun.Lit("parsing/packing of this type isn't available yet"))
	ErrSectionDone = errors.New(moxierun.Lit("parsing/packing of this section has completed"))
	errBaseLen = errors.New(moxierun.Lit("insufficient data for base length type"))
	errCalcLen = errors.New(moxierun.Lit("insufficient data for calculated length type"))
	errReserved = errors.New(moxierun.Lit("segment prefix is reserved"))
	errTooManyPtr = errors.New(moxierun.Lit("too many pointers (>10)"))
	errInvalidPtr = errors.New(moxierun.Lit("invalid pointer"))
	errInvalidName = errors.New(moxierun.Lit("invalid dns name"))
	errNilResouceBody = errors.New(moxierun.Lit("nil resource body"))
	errResourceLen = errors.New(moxierun.Lit("insufficient data for resource body length"))
	errSegTooLong = errors.New(moxierun.Lit("segment length too long"))
	errNameTooLong = errors.New(moxierun.Lit("name too long"))
	errZeroSegLen = errors.New(moxierun.Lit("zero length segment"))
	errResTooLong = errors.New(moxierun.Lit("resource length too long"))
	errTooManyQuestions = errors.New(moxierun.Lit("too many Questions to pack (>65535)"))
	errTooManyAnswers = errors.New(moxierun.Lit("too many Answers to pack (>65535)"))
	errTooManyAuthorities = errors.New(moxierun.Lit("too many Authorities to pack (>65535)"))
	errTooManyAdditionals = errors.New(moxierun.Lit("too many Additionals to pack (>65535)"))
	errNonCanonicalName = errors.New(moxierun.Lit("name is not in canonical format (it must end with a .)"))
	errStringTooLong = errors.New(moxierun.Lit("character string exceeds maximum length (255)"))
}

//mxtogo:generated stringer
func (v Header) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Message) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v header) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Resource) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Parser) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Builder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ResourceHeader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Question) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v CNAMEResource) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v MXResource) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v NSResource) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v PTRResource) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SOAResource) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v TXTResource) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SRVResource) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v AResource) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v AAAAResource) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v OPTResource) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Option) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v UnknownResource) String() string {
	return string(moxierun.Render(v))
}

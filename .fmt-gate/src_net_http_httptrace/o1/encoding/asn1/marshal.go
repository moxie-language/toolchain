package asn1

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/math/big"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/slices"
	"moxieout/time"
	"moxieout/unicode/utf8"
	"unsafe"
)

func _byte00Encoder() (e encoder) { return &byteEncoder{v: 0x00} }

func _byteFFEncoder() (e encoder) { return &byteEncoder{v: 0xff} }

type encoder interface {
	Len() int32
	Encode(dst []byte, off int32)
}

type byteEncoder struct {
	v byte
}

func (c *byteEncoder) Len() (n int32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*byteEncoder).Len called on nil"))
	}
	return 1
}

func (c *byteEncoder) Encode(dst []byte, off int32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*byteEncoder).Encode called on nil"))
	}
	dst[off] = c.v
}

type bytesEncoder struct {
	b []byte
}

func (e *bytesEncoder) Len() (n int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*bytesEncoder).Len called on nil"))
	}
	return int32(len(e.b))
}

func (e *bytesEncoder) Encode(dst []byte, off int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*bytesEncoder).Encode called on nil"))
	}
	if mxutil.CopyAt(dst, off, e.b) != int32(len(e.b)) {
		moxierun.Fatal(moxierun.Lit("internal error"))
	}
}

type stringEncoder struct {
	s []byte
}

func (e *stringEncoder) Len() (n int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*stringEncoder).Len called on nil"))
	}
	return int32(len(e.s))
}

func (e *stringEncoder) Encode(dst []byte, off int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*stringEncoder).Encode called on nil"))
	}
	if mxutil.CopyAt(dst, off, e.s) != int32(len(e.s)) {
		moxierun.Fatal(moxierun.Lit("internal error"))
	}
}

type multiEncoder struct {
	m []encoder
}

func (e *multiEncoder) Len() (size int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*multiEncoder).Len called on nil"))
	}
	for _, x := range e.m {
		_ = x
		size += x.Len()
	}
	return size
}

func (e *multiEncoder) Encode(dst []byte, off int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*multiEncoder).Encode called on nil"))
	}
	for _, x := range e.m {
		_ = x
		x.Encode(dst, off)
		off += x.Len()
	}
}

type setEncoder struct {
	s []encoder
}

func (e *setEncoder) Len() (size int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*setEncoder).Len called on nil"))
	}
	for _, x := range e.s {
		_ = x
		size += x.Len()
	}
	return size
}

func (e *setEncoder) Encode(dst []byte, off0 int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*setEncoder).Encode called on nil"))
	}

	l := make([][]byte, int32(len(e.s)))
	_ = l
	for __moxie_i, x := range e.s {
		_ = __moxie_i
		_ = x
		var i int32 = int32(__moxie_i)
		_ = i
		l[i] = make([]byte, x.Len())
		x.Encode(l[i], 0)
	}

	slices.SortFunc(l, bytes.Compare)
	off := off0
	_ = off
	for _, b := range l {
		_ = b
		mxutil.CopyAt(dst, off, b)
		off += int32(len(b))
	}
}

func newBytesEncoder(b []byte) (e *bytesEncoder) { return &bytesEncoder{b: b} }

func newStringEncoder(s []byte) (e *stringEncoder) {
	return &stringEncoder{s: s}
}

func newMultiEncoder(m []encoder) (e *multiEncoder) {
	return &multiEncoder{m: m}
}

func newSetEncoder(m []encoder) (e *setEncoder) { return &setEncoder{s: m} }

type taggedEncoder struct {
	tag  encoder
	body encoder
}

func (t *taggedEncoder) Len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*taggedEncoder).Len called on nil"))
	}
	return t.tag.Len() + t.body.Len()
}

func (t *taggedEncoder) Encode(dst []byte, off int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*taggedEncoder).Encode called on nil"))
	}
	t.tag.Encode(dst, off)
	t.body.Encode(dst, off+t.tag.Len())
}

type int64Encoder struct {
	v int64
}

func (e *int64Encoder) Len() (n int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*int64Encoder).Len called on nil"))
	}
	v := e.v
	_ = v
	n = 1
	for v > 127 {
		n++
		v >>= 8
	}
	for v < -128 {
		n++
		v >>= 8
	}
	return n
}

func (e *int64Encoder) Encode(dst []byte, off int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*int64Encoder).Encode called on nil"))
	}
	n := e.Len()
	_ = n
	for j := int32(0); j < n; j++ {
		dst[off+j] = byte(e.v >> uint32((n-1-j)*8))
	}
}

func newInt64Encoder(v int64) (e *int64Encoder) { return &int64Encoder{v: v} }

func base128IntLength(n int64) (out int32) {
	if n == 0 {
		return 1
	}
	var l int32 = 0
	_ = l
	for i := n; i > 0; i >>= 7 {
		l++
	}
	return l
}

func appendBase128Int(dst []byte, n int64) (out []byte) {
	l := base128IntLength(n)
	_ = l
	for i := l - 1; i >= 0; i-- {
		o := byte(n >> uint32(i*7))
		_ = o
		o &= 0x7f
		if i != 0 {
			o |= 0x80
		}
		dst = moxierun.Push(dst, o)
	}
	return []byte(dst)
}

func makeBigInt(n *big.Int) (e encoder, derr error) {
	if n == nil {
		return nil, &StructuralError{moxierun.Lit("empty integer")}
	}
	if n.Sign() < 0 {

		nMinus1 := func() *big.Int {
			__moxie_recv := (&big.Int{})
			_ = __moxie_recv
			return __moxie_recv.Neg(n)
		}()
		_ = nMinus1
		nMinus1.Sub(nMinus1, big.NewInt(1))
		der := nMinus1.Bytes()
		_ = der
		for __moxie_i := range der {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			der[i] ^= 0xff
		}
		if int32(len(der)) == 0 || der[0]&0x80 == 0 {
			return newMultiEncoder([]encoder{_byteFFEncoder(), newBytesEncoder(der)}), nil
		}
		return newBytesEncoder(der), nil
	} else if n.Sign() == 0 {

		return moxierun.Clone(_byte00Encoder()), nil
	} else {
		der := n.Bytes()
		_ = der
		if int32(len(der)) > 0 && der[0]&0x80 != 0 {

			return newMultiEncoder([]encoder{_byte00Encoder(), newBytesEncoder(der)}), nil
		}
		return newBytesEncoder(der), nil
	}
	panic("moxie: unreachable")
}

func appendLength(dst []byte, i int32) (out []byte) {
	n := lengthLength(i)
	_ = n
	for ; n > 0; n-- {
		dst = moxierun.Push(dst, byte(i>>uint32((n-1)*8)))
	}
	return []byte(dst)
}

func lengthLength(i int32) (numBytes int32) {
	numBytes = 1
	for i > 255 {
		numBytes++
		i >>= 8
	}
	return
}

func appendTagAndLength(dst []byte, t tagAndLength) (out []byte) {
	b := uint8(t.class) << 6
	_ = b
	if t.isCompound {
		b |= 0x20
	}
	if t.tag >= 31 {
		b |= 0x1f
		dst = moxierun.Push(dst, b)
		dst = appendBase128Int(dst, int64(t.tag))
	} else {
		b |= uint8(t.tag)
		dst = moxierun.Push(dst, b)
	}
	if t.length >= 128 {
		l := lengthLength(t.length)
		_ = l
		dst = moxierun.Push(dst, 0x80|byte(l))
		dst = appendLength(dst, t.length)
	} else {
		dst = moxierun.Push(dst, byte(t.length))
	}
	return []byte(dst)
}

type bitStringEncoder struct {
	b BitString
}

func (e *bitStringEncoder) Len() (n int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*bitStringEncoder).Len called on nil"))
	}
	return int32(len(e.b.Bytes)) + 1
}

func (e *bitStringEncoder) Encode(dst []byte, off int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*bitStringEncoder).Encode called on nil"))
	}
	dst[off] = byte((8 - e.b.BitLength%8) % 8)
	if mxutil.CopyAt(dst, off+1, e.b.Bytes) != int32(len(e.b.Bytes)) {
		moxierun.Fatal(moxierun.Lit("internal error"))
	}
}

func newBitStringEncoder(b BitString) (e *bitStringEncoder) {
	return &bitStringEncoder{b: b}
}

type oidEncoder struct {
	oid []int32
}

func (e *oidEncoder) Len() (l int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*oidEncoder).Len called on nil"))
	}
	l = base128IntLength(int64(e.oid[0]*40 + e.oid[1]))
	for i := int32(2); i < int32(len(e.oid)); i++ {
		l += base128IntLength(int64(e.oid[i]))
	}
	return l
}

func writeBase128Int(dst []byte, off int32, n int64) (next int32) {
	l := base128IntLength(n)
	_ = l
	for i := l - 1; i >= 0; i-- {
		o := byte(n >> uint32(i*7))
		_ = o
		o &= 0x7f
		if i != 0 {
			o |= 0x80
		}
		dst[off] = o
		off++
	}
	return off
}

func (e *oidEncoder) Encode(dst []byte, off0 int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*oidEncoder).Encode called on nil"))
	}
	off := writeBase128Int(dst, off0, int64(e.oid[0]*40+e.oid[1]))
	_ = off
	for i := int32(2); i < int32(len(e.oid)); i++ {
		off = writeBase128Int(dst, off, int64(e.oid[i]))
	}
}

func newOidEncoder(oid []int32) (e *oidEncoder) { return &oidEncoder{oid: oid} }

func makeObjectIdentifier(oid ObjectIdentifier) (e encoder, err error) {
	if int32(len(oid)) < 2 || oid[0] > 2 || (oid[0] < 2 && oid[1] >= 40) {
		return nil, &StructuralError{moxierun.Lit("invalid object identifier")}
	}
	return newOidEncoder(oid), nil
}

func makePrintableString(s []byte) (e encoder, err error) {
	for i := int32(0); i < int32(len(s)); i++ {

		if !isPrintable(s[i], allowAsterisk, rejectAmpersand) {
			return nil, &StructuralError{moxierun.Lit("PrintableString contains invalid character")}
		}
	}
	return newStringEncoder(s), nil
}

func makeIA5String(s []byte) (e encoder, err error) {
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] > 127 {
			return nil, &StructuralError{moxierun.Lit("IA5String contains invalid character")}
		}
	}
	return newStringEncoder(s), nil
}

func makeNumericString(s []byte) (e encoder, err error) {
	for i := int32(0); i < int32(len(s)); i++ {
		if !isNumeric(s[i]) {
			return nil, &StructuralError{moxierun.Lit("NumericString contains invalid character")}
		}
	}
	return newStringEncoder(s), nil
}

func makeUTF8String(s []byte) (e encoder) { return newStringEncoder(s) }

func appendTwoDigits(dst []byte, v int32) (out []byte) {
	return []byte(moxierun.Push(dst, byte('0'+(v/10)%10), byte('0'+v%10)))
}

func appendFourDigits(dst []byte, v int32) (out []byte) {
	return []byte(moxierun.Push(dst, byte('0'+(v/1000)%10), byte('0'+(v/100)%10), byte('0'+(v/10)%10), byte('0'+v%10)))
}

func outsideUTCRange(t time.Time) (ok bool) {
	year := t.Year()
	_ = year
	return year < 1950 || year >= 2050
}

func makeUTCTime(t time.Time) (e encoder, err error) {
	dst := make([]byte, 0, 18)
	_ = dst
	dst, err = appendUTCTime(dst, t)
	if err != nil {
		return nil, err
	}
	return newBytesEncoder(dst), nil
}

func makeGeneralizedTime(t time.Time) (e encoder, err error) {
	dst := make([]byte, 0, 20)
	_ = dst
	dst, err = appendGeneralizedTime(dst, t)
	if err != nil {
		return nil, err
	}
	return newBytesEncoder(dst), nil
}

func appendUTCTime(dst []byte, t time.Time) (ret []byte, err error) {
	year := t.Year()
	_ = year
	switch {
	case 1950 <= year && year < 2000:
		dst = appendTwoDigits(dst, year-1900)
	case 2000 <= year && year < 2050:
		dst = appendTwoDigits(dst, year-2000)
	default:
		return nil, &StructuralError{moxierun.Lit("cannot represent time as UTCTime")}
	}
	return []byte(appendTimeCommon(dst, t)), nil
}

func appendGeneralizedTime(dst []byte, t time.Time) (ret []byte, err error) {
	year := t.Year()
	_ = year
	if year < 0 || year > 9999 {
		return nil, &StructuralError{moxierun.Lit("cannot represent time as GeneralizedTime")}
	}
	dst = appendFourDigits(dst, year)
	return []byte(appendTimeCommon(dst, t)), nil
}

func appendTimeCommon(dst []byte, t time.Time) (out []byte) {
	_, month, day := t.Date()
	_ = month
	_ = day
	dst = appendTwoDigits(dst, int32(month))
	dst = appendTwoDigits(dst, day)
	hour, minute, sec := t.Clock()
	_ = hour
	_ = minute
	_ = sec
	dst = appendTwoDigits(dst, hour)
	dst = appendTwoDigits(dst, minute)
	dst = appendTwoDigits(dst, sec)
	_, offset := t.Zone()
	_ = offset
	switch {
	case offset/60 == 0:
		return []byte(moxierun.Push(dst, 'Z'))
	case offset > 0:
		dst = moxierun.Push(dst, '+')
	case offset < 0:
		dst = moxierun.Push(dst, '-')
	}
	offsetMinutes := offset / 60
	_ = offsetMinutes
	if offsetMinutes < 0 {
		offsetMinutes = -offsetMinutes
	}
	dst = appendTwoDigits(dst, offsetMinutes/60)
	dst = appendTwoDigits(dst, offsetMinutes%60)
	return []byte(dst)
}

func stripTagAndLength(in []byte) (out []byte) {
	_, offset, err := parseTagAndLength(in, 0)
	_ = offset
	_ = err
	if err != nil {
		return []byte(in)
	}
	return []byte(moxierun.Reslice(in, int32(offset), int32(len(in))))
}

func makeBody(typ *_rawType, ptr unsafe.Pointer, params fieldParameters) (e encoder, err error) {

	if typ == _flagTC() {
		return newBytesEncoder(nil), nil
	}
	if typ == _timeTC() {
		t := *(*time.Time)(ptr)
		_ = t
		if params.timeType == TagGeneralizedTime || outsideUTCRange(t) {
			return makeGeneralizedTime(t)
		}
		return makeUTCTime(t)
	}
	if typ == _bitStringTC() {
		return newBitStringEncoder(*(*BitString)(ptr)), nil
	}
	if typ == _objectIdentifierTC() {
		return makeObjectIdentifier(*(*ObjectIdentifier)(ptr))
	}
	if typ == _bigIntPtrTC() {
		return makeBigInt(*(**big.Int)(ptr))
	}

	switch typ.kind() {
	case akBool:
		if *(*bool)(ptr) {
			return moxierun.Clone(_byteFFEncoder()), nil
		}
		return moxierun.Clone(_byte00Encoder()), nil
	case akInt, akInt8, akInt16, akInt32, akInt64:
		var intVal int64
		switch typ.size() {
		case 1:
			intVal = int64(*(*int8)(ptr))
		case 2:
			intVal = int64(*(*int16)(ptr))
		case 4:
			intVal = int64(*(*int32)(ptr))
		default:
			intVal = *(*int64)(ptr)
		}
		return newInt64Encoder(intVal), nil
	case akStruct:
		for i := int32(0); i < typ.numField(); i++ {
			if !typ.fieldExported(i) {
				return nil, &StructuralError{moxierun.Lit("struct contains unexported fields")}
			}
		}
		var startingField int32 = 0
		n := typ.numField()
		if n == 0 {
			return newBytesEncoder(nil), nil
		}
		if typ.fieldType(0) == _rawContentsTC() {
			rc := *(*RawContent)(unsafe.Add(ptr, typ.fieldOffset(0)))
			_ = rc
			if int32(len(rc)) > 0 {
				return newBytesEncoder(stripTagAndLength(rc)), nil
			}
			startingField = 1
		}
		switch n1 := n - startingField; n1 {
		case 0:
			return newBytesEncoder(nil), nil
		case 1:
			ft := typ.fieldType(startingField)
			fp := unsafe.Add(ptr, typ.fieldOffset(startingField))
			tag := getASN1Tag(typ.fieldTag(startingField))
			return makeField(ft, fp, parseFieldParameters(tag))
		default:
			m := make([]encoder, n1)
			for i := int32(0); i < n1; i++ {
				var fi int32 = i + startingField
				_ = fi
				ft := typ.fieldType(fi)
				_ = ft
				fp := unsafe.Add(ptr, typ.fieldOffset(fi))
				_ = fp
				tag := getASN1Tag(typ.fieldTag(fi))
				_ = tag
				m[i], err = makeField(ft, fp, parseFieldParameters(tag))
				if err != nil {
					return nil, err
				}
			}
			return newMultiEncoder(m), nil
		}
	case akSlice:
		if func() aKind {
			__moxie_recv := typ.elem()
			_ = __moxie_recv
			return __moxie_recv.kind()
		}() == akUint8 {
			return newBytesEncoder(*(*[]byte)(ptr)), nil
		}
		hdr := (*_sliceHeader)(ptr)
		l := hdr.len
		elemType := typ.elem()
		var fp fieldParameters
		switch l {
		case 0:
			return newBytesEncoder(nil), nil
		case 1:
			return makeField(elemType, sliceIndex(ptr, elemType, 0), fp)
		default:
			m := make([]encoder, l)
			for i := int32(0); i < l; i++ {
				m[i], err = makeField(elemType, sliceIndex(ptr, elemType, i), fp)
				if err != nil {
					return nil, err
				}
			}
			if params.set {
				return newSetEncoder(m), nil
			}
			return newMultiEncoder(m), nil
		}
	case akBytes:
		s := *(*[]byte)(ptr)
		switch params.stringType {
		case TagIA5String:
			return makeIA5String(s)
		case TagPrintableString:
			return makePrintableString(s)
		case TagNumericString:
			return makeNumericString(s)
		case TagUTF8String:
			return moxierun.Clone(makeUTF8String(s)), nil
		default:

			return newBytesEncoder(s), nil
		}
	}
	return nil, &StructuralError{moxierun.Lit("unknown Go type")}
}

func isZeroValue(typ *_rawType, ptr unsafe.Pointer) (ok bool) {
	sz := typ.size()
	_ = sz
	for i := uintptr(0); i < sz; i++ {
		if *(*byte)(unsafe.Add(ptr, i)) != 0 {
			return false
		}
	}
	return true
}

func makeField(typ *_rawType, ptr unsafe.Pointer, params fieldParameters) (e encoder, err error) {
	if typ == nil || ptr == nil {
		return nil, fmt.Errorf(moxierun.Lit("asn1: cannot marshal nil value"))
	}

	if typ.kind() == akInterface {
		return nil, fmt.Errorf(moxierun.Lit("asn1: interface{} fields are not supported in Moxie"))
	}
	if typ.kind() == akSlice && (*_sliceHeader)(ptr).len == 0 && params.omitEmpty {
		return newBytesEncoder(nil), nil
	}
	if params.optional && params.hasDefault {
		k := typ.kind()
		_ = k
		if k == akInt || k == akInt8 || k == akInt16 || k == akInt32 || k == akInt64 {
			var current int64
			_ = current
			switch typ.size() {
			case 1:
				current = int64(*(*int8)(ptr))
			case 2:
				current = int64(*(*int16)(ptr))
			case 4:
				current = int64(*(*int32)(ptr))
			default:
				current = *(*int64)(ptr)
			}
			if current == params.defaultValue {
				return newBytesEncoder(nil), nil
			}
		}
	}
	if params.optional && !params.hasDefault {
		if isZeroValue(typ, ptr) {
			return newBytesEncoder(nil), nil
		}
	}
	if typ == _rawValueTC() {
		rv := *(*RawValue)(ptr)
		_ = rv
		if int32(len(rv.FullBytes)) != 0 {
			return newBytesEncoder(rv.FullBytes), nil
		}
		rt := &taggedEncoder{}
		_ = rt
		rt.tag = newBytesEncoder(appendTagAndLength(nil, tagAndLength{rv.Class, rv.Tag, int32(len(rv.Bytes)), rv.IsCompound}))
		rt.body = newBytesEncoder(rv.Bytes)
		return rt, nil
	}
	matchAny, tag, isCompound, ok := getUniversalType(typ)
	_ = matchAny
	_ = tag
	_ = isCompound
	_ = ok
	if !ok || matchAny {
		return nil, &StructuralError{fmt.Sprintf(moxierun.Lit("unknown Go type (kind %d)"), typ.kind())}
	}
	if params.timeType != 0 && tag != TagUTCTime {
		return nil, &StructuralError{moxierun.Lit("explicit time type given to non-time member")}
	}

	if typ.kind() == akBytes && (params.stringLike || params.stringType != 0) {
		tag = TagPrintableString
	}
	if params.stringType != 0 && tag != TagPrintableString {
		return nil, &StructuralError{moxierun.Lit("explicit string type given to non-string member")}
	}
	switch tag {
	case TagPrintableString:
		if params.stringType == 0 {
			s := *(*[]byte)(ptr)
			_ = s
			for _, r := range s {
				_ = r
				if r >= utf8.RuneSelf || !isPrintable(r, rejectAsterisk, rejectAmpersand) {
					if !utf8.Valid(s) {
						return nil, errors.New(moxierun.Lit("asn1: string not valid UTF-8"))
					}
					tag = TagUTF8String
					break
				}
			}
		} else {
			tag = params.stringType
		}
	case TagUTCTime:
		if params.timeType == TagGeneralizedTime || outsideUTCRange(*(*time.Time)(ptr)) {
			tag = TagGeneralizedTime
		}
	}
	if params.set {
		if tag != TagSequence {
			return nil, &StructuralError{moxierun.Lit("non sequence tagged as set")}
		}
		tag = TagSet
	}
	if tag == TagSet && !params.set {
		params.set = true
	}
	t := &taggedEncoder{}
	_ = t
	t.body, err = makeBody(typ, ptr, params)
	if err != nil {
		return nil, err
	}
	bodyLen := t.body.Len()
	_ = bodyLen
	var class int32 = ClassUniversal
	_ = class
	if params.hasTag {
		if params.application {
			class = ClassApplication
		} else if params.private {
			class = ClassPrivate
		} else {
			class = ClassContextSpecific
		}
		if params.explicit {
			t.tag = newBytesEncoder(appendTagAndLength(nil, tagAndLength{ClassUniversal, tag, bodyLen, isCompound}))
			tt := &taggedEncoder{}
			_ = tt
			tt.body = t
			tt.tag = newBytesEncoder(appendTagAndLength(nil, tagAndLength{class: class, tag: params.tag, length: bodyLen + t.tag.Len(), isCompound: true}))
			return tt, nil
		}

		tag = params.tag
	}
	t.tag = newBytesEncoder(appendTagAndLength(nil, tagAndLength{class, tag, bodyLen, isCompound}))
	return t, nil
}

func Marshal(typ unsafe.Pointer, data unsafe.Pointer) (out []byte, derr error) {
	return MarshalWithParams(typ, data, moxierun.Lit(""))
}

func MarshalWithParams(typ unsafe.Pointer, data unsafe.Pointer, params []byte) (out []byte, derr error) {
	tc := _rawTypeOf(typ)
	_ = tc
	if tc == nil || data == nil {
		return nil, fmt.Errorf(moxierun.Lit("asn1: cannot marshal nil value"))
	}
	e, err := makeField(tc, data, parseFieldParameters(params))
	_ = e
	_ = err
	if err != nil {
		return nil, err
	}
	b := make([]byte, e.Len())
	_ = b
	e.Encode(b, 0)
	return []byte(b), nil
}

//mxtogo:generated stringer
func (v byteEncoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v bytesEncoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v stringEncoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v multiEncoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v setEncoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v taggedEncoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v int64Encoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v bitStringEncoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v oidEncoder) String() string {
	return string(moxierun.Render(v))
}

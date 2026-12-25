package asn1

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/internal/saferio"
	"moxieout/math"
	"moxieout/math/big"
	"moxieout/moxierun"
	"moxieout/runtime"
	"moxieout/slices"
	"moxieout/strconv"
	"moxieout/time"
	"moxieout/unicode/utf16"
	"moxieout/unicode/utf8"
	"reflect"
	"unsafe"
)

type StructuralError struct {
	Msg []byte
}

func (e StructuralError) Error() (msg string) {
	return string(moxierun.Concat(moxierun.Lit("asn1: structure error: "), []byte(e.Msg)))
}

func (e StructuralError) String() (s string) { return string(e.Error()) }

type SyntaxError struct {
	Msg []byte
}

func (e SyntaxError) Error() (msg string) {
	return string(moxierun.Concat(moxierun.Lit("asn1: syntax error: "), []byte(e.Msg)))
}

func (e SyntaxError) String() (s string) { return string(e.Error()) }

func parseBool(der []byte) (ret bool, err error) {
	if int32(len(der)) != 1 {
		err = &SyntaxError{moxierun.Lit("invalid boolean")}
		return ret, err
	}

	switch der[0] {
	case 0:
		ret = false
	case 0xff:
		ret = true
	default:
		err = &SyntaxError{moxierun.Lit("invalid boolean")}
	}
	return ret, err
}

func checkInteger(der []byte) (derr error) {
	if int32(len(der)) == 0 {
		return &StructuralError{moxierun.Lit("empty integer")}
	}
	if int32(len(der)) == 1 {
		return nil
	}
	if (der[0] == 0 && der[1]&0x80 == 0) || (der[0] == 0xff && der[1]&0x80 == 0x80) {
		return &StructuralError{moxierun.Lit("integer not minimally-encoded")}
	}
	return nil
}

func parseInt64(der []byte) (ret int64, err error) {
	err = checkInteger(der)
	if err != nil {
		return ret, err
	}
	if int32(len(der)) > 8 {

		err = &StructuralError{moxierun.Lit("integer too large")}
		return ret, err
	}
	for bytesRead := int32(0); bytesRead < int32(len(der)); bytesRead++ {
		ret <<= 8
		ret |= int64(der[bytesRead])
	}

	ret <<= 64 - uint8(int32(len(der)))*8
	ret >>= 64 - uint8(int32(len(der)))*8
	return ret, err
}

func parseInt32(der []byte) (out int32, derr error) {
	if cerr := checkInteger(der); cerr != nil {
		return 0, cerr
	}
	ret64, err := parseInt64(der)
	_ = ret64
	_ = err
	if err != nil {
		return 0, err
	}
	if ret64 != int64(int32(ret64)) {
		return 0, &StructuralError{moxierun.Lit("integer too large")}
	}
	return int32(ret64), nil
}

func setBigInt(ret *big.Int, der []byte) (derr error) {
	if err := checkInteger(der); err != nil {
		return err
	}
	if int32(len(der)) > 0 && der[0]&0x80 == 0x80 {

		notBytes := make([]byte, int32(len(der)))
		_ = notBytes
		for __moxie_i := range notBytes {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			notBytes[i] = ^der[i]
		}
		ret.SetBytes(notBytes)
		ret.Add(ret, big.NewInt(1))
		ret.Neg(ret)
		return nil
	}
	ret.SetBytes(der)
	return nil
}

type BitString struct {
	Bytes     []byte
	BitLength int32
}

func (b *BitString) At(i int32) (out int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*BitString).At called on nil"))
	}
	if i < 0 || i >= b.BitLength {
		return 0
	}
	x := i / 8
	_ = x
	y := 7 - uint32(i%8)
	_ = y
	return int32(b.Bytes[x]>>y) & 1
}

func (b *BitString) RightAlign() (out []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: asn1.(*BitString).RightAlign called on nil"))
	}
	shift := uint32(8 - (b.BitLength % 8))
	_ = shift
	if shift == 8 || int32(len(b.Bytes)) == 0 {
		return []byte(b.Bytes)
	}
	a := make([]byte, int32(len(b.Bytes)))
	_ = a
	a[0] = b.Bytes[0] >> shift
	for i := int32(1); i < int32(len(b.Bytes)); i++ {
		a[i] = b.Bytes[i-1] << (8 - shift)
		a[i] |= b.Bytes[i] >> shift
	}
	return []byte(a)
}

func parseBitString(der []byte) (ret BitString, err error) {
	if int32(len(der)) == 0 {
		err = &SyntaxError{moxierun.Lit("zero length BIT STRING")}
		return ret, err
	}
	paddingBits := int32(der[0])
	_ = paddingBits
	if paddingBits > 7 || int32(len(der)) == 1 && paddingBits > 0 || der[int32(len(der))-1]&((1<<der[0])-1) != 0 {
		err = &SyntaxError{moxierun.Lit("invalid padding bits in BIT STRING")}
		return ret, err
	}
	ret.BitLength = (int32(len(der))-1)*8 - paddingBits
	ret.Bytes = moxierun.Reslice(der, int32(1), int32(len(der)))
	return ret, err
}

func NullRawValue() (v RawValue) { return RawValue{Tag: TagNull} }

func NullBytes() (out []byte) { return []byte([]byte{byte(TagNull), 0}) }

type ObjectIdentifier []int32

func (oi ObjectIdentifier) Equal(other ObjectIdentifier) (ok bool) {
	return slices.Equal(oi, other)
}

func (oi ObjectIdentifier) String() (out string) {
	var s bytes.Buffer
	_ = s
	s.Grow(32)
	buf := make([]byte, 0, 19)
	_ = buf
	for __moxie_i, v := range oi {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			s.WriteByte('.')
		}
		s.Write(strconv.AppendInt(buf, int64(v), 10))
	}
	return string(s.String())
}

func parseObjectIdentifier(der []byte) (s ObjectIdentifier, err error) {
	if int32(len(der)) == 0 {
		err = &SyntaxError{moxierun.Lit("zero length OBJECT IDENTIFIER")}
		return s, err
	}

	oid := make([]int32, int32(len(der))+1)
	_ = oid

	v, offset, err := parseBase128Int(der, 0)
	_ = v
	_ = offset
	_ = err
	if err != nil {
		return s, err
	}
	if v < 80 {
		oid[0] = v / 40
		oid[1] = v % 40
	} else {
		oid[0] = 2
		oid[1] = v - 80
	}
	var i int32 = 2
	_ = i
	for ; offset < int32(len(der)); i++ {
		v, offset, err = parseBase128Int(der, offset)
		if err != nil {
			return s, err
		}
		oid[i] = v
	}
	s = ObjectIdentifier(moxierun.Reslice(oid, int32(0), int32(i)))
	return s, err
}

type Enumerated int32

type Flag bool

func parseBase128Int(der []byte, initOffset int32) (ret int32, offset int32, err error) {
	offset = initOffset
	var ret64 int64
	_ = ret64
	for shifted := int32(0); offset < int32(len(der)); shifted++ {

		if shifted == 5 {
			err = &StructuralError{moxierun.Lit("base 128 integer too large")}
			return ret, offset, err
		}
		ret64 <<= 7
		b := der[offset]
		_ = b

		if shifted == 0 && b == 0x80 {
			err = &SyntaxError{moxierun.Lit("integer is not minimally encoded")}
			return ret, offset, err
		}
		ret64 |= int64(b & 0x7f)
		offset++
		if b&0x80 == 0 {
			ret = int32(ret64)

			if ret64 > int64(math.MaxInt32) {
				err = &StructuralError{moxierun.Lit("base 128 integer too large")}
			}
			return ret, offset, err
		}
	}
	err = &SyntaxError{moxierun.Lit("truncated base 128 integer")}
	return ret, offset, err
}

func parseUTCTime(der []byte) (ret time.Time, err error) {
	s := []byte(der)
	_ = s
	formatStr := moxierun.Lit("0601021504Z0700")
	_ = formatStr
	ret, err = time.Parse(formatStr, s)
	if err != nil {
		formatStr = moxierun.Lit("060102150405Z0700")
		ret, err = time.Parse(formatStr, s)
	}
	if err != nil {
		return ret, err
	}
	if serialized := ret.Format(formatStr); !moxierun.BytesEqual(serialized, s) {
		err = fmt.Errorf(moxierun.Lit("asn1: time did not serialize back to the original value and may be invalid: given %q, but serialized as %q"), s, serialized)
		return ret, err
	}
	if ret.Year() >= 2050 {

		ret = ret.AddDate(-100, 0, 0)
	}
	return ret, err
}

func parseGeneralizedTime(der []byte) (ret time.Time, err error) {
	var formatStr = moxierun.Lit("20060102150405.999999999Z0700")
	_ = formatStr
	s := []byte(der)
	_ = s
	if ret, err = time.Parse(formatStr, s); err != nil {
		return ret, err
	}
	if serialized := ret.Format(formatStr); !moxierun.BytesEqual(serialized, s) {
		err = fmt.Errorf(moxierun.Lit("asn1: time did not serialize back to the original value and may be invalid: given %q, but serialized as %q"), s, serialized)
	}
	return ret, err
}

func parseNumericString(der []byte) (ret []byte, err error) {
	for _, b := range der {
		_ = b
		if !isNumeric(b) {
			return moxierun.Lit(""), &SyntaxError{moxierun.Lit("NumericString contains invalid character")}
		}
	}
	return []byte([]byte(der)), nil
}

func isNumeric(b byte) (ok bool) { return '0' <= b && b <= '9' || b == ' ' }

func parsePrintableString(der []byte) (ret []byte, err error) {
	for _, b := range der {
		_ = b
		if !isPrintable(b, allowAsterisk, allowAmpersand) {
			err = &SyntaxError{moxierun.Lit("PrintableString contains invalid character")}
			return ret, err
		}
	}
	ret = []byte(der)
	return ret, err
}

type asteriskFlag bool

type ampersandFlag bool

var allowAsterisk asteriskFlag = true

var rejectAsterisk asteriskFlag = false

var allowAmpersand ampersandFlag = true

var rejectAmpersand ampersandFlag = false

func isPrintable(b byte, asterisk asteriskFlag, ampersand ampersandFlag) (ok bool) {
	return 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z' || '0' <= b && b <= '9' || '\'' <= b && b <= ')' || '+' <= b && b <= '/' || b == ' ' || b == ':' || b == '=' || b == '?' || (bool(asterisk) && b == '*') || (bool(ampersand) && b == '&')

}

func parseIA5String(der []byte) (ret []byte, err error) {
	for _, b := range der {
		_ = b
		if b >= utf8.RuneSelf {
			err = &SyntaxError{moxierun.Lit("IA5String contains invalid character")}
			return ret, err
		}
	}
	ret = []byte(der)
	return ret, err
}

func parseT61String(der []byte) (ret []byte, err error) {

	buf := make([]byte, 0, int32(len(der)))
	_ = buf
	for _, v := range der {
		_ = v

		buf = utf8.AppendRune(buf, rune(v))
	}
	return []byte([]byte(buf)), nil
}

func parseUTF8String(der []byte) (ret []byte, err error) {
	if !utf8.Valid(der) {
		return moxierun.Lit(""), errors.New(moxierun.Lit("asn1: invalid UTF-8 string"))
	}
	return []byte([]byte(der)), nil
}

func parseBMPString(bmpString []byte) (out []byte, rerr error) {

	if int32(len(bmpString))%2 != 0 {
		return moxierun.Lit(""), errors.New(moxierun.Lit("invalid BMPString"))
	}

	if l := int32(int32(len(bmpString))); l >= 2 && bmpString[l-1] == 0 && bmpString[l-2] == 0 {
		bmpString = moxierun.Resize(bmpString, l-2)
	}
	s := make([]uint16, 0, int32(len(bmpString))/2)
	_ = s
	for int32(len(bmpString)) > 0 {
		point := uint16(bmpString[0])<<8 + uint16(bmpString[1])
		_ = point

		if point == 0xfffe || point == 0xffff || (point >= 0xfdd0 && point <= 0xfdef) || (point >= 0xd800 && point <= 0xdfff) {
			return moxierun.Lit(""), errors.New(moxierun.Lit("invalid BMPString"))
		}
		s = moxierun.Push(s, point)
		bmpString = moxierun.Reslice(bmpString, int32(2), int32(len(bmpString)))
	}
	runes := utf16.Decode(s)
	_ = runes
	buf := make([]byte, 0, int32(len(runes))*3)
	_ = buf
	tmp := make([]byte, 4)
	_ = tmp
	for _, r := range runes {
		_ = r
		n := utf8.EncodeRuneAt(tmp, 0, r)
		_ = n
		buf = moxierun.Push(buf, moxierun.Reslice(tmp, int32(0), int32(n))...)
	}
	return []byte(buf), nil
}

type RawValue struct {
	Class      int32
	Tag        int32
	IsCompound bool
	Bytes      []byte
	FullBytes  []byte
}

type RawContent []byte

func parseTagAndLength(der []byte, initOffset int32) (ret tagAndLength, offset int32, err error) {
	offset = initOffset

	if offset >= int32(len(der)) {
		err = errors.New(moxierun.Lit("asn1: internal error in parseTagAndLength"))
		return ret, offset, err
	}
	b := der[offset]
	_ = b
	offset++
	ret.class = int32(b >> 6)
	ret.isCompound = b&0x20 == 0x20
	ret.tag = int32(b & 0x1f)

	if ret.tag == 0x1f {
		ret.tag, offset, err = parseBase128Int(der, offset)
		if err != nil {
			return ret, offset, err
		}

		if ret.tag < 0x1f {
			err = &SyntaxError{moxierun.Lit("non-minimal tag")}
			return ret, offset, err
		}
	}
	if offset >= int32(len(der)) {
		err = &SyntaxError{moxierun.Lit("truncated tag or length")}
		return ret, offset, err
	}
	b = der[offset]
	offset++
	if b&0x80 == 0 {

		ret.length = int32(b & 0x7f)
	} else {

		numBytes := int32(b & 0x7f)
		_ = numBytes
		if numBytes == 0 {
			err = &SyntaxError{moxierun.Lit("indefinite length found (not DER)")}
			return ret, offset, err
		}
		ret.length = 0
		for i := int32(0); i < numBytes; i++ {
			if offset >= int32(len(der)) {
				err = &SyntaxError{moxierun.Lit("truncated tag or length")}
				return ret, offset, err
			}
			b = der[offset]
			offset++
			if ret.length >= 1<<23 {

				err = &StructuralError{moxierun.Lit("length too large")}
				return ret, offset, err
			}
			ret.length <<= 8
			ret.length |= int32(b)
			if ret.length == 0 {

				err = &StructuralError{moxierun.Lit("superfluous leading zeros in length")}
				return ret, offset, err
			}
		}

		if ret.length < 0x80 {
			err = &StructuralError{moxierun.Lit("non-minimal length")}
			return ret, offset, err
		}
	}
	return ret, offset, err
}

var pkDone int32 = 0

var pkStruct int32 = 1

var pkSeq int32 = 2

type parseFrame struct {
	typ   *_rawType
	ptr   unsafe.Pointer
	elem  *_rawType
	slice unsafe.Pointer
	inner []byte
	off   int32
	ret   int32
	index int32
	count int32
	kind  int32
}

func parseSeqSetup(a *runtime.Arena, fr *parseFrame, data []byte, elemType *_rawType) (err error) {
	matchAny, expectedTag, compoundType, ok := getUniversalType(elemType)
	_ = matchAny
	_ = expectedTag
	_ = compoundType
	_ = ok
	if !ok {
		err = &StructuralError{moxierun.Lit("unknown Go type for slice")}
		return
	}
	numElements := int32(0)
	_ = numElements
	off := int32(0)
	_ = off
	for off < int32(len(data)) {
		var t tagAndLength
		_ = t
		t, off, err = parseTagAndLength(data, off)
		if err != nil {
			return
		}
		switch t.tag {
		case TagIA5String, TagGeneralString, TagT61String, TagUTF8String, TagNumericString, TagBMPString, TagPrintableString:

			if elemType.kind() == akBytes {
				t.tag = TagOctetString
			} else {
				t.tag = TagPrintableString
			}
		case TagGeneralizedTime, TagUTCTime:
			t.tag = TagUTCTime
		}
		if !matchAny && (t.class != ClassUniversal || t.isCompound != compoundType || t.tag != expectedTag) {
			err = &StructuralError{moxierun.Lit("sequence tag mismatch")}
			return
		}
		if invalidLength(off, t.length, int32(len(data))) {
			err = &SyntaxError{moxierun.Lit("truncated sequence")}
			return
		}
		off += t.length
		numElements++
	}
	elemSize := uint64(elemType.size())
	_ = elemSize
	safeCap := saferio.SliceCapWithSize(elemSize, uint64(numElements))
	_ = safeCap
	if safeCap < 0 {
		err = &SyntaxError{fmt.Sprintf(moxierun.Lit("slice too big: %d elements of %d bytes"), numElements, elemSize)}
		return
	}
	fr.slice = makeSliceOf(a, elemType, numElements, safeCap)
	fr.elem = elemType
	fr.count = numElements
	fr.inner = data
	fr.off = 0
	fr.index = 0
	fr.kind = pkSeq
	return
}

func parseFrameInit(a *runtime.Arena, fr *parseFrame, typ *_rawType, ptr unsafe.Pointer, data []byte, initOffset int32, params fieldParameters) (err error) {
	offset := initOffset
	_ = offset
	fr.typ = typ
	fr.ptr = ptr
	fr.kind = pkDone
	fr.ret = initOffset
	if offset == int32(len(data)) {
		if !setDefaultValueUnsafe(typ, ptr, params) {
			err = &SyntaxError{moxierun.Lit("sequence truncated")}
		}
		return
	}

	if typ.kind() == akInterface {
		err = &StructuralError{moxierun.Lit("asn1: interface{} fields are not supported in Moxie")}
		return
	}
	var t tagAndLength
	_ = t
	t, offset, err = parseTagAndLength(data, offset)
	if err != nil {
		return
	}
	if params.explicit {
		var wantClass int32 = ClassContextSpecific
		_ = wantClass
		if params.application {
			wantClass = ClassApplication
		}
		if offset == int32(len(data)) {
			err = &StructuralError{moxierun.Lit("explicit tag has no child")}
			return
		}
		if t.class == wantClass && t.tag == params.tag && (t.length == 0 || t.isCompound) {
			if typ == _rawValueTC() {

			} else if t.length > 0 {
				t, offset, err = parseTagAndLength(data, offset)
				if err != nil {
					return
				}
			} else {
				if typ != _flagTC() {
					err = &StructuralError{moxierun.Lit("zero length explicit tag was not an asn1.Flag")}
					return
				}
				*(*Flag)(ptr) = true
				fr.ret = offset
				return
			}
		} else {
			ok := setDefaultValueUnsafe(typ, ptr, params)
			_ = ok
			if ok {
				offset = initOffset
			} else {
				err = &StructuralError{moxierun.Lit("explicitly tagged member didn't match")}
			}
			fr.ret = offset
			return
		}
	}
	matchAny, universalTag, compoundType, ok1 := getUniversalType(typ)
	_ = matchAny
	_ = universalTag
	_ = compoundType
	_ = ok1
	if !ok1 {
		err = &StructuralError{fmt.Sprintf(moxierun.Lit("unknown Go type (kind %d)"), typ.kind())}
		return
	}

	if universalTag == TagOctetString && typ.kind() == akBytes {
		if t.class == ClassUniversal {
			switch t.tag {
			case TagIA5String, TagGeneralString, TagT61String, TagUTF8String, TagNumericString, TagBMPString, TagPrintableString:
				universalTag = t.tag
			}
		} else if params.stringType != 0 {
			universalTag = params.stringType
		}
	}

	if universalTag == TagUTCTime {
		if t.class == ClassUniversal {
			if t.tag == TagGeneralizedTime {
				universalTag = t.tag
			}
		} else if params.timeType != 0 {
			universalTag = params.timeType
		}
	}
	if params.set {
		universalTag = TagSet
	}
	matchAnyClassAndTag := matchAny
	_ = matchAnyClassAndTag
	var expectedClass int32 = ClassUniversal
	_ = expectedClass
	expectedTag := universalTag
	_ = expectedTag
	if !params.explicit && params.hasTag {
		expectedClass = ClassContextSpecific
		expectedTag = params.tag
		matchAnyClassAndTag = false
	}
	if !params.explicit && params.application && params.hasTag {
		expectedClass = ClassApplication
		expectedTag = params.tag
		matchAnyClassAndTag = false
	}
	if !params.explicit && params.private && params.hasTag {
		expectedClass = ClassPrivate
		expectedTag = params.tag
		matchAnyClassAndTag = false
	}

	if !matchAnyClassAndTag && (t.class != expectedClass || t.tag != expectedTag) || (!matchAny && t.isCompound != compoundType) {
		ok := setDefaultValueUnsafe(typ, ptr, params)
		_ = ok
		if ok {
			offset = initOffset
		} else {
			err = &StructuralError{fmt.Sprintf(moxierun.Lit("tags don't match (%d vs %+v) %+v %s @%d"), expectedTag, t, params, typ.typeName(), offset)}
		}
		fr.ret = offset
		return
	}
	if invalidLength(offset, t.length, int32(len(data))) {
		err = &SyntaxError{moxierun.Lit("data truncated")}
		return
	}
	innerBytes := moxierun.Reslice(data, int32(offset), int32(offset+t.length))
	_ = innerBytes
	offset += t.length

	if typ == _rawValueTC() {
		*(*RawValue)(ptr) = RawValue{t.class, t.tag, t.isCompound, arenaBytes(a, innerBytes), arenaBytes(a, moxierun.Reslice(data, int32(initOffset), int32(offset)))}
		fr.ret = offset
		return
	}
	if typ == _objectIdentifierTC() {
		oid, e := parseObjectIdentifier(innerBytes)
		_ = oid
		_ = e
		if e != nil {
			err = e
			return
		}
		*(*ObjectIdentifier)(ptr) = arenaInts(a, oid)
		fr.ret = offset
		return
	}
	if typ == _bitStringTC() {
		bs, e := parseBitString(innerBytes)
		_ = bs
		_ = e
		if e != nil {
			err = e
			return
		}
		bs.Bytes = arenaBytes(a, bs.Bytes)
		*(*BitString)(ptr) = bs
		fr.ret = offset
		return
	}
	if typ == _timeTC() {
		var tv time.Time
		_ = tv
		var e error
		_ = e
		if universalTag == TagUTCTime {
			tv, e = parseUTCTime(innerBytes)
		} else {
			tv, e = parseGeneralizedTime(innerBytes)
		}
		if e != nil {
			err = e
			return
		}
		*(*time.Time)(ptr) = tv
		fr.ret = offset
		return
	}
	if typ == _enumeratedTC() {
		iv, e := parseInt32(innerBytes)
		_ = iv
		_ = e
		if e != nil {
			err = e
			return
		}
		*(*Enumerated)(ptr) = Enumerated(iv)
		fr.ret = offset
		return
	}
	if typ == _flagTC() {
		*(*Flag)(ptr) = true
		fr.ret = offset
		return
	}
	if typ == _bigIntPtrTC() {

		slot := (**big.Int)(ptr)
		_ = slot
		if *slot == nil {
			*slot = (*big.Int)(makeZero(a, _bigIntTC()))
		}

		bi := *slot
		_ = bi
		err = setBigInt(bi, innerBytes)
		(*slot) = bi
		fr.ret = offset
		return
	}

	switch typ.kind() {
	case akBool:
		bv, e := parseBool(innerBytes)
		if e == nil {
			*(*bool)(ptr) = bv
		}
		err = e
		fr.ret = offset
		return
	case akInt, akInt32, akInt64:
		if typ.size() == 4 {
			iv, e := parseInt32(innerBytes)
			_ = iv
			_ = e
			if e == nil {
				*(*int32)(ptr) = iv
			}
			err = e
		} else {
			iv, e := parseInt64(innerBytes)
			_ = iv
			_ = e
			if e == nil {
				*(*int64)(ptr) = iv
			}
			err = e
		}
		fr.ret = offset
		return
	case akStruct:
		for i := int32(0); i < typ.numField(); i++ {
			if !typ.fieldExported(i) {
				err = &StructuralError{moxierun.Lit("struct contains unexported fields")}
				return
			}
		}
		start := int32(0)
		if typ.numField() > 0 && typ.fieldType(0) == _rawContentsTC() {
			rc := RawContent(arenaBytes(a, moxierun.Reslice(data, int32(initOffset), int32(offset))))
			_ = rc
			*(*RawContent)(unsafe.Add(ptr, typ.fieldOffset(0))) = rc
			start = 1
		}
		fr.inner = innerBytes
		fr.off = 0
		fr.index = start
		fr.kind = pkStruct
		fr.ret = offset
		return
	case akSlice:
		if func() aKind {
			__moxie_recv := typ.elem()
			_ = __moxie_recv
			return __moxie_recv.kind()
		}() == akUint8 {
			*(*[]byte)(ptr) = arenaBytes(a, innerBytes)
			fr.ret = offset
			return
		}
		err = parseSeqSetup(a, fr, innerBytes, typ.elem())
		fr.ret = offset
		return
	case akBytes:
		var sv []byte
		switch universalTag {
		case TagOctetString:
			sv = innerBytes
		case TagPrintableString:
			sv, err = parsePrintableString(innerBytes)
		case TagNumericString:
			sv, err = parseNumericString(innerBytes)
		case TagIA5String:
			sv, err = parseIA5String(innerBytes)
		case TagT61String:
			sv, err = parseT61String(innerBytes)
		case TagUTF8String:
			sv, err = parseUTF8String(innerBytes)
		case TagGeneralString:
			sv, err = parseT61String(innerBytes)
		case TagBMPString:
			sv, err = parseBMPString(innerBytes)
		default:
			err = &SyntaxError{fmt.Sprintf(moxierun.Lit("internal error: unknown string type %d"), universalTag)}
		}
		if err == nil {
			*(*[]byte)(ptr) = arenaBytes(a, sv)
		}
		fr.ret = offset
		return
	}
	err = &StructuralError{moxierun.Concat(moxierun.Lit("unsupported: "), []byte(typ.typeName()))}
	fr.ret = offset
	return
}

func parseFieldUnsafe(a *runtime.Arena, typ *_rawType, ptr unsafe.Pointer, data []byte, initOffset int32, params fieldParameters) (offset int32, err error) {
	stack := make([]parseFrame, 8)
	_ = stack
	err = parseFrameInit(a, &stack[0], typ, ptr, data, initOffset, params)
	if err != nil {
		return 0, err
	}
	top := int32(0)
	_ = top
	for {
		f := &stack[top]
		_ = f
		if f.kind == pkDone {

			ret := f.ret
			_ = ret
			if top == 0 {
				return ret, nil
			}
			top--
			stack[top].off = ret
			continue
		}
		n := f.count
		_ = n
		if f.kind == pkStruct {
			n = f.typ.numField()
		}
		if f.index >= n {
			f.kind = pkDone
			continue
		}
		idx := f.index
		_ = idx
		f.index++
		var ft *_rawType
		_ = ft
		var fp unsafe.Pointer
		_ = fp
		var childParams fieldParameters
		_ = childParams
		if f.kind == pkStruct {
			ft = f.typ.fieldType(idx)
			fp = unsafe.Add(f.ptr, f.typ.fieldOffset(idx))
			childParams = parseFieldParameters(getASN1Tag(f.typ.fieldTag(idx)))
		} else {
			ft = f.elem
			fp = sliceIndex(f.slice, f.elem, idx)
			childParams = fieldParameters{}
		}
		inner := f.inner
		_ = inner
		cur := f.off
		_ = cur
		stack = moxierun.Push(stack, parseFrame{})
		top++
		err = parseFrameInit(a, &stack[top], ft, fp, inner, cur, childParams)
		if err != nil {
			return 0, err
		}
	}
	panic("moxie: unreachable")
}

func _bitStringTC() (t *_rawType) {
	return func() *_rawType {
		__moxie_recv := _rawTypeOf(moxierun.TypeDesc(reflect.TypeOf((*BitString)(nil))))
		_ = __moxie_recv
		return __moxie_recv.elem()
	}()
}

func _objectIdentifierTC() (t *_rawType) {
	return func() *_rawType {
		__moxie_recv := _rawTypeOf(moxierun.TypeDesc(reflect.TypeOf((*ObjectIdentifier)(nil))))
		_ = __moxie_recv
		return __moxie_recv.elem()
	}()
}

func _enumeratedTC() (t *_rawType) {
	return func() *_rawType {
		__moxie_recv := _rawTypeOf(moxierun.TypeDesc(reflect.TypeOf((*Enumerated)(nil))))
		_ = __moxie_recv
		return __moxie_recv.elem()
	}()
}

func _flagTC() (t *_rawType) {
	return func() *_rawType {
		__moxie_recv := _rawTypeOf(moxierun.TypeDesc(reflect.TypeOf((*Flag)(nil))))
		_ = __moxie_recv
		return __moxie_recv.elem()
	}()
}

func _timeTC() (t *_rawType) {
	return func() *_rawType {
		__moxie_recv := _rawTypeOf(moxierun.TypeDesc(reflect.TypeOf((*time.Time)(nil))))
		_ = __moxie_recv
		return __moxie_recv.elem()
	}()
}

func _rawValueTC() (t *_rawType) {
	return func() *_rawType {
		__moxie_recv := _rawTypeOf(moxierun.TypeDesc(reflect.TypeOf((*RawValue)(nil))))
		_ = __moxie_recv
		return __moxie_recv.elem()
	}()
}

func _rawContentsTC() (t *_rawType) {
	return func() *_rawType {
		__moxie_recv := _rawTypeOf(moxierun.TypeDesc(reflect.TypeOf((*RawContent)(nil))))
		_ = __moxie_recv
		return __moxie_recv.elem()
	}()
}

func _bigIntPtrTC() (t *_rawType) {
	return func() *_rawType {
		__moxie_recv := _rawTypeOf(moxierun.TypeDesc(reflect.TypeOf((**big.Int)(nil))))
		_ = __moxie_recv
		return __moxie_recv.elem()
	}()
}

func _bigIntTC() (t *_rawType) {
	return func() *_rawType {
		__moxie_recv := _rawTypeOf(moxierun.TypeDesc(reflect.TypeOf((*big.Int)(nil))))
		_ = __moxie_recv
		return __moxie_recv.elem()
	}()
}

func invalidLength(offset int32, length int32, sliceLength int32) (ok bool) {
	return offset+length < offset || offset+length > sliceLength
}

func getASN1Tag(tag []byte) (out []byte) {
	key := moxierun.Lit(`asn1:"`)
	_ = key
	i := bytes.Index(tag, key)
	_ = i
	if i < 0 {
		return nil
	}
	tag = moxierun.Reslice(tag, int32(i+int32(len(key))), int32(len(tag)))
	j := bytes.IndexByte(tag, '"')
	_ = j
	if j < 0 {
		return []byte(tag)
	}
	return []byte(moxierun.Reslice(tag, int32(0), int32(j)))
}

func setDefaultValueUnsafe(typ *_rawType, ptr unsafe.Pointer, params fieldParameters) (ok bool) {
	if !params.optional {
		return false
	}
	if !params.hasDefault {
		return true
	}
	switch typ.kind() {
	case akInt, akInt8, akInt16, akInt32, akInt64:
		switch typ.size() {
		case 1:
			*(*int8)(ptr) = int8(params.defaultValue)
		case 2:
			*(*int16)(ptr) = int16(params.defaultValue)
		case 4:
			*(*int32)(ptr) = int32(params.defaultValue)
		default:
			*(*int64)(ptr) = params.defaultValue
		}
	}
	return true
}

func Unmarshal(b []byte, typ unsafe.Pointer, data unsafe.Pointer) (rest []byte, err error) {
	return UnmarshalWithParams(b, typ, data, moxierun.Lit(""))
}

type invalidUnmarshalError struct {
	typeName []byte
	isNil    bool
	isNonPtr bool
}

func (e invalidUnmarshalError) Error() (msg string) {
	if e.isNil && int32(len(e.typeName)) == 0 {
		return string(moxierun.Lit("asn1: Unmarshal recipient value is nil"))
	}
	if e.isNonPtr {
		return string(moxierun.Concat(moxierun.Lit("asn1: Unmarshal recipient value is non-pointer "), []byte(e.typeName)))
	}
	return string(moxierun.Concat(moxierun.Lit("asn1: Unmarshal recipient value is nil "), []byte(e.typeName)))
}

func (e invalidUnmarshalError) String() (s string) { return string(e.Error()) }

func UnmarshalWithParams(b []byte, typ unsafe.Pointer, data unsafe.Pointer, params []byte) (rest []byte, err error) {
	elemType := _rawTypeOf(typ)
	_ = elemType
	if data == nil {
		name := moxierun.Lit("unknown")
		_ = name
		if elemType != nil {
			if n := elemType.typeName(); int32(len(n)) > 0 {
				name = n
			}
		}
		return nil, &invalidUnmarshalError{typeName: name, isNil: true}
	}

	offset := int32(0)
	_ = offset
	own := runtime.ArenaOwning(uintptr(data))
	_ = own
	if own == nil {
		own = runtime.CurrentArena()
	}
	offset, err = parseFieldUnsafe(own, elemType, data, b, 0, parseFieldParameters(params))
	if err != nil {
		return nil, err
	}
	return []byte(moxierun.Reslice(b, int32(offset), int32(len(b)))), nil
}

//mxtogo:generated stringer
func (v BitString) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v RawValue) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v parseFrame) String() string {
	return string(moxierun.Render(v))
}

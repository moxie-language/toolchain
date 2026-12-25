package cryptobyte

import (
	encoding_asn1 "moxieout/encoding/asn1"
	"moxieout/fmt"
	"moxieout/math/big"
	"moxieout/moxierun"
	"moxieout/runtime"
	"moxieout/time"
	"reflect"
	"unsafe"

	"moxieout/x/crypto/cryptobyte/asn1"
)

func (b *Builder) AddASN1Int64(v int64) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddASN1Int64 called on nil"))
	}
	b.addASN1Signed(asn1.INTEGER, v)
}

func (b *Builder) AddASN1Int64WithTag(v int64, tag asn1.Tag) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddASN1Int64WithTag called on nil"))
	}
	b.addASN1Signed(tag, v)
}

func (b *Builder) AddASN1Enum(v int64) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddASN1Enum called on nil"))
	}
	b.addASN1Signed(asn1.ENUM, v)
}

func (b *Builder) addASN1Signed(tag asn1.Tag, v int64) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).addASN1Signed called on nil"))
	}
	b.BeginASN1(tag)
	var length int32 = 1
	_ = length
	for i := v; i >= 0x80 || i < -0x80; i >>= 8 {
		length++
	}

	var sh int64
	_ = sh
	for ; length > 0; length-- {
		sh = v >> uint32((length-1)*8) & 0xff
		b.AddUint8(uint8(sh))
	}
	b.EndASN1()
}

func (b *Builder) AddASN1Uint64(v uint64) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddASN1Uint64 called on nil"))
	}
	b.BeginASN1(asn1.INTEGER)
	var length int32 = 1
	_ = length
	for i := v; i >= 0x80; i >>= 8 {
		length++
	}

	var sh uint64
	_ = sh
	for ; length > 0; length-- {
		sh = v >> uint32((length-1)*8) & 0xff
		b.AddUint8(uint8(sh))
	}
	b.EndASN1()
}

func (b *Builder) AddASN1BigInt(n *big.Int) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddASN1BigInt called on nil"))
	}
	if b.err != nil {
		return
	}
	b.BeginASN1(asn1.INTEGER)
	if n.Sign() < 0 {

		nMinus1 := func() *big.Int {
			__moxie_recv := (&big.Int{})
			_ = __moxie_recv
			return __moxie_recv.Neg(n)
		}()
		_ = nMinus1
		nMinus1.Sub(nMinus1, _bigOne())
		bytes := nMinus1.Bytes()
		_ = bytes
		for __moxie_i := range bytes {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			bytes[i] ^= 0xff
		}
		if int32(len(bytes)) == 0 || bytes[0]&0x80 == 0 {
			b.add(0xff)
		}
		b.add(bytes...)
	} else if n.Sign() == 0 {
		b.add(0)
	} else {
		bytes := n.Bytes()
		_ = bytes
		if bytes[0]&0x80 != 0 {
			b.add(0)
		}
		b.add(bytes...)
	}
	b.EndASN1()
}

func (b *Builder) AddASN1OctetString(bytes []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddASN1OctetString called on nil"))
	}
	b.BeginASN1(asn1.OCTET_STRING)
	b.AddBytes(bytes)
	b.EndASN1()
}

var generalizedTimeFormatStr = moxierun.Lit("20060102150405Z0700")

func (b *Builder) AddASN1GeneralizedTime(t time.Time) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddASN1GeneralizedTime called on nil"))
	}
	if t.Year() < 0 || t.Year() > 9999 {
		b.err = fmt.Errorf(moxierun.Lit("cryptobyte: cannot represent %v as a GeneralizedTime"), t)
		return
	}
	b.BeginASN1(asn1.GeneralizedTime)
	b.AddBytes([]byte(t.Format(generalizedTimeFormatStr)))
	b.EndASN1()
}

func (b *Builder) AddASN1UTCTime(t time.Time) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddASN1UTCTime called on nil"))
	}

	if t.Year() < 1950 || t.Year() >= 2050 {
		b.err = fmt.Errorf(moxierun.Lit("cryptobyte: cannot represent %v as a UTCTime"), t)
		return
	}
	b.BeginASN1(asn1.UTCTime)
	b.AddBytes([]byte(t.Format(defaultUTCTimeFormatStr)))
	b.EndASN1()
}

func (b *Builder) AddASN1BitString(data []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddASN1BitString called on nil"))
	}
	b.BeginASN1(asn1.BIT_STRING)
	b.AddUint8(0)
	b.AddBytes(data)
	b.EndASN1()
}

func (b *Builder) addBase128Int(n int64) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).addBase128Int called on nil"))
	}
	var length int32
	_ = length
	if n == 0 {
		length = 1
	} else {
		for i := n; i > 0; i >>= 7 {
			length++
		}
	}
	for i := length - 1; i >= 0; i-- {
		o := byte(n >> uint32(i*7))
		_ = o
		o &= 0x7f
		if i != 0 {
			o |= 0x80
		}
		b.add(o)
	}
}

func isValidOID(oid encoding_asn1.ObjectIdentifier) (out bool) {
	if int32(len(oid)) < 2 {
		return false
	}
	if oid[0] > 2 || (oid[0] <= 1 && oid[1] >= 40) {
		return false
	}
	for _, v := range oid {
		_ = v
		if v < 0 {
			return false
		}
	}
	return true
}

func (b *Builder) AddASN1ObjectIdentifier(oid encoding_asn1.ObjectIdentifier) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddASN1ObjectIdentifier called on nil"))
	}
	b.BeginASN1(asn1.OBJECT_IDENTIFIER)
	if !isValidOID(oid) {
		b.SetError(fmt.Errorf(moxierun.Lit("cryptobyte: invalid OID: %v"), oid))
		b.EndASN1()
		return
	}
	b.addBase128Int(int64(oid[0])*40 + int64(oid[1]))
	for _, v := range moxierun.Reslice(oid, int32(2), int32(len(oid))) {
		_ = v
		b.addBase128Int(int64(v))
	}
	b.EndASN1()
}

func (b *Builder) AddASN1Boolean(v bool) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddASN1Boolean called on nil"))
	}
	b.BeginASN1(asn1.BOOLEAN)
	if v {
		b.AddUint8(0xff)
	} else {
		b.AddUint8(0)
	}
	b.EndASN1()
}

func (b *Builder) AddASN1NULL() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddASN1NULL called on nil"))
	}
	b.add(uint8(asn1.NULL), 0)
}

func (b *Builder) MarshalASN1(typ unsafe.Pointer, data unsafe.Pointer) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).MarshalASN1 called on nil"))
	}

	if b.err != nil {
		return
	}
	bytes, err := encoding_asn1.Marshal(typ, data)
	_ = bytes
	_ = err
	if err != nil {
		b.err = err
		return
	}
	b.AddBytes(bytes)
}

func (b *Builder) AddASN1(tag asn1.Tag, f BuilderContinuation) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).AddASN1 called on nil"))
	}
	if b.err != nil {
		return
	}

	if tag&0x1f == 0x1f {
		b.err = fmt.Errorf(moxierun.Lit("cryptobyte: high-tag number identifier octets not supported: 0x%x"), tag)
		return
	}
	b.AddUint8(uint8(tag))
	b.addLengthPrefixed(1, true, f)
}

func (b *Builder) BeginASN1(tag asn1.Tag) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).BeginASN1 called on nil"))
	}
	c := b
	_ = c
	for c.child != nil {
		c = c.child
	}
	if c.err != nil {
		return
	}

	if tag&0x1f == 0x1f {
		c.err = fmt.Errorf(moxierun.Lit("cryptobyte: high-tag number identifier octets not supported: 0x%x"), tag)
		return
	}
	b.AddUint8(uint8(tag))
	b.beginLengthPrefixed(1, true)
}

func (b *Builder) EndASN1() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).EndASN1 called on nil"))
	}
	b.EndLengthPrefixed()
}

func (b *Builder) BeginSequence() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).BeginSequence called on nil"))
	}
	b.BeginASN1(asn1.SEQUENCE)
}

func (b *Builder) EndSequence() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*Builder).EndSequence called on nil"))
	}
	b.EndLengthPrefixed()
}

func (s *String) ReadASN1Boolean(out *bool) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadASN1Boolean called on nil"))
	}
	var bytes String
	_ = bytes
	if !s.ReadASN1(&bytes, asn1.BOOLEAN) || int32(len(bytes)) != 1 {
		return false
	}
	switch bytes[0] {
	case 0:
		*out = false
	case 0xff:
		*out = true
	default:
		return false
	}
	return true
}

func (s *String) ReadASN1Integer(typ unsafe.Pointer, out unsafe.Pointer) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadASN1Integer called on nil"))
	}
	t := (*runtime.RawType)(typ)
	_ = t
	switch t.Kind() {
	case runtime.Int32:
		var i int64
		if !s.readASN1Int64(&i) || int64(int32(i)) != i {
			return false
		}
		*(*int32)(out) = int32(i)
		return true
	case runtime.Int8:
		var i int64
		if !s.readASN1Int64(&i) || int64(int8(i)) != i {
			return false
		}
		*(*int8)(out) = int8(i)
		return true
	case runtime.Int16:
		var i int64
		if !s.readASN1Int64(&i) || int64(int16(i)) != i {
			return false
		}
		*(*int16)(out) = int16(i)
		return true
	case runtime.Int64:
		var i int64
		if !s.readASN1Int64(&i) {
			return false
		}
		*(*int64)(out) = i
		return true
	case runtime.Uint32:
		var u uint64
		if !s.readASN1Uint64(&u) || uint64(uint32(u)) != u {
			return false
		}
		*(*uint32)(out) = uint32(u)
		return true
	case runtime.Uint8:
		var u uint64
		if !s.readASN1Uint64(&u) || uint64(uint8(u)) != u {
			return false
		}
		*(*uint8)(out) = uint8(u)
		return true
	case runtime.Uint16:
		var u uint64
		if !s.readASN1Uint64(&u) || uint64(uint16(u)) != u {
			return false
		}
		*(*uint16)(out) = uint16(u)
		return true
	case runtime.Uint64:
		var u uint64
		if !s.readASN1Uint64(&u) {
			return false
		}
		*(*uint64)(out) = u
		return true
	case runtime.KindBytes:
		return s.readASN1Bytes((*[]byte)(out))
	default:
		if t == (*runtime.RawType)(moxierun.TypeDesc(reflect.TypeOf(big.Int{}))) {
			return s.readASN1BigInt((*big.Int)(out))
		}
		moxierun.Fatal(moxierun.Lit("out does not point to an integer type"))
	}
	panic("moxie: unreachable")
}

func checkASN1Integer(bytes []byte) (out bool) {
	if int32(len(bytes)) == 0 {

		return false
	}
	if int32(len(bytes)) == 1 {
		return true
	}
	if bytes[0] == 0 && bytes[1]&0x80 == 0 || bytes[0] == 0xff && bytes[1]&0x80 == 0x80 {

		return false
	}
	return true
}

func _bigOne() (out *big.Int) { return big.NewInt(1) }

func (s *String) readASN1BigInt(out *big.Int) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).readASN1BigInt called on nil"))
	}
	var bytes String
	_ = bytes
	if !s.ReadASN1(&bytes, asn1.INTEGER) || !checkASN1Integer(bytes) {
		return false
	}
	if bytes[0]&0x80 == 0x80 {

		neg := make([]byte, int32(len(bytes)))
		_ = neg
		for __moxie_i, b := range bytes {
			_ = __moxie_i
			_ = b
			var i int32 = int32(__moxie_i)
			_ = i
			neg[i] = ^b
		}
		out.SetBytes(neg)
		out.Add(out, _bigOne())
		out.Neg(out)
	} else {
		out.SetBytes(bytes)
	}
	return true
}

func (s *String) readASN1Bytes(out *[]byte) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).readASN1Bytes called on nil"))
	}
	var bytes String
	_ = bytes
	if !s.ReadASN1(&bytes, asn1.INTEGER) || !checkASN1Integer(bytes) {
		return false
	}
	if bytes[0]&0x80 == 0x80 {
		return false
	}
	for int32(len(bytes)) > 1 && bytes[0] == 0 {
		bytes = moxierun.Reslice(bytes, int32(1), int32(len(bytes)))
	}
	*out = bytes
	return true
}

func (s *String) readASN1Int64(out *int64) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).readASN1Int64 called on nil"))
	}
	var bytes String
	_ = bytes
	if !s.ReadASN1(&bytes, asn1.INTEGER) || !checkASN1Integer(bytes) || !asn1Signed(out, bytes) {
		return false
	}
	return true
}

func asn1Signed(out *int64, n []byte) (res bool) {
	var length int32 = int32(len(n))
	_ = length
	if length > 8 {
		return false
	}
	for i := int32(0); i < length; i++ {
		*out <<= 8
		*out |= int64(n[i])
	}

	*out <<= 64 - uint8(length)*8
	*out >>= 64 - uint8(length)*8
	return true
}

func (s *String) readASN1Uint64(out *uint64) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).readASN1Uint64 called on nil"))
	}
	var bytes String
	_ = bytes
	if !s.ReadASN1(&bytes, asn1.INTEGER) || !checkASN1Integer(bytes) || !asn1Unsigned(out, bytes) {
		return false
	}
	return true
}

func asn1Unsigned(out *uint64, n []byte) (res bool) {
	var length int32 = int32(len(n))
	_ = length
	if length > 9 || length == 9 && n[0] != 0 {

		return false
	}
	if n[0]&0x80 != 0 {

		return false
	}
	for i := int32(0); i < length; i++ {
		*out <<= 8
		*out |= uint64(n[i])
	}
	return true
}

func (s *String) ReadASN1Int64WithTag(out *int64, tag asn1.Tag) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadASN1Int64WithTag called on nil"))
	}
	var bytes String
	_ = bytes
	return s.ReadASN1(&bytes, tag) && checkASN1Integer(bytes) && asn1Signed(out, bytes)
}

func (s *String) ReadASN1Enum(out *int32) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadASN1Enum called on nil"))
	}
	var bytes String
	_ = bytes
	var i int64
	_ = i
	if !s.ReadASN1(&bytes, asn1.ENUM) || !checkASN1Integer(bytes) || !asn1Signed(&i, bytes) {
		return false
	}
	if int64(int32(i)) != i {
		return false
	}
	*out = int32(i)
	return true
}

func (s *String) readBase128Int(out *int32) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).readBase128Int called on nil"))
	}
	var ret int32 = 0
	_ = ret

	var b byte
	_ = b
	for i := int32(0); int32(len(*s)) > 0; i++ {
		if i == 5 {
			return false
		}

		if ret >= 1<<(31-7) {
			return false
		}
		ret <<= 7
		b = s.read(1)[0]

		if i == 0 && b == 0x80 {
			return false
		}
		ret |= int32(b & 0x7f)
		if b&0x80 == 0 {
			*out = ret
			return true
		}
	}
	return false
}

func (s *String) ReadASN1ObjectIdentifier(out *encoding_asn1.ObjectIdentifier) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadASN1ObjectIdentifier called on nil"))
	}
	var bytes String
	_ = bytes
	if !s.ReadASN1(&bytes, asn1.OBJECT_IDENTIFIER) || int32(len(bytes)) == 0 {
		return false
	}

	components := make([]int32, int32(len(bytes))+1)
	_ = components

	var v int32
	_ = v
	if !bytes.readBase128Int(&v) {
		return false
	}
	if v < 80 {
		components[0] = v / 40
		components[1] = v % 40
	} else {
		components[0] = 2
		components[1] = v - 80
	}
	var i int32 = 2
	_ = i
	for ; int32(len(bytes)) > 0; i++ {
		if !bytes.readBase128Int(&v) {
			return false
		}
		components[i] = v
	}
	*out = encoding_asn1.ObjectIdentifier(moxierun.Reslice(components, int32(0), int32(i)))
	return true
}

func (s *String) ReadASN1GeneralizedTime(out *time.Time) (ret bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadASN1GeneralizedTime called on nil"))
	}
	var bytes String
	_ = bytes
	if !s.ReadASN1(&bytes, asn1.GeneralizedTime) {
		return false
	}
	t := bytes
	_ = t
	res, err := time.Parse(generalizedTimeFormatStr, t)
	_ = res
	_ = err
	if err != nil {
		return false
	}
	if serialized := res.Format(generalizedTimeFormatStr); !moxierun.BytesEqual(serialized, []byte(t)) {
		return false
	}
	*out = res
	return true
}

var defaultUTCTimeFormatStr = moxierun.Lit("060102150405Z0700")

func (s *String) ReadASN1UTCTime(out *time.Time) (ret bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadASN1UTCTime called on nil"))
	}
	var bytes String
	_ = bytes
	if !s.ReadASN1(&bytes, asn1.UTCTime) {
		return false
	}
	t := bytes
	_ = t
	formatStr := defaultUTCTimeFormatStr
	_ = formatStr
	var err error
	_ = err
	res, err := time.Parse(formatStr, t)
	_ = res
	_ = err
	if err != nil {

		formatStr = moxierun.Lit("0601021504Z0700")
		res, err = time.Parse(formatStr, t)
	}
	if err != nil {
		return false
	}
	if serialized := res.Format(formatStr); !moxierun.BytesEqual(serialized, []byte(t)) {
		return false
	}
	if res.Year() >= 2050 {

		res = res.AddDate(-100, 0, 0)
	}
	*out = res
	return true
}

func (s *String) ReadASN1BitString(out *encoding_asn1.BitString) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadASN1BitString called on nil"))
	}
	var bytes String
	_ = bytes
	if !s.ReadASN1(&bytes, asn1.BIT_STRING) || int32(len(bytes)) == 0 || int32(len(bytes))*8/8 != int32(len(bytes)) {
		return false
	}
	paddingBits := bytes[0]
	_ = paddingBits
	bytes = moxierun.Reslice(bytes, int32(1), int32(len(bytes)))
	if paddingBits > 7 || int32(len(bytes)) == 0 && paddingBits != 0 || int32(len(bytes)) > 0 && bytes[int32(len(bytes))-1]&(1<<paddingBits-1) != 0 {
		return false
	}
	out.BitLength = int32(len(bytes))*8 - int32(paddingBits)
	out.Bytes = bytes
	return true
}

func (s *String) ReadASN1BitStringAsBytes(out *[]byte) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadASN1BitStringAsBytes called on nil"))
	}
	var bytes String
	_ = bytes
	if !s.ReadASN1(&bytes, asn1.BIT_STRING) || int32(len(bytes)) == 0 {
		return false
	}
	paddingBits := bytes[0]
	_ = paddingBits
	if paddingBits != 0 {
		return false
	}
	*out = moxierun.Reslice(bytes, int32(1), int32(len(bytes)))
	return true
}

func (s *String) ReadASN1Bytes(out *[]byte, tag asn1.Tag) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadASN1Bytes called on nil"))
	}
	return s.ReadASN1((*String)(out), tag)
}

func (s *String) ReadASN1(out *String, tag asn1.Tag) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadASN1 called on nil"))
	}
	var t asn1.Tag
	_ = t
	if !s.ReadAnyASN1(out, &t) || t != tag {
		return false
	}
	return true
}

func (s *String) ReadASN1Element(out *String, tag asn1.Tag) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadASN1Element called on nil"))
	}
	var t asn1.Tag
	_ = t
	if !s.ReadAnyASN1Element(out, &t) || t != tag {
		return false
	}
	return true
}

func (s *String) ReadAnyASN1(out *String, outTag *asn1.Tag) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadAnyASN1 called on nil"))
	}
	return s.readASN1(out, outTag, true)
}

func (s *String) ReadAnyASN1Element(out *String, outTag *asn1.Tag) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadAnyASN1Element called on nil"))
	}
	return s.readASN1(out, outTag, false)
}

func (s *String) PeekASN1Tag(tag asn1.Tag) (out bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).PeekASN1Tag called on nil"))
	}
	if int32(len(*s)) == 0 {
		return false
	}
	return asn1.Tag((*s)[0]) == tag
}

func (s *String) SkipASN1(tag asn1.Tag) (out bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).SkipASN1 called on nil"))
	}
	var unused String
	_ = unused
	return s.ReadASN1(&unused, tag)
}

func (s *String) ReadOptionalASN1(out *String, outPresent *bool, tag asn1.Tag) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadOptionalASN1 called on nil"))
	}
	present := s.PeekASN1Tag(tag)
	_ = present
	if outPresent != nil {
		*outPresent = present
	}
	if present && !s.ReadASN1(out, tag) {
		return false
	}
	return true
}

func (s *String) SkipOptionalASN1(tag asn1.Tag) (out bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).SkipOptionalASN1 called on nil"))
	}
	if !s.PeekASN1Tag(tag) {
		return true
	}
	var unused String
	_ = unused
	return s.ReadASN1(&unused, tag)
}

func (s *String) ReadOptionalASN1Integer(typ unsafe.Pointer, out unsafe.Pointer, tag asn1.Tag, defaultValue unsafe.Pointer) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadOptionalASN1Integer called on nil"))
	}
	var present bool
	_ = present
	var i String
	_ = i
	if !s.ReadOptionalASN1(&i, &present, tag) {
		return false
	}
	if !present {
		t := (*runtime.RawType)(typ)
		_ = t
		switch t.Kind() {
		case runtime.Int32:
			*(*int32)(out) = *(*int32)(defaultValue)
		case runtime.Int8:
			*(*int8)(out) = *(*int8)(defaultValue)
		case runtime.Int16:
			*(*int16)(out) = *(*int16)(defaultValue)
		case runtime.Int64:
			*(*int64)(out) = *(*int64)(defaultValue)
		case runtime.Uint32:
			*(*uint32)(out) = *(*uint32)(defaultValue)
		case runtime.Uint8:
			*(*uint8)(out) = *(*uint8)(defaultValue)
		case runtime.Uint16:
			*(*uint16)(out) = *(*uint16)(defaultValue)
		case runtime.Uint64:
			*(*uint64)(out) = *(*uint64)(defaultValue)
		case runtime.KindBytes:
			*(*[]byte)(out) = *(*[]byte)(defaultValue)
		default:
			if t == (*runtime.RawType)(moxierun.TypeDesc(reflect.TypeOf(big.Int{}))) {
				dv := (*big.Int)(defaultValue)
				_ = dv
				func() *big.Int {
					__moxie_recv := (*big.Int)(out)
					_ = __moxie_recv
					return __moxie_recv.Set(dv)
				}()
			} else {
				moxierun.Fatal(moxierun.Lit("invalid integer type"))
			}
		}
		return true
	}
	if !i.ReadASN1Integer(typ, out) || !i.Empty() {
		return false
	}
	return true
}

func (s *String) ReadOptionalASN1OctetString(out *[]byte, outPresent *bool, tag asn1.Tag) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadOptionalASN1OctetString called on nil"))
	}
	var present bool
	_ = present
	var child String
	_ = child
	if !s.ReadOptionalASN1(&child, &present, tag) {
		return false
	}
	if outPresent != nil {
		*outPresent = present
	}
	if present {
		var oct String
		_ = oct
		if !child.ReadASN1(&oct, asn1.OCTET_STRING) || !child.Empty() {
			return false
		}
		*out = oct
	} else {
		*out = nil
	}
	return true
}

func (s *String) ReadOptionalASN1Boolean(out *bool, tag asn1.Tag, defaultValue bool) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadOptionalASN1Boolean called on nil"))
	}
	var present bool
	_ = present
	var child String
	_ = child
	if !s.ReadOptionalASN1(&child, &present, tag) {
		return false
	}
	if !present {
		*out = defaultValue
		return true
	}
	return child.ReadASN1Boolean(out)
}

func (s *String) readASN1(out *String, outTag *asn1.Tag, skipHeader bool) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).readASN1 called on nil"))
	}
	if int32(len(*s)) < 2 {
		return false
	}
	tag, lenByte := (*s)[0], (*s)[1]
	_ = tag
	_ = lenByte
	if tag&0x1f == 0x1f {

		return false
	}
	if outTag != nil {
		*outTag = asn1.Tag(tag)
	}

	var length, headerLen uint32
	_ = length
	_ = headerLen
	if lenByte&0x80 == 0 {

		length = uint32(lenByte) + 2
		headerLen = 2
	} else {

		lenLen := lenByte & 0x7f
		_ = lenLen
		var len32 uint32
		_ = len32
		if lenLen == 0 || lenLen > 4 || int32(len(*s)) < int32(2+lenLen) {
			return false
		}
		lenBytes := String(moxierun.Reslice((*s), int32(2), int32(2+lenLen)))
		_ = lenBytes
		if !lenBytes.readUnsigned(&len32, int32(lenLen)) {
			return false
		}

		if len32 < 128 {

			return false
		}
		if len32>>((lenLen-1)*8) == 0 {

			return false
		}
		headerLen = 2 + uint32(lenLen)
		if headerLen+len32 < len32 {

			return false
		}
		length = headerLen + len32
	}
	if int32(length) < 0 || !s.ReadBytes((*[]byte)(out), int32(length)) {
		return false
	}
	if skipHeader && !out.Skip(int32(headerLen)) {
		moxierun.Fatal(moxierun.Lit("cryptobyte: internal error"))
	}
	return true
}

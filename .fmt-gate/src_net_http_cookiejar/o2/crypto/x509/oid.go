package x509

import (
	"moxieout/bytes"
	"moxieout/encoding/asn1"
	"moxieout/math"
	"moxieout/math/big"
	"moxieout/math/bits"
	"moxieout/moxierun"
	"moxieout/strconv"
)

type OID struct {
	der []byte
}

func ParseOID(oid []byte) (roID OID, rerr error) {
	var o OID
	_ = o
	return moxierun.Clone(o), o.unmarshalOIDText([]byte(oid))
}

func newOIDFromDER(der []byte) (roID OID, rok bool) {
	if int32(len(der)) == 0 || der[int32(len(der))-1]&0x80 != 0 {
		return moxierun.Clone(OID{}), false
	}
	var start int32 = 0
	_ = start
	for __moxie_i, v := range der {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i

		if i == start && v == 0x80 {
			return moxierun.Clone(OID{}), false
		}
		if v&0x80 == 0 {
			start = i + 1
		}
	}
	return moxierun.Clone(OID{der}), true
}

func OIDFromInts(oid []uint64) (roID OID, rerr error) {
	if int32(len(oid)) < 2 || oid[0] > 2 || (oid[0] < 2 && oid[1] >= 40) {
		return moxierun.Clone(OID{}), errInvalidOID
	}
	length := base128IntLength(oid[0]*40 + oid[1])
	_ = length
	for _, v := range moxierun.Reslice(oid, int32(2), int32(len(oid))) {
		_ = v
		length += base128IntLength(v)
	}
	der := make([]byte, 0, length)
	_ = der
	der = appendBase128Int(der, oid[0]*40+oid[1])
	for _, v := range moxierun.Reslice(oid, int32(2), int32(len(oid))) {
		_ = v
		der = appendBase128Int(der, v)
	}
	return moxierun.Clone(OID{der}), nil
}

func base128IntLength(n uint64) (rn int32) {
	if n == 0 {
		return 1
	}
	return (bits.Len64(n) + 6) / 7
}

func appendBase128Int(dst []byte, n uint64) (rb []byte) {
	for i := base128IntLength(n) - 1; i >= 0; i-- {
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

func base128BigIntLength(n *big.Int) (rn int32) {
	if n.Cmp(big.NewInt(0)) == 0 {
		return 1
	}
	return (n.BitLen() + 6) / 7
}

func appendBase128BigInt(dst []byte, n *big.Int) (rb []byte) {
	if n.Cmp(big.NewInt(0)) == 0 {
		return []byte(moxierun.Push(dst, 0))
	}
	for i := base128BigIntLength(n) - 1; i >= 0; i-- {
		o := byte(func() []big.Word {
			__moxie_recv := func() *big.Int {
				__moxie_recv := big.NewInt(0)
				return __moxie_recv.Rsh(n, uint32(i)*7)
			}()
			_ = __moxie_recv
			return __moxie_recv.Bits()
		}()[0])
		_ = o
		o &= 0x7f
		if i != 0 {
			o |= 0x80
		}
		dst = moxierun.Push(dst, o)
	}
	return []byte(dst)
}

func (o *OID) AppendText(b []byte) (rb []byte, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*OID).AppendText called on nil"))
	}
	return []byte(moxierun.Push(b, []byte(o.String())...)), nil
}

func (o *OID) MarshalText() (rb []byte, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*OID).MarshalText called on nil"))
	}
	return o.AppendText(nil)
}

func (o *OID) UnmarshalText(text []byte) (rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*OID).UnmarshalText called on nil"))
	}
	return o.unmarshalOIDText(text)
}

func (o *OID) unmarshalOIDText(oid []byte) (rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*OID).unmarshalOIDText called on nil"))
	}

	var isDigit bool
	_ = isDigit
	for _, c := range oid {
		_ = c
		isDigit = c >= '0' && c <= '9'
		if !isDigit && c != '.' {
			return errInvalidOID
		}
	}
	var (
		firstNum  []byte
		secondNum []byte
	)
	_ = firstNum
	_ = secondNum

	var nextComponentExists bool
	_ = nextComponentExists
	firstNum, oid, nextComponentExists = bytes.Cut([]byte(oid), moxierun.Lit("."))
	if !nextComponentExists {
		return errInvalidOID
	}
	secondNum, oid, nextComponentExists = bytes.Cut([]byte(oid), moxierun.Lit("."))
	var (
		first  = big.NewInt(0)
		second = big.NewInt(0)
	)
	_ = first
	_ = second

	if _, ok3 := first.SetString(firstNum, 10); !ok3 {
		return errInvalidOID
	}
	if _, ok2 := second.SetString(secondNum, 10); !ok2 {
		return errInvalidOID
	}
	if first.Cmp(big.NewInt(2)) > 0 || (first.Cmp(big.NewInt(2)) < 0 && second.Cmp(big.NewInt(40)) >= 0) {
		return errInvalidOID
	}
	firstComponent := first.Mul(first, big.NewInt(40))
	_ = firstComponent
	firstComponent.Add(firstComponent, second)
	der := appendBase128BigInt(make([]byte, 0, 32), firstComponent)
	_ = der
	var strNum []byte
	_ = strNum
	var b *big.Int
	_ = b
	var ok1 bool
	_ = ok1
	for nextComponentExists {
		strNum, oid, nextComponentExists = bytes.Cut([]byte(oid), moxierun.Lit("."))
		b, ok1 = func() (*big.Int, bool) {
			__moxie_recv := big.NewInt(0)
			_ = __moxie_recv
			return __moxie_recv.SetString(strNum, 10)
		}()
		if !ok1 {
			return errInvalidOID
		}
		der = appendBase128BigInt(der, b)
	}
	o.der = der
	return nil
}

func (o *OID) AppendBinary(b []byte) (rb []byte, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*OID).AppendBinary called on nil"))
	}
	return []byte(moxierun.Push(b, o.der...)), nil
}

func (o *OID) MarshalBinary() (rb []byte, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*OID).MarshalBinary called on nil"))
	}
	return o.AppendBinary(nil)
}

func (o *OID) UnmarshalBinary(b []byte) (rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*OID).UnmarshalBinary called on nil"))
	}
	oid, ok := newOIDFromDER(bytes.Clone(b))
	_ = oid
	_ = ok
	if !ok {
		return errInvalidOID
	}
	*o = oid
	return nil
}

func (oid OID) Equal(other OID) (rok bool) {

	return bytes.Equal(oid.der, other.der)
}

func parseBase128Int(der []byte, initOffset int32) (ret int32, offset int32, failed bool) {
	offset = initOffset
	var ret64 int64
	_ = ret64
	for shifted := int32(0); offset < int32(len(der)); shifted++ {

		if shifted == 5 {
			failed = true
			return ret, offset, failed
		}
		ret64 <<= 7
		b := der[offset]
		_ = b

		if shifted == 0 && b == 0x80 {
			failed = true
			return ret, offset, failed
		}
		ret64 |= int64(b & 0x7f)
		offset++
		if b&0x80 == 0 {
			ret = int32(ret64)

			if ret64 > int64(math.MaxInt32) {
				failed = true
			}
			return ret, offset, failed
		}
	}
	failed = true
	return ret, offset, failed
}

func (oid *OID) EqualASN1OID(other asn1.ObjectIdentifier) (rok bool) {
	if oid == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*OID).EqualASN1OID called on nil"))
	}
	if int32(len(other)) < 2 {
		return false
	}
	v, offset, failed := parseBase128Int(oid.der, 0)
	_ = v
	_ = offset
	_ = failed
	if failed {

		return false
	}
	if v < 80 {
		a, b := v/40, v%40
		_ = a
		_ = b
		if other[0] != a || other[1] != b {
			return false
		}
	} else {
		var (
			a int32 = int32(2)
			b       = v - 80
		)
		_ = a
		_ = b
		if other[0] != a || other[1] != b {
			return false
		}
	}
	var i int32 = 2
	_ = i
	for ; offset < int32(len(oid.der)); i++ {
		v, offset, failed = parseBase128Int(oid.der, offset)
		if failed {

			return false
		}
		if i >= int32(len(other)) || v != other[i] {
			return false
		}
	}
	return i == int32(len(other))
}

func (oid OID) String() (rs string) {
	var b bytes.Buffer
	_ = b
	b.Grow(32)
	var (
		valSize         uint32 = 64
		bitsPerByte     uint32 = 7
		maxValSafeShift uint64 = (1 << (valSize - bitsPerByte)) - 1
	)
	_ = valSize
	_ = bitsPerByte
	_ = maxValSafeShift

	var (
		start    int32 = 0
		val            = uint64(0)
		numBuf         = make([]byte, 0, 21)
		bigVal   *big.Int
		overflow bool
	)
	_ = start
	_ = val
	_ = numBuf
	_ = bigVal
	_ = overflow

	for __moxie_i, v := range oid.der {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		curVal := v & 0x7F
		_ = curVal
		valEnd := v&0x80 == 0
		_ = valEnd
		if valEnd {
			if start != 0 {
				b.WriteByte('.')
			}
		}
		if !overflow && val > maxValSafeShift {
			if bigVal == nil {
				bigVal = &big.Int{}
			}
			bigVal = bigVal.SetUint64(val)
			overflow = true
		}
		if overflow {
			bigVal = func() *big.Int {
				__moxie_recv := bigVal.Lsh(bigVal, bitsPerByte)
				_ = __moxie_recv
				return __moxie_recv.Or(bigVal, big.NewInt(int64(curVal)))
			}()
			if valEnd {
				if start == 0 {
					b.WriteString(moxierun.Lit("2."))
					bigVal = bigVal.Sub(bigVal, big.NewInt(80))
				}
				numBuf = bigVal.Append(numBuf, 10)
				b.Write(numBuf)
				numBuf = moxierun.Resize(numBuf, 0)
				val = 0
				start = i + 1
				overflow = false
			}
			continue
		}
		val <<= bitsPerByte
		val |= uint64(curVal)
		if valEnd {
			if start == 0 {
				if val < 80 {
					b.Write(strconv.AppendUint(numBuf, val/40, 10))
					b.WriteByte('.')
					b.Write(strconv.AppendUint(numBuf, val%40, 10))
				} else {
					b.WriteString(moxierun.Lit("2."))
					b.Write(strconv.AppendUint(numBuf, val-80, 10))
				}
			} else {
				b.Write(strconv.AppendUint(numBuf, val, 10))
			}
			val = 0
			start = i + 1
		}
	}
	return string(b.String())
}

func (oid *OID) toASN1OID() (robjectIdentifier asn1.ObjectIdentifier, rok bool) {
	if oid == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*OID).toASN1OID called on nil"))
	}
	out := make([]int32, 0, int32(len(oid.der))+1)
	_ = out

	var (
		valSize         int32 = 31
		bitsPerByte     int32 = 7
		maxValSafeShift int32 = (1 << (valSize - bitsPerByte)) - 1
	)
	_ = valSize
	_ = bitsPerByte
	_ = maxValSafeShift
	var val int32 = 0
	_ = val
	for _, v := range oid.der {
		_ = v
		if val > maxValSafeShift {
			return moxierun.Clone(asn1.ObjectIdentifier{}), false
		}
		val <<= bitsPerByte
		val |= int32(v & 0x7F)
		if v&0x80 == 0 {
			if int32(len(out)) == 0 {
				if val < 80 {
					out = moxierun.Push(out, val/40)
					out = moxierun.Push(out, val%40)
				} else {
					out = moxierun.Push(out, 2)
					out = moxierun.Push(out, val-80)
				}
				val = 0
				continue
			}
			out = moxierun.Push(out, val)
			val = 0
		}
	}
	return moxierun.Clone(asn1.ObjectIdentifier(out)), true
}

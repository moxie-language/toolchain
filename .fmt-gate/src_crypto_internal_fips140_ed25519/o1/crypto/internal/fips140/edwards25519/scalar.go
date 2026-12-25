package edwards25519

import (
	"moxieout/crypto/internal/fips140deps/byteorder"
	"moxieout/errors"
	"moxieout/math/bits"
	"moxieout/moxierun"
)

type Scalar struct {
	s fiatScalarLimbs
}

func NewScalar() (ret0 *Scalar) { return &Scalar{} }

func (s *Scalar) MultiplyAdd(x *Scalar, y *Scalar, z *Scalar) (ret0 *Scalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Scalar).MultiplyAdd called on nil"))
	}

	zCopy := func() *Scalar {
		__moxie_recv := (&Scalar{})
		_ = __moxie_recv
		return __moxie_recv.Set(z)
	}()
	_ = zCopy
	return func() *Scalar {
		__moxie_recv := s.Multiply(x, y)
		_ = __moxie_recv
		return __moxie_recv.Add(s, zCopy)
	}()
}

func (s *Scalar) Add(x *Scalar, y *Scalar) (ret0 *Scalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Scalar).Add called on nil"))
	}

	fiatScalarAdd(&s.s, &x.s, &y.s)
	return s
}

func (s *Scalar) Subtract(x *Scalar, y *Scalar) (ret0 *Scalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Scalar).Subtract called on nil"))
	}

	fiatScalarSub(&s.s, &x.s, &y.s)
	return s
}

func (s *Scalar) Negate(x *Scalar) (ret0 *Scalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Scalar).Negate called on nil"))
	}

	fiatScalarOpp(&s.s, &x.s)
	return s
}

func (s *Scalar) Multiply(x *Scalar, y *Scalar) (ret0 *Scalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Scalar).Multiply called on nil"))
	}

	fiatScalarMul(&s.s, &x.s, &y.s)
	return s
}

func (s *Scalar) Set(x *Scalar) (ret0 *Scalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Scalar).Set called on nil"))
	}
	*s = *x
	return s
}

func (s *Scalar) SetUniformBytes(x []byte) (ret0 *Scalar, ret1 error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Scalar).SetUniformBytes called on nil"))
	}
	if int32(len(x)) != 64 {
		return nil, errors.New(moxierun.Lit("edwards25519: invalid SetUniformBytes input length"))
	}

	s.setShortBytes(moxierun.Reslice(x, int32(0), int32(21)))
	t := func() *Scalar {
		__moxie_recv := (&Scalar{})
		_ = __moxie_recv
		return __moxie_recv.setShortBytes(moxierun.Reslice(x, int32(21), int32(42)))
	}()
	_ = t
	s.Add(s, t.Multiply(t, _scalarTwo168()))
	t.setShortBytes(moxierun.Reslice(x, int32(42), int32(len(x))))
	s.Add(s, t.Multiply(t, _scalarTwo336()))
	return s, nil
}

func _scalarTwo168() (ret0 *Scalar) {
	return &Scalar{s: fiatScalarLimbs{0x5b8ab432eac74798, 0x38afddd6de59d5d7, 0xa2c131b399411b7c, 0x6329a7ed9ce5a30}}
}

func _scalarTwo336() (ret0 *Scalar) {
	return &Scalar{s: fiatScalarLimbs{0xbd3d108e2b35ecc5, 0x5c3a3718bdf9c90b, 0x63aa97a331b4f2ee, 0x3d217f5be65cb5c}}
}

func (s *Scalar) setShortBytes(x []byte) (ret0 *Scalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Scalar).setShortBytes called on nil"))
	}
	if int32(len(x)) >= 32 {
		moxierun.Fatal(moxierun.Lit("edwards25519: internal error: setShortBytes called with a long string"))
	}
	buf := make([]byte, 32)
	_ = buf
	copy(buf, x)
	fiatScalarFromBytes(&s.s, buf)
	fiatScalarToMontgomery(&s.s, &s.s)
	return s
}

func (s *Scalar) SetCanonicalBytes(x []byte) (ret0 *Scalar, ret1 error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Scalar).SetCanonicalBytes called on nil"))
	}
	if int32(len(x)) != 32 {
		return nil, errors.New(moxierun.Lit("invalid scalar length"))
	}
	if !isReduced(x) {
		return nil, errors.New(moxierun.Lit("invalid scalar encoding"))
	}
	fiatScalarFromBytes(&s.s, x)
	fiatScalarToMontgomery(&s.s, &s.s)
	return s, nil
}

func isReduced(s []byte) (ret0 bool) {
	if int32(len(s)) != 32 {
		return false
	}
	s0 := byteorder.LEUint64At(s, 0)
	_ = s0
	s1 := byteorder.LEUint64At(s, 8)
	_ = s1
	s2 := byteorder.LEUint64At(s, 16)
	_ = s2
	s3 := byteorder.LEUint64At(s, 24)
	_ = s3
	smob := _scalarMinusOneBytes()
	_ = smob
	l0 := byteorder.LEUint64At(smob, 0)
	_ = l0
	l1 := byteorder.LEUint64At(smob, 8)
	_ = l1
	l2 := byteorder.LEUint64At(smob, 16)
	_ = l2
	l3 := byteorder.LEUint64At(smob, 24)
	_ = l3

	_, b := bits.Sub64(l0, s0, 0)
	_ = b
	_, b = bits.Sub64(l1, s1, b)
	_, b = bits.Sub64(l2, s2, b)
	_, b = bits.Sub64(l3, s3, b)
	return b == 0
}

func (s *Scalar) SetBytesWithClamping(x []byte) (ret0 *Scalar, ret1 error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Scalar).SetBytesWithClamping called on nil"))
	}

	if int32(len(x)) != 32 {
		return nil, errors.New(moxierun.Lit("edwards25519: invalid SetBytesWithClamping input length"))
	}

	wideBytes := make([]byte, 64)
	_ = wideBytes
	copy(wideBytes, x)
	wideBytes[0] &= 248
	wideBytes[31] &= 63
	wideBytes[31] |= 64
	return s.SetUniformBytes(wideBytes)
}

func (s *Scalar) Bytes() (ret0 []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Scalar).Bytes called on nil"))
	}

	encoded := make([]byte, 32)
	_ = encoded
	return []byte(s.bytes(encoded))
}

func (s *Scalar) bytes(out []byte) (ret0 []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Scalar).bytes called on nil"))
	}
	var ss fiatScalarLimbs
	_ = ss
	fiatScalarFromMontgomery(&ss, &s.s)
	fiatScalarToBytes(out, &ss)
	return []byte(out)
}

func (s Scalar) Equal(t *Scalar) (ret0 int32) {
	var diff fiatScalarLimbs
	_ = diff
	fiatScalarSub(&diff, &s.s, &t.s)
	var nonzero uint64
	_ = nonzero
	fiatScalarNonzero(&nonzero, &diff)
	nonzero |= nonzero >> 32
	nonzero |= nonzero >> 16
	nonzero |= nonzero >> 8
	nonzero |= nonzero >> 4
	nonzero |= nonzero >> 2
	nonzero |= nonzero >> 1
	return int32(^nonzero) & 1
}

func (s *Scalar) nonAdjacentForm(w uint32) (ret0 []int8) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Scalar).nonAdjacentForm called on nil"))
	}

	b := s.Bytes()
	_ = b
	if b[31] > 127 {
		moxierun.Fatal(moxierun.Lit("scalar has high bit set illegally"))
	}
	if w < 2 {
		moxierun.Fatal(moxierun.Lit("w must be at least 2 by the definition of NAF"))
	} else if w > 8 {
		moxierun.Fatal(moxierun.Lit("NAF digits must fit in int8"))
	}
	naf := make([]int8, 256)
	_ = naf
	digits := make([]uint64, 5)
	_ = digits
	for i := int32(0); i < 4; i++ {
		digits[i] = byteorder.LEUint64At(b, i*8)
	}
	width := uint64(1 << w)
	_ = width
	windowMask := uint64(width - 1)
	_ = windowMask
	pos := uint32(0)
	_ = pos
	carry := uint64(0)
	_ = carry
	for pos < 256 {
		indexU64 := pos / 64
		_ = indexU64
		indexBit := pos % 64
		_ = indexBit
		var bitBuf uint64
		_ = bitBuf
		if indexBit < 64-w {

			bitBuf = digits[indexU64] >> indexBit
		} else {

			bitBuf = (digits[indexU64] >> indexBit) | (digits[1+indexU64] << (64 - indexBit))
		}

		window := carry + (bitBuf & windowMask)
		_ = window
		if window&1 == 0 {

			pos += 1
			continue
		}
		if window < width/2 {
			carry = 0
			naf[pos] = int8(window)
		} else {
			carry = 1
			naf[pos] = int8(window) - int8(width)
		}
		pos += w
	}
	return naf
}

func (s *Scalar) signedRadix16() (ret0 []int8) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Scalar).signedRadix16 called on nil"))
	}
	b := s.Bytes()
	_ = b
	if b[31] > 127 {
		moxierun.Fatal(moxierun.Lit("scalar has high bit set illegally"))
	}
	digits := make([]int8, 64)
	_ = digits

	for i := int32(0); i < 32; i++ {
		digits[2*i] = int8(b[i] & 15)
		digits[2*i+1] = int8((b[i] >> 4) & 15)
	}

	for i := int32(0); i < 63; i++ {
		carry := (digits[i] + 8) >> 4
		_ = carry
		digits[i] -= carry << 4
		digits[i+1] += carry
	}
	return digits
}

var scalarMinusOneBytesTbl []byte

func init() {
	scalarMinusOneBytesTbl = []byte{236, 211, 245, 92, 26, 99, 18, 88, 214, 156, 247, 162, 222, 249, 222, 20, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 16}
}

func _scalarMinusOneBytes() (r []byte) { return []byte(scalarMinusOneBytesTbl) }

//mxtogo:generated stringer
func (v Scalar) String() string {
	return string(moxierun.Render(v))
}

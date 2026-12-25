package secp256k1

import (
	"moxieout/fmt"
	"moxieout/moxierun"
)

var PubKeyBytesLenCompressed int32 = 33

var PubKeyBytesLenUncompressed int32 = 65

var PubKeyFormatCompressedEven byte = 0x02

var PubKeyFormatCompressedOdd byte = 0x03

var PubKeyFormatUncompressed byte = 0x04

var PubKeyFormatHybridEven byte = 0x06

var PubKeyFormatHybridOdd byte = 0x07

type PublicKey struct {
	x FieldVal
	y FieldVal
}

func NewPublicKey(x *FieldVal, y *FieldVal) (out *PublicKey) {
	var pubKey PublicKey
	_ = pubKey
	pubKey.x.Set(x)
	pubKey.y.Set(y)
	return &pubKey
}

func ParsePubKey(serialized []byte) (key *PublicKey, err error) {
	var x, y FieldVal
	_ = x
	_ = y
	switch int32(len(serialized)) {
	case PubKeyBytesLenUncompressed:

		format := serialized[0]
		switch format {
		case PubKeyFormatUncompressed:
		case PubKeyFormatHybridEven, PubKeyFormatHybridOdd:
		default:
			str := fmt.Sprintf(moxierun.Lit("invalid public key: unsupported format: %x"), format)

			return nil, makeError(ErrorKind(string(ErrPubKeyInvalidFormat)), str)
		}

		if overflow := x.SetByteSlice(moxierun.Reslice(serialized, int32(1), int32(33))); overflow {
			str := moxierun.Lit("invalid public key: x >= field prime")
			_ = str
			return nil, makeError(ErrorKind(string(ErrPubKeyXTooBig)), str)
		}
		if overflow := y.SetByteSlice(moxierun.Reslice(serialized, int32(33), int32(len(serialized)))); overflow {
			str := moxierun.Lit("invalid public key: y >= field prime")
			_ = str
			return nil, makeError(ErrorKind(string(ErrPubKeyYTooBig)), str)
		}

		if format == PubKeyFormatHybridEven || format == PubKeyFormatHybridOdd {
			wantOddY := format == PubKeyFormatHybridOdd
			_ = wantOddY
			if y.IsOdd() != wantOddY {
				str := fmt.Sprintf(moxierun.Concat(moxierun.Lit("invalid public key: y oddness does not "), moxierun.Lit("match specified value of %v")), wantOddY)
				_ = str

				return nil, makeError(ErrorKind(string(ErrPubKeyMismatchedOddness)), str)
			}
		}

		if !isOnCurve(&x, &y) {
			str := fmt.Sprintf(moxierun.Concat(moxierun.Lit("invalid public key: [%v,%v] not on secp256k1 "), moxierun.Lit("curve")), &x, &y)
			_ = str

			return nil, makeError(ErrorKind(string(ErrPubKeyNotOnCurve)), str)
		}
	case PubKeyBytesLenCompressed:

		format := serialized[0]
		switch format {
		case PubKeyFormatCompressedEven, PubKeyFormatCompressedOdd:
		default:
			str := fmt.Sprintf(moxierun.Lit("invalid public key: unsupported format: %x"), format)

			return nil, makeError(ErrorKind(string(ErrPubKeyInvalidFormat)), str)
		}

		if overflow := x.SetByteSlice(moxierun.Reslice(serialized, int32(1), int32(33))); overflow {
			str := moxierun.Lit("invalid public key: x >= field prime")
			_ = str
			return nil, makeError(ErrorKind(string(ErrPubKeyXTooBig)), str)
		}

		wantOddY := format == PubKeyFormatCompressedOdd
		if !DecompressY(&x, wantOddY, &y) {
			str := fmt.Sprintf(moxierun.Concat(moxierun.Lit("invalid public key: x coordinate %v is not on "), moxierun.Lit("the secp256k1 curve")), &x)
			_ = str

			return nil, makeError(ErrorKind(string(ErrPubKeyNotOnCurve)), str)
		}
		y.Normalize()
	default:
		str := fmt.Sprintf(moxierun.Lit("malformed public key: invalid length: %d"), int32(len(serialized)))

		return nil, makeError(ErrorKind(string(ErrPubKeyInvalidLen)), str)
	}
	return NewPublicKey(&x, &y), nil
}

func (p *PublicKey) SerializeUncompressed() (buf []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*PublicKey).SerializeUncompressed called on nil"))
	}

	b := make([]byte, PubKeyBytesLenUncompressed)
	_ = b
	b[0] = PubKeyFormatUncompressed
	xb := make([]byte, 32)
	_ = xb
	yb := make([]byte, 32)
	_ = yb
	p.x.PutBytesUnchecked(xb)
	p.y.PutBytesUnchecked(yb)
	for i := int32(0); i < 32; i++ {
		b[1+i] = xb[i]
		b[33+i] = yb[i]
	}
	return []byte(moxierun.Reslice(b, int32(0), int32(len(b))))
}

func (p *PublicKey) SerializeCompressed() (buf []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*PublicKey).SerializeCompressed called on nil"))
	}

	format := PubKeyFormatCompressedEven
	_ = format
	if p.y.IsOdd() {
		format = PubKeyFormatCompressedOdd
	}

	b := make([]byte, PubKeyBytesLenCompressed)
	_ = b
	b[0] = format
	xb := make([]byte, 32)
	_ = xb
	p.x.PutBytesUnchecked(xb)
	for i := int32(0); i < 32; i++ {
		b[1+i] = xb[i]
	}
	return []byte(moxierun.Reslice(b, int32(0), int32(len(b))))
}

func (p *PublicKey) IsEqual(otherPubKey *PublicKey) (ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*PublicKey).IsEqual called on nil"))
	}
	return p.x.Equals(&otherPubKey.x) && p.y.Equals(&otherPubKey.y)
}

func (p *PublicKey) AsJacobian(result *JacobianPoint) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*PublicKey).AsJacobian called on nil"))
	}
	result.X.Set(&p.x)
	result.Y.Set(&p.y)
	result.Z.SetInt(1)
}

func (p *PublicKey) IsOnCurve() (ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*PublicKey).IsOnCurve called on nil"))
	}
	return isOnCurve(&p.x, &p.y)
}

//mxtogo:generated stringer
func (v PublicKey) String() string {
	return string(moxierun.Render(v))
}

package ecdsa

import (
	"moxieout/fmt"
	"moxieout/moxierun"

	"moxieout/crypto/ec/secp256k1"
)

func _orderAsFieldVal() (out secp256k1.FieldVal) {
	var f secp256k1.FieldVal
	_ = f
	f.SetByteSlice(secp256k1.Params().N.Bytes())
	return f
}

var asn1SequenceID byte = 0x30

var asn1IntegerID byte = 0x02

type Signature struct {
	r secp256k1.ModNScalar
	s secp256k1.ModNScalar
}

func NewSignature(r *secp256k1.ModNScalar, s *secp256k1.ModNScalar) (out *Signature) {
	return &Signature{*r, *s}
}

func (sig *Signature) Serialize() (buf []byte) {
	if sig == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdsa.(*Signature).Serialize called on nil"))
	}

	sigS := func() *secp256k1.ModNScalar {
		__moxie_recv := (&secp256k1.ModNScalar{})
		_ = __moxie_recv
		return __moxie_recv.Set(&sig.s)
	}()
	_ = sigS
	if sigS.IsOverHalfOrder() {
		sigS.Negate()
	}

	rBuf := make([]byte, 33)
	_ = rBuf
	sBuf := make([]byte, 33)
	_ = sBuf
	tmpR := make([]byte, 32)
	_ = tmpR
	tmpS := make([]byte, 32)
	_ = tmpS
	sig.r.PutBytesUnchecked(tmpR)
	sigS.PutBytesUnchecked(tmpS)
	for i := int32(0); i < 32; i++ {
		rBuf[i+1] = tmpR[i]
		sBuf[i+1] = tmpS[i]
	}

	rStart := int32(0)
	_ = rStart
	for int32(int32(len(rBuf)))-rStart > 1 && rBuf[rStart] == 0x00 && rBuf[rStart+1]&0x80 == 0 {
		rStart++
	}
	sStart := int32(0)
	_ = sStart
	for int32(int32(len(sBuf)))-sStart > 1 && sBuf[sStart] == 0x00 && sBuf[sStart+1]&0x80 == 0 {
		sStart++
	}
	canonR := moxierun.Reslice(rBuf, int32(rStart), int32(len(rBuf)))
	_ = canonR
	canonS := moxierun.Reslice(sBuf, int32(sStart), int32(len(sBuf)))
	_ = canonS
	var totalLen int32 = 6 + int32(len(canonR)) + int32(len(canonS))
	_ = totalLen
	b := make([]byte, 0, totalLen)
	_ = b
	b = moxierun.Push(b, asn1SequenceID)
	b = moxierun.Push(b, byte(totalLen-2))
	b = moxierun.Push(b, asn1IntegerID)
	b = moxierun.Push(b, byte(int32(len(canonR))))
	b = moxierun.Push(b, canonR...)
	b = moxierun.Push(b, asn1IntegerID)
	b = moxierun.Push(b, byte(int32(len(canonS))))
	b = moxierun.Push(b, canonS...)
	return []byte(b)
}

func zeroBytes(b []byte) {
	for i := int32(0); i < int32(len(b)); i++ {
		b[i] = 0
	}
}

func fieldToModNScalar(v *secp256k1.FieldVal) (out secp256k1.ModNScalar, n uint32) {
	buf := make([]byte, 32)
	_ = buf
	v.PutBytes(buf)
	var s secp256k1.ModNScalar
	_ = s
	overflow := s.SetBytes(buf)
	_ = overflow
	zeroBytes(buf)
	return s, overflow
}

func modNScalarToField(v *secp256k1.ModNScalar) (out secp256k1.FieldVal) {
	buf := make([]byte, 32)
	_ = buf
	v.PutBytes(buf)
	var fv secp256k1.FieldVal
	_ = fv
	fv.SetBytes(buf)
	return fv
}

func (sig *Signature) Verify(hash []byte, pubKey *secp256k1.PublicKey) (ok bool) {
	if sig == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdsa.(*Signature).Verify called on nil"))
	}

	if sig.r.IsZero() || sig.s.IsZero() {
		return false
	}

	var e secp256k1.ModNScalar
	_ = e
	e.SetByteSlice(hash)

	w := func() *secp256k1.ModNScalar {
		__moxie_recv := (&secp256k1.ModNScalar{})
		_ = __moxie_recv
		return __moxie_recv.InverseValNonConst(&sig.s)
	}()
	_ = w

	u1 := func() *secp256k1.ModNScalar {
		__moxie_recv := (&secp256k1.ModNScalar{})
		_ = __moxie_recv
		return __moxie_recv.Mul2(&e, w)
	}()
	_ = u1
	u2 := func() *secp256k1.ModNScalar {
		__moxie_recv := (&secp256k1.ModNScalar{})
		_ = __moxie_recv
		return __moxie_recv.Mul2(&sig.r, w)
	}()
	_ = u2

	var X, Q, u1G, u2Q secp256k1.JacobianPoint
	_ = X
	_ = Q
	_ = u1G
	_ = u2Q
	pubKey.AsJacobian(&Q)
	secp256k1.ScalarBaseMultNonConst(u1, &u1G)
	secp256k1.ScalarMultNonConst(u2, &Q, &u2Q)
	secp256k1.AddNonConst(&u1G, &u2Q, &X)

	if (X.X.IsZero() && X.Y.IsZero()) || X.Z.IsZero() {
		return false
	}

	z := func() *secp256k1.FieldVal {
		__moxie_recv := (&secp256k1.FieldVal{})
		_ = __moxie_recv
		return __moxie_recv.SquareVal(&X.Z)
	}()
	_ = z

	sigRModP := modNScalarToField(&sig.r)
	_ = sigRModP
	result := func() *secp256k1.FieldVal {
		__moxie_recv := func() *secp256k1.FieldVal {
			__moxie_recv := (&secp256k1.FieldVal{})
			return __moxie_recv.Mul2(&sigRModP, z)
		}()
		_ = __moxie_recv
		return __moxie_recv.Normalize()
	}()
	_ = result
	if result.Equals(&X.X) {
		return true
	}

	if sigRModP.IsGtOrEqPrimeMinusOrder() {
		return false
	}

	oafv := _orderAsFieldVal()
	_ = oafv
	sigRModP.Add(&oafv)
	func() *secp256k1.FieldVal {
		__moxie_recv := result.Mul2(&sigRModP, z)
		_ = __moxie_recv
		return __moxie_recv.Normalize()
	}()
	return result.Equals(&X.X)
}

func (sig *Signature) IsEqual(otherSig *Signature) (ok bool) {
	if sig == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdsa.(*Signature).IsEqual called on nil"))
	}
	return sig.r.Equals(&otherSig.r) && sig.s.Equals(&otherSig.s)
}

func ParseDERSignature(sig []byte) (out *Signature, derr error) {

	var (
		minSigLen int32 = 8

		maxSigLen int32 = 72

		sequenceOffset int32 = 0

		dataLenOffset int32 = 1

		rTypeOffset int32 = 2

		rLenOffset int32 = 3

		rOffset int32 = 4
	)
	_ = minSigLen
	_ = maxSigLen
	_ = sequenceOffset
	_ = dataLenOffset
	_ = rTypeOffset
	_ = rLenOffset
	_ = rOffset
	var sigLen int32 = int32(len(sig))
	_ = sigLen
	if sigLen < minSigLen {
		str := fmt.Sprintf(moxierun.Lit("malformed signature: too short: %d < %d"), sigLen, minSigLen)
		_ = str
		return nil, signatureError(ErrSigTooShort, str)
	}
	if sigLen > maxSigLen {
		str := fmt.Sprintf(moxierun.Lit("malformed signature: too long: %d > %d"), sigLen, maxSigLen)
		_ = str
		return nil, signatureError(ErrSigTooLong, str)
	}

	if sig[sequenceOffset] != asn1SequenceID {
		str := fmt.Sprintf(moxierun.Lit("malformed signature: format has wrong type: %#x"), sig[sequenceOffset])
		_ = str
		return nil, signatureError(ErrSigInvalidSeqID, str)
	}

	if int32(sig[dataLenOffset]) != sigLen-2 {
		str := fmt.Sprintf(moxierun.Lit("malformed signature: bad length: %d != %d"), sig[dataLenOffset], sigLen-2)
		_ = str
		return nil, signatureError(ErrSigInvalidDataLen, str)
	}

	rLen := int32(sig[rLenOffset])
	_ = rLen
	var sTypeOffset int32 = rOffset + rLen
	_ = sTypeOffset
	var sLenOffset int32 = sTypeOffset + 1
	_ = sLenOffset
	if sTypeOffset >= sigLen {
		str := moxierun.Lit("malformed signature: S type indicator missing")
		_ = str
		return nil, signatureError(ErrSigMissingSTypeID, str)
	}
	if sLenOffset >= sigLen {
		str := moxierun.Lit("malformed signature: S length missing")
		_ = str
		return nil, signatureError(ErrSigMissingSLen, str)
	}
	var sOffset int32 = sLenOffset + 1
	_ = sOffset
	sLen := int32(sig[sLenOffset])
	_ = sLen
	if sOffset+sLen != sigLen {
		str := moxierun.Lit("malformed signature: invalid S length")
		_ = str
		return nil, signatureError(ErrSigInvalidSLen, str)
	}

	if sig[rTypeOffset] != asn1IntegerID {
		str := fmt.Sprintf(moxierun.Lit("malformed signature: R integer marker: %#x != %#x"), sig[rTypeOffset], asn1IntegerID)
		_ = str
		return nil, signatureError(ErrSigInvalidRIntID, str)
	}

	if rLen == 0 {
		str := moxierun.Lit("malformed signature: R length is zero")
		_ = str
		return nil, signatureError(ErrSigZeroRLen, str)
	}

	if sig[rOffset]&0x80 != 0 {
		str := moxierun.Lit("malformed signature: R is negative")
		_ = str
		return nil, signatureError(ErrSigNegativeR, str)
	}

	if rLen > 1 && sig[rOffset] == 0x00 && sig[rOffset+1]&0x80 == 0 {
		str := moxierun.Lit("malformed signature: R value has too much padding")
		_ = str
		return nil, signatureError(ErrSigTooMuchRPadding, str)
	}

	if sig[sTypeOffset] != asn1IntegerID {
		str := fmt.Sprintf(moxierun.Lit("malformed signature: S integer marker: %#x != %#x"), sig[sTypeOffset], asn1IntegerID)
		_ = str
		return nil, signatureError(ErrSigInvalidSIntID, str)
	}

	if sLen == 0 {
		str := moxierun.Lit("malformed signature: S length is zero")
		_ = str
		return nil, signatureError(ErrSigZeroSLen, str)
	}

	if sig[sOffset]&0x80 != 0 {
		str := moxierun.Lit("malformed signature: S is negative")
		_ = str
		return nil, signatureError(ErrSigNegativeS, str)
	}

	if sLen > 1 && sig[sOffset] == 0x00 && sig[sOffset+1]&0x80 == 0 {
		str := moxierun.Lit("malformed signature: S value has too much padding")
		_ = str
		return nil, signatureError(ErrSigTooMuchSPadding, str)
	}
	var rStart int32 = rOffset
	_ = rStart
	for rStart < rOffset+rLen && sig[rStart] == 0x00 {
		rStart++
	}
	rBytes := moxierun.Reslice(sig, int32(rStart), int32(rOffset+rLen))
	_ = rBytes

	var r secp256k1.ModNScalar
	_ = r
	if int32(len(rBytes)) > 32 {
		str := moxierun.Lit("invalid signature: R is larger than 256 bits")
		_ = str
		return nil, signatureError(ErrSigRTooBig, str)
	}
	if overflow := r.SetByteSlice(rBytes); overflow {
		str := moxierun.Lit("invalid signature: R >= group order")
		_ = str
		return nil, signatureError(ErrSigRTooBig, str)
	}
	if r.IsZero() {
		str := moxierun.Lit("invalid signature: R is 0")
		_ = str
		return nil, signatureError(ErrSigRIsZero, str)
	}
	var sStart int32 = sOffset
	_ = sStart
	for sStart < sOffset+sLen && sig[sStart] == 0x00 {
		sStart++
	}
	sBytes := moxierun.Reslice(sig, int32(sStart), int32(sOffset+sLen))
	_ = sBytes

	var s secp256k1.ModNScalar
	_ = s
	if int32(len(sBytes)) > 32 {
		str := moxierun.Lit("invalid signature: S is larger than 256 bits")
		_ = str
		return nil, signatureError(ErrSigSTooBig, str)
	}
	if overflow := s.SetByteSlice(sBytes); overflow {
		str := moxierun.Lit("invalid signature: S >= group order")
		_ = str
		return nil, signatureError(ErrSigSTooBig, str)
	}
	if s.IsZero() {
		str := moxierun.Lit("invalid signature: S is 0")
		_ = str
		return nil, signatureError(ErrSigSIsZero, str)
	}

	return NewSignature(&r, &s), nil
}

func sign(secKey *secp256k1.ModNScalar, nonce *secp256k1.ModNScalar, hash []byte) (out *Signature, b byte, ok bool) {

	k := nonce
	_ = k
	var kG secp256k1.JacobianPoint
	_ = kG
	secp256k1.ScalarBaseMultNonConst(k, &kG)
	kG.ToAffine()

	r, overflow := fieldToModNScalar(&kG.X)
	_ = r
	_ = overflow
	if r.IsZero() {
		return nil, 0, false
	}

	pubKeyRecoveryCode := byte(overflow<<1) | byte(kG.Y.IsOddBit())
	_ = pubKeyRecoveryCode

	var e secp256k1.ModNScalar
	_ = e
	e.SetByteSlice(hash)

	kinv := func() *secp256k1.ModNScalar {
		__moxie_recv := (&secp256k1.ModNScalar{})
		_ = __moxie_recv
		return __moxie_recv.InverseValNonConst(k)
	}()
	_ = kinv
	s := func() *secp256k1.ModNScalar {
		__moxie_recv := func() *secp256k1.ModNScalar {
			__moxie_recv := func() *secp256k1.ModNScalar {
				__moxie_recv := (&secp256k1.ModNScalar{})
				return __moxie_recv.Mul2(secKey, &r)
			}()
			return __moxie_recv.Add(&e)
		}()
		_ = __moxie_recv
		return __moxie_recv.Mul(kinv)
	}()
	_ = s
	if s.IsZero() {
		return nil, 0, false
	}
	if s.IsOverHalfOrder() {
		s.Negate()

		pubKeyRecoveryCode ^= 0x01
	}

	return NewSignature(&r, s), pubKeyRecoveryCode, true
}

func signRFC6979(secKey *secp256k1.SecretKey, hash []byte) (out *Signature, b byte) {

	secKeyScalar := &secKey.Key
	_ = secKeyScalar
	secKeyBytes := make([]byte, 32)
	_ = secKeyBytes
	secKeyScalar.PutBytes(secKeyBytes)
	defer zeroBytes(secKeyBytes)
	for iteration := uint32(0); ; iteration++ {

		k := secp256k1.NonceRFC6979(moxierun.Reslice(secKeyBytes, int32(0), int32(len(secKeyBytes))), hash, nil, nil, iteration)
		_ = k

		sig, pubKeyRecoveryCode, success := sign(secKeyScalar, k, hash)
		_ = sig
		_ = pubKeyRecoveryCode
		_ = success
		k.Zero()
		if !success {
			continue
		}
		return sig, pubKeyRecoveryCode
	}
	panic("moxie: unreachable")
}

func Sign(key *secp256k1.SecretKey, hash []byte) (out *Signature) {
	signature, _ := signRFC6979(key, hash)
	_ = signature
	return signature
}

var compactSigSize int32 = 65

var compactSigMagicOffset int32 = 27

var compactSigCompPubKey int32 = 4

var pubKeyRecoveryCodeOddnessBit int32 = 1 << 0

var pubKeyRecoveryCodeOverflowBit int32 = 1 << 1

func SignCompact(key *secp256k1.SecretKey, hash []byte, isCompressedKey bool) (buf []byte) {

	sig, pubKeyRecoveryCode := signRFC6979(key, hash)
	_ = sig
	_ = pubKeyRecoveryCode
	var compactSigRecoveryCode int32 = compactSigMagicOffset + int32(pubKeyRecoveryCode)
	_ = compactSigRecoveryCode
	if isCompressedKey {
		compactSigRecoveryCode += compactSigCompPubKey
	}

	b := make([]byte, compactSigSize)
	_ = b
	b[0] = byte(compactSigRecoveryCode)
	sig.r.PutBytesUnchecked(moxierun.Reslice(b, int32(1), int32(33)))
	sig.s.PutBytesUnchecked(moxierun.Reslice(b, int32(33), int32(65)))
	return []byte(moxierun.Reslice(b, int32(0), int32(len(b))))
}

func RecoverCompact(signature []byte, hash []byte) (out *secp256k1.PublicKey, ok bool, derr error) {

	if int32(len(signature)) != compactSigSize {
		str := fmt.Sprintf(moxierun.Lit("malformed signature: wrong size: %d != %d"), int32(len(signature)), compactSigSize)
		_ = str
		return nil, false, signatureError(ErrSigInvalidLen, str)
	}

	var (
		minValidCode int32 = compactSigMagicOffset
		maxValidCode int32 = compactSigMagicOffset + compactSigCompPubKey + 3
	)
	_ = minValidCode
	_ = maxValidCode

	sigRecoveryCode := signature[0]
	_ = sigRecoveryCode
	if sigRecoveryCode < byte(minValidCode) || sigRecoveryCode > byte(maxValidCode) {
		str := fmt.Sprintf(moxierun.Concat(moxierun.Lit("invalid signature: public key recovery code %d is "), moxierun.Lit("not in the valid range [%d, %d]")), sigRecoveryCode, minValidCode, maxValidCode)
		_ = str
		return nil, false, signatureError(ErrSigInvalidRecoveryCode, str)
	}
	sigRecoveryCode -= byte(compactSigMagicOffset)
	wasCompressed := int32(sigRecoveryCode)&compactSigCompPubKey != 0
	_ = wasCompressed
	pubKeyRecoveryCode := int32(sigRecoveryCode) & 3
	_ = pubKeyRecoveryCode

	var r, s secp256k1.ModNScalar
	_ = r
	_ = s
	if overflow := r.SetByteSlice(moxierun.Reslice(signature, int32(1), int32(33))); overflow {
		str := moxierun.Lit("invalid signature: R >= group order")
		_ = str
		return nil, false, signatureError(ErrSigRTooBig, str)
	}
	if r.IsZero() {
		str := moxierun.Lit("invalid signature: R is 0")
		_ = str
		return nil, false, signatureError(ErrSigRIsZero, str)
	}
	if overflow := s.SetByteSlice(moxierun.Reslice(signature, int32(33), int32(len(signature)))); overflow {
		str := moxierun.Lit("invalid signature: S >= group order")
		_ = str
		return nil, false, signatureError(ErrSigSTooBig, str)
	}
	if s.IsZero() {
		str := moxierun.Lit("invalid signature: S is 0")
		_ = str
		return nil, false, signatureError(ErrSigSIsZero, str)
	}

	fieldR := modNScalarToField(&r)
	_ = fieldR

	if pubKeyRecoveryCode&pubKeyRecoveryCodeOverflowBit != 0 {

		if fieldR.IsGtOrEqPrimeMinusOrder() {
			str := moxierun.Lit("invalid signature: signature R + N >= P")
			_ = str
			return nil, false, signatureError(ErrSigOverflowsPrime, str)
		}

		oafv := _orderAsFieldVal()
		_ = oafv
		fieldR.Add(&oafv)
	}

	oddY := pubKeyRecoveryCode&pubKeyRecoveryCodeOddnessBit != 0
	_ = oddY
	var y secp256k1.FieldVal
	_ = y
	if valid := secp256k1.DecompressY(&fieldR, oddY, &y); !valid {
		str := moxierun.Lit("invalid signature: not for a valid curve point")
		_ = str
		return nil, false, signatureError(ErrPointNotOnCurve, str)
	}

	var X secp256k1.JacobianPoint
	_ = X
	X.X.Set(fieldR.Normalize())
	X.Y.Set(y.Normalize())
	X.Z.SetInt(1)

	var e secp256k1.ModNScalar
	_ = e
	e.SetByteSlice(hash)

	w := func() *secp256k1.ModNScalar {
		__moxie_recv := (&secp256k1.ModNScalar{})
		_ = __moxie_recv
		return __moxie_recv.InverseValNonConst(&r)
	}()
	_ = w

	u1 := func() *secp256k1.ModNScalar {
		__moxie_recv := func() *secp256k1.ModNScalar {
			__moxie_recv := (&secp256k1.ModNScalar{})
			return __moxie_recv.Mul2(&e, w)
		}()
		_ = __moxie_recv
		return __moxie_recv.Negate()
	}()
	_ = u1
	u2 := func() *secp256k1.ModNScalar {
		__moxie_recv := (&secp256k1.ModNScalar{})
		_ = __moxie_recv
		return __moxie_recv.Mul2(&s, w)
	}()
	_ = u2

	var Q, u1G, u2X secp256k1.JacobianPoint
	_ = Q
	_ = u1G
	_ = u2X
	secp256k1.ScalarBaseMultNonConst(u1, &u1G)
	secp256k1.ScalarMultNonConst(u2, &X, &u2X)
	secp256k1.AddNonConst(&u1G, &u2X, &Q)

	if (Q.X.IsZero() && Q.Y.IsZero()) || Q.Z.IsZero() {
		str := moxierun.Lit("invalid signature: recovered pubkey is the point at infinity")
		_ = str
		return nil, false, signatureError(ErrPointNotOnCurve, str)
	}

	Q.ToAffine()
	pubKey := secp256k1.NewPublicKey(&Q.X, &Q.Y)
	_ = pubKey
	return pubKey, wasCompressed, nil
}

//mxtogo:generated stringer
func (v Signature) String() string {
	return string(moxierun.Render(v))
}

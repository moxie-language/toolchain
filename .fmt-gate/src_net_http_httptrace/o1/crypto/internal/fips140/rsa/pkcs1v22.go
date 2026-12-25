package rsa

import (
	"moxieout/bytes"
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/drbg"
	"moxieout/crypto/internal/fips140/sha256"
	"moxieout/crypto/internal/fips140/sha3"
	"moxieout/crypto/internal/fips140/sha512"
	"moxieout/crypto/internal/fips140/subtle"
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

func incCounter(c []byte) {
	if c[3]++; c[3] != 0 {
		return
	}
	if c[2]++; c[2] != 0 {
		return
	}
	if c[1]++; c[1] != 0 {
		return
	}
	c[0]++
}

func mgf1XOR(out []byte, hasher hash.Hash, seed []byte) {
	mgf1XORAt(out, 0, int32(len(out)), hasher, seed)
}

func mgf1XORAt(out []byte, off int32, n int32, hasher hash.Hash, seed []byte) {
	counter := make([]byte, 4)
	_ = counter
	var digest []byte
	_ = digest
	done := int32(0)
	_ = done
	for done < n {
		hasher.Reset()
		hasher.Write(seed)
		hasher.Write(moxierun.Reslice(counter, int32(0), int32(4)))
		digest = hasher.Sum(moxierun.Resize(digest, 0))
		for i := int32(0); i < int32(len(digest)) && done < n; i++ {
			out[off+done] ^= digest[i]
			done++
		}
		incCounter(counter)
	}
}

func emsaPSSEncode(mHash []byte, emBits int32, salt []byte, hasher hash.Hash) (ret0 []byte, ret1 error) {

	hLen := hasher.Size()
	_ = hLen
	var sLen int32 = int32(len(salt))
	_ = sLen
	emLen := (emBits + 7) / 8
	_ = emLen

	if int32(len(mHash)) != hLen {
		return nil, errors.New(moxierun.Lit("crypto/rsa: input must be hashed with given hash"))
	}

	if emLen < hLen+sLen+2 {
		return nil, ErrMessageTooLong
	}
	em := make([]byte, emLen)
	_ = em
	psLen := emLen - sLen - hLen - 2
	_ = psLen

	db := moxierun.Resize(em, psLen+1+sLen)
	_ = db
	h := moxierun.Reslice(em, int32(psLen+1+sLen), int32(emLen-1))
	_ = h

	prefix := make([]byte, 8)
	_ = prefix
	hasher.Reset()
	hasher.Write(prefix)
	hasher.Write(mHash)
	hasher.Write(salt)
	h = hasher.Sum(moxierun.Resize(h, 0))

	mxutil.CopyAt(em, psLen+1+sLen, h)

	db[psLen] = 0x01
	mxutil.CopyAt(db, psLen+1, salt)

	mgf1XORAt(em, 0, int32(len(db)), hasher, h)

	db[0] &= 0xff >> (8*emLen - emBits)

	em[emLen-1] = 0xbc

	return []byte(em), nil
}

var pssSaltLengthAutodetect int32 = -1

func emsaPSSVerify(mHash []byte, em []byte, emBits int32, sLen int32, hasher hash.Hash) (ret0 error) {

	hLen := hasher.Size()
	_ = hLen
	emLen := (emBits + 7) / 8
	_ = emLen
	if emLen != int32(len(em)) {
		return errors.New(moxierun.Lit("rsa: internal error: inconsistent length"))
	}

	if hLen != int32(len(mHash)) {
		return ErrVerification
	}

	if emLen < hLen+sLen+2 {
		return ErrVerification
	}

	if em[emLen-1] != 0xbc {
		return ErrVerification
	}

	h := moxierun.Reslice(em, int32(emLen-hLen-1), int32(emLen-1))
	_ = h

	var bitMask byte = 0xff >> (8*emLen - emBits)
	_ = bitMask
	if em[0] & ^bitMask != 0 {
		return ErrVerification
	}

	mgf1XORAt(em, 0, emLen-hLen-1, hasher, h)
	db := moxierun.Resize(em, emLen-hLen-1)
	_ = db

	db[0] &= bitMask

	if sLen == pssSaltLengthAutodetect {
		idx := bytes.IndexByte(db, 0x01)
		_ = idx
		if idx < 0 {
			return ErrVerification
		}
		sLen = int32(len(db)) - idx - 1
	}

	if sLen > hLen {
		fips140.RecordNonApproved()
	}

	psLen := emLen - hLen - sLen - 2
	_ = psLen
	for ei := int32(0); ei < psLen; ei++ {
		if db[ei] != 0x00 {
			return ErrVerification
		}
	}
	if db[psLen] != 0x01 {
		return ErrVerification
	}

	salt := moxierun.Reslice(db, int32(int32(len(db))-sLen), int32(len(db)))
	_ = salt

	hasher.Reset()
	prefix := make([]byte, 8)
	_ = prefix
	hasher.Write(prefix)
	hasher.Write(mHash)
	hasher.Write(salt)
	h0 := hasher.Sum(nil)
	_ = h0

	if !bytes.Equal(h0, h) {
		return ErrVerification
	}
	return nil
}

func PSSMaxSaltLength(pub *PublicKey, hasher hash.Hash) (ret0 int32, ret1 error) {
	saltLength := (pub.N.BitLen()-1+7)/8 - 2 - hasher.Size()
	_ = saltLength
	if saltLength < 0 {
		return 0, ErrMessageTooLong
	}

	if fips140.Enabled && saltLength > hasher.Size() {
		return hasher.Size(), nil
	}
	return saltLength, nil
}

func SignPSS(rand io.Reader, priv *PrivateKey, hasher hash.Hash, hashed []byte, saltLength int32) (ret0 []byte, ret1 error) {
	fipsSelfTest()
	fips140.RecordApproved()
	checkApprovedHash(hasher)

	if saltLength < 0 {
		return nil, errors.New(moxierun.Lit("crypto/rsa: salt length cannot be negative"))
	}

	if saltLength > hasher.Size() {
		fips140.RecordNonApproved()
	}
	salt := make([]byte, saltLength)
	_ = salt
	if readErr := drbg.ReadWithReaderDeterministic(rand, salt); readErr != nil {
		return nil, readErr
	}
	emBits := priv.pub.N.BitLen() - 1
	_ = emBits
	em, err := emsaPSSEncode(hashed, emBits, salt, hasher)
	_ = em
	_ = err
	if err != nil {
		return nil, err
	}

	if emLen, k := int32(int32(len(em))), priv.pub.Size(); emLen < k {
		emNew := make([]byte, k)
		_ = emNew
		mxutil.CopyAt(emNew, k-emLen, em)
		em = emNew
	}
	return decrypt(priv, em, withCheck)
}

func VerifyPSS(pub *PublicKey, hasher hash.Hash, digest []byte, sig []byte) (ret0 error) {
	return verifyPSS(pub, hasher, digest, sig, pssSaltLengthAutodetect)
}

func VerifyPSSWithSaltLength(pub *PublicKey, hasher hash.Hash, digest []byte, sig []byte, saltLength int32) (ret0 error) {
	if saltLength < 0 {
		return errors.New(moxierun.Lit("crypto/rsa: salt length cannot be negative"))
	}
	return verifyPSS(pub, hasher, digest, sig, saltLength)
}

func verifyPSS(pub *PublicKey, hasher hash.Hash, digest []byte, sig []byte, saltLength int32) (ret0 error) {
	fipsSelfTest()
	fips140.RecordApproved()
	checkApprovedHash(hasher)
	if fipsApproved, pubErr := checkPublicKey(pub); pubErr != nil {
		return pubErr
	} else if !fipsApproved {
		fips140.RecordNonApproved()
	}
	if int32(len(sig)) != pub.Size() {
		return ErrVerification
	}
	emBits := pub.N.BitLen() - 1
	_ = emBits
	emLen := (emBits + 7) / 8
	_ = emLen
	em, err := encrypt(pub, sig)
	_ = em
	_ = err
	if err != nil {
		return ErrVerification
	}

	off := int32(0)
	_ = off
	for int32(len(em))-off > emLen && int32(len(em))-off > 0 {
		if em[off] != 0 {
			return ErrVerification
		}
		off++
	}
	return emsaPSSVerify(digest, moxierun.Reslice(em, int32(off), int32(len(em))), emBits, saltLength, hasher)
}

func checkApprovedHash(hasher hash.Hash) {
	switch hasher.(type) {
	case *sha256.Digest, *sha512.Digest, *sha3.Digest:
	default:
		fips140.RecordNonApproved()
	}
}

func EncryptOAEP(hasher hash.Hash, mgfHash hash.Hash, random io.Reader, pub *PublicKey, msg []byte, label []byte) (ret0 []byte, ret1 error) {

	fipsSelfTest()
	fips140.RecordApproved()
	checkApprovedHash(hasher)
	if fipsApproved, err := checkPublicKey(pub); err != nil {
		return nil, err
	} else if !fipsApproved {
		fips140.RecordNonApproved()
	}
	k := pub.Size()
	_ = k
	if int32(len(msg)) > k-2*hasher.Size()-2 {
		return nil, ErrMessageTooLong
	}
	hasher.Reset()
	hasher.Write(label)
	lHash := hasher.Sum(nil)
	_ = lHash
	em := make([]byte, k)
	_ = em
	hLen := hasher.Size()
	_ = hLen
	seedOff := int32(1)
	_ = seedOff
	dbOff := 1 + hLen
	_ = dbOff

	mxutil.CopyAt(em, dbOff, lHash)
	em[k-int32(len(msg))-1] = 1
	mxutil.CopyAt(em, k-int32(len(msg)), msg)
	seed := make([]byte, hLen)
	_ = seed
	if err := drbg.ReadWithReaderDeterministic(random, seed); err != nil {
		return nil, err
	}
	mxutil.CopyAt(em, seedOff, seed)

	mgf1XORAt(em, dbOff, k-dbOff, mgfHash, seed)
	mgf1XORAt(em, seedOff, hLen, mgfHash, moxierun.Reslice(em, int32(dbOff), int32(k)))
	return encrypt(pub, em)
}

func DecryptOAEP(hasher hash.Hash, mgfHash hash.Hash, priv *PrivateKey, ciphertext []byte, label []byte) (ret0 []byte, ret1 error) {
	fipsSelfTest()
	fips140.RecordApproved()
	checkApprovedHash(hasher)
	k := priv.pub.Size()
	_ = k
	if int32(len(ciphertext)) > k || k < hasher.Size()*2+2 {
		return nil, ErrDecryption
	}
	em, err := decrypt(priv, ciphertext, noCheck)
	_ = em
	_ = err
	if err != nil {
		return nil, err
	}
	hasher.Reset()
	hasher.Write(label)
	lHash := hasher.Sum(nil)
	_ = lHash
	firstByteIsZero := subtle.ConstantTimeByteEq(em[0], 0)
	_ = firstByteIsZero
	seed := moxierun.Reslice(em, int32(1), int32(hasher.Size()+1))
	_ = seed
	db := moxierun.Reslice(em, int32(hasher.Size()+1), int32(len(em)))
	_ = db
	mgf1XOR(seed, mgfHash, db)
	mgf1XOR(db, mgfHash, seed)
	lHash2 := moxierun.Reslice(db, int32(0), int32(hasher.Size()))
	_ = lHash2

	lHash2Good := subtle.ConstantTimeCompare(lHash, lHash2)
	_ = lHash2Good

	var lookingForIndex, index, invalid int32
	_ = lookingForIndex
	_ = index
	_ = invalid
	lookingForIndex = 1
	rest := moxierun.Reslice(db, int32(hasher.Size()), int32(len(db)))
	_ = rest
	for i := int32(0); i < int32(len(rest)); i++ {
		equals0 := subtle.ConstantTimeByteEq(rest[i], 0)
		_ = equals0
		equals1 := subtle.ConstantTimeByteEq(rest[i], 1)
		_ = equals1
		index = subtle.ConstantTimeSelect(lookingForIndex&equals1, i, index)
		lookingForIndex = subtle.ConstantTimeSelect(equals1, 0, lookingForIndex)
		invalid = subtle.ConstantTimeSelect(lookingForIndex&^equals0, 1, invalid)
	}
	if firstByteIsZero&lHash2Good&^invalid&^lookingForIndex != 1 {
		return nil, ErrDecryption
	}
	return []byte(moxierun.Reslice(rest, int32(index+1), int32(len(rest)))), nil
}

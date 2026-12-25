package rsa

import (
	"moxieout/crypto/internal/fips140/rsa"
	"moxieout/crypto/internal/fips140only"
	"moxieout/crypto/internal/randutil"
	"moxieout/crypto/subtle"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxierun"
)

type PKCS1v15DecryptOptions struct {
	SessionKeyLen int32
}

func (o *PKCS1v15DecryptOptions) DecrypterOption() {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rsa.(*PKCS1v15DecryptOptions).DecrypterOption called on nil"))
	}
}

func EncryptPKCS1v15(random io.Reader, pub *PublicKey, msg []byte) (b []byte, derr error) {
	if fips140only.Enabled {
		return nil, errors.New(moxierun.Lit("crypto/rsa: use of PKCS#1 v1.5 encryption is not allowed in FIPS 140-only mode"))
	}
	if err4 := checkPublicKeySize(pub); err4 != nil {
		return nil, err4
	}
	randutil.MaybeReadByte(random)
	k := pub.Size()
	_ = k
	if int32(len(msg)) > k-11 {
		return nil, ErrMessageTooLong
	}

	em := make([]byte, k)
	_ = em
	em[1] = 2
	ps, mm := moxierun.Reslice(em, int32(2), int32(int32(len(em))-int32(len(msg))-1)), moxierun.Reslice(em, int32(int32(len(em))-int32(len(msg))), int32(len(em)))
	_ = ps
	_ = mm
	err3 := nonZeroRandomBytes(ps, random)
	_ = err3
	if err3 != nil {
		return nil, err3
	}
	em[int32(len(em))-int32(len(msg))-1] = 0
	copy(mm, msg)
	fk, err2 := fipsPublicKey(pub)
	_ = fk
	_ = err2
	if err2 != nil {
		return nil, err2
	}
	return rsa.Encrypt(fk, em)
}

func DecryptPKCS1v15(random io.Reader, priv *PrivateKey, ciphertext []byte) (b []byte, derr error) {
	if err4 := checkPublicKeySize(&priv.PublicKey); err4 != nil {
		return nil, err4
	}
	valid, out2, index, err3 := decryptPKCS1v15(priv, ciphertext)
	_ = valid
	_ = out2
	_ = index
	_ = err3
	if err3 != nil {
		return nil, err3
	}
	if valid == 0 {
		return nil, ErrDecryption
	}
	return []byte(moxierun.Reslice(out2, int32(index), int32(len(out2)))), nil
}

func DecryptPKCS1v15SessionKey(random io.Reader, priv *PrivateKey, ciphertext []byte, key []byte) (derr error) {
	if err2 := checkPublicKeySize(&priv.PublicKey); err2 != nil {
		return err2
	}
	k := priv.Size()
	_ = k
	if k-(int32(len(key))+3+8) < 0 {
		return ErrDecryption
	}
	valid, em, index, err1 := decryptPKCS1v15(priv, ciphertext)
	_ = valid
	_ = em
	_ = index
	_ = err1
	if err1 != nil {
		return err1
	}
	if int32(len(em)) != k {

		return ErrDecryption
	}
	valid &= subtle.ConstantTimeEq(int32(int32(len(em))-index), int32(int32(len(key))))
	subtle.ConstantTimeCopy(valid, key, moxierun.Reslice(em, int32(int32(len(em))-int32(len(key))), int32(len(em))))
	return nil
}

func decryptPKCS1v15(priv *PrivateKey, ciphertext []byte) (valid int32, em []byte, index int32, err error) {
	if fips140only.Enabled {
		return 0, nil, 0, errors.New(moxierun.Lit("crypto/rsa: use of PKCS#1 v1.5 encryption is not allowed in FIPS 140-only mode"))
	}
	k := priv.Size()
	_ = k
	if k < 11 {
		err = ErrDecryption
		return 0, nil, 0, err
	}
	{
		fk, err1 := fipsPrivateKey(priv)
		_ = fk
		_ = err1
		if err1 != nil {
			return 0, nil, 0, err1
		}
		em, err1 = rsa.DecryptWithoutCheck(fk, ciphertext)
		if err1 != nil {
			return 0, nil, 0, ErrDecryption
		}
	}
	firstByteIsZero := subtle.ConstantTimeByteEq(em[0], 0)
	_ = firstByteIsZero
	secondByteIsTwo := subtle.ConstantTimeByteEq(em[1], 2)
	_ = secondByteIsTwo
	var lookingForIndex int32 = 1
	_ = lookingForIndex
	for i := int32(2); i < int32(len(em)); i++ {
		equals0 := subtle.ConstantTimeByteEq(em[i], 0)
		_ = equals0
		index = subtle.ConstantTimeSelect(lookingForIndex&equals0, i, index)
		lookingForIndex = subtle.ConstantTimeSelect(equals0, 0, lookingForIndex)
	}

	validPS := subtle.ConstantTimeLessOrEq(2+8, index)
	_ = validPS
	valid = firstByteIsZero & secondByteIsTwo & (^lookingForIndex & 1) & validPS
	index = subtle.ConstantTimeSelect(valid, index+1, 0)
	return valid, []byte(em), index, nil
}

func nonZeroRandomBytes(s []byte, random io.Reader) (err error) {
	_, err = io.ReadFull(random, s)
	if err != nil {
		return
	}
	for i := int32(0); i < int32(len(s)); i++ {
		for s[i] == 0 {
			_, err = io.ReadFullIntoN(random, s, i, 1)
			if err != nil {
				return
			}

			s[i] ^= 0x42
		}
	}
	return
}

//mxtogo:generated stringer
func (v PKCS1v15DecryptOptions) String() string {
	return string(moxierun.Render(v))
}

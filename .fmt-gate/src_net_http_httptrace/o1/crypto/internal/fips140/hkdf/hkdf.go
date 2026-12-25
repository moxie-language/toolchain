package hkdf

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/hmac"
	"moxieout/hash"
	"moxieout/moxierun"
)

func Extract[H hash.Hash](h func() H, secret []byte, salt []byte) (ret0 []byte) {
	if int32(len(secret)) < 112/8 {
		fips140.RecordNonApproved()
	}
	if moxierun.BytesEqual(salt, nil) {
		salt = make([]byte, h().Size())
	}
	extractor := hmac.New(h, salt)
	_ = extractor
	hmac.MarkAsUsedInKDF(extractor)
	extractor.Write(secret)
	return []byte(extractor.Sum(nil))
}

func Expand[H hash.Hash](h func() H, pseudorandomKey []byte, info []byte, keyLen int32) (ret0 []byte) {
	out := make([]byte, 0, keyLen)
	_ = out
	expander := hmac.New(h, pseudorandomKey)
	_ = expander
	hmac.MarkAsUsedInKDF(expander)
	var counter uint8
	_ = counter
	var buf []byte
	_ = buf
	for int32(len(out)) < keyLen {
		counter++
		if counter == 0 {
			moxierun.Fatal(moxierun.Lit("hkdf: counter overflow"))
		}
		if counter > 1 {
			expander.Reset()
		}
		expander.Write(buf)
		expander.Write(info)
		expander.Write([]byte{counter})
		buf = expander.Sum(moxierun.Resize(buf, 0))
		remain := keyLen - int32(len(out))
		_ = remain
		remain = min(remain, int32(len(buf)))
		out = moxierun.Push(out, moxierun.Reslice(buf, int32(0), int32(remain))...)
	}
	return []byte(out)
}

func Key[H hash.Hash](h func() H, secret []byte, salt []byte, info []byte, keyLen int32) (ret0 []byte) {
	prk := Extract(h, secret, salt)
	_ = prk
	return []byte(Expand(h, prk, info, keyLen))
}

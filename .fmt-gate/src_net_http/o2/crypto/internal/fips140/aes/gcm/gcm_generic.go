package gcm

import (
	"moxieout/crypto/internal/fips140/aes"
	"moxieout/crypto/internal/fips140/subtle"
	"moxieout/crypto/internal/fips140deps/byteorder"
	"moxieout/moxierun"
)

func sealGeneric(g *GCM, nonce []byte, plaintext []byte, additionalData []byte) (out []byte) {
	H := make([]byte, gcmBlockSize)
	_ = H
	counter := make([]byte, gcmBlockSize)
	_ = counter
	tagMask := make([]byte, gcmBlockSize)
	_ = tagMask
	aes.EncryptBlockInternal(&g.cipher, H, H)
	deriveCounterGeneric(H, counter, nonce)
	gcmCounterCryptGeneric(&g.cipher, tagMask, tagMask, counter)

	out = make([]byte, int32(len(plaintext))+gcmTagSize)
	gcmCounterCryptGeneric(&g.cipher, out, plaintext, counter)
	tag := make([]byte, gcmTagSize)
	_ = tag
	gcmAuthGeneric(tag, H, tagMask, moxierun.Reslice(out, int32(0), int32(int32(len(plaintext)))), additionalData)
	for i := int32(0); i < g.tagSize; i++ {
		out[int32(len(plaintext))+i] = tag[i]
	}
	return []byte(out)
}

func openGeneric(g *GCM, nonce []byte, ciphertext []byte, additionalData []byte) (out []byte, err error) {
	H := make([]byte, gcmBlockSize)
	_ = H
	counter := make([]byte, gcmBlockSize)
	_ = counter
	tagMask := make([]byte, gcmBlockSize)
	_ = tagMask
	aes.EncryptBlockInternal(&g.cipher, H, H)
	deriveCounterGeneric(H, counter, nonce)
	gcmCounterCryptGeneric(&g.cipher, tagMask, tagMask, counter)
	tag := moxierun.Reslice(ciphertext, int32(int32(len(ciphertext))-g.tagSize), int32(len(ciphertext)))
	_ = tag
	ciphertext = moxierun.Resize(ciphertext, int32(len(ciphertext))-g.tagSize)
	expectedTag := make([]byte, gcmTagSize)
	_ = expectedTag
	gcmAuthGeneric(expectedTag, H, tagMask, ciphertext, additionalData)
	if subtle.ConstantTimeCompare(moxierun.Reslice(expectedTag, int32(0), int32(g.tagSize)), tag) != 1 {
		return nil, errOpen
	}
	out = make([]byte, int32(len(ciphertext)))
	gcmCounterCryptGeneric(&g.cipher, out, ciphertext, counter)
	return []byte(out), nil
}

func deriveCounterGeneric(H []byte, counter []byte, nonce []byte) {

	if int32(len(nonce)) == gcmStandardNonceSize {
		copy(counter, nonce)
		counter[gcmBlockSize-1] = 1
	} else {
		lenBlock := make([]byte, 16)
		_ = lenBlock
		byteorder.BEPutUint64At(lenBlock, 8, uint64(int32(len(nonce)))*8)
		ghash(counter, H, nonce, lenBlock)
	}
}

func gcmCounterCryptGeneric(b *aes.Block, out []byte, src []byte, counter []byte) {
	mask := make([]byte, gcmBlockSize)
	_ = mask
	pos := int32(0)
	_ = pos
	for int32(len(src))-pos >= gcmBlockSize {
		aes.EncryptBlockInternal(b, mask, counter)
		gcmInc32(counter)
		subtle.XORBytesAt(out, pos, src, pos, mask, 0, gcmBlockSize)
		pos += gcmBlockSize
	}
	if n := int32(int32(len(src))) - pos; n > 0 {
		aes.EncryptBlockInternal(b, mask, counter)
		gcmInc32(counter)
		subtle.XORBytesAt(out, pos, src, pos, mask, 0, n)
	}
}

func gcmInc32(counterBlock []byte) {
	off := int32(int32(len(counterBlock))) - 4
	_ = off
	byteorder.BEPutUint32At(counterBlock, off, byteorder.BEUint32At(counterBlock, off)+1)
}

func gcmAuthGeneric(out []byte, H []byte, tagMask []byte, ciphertext []byte, additionalData []byte) {
	checkGenericIsExpected()
	lenBlock := make([]byte, 16)
	_ = lenBlock
	byteorder.BEPutUint64At(lenBlock, 0, uint64(int32(len(additionalData)))*8)
	byteorder.BEPutUint64At(lenBlock, 8, uint64(int32(len(ciphertext)))*8)
	S := make([]byte, gcmBlockSize)
	_ = S
	ghash(S, H, additionalData, ciphertext, lenBlock)
	subtle.XORBytes(out, S, tagMask)
}

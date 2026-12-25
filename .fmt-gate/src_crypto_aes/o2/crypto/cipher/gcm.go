package cipher

import (
	"moxieout/crypto/internal/fips140/aes"
	"moxieout/crypto/internal/fips140/aes/gcm"
	"moxieout/crypto/internal/fips140only"
	"moxieout/crypto/subtle"
	"moxieout/errors"
	"moxieout/internal/byteorder"
	"moxieout/moxierun"
)

var gcmBlockSize int32 = 16

var gcmStandardNonceSize int32 = 12

var gcmTagSize int32 = 16

var gcmMinimumTagSize int32 = 12

func NewGCM(cipher Block) (mode AEAD, err error) {
	if fips140only.Enabled {
		return nil, errors.New(moxierun.Lit("crypto/cipher: use of GCM with arbitrary IVs is not allowed in FIPS 140-only mode, use NewGCMWithRandomNonce"))
	}
	return newGCM(cipher, gcmStandardNonceSize, gcmTagSize)
}

func NewGCMWithNonceSize(cipher Block, size int32) (mode AEAD, err error) {
	if fips140only.Enabled {
		return nil, errors.New(moxierun.Lit("crypto/cipher: use of GCM with arbitrary IVs is not allowed in FIPS 140-only mode, use NewGCMWithRandomNonce"))
	}
	return newGCM(cipher, size, gcmTagSize)
}

func NewGCMWithTagSize(cipher Block, tagSize int32) (mode AEAD, err error) {
	if fips140only.Enabled {
		return nil, errors.New(moxierun.Lit("crypto/cipher: use of GCM with arbitrary IVs is not allowed in FIPS 140-only mode, use NewGCMWithRandomNonce"))
	}
	return newGCM(cipher, gcmStandardNonceSize, tagSize)
}

func newGCM(cipher Block, nonceSize int32, tagSize int32) (mode AEAD, rerr error) {
	c, ok := cipher.(*aes.Block)
	_ = c
	_ = ok
	if !ok {
		if fips140only.Enabled {
			return nil, errors.New(moxierun.Lit("crypto/cipher: use of GCM with non-AES ciphers is not allowed in FIPS 140-only mode"))
		}
		return newGCMFallback(cipher, nonceSize, tagSize)
	}

	g, err := gcm.New(c, nonceSize, tagSize)
	_ = g
	_ = err
	if err != nil {
		return nil, err
	}
	return g, nil
}

func NewGCMWithRandomNonce(cipher Block) (mode AEAD, rerr error) {
	c, ok := cipher.(*aes.Block)
	_ = c
	_ = ok
	if !ok {
		return nil, errors.New(moxierun.Lit("cipher: NewGCMWithRandomNonce requires aes.Block"))
	}
	g, err := gcm.New(c, gcmStandardNonceSize, gcmTagSize)
	_ = g
	_ = err
	if err != nil {
		return nil, err
	}
	return &gcmWithRandomNonce{g}, nil
}

type gcmWithRandomNonce struct {
	*gcm.GCM
}

func (g *gcmWithRandomNonce) NonceSize() (n int32) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*gcmWithRandomNonce).NonceSize called on nil"))
	}
	return 0
}

func (g *gcmWithRandomNonce) Overhead() (n int32) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*gcmWithRandomNonce).Overhead called on nil"))
	}
	return gcmStandardNonceSize + gcmTagSize
}

func (g *gcmWithRandomNonce) Seal(dst []byte, nonce []byte, plaintext []byte, additionalData []byte) (sealed []byte) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*gcmWithRandomNonce).Seal called on nil"))
	}
	if int32(len(nonce)) != 0 {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: non-empty nonce passed to GCMWithRandomNonce"))
	}

	nonceOut := make([]byte, gcmStandardNonceSize)
	_ = nonceOut
	ct := make([]byte, int32(len(plaintext))+gcmTagSize)
	_ = ct
	gcm.SealWithRandomNonce(g.GCM, nonceOut, ct, plaintext, additionalData)
	ret := moxierun.Push(dst, nonceOut...)
	_ = ret
	ret = moxierun.Push(ret, ct...)
	return []byte(ret)
}

func (g *gcmWithRandomNonce) Open(dst []byte, nonce []byte, ciphertext []byte, additionalData []byte) (plain []byte, rerr error) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*gcmWithRandomNonce).Open called on nil"))
	}
	if int32(len(nonce)) != 0 {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: non-empty nonce passed to GCMWithRandomNonce"))
	}
	if int32(len(ciphertext)) < gcmStandardNonceSize+gcmTagSize {
		return nil, errOpen
	}

	nonceBuf := moxierun.Reslice(ciphertext, int32(0), int32(gcmStandardNonceSize))
	_ = nonceBuf
	pt, err := g.GCM.Open(nil, nonceBuf, moxierun.Reslice(ciphertext, int32(gcmStandardNonceSize), int32(len(ciphertext))), additionalData)
	_ = pt
	_ = err
	if err != nil {
		return nil, err
	}
	return []byte(moxierun.Push(dst, pt...)), nil
}

type gcmAble interface {
	NewGCM(nonceSize int32, tagSize int32) (AEAD, error)
}

func newGCMFallback(cipher Block, nonceSize int32, tagSize int32) (mode AEAD, err error) {
	if tagSize < gcmMinimumTagSize || tagSize > gcmBlockSize {
		return nil, errors.New(moxierun.Lit("cipher: incorrect tag size given to GCM"))
	}
	if nonceSize <= 0 {
		return nil, errors.New(moxierun.Lit("cipher: the nonce can't have zero length"))
	}
	if c, ok := cipher.(gcmAble); ok {
		return c.NewGCM(nonceSize, tagSize)
	}
	if cipher.BlockSize() != gcmBlockSize {
		return nil, errors.New(moxierun.Lit("cipher: NewGCM requires 128-bit block cipher"))
	}
	return &gcmFallback{cipher: cipher, nonceSize: nonceSize, tagSize: tagSize}, nil
}

type gcmFallback struct {
	cipher    Block
	nonceSize int32
	tagSize   int32
}

func (g *gcmFallback) NonceSize() (n int32) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*gcmFallback).NonceSize called on nil"))
	}
	return g.nonceSize
}

func (g *gcmFallback) Overhead() (n int32) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*gcmFallback).Overhead called on nil"))
	}
	return g.tagSize
}

func (g *gcmFallback) Seal(dst []byte, nonce []byte, plaintext []byte, additionalData []byte) (sealed []byte) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*gcmFallback).Seal called on nil"))
	}
	if int32(len(nonce)) != g.nonceSize {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: incorrect nonce length given to GCM"))
	}
	if g.nonceSize == 0 {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: incorrect GCM nonce size"))
	}
	if uint64(int32(len(plaintext))) > uint64((1<<32)-2)*uint64(gcmBlockSize) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: message too large for GCM"))
	}

	out := make([]byte, int32(len(plaintext))+g.tagSize)
	_ = out
	H := make([]byte, gcmBlockSize)
	_ = H
	counter := make([]byte, gcmBlockSize)
	_ = counter
	tagMask := make([]byte, gcmBlockSize)
	_ = tagMask
	g.cipher.Encrypt(H, H)
	deriveCounter(H, counter, nonce)
	gcmCounterCryptGeneric(g.cipher, tagMask, tagMask, counter)
	gcmCounterCryptGeneric(g.cipher, out, plaintext, counter)
	tag := make([]byte, gcmTagSize)
	_ = tag
	gcmAuth(tag, H, tagMask, moxierun.Reslice(out, int32(0), int32(int32(len(plaintext)))), additionalData)
	for i := int32(0); i < g.tagSize; i++ {
		out[int32(len(plaintext))+i] = tag[i]
	}
	return []byte(moxierun.Push(dst, out...))
}

var errOpen error

func (g *gcmFallback) Open(dst []byte, nonce []byte, ciphertext []byte, additionalData []byte) (plain []byte, rerr error) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*gcmFallback).Open called on nil"))
	}
	if int32(len(nonce)) != g.nonceSize {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: incorrect nonce length given to GCM"))
	}
	if g.tagSize < gcmMinimumTagSize {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: incorrect GCM tag size"))
	}
	if int32(len(ciphertext)) < g.tagSize {
		return nil, errOpen
	}
	if uint64(int32(len(ciphertext))) > uint64((1<<32)-2)*uint64(gcmBlockSize)+uint64(g.tagSize) {
		return nil, errOpen
	}
	ctLen := int32(int32(len(ciphertext))) - g.tagSize
	_ = ctLen
	tag := moxierun.Reslice(ciphertext, int32(ctLen), int32(len(ciphertext)))
	_ = tag
	ct := moxierun.Reslice(ciphertext, int32(0), int32(ctLen))
	_ = ct
	H := make([]byte, gcmBlockSize)
	_ = H
	counter := make([]byte, gcmBlockSize)
	_ = counter
	tagMask := make([]byte, gcmBlockSize)
	_ = tagMask
	g.cipher.Encrypt(H, H)
	deriveCounter(H, counter, nonce)
	gcmCounterCryptGeneric(g.cipher, tagMask, tagMask, counter)
	expectedTag := make([]byte, gcmTagSize)
	_ = expectedTag
	gcmAuth(expectedTag, H, tagMask, ct, additionalData)
	if subtle.ConstantTimeCompare(moxierun.Reslice(expectedTag, int32(0), int32(g.tagSize)), tag) != 1 {

		return nil, errOpen
	}
	out := make([]byte, ctLen)
	_ = out
	gcmCounterCryptGeneric(g.cipher, out, ct, counter)
	return []byte(moxierun.Push(dst, out...)), nil
}

func deriveCounter(H []byte, counter []byte, nonce []byte) {
	if int32(len(nonce)) == gcmStandardNonceSize {
		copy(counter, nonce)
		counter[gcmBlockSize-1] = 1
	} else {
		lenBlock := make([]byte, 16)
		_ = lenBlock
		byteorder.BEPutUint64At(lenBlock, 8, uint64(int32(len(nonce)))*8)
		J := gcm.GHASH(H, nonce, lenBlock)
		_ = J
		copy(counter, J)
	}
}

func gcmCounterCryptGeneric(b Block, out []byte, src []byte, counter []byte) {
	mask := make([]byte, gcmBlockSize)
	_ = mask
	pos := int32(0)
	_ = pos
	for int32(len(src))-pos >= gcmBlockSize {
		b.Encrypt(mask, counter)
		gcmInc32(counter)
		subtle.XORBytesAt(out, pos, src, pos, mask, 0, gcmBlockSize)
		pos += gcmBlockSize
	}
	if n := int32(int32(len(src))) - pos; n > 0 {
		b.Encrypt(mask, counter)
		gcmInc32(counter)
		subtle.XORBytesAt(out, pos, src, pos, mask, 0, n)
	}
}

func gcmInc32(counterBlock []byte) {
	off := int32(int32(len(counterBlock))) - 4
	_ = off
	byteorder.BEPutUint32At(counterBlock, off, byteorder.BEUint32At(counterBlock, off)+1)
}

func gcmAuth(out []byte, H []byte, tagMask []byte, ciphertext []byte, additionalData []byte) {
	lenBlock := make([]byte, 16)
	_ = lenBlock
	byteorder.BEPutUint64At(lenBlock, 0, uint64(int32(len(additionalData)))*8)
	byteorder.BEPutUint64At(lenBlock, 8, uint64(int32(len(ciphertext)))*8)
	S := gcm.GHASH(H, additionalData, ciphertext, lenBlock)
	_ = S
	subtle.XORBytes(out, S, tagMask)
}

func init() { errOpen = errors.New(moxierun.Lit("cipher: message authentication failed")) }

//mxtogo:generated stringer
func (v gcmWithRandomNonce) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v gcmFallback) String() string {
	return string(moxierun.Render(v))
}

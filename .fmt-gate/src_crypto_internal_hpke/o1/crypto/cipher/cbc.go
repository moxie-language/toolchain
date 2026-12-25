package cipher

import (
	"moxieout/bytes"
	"moxieout/crypto/internal/fips140/aes"
	"moxieout/crypto/internal/fips140/alias"
	"moxieout/crypto/internal/fips140only"
	"moxieout/moxierun"
)

type cbc struct {
	b         Block
	blockSize int32
	iv        []byte
	tmp       []byte
}

func newCBC(b Block, iv []byte) (c *cbc) {
	return &cbc{b: b, blockSize: b.BlockSize(), iv: bytes.Clone(iv), tmp: make([]byte, b.BlockSize())}
}

type cbcEncrypter cbc

type cbcEncAble interface {
	NewCBCEncrypter(iv []byte) BlockMode
}

func NewCBCEncrypter(b Block, iv []byte) (m BlockMode) {
	if int32(len(iv)) != b.BlockSize() {
		moxierun.Fatal(moxierun.Lit("cipher.NewCBCEncrypter: IV length must equal block size"))
	}
	if blk, ok := b.(*aes.Block); ok {
		return aes.NewCBCEncrypter(blk, iv)
	}
	if fips140only.Enabled {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: use of CBC with non-AES ciphers is not allowed in FIPS 140-only mode"))
	}
	if enc, ok := b.(cbcEncAble); ok {
		return enc.NewCBCEncrypter(iv)
	}
	return (*cbcEncrypter)(newCBC(b, iv))
}

func newCBCGenericEncrypter(b Block, iv []byte) (m BlockMode) {
	if int32(len(iv)) != b.BlockSize() {
		moxierun.Fatal(moxierun.Lit("cipher.NewCBCEncrypter: IV length must equal block size"))
	}
	return (*cbcEncrypter)(newCBC(b, iv))
}

func (x *cbcEncrypter) BlockSize() (n int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*cbcEncrypter).BlockSize called on nil"))
	}
	return x.blockSize
}

func (x *cbcEncrypter) CryptBlocks(dst []byte, src []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*cbcEncrypter).CryptBlocks called on nil"))
	}
	if int32(len(src))%x.blockSize != 0 {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: input not full blocks"))
	}
	if int32(len(dst)) < int32(len(src)) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: output smaller than input"))
	}
	if alias.InexactOverlap(moxierun.Reslice(dst, int32(0), int32(int32(len(src)))), src) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: invalid buffer overlap"))
	}
	if _, ok := x.b.(*aes.Block); ok {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: internal error: generic CBC used with AES"))
	}

	iv := x.iv
	_ = iv
	blk := make([]byte, x.blockSize)
	_ = blk
	pos := int32(0)
	_ = pos
	for int32(int32(len(src)))-pos > 0 {
		for j := int32(0); j < x.blockSize; j++ {
			blk[j] = src[pos+j] ^ iv[j]
		}
		x.b.Encrypt(blk, blk)

		for j := int32(0); j < x.blockSize; j++ {
			dst[pos+j] = blk[j]
			iv[j] = blk[j]
		}
		pos += x.blockSize
	}
}

func (x *cbcEncrypter) SetIV(iv []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*cbcEncrypter).SetIV called on nil"))
	}
	if int32(len(iv)) != int32(len(x.iv)) {
		moxierun.Fatal(moxierun.Lit("cipher: incorrect length IV"))
	}
	copy(x.iv, iv)
}

type cbcDecrypter cbc

type cbcDecAble interface {
	NewCBCDecrypter(iv []byte) BlockMode
}

func NewCBCDecrypter(b Block, iv []byte) (m BlockMode) {
	if int32(len(iv)) != b.BlockSize() {
		moxierun.Fatal(moxierun.Lit("cipher.NewCBCDecrypter: IV length must equal block size"))
	}
	if blk, ok := b.(*aes.Block); ok {
		return aes.NewCBCDecrypter(blk, iv)
	}
	if fips140only.Enabled {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: use of CBC with non-AES ciphers is not allowed in FIPS 140-only mode"))
	}
	if dec, ok := b.(cbcDecAble); ok {
		return dec.NewCBCDecrypter(iv)
	}
	return (*cbcDecrypter)(newCBC(b, iv))
}

func newCBCGenericDecrypter(b Block, iv []byte) (m BlockMode) {
	if int32(len(iv)) != b.BlockSize() {
		moxierun.Fatal(moxierun.Lit("cipher.NewCBCDecrypter: IV length must equal block size"))
	}
	return (*cbcDecrypter)(newCBC(b, iv))
}

func (x *cbcDecrypter) BlockSize() (n int32) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*cbcDecrypter).BlockSize called on nil"))
	}
	return x.blockSize
}

func (x *cbcDecrypter) CryptBlocks(dst []byte, src []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*cbcDecrypter).CryptBlocks called on nil"))
	}
	if int32(len(src))%x.blockSize != 0 {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: input not full blocks"))
	}
	if int32(len(dst)) < int32(len(src)) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: output smaller than input"))
	}
	if alias.InexactOverlap(moxierun.Reslice(dst, int32(0), int32(int32(len(src)))), src) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: invalid buffer overlap"))
	}
	if _, ok := x.b.(*aes.Block); ok {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: internal error: generic CBC used with AES"))
	}
	if int32(len(src)) == 0 {
		return
	}

	blk := make([]byte, x.blockSize)
	_ = blk
	end := int32(int32(len(src)))
	_ = end
	start := end - x.blockSize
	_ = start
	prev := start - x.blockSize
	_ = prev

	for j := int32(0); j < x.blockSize; j++ {
		x.tmp[j] = src[start+j]
	}

	for start > 0 {
		for j := int32(0); j < x.blockSize; j++ {
			blk[j] = src[start+j]
		}
		x.b.Decrypt(blk, blk)
		for j := int32(0); j < x.blockSize; j++ {
			dst[start+j] = blk[j] ^ src[prev+j]
		}
		end = start
		start = prev
		prev -= x.blockSize
	}

	for j := int32(0); j < x.blockSize; j++ {
		blk[j] = src[start+j]
	}
	x.b.Decrypt(blk, blk)
	for j := int32(0); j < x.blockSize; j++ {
		dst[start+j] = blk[j] ^ x.iv[j]
	}

	x.iv, x.tmp = x.tmp, x.iv
}

func (x *cbcDecrypter) SetIV(iv []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*cbcDecrypter).SetIV called on nil"))
	}
	if int32(len(iv)) != int32(len(x.iv)) {
		moxierun.Fatal(moxierun.Lit("cipher: incorrect length IV"))
	}
	copy(x.iv, iv)
}

//mxtogo:generated stringer
func (v cbc) String() string {
	return string(moxierun.Render(v))
}

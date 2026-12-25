package aes

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/alias"
	"moxieout/moxierun"
)

type CBCEncrypter struct {
	b  Block
	iv []byte
}

func NewCBCEncrypter(b *Block, iv []byte) (ret0 *CBCEncrypter) {
	c := &CBCEncrypter{b: *b}
	_ = c
	c.iv = make([]byte, BlockSize)
	copy(c.iv, iv)
	return c
}

func (c *CBCEncrypter) BlockSize() (ret0 int32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: aes.(*CBCEncrypter).BlockSize called on nil"))
	}
	return BlockSize
}

func (c *CBCEncrypter) CryptBlocks(dst []byte, src []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: aes.(*CBCEncrypter).CryptBlocks called on nil"))
	}
	if int32(len(src))%BlockSize != 0 {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: input not full blocks"))
	}
	if int32(len(dst)) < int32(len(src)) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: output smaller than input"))
	}
	if alias.InexactOverlap(moxierun.Reslice(dst, int32(0), int32(int32(len(src)))), src) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: invalid buffer overlap"))
	}
	fips140.RecordApproved()
	if int32(len(src)) == 0 {
		return
	}
	cryptBlocksEnc(&c.b, c.iv, dst, src)
}

func (x *CBCEncrypter) SetIV(iv []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: aes.(*CBCEncrypter).SetIV called on nil"))
	}
	if int32(len(iv)) != int32(len(x.iv)) {
		moxierun.Fatal(moxierun.Lit("cipher: incorrect length IV"))
	}
	copy(x.iv, iv)
}

func cryptBlocksEncGeneric(b *Block, civ []byte, dst []byte, src []byte) {

	blk := make([]byte, BlockSize)
	_ = blk
	pos := int32(0)
	_ = pos
	for int32(int32(len(src)))-pos > 0 {
		for j := int32(0); j < BlockSize; j++ {
			blk[j] = src[pos+j] ^ civ[j]
		}
		encryptBlock(b, blk, blk)

		for j := int32(0); j < BlockSize; j++ {
			dst[pos+j] = blk[j]
			civ[j] = blk[j]
		}
		pos += BlockSize
	}
}

type CBCDecrypter struct {
	b  Block
	iv []byte
}

func NewCBCDecrypter(b *Block, iv []byte) (ret0 *CBCDecrypter) {
	c := &CBCDecrypter{b: *b}
	_ = c
	c.iv = make([]byte, BlockSize)
	copy(c.iv, iv)
	return c
}

func (c *CBCDecrypter) BlockSize() (ret0 int32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: aes.(*CBCDecrypter).BlockSize called on nil"))
	}
	return BlockSize
}

func (c *CBCDecrypter) CryptBlocks(dst []byte, src []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: aes.(*CBCDecrypter).CryptBlocks called on nil"))
	}
	if int32(len(src))%BlockSize != 0 {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: input not full blocks"))
	}
	if int32(len(dst)) < int32(len(src)) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: output smaller than input"))
	}
	if alias.InexactOverlap(moxierun.Reslice(dst, int32(0), int32(int32(len(src)))), src) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: invalid buffer overlap"))
	}
	fips140.RecordApproved()
	if int32(len(src)) == 0 {
		return
	}
	cryptBlocksDec(&c.b, c.iv, dst, src)
}

func (x *CBCDecrypter) SetIV(iv []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: aes.(*CBCDecrypter).SetIV called on nil"))
	}
	if int32(len(iv)) != int32(len(x.iv)) {
		moxierun.Fatal(moxierun.Lit("cipher: incorrect length IV"))
	}
	copy(x.iv, iv)
}

func cryptBlocksDecGeneric(b *Block, civ []byte, dst []byte, src []byte) {

	end := int32(int32(len(src)))
	_ = end
	start := end - BlockSize
	_ = start
	prev := start - BlockSize
	_ = prev

	iv := make([]byte, BlockSize)
	_ = iv
	for j := int32(0); j < BlockSize; j++ {
		iv[j] = civ[j]
		civ[j] = src[start+j]
	}
	blk := make([]byte, BlockSize)
	_ = blk
	for start >= 0 {
		for j := int32(0); j < BlockSize; j++ {
			blk[j] = src[start+j]
		}
		decryptBlock(b, blk, blk)
		if start > 0 {
			for j := int32(0); j < BlockSize; j++ {
				dst[start+j] = blk[j] ^ src[prev+j]
			}
		} else {

			for j := int32(0); j < BlockSize; j++ {
				dst[start+j] = blk[j] ^ iv[j]
			}
		}
		end -= BlockSize
		start -= BlockSize
		prev -= BlockSize
	}
}

//mxtogo:generated stringer
func (v CBCEncrypter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v CBCDecrypter) String() string {
	return string(moxierun.Render(v))
}

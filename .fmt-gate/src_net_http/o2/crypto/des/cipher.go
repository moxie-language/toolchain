package des

import (
	"moxieout/crypto/cipher"
	"moxieout/crypto/internal/fips140/alias"
	"moxieout/crypto/internal/fips140only"
	"moxieout/errors"
	"moxieout/internal/byteorder"
	"moxieout/moxierun"
	"moxieout/strconv"
)

var BlockSize int32 = 8

type KeySizeError int32

func (k KeySizeError) Error() (msg string) {
	return string(moxierun.Concat(moxierun.Lit("crypto/des: invalid key size "), []byte(strconv.Itoa(int32(k)))))
}

func (k KeySizeError) String() (msg string) { return string(k.Error()) }

type desCipher struct {
	subkeys []uint64
	fbox    [][]uint32
}

func NewCipher(key []byte) (blk cipher.Block, err error) {
	if fips140only.Enabled {
		return nil, errors.New(moxierun.Lit("crypto/des: use of DES is not allowed in FIPS 140-only mode"))
	}
	if int32(len(key)) != 8 {
		ke := KeySizeError(int32(len(key)))
		_ = ke
		return nil, &ke
	}
	c := &desCipher{}
	_ = c
	c.generateSubkeys(key)
	return c, nil
}

func (c *desCipher) BlockSize() (n int32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: des.(*desCipher).BlockSize called on nil"))
	}
	return BlockSize
}

func (c *desCipher) Encrypt(dst []byte, src []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: des.(*desCipher).Encrypt called on nil"))
	}
	if int32(len(src)) < BlockSize {
		moxierun.Fatal(moxierun.Lit("crypto/des: input not full block"))
	}
	if int32(len(dst)) < BlockSize {
		moxierun.Fatal(moxierun.Lit("crypto/des: output not full block"))
	}
	if alias.InexactOverlap(moxierun.Reslice(dst, int32(0), int32(BlockSize)), moxierun.Reslice(src, int32(0), int32(BlockSize))) {
		moxierun.Fatal(moxierun.Lit("crypto/des: invalid buffer overlap"))
	}
	c.cryptBlock(dst, src, false)
}

func (c *desCipher) Decrypt(dst []byte, src []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: des.(*desCipher).Decrypt called on nil"))
	}
	if int32(len(src)) < BlockSize {
		moxierun.Fatal(moxierun.Lit("crypto/des: input not full block"))
	}
	if int32(len(dst)) < BlockSize {
		moxierun.Fatal(moxierun.Lit("crypto/des: output not full block"))
	}
	if alias.InexactOverlap(moxierun.Reslice(dst, int32(0), int32(BlockSize)), moxierun.Reslice(src, int32(0), int32(BlockSize))) {
		moxierun.Fatal(moxierun.Lit("crypto/des: invalid buffer overlap"))
	}
	c.cryptBlock(dst, src, true)
}

type tripleDESCipher struct {
	cipher1 desCipher
	cipher2 desCipher
	cipher3 desCipher
}

func NewTripleDESCipher(key []byte) (blk cipher.Block, err error) {
	if fips140only.Enabled {
		return nil, errors.New(moxierun.Lit("crypto/des: use of TripleDES is not allowed in FIPS 140-only mode"))
	}
	if int32(len(key)) != 24 {
		ke := KeySizeError(int32(len(key)))
		_ = ke
		return nil, &ke
	}
	c := &tripleDESCipher{}
	_ = c
	c.cipher1.generateSubkeys(moxierun.Reslice(key, int32(0), int32(8)))

	c.cipher2.fbox = c.cipher1.fbox
	c.cipher2.generateSubkeys(moxierun.Reslice(key, int32(8), int32(16)))
	c.cipher3.fbox = c.cipher1.fbox
	c.cipher3.generateSubkeys(moxierun.Reslice(key, int32(16), int32(len(key))))
	return c, nil
}

func (c *tripleDESCipher) BlockSize() (n int32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: des.(*tripleDESCipher).BlockSize called on nil"))
	}
	return BlockSize
}

func (c *tripleDESCipher) Encrypt(dst []byte, src []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: des.(*tripleDESCipher).Encrypt called on nil"))
	}
	if int32(len(src)) < BlockSize {
		moxierun.Fatal(moxierun.Lit("crypto/des: input not full block"))
	}
	if int32(len(dst)) < BlockSize {
		moxierun.Fatal(moxierun.Lit("crypto/des: output not full block"))
	}
	if alias.InexactOverlap(moxierun.Reslice(dst, int32(0), int32(BlockSize)), moxierun.Reslice(src, int32(0), int32(BlockSize))) {
		moxierun.Fatal(moxierun.Lit("crypto/des: invalid buffer overlap"))
	}
	fbox := c.cipher1.fbox
	_ = fbox
	b := byteorder.BEUint64(src)
	_ = b
	b = permuteInitialBlock(b)
	left, right := uint32(b>>32), uint32(b)
	_ = left
	_ = right
	left = (left << 1) | (left >> 31)
	right = (right << 1) | (right >> 31)
	for i := int32(0); i < 8; i++ {
		left, right = feistel(fbox, left, right, c.cipher1.subkeys[2*i], c.cipher1.subkeys[2*i+1])
	}
	for i := int32(0); i < 8; i++ {
		right, left = feistel(fbox, right, left, c.cipher2.subkeys[15-2*i], c.cipher2.subkeys[15-(2*i+1)])
	}
	for i := int32(0); i < 8; i++ {
		left, right = feistel(fbox, left, right, c.cipher3.subkeys[2*i], c.cipher3.subkeys[2*i+1])
	}
	left = (left << 31) | (left >> 1)
	right = (right << 31) | (right >> 1)
	preOutput := (uint64(right) << 32) | uint64(left)
	_ = preOutput
	byteorder.BEPutUint64(dst, permuteFinalBlock(preOutput))
}

func (c *tripleDESCipher) Decrypt(dst []byte, src []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: des.(*tripleDESCipher).Decrypt called on nil"))
	}
	if int32(len(src)) < BlockSize {
		moxierun.Fatal(moxierun.Lit("crypto/des: input not full block"))
	}
	if int32(len(dst)) < BlockSize {
		moxierun.Fatal(moxierun.Lit("crypto/des: output not full block"))
	}
	if alias.InexactOverlap(moxierun.Reslice(dst, int32(0), int32(BlockSize)), moxierun.Reslice(src, int32(0), int32(BlockSize))) {
		moxierun.Fatal(moxierun.Lit("crypto/des: invalid buffer overlap"))
	}
	fbox := c.cipher1.fbox
	_ = fbox
	b := byteorder.BEUint64(src)
	_ = b
	b = permuteInitialBlock(b)
	left, right := uint32(b>>32), uint32(b)
	_ = left
	_ = right
	left = (left << 1) | (left >> 31)
	right = (right << 1) | (right >> 31)
	for i := int32(0); i < 8; i++ {
		left, right = feistel(fbox, left, right, c.cipher3.subkeys[15-2*i], c.cipher3.subkeys[15-(2*i+1)])
	}
	for i := int32(0); i < 8; i++ {
		right, left = feistel(fbox, right, left, c.cipher2.subkeys[2*i], c.cipher2.subkeys[2*i+1])
	}
	for i := int32(0); i < 8; i++ {
		left, right = feistel(fbox, left, right, c.cipher1.subkeys[15-2*i], c.cipher1.subkeys[15-(2*i+1)])
	}
	left = (left << 31) | (left >> 1)
	right = (right << 31) | (right >> 1)
	preOutput := (uint64(right) << 32) | uint64(left)
	_ = preOutput
	byteorder.BEPutUint64(dst, permuteFinalBlock(preOutput))
}

//mxtogo:generated stringer
func (v desCipher) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v tripleDESCipher) String() string {
	return string(moxierun.Render(v))
}

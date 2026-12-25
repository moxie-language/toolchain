package aes

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/alias"
	"moxieout/moxierun"
	"moxieout/strconv"
)

var BlockSize int32 = 16

type Block struct {
	block
}

type blockExpanded struct {
	rounds int32
	enc    []uint32
	dec    []uint32
}

var roundKeysWords int32 = 60

var aes128KeySize int32 = 16

var aes192KeySize int32 = 24

var aes256KeySize int32 = 32

var aes128Rounds int32 = 10

var aes192Rounds int32 = 12

var aes256Rounds int32 = 14

func (b *blockExpanded) roundKeysSize() (ret0 int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: aes.(*blockExpanded).roundKeysSize called on nil"))
	}
	return (b.rounds + 1) * (128 / 32)
}

type KeySizeError int32

func (k KeySizeError) Error() (ret0 string) {
	var buf []byte
	_ = buf
	buf = moxierun.Push(buf, moxierun.Lit("crypto/aes: invalid key size ")...)
	buf = moxierun.Push(buf, strconv.Itoa(int32(k))...)
	return string(buf)
}

func (k KeySizeError) String() (ret0 string) { return string(k.Error()) }

func New(key []byte) (ret0 *Block, ret1 error) {

	b := &Block{}
	_ = b
	b.enc = make([]uint32, roundKeysWords)
	b.dec = make([]uint32, roundKeysWords)
	return newOutlined(b, key)
}

func newOutlined(b *Block, key []byte) (ret0 *Block, ret1 error) {
	switch int32(len(key)) {
	case aes128KeySize, aes192KeySize, aes256KeySize:
	default:
		ke := KeySizeError(int32(len(key)))
		return nil, &ke
	}
	return newBlock(b, key), nil
}

func newBlockExpanded(c *blockExpanded, key []byte) {
	switch int32(len(key)) {
	case aes128KeySize:
		c.rounds = aes128Rounds
	case aes192KeySize:
		c.rounds = aes192Rounds
	case aes256KeySize:
		c.rounds = aes256Rounds
	}
	expandKeyGeneric(c, key)
}

func (c *Block) BlockSize() (ret0 int32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: aes.(*Block).BlockSize called on nil"))
	}
	return BlockSize
}

func (c *Block) Encrypt(dst []byte, src []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: aes.(*Block).Encrypt called on nil"))
	}

	fips140.RecordNonApproved()
	if int32(len(src)) < BlockSize {
		moxierun.Fatal(moxierun.Lit("crypto/aes: input not full block"))
	}
	if int32(len(dst)) < BlockSize {
		moxierun.Fatal(moxierun.Lit("crypto/aes: output not full block"))
	}
	if alias.InexactOverlap(moxierun.Reslice(dst, int32(0), int32(BlockSize)), moxierun.Reslice(src, int32(0), int32(BlockSize))) {
		moxierun.Fatal(moxierun.Lit("crypto/aes: invalid buffer overlap"))
	}
	encryptBlock(c, dst, src)
}

func (c *Block) Decrypt(dst []byte, src []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: aes.(*Block).Decrypt called on nil"))
	}

	fips140.RecordNonApproved()
	if int32(len(src)) < BlockSize {
		moxierun.Fatal(moxierun.Lit("crypto/aes: input not full block"))
	}
	if int32(len(dst)) < BlockSize {
		moxierun.Fatal(moxierun.Lit("crypto/aes: output not full block"))
	}
	if alias.InexactOverlap(moxierun.Reslice(dst, int32(0), int32(BlockSize)), moxierun.Reslice(src, int32(0), int32(BlockSize))) {
		moxierun.Fatal(moxierun.Lit("crypto/aes: invalid buffer overlap"))
	}
	decryptBlock(c, dst, src)
}

func EncryptBlockInternal(c *Block, dst []byte, src []byte) {
	encryptBlock(c, dst, src)
}

//mxtogo:generated stringer
func (v Block) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v blockExpanded) String() string {
	return string(moxierun.Render(v))
}

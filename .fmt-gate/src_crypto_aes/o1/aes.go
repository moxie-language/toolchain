package aes

import (
	"moxieout/crypto/cipher"
	"moxieout/crypto/internal/fips140/aes"
	"moxieout/moxierun"
	"moxieout/strconv"
)

var BlockSize int32 = 16

type KeySizeError int32

func (k KeySizeError) Error() (msg string) {
	var buf []byte
	_ = buf
	buf = moxierun.Push(buf, moxierun.Lit("crypto/aes: invalid key size ")...)
	buf = moxierun.Push(buf, strconv.Itoa(int32(k))...)
	return string(buf)
}

func (k KeySizeError) String() (msg string) { return string(k.Error()) }

func NewCipher(key []byte) (blk cipher.Block, err error) {
	var k int32 = int32(len(key))
	_ = k
	switch k {
	default:
		ke := KeySizeError(k)
		return nil, &ke
	case 16, 24, 32:
		break
	}
	return aes.New(key)
}

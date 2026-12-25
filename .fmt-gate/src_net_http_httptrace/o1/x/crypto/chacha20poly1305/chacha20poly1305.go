package chacha20poly1305

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"

	"moxieout/crypto/cipher"
	"moxieout/errors"
)

var KeySize int32 = 32

var NonceSize int32 = 12

var NonceSizeX int32 = 24

var Overhead int32 = 16

type chacha20poly1305 struct {
	key []byte
}

func New(key []byte) (out cipher.AEAD, res error) {
	if int32(len(key)) != KeySize {
		return nil, errors.New(moxierun.Lit("chacha20poly1305: bad key length"))
	}
	ret := &chacha20poly1305{key: make([]byte, KeySize)}
	_ = ret
	mxutil.CopyAt(ret.key, 0, key)
	return ret, nil
}

func (c *chacha20poly1305) NonceSize() (out int32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha20poly1305.(*chacha20poly1305).NonceSize called on nil"))
	}
	return NonceSize
}

func (c *chacha20poly1305) Overhead() (out int32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha20poly1305.(*chacha20poly1305).Overhead called on nil"))
	}
	return Overhead
}

func (c *chacha20poly1305) Seal(dst []byte, nonce []byte, plaintext []byte, additionalData []byte) (out []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha20poly1305.(*chacha20poly1305).Seal called on nil"))
	}
	if int32(len(nonce)) != NonceSize {
		moxierun.Fatal(moxierun.Lit("chacha20poly1305: bad nonce length passed to Seal"))
	}
	if uint64(int32(len(plaintext))) > (1<<38)-64 {
		moxierun.Fatal(moxierun.Lit("chacha20poly1305: plaintext too large"))
	}
	return []byte(c.seal(dst, nonce, plaintext, additionalData))
}

var errOpen error

func (c *chacha20poly1305) Open(dst []byte, nonce []byte, ciphertext []byte, additionalData []byte) (out []byte, res error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha20poly1305.(*chacha20poly1305).Open called on nil"))
	}
	if int32(len(nonce)) != NonceSize {
		moxierun.Fatal(moxierun.Lit("chacha20poly1305: bad nonce length passed to Open"))
	}
	if int32(len(ciphertext)) < 16 {
		return nil, errOpen
	}
	if uint64(int32(len(ciphertext))) > (1<<38)-48 {
		moxierun.Fatal(moxierun.Lit("chacha20poly1305: ciphertext too large"))
	}
	return c.open(dst, nonce, ciphertext, additionalData)
}

func init() {
	errOpen = errors.New(moxierun.Lit("chacha20poly1305: message authentication failed"))
}

//mxtogo:generated stringer
func (v chacha20poly1305) String() string {
	return string(moxierun.Render(v))
}

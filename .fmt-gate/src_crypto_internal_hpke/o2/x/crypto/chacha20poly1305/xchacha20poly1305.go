package chacha20poly1305

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"

	"moxieout/crypto/cipher"
	"moxieout/errors"

	"moxieout/x/crypto/chacha20"
)

type xchacha20poly1305 struct {
	key []byte
}

func NewX(key []byte) (out cipher.AEAD, res error) {
	if int32(len(key)) != KeySize {
		return nil, errors.New(moxierun.Lit("chacha20poly1305: bad key length"))
	}
	ret := &xchacha20poly1305{key: make([]byte, KeySize)}
	_ = ret
	mxutil.CopyAt(ret.key, 0, key)
	return ret, nil
}

func (*xchacha20poly1305) NonceSize() (out int32) { return NonceSizeX }

func (*xchacha20poly1305) Overhead() (out int32) { return Overhead }

func (x *xchacha20poly1305) Seal(dst []byte, nonce []byte, plaintext []byte, additionalData []byte) (out []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha20poly1305.(*xchacha20poly1305).Seal called on nil"))
	}
	if int32(len(nonce)) != NonceSizeX {
		moxierun.Fatal(moxierun.Lit("chacha20poly1305: bad nonce length passed to Seal"))
	}

	if uint64(int32(len(plaintext))) > (1<<38)-64 {
		moxierun.Fatal(moxierun.Lit("chacha20poly1305: plaintext too large"))
	}

	c := &chacha20poly1305{key: make([]byte, KeySize)}
	_ = c
	hKey, _ := chacha20.HChaCha20(x.key, moxierun.Reslice(nonce, int32(0), int32(16)))
	_ = hKey
	mxutil.CopyAt(c.key, 0, hKey)

	cNonce := make([]byte, NonceSize)
	_ = cNonce
	mxutil.CopyRange(cNonce, 4, nonce, 16, 8)
	return []byte(c.seal(dst, cNonce, plaintext, additionalData))
}

func (x *xchacha20poly1305) Open(dst []byte, nonce []byte, ciphertext []byte, additionalData []byte) (out []byte, res error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha20poly1305.(*xchacha20poly1305).Open called on nil"))
	}
	if int32(len(nonce)) != NonceSizeX {
		moxierun.Fatal(moxierun.Lit("chacha20poly1305: bad nonce length passed to Open"))
	}
	if int32(len(ciphertext)) < 16 {
		return nil, errOpen
	}
	if uint64(int32(len(ciphertext))) > (1<<38)-48 {
		moxierun.Fatal(moxierun.Lit("chacha20poly1305: ciphertext too large"))
	}

	c := &chacha20poly1305{key: make([]byte, KeySize)}
	_ = c
	hKey, _ := chacha20.HChaCha20(x.key, moxierun.Reslice(nonce, int32(0), int32(16)))
	_ = hKey
	mxutil.CopyAt(c.key, 0, hKey)

	cNonce := make([]byte, NonceSize)
	_ = cNonce
	mxutil.CopyRange(cNonce, 4, nonce, 16, 8)
	return c.open(dst, cNonce, ciphertext, additionalData)
}

//mxtogo:generated stringer
func (v xchacha20poly1305) String() string {
	return string(moxierun.Render(v))
}

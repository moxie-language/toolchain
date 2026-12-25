package aes256gcm

import (
	"moxieout/crypto/aes"
	"moxieout/crypto/cipher"
	"moxieout/moxierun"
)

var KeySize int32 = 32

var NonceSize int32 = 12

var TagSize int32 = 16

func Seal(key []byte, nonce []byte, plaintext []byte, aad []byte) (buf []byte) {
	block, err := aes.NewCipher(key)
	_ = block
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Concat(moxierun.Lit("aes256gcm: "), []byte(err.Error())))
	}
	gcm, err := cipher.NewGCM(block)
	_ = gcm
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Concat(moxierun.Lit("aes256gcm: "), []byte(err.Error())))
	}
	return []byte(gcm.Seal(nil, nonce, plaintext, aad))
}

func Open(key []byte, nonce []byte, ciphertext []byte, aad []byte) (out []byte, res bool) {
	block, err := aes.NewCipher(key)
	_ = block
	_ = err
	if err != nil {
		return nil, false
	}
	gcm, err := cipher.NewGCM(block)
	_ = gcm
	_ = err
	if err != nil {
		return nil, false
	}
	pt, err := gcm.Open(nil, nonce, ciphertext, aad)
	_ = pt
	_ = err
	return []byte(pt), err == nil
}

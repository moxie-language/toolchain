package chacha20poly1305

import "moxieout/moxierun"

func (c *chacha20poly1305) seal(dst []byte, nonce []byte, plaintext []byte, additionalData []byte) (out []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha20poly1305.(*chacha20poly1305).seal called on nil"))
	}
	return []byte(c.sealGeneric(dst, nonce, plaintext, additionalData))
}

func (c *chacha20poly1305) open(dst []byte, nonce []byte, ciphertext []byte, additionalData []byte) (out []byte, res error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha20poly1305.(*chacha20poly1305).open called on nil"))
	}
	return c.openGeneric(dst, nonce, ciphertext, additionalData)
}

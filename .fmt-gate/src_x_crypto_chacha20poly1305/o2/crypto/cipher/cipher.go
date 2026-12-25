package cipher

type Block interface {
	BlockSize() int32
	Encrypt(dst []byte, src []byte)
	Decrypt(dst []byte, src []byte)
}

type Stream interface {
	XORKeyStream(dst []byte, src []byte)
}

type BlockMode interface {
	BlockSize() int32
	CryptBlocks(dst []byte, src []byte)
}

type AEAD interface {
	NonceSize() int32
	Overhead() int32
	Seal(dst []byte, nonce []byte, plaintext []byte, additionalData []byte) []byte
	Open(dst []byte, nonce []byte, ciphertext []byte, additionalData []byte) ([]byte, error)
}

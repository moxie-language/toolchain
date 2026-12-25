package chacha20poly1305

import (
	"moxieout/encoding/binary"
	"moxieout/moxierun"

	"moxieout/x/crypto/chacha20"
	"moxieout/x/crypto/internal/poly1305"
)

func writeWithPadding(p *poly1305.MAC, b []byte) {
	p.Write(b)
	if rem := int32(int32(len(b)) % 16); rem != 0 {
		pad := make([]byte, 16)
		_ = pad
		var padLen int32 = 16 - rem
		_ = padLen
		p.Write(moxierun.Reslice(pad, int32(0), int32(padLen)))
	}
}

func writeUint64(p *poly1305.MAC, n int32) {
	buf := make([]byte, 8)
	_ = buf
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint64(buf, uint64(n))
	}()
	p.Write(buf)
}

func (c *chacha20poly1305) sealGeneric(dst []byte, nonce []byte, plaintext []byte, additionalData []byte) (out []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha20poly1305.(*chacha20poly1305).sealGeneric called on nil"))
	}

	ciphertext := make([]byte, int32(len(plaintext)))
	_ = ciphertext
	polyKey := make([]byte, 32)
	_ = polyKey
	s, _ := chacha20.NewUnauthenticatedCipher(moxierun.Reslice(c.key, int32(0), int32(len(c.key))), nonce)
	_ = s
	s.XORKeyStream(polyKey, polyKey)
	s.SetCounter(1)
	s.XORKeyStream(ciphertext, plaintext)
	p := poly1305.New(polyKey)
	_ = p
	writeWithPadding(p, additionalData)
	writeWithPadding(p, ciphertext)
	writeUint64(p, int32(len(additionalData)))
	writeUint64(p, int32(len(plaintext)))
	tag := p.Sum(nil)
	_ = tag
	return []byte(moxierun.ConcatN([][]byte{[]byte(dst), []byte(ciphertext), []byte(tag)}))
}

func (c *chacha20poly1305) openGeneric(dst []byte, nonce []byte, ciphertext []byte, additionalData []byte) (out []byte, res error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha20poly1305.(*chacha20poly1305).openGeneric called on nil"))
	}
	tag := moxierun.Reslice(ciphertext, int32(int32(len(ciphertext))-16), int32(len(ciphertext)))
	_ = tag
	ciphertext = moxierun.Resize(ciphertext, int32(len(ciphertext))-16)
	polyKey := make([]byte, 32)
	_ = polyKey
	s, _ := chacha20.NewUnauthenticatedCipher(moxierun.Reslice(c.key, int32(0), int32(len(c.key))), nonce)
	_ = s
	s.XORKeyStream(polyKey, polyKey)
	s.SetCounter(1)
	p := poly1305.New(polyKey)
	_ = p
	writeWithPadding(p, additionalData)
	writeWithPadding(p, ciphertext)
	writeUint64(p, int32(len(additionalData)))
	writeUint64(p, int32(len(ciphertext)))
	if !p.Verify(tag) {
		return nil, errOpen
	}

	plaintext := make([]byte, int32(len(ciphertext)))
	_ = plaintext
	s.XORKeyStream(plaintext, ciphertext)
	return []byte(moxierun.Concat([]byte(dst), []byte(plaintext))), nil
}

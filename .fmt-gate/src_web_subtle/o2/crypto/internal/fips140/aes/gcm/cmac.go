package gcm

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/aes"
	"moxieout/crypto/internal/fips140/subtle"
	"moxieout/moxierun"
)

type CMAC struct {
	b  aes.Block
	k1 []byte
	k2 []byte
}

func NewCMAC(b *aes.Block) (ret0 *CMAC) {
	c := &CMAC{b: *b, k1: make([]byte, aes.BlockSize), k2: make([]byte, aes.BlockSize)}
	_ = c
	c.deriveSubkeys()
	return c
}

func (c *CMAC) deriveSubkeys() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*CMAC).deriveSubkeys called on nil"))
	}
	aes.EncryptBlockInternal(&c.b, c.k1, c.k1)
	msb := shiftLeft(c.k1)
	_ = msb
	c.k1[int32(len(c.k1))-1] ^= msb * 0b10000111

	copy(c.k2, c.k1)
	msb = shiftLeft(c.k2)
	c.k2[int32(len(c.k2))-1] ^= msb * 0b10000111
}

func (c *CMAC) MAC(m []byte) (ret0 []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*CMAC).MAC called on nil"))
	}
	fips140.RecordApproved()
	_ = c.b
	x := make([]byte, aes.BlockSize)
	_ = x
	if int32(len(m)) == 0 {

		copy(x, c.k2)
		x[int32(len(m))] ^= 0b10000000
		aes.EncryptBlockInternal(&c.b, x, x)
		return []byte(x)
	}
	for int32(len(m)) >= aes.BlockSize {
		subtle.XORBytes(x, moxierun.Reslice(m, int32(0), int32(aes.BlockSize)), x)
		if int32(len(m)) == aes.BlockSize {

			subtle.XORBytes(x, c.k1, x)
		}
		aes.EncryptBlockInternal(&c.b, x, x)
		m = moxierun.Reslice(m, int32(aes.BlockSize), int32(len(m)))
	}
	if int32(len(m)) > 0 {

		subtle.XORBytes(x, m, x)
		subtle.XORBytes(x, c.k2, x)
		x[int32(len(m))] ^= 0b10000000
		aes.EncryptBlockInternal(&c.b, x, x)
	}
	return []byte(x)
}

func shiftLeft(x []byte) (ret0 byte) {
	var msb byte
	_ = msb
	for i := int32(int32(len(x)) - 1); i >= 0; i-- {
		msb, x[i] = x[i]>>7, x[i]<<1|msb
	}
	return msb
}

//mxtogo:generated stringer
func (v CMAC) String() string {
	return string(moxierun.Render(v))
}

package drbg

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/aes"
	"moxieout/crypto/internal/fips140/subtle"
	"moxieout/crypto/internal/fips140deps/byteorder"
	"moxieout/math/bits"
	"moxieout/moxierun"
)

type Counter struct {
	c             aes.CTR
	reseedCounter uint64
}

var keySize int32 = 256 / 8

var SeedSize int32 = keySize + aes.BlockSize

var reseedInterval uint64 = 1 << 48

var maxRequestSize int32 = (1 << 19) / 8

func NewCounter(seedMaterial []byte) (ret0 *Counter) {

	fips140.RecordApproved()
	K := make([]byte, keySize)
	_ = K
	V := make([]byte, aes.BlockSize)
	_ = V

	V[int32(len(V))-1] = 1
	cipher, err := aes.New(K)
	_ = cipher
	_ = err
	if err != nil {
		moxierun.Fatal(err.Error())
	}
	c := &Counter{}
	_ = c
	c.c = *aes.NewCTR(cipher, V)
	c.update(seedMaterial)
	c.reseedCounter = 1
	return c
}

func (c *Counter) update(seed []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: drbg.(*Counter).update called on nil"))
	}

	temp := make([]byte, SeedSize)
	_ = temp
	c.c.XORKeyStream(temp, moxierun.Reslice(seed, int32(0), int32(len(seed))))
	K := moxierun.Reslice(temp, int32(0), int32(keySize))
	_ = K
	V := moxierun.Reslice(temp, int32(keySize), int32(len(temp)))
	_ = V

	increment(V)
	cipher, err := aes.New(K)
	_ = cipher
	_ = err
	if err != nil {
		moxierun.Fatal(err.Error())
	}
	c.c = *aes.NewCTR(cipher, V)
}

func increment(v []byte) {
	hi := byteorder.BEUint64At(v, 0)
	_ = hi
	lo := byteorder.BEUint64At(v, 8)
	_ = lo
	lo, c := bits.Add64(lo, 1, 0)
	_ = lo
	_ = c
	hi, _ = bits.Add64(hi, 0, c)
	putBE64(v, 0, hi)
	putBE64(v, 8, lo)
}

func putBE64(v []byte, off int32, x uint64) {
	v[off+0] = byte(x >> 56)
	v[off+1] = byte(x >> 48)
	v[off+2] = byte(x >> 40)
	v[off+3] = byte(x >> 32)
	v[off+4] = byte(x >> 24)
	v[off+5] = byte(x >> 16)
	v[off+6] = byte(x >> 8)
	v[off+7] = byte(x)
}

func (c *Counter) Reseed(seedMaterial []byte, additionalInput []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: drbg.(*Counter).Reseed called on nil"))
	}

	fips140.RecordApproved()
	seed := make([]byte, SeedSize)
	_ = seed
	subtle.XORBytes(seed, seedMaterial, additionalInput)
	c.update(seed)
	c.reseedCounter = 1
}

func (c *Counter) Generate(out []byte, additionalInput []byte) (reseedRequired bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: drbg.(*Counter).Generate called on nil"))
	}

	fips140.RecordApproved()
	if int32(len(out)) > maxRequestSize {
		moxierun.Fatal(moxierun.Lit("crypto/drbg: internal error: request size exceeds maximum"))
	}

	if c.reseedCounter > reseedInterval {
		return true
	}

	if !moxierun.BytesEqual(additionalInput, nil) {
		c.update(additionalInput)
	} else {

		additionalInput = make([]byte, SeedSize)
	}

	clear(out)
	c.c.XORKeyStream(out, out)
	aes.RoundToBlock(&c.c)

	c.update(additionalInput)

	c.reseedCounter++

	return false
}

//mxtogo:generated stringer
func (v Counter) String() string {
	return string(moxierun.Render(v))
}

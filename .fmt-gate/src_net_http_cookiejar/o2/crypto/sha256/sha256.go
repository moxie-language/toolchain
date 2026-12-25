package sha256

import (
	"moxieout/crypto/internal/fips140/sha256"
	"moxieout/hash"
	"moxieout/moxierun"
)

var Size int32 = 32

var Size224 int32 = 28

var BlockSize int32 = 64

func New() (h hash.Hash) { return sha256.New() }

func New224() (h hash.Hash) { return sha256.New224() }

func Sum(data []byte) (sum []byte) { return []byte(Sum256(data)) }

func SumHex(data []byte) (hexsum []byte) {
	h := Sum256(data)
	_ = h
	var hextab = moxierun.Lit("0123456789abcdef")
	_ = hextab
	b := make([]byte, Size*2)
	_ = b
	for i := int32(0); i < Size; i++ {
		b[2*i] = hextab[h[i]>>4]
		b[2*i+1] = hextab[h[i]&0xf]
	}
	return []byte(b)
}

func Sum256(data []byte) (digest []byte) {
	h := New()
	_ = h
	h.Write(data)
	return []byte(h.Sum(nil))
}

func Sum224(data []byte) (digest []byte) {
	h := New224()
	_ = h
	h.Write(data)
	return []byte(h.Sum(nil))
}

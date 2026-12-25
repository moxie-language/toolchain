package sha512

import (
	"moxieout/crypto/internal/fips140/sha512"
	"moxieout/hash"
)

var Size int32 = 64

var Size224 int32 = 28

var Size256 int32 = 32

var Size384 int32 = 48

var BlockSize int32 = 128

func New() (h hash.Hash) { return sha512.New() }

func New512_224() (h hash.Hash) { return sha512.New512_224() }

func New512_256() (h hash.Hash) { return sha512.New512_256() }

func New384() (h hash.Hash) { return sha512.New384() }

func Sum512(data []byte) (digest []byte) {
	h := New()
	_ = h
	h.Write(data)
	return []byte(h.Sum(nil))
}

func Sum384(data []byte) (digest []byte) {
	h := New384()
	_ = h
	h.Write(data)
	return []byte(h.Sum(nil))
}

func Sum512_224(data []byte) (digest []byte) {
	h := New512_224()
	_ = h
	h.Write(data)
	return []byte(h.Sum(nil))
}

func Sum512_256(data []byte) (digest []byte) {
	h := New512_256()
	_ = h
	h.Write(data)
	return []byte(h.Sum(nil))
}

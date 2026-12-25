package fips140hash

import (
	fsha3 "moxieout/crypto/internal/fips140/sha3"
	"moxieout/crypto/sha3"
	"moxieout/hash"
	"unsafe"
)

func sha3Unwrap(h *sha3.SHA3) (d *fsha3.Digest) {
	return (*fsha3.Digest)(unsafe.Pointer(h))
}

func Unwrap(h hash.Hash) (out hash.Hash) {
	if d, ok := h.(*sha3.SHA3); ok {
		return sha3Unwrap(d)
	}
	return h
}

func UnwrapNew[Hash hash.Hash](newHash func() Hash) (out func() hash.Hash) {
	return func() hash.Hash {
		return Unwrap(newHash())
	}
}

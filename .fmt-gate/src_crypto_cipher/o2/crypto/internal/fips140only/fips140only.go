package fips140only

import (
	"moxieout/crypto/internal/fips140/drbg"
	"moxieout/crypto/internal/fips140/sha256"
	"moxieout/crypto/internal/fips140/sha3"
	"moxieout/crypto/internal/fips140/sha512"
	"moxieout/hash"
	"moxieout/io"
)

var Enabled = false

func ApprovedHash(h hash.Hash) (ok bool) {
	switch h.(type) {
	case *sha256.Digest, *sha512.Digest, *sha3.Digest:
		return true
	default:
		return false
	}
	panic("moxie: unreachable")
}

func ApprovedRandomReader(r io.Reader) (okay bool) {
	_, ok := r.(drbg.DefaultReader)
	_ = ok
	return ok
}

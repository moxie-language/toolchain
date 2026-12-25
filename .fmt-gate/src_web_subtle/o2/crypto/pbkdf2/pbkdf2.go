package pbkdf2

import (
	"moxieout/crypto/internal/fips140/pbkdf2"
	"moxieout/crypto/internal/fips140hash"
	"moxieout/crypto/internal/fips140only"
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/moxierun"
)

func Key[Hash hash.Hash](h func() Hash, password []byte, salt []byte, iter int32, keyLength int32) (out []byte, err error) {
	if fips140only.Enabled {
		if keyLength < 112/8 {
			return nil, errors.New(moxierun.Lit("crypto/pbkdf2: use of keys shorter than 112 bits is not allowed in FIPS 140-only mode"))
		}
		if int32(len(salt)) < 128/8 {
			return nil, errors.New(moxierun.Lit("crypto/pbkdf2: use of salts shorter than 128 bits is not allowed in FIPS 140-only mode"))
		}
		if !fips140only.ApprovedHash(fips140hash.Unwrap(h())) {
			return nil, errors.New(moxierun.Lit("crypto/pbkdf2: use of hash functions other than SHA-2 or SHA-3 is not allowed in FIPS 140-only mode"))
		}
	}
	return pbkdf2.Key(h, password, salt, iter, keyLength)
}

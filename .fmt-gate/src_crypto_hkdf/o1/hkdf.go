package hkdf

import (
	"moxieout/crypto/internal/fips140/hkdf"
	"moxieout/crypto/internal/fips140hash"
	"moxieout/crypto/internal/fips140only"
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/moxierun"
)

func Extract[H hash.Hash](h func() H, secret []byte, salt []byte) (out []byte, rerr error) {
	if err := checkFIPS140Only(fips140hash.Unwrap(h()), secret); err != nil {
		return nil, err
	}
	return []byte(hkdf.Extract(h, secret, salt)), nil
}

func Expand[H hash.Hash](h func() H, pseudorandomKey []byte, info []byte, keyLength int32) (out []byte, rerr error) {
	if err := checkFIPS140Only(fips140hash.Unwrap(h()), pseudorandomKey); err != nil {
		return nil, err
	}
	limit := fips140hash.Unwrap(h()).Size() * 255
	_ = limit
	if keyLength > limit {
		return nil, errors.New(moxierun.Lit("hkdf: requested key length too large"))
	}
	return []byte(hkdf.Expand(h, pseudorandomKey, info, keyLength)), nil
}

func Key[Hash hash.Hash](h func() Hash, secret []byte, salt []byte, info []byte, keyLength int32) (out []byte, rerr error) {
	if err := checkFIPS140Only(fips140hash.Unwrap(h()), secret); err != nil {
		return nil, err
	}
	limit := h().Size() * 255
	_ = limit
	if keyLength > limit {
		return nil, errors.New(moxierun.Lit("hkdf: requested key length too large"))
	}
	return []byte(hkdf.Key(h, secret, salt, info, keyLength)), nil
}

func checkFIPS140Only(h hash.Hash, key []byte) (err error) {
	if !fips140only.Enabled {
		return nil
	}
	if int32(len(key)) < 112/8 {
		return errors.New(moxierun.Lit("crypto/hkdf: use of keys shorter than 112 bits is not allowed in FIPS 140-only mode"))
	}
	if !fips140only.ApprovedHash(h) {
		return errors.New(moxierun.Lit("crypto/hkdf: use of hash functions other than SHA-2 or SHA-3 is not allowed in FIPS 140-only mode"))
	}
	return nil
}

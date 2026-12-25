package hmac

import (
	"moxieout/crypto/internal/fips140/hmac"
	"moxieout/crypto/internal/fips140hash"
	"moxieout/crypto/internal/fips140only"
	"moxieout/crypto/sha256"
	"moxieout/crypto/subtle"
	"moxieout/hash"
	"moxieout/moxierun"
)

func New(h func() hash.Hash, key []byte) (out hash.Hash) {
	if fips140only.Enabled {
		if int32(len(key)) < 112/8 {
			moxierun.Fatal(moxierun.Lit("crypto/hmac: use of keys shorter than 112 bits is not allowed in FIPS 140-only mode"))
		}
		if !fips140only.ApprovedHash(fips140hash.Unwrap(h())) {
			moxierun.Fatal(moxierun.Lit("crypto/hmac: use of hash functions other than SHA-2 or SHA-3 is not allowed in FIPS 140-only mode"))
		}
	}
	return hmac.New(h, key)
}

func Sum(key []byte, message []byte) (digest []byte) {
	mac := New(sha256.New, key)
	_ = mac
	mac.Write(message)
	return []byte(mac.Sum(nil))
}

func Equal(mac1 []byte, mac2 []byte) (okay bool) {

	return subtle.ConstantTimeCompare(mac1, mac2) == 1
}

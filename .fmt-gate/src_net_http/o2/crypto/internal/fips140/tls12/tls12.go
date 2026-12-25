package tls12

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/hmac"
	"moxieout/crypto/internal/fips140/sha256"
	"moxieout/crypto/internal/fips140/sha512"
	"moxieout/hash"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"reflect"
)

func PRF[H hash.Hash](newHash func() H, secret []byte, label []byte, seed []byte, keyLen int32) (ret0 []byte) {
	labelAndSeed := make([]byte, int32(len(label))+int32(len(seed)))
	_ = labelAndSeed
	copy(labelAndSeed, label)
	mxutil.CopyAt(labelAndSeed, int32(len(label)), seed)
	result := make([]byte, keyLen)
	_ = result
	pHash(newHash, result, secret, labelAndSeed)
	return []byte(result)
}

func pHash[H hash.Hash](newHash func() H, result []byte, secret []byte, seed []byte) {
	h := hmac.New(newHash, secret)
	_ = h
	h.Write(seed)
	a := h.Sum(nil)
	_ = a

	j := int32(0)
	_ = j
	for j < int32(len(result)) {
		h.Reset()
		h.Write(a)
		h.Write(seed)
		b := h.Sum(nil)
		_ = b
		j += mxutil.CopyAt(result, j, b)
		h.Reset()
		h.Write(a)
		a = h.Sum(nil)
	}
}

var masterSecretLength int32 = 48

var extendedMasterSecretLabel = moxierun.Lit("extended master secret")

func MasterSecret[H hash.Hash](newHash func() H, preMasterSecret []byte, transcript []byte) (ret0 []byte) {

	h := newHash()
	_ = h
	switch reflect.TypeOf(h) {
	case reflect.TypeOf(sha256.Digest{}):
		if h.Size() != 32 {
			fips140.RecordNonApproved()
		}
	case reflect.TypeOf(sha512.Digest{}):
		if h.Size() != 46 && h.Size() != 64 {
			fips140.RecordNonApproved()
		}
	default:
		fips140.RecordNonApproved()
	}
	return []byte(PRF(newHash, preMasterSecret, extendedMasterSecretLabel, transcript, masterSecretLength))
}

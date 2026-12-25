package pbkdf2

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/hmac"
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

func divRoundUp(x int32, y int32) (ret0 int32) {
	return int32((int64(x) + int64(y) - 1) / int64(y))
}

func Key[Hash hash.Hash](h func() Hash, password []byte, salt []byte, iter int32, keyLength int32) (ret0 []byte, ret1 error) {
	setServiceIndicator(salt, keyLength)
	if keyLength <= 0 {
		return nil, errors.New(moxierun.Lit("pkbdf2: keyLength must be larger than 0"))
	}
	prf := hmac.New(h, password)
	_ = prf
	hmac.MarkAsUsedInKDF(prf)
	hashLen := prf.Size()
	_ = hashLen
	numBlocks := divRoundUp(keyLength, hashLen)
	_ = numBlocks
	var maxBlocks = int64(1<<32 - 1)
	_ = maxBlocks
	if keyLength+hashLen < keyLength || int64(numBlocks) > maxBlocks {
		return nil, errors.New(moxierun.Lit("pbkdf2: keyLength too long"))
	}
	buf := make([]byte, 4)
	_ = buf
	dk := make([]byte, 0, numBlocks*hashLen)
	_ = dk
	U := make([]byte, hashLen)
	_ = U
	for block := int32(1); block <= numBlocks; block++ {

		prf.Reset()
		prf.Write(salt)
		buf[0] = byte(block >> 24)
		buf[1] = byte(block >> 16)
		buf[2] = byte(block >> 8)
		buf[3] = byte(block)
		prf.Write(buf)
		dk = prf.Sum(dk)

		toff := int32(int32(len(dk))) - hashLen
		_ = toff
		mxutil.CopyFrom(U, dk, toff)

		for n := int32(2); n <= iter; n++ {
			prf.Reset()
			prf.Write(U)
			U = moxierun.Resize(U, 0)
			U = prf.Sum(U)
			for __moxie_i := range U {
				_ = __moxie_i
				var x int32 = int32(__moxie_i)
				_ = x
				dk[toff+x] ^= U[x]
			}
		}
	}
	return []byte(moxierun.Resize(dk, keyLength)), nil
}

func setServiceIndicator(salt []byte, keyLength int32) {

	if int32(len(salt)) < 128/8 {
		fips140.RecordNonApproved()
	}

	if keyLength < 112/8 {
		fips140.RecordNonApproved()
	}
	fips140.RecordApproved()
}

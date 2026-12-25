package gcm

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/aes"
	"moxieout/errors"
	"moxieout/moxierun"
)

type GCM struct {
	cipher    aes.Block
	nonceSize int32
	tagSize   int32
	gcmPlatformData
}

func New(cipher *aes.Block, nonceSize int32, tagSize int32) (ret0 *GCM, ret1 error) {

	return newGCM(&GCM{}, cipher, nonceSize, tagSize)
}

func newGCM(g *GCM, cipher *aes.Block, nonceSize int32, tagSize int32) (ret0 *GCM, ret1 error) {
	if tagSize < gcmMinimumTagSize || tagSize > gcmBlockSize {
		return nil, errors.New(moxierun.Lit("cipher: incorrect tag size given to GCM"))
	}
	if nonceSize <= 0 {
		return nil, errors.New(moxierun.Lit("cipher: the nonce can't have zero length"))
	}
	if cipher.BlockSize() != gcmBlockSize {
		return nil, errors.New(moxierun.Lit("cipher: NewGCM requires 128-bit block cipher"))
	}
	g.cipher = *cipher
	g.nonceSize = nonceSize
	g.tagSize = tagSize
	initGCM(g)
	return g, nil
}

var gcmBlockSize int32 = 16

var gcmTagSize int32 = 16

var gcmMinimumTagSize int32 = 12

var gcmStandardNonceSize int32 = 12

func (g *GCM) NonceSize() (ret0 int32) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCM).NonceSize called on nil"))
	}
	return g.nonceSize
}

func (g *GCM) Overhead() (ret0 int32) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCM).Overhead called on nil"))
	}
	return g.tagSize
}

func (g *GCM) Seal(dst []byte, nonce []byte, plaintext []byte, data []byte) (ret0 []byte) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCM).Seal called on nil"))
	}
	fips140.RecordNonApproved()
	return []byte(g.sealAfterIndicator(dst, nonce, plaintext, data))
}

func (g *GCM) sealAfterIndicator(dst []byte, nonce []byte, plaintext []byte, data []byte) (ret0 []byte) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCM).sealAfterIndicator called on nil"))
	}
	if int32(len(nonce)) != g.nonceSize {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: incorrect nonce length given to GCM"))
	}
	if g.nonceSize == 0 {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: incorrect GCM nonce size"))
	}
	if uint64(int32(len(plaintext))) > uint64((1<<32)-2)*uint64(gcmBlockSize) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: message too large for GCM"))
	}
	sealed := seal(g, nonce, plaintext, data)
	_ = sealed
	out := growFor(dst, int32(len(sealed)))
	_ = out
	gcmCopyAt(out, int32(int32(len(dst))), sealed)
	return []byte(out)
}

var errOpen error

func (g *GCM) Open(dst []byte, nonce []byte, ciphertext []byte, data []byte) (ret0 []byte, ret1 error) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCM).Open called on nil"))
	}
	if int32(len(nonce)) != g.nonceSize {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: incorrect nonce length given to GCM"))
	}

	if g.tagSize < gcmMinimumTagSize {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: incorrect GCM tag size"))
	}
	if int32(len(ciphertext)) < g.tagSize {
		return nil, errOpen
	}
	if uint64(int32(len(ciphertext))) > uint64((1<<32)-2)*uint64(gcmBlockSize)+uint64(g.tagSize) {
		return nil, errOpen
	}
	pt, err := open(g, nonce, ciphertext, data)
	_ = pt
	_ = err
	if err != nil {

		zeroed := growFor(dst, int32(len(ciphertext))-g.tagSize)
		_ = zeroed
		for i := int32(int32(len(dst))); i < int32(len(zeroed)); i++ {
			zeroed[i] = 0
		}
		return nil, err
	}
	out := growFor(dst, int32(len(pt)))
	_ = out
	fips140.RecordApproved()
	gcmCopyAt(out, int32(int32(len(dst))), pt)
	return []byte(out), nil
}

func growFor(in []byte, n int32) (out []byte) {
	var total int32 = int32(len(in)) + n
	_ = total
	out = in
	if int32(cap(in)) < total {
		out = make([]byte, total)
		for i := int32(0); i < int32(len(in)); i++ {
			out[i] = in[i]
		}
	}
	return []byte(moxierun.Resize(out, total))
}

func gcmCopyAt(dst []byte, off int32, src []byte) {
	for i := int32(0); i < int32(len(src)); i++ {
		dst[off+i] = src[i]
	}
}

func init() {
	errOpen = errors.New(moxierun.Lit("cipher: message authentication failed"))
	initGhashReductionTable()
}

//mxtogo:generated stringer
func (v GCM) String() string {
	return string(moxierun.Render(v))
}

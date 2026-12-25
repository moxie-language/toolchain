package crypto

import (
	"moxieout/crypto/internal/fips140/sha256"
	"moxieout/crypto/internal/fips140/sha3"
	"moxieout/crypto/internal/fips140/sha512"
	"moxieout/crypto/md5"
	"moxieout/crypto/sha1"
	"moxieout/hash"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/strconv"
)

type Hash uint32

func (h Hash) HashFunc() (out Hash) { return h }

func HashString(h Hash) (s []byte) {
	switch h {
	case MD4:
		return moxierun.Lit("MD4")
	case MD5:
		return moxierun.Lit("MD5")
	case SHA1:
		return moxierun.Lit("SHA-1")
	case SHA224:
		return moxierun.Lit("SHA-224")
	case SHA256:
		return moxierun.Lit("SHA-256")
	case SHA384:
		return moxierun.Lit("SHA-384")
	case SHA512:
		return moxierun.Lit("SHA-512")
	case MD5SHA1:
		return moxierun.Lit("MD5+SHA1")
	case RIPEMD160:
		return moxierun.Lit("RIPEMD-160")
	case SHA3_224:
		return moxierun.Lit("SHA3-224")
	case SHA3_256:
		return moxierun.Lit("SHA3-256")
	case SHA3_384:
		return moxierun.Lit("SHA3-384")
	case SHA3_512:
		return moxierun.Lit("SHA3-512")
	case SHA512_224:
		return moxierun.Lit("SHA-512/224")
	case SHA512_256:
		return moxierun.Lit("SHA-512/256")
	case BLAKE2s_256:
		return moxierun.Lit("BLAKE2s-256")
	case BLAKE2b_256:
		return moxierun.Lit("BLAKE2b-256")
	case BLAKE2b_384:
		return moxierun.Lit("BLAKE2b-384")
	case BLAKE2b_512:
		return moxierun.Lit("BLAKE2b-512")
	default:
		return []byte(moxierun.Concat(moxierun.Lit("unknown hash value "), []byte(strconv.Itoa(int32(h)))))
	}
	panic("moxie: unreachable")
}

const (
	MD4         Hash = 1 + 0
	MD5              = Hash(1 + 1)
	SHA1             = Hash(1 + 2)
	SHA224           = Hash(1 + 3)
	SHA256           = Hash(1 + 4)
	SHA384           = Hash(1 + 5)
	SHA512           = Hash(1 + 6)
	MD5SHA1          = Hash(1 + 7)
	RIPEMD160        = Hash(1 + 8)
	SHA3_224         = Hash(1 + 9)
	SHA3_256         = Hash(1 + 10)
	SHA3_384         = Hash(1 + 11)
	SHA3_512         = Hash(1 + 12)
	SHA512_224       = Hash(1 + 13)
	SHA512_256       = Hash(1 + 14)
	BLAKE2s_256      = Hash(1 + 15)
	BLAKE2b_256      = Hash(1 + 16)
	BLAKE2b_384      = Hash(1 + 17)
	BLAKE2b_512      = Hash(1 + 18)
	maxHash          = Hash(1 + 19)
)

var digestSizes []uint8

func init() {
	digestSizes = make([]uint8, maxHash)
	digestSizes[MD4] = 16
	digestSizes[MD5] = 16
	digestSizes[SHA1] = 20
	digestSizes[SHA224] = 28
	digestSizes[SHA256] = 32
	digestSizes[SHA384] = 48
	digestSizes[SHA512] = 64
	digestSizes[SHA512_224] = 28
	digestSizes[SHA512_256] = 32
	digestSizes[SHA3_224] = 28
	digestSizes[SHA3_256] = 32
	digestSizes[SHA3_384] = 48
	digestSizes[SHA3_512] = 64
	digestSizes[MD5SHA1] = 36
	digestSizes[RIPEMD160] = 20
	digestSizes[BLAKE2s_256] = 32
	digestSizes[BLAKE2b_256] = 32
	digestSizes[BLAKE2b_384] = 48
	digestSizes[BLAKE2b_512] = 64
}

func _digestSizes() (sizes []uint8) { return digestSizes }

func HashSize(h Hash) (n int32) {
	if h > 0 && h < maxHash {
		ds := _digestSizes()
		_ = ds
		return int32(ds[h])
	}
	moxierun.Fatal(moxierun.Lit("crypto: Size of unknown hash function"))
	panic("moxie: unreachable")
}

func HashNew(h Hash) (nh hash.Hash) {
	switch h {
	case MD5:
		return md5.New()
	case SHA1:
		return sha1.New()
	case SHA224:
		return sha256.New224()
	case SHA256:
		return sha256.New()
	case SHA384:
		return sha512.New384()
	case SHA512:
		return sha512.New()
	case SHA512_224:
		return sha512.New512_224()
	case SHA512_256:
		return sha512.New512_256()
	case SHA3_224:
		return sha3.New224()
	case SHA3_256:
		return sha3.New256()
	case SHA3_384:
		return sha3.New384()
	case SHA3_512:
		return sha3.New512()
	}
	var msg []byte
	_ = msg
	msg = moxierun.Push(msg, moxierun.Lit("crypto: requested hash function #")...)
	msg = moxierun.Push(msg, strconv.Itoa(int32(h))...)
	msg = moxierun.Push(msg, moxierun.Lit(" is unavailable")...)
	moxierun.Fatal(msg)
	panic("moxie: unreachable")
}

func HashAvailable(h Hash) (okay bool) {
	switch h {
	case MD5, SHA1, SHA224, SHA256, SHA384, SHA512, SHA512_224, SHA512_256, SHA3_224, SHA3_256, SHA3_384, SHA3_512:
		return true
	}
	return false
}

type PublicKey interface {
	Equal(x PublicKey) bool
}

type PrivateKey interface {
	Public() PublicKey
	Equal(x PrivateKey) bool
}

type Signer interface {
	Public() PublicKey
	Sign(rand io.Reader, digest []byte, opts SignerOpts) (signature []byte, err error)
}

type MessageSigner interface {
	Signer
	SignMessage(rand io.Reader, msg []byte, opts SignerOpts) (signature []byte, err error)
}

type SignerOpts interface {
	HashFunc() Hash
}

type Decrypter interface {
	Public() PublicKey
	Decrypt(rand io.Reader, msg []byte, opts DecrypterOpts) (plaintext []byte, err error)
}

type DecrypterOpts interface {
	DecrypterOption()
}

type Decapsulator interface {
	Encapsulator() Encapsulator
	Decapsulate(ciphertext []byte) (sharedKey []byte, err error)
}

type Encapsulator interface {
	Bytes() []byte
	Encapsulate() (sharedKey []byte, ciphertext []byte)
}

func SignMessage(signer Signer, rand io.Reader, msg []byte, opts SignerOpts) (signature []byte, err error) {
	if ms, ok := signer.(MessageSigner); ok {
		return ms.SignMessage(rand, msg, opts)
	}
	if opts.HashFunc() != 0 {
		h := HashNew(opts.HashFunc())
		_ = h
		h.Write(msg)
		msg = h.Sum(nil)
	}
	return signer.Sign(rand, msg, opts)
}

package secp256k1

import (
	"moxieout/crypto/rand"
	"moxieout/io"
	"moxieout/moxierun"
)

type SecretKey struct {
	Key ModNScalar
}

type PrivateKey = SecretKey

func NewSecretKey(key *ModNScalar) (out *SecretKey) {
	return &SecretKey{Key: *key}
}

func NewPrivateKey(key *ModNScalar) (out *SecretKey) {
	return NewSecretKey(key)
}

func SecKeyFromBytes(secKeyBytes []byte) (out *SecretKey) {
	var secKey SecretKey
	_ = secKey
	secKey.Key.SetByteSlice(secKeyBytes)
	return &secKey
}

func PrivKeyFromBytes(secKeyBytes []byte) (out *SecretKey) {
	return SecKeyFromBytes(secKeyBytes)
}

func generateSecretKey(rnd io.Reader) (out *SecretKey, derr error) {

	var key SecretKey
	_ = key
	b32 := make([]byte, 32)
	_ = b32
	for valid := false; !valid; {
		if _, err := io.ReadFull(rnd, b32); err != nil {
			return nil, err
		}

		overflow := key.Key.SetBytes(b32)
		_ = overflow
		valid = (key.Key.IsZeroBit() | overflow) == 0
	}
	zeroBytes(b32)
	return &key, nil
}

func GenerateSecretKey() (out *SecretKey, derr error) {
	return generateSecretKey(rand.Reader())
}

func GeneratePrivateKey() (out *SecretKey, derr error) {
	return GenerateSecretKey()
}

func GenerateSecretKeyFromRand(rnd io.Reader) (out *SecretKey, derr error) {
	return generateSecretKey(rnd)
}

func GeneratePrivateKeyFromRand(rnd io.Reader) (out *SecretKey, derr error) {
	return GenerateSecretKeyFromRand(rnd)
}

func (p *SecretKey) PubKey() (out *PublicKey) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*SecretKey).PubKey called on nil"))
	}
	var result JacobianPoint
	_ = result
	ScalarBaseMultNonConst(&p.Key, &result)
	result.ToAffine()
	return NewPublicKey(&result.X, &result.Y)
}

func (p *SecretKey) Zero() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*SecretKey).Zero called on nil"))
	}
	p.Key.Zero()
}

var SecKeyBytesLen int32 = 32

func (p *SecretKey) Serialize() (b []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*SecretKey).Serialize called on nil"))
	}
	secKeyBytes := make([]byte, SecKeyBytesLen)
	_ = secKeyBytes
	p.Key.PutBytes(secKeyBytes)
	return []byte(secKeyBytes)
}

//mxtogo:generated stringer
func (v SecretKey) String() string {
	return string(moxierun.Render(v))
}

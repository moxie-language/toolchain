package ed25519

import (
	"moxieout/crypto"
	"moxieout/crypto/internal/fips140/ed25519"
	"moxieout/crypto/internal/fips140only"
	cryptorand "moxieout/crypto/rand"
	"moxieout/crypto/subtle"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/strconv"
)

var PublicKeySize int32 = 32

var PrivateKeySize int32 = 64

var SignatureSize int32 = 64

var SeedSize int32 = 32

type PublicKey []byte

func PublicKeyOf(b []byte) (out PublicKey) { return PublicKey(b) }

func (k *PublicKey) Bytes() (b []byte) {
	if k == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ed25519.(*PublicKey).Bytes called on nil"))
	}
	return *k
}

func (pub PublicKey) Equal(x crypto.PublicKey) (okay bool) {
	xx, ok := moxierun.AssertOK[PublicKey](x)
	_ = xx
	_ = ok
	if !ok {
		return false
	}
	return subtle.ConstantTimeCompare(pub, []byte(xx)) == 1
}

type PrivateKey []byte

func (k *PrivateKey) Bytes() (b []byte) {
	if k == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ed25519.(*PrivateKey).Bytes called on nil"))
	}
	return *k
}

func (priv *PrivateKey) Public() (out crypto.PublicKey) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ed25519.(*PrivateKey).Public called on nil"))
	}
	publicKey := make([]byte, PublicKeySize)
	_ = publicKey
	mxutil.CopyFrom(publicKey, *priv, 32)
	return func() crypto.PublicKey {
		__moxie_iface_tmp := PublicKey(publicKey)
		return &__moxie_iface_tmp
	}()
}

func (priv PrivateKey) Equal(x crypto.PrivateKey) (okay bool) {
	xx, ok := moxierun.AssertOK[PrivateKey](x)
	_ = xx
	_ = ok
	if !ok {
		return false
	}
	return subtle.ConstantTimeCompare(priv, []byte(xx)) == 1
}

func (priv *PrivateKey) Seed() (b []byte) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ed25519.(*PrivateKey).Seed called on nil"))
	}
	return []byte(moxierun.Push(make([]byte, 0, SeedSize), moxierun.Reslice((*priv), int32(0), int32(SeedSize))...))
}

func (priv *PrivateKey) Sign(rand io.Reader, message []byte, opts crypto.SignerOpts) (signature []byte, err error) {
	if priv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ed25519.(*PrivateKey).Sign called on nil"))
	}
	k, err := ed25519.NewPrivateKey(*priv)
	_ = k
	_ = err
	if err != nil {
		return nil, err
	}
	hash := opts.HashFunc()
	_ = hash
	context := moxierun.Lit("")
	_ = context
	if o, ok := opts.(*Options); ok {
		context = []byte(o.Context)
	}
	switch {
	case hash == crypto.SHA512:
		return ed25519.SignPH(k, message, context)
	case hash == crypto.Hash(0) && int32(len(context)) != 0:
		if fips140only.Enabled {
			return nil, errors.New(moxierun.Lit("crypto/ed25519: use of Ed25519ctx is not allowed in FIPS 140-only mode"))
		}
		return ed25519.SignCtx(k, message, context)
	case hash == crypto.Hash(0):
		return []byte(ed25519.Sign(k, message)), nil
	default:
		return nil, errors.New(moxierun.Lit("ed25519: expected opts.HashFunc() zero (unhashed message, for standard Ed25519) or SHA-512 (for Ed25519ph)"))
	}
	panic("moxie: unreachable")
}

type Options struct {
	Hash    crypto.Hash
	Context []byte
}

func (o *Options) HashFunc() (out crypto.Hash) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ed25519.(*Options).HashFunc called on nil"))
	}
	return o.Hash
}

func GenerateKey(rand io.Reader) (out PublicKey, res PrivateKey, derr error) {
	if rand == nil {
		rand = cryptorand.Reader()
	}
	seed := make([]byte, SeedSize)
	_ = seed
	if _, err := io.ReadFull(rand, seed); err != nil {
		return moxierun.Clone(PublicKey{}), moxierun.Clone(PrivateKey{}), err
	}
	privateKey := NewKeyFromSeed(seed)
	_ = privateKey
	publicKey := moxierun.Assert[PublicKey](privateKey.Public())
	_ = publicKey
	return moxierun.Clone(publicKey), moxierun.Clone(privateKey), nil
}

func NewKeyFromSeed(seed []byte) (out PrivateKey) {

	privateKey := make([]byte, PrivateKeySize)
	_ = privateKey
	newKeyFromSeed(privateKey, seed)
	return PrivateKey(privateKey)
}

func newKeyFromSeed(privateKey []byte, seed []byte) {
	k, err := ed25519.NewPrivateKeyFromSeed(seed)
	_ = k
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Concat(moxierun.Lit("ed25519: bad seed length: "), []byte(strconv.Itoa(int32(len(seed))))))
	}
	copy(privateKey, k.Bytes())
}

func Sign(privateKey PrivateKey, message []byte) (b []byte) {

	signature := make([]byte, SignatureSize)
	_ = signature
	sign(signature, privateKey, message)
	return []byte(signature)
}

func sign(signature []byte, privateKey PrivateKey, message []byte) {
	k, err := ed25519.NewPrivateKey(privateKey)
	_ = k
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Concat(moxierun.Lit("ed25519: bad private key: "), []byte(err.Error())))
	}
	sig := ed25519.Sign(k, message)
	_ = sig
	copy(signature, sig)
}

func Verify(publicKey PublicKey, message []byte, sig []byte) (ok bool) {
	return VerifyWithOptions(publicKey, message, sig, &Options{Hash: crypto.Hash(0)}) == nil
}

func VerifyWithOptions(publicKey PublicKey, message []byte, sig []byte, opts *Options) (derr error) {
	if l := int32(int32(len(publicKey))); l != PublicKeySize {
		moxierun.Fatal(moxierun.Concat(moxierun.Lit("ed25519: bad public key length: "), []byte(strconv.Itoa(l))))
	}
	k, err := ed25519.NewPublicKey(publicKey)
	_ = k
	_ = err
	if err != nil {
		return err
	}
	switch {
	case opts.Hash == crypto.SHA512:
		return ed25519.VerifyPH(k, message, sig, []byte(opts.Context))
	case opts.Hash == crypto.Hash(0) && int32(len(opts.Context)) != 0:
		if fips140only.Enabled {
			return errors.New(moxierun.Lit("crypto/ed25519: use of Ed25519ctx is not allowed in FIPS 140-only mode"))
		}
		return ed25519.VerifyCtx(k, message, sig, []byte(opts.Context))
	case opts.Hash == crypto.Hash(0):
		return ed25519.Verify(k, message, sig)
	default:
		return errors.New(moxierun.Lit("ed25519: expected opts.Hash zero (unhashed message, for standard Ed25519) or SHA-512 (for Ed25519ph)"))
	}
	panic("moxie: unreachable")
}

//mxtogo:generated stringer
func (v Options) String() string {
	return string(moxierun.Render(v))
}

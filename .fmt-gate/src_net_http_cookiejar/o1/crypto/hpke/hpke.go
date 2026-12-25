package hpke

import (
	"moxieout/errors"
	"moxieout/moxierun"
)

type KDF interface {
	ID() uint16
}

type AEAD interface {
	ID() uint16
}

type KEM interface {
	GenerateKey() (PrivateKey, error)
	NewPrivateKey([]byte) (PrivateKey, error)
	NewPublicKey([]byte) (PublicKey, error)
	DeriveKeyPair(ikm []byte) (PrivateKey, error)
}

type PublicKey interface {
	Bytes() []byte
}

type PrivateKey interface {
	PublicKey() PublicKey
	Bytes() []byte
}

type Sender struct {
}

func (s Sender) Seal(aad []byte, plaintext []byte) (b []byte, derr error) {
	return nil, errors.New(moxierun.Lit("hpke: not implemented"))
}

type Recipient struct {
}

func (r Recipient) Open(aad []byte, ciphertext []byte) (b []byte, derr error) {
	return nil, errors.New(moxierun.Lit("hpke: not implemented"))
}

func NewSender(pk PublicKey, kdf KDF, aead AEAD, info []byte) (enc []byte, s *Sender, err error) {
	return nil, nil, errors.New(moxierun.Lit("hpke: not implemented"))
}

func NewRecipient(enc []byte, k PrivateKey, kdf KDF, aead AEAD, info []byte) (out *Recipient, derr error) {
	return nil, errors.New(moxierun.Lit("hpke: not implemented"))
}

func NewKEM(id uint16) (out KEM, derr error) {
	return nil, errors.New(moxierun.Lit("hpke: KEM not implemented"))
}

func NewKDF(id uint16) (out KDF, derr error) {
	return nil, errors.New(moxierun.Lit("hpke: KDF not implemented"))
}

func NewAEAD(id uint16) (out AEAD, derr error) {
	return nil, errors.New(moxierun.Lit("hpke: AEAD not implemented"))
}

//mxtogo:generated stringer
func (v Sender) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Recipient) String() string {
	return string(moxierun.Render(v))
}

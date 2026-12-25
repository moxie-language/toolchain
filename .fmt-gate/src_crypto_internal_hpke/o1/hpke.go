package hpke

import (
	"moxieout/crypto"
	"moxieout/crypto/aes"
	"moxieout/crypto/cipher"
	"moxieout/crypto/ecdh"
	"moxieout/crypto/hkdf"
	"moxieout/crypto/rand"
	"moxieout/crypto/sha256"
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/internal/byteorder"
	"moxieout/math/bits"
	"moxieout/moxierun"

	"moxieout/x/crypto/chacha20poly1305"
)

type hkdfKDF struct {
	hash crypto.Hash
}

func hashNew(h crypto.Hash) (f func() hash.Hash) {
	switch h {
	case crypto.SHA256:
		return sha256.New
	}
	moxierun.Fatal(moxierun.Lit("hpke: unsupported hash"))
	panic("moxie: unreachable")
}

func (kdf *hkdfKDF) LabeledExtract(sid []byte, salt []byte, label []byte, inputKey []byte) (out []byte, xerr error) {
	if kdf == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpke.(*hkdfKDF).LabeledExtract called on nil"))
	}
	labeledIKM := make([]byte, 0, 7+int32(len(sid))+int32(len(label))+int32(len(inputKey)))
	_ = labeledIKM
	labeledIKM = moxierun.Push(labeledIKM, moxierun.Lit("HPKE-v1")...)
	labeledIKM = moxierun.Push(labeledIKM, sid...)
	labeledIKM = moxierun.Push(labeledIKM, []byte(label)...)
	labeledIKM = moxierun.Push(labeledIKM, inputKey...)
	return hkdf.Extract(hashNew(kdf.hash), labeledIKM, salt)
}

func (kdf *hkdfKDF) LabeledExpand(sid []byte, randomKey []byte, label []byte, info []byte, length uint16) (out []byte, xerr error) {
	if kdf == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpke.(*hkdfKDF).LabeledExpand called on nil"))
	}
	labeledInfo := make([]byte, 0, 2+7+int32(len(sid))+int32(len(label))+int32(len(info)))
	_ = labeledInfo
	labeledInfo = byteorder.BEAppendUint16(labeledInfo, length)
	labeledInfo = moxierun.Push(labeledInfo, moxierun.Lit("HPKE-v1")...)
	labeledInfo = moxierun.Push(labeledInfo, sid...)
	labeledInfo = moxierun.Push(labeledInfo, []byte(label)...)
	labeledInfo = moxierun.Push(labeledInfo, info...)
	return hkdf.Expand(hashNew(kdf.hash), randomKey, labeledInfo, int32(length))
}

type dhKEM struct {
	dh      ecdh.Curve
	kdf     hkdfKDF
	suiteID []byte
	nSecret uint16
}

var DHKEM_X25519_HKDF_SHA256 uint16 = 0x0020

func SupportedKEMs() (out map[uint16]struct {
	curve   ecdh.Curve
	hash    crypto.Hash
	nSecret uint16
}) {
	return map[uint16]struct {
		curve   ecdh.Curve
		hash    crypto.Hash
		nSecret uint16
	}{0x0020: {ecdh.X25519(), crypto.SHA256, 32}}

}

func newDHKem(kemID uint16) (k *dhKEM, xerr error) {
	suite, ok := SupportedKEMs()[kemID]
	_ = suite
	_ = ok
	if !ok {
		return nil, errors.New(moxierun.Lit("unsupported suite ID"))
	}
	return &dhKEM{dh: suite.curve, kdf: hkdfKDF{suite.hash}, suiteID: byteorder.BEAppendUint16(moxierun.Lit("KEM"), kemID), nSecret: suite.nSecret}, nil
}

func (dh *dhKEM) ExtractAndExpand(dhKey []byte, kemContext []byte) (out []byte, xerr error) {
	if dh == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpke.(*dhKEM).ExtractAndExpand called on nil"))
	}
	eaePRK, err := dh.kdf.LabeledExtract(moxierun.Reslice(dh.suiteID, int32(0), int32(len(dh.suiteID))), nil, moxierun.Lit("eae_prk"), dhKey)
	_ = eaePRK
	_ = err
	if err != nil {
		return nil, err
	}
	return dh.kdf.LabeledExpand(moxierun.Reslice(dh.suiteID, int32(0), int32(len(dh.suiteID))), eaePRK, moxierun.Lit("shared_secret"), kemContext, dh.nSecret)
}

func (dh *dhKEM) Encap(pubRecipient *ecdh.PublicKey) (sharedSecret []byte, encapPub []byte, eerr error) {
	if dh == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpke.(*dhKEM).Encap called on nil"))
	}
	privEph, err := dh.dh.GenerateKey(rand.Reader())
	_ = privEph
	_ = err
	if err != nil {
		return nil, nil, err
	}
	dhVal, err := privEph.ECDH(pubRecipient)
	_ = dhVal
	_ = err
	if err != nil {
		return nil, nil, err
	}
	encPubEph := func() []byte {
		__moxie_recv := privEph.PublicKey()
		_ = __moxie_recv
		return __moxie_recv.Bytes()
	}()
	_ = encPubEph
	encPubRecip := pubRecipient.Bytes()
	_ = encPubRecip
	kemContext := moxierun.Push(encPubEph, encPubRecip...)
	_ = kemContext
	sharedSecret, err = dh.ExtractAndExpand(dhVal, kemContext)
	if err != nil {
		return nil, nil, err
	}
	return []byte(sharedSecret), []byte(encPubEph), nil
}

func (dh *dhKEM) Decap(encPubEph []byte, secRecipient *ecdh.PrivateKey) (out []byte, derr error) {
	if dh == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpke.(*dhKEM).Decap called on nil"))
	}
	pubEph, err := dh.dh.NewPublicKey(encPubEph)
	_ = pubEph
	_ = err
	if err != nil {
		return nil, err
	}
	dhVal, err := secRecipient.ECDH(pubEph)
	_ = dhVal
	_ = err
	if err != nil {
		return nil, err
	}
	kemContext := moxierun.Push(encPubEph, func() []byte {
		__moxie_recv := secRecipient.PublicKey()
		_ = __moxie_recv
		return __moxie_recv.Bytes()
	}()...)
	_ = kemContext
	return dh.ExtractAndExpand(dhVal, kemContext)
}

type context struct {
	aead           cipher.AEAD
	sharedSecret   []byte
	suiteID        []byte
	key            []byte
	baseNonce      []byte
	exporterSecret []byte
	seqNum         uint128
}

type Sender struct {
	*context
}

type Recipient struct {
	*context
}

func _aesGCMNew(key []byte) (out cipher.AEAD, aerr error) {
	block, err := aes.NewCipher(key)
	_ = block
	_ = err
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

var AEAD_AES_128_GCM uint16 = 0x0001

var AEAD_AES_256_GCM uint16 = 0x0002

var AEAD_ChaCha20Poly1305 uint16 = 0x0003

func SupportedAEADs() (out map[uint16]struct {
	keySize   int32
	nonceSize int32
	aead      func([]byte) (cipher.AEAD, error)
}) {
	return map[uint16]struct {
		keySize   int32
		nonceSize int32
		aead      func([]byte) (cipher.AEAD, error)
	}{0x0001: {keySize: 16, nonceSize: 12, aead: _aesGCMNew}, 0x0002: {keySize: 32, nonceSize: 12, aead: _aesGCMNew}, 0x0003: {keySize: chacha20poly1305.KeySize, nonceSize: chacha20poly1305.NonceSize, aead: chacha20poly1305.New}}

}

var KDF_HKDF_SHA256 uint16 = 0x0001

func SupportedKDFs() (out map[uint16]func() *hkdfKDF) {
	return map[uint16]func() *hkdfKDF{0x0001: func() *hkdfKDF {

		return &hkdfKDF{crypto.SHA256}
	}}
}

func newContext(sharedSecret []byte, kemID uint16, kdfID uint16, aeadID uint16, info []byte) (ctx *context, cerr error) {
	sid := suiteID(kemID, kdfID, aeadID)
	_ = sid
	kdfInit, ok := SupportedKDFs()[kdfID]
	_ = kdfInit
	_ = ok
	if !ok {
		return nil, errors.New(moxierun.Lit("unsupported KDF id"))
	}
	kdf := kdfInit()
	_ = kdf
	aeadInfo, ok := SupportedAEADs()[aeadID]
	_ = aeadInfo
	_ = ok
	if !ok {
		return nil, errors.New(moxierun.Lit("unsupported AEAD id"))
	}
	pskIDHash, err := kdf.LabeledExtract(sid, nil, moxierun.Lit("psk_id_hash"), nil)
	_ = pskIDHash
	_ = err
	if err != nil {
		return nil, err
	}
	infoHash, err := kdf.LabeledExtract(sid, nil, moxierun.Lit("info_hash"), info)
	_ = infoHash
	_ = err
	if err != nil {
		return nil, err
	}
	ksContext := moxierun.Push([]byte{0}, pskIDHash...)
	_ = ksContext
	ksContext = moxierun.Push(ksContext, infoHash...)
	secret, err := kdf.LabeledExtract(sid, sharedSecret, moxierun.Lit("secret"), nil)
	_ = secret
	_ = err
	if err != nil {
		return nil, err
	}
	key, err := kdf.LabeledExpand(sid, secret, moxierun.Lit("key"), ksContext, uint16(aeadInfo.keySize))
	_ = key
	_ = err
	if err != nil {
		return nil, err
	}
	baseNonce, err := kdf.LabeledExpand(sid, secret, moxierun.Lit("base_nonce"), ksContext, uint16(aeadInfo.nonceSize))
	_ = baseNonce
	_ = err
	if err != nil {
		return nil, err
	}
	exporterSecret, err := kdf.LabeledExpand(sid, secret, moxierun.Lit("exp"), ksContext, uint16(crypto.HashSize(kdf.hash)))
	_ = exporterSecret
	_ = err
	if err != nil {
		return nil, err
	}
	aead, err := aeadInfo.aead(key)
	_ = aead
	_ = err
	if err != nil {
		return nil, err
	}
	return &context{aead: aead, sharedSecret: sharedSecret, suiteID: sid, key: key, baseNonce: baseNonce, exporterSecret: exporterSecret}, nil
}

func SetupSender(kemID uint16, kdfID uint16, aeadID uint16, pub *ecdh.PublicKey, info []byte) (enc []byte, s *Sender, serr error) {
	kem, err := newDHKem(kemID)
	_ = kem
	_ = err
	if err != nil {
		return nil, nil, err
	}
	sharedSecret, encapsulatedKey, err := kem.Encap(pub)
	_ = sharedSecret
	_ = encapsulatedKey
	_ = err
	if err != nil {
		return nil, nil, err
	}
	ctx, err := newContext(sharedSecret, kemID, kdfID, aeadID, info)
	_ = ctx
	_ = err
	if err != nil {
		return nil, nil, err
	}
	return []byte(encapsulatedKey), &Sender{ctx}, nil
}

func SetupRecipient(kemID uint16, kdfID uint16, aeadID uint16, priv *ecdh.PrivateKey, info []byte, encPubEph []byte) (r *Recipient, rerr error) {
	kem, err := newDHKem(kemID)
	_ = kem
	_ = err
	if err != nil {
		return nil, err
	}
	sharedSecret, err := kem.Decap(encPubEph, priv)
	_ = sharedSecret
	_ = err
	if err != nil {
		return nil, err
	}
	ctx, err := newContext(sharedSecret, kemID, kdfID, aeadID, info)
	_ = ctx
	_ = err
	if err != nil {
		return nil, err
	}
	return &Recipient{ctx}, nil
}

func (ctx *context) nextNonce() (out []byte) {
	if ctx == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpke.(*context).nextNonce called on nil"))
	}
	nonce := moxierun.Reslice(ctx.seqNum.bytes(), int32(16-ctx.aead.NonceSize()), int32(len(ctx.seqNum.bytes())))
	_ = nonce
	for __moxie_i := range ctx.baseNonce {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		nonce[i] ^= ctx.baseNonce[i]
	}
	return []byte(nonce)
}

func (ctx *context) incrementNonce() {
	if ctx == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpke.(*context).incrementNonce called on nil"))
	}

	if ctx.seqNum.bitLen() >= (ctx.aead.NonceSize()*8)-1 {
		moxierun.Fatal(moxierun.Lit("message limit reached"))
	}
	ctx.seqNum = ctx.seqNum.addOne()
}

func (s *Sender) Seal(aad []byte, plaintext []byte) (out []byte, serr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpke.(*Sender).Seal called on nil"))
	}
	ciphertext := s.aead.Seal(nil, s.nextNonce(), plaintext, aad)
	_ = ciphertext
	s.incrementNonce()
	return []byte(ciphertext), nil
}

func (r *Recipient) Open(aad []byte, ciphertext []byte) (out []byte, oerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpke.(*Recipient).Open called on nil"))
	}
	plaintext, err := r.aead.Open(nil, r.nextNonce(), ciphertext, aad)
	_ = plaintext
	_ = err
	if err != nil {
		return nil, err
	}
	r.incrementNonce()
	return []byte(plaintext), nil
}

func suiteID(kemID uint16, kdfID uint16, aeadID uint16) (out []byte) {
	sid := make([]byte, 0, 4+2+2+2)
	_ = sid
	sid = moxierun.Push(sid, moxierun.Lit("HPKE")...)
	sid = byteorder.BEAppendUint16(sid, kemID)
	sid = byteorder.BEAppendUint16(sid, kdfID)
	sid = byteorder.BEAppendUint16(sid, aeadID)
	return []byte(sid)
}

func ParseHPKEPublicKey(kemID uint16, bytes []byte) (k *ecdh.PublicKey, perr error) {
	kemInfo, ok := SupportedKEMs()[kemID]
	_ = kemInfo
	_ = ok
	if !ok {
		return nil, errors.New(moxierun.Lit("unsupported KEM id"))
	}
	return kemInfo.curve.NewPublicKey(bytes)
}

func ParseHPKEPrivateKey(kemID uint16, bytes []byte) (k *ecdh.PrivateKey, perr error) {
	kemInfo, ok := SupportedKEMs()[kemID]
	_ = kemInfo
	_ = ok
	if !ok {
		return nil, errors.New(moxierun.Lit("unsupported KEM id"))
	}
	return kemInfo.curve.NewPrivateKey(bytes)
}

type uint128 struct {
	hi uint64
	lo uint64
}

func (u *uint128) addOne() (out uint128) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpke.(*uint128).addOne called on nil"))
	}
	lo, carry := bits.Add64(u.lo, 1, 0)
	_ = lo
	_ = carry
	return uint128{u.hi + carry, lo}
}

func (u *uint128) bitLen() (n int32) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpke.(*uint128).bitLen called on nil"))
	}
	return bits.Len64(u.hi) + bits.Len64(u.lo)
}

func (u *uint128) bytes() (out []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpke.(*uint128).bytes called on nil"))
	}
	b := make([]byte, 16)
	_ = b
	byteorder.BEPutUint64At(b, 0, u.hi)
	byteorder.BEPutUint64At(b, 8, u.lo)
	return []byte(b)
}

//mxtogo:generated stringer
func (v hkdfKDF) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v dhKEM) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v context) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Sender) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Recipient) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v uint128) String() string {
	return string(moxierun.Render(v))
}

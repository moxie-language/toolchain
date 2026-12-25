package tls

import (
	"moxieout/crypto"
	"moxieout/crypto/hmac"
	"moxieout/crypto/internal/fips140/tls12"
	"moxieout/crypto/md5"
	"moxieout/crypto/sha1"
	"moxieout/crypto/sha256"
	"moxieout/crypto/sha512"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/hash"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type prfFunc interface {
	prf(secret []byte, label []byte, seed []byte, keyLen int32) (rb []byte)
}

type tls10PRF struct {
}

func (p tls10PRF) prf(secret []byte, label []byte, seed []byte, keyLen int32) (rb []byte) {
	return []byte(prf10(secret, label, seed, keyLen))
}

type tls12PRF struct {
	hashFunc func() hash.Hash
}

func (p *tls12PRF) prf(secret []byte, label []byte, seed []byte, keyLen int32) (rb []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*tls12PRF).prf called on nil"))
	}
	return []byte(tls12.PRF(p.hashFunc, secret, label, seed, keyLen))
}

func splitPreMasterSecret(secret []byte) (s1 []byte, s2 []byte) {
	s1 = moxierun.Reslice(secret, int32(0), int32((int32(len(secret))+1)/2))
	s2 = moxierun.Reslice(secret, int32(int32(len(secret))/2), int32(len(secret)))
	return s1, s2
}

func pHash(result []byte, secret []byte, seed []byte, hfn func() hash.Hash) {
	h := hmac.New(hfn, secret)
	_ = h
	h.Write(seed)
	a := h.Sum(nil)
	_ = a
	var j int32 = 0
	_ = j
	for j < int32(len(result)) {
		h.Reset()
		h.Write(a)
		h.Write(seed)
		b := h.Sum(nil)
		_ = b
		mxutil.CopyAt(result, j, b)
		j += int32(len(b))
		h.Reset()
		h.Write(a)
		a = h.Sum(nil)
	}
}

func prf10(secret []byte, label []byte, seed []byte, keyLen int32) (rb []byte) {
	result := make([]byte, keyLen)
	_ = result
	hashSHA1 := sha1.New
	_ = hashSHA1
	hashMD5 := md5.New
	_ = hashMD5
	labelAndSeed := make([]byte, int32(len(label))+int32(len(seed)))
	_ = labelAndSeed
	copy(labelAndSeed, label)
	mxutil.CopyAt(labelAndSeed, int32(len(label)), seed)
	s1, s2 := splitPreMasterSecret(secret)
	_ = s1
	_ = s2
	pHash(result, s1, labelAndSeed, hashMD5)
	result2 := make([]byte, int32(len(result)))
	_ = result2
	pHash(result2, s2, labelAndSeed, hashSHA1)
	for __moxie_i, b := range result2 {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		result[i] ^= b
	}
	return []byte(result)
}

func prf12(hashFunc func() hash.Hash) (rprfFunc prfFunc) {
	return &tls12PRF{hashFunc: hashFunc}
}

var masterSecretLength int32 = 48

var finishedVerifyLength int32 = 12

var masterSecretLabel = moxierun.Lit("master secret")

var extendedMasterSecretLabel = moxierun.Lit("extended master secret")

var keyExpansionLabel = moxierun.Lit("key expansion")

var clientFinishedLabel = moxierun.Lit("client finished")

var serverFinishedLabel = moxierun.Lit("server finished")

func prfAndHashForVersion(version uint16, suite *cipherSuite) (rprfFunc prfFunc, rhash crypto.Hash) {
	switch version {
	case VersionTLS10, VersionTLS11:
		return &tls10PRF{}, crypto.Hash(0)
	case VersionTLS12:
		if suite.flags&suiteSHA384 != 0 {
			return moxierun.Clone(prf12(sha512.New384)), crypto.SHA384
		}
		return moxierun.Clone(prf12(sha256.New)), crypto.SHA256
	default:
		moxierun.Fatal(moxierun.Lit("unknown version"))
	}
	panic("moxie: unreachable")
}

func prfForVersion(version uint16, suite *cipherSuite) (rprfFunc prfFunc) {
	prf, _ := prfAndHashForVersion(version, suite)
	_ = prf
	return prf
}

func masterFromPreMasterSecret(version uint16, suite *cipherSuite, preMasterSecret []byte, clientRandom []byte, serverRandom []byte) (rb []byte) {
	seed := make([]byte, 0, int32(len(clientRandom))+int32(len(serverRandom)))
	_ = seed
	seed = moxierun.Push(seed, clientRandom...)
	seed = moxierun.Push(seed, serverRandom...)
	return []byte(prfForVersion(version, suite).prf(preMasterSecret, masterSecretLabel, seed, masterSecretLength))
}

func extMasterFromPreMasterSecret(version uint16, suite *cipherSuite, preMasterSecret []byte, transcript []byte) (rb []byte) {
	if version == VersionTLS12 {

		var hashFunc func() hash.Hash = sha256.New
		_ = hashFunc
		if suite.flags&suiteSHA384 != 0 {
			hashFunc = sha512.New384
		}
		return []byte(tls12.MasterSecret(hashFunc, preMasterSecret, transcript))
	}
	return []byte(prfForVersion(version, suite).prf(preMasterSecret, extendedMasterSecretLabel, transcript, masterSecretLength))
}

func keysFromMasterSecret(version uint16, suite *cipherSuite, masterSecret []byte, clientRandom []byte, serverRandom []byte, macLen int32, keyLen int32, ivLen int32) (clientMAC []byte, serverMAC []byte, clientKey []byte, serverKey []byte, clientIV []byte, serverIV []byte) {
	seed := make([]byte, 0, int32(len(serverRandom))+int32(len(clientRandom)))
	_ = seed
	seed = moxierun.Push(seed, serverRandom...)
	seed = moxierun.Push(seed, clientRandom...)
	n := 2*macLen + 2*keyLen + 2*ivLen
	_ = n
	keyMaterial := prfForVersion(version, suite).prf(masterSecret, keyExpansionLabel, seed, n)
	_ = keyMaterial
	clientMAC = moxierun.Reslice(keyMaterial, int32(0), int32(macLen))
	keyMaterial = moxierun.Reslice(keyMaterial, int32(macLen), int32(len(keyMaterial)))
	serverMAC = moxierun.Reslice(keyMaterial, int32(0), int32(macLen))
	keyMaterial = moxierun.Reslice(keyMaterial, int32(macLen), int32(len(keyMaterial)))
	clientKey = moxierun.Reslice(keyMaterial, int32(0), int32(keyLen))
	keyMaterial = moxierun.Reslice(keyMaterial, int32(keyLen), int32(len(keyMaterial)))
	serverKey = moxierun.Reslice(keyMaterial, int32(0), int32(keyLen))
	keyMaterial = moxierun.Reslice(keyMaterial, int32(keyLen), int32(len(keyMaterial)))
	clientIV = moxierun.Reslice(keyMaterial, int32(0), int32(ivLen))
	keyMaterial = moxierun.Reslice(keyMaterial, int32(ivLen), int32(len(keyMaterial)))
	serverIV = moxierun.Reslice(keyMaterial, int32(0), int32(ivLen))
	return clientMAC, serverMAC, clientKey, serverKey, clientIV, serverIV
}

func newFinishedHash(version uint16, cs *cipherSuite) (rfinishedHash finishedHash) {
	var buffer []byte
	_ = buffer
	if version >= VersionTLS12 {
		buffer = []byte{}
	}
	prf, h := prfAndHashForVersion(version, cs)
	_ = prf
	_ = h
	if h != 0 {
		return finishedHash{crypto.HashNew(h), crypto.HashNew(h), nil, nil, buffer, version, prf}
	}
	return finishedHash{sha1.New(), sha1.New(), md5.New(), md5.New(), buffer, version, prf}
}

type finishedHash struct {
	client    hash.Hash
	server    hash.Hash
	clientMD5 hash.Hash
	serverMD5 hash.Hash
	buffer    []byte
	version   uint16
	prf       prfFunc
}

func (h *finishedHash) Write(msg []byte) (n int32, err error) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*finishedHash).Write called on nil"))
	}
	h.client.Write(msg)
	h.server.Write(msg)
	if h.version < VersionTLS12 {
		h.clientMD5.Write(msg)
		h.serverMD5.Write(msg)
	}
	if !moxierun.BytesEqual(h.buffer, nil) {
		h.buffer = moxierun.Push(h.buffer, msg...)
	}
	return int32(len(msg)), nil
}

func (h *finishedHash) Sum() (rb []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*finishedHash).Sum called on nil"))
	}
	if h.version >= VersionTLS12 {
		return []byte(h.client.Sum(nil))
	}
	out := make([]byte, 0, md5.Size+sha1.Size)
	_ = out
	out = h.clientMD5.Sum(out)
	return []byte(h.client.Sum(out))
}

func (h *finishedHash) clientSum(masterSecret []byte) (rb []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*finishedHash).clientSum called on nil"))
	}
	return []byte(h.prf.prf(masterSecret, clientFinishedLabel, h.Sum(), finishedVerifyLength))
}

func (h *finishedHash) serverSum(masterSecret []byte) (rb []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*finishedHash).serverSum called on nil"))
	}
	return []byte(h.prf.prf(masterSecret, serverFinishedLabel, h.Sum(), finishedVerifyLength))
}

func (h *finishedHash) hashForClientCertificate(sigType uint8) (rb []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*finishedHash).hashForClientCertificate called on nil"))
	}
	if sigType == signatureECDSA {
		return []byte(h.server.Sum(nil))
	}
	return []byte(h.Sum())
}

func (h *finishedHash) discardHandshakeBuffer() {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*finishedHash).discardHandshakeBuffer called on nil"))
	}
	h.buffer = nil
}

type ekmFunc interface {
	ekm(label []byte, ctxInfo []byte, length int32) (rb []byte, rerr error)
}

type noEKMRenegotiation struct {
}

func (n noEKMRenegotiation) ekm(label []byte, ctxInfo []byte, length int32) (rb []byte, rerr error) {
	return nil, errors.New(moxierun.Lit("crypto/tls: ExportKeyingMaterial is unavailable when renegotiation is enabled"))
}

type noEKMNoEMS struct {
}

func (n noEKMNoEMS) ekm(label []byte, ctxInfo []byte, length int32) (rb []byte, rerr error) {
	return nil, errors.New(moxierun.Lit("crypto/tls: ExportKeyingMaterial is unavailable when neither TLS 1.3 nor Extended Master Secret are negotiated; override with GODEBUG=tlsunsafeekm=1"))
}

type ekmFromMasterSecretState struct {
	version      uint16
	suite        *cipherSuite
	masterSecret []byte
	clientRandom []byte
	serverRandom []byte
}

func (c *Conn) setEKMFromMasterSecret(version uint16, suite *cipherSuite, masterSecret []byte, clientRandom []byte, serverRandom []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).setEKMFromMasterSecret called on nil"))
	}
	ms := make([]byte, int32(len(masterSecret)))
	_ = ms
	copy(ms, masterSecret)
	cr := make([]byte, int32(len(clientRandom)))
	_ = cr
	copy(cr, clientRandom)
	sr := make([]byte, int32(len(serverRandom)))
	_ = sr
	copy(sr, serverRandom)
	c.ekm = &ekmFromMasterSecretState{version: version, suite: suite, masterSecret: ms, clientRandom: cr, serverRandom: sr}
}

func (e *ekmFromMasterSecretState) ekm(label []byte, ctxInfo []byte, length int32) (rb []byte, rerr error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*ekmFromMasterSecretState).ekm called on nil"))
	}
	switch {
	case moxierun.BytesEqual(label, moxierun.Lit("client finished")), moxierun.BytesEqual(label, moxierun.Lit("server finished")), moxierun.BytesEqual(label, moxierun.Lit("master secret")), moxierun.BytesEqual(label, moxierun.Lit("key expansion")):

		return nil, fmt.Errorf(moxierun.Lit("crypto/tls: reserved ExportKeyingMaterial label: %s"), label)
	}
	var seedLen int32 = int32(len(e.serverRandom)) + int32(len(e.clientRandom))
	_ = seedLen
	if !moxierun.BytesEqual(ctxInfo, nil) {
		seedLen += 2 + int32(len(ctxInfo))
	}
	seed := make([]byte, 0, seedLen)
	_ = seed
	seed = moxierun.Push(seed, e.clientRandom...)
	seed = moxierun.Push(seed, e.serverRandom...)
	if !moxierun.BytesEqual(ctxInfo, nil) {
		if int32(len(ctxInfo)) >= 1<<16 {
			return nil, fmt.Errorf(moxierun.Lit("crypto/tls: ExportKeyingMaterial ctxInfo too long"))
		}
		seed = moxierun.Push(seed, byte(int32(len(ctxInfo))>>8), byte(int32(len(ctxInfo))))
		seed = moxierun.Push(seed, ctxInfo...)
	}
	return []byte(prfForVersion(e.version, e.suite).prf(e.masterSecret, label, seed, length)), nil
}

//mxtogo:generated stringer
func (v tls10PRF) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v tls12PRF) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v finishedHash) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v noEKMRenegotiation) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v noEKMNoEMS) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ekmFromMasterSecretState) String() string {
	return string(moxierun.Render(v))
}

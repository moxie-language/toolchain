package tls

import (
	"moxieout/crypto"
	"moxieout/crypto/ecdh"
	"moxieout/crypto/hmac"
	"moxieout/crypto/internal/fips140/tls13"
	"moxieout/crypto/mlkem"
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/io"
	"moxieout/moxierun"
)

func (c *cipherSuiteTLS13) nextTrafficSecret(trafficSecret []byte) (rb []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*cipherSuiteTLS13).nextTrafficSecret called on nil"))
	}
	return []byte(tls13.ExpandLabel(c.hashNew, trafficSecret, moxierun.Lit("traffic upd"), nil, crypto.HashSize(c.hash)))
}

func (c *cipherSuiteTLS13) trafficKey(trafficSecret []byte) (key []byte, iv []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*cipherSuiteTLS13).trafficKey called on nil"))
	}
	key = tls13.ExpandLabel(c.hashNew, trafficSecret, moxierun.Lit("key"), nil, c.keyLen)
	iv = tls13.ExpandLabel(c.hashNew, trafficSecret, moxierun.Lit("iv"), nil, aeadNonceLength)
	return key, iv
}

func (c *cipherSuiteTLS13) finishedHash(baseKey []byte, transcript hash.Hash) (rb []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*cipherSuiteTLS13).finishedHash called on nil"))
	}
	finishedKey := tls13.ExpandLabel(c.hashNew, baseKey, moxierun.Lit("finished"), nil, crypto.HashSize(c.hash))
	_ = finishedKey
	verifyData := hmac.New(c.hashNew, finishedKey)
	_ = verifyData
	verifyData.Write(transcript.Sum(nil))
	return []byte(verifyData.Sum(nil))
}

type exporterMasterSecretEKM struct {
	expMasterSecret *tls13.ExporterMasterSecret
}

func (e *exporterMasterSecretEKM) ekm(label []byte, ctxInfo []byte, length int32) (rb []byte, rerr error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*exporterMasterSecretEKM).ekm called on nil"))
	}
	return []byte(e.expMasterSecret.Exporter(label, ctxInfo, length)), nil
}

func (c *Conn) setEKM13(ms *tls13.MasterSecret, transcript hash.Hash) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).setEKM13 called on nil"))
	}
	c.ekm = &exporterMasterSecretEKM{expMasterSecret: ms.ExporterMasterSecret(transcript)}
}

type keySharePrivateKeys struct {
	ecdhe *ecdh.PrivateKey
	mlkem crypto.Decapsulator
}

type keyExchange interface {
	keyShares(rnd io.Reader) (*keySharePrivateKeys, []keyShare, error)
	serverSharedSecret(rnd io.Reader, clientKeyShare []byte) ([]byte, keyShare, error)
	clientSharedSecret(priv *keySharePrivateKeys, serverKeyShare []byte) ([]byte, error)
}

func keyExchangeForCurveID(id CurveID) (rkeyExchange keyExchange, rerr error) {
	newMLKEMPrivateKey768 := func(b []byte) (crypto.Decapsulator, error) {
		return mlkem.NewDecapsulationKey768(b)
	}
	_ = newMLKEMPrivateKey768
	newMLKEMPrivateKey1024 := func(b []byte) (crypto.Decapsulator, error) {
		return mlkem.NewDecapsulationKey1024(b)
	}
	_ = newMLKEMPrivateKey1024
	newMLKEMPublicKey768 := func(b []byte) (crypto.Encapsulator, error) {
		return mlkem.NewEncapsulationKey768(b)
	}
	_ = newMLKEMPublicKey768
	newMLKEMPublicKey1024 := func(b []byte) (crypto.Encapsulator, error) {
		return mlkem.NewEncapsulationKey1024(b)
	}
	_ = newMLKEMPublicKey1024
	switch id {
	case X25519:
		return &ecdhKeyExchange{id, ecdh.X25519()}, nil
	case CurveP256:
		return &ecdhKeyExchange{id, ecdh.P256()}, nil
	case CurveP384:
		return &ecdhKeyExchange{id, ecdh.P384()}, nil
	case CurveP521:
		return &ecdhKeyExchange{id, ecdh.P521()}, nil
	case X25519MLKEM768:
		return &hybridKeyExchange{id, ecdhKeyExchange{X25519, ecdh.X25519()}, 32, mlkem.EncapsulationKeySize768, mlkem.CiphertextSize768, newMLKEMPrivateKey768, newMLKEMPublicKey768}, nil
	case SecP256r1MLKEM768:
		return &hybridKeyExchange{id, ecdhKeyExchange{CurveP256, ecdh.P256()}, 65, mlkem.EncapsulationKeySize768, mlkem.CiphertextSize768, newMLKEMPrivateKey768, newMLKEMPublicKey768}, nil
	case SecP384r1MLKEM1024:
		return &hybridKeyExchange{id, ecdhKeyExchange{CurveP384, ecdh.P384()}, 97, mlkem.EncapsulationKeySize1024, mlkem.CiphertextSize1024, newMLKEMPrivateKey1024, newMLKEMPublicKey1024}, nil
	default:
		return nil, errors.New(moxierun.Lit("tls: unsupported key exchange"))
	}
	panic("moxie: unreachable")
}

type ecdhKeyExchange struct {
	id    CurveID
	curve ecdh.Curve
}

func (ke *ecdhKeyExchange) keyShares(rnd io.Reader) (rkeySharePrivateKeys *keySharePrivateKeys, rkeyShare []keyShare, rerr error) {
	if ke == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*ecdhKeyExchange).keyShares called on nil"))
	}
	priv, err1 := ke.curve.GenerateKey(rnd)
	_ = priv
	_ = err1
	if err1 != nil {
		return nil, nil, err1
	}
	return &keySharePrivateKeys{ecdhe: priv}, moxierun.Clone([]keyShare{{ke.id, func() []byte {
		__moxie_recv := priv.PublicKey()
		_ = __moxie_recv
		return __moxie_recv.Bytes()
	}()}}), nil
}

func (ke *ecdhKeyExchange) serverSharedSecret(rnd io.Reader, clientKeyShare []byte) (rb []byte, rkeyShare keyShare, rerr error) {
	if ke == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*ecdhKeyExchange).serverSharedSecret called on nil"))
	}
	key, err := ke.curve.GenerateKey(rnd)
	_ = key
	_ = err
	if err != nil {
		return nil, moxierun.Clone(keyShare{}), err
	}
	peerKey, err := ke.curve.NewPublicKey(clientKeyShare)
	_ = peerKey
	_ = err
	if err != nil {
		return nil, moxierun.Clone(keyShare{}), err
	}
	sharedKey, err := key.ECDH(peerKey)
	_ = sharedKey
	_ = err
	if err != nil {
		return nil, moxierun.Clone(keyShare{}), err
	}
	return []byte(sharedKey), moxierun.Clone(keyShare{ke.id, func() []byte {
		__moxie_recv := key.PublicKey()
		_ = __moxie_recv
		return __moxie_recv.Bytes()
	}()}), nil
}

func (ke *ecdhKeyExchange) clientSharedSecret(priv *keySharePrivateKeys, serverKeyShare []byte) (rb []byte, rerr error) {
	if ke == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*ecdhKeyExchange).clientSharedSecret called on nil"))
	}
	peerKey, err := ke.curve.NewPublicKey(serverKeyShare)
	_ = peerKey
	_ = err
	if err != nil {
		return nil, err
	}
	sharedKey, err := priv.ecdhe.ECDH(peerKey)
	_ = sharedKey
	_ = err
	if err != nil {
		return nil, err
	}
	return []byte(sharedKey), nil
}

type hybridKeyExchange struct {
	id                  CurveID
	ecdh                ecdhKeyExchange
	ecdhElementSize     int32
	mlkemPublicKeySize  int32
	mlkemCiphertextSize int32
	newMLKEMPrivateKey  func([]byte) (crypto.Decapsulator, error)
	newMLKEMPublicKey   func([]byte) (crypto.Encapsulator, error)
}

func (ke *hybridKeyExchange) keyShares(rnd io.Reader) (rkeySharePrivateKeys *keySharePrivateKeys, rkeyShare []keyShare, rerr error) {
	if ke == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*hybridKeyExchange).keyShares called on nil"))
	}
	priv, ecdhShares, err2 := ke.ecdh.keyShares(rnd)
	_ = priv
	_ = ecdhShares
	_ = err2
	if err2 != nil {
		return nil, nil, err2
	}
	seed := make([]byte, mlkem.SeedSize)
	_ = seed
	if _, err1 := io.ReadFull(rnd, seed); err1 != nil {
		return nil, nil, err1
	}
	priv.mlkem, err2 = ke.newMLKEMPrivateKey(seed)
	if err2 != nil {
		return nil, nil, err2
	}
	var shareData []byte
	_ = shareData

	if ke.id == X25519MLKEM768 {
		shareData = moxierun.Push(priv.mlkem.Encapsulator().Bytes(), ecdhShares[0].data...)
	} else {
		shareData = moxierun.Push(ecdhShares[0].data, priv.mlkem.Encapsulator().Bytes()...)
	}
	return priv, moxierun.Clone([]keyShare{{ke.id, shareData}, ecdhShares[0]}), nil
}

func (ke *hybridKeyExchange) serverSharedSecret(rnd io.Reader, clientKeyShare []byte) (rb []byte, rkeyShare keyShare, rerr error) {
	if ke == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*hybridKeyExchange).serverSharedSecret called on nil"))
	}
	if int32(len(clientKeyShare)) != ke.ecdhElementSize+ke.mlkemPublicKeySize {
		return nil, moxierun.Clone(keyShare{}), errors.New(moxierun.Lit("tls: invalid client key share length for hybrid key exchange"))
	}
	var ecdhShareData, mlkemShareData []byte
	_ = ecdhShareData
	_ = mlkemShareData
	if ke.id == X25519MLKEM768 {
		mlkemShareData = moxierun.Reslice(clientKeyShare, int32(0), int32(ke.mlkemPublicKeySize))
		ecdhShareData = moxierun.Reslice(clientKeyShare, int32(ke.mlkemPublicKeySize), int32(len(clientKeyShare)))
	} else {
		ecdhShareData = moxierun.Reslice(clientKeyShare, int32(0), int32(ke.ecdhElementSize))
		mlkemShareData = moxierun.Reslice(clientKeyShare, int32(ke.ecdhElementSize), int32(len(clientKeyShare)))
	}
	ecdhSharedSecret, ks, err := ke.ecdh.serverSharedSecret(rnd, ecdhShareData)
	_ = ecdhSharedSecret
	_ = ks
	_ = err
	if err != nil {
		return nil, moxierun.Clone(keyShare{}), err
	}
	mlkemPeerKey, err := ke.newMLKEMPublicKey(mlkemShareData)
	_ = mlkemPeerKey
	_ = err
	if err != nil {
		return nil, moxierun.Clone(keyShare{}), err
	}
	mlkemSharedSecret, mlkemKeyShare := mlkemPeerKey.Encapsulate()
	_ = mlkemSharedSecret
	_ = mlkemKeyShare
	var sharedKey []byte
	_ = sharedKey
	if ke.id == X25519MLKEM768 {
		sharedKey = moxierun.Push(mlkemSharedSecret, ecdhSharedSecret...)
		ks.data = moxierun.Push(mlkemKeyShare, ks.data...)
	} else {
		sharedKey = moxierun.Push(ecdhSharedSecret, mlkemSharedSecret...)
		ks.data = moxierun.Push(ks.data, mlkemKeyShare...)
	}
	ks.group = ke.id
	return []byte(sharedKey), moxierun.Clone(ks), nil
}

func (ke *hybridKeyExchange) clientSharedSecret(priv *keySharePrivateKeys, serverKeyShare []byte) (rb []byte, rerr error) {
	if ke == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*hybridKeyExchange).clientSharedSecret called on nil"))
	}
	if int32(len(serverKeyShare)) != ke.ecdhElementSize+ke.mlkemCiphertextSize {
		return nil, errors.New(moxierun.Lit("tls: invalid server key share length for hybrid key exchange"))
	}
	var ecdhShareData, mlkemShareData []byte
	_ = ecdhShareData
	_ = mlkemShareData
	if ke.id == X25519MLKEM768 {
		mlkemShareData = moxierun.Reslice(serverKeyShare, int32(0), int32(ke.mlkemCiphertextSize))
		ecdhShareData = moxierun.Reslice(serverKeyShare, int32(ke.mlkemCiphertextSize), int32(len(serverKeyShare)))
	} else {
		ecdhShareData = moxierun.Reslice(serverKeyShare, int32(0), int32(ke.ecdhElementSize))
		mlkemShareData = moxierun.Reslice(serverKeyShare, int32(ke.ecdhElementSize), int32(len(serverKeyShare)))
	}
	ecdhSharedSecret, err := ke.ecdh.clientSharedSecret(priv, ecdhShareData)
	_ = ecdhSharedSecret
	_ = err
	if err != nil {
		return nil, err
	}
	mlkemSharedSecret, err := priv.mlkem.Decapsulate(mlkemShareData)
	_ = mlkemSharedSecret
	_ = err
	if err != nil {
		return nil, err
	}
	var sharedKey []byte
	_ = sharedKey
	if ke.id == X25519MLKEM768 {
		sharedKey = moxierun.Push(mlkemSharedSecret, ecdhSharedSecret...)
	} else {
		sharedKey = moxierun.Push(ecdhSharedSecret, mlkemSharedSecret...)
	}
	return []byte(sharedKey), nil
}

//mxtogo:generated stringer
func (v exporterMasterSecretEKM) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v keySharePrivateKeys) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ecdhKeyExchange) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v hybridKeyExchange) String() string {
	return string(moxierun.Render(v))
}

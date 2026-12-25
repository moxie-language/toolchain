package tls

import (
	"moxieout/bytes"
	"moxieout/crypto/hpke"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxierun"

	"moxieout/x/crypto/cryptobyte"
)

type echCipher struct {
	KDFID  uint16
	AEADID uint16
}

type echExtension struct {
	Type uint16
	Data []byte
}

type echConfig struct {
	raw                  []byte
	Version              uint16
	Length               uint16
	ConfigID             uint8
	KemID                uint16
	PublicKey            []byte
	SymmetricCipherSuite []echCipher
	MaxNameLength        uint8
	PublicName           []byte
	Extensions           []echExtension
}

var errMalformedECHConfigList error

type echConfigErr struct {
	field []byte
}

func (e echConfigErr) Error() (rs string) {
	if int32(len(e.field)) == 0 {
		return string(moxierun.Lit("tls: malformed ECHConfig"))
	}
	return string(fmt.Sprintf(moxierun.Lit("tls: malformed ECHConfig, invalid %s field"), e.field))
}

func (e echConfigErr) String() (rs string) { return string(e.Error()) }

func parseECHConfig(enc []byte) (skip bool, ec echConfig, err error) {
	s := cryptobyte.String(enc)
	_ = s
	ec.raw = []byte(enc)
	if !s.ReadUint16(&ec.Version) {
		return false, moxierun.Clone(echConfig{}), &echConfigErr{moxierun.Lit("version")}
	}
	if !s.ReadUint16(&ec.Length) {
		return false, moxierun.Clone(echConfig{}), &echConfigErr{moxierun.Lit("length")}
	}
	if int32(len(ec.raw)) < int32(ec.Length)+4 {
		return false, moxierun.Clone(echConfig{}), &echConfigErr{moxierun.Lit("length")}
	}
	ec.raw = moxierun.Resize(ec.raw, int32(ec.Length+4))
	if ec.Version != extensionEncryptedClientHello {
		s.Skip(int32(ec.Length))
		return true, moxierun.Clone(echConfig{}), nil
	}
	if !s.ReadUint8(&ec.ConfigID) {
		return false, moxierun.Clone(echConfig{}), &echConfigErr{moxierun.Lit("config_id")}
	}
	if !s.ReadUint16(&ec.KemID) {
		return false, moxierun.Clone(echConfig{}), &echConfigErr{moxierun.Lit("kem_id")}
	}
	if !readUint16LengthPrefixed(&s, &ec.PublicKey) {
		return false, moxierun.Clone(echConfig{}), &echConfigErr{moxierun.Lit("public_key")}
	}
	var cipherSuites cryptobyte.String
	_ = cipherSuites
	if !s.ReadUint16LengthPrefixed(&cipherSuites) {
		return false, moxierun.Clone(echConfig{}), &echConfigErr{moxierun.Lit("cipher_suites")}
	}
	for !cipherSuites.Empty() {
		var c echCipher
		_ = c
		if !cipherSuites.ReadUint16(&c.KDFID) {
			return false, moxierun.Clone(echConfig{}), &echConfigErr{moxierun.Lit("cipher_suites kdf_id")}
		}
		if !cipherSuites.ReadUint16(&c.AEADID) {
			return false, moxierun.Clone(echConfig{}), &echConfigErr{moxierun.Lit("cipher_suites aead_id")}
		}
		ec.SymmetricCipherSuite = moxierun.Push(ec.SymmetricCipherSuite, c)
	}
	if !s.ReadUint8(&ec.MaxNameLength) {
		return false, moxierun.Clone(echConfig{}), &echConfigErr{moxierun.Lit("maximum_name_length")}
	}
	var publicName cryptobyte.String
	_ = publicName
	if !s.ReadUint8LengthPrefixed(&publicName) {
		return false, moxierun.Clone(echConfig{}), &echConfigErr{moxierun.Lit("public_name")}
	}
	ec.PublicName = publicName
	var extensions cryptobyte.String
	_ = extensions
	if !s.ReadUint16LengthPrefixed(&extensions) {
		return false, moxierun.Clone(echConfig{}), &echConfigErr{moxierun.Lit("extensions")}
	}
	for !extensions.Empty() {
		var e echExtension
		_ = e
		if !extensions.ReadUint16(&e.Type) {
			return false, moxierun.Clone(echConfig{}), &echConfigErr{moxierun.Lit("extensions type")}
		}
		if !extensions.ReadUint16LengthPrefixed((*cryptobyte.String)(&e.Data)) {
			return false, moxierun.Clone(echConfig{}), &echConfigErr{moxierun.Lit("extensions data")}
		}
		ec.Extensions = moxierun.Push(ec.Extensions, e)
	}
	return false, moxierun.Clone(ec), nil
}

func parseECHConfigList(data []byte) (rechConfig []echConfig, rerr error) {
	s := cryptobyte.String(data)
	_ = s
	var length uint16
	_ = length
	if !s.ReadUint16(&length) {
		return nil, errMalformedECHConfigList
	}
	if length != uint16(int32(len(data))-2) {
		return nil, errMalformedECHConfigList
	}
	var configs []echConfig
	_ = configs
	for int32(len(s)) > 0 {
		if int32(len(s)) < 4 {
			return nil, errors.New(moxierun.Lit("tls: malformed ECHConfig"))
		}
		configLen := uint16(s[2])<<8 | uint16(s[3])
		_ = configLen
		skip, ec, err := parseECHConfig(s)
		_ = skip
		_ = ec
		_ = err
		if err != nil {
			return nil, err
		}
		s = moxierun.Reslice(s, int32(configLen+4), int32(len(s)))
		if !skip {
			configs = moxierun.Push(configs, ec)
		}
	}
	return moxierun.Clone(configs), nil
}

func pickECHConfig(list []echConfig) (rechConfig *echConfig, rpublicKey hpke.PublicKey, rkDF hpke.KDF, raEAD hpke.AEAD) {
	for _, ec := range list {
		_ = ec
		if !validDNSName([]byte(ec.PublicName)) {
			continue
		}
		var unsupportedExt bool
		_ = unsupportedExt
		for _, ext := range ec.Extensions {
			_ = ext

			if ext.Type&uint16(1<<15) != 0 {
				unsupportedExt = true
			}
		}
		if unsupportedExt {
			continue
		}
		kem, err4 := hpke.NewKEM(ec.KemID)
		_ = kem
		_ = err4
		if err4 != nil {
			continue
		}
		pub, err3 := kem.NewPublicKey(ec.PublicKey)
		_ = pub
		_ = err3
		if err3 != nil {

			continue
		}
		for _, cs := range ec.SymmetricCipherSuite {
			_ = cs

			kdf, err2 := hpke.NewKDF(cs.KDFID)
			_ = kdf
			_ = err2
			if err2 != nil {
				continue
			}
			aead1, err1 := hpke.NewAEAD(cs.AEADID)
			_ = aead1
			_ = err1
			if err1 != nil {
				continue
			}
			return &ec, moxierun.Clone(pub), moxierun.Clone(kdf), moxierun.Clone(aead1)
		}
	}
	return nil, nil, nil, nil
}

func encodeInnerClientHello(inner *clientHelloMsg, maxNameLength int32) (rb []byte, rerr error) {
	h, err := inner.marshalMsg(true)
	_ = h
	_ = err
	if err != nil {
		return nil, err
	}
	h = moxierun.Reslice(h, int32(4), int32(len(h)))
	var paddingLen int32
	_ = paddingLen
	if int32(len(inner.serverName)) != 0 {
		paddingLen = max(0, maxNameLength-int32(len(inner.serverName)))
	} else {
		paddingLen = maxNameLength + 9
	}
	paddingLen = 31 - ((int32(len(h)) + paddingLen - 1) % 32)
	return []byte(moxierun.Push(h, make([]byte, paddingLen)...)), nil
}

func skipUint8LengthPrefixed(s *cryptobyte.String) (rok bool) {
	var skip uint8
	_ = skip
	if !s.ReadUint8(&skip) {
		return false
	}
	return s.Skip(int32(skip))
}

func skipUint16LengthPrefixed(s *cryptobyte.String) (rok bool) {
	var skip uint16
	_ = skip
	if !s.ReadUint16(&skip) {
		return false
	}
	return s.Skip(int32(skip))
}

type rawExtension struct {
	extType uint16
	data    []byte
}

func extractRawExtensions(hello *clientHelloMsg) (rrawExtension []rawExtension, rerr error) {
	s := cryptobyte.String(hello.original)
	_ = s
	if !s.Skip(4+2+32) || !skipUint8LengthPrefixed(&s) || !skipUint16LengthPrefixed(&s) || !skipUint8LengthPrefixed(&s) {

		return nil, errors.New(moxierun.Lit("tls: malformed outer client hello"))
	}
	var rawExtensions []rawExtension
	_ = rawExtensions
	var extensions cryptobyte.String
	_ = extensions
	if !s.ReadUint16LengthPrefixed(&extensions) {
		return nil, errors.New(moxierun.Lit("tls: malformed outer client hello"))
	}
	for !extensions.Empty() {
		var extension uint16
		_ = extension
		var extData cryptobyte.String
		_ = extData
		if !extensions.ReadUint16(&extension) || !extensions.ReadUint16LengthPrefixed(&extData) {
			return nil, errors.New(moxierun.Lit("tls: invalid inner client hello"))
		}
		rawExtensions = moxierun.Push(rawExtensions, rawExtension{extension, extData})
	}
	return moxierun.Clone(rawExtensions), nil
}

func marshalInnerClientHello(recon *cryptobyte.Builder, versionAndRandom []byte, cipherSuites []byte, compressionMethods []byte, outer *clientHelloMsg, extensions cryptobyte.String, rawOuterExts []rawExtension) (rerr error) {
	recon.AddBytes(versionAndRandom)
	recon.BeginUint8LengthPrefixed()
	recon.AddBytes(outer.sessionId)
	recon.EndLengthPrefixed()
	recon.BeginUint16LengthPrefixed()
	recon.AddBytes(cipherSuites)
	recon.EndLengthPrefixed()
	recon.BeginUint8LengthPrefixed()
	recon.AddBytes(compressionMethods)
	recon.EndLengthPrefixed()
	recon.BeginUint16LengthPrefixed()
	for !extensions.Empty() {
		var extension uint16
		_ = extension
		var extData cryptobyte.String
		_ = extData
		if !extensions.ReadUint16(&extension) || !extensions.ReadUint16LengthPrefixed(&extData) {
			recon.SetError(errors.New(moxierun.Lit("tls: invalid inner client hello")))
			return errors.New(moxierun.Lit("tls: invalid inner client hello"))
		}
		if extension == extensionECHOuterExtensions {
			if !extData.ReadUint8LengthPrefixed(&extData) {
				recon.SetError(errors.New(moxierun.Lit("tls: invalid inner client hello")))
				return errors.New(moxierun.Lit("tls: invalid inner client hello"))
			}
			var i int32
			_ = i
			for !extData.Empty() {
				var extType uint16
				_ = extType
				if !extData.ReadUint16(&extType) {
					recon.SetError(errors.New(moxierun.Lit("tls: invalid inner client hello")))
					return errors.New(moxierun.Lit("tls: invalid inner client hello"))
				}
				if extType == extensionEncryptedClientHello {
					recon.SetError(errors.New(moxierun.Lit("tls: invalid outer extensions")))
					return errors.New(moxierun.Lit("tls: invalid outer extensions"))
				}
				for ; i <= int32(len(rawOuterExts)); i++ {
					if i == int32(len(rawOuterExts)) {
						recon.SetError(errors.New(moxierun.Lit("tls: invalid outer extensions")))
						return errors.New(moxierun.Lit("tls: invalid outer extensions"))
					}
					if rawOuterExts[i].extType == extType {
						break
					}
				}
				recon.AddUint16(rawOuterExts[i].extType)
				recon.BeginUint16LengthPrefixed()
				recon.AddBytes(rawOuterExts[i].data)
				recon.EndLengthPrefixed()
			}
		} else {
			recon.AddUint16(extension)
			recon.BeginUint16LengthPrefixed()
			recon.AddBytes(extData)
			recon.EndLengthPrefixed()
		}
	}
	recon.EndLengthPrefixed()
	return nil
}

func decodeInnerClientHello(outer *clientHelloMsg, encoded []byte) (rclientHelloMsg *clientHelloMsg, rerr error) {

	innerReader := cryptobyte.String(encoded)
	_ = innerReader
	var versionAndRandom, sessionID, cipherSuites, compressionMethods []byte
	_ = versionAndRandom
	_ = sessionID
	_ = cipherSuites
	_ = compressionMethods
	var extensions cryptobyte.String
	_ = extensions
	if !innerReader.ReadBytes(&versionAndRandom, 2+32) || !readUint8LengthPrefixed(&innerReader, &sessionID) || int32(len(sessionID)) != 0 || !readUint16LengthPrefixed(&innerReader, &cipherSuites) || !readUint8LengthPrefixed(&innerReader, &compressionMethods) || !innerReader.ReadUint16LengthPrefixed(&extensions) {
		return nil, errors.New(moxierun.Lit("tls: invalid inner client hello"))
	}

	for _, p := range innerReader {
		_ = p
		if p != 0 {
			return nil, errors.New(moxierun.Lit("tls: invalid inner client hello"))
		}
	}
	rawOuterExts, err := extractRawExtensions(outer)
	_ = rawOuterExts
	_ = err
	if err != nil {
		return nil, err
	}
	recon := cryptobyte.NewBuilder(nil)
	_ = recon
	recon.AddUint8(typeClientHello)
	recon.BeginUint24LengthPrefixed()
	err2 := marshalInnerClientHello(recon, versionAndRandom, cipherSuites, compressionMethods, outer, extensions, rawOuterExts)
	_ = err2
	if err2 != nil {
		return nil, err2
	}
	recon.EndLengthPrefixed()
	reconBytes, err := recon.Bytes()
	_ = reconBytes
	_ = err
	if err != nil {
		return nil, err
	}
	inner := &clientHelloMsg{}
	_ = inner
	if !inner.unmarshal(reconBytes) {
		return nil, errors.New(moxierun.Lit("tls: invalid reconstructed inner client hello"))
	}
	if !bytes.Equal(inner.encryptedClientHello, []byte{uint8(innerECHExt)}) {
		return nil, errInvalidECHExt
	}
	hasTLS13 := false
	_ = hasTLS13
	for _, v := range inner.supportedVersions {
		_ = v

		if v&0x0F0F == 0x0A0A && v&0xff == v>>8 {
			continue
		}

		if v == VersionTLS13 {
			hasTLS13 = true
		} else if v < VersionTLS13 {

			return nil, errors.New(moxierun.Lit("tls: client sent encrypted_client_hello extension with unsupported versions"))
		}
	}
	if !hasTLS13 {
		return nil, errors.New(moxierun.Lit("tls: client sent encrypted_client_hello extension but did not offer TLS 1.3"))
	}
	return inner, nil
}

func decryptECHPayload(ctxInfo *hpke.Recipient, hello []byte, payload []byte) (rb []byte, rerr error) {
	outerAAD := bytes.Replace(moxierun.Reslice(hello, int32(4), int32(len(hello))), payload, make([]byte, int32(len(payload))), 1)
	_ = outerAAD
	return ctxInfo.Open(outerAAD, payload)
}

func generateOuterECHExt(id uint8, kdfID uint16, aeadID uint16, encodedKey []byte, payload []byte) (rb []byte, rerr error) {
	var b cryptobyte.Builder
	_ = b
	b.AddUint8(0)
	b.AddUint16(kdfID)
	b.AddUint16(aeadID)
	b.AddUint8(id)
	b.BeginUint16LengthPrefixed()
	b.AddBytes(encodedKey)
	b.EndLengthPrefixed()
	b.BeginUint16LengthPrefixed()
	b.AddBytes(payload)
	b.EndLengthPrefixed()
	return b.Bytes()
}

func computeAndUpdateOuterECHExtension(outer *clientHelloMsg, inner *clientHelloMsg, ech *echClientContext, useKey bool) (rerr error) {
	var encapKey []byte
	_ = encapKey
	if useKey {
		encapKey = ech.encapsulatedKey
	}
	encodedInner, err := encodeInnerClientHello(inner, int32(ech.config.MaxNameLength))
	_ = encodedInner
	_ = err
	if err != nil {
		return err
	}
	var encryptedLen int32 = int32(len(encodedInner)) + 16
	_ = encryptedLen
	outer.encryptedClientHello, err = generateOuterECHExt(ech.config.ConfigID, ech.kdfID, ech.aeadID, encapKey, make([]byte, encryptedLen))
	if err != nil {
		return err
	}
	serializedOuter, err := outer.marshal()
	_ = serializedOuter
	_ = err
	if err != nil {
		return err
	}
	serializedOuter = moxierun.Reslice(serializedOuter, int32(4), int32(len(serializedOuter)))
	encryptedInner, err := ech.hpkeContext.Seal(serializedOuter, encodedInner)
	_ = encryptedInner
	_ = err
	if err != nil {
		return err
	}
	outer.encryptedClientHello, err = generateOuterECHExt(ech.config.ConfigID, ech.kdfID, ech.aeadID, encapKey, encryptedInner)
	if err != nil {
		return err
	}
	return nil
}

func validDNSName(name []byte) (rok bool) {
	if int32(len(name)) > 253 {
		return false
	}
	labels := bytes.Split(name, moxierun.Lit("."))
	_ = labels
	if int32(len(labels)) <= 1 {
		return false
	}
	for _, l := range labels {
		_ = l
		var labelLen int32 = int32(len(l))
		_ = labelLen
		if labelLen == 0 {
			return false
		}
		for __moxie_i, r := range l {
			_ = __moxie_i
			_ = r
			var i int32 = int32(__moxie_i)
			_ = i
			if r == '-' && (i == 0 || i == labelLen-1) {
				return false
			}
			if (r < '0' || r > '9') && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && r != '-' {
				return false
			}
		}
	}
	return true
}

type ECHRejectionError struct {
	RetryConfigList []byte
}

func (e ECHRejectionError) Error() (rs string) {
	return string(moxierun.Lit("tls: server rejected ECH"))
}

func (e ECHRejectionError) String() (rs string) { return string(e.Error()) }

var errMalformedECHExt error

var errInvalidECHExt error

type echExtType uint8

var innerECHExt echExtType = 1

var outerECHExt echExtType = 0

func parseECHExt(ext []byte) (echType echExtType, cs echCipher, configID uint8, encap []byte, payload []byte, err error) {
	data := make([]byte, int32(len(ext)))
	_ = data
	copy(data, ext)
	s := cryptobyte.String(data)
	_ = s
	var echInt uint8
	_ = echInt
	if !s.ReadUint8(&echInt) {
		err = errMalformedECHExt
		return echType, cs, configID, encap, payload, err
	}
	echType = echExtType(echInt)
	if echType == innerECHExt {
		if !s.Empty() {
			err = errMalformedECHExt
			return echType, cs, configID, encap, payload, err
		}
		return echType, cs, 0, nil, nil, nil
	}
	if echType != outerECHExt {
		err = errInvalidECHExt
		return echType, cs, configID, encap, payload, err
	}
	if !s.ReadUint16(&cs.KDFID) {
		err = errMalformedECHExt
		return echType, cs, configID, encap, payload, err
	}
	if !s.ReadUint16(&cs.AEADID) {
		err = errMalformedECHExt
		return echType, cs, configID, encap, payload, err
	}
	if !s.ReadUint8(&configID) {
		err = errMalformedECHExt
		return echType, cs, configID, encap, payload, err
	}
	if !readUint16LengthPrefixed(&s, &encap) {
		err = errMalformedECHExt
		return echType, cs, configID, encap, payload, err
	}
	if !readUint16LengthPrefixed(&s, &payload) {
		err = errMalformedECHExt
		return echType, cs, configID, encap, payload, err
	}

	return echType, cs, configID, []byte(bytes.Clone(encap)), []byte(bytes.Clone(payload)), nil
}

func (c *Conn) processECHClientHello(outer *clientHelloMsg, echKeys []EncryptedClientHelloKey) (rclientHelloMsg *clientHelloMsg, rechServerContext *echServerContext, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).processECHClientHello called on nil"))
	}
	echType, echCiphersuite, configID, encap, payload, err9 := parseECHExt(outer.encryptedClientHello)
	_ = echType
	_ = echCiphersuite
	_ = configID
	_ = encap
	_ = payload
	_ = err9
	if err9 != nil {
		if errors.Is(err9, errInvalidECHExt) {
			c.sendAlert(alertIllegalParameter)
		} else {
			c.sendAlert(alertDecodeError)
		}
		return nil, nil, errInvalidECHExt
	}
	if echType == innerECHExt {
		return outer, &echServerContext{inner: true}, nil
	}
	if int32(len(echKeys)) == 0 {
		return outer, nil, nil
	}
	var skip bool
	_ = skip
	var config echConfig
	_ = config
	var err8 error
	_ = err8
	var kem hpke.KEM
	_ = kem
	var err7 error
	_ = err7
	var echPriv hpke.PrivateKey
	_ = echPriv
	var err6 error
	_ = err6
	var kdf hpke.KDF
	_ = kdf
	var err5 error
	_ = err5
	var aead1 hpke.AEAD
	_ = aead1
	var err4 error
	_ = err4
	var info []byte
	_ = info
	var hpkeContext *hpke.Recipient
	_ = hpkeContext
	var err3 error
	_ = err3
	var encodedInner []byte
	_ = encodedInner
	var err2 error
	_ = err2
	var echInner *clientHelloMsg
	_ = echInner
	var err1 error
	_ = err1
	for _, echKey := range echKeys {
		_ = echKey
		skip, config, err8 = parseECHConfig(echKey.Config)
		if err8 != nil || skip {
			c.sendAlert(alertInternalError)
			return nil, nil, fmt.Errorf(moxierun.Lit("tls: invalid EncryptedClientHelloKey Config: %s"), err8)
		}
		if skip {
			continue
		}
		kem, err7 = hpke.NewKEM(config.KemID)
		if err7 != nil {
			c.sendAlert(alertInternalError)
			return nil, nil, fmt.Errorf(moxierun.Lit("tls: invalid EncryptedClientHelloKey Config KEM: %s"), err7)
		}
		echPriv, err6 = kem.NewPrivateKey(echKey.PrivateKey)
		if err6 != nil {
			c.sendAlert(alertInternalError)
			return nil, nil, fmt.Errorf(moxierun.Lit("tls: invalid EncryptedClientHelloKey PrivateKey: %s"), err6)
		}
		kdf, err5 = hpke.NewKDF(echCiphersuite.KDFID)
		if err5 != nil {
			c.sendAlert(alertInternalError)
			return nil, nil, fmt.Errorf(moxierun.Lit("tls: invalid EncryptedClientHelloKey Config KDF: %s"), err5)
		}
		aead1, err4 = hpke.NewAEAD(echCiphersuite.AEADID)
		if err4 != nil {
			c.sendAlert(alertInternalError)
			return nil, nil, fmt.Errorf(moxierun.Lit("tls: invalid EncryptedClientHelloKey Config AEAD: %s"), err4)
		}
		info = moxierun.Push(moxierun.Lit("tls ech\x00"), echKey.Config...)
		hpkeContext, err3 = hpke.NewRecipient(encap, echPriv, kdf, aead1, info)
		if err3 != nil {

			continue
		}
		encodedInner, err2 = decryptECHPayload(hpkeContext, outer.original, payload)
		if err2 != nil {

			continue
		}

		echInner, err1 = decodeInnerClientHello(outer, encodedInner)
		if err1 != nil {
			c.sendAlert(alertIllegalParameter)
			return nil, nil, errInvalidECHExt
		}
		c.echAccepted = true
		return echInner, &echServerContext{hpkeContext: hpkeContext, configID: configID, ciphersuite: echCiphersuite}, nil
	}
	return outer, nil, nil
}

func buildRetryConfigList(keys []EncryptedClientHelloKey) (rb []byte, rerr error) {
	var atLeastOneRetryConfig bool
	_ = atLeastOneRetryConfig
	var retryBuilder cryptobyte.Builder
	_ = retryBuilder
	retryBuilder.BeginUint16LengthPrefixed()
	for _, c := range keys {
		_ = c
		if !c.SendAsRetry {
			continue
		}
		atLeastOneRetryConfig = true
		retryBuilder.AddBytes(c.Config)
	}
	retryBuilder.EndLengthPrefixed()
	if !atLeastOneRetryConfig {
		return nil, nil
	}
	return retryBuilder.Bytes()
}

var errShutdown error

func init() {
	errShutdown = errors.New(moxierun.Lit("tls: protocol is shutdown"))
	errEarlyCloseWrite = errors.New(moxierun.Lit("tls: CloseWrite called before handshake complete"))
	errMalformedECHConfigList = errors.New(moxierun.Lit("tls: malformed ECHConfigList"))
	errMalformedECHExt = errors.New(moxierun.Lit("tls: malformed encrypted_client_hello extension"))
	errInvalidECHExt = errors.New(moxierun.Lit("tls: client sent invalid encrypted_client_hello extension"))
	errClientKeyExchange = errors.New(moxierun.Lit("tls: invalid ClientKeyExchange message"))
	errServerKeyExchange = errors.New(moxierun.Lit("tls: invalid ServerKeyExchange message"))
	errNoCertificates = errors.New(moxierun.Lit("tls: no certificates configured"))
}

//mxtogo:generated stringer
func (v echCipher) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v echExtension) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v echConfig) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v rawExtension) String() string {
	return string(moxierun.Render(v))
}

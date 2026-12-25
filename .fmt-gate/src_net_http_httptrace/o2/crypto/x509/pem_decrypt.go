package x509

import (
	"moxieout/bytes"
	"moxieout/crypto/aes"
	"moxieout/crypto/cipher"
	"moxieout/crypto/des"
	"moxieout/crypto/md5"
	"moxieout/encoding/hex"
	"moxieout/encoding/pem"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type PEMCipher int32

const (
	_               PEMCipher = 0
	PEMCipherDES              = PEMCipher(1)
	PEMCipher3DES             = PEMCipher(2)
	PEMCipherAES128           = PEMCipher(3)
	PEMCipherAES192           = PEMCipher(4)
	PEMCipherAES256           = PEMCipher(5)
)

type rfc1423Algo struct {
	cipher     PEMCipher
	name       []byte
	cipherFunc func(key []byte) (cipher.Block, error)
	keySize    int32
	blockSize  int32
}

func _rfc1423Algos() (rrfc1423Algo []rfc1423Algo) {
	return []rfc1423Algo{{cipher: PEMCipherDES, name: moxierun.Lit("DES-CBC"), cipherFunc: des.NewCipher, keySize: 8, blockSize: des.BlockSize}, {cipher: PEMCipher3DES, name: moxierun.Lit("DES-EDE3-CBC"), cipherFunc: des.NewTripleDESCipher, keySize: 24, blockSize: des.BlockSize}, {cipher: PEMCipherAES128, name: moxierun.Lit("AES-128-CBC"), cipherFunc: aes.NewCipher, keySize: 16, blockSize: aes.BlockSize}, {cipher: PEMCipherAES192, name: moxierun.Lit("AES-192-CBC"), cipherFunc: aes.NewCipher, keySize: 24, blockSize: aes.BlockSize}, {cipher: PEMCipherAES256, name: moxierun.Lit("AES-256-CBC"), cipherFunc: aes.NewCipher, keySize: 32, blockSize: aes.BlockSize}}
}

func (c *rfc1423Algo) deriveKey(password []byte, salt []byte) (rb []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*rfc1423Algo).deriveKey called on nil"))
	}
	hash := md5.New()
	_ = hash
	out := make([]byte, c.keySize)
	_ = out
	var digest []byte
	_ = digest
	for i := int32(0); i < int32(len(out)); i += int32(len(digest)) {
		hash.Reset()
		hash.Write(digest)
		hash.Write(password)
		hash.Write(salt)
		digest = hash.Sum(moxierun.Resize(digest, 0))
		mxutil.CopyAt(out, i, digest)
	}
	return []byte(out)
}

func IsEncryptedPEMBlock(b *pem.Block) (rok bool) {
	_, ok := b.Headers[string("DEK-Info")]
	_ = ok
	return ok
}

var IncorrectPasswordError error

func DecryptPEMBlock(b *pem.Block, password []byte) (rb []byte, rerr error) {
	dek, ok := b.Headers[string("DEK-Info")]
	_ = dek
	_ = ok
	if !ok {
		return nil, errors.New(moxierun.Lit("x509: no DEK-Info header in block"))
	}
	mode, hexIV, ok := bytes.Cut(dek, moxierun.Lit(","))
	_ = mode
	_ = hexIV
	_ = ok
	if !ok {
		return nil, errors.New(moxierun.Lit("x509: malformed DEK-Info header"))
	}
	ciph := cipherByName(mode)
	_ = ciph
	if ciph == nil {
		return nil, errors.New(moxierun.Lit("x509: unknown encryption mode"))
	}
	iv, err := hex.DecodeString(hexIV)
	_ = iv
	_ = err
	if err != nil {
		return nil, err
	}
	if int32(len(iv)) != ciph.blockSize {
		return nil, errors.New(moxierun.Lit("x509: incorrect IV size"))
	}

	key := ciph.deriveKey(password, moxierun.Reslice(iv, int32(0), int32(8)))
	_ = key
	block, err := ciph.cipherFunc(key)
	_ = block
	_ = err
	if err != nil {
		return nil, err
	}
	if int32(len(b.Bytes))%block.BlockSize() != 0 {
		return nil, errors.New(moxierun.Lit("x509: encrypted PEM data is not a multiple of the block size"))
	}
	data := make([]byte, int32(len(b.Bytes)))
	_ = data
	dec := cipher.NewCBCDecrypter(block, iv)
	_ = dec
	dec.CryptBlocks(data, b.Bytes)
	var dlen int32 = int32(len(data))
	_ = dlen
	if dlen == 0 || dlen%ciph.blockSize != 0 {
		return nil, errors.New(moxierun.Lit("x509: invalid padding"))
	}
	last := int32(data[dlen-1])
	_ = last
	if dlen < last {
		return nil, IncorrectPasswordError
	}
	if last == 0 || last > ciph.blockSize {
		return nil, IncorrectPasswordError
	}
	for _, val := range moxierun.Reslice(data, int32(dlen-last), int32(len(data))) {
		_ = val
		if int32(val) != last {
			return nil, IncorrectPasswordError
		}
	}
	return []byte(moxierun.Reslice(data, int32(0), int32(dlen-last))), nil
}

func EncryptPEMBlock(rand io.Reader, blockType []byte, data []byte, password []byte, alg PEMCipher) (rblock *pem.Block, rerr error) {
	ciph := cipherByKey(alg)
	_ = ciph
	if ciph == nil {
		return nil, errors.New(moxierun.Lit("x509: unknown encryption mode"))
	}
	iv := make([]byte, ciph.blockSize)
	_ = iv
	if _, err2 := io.ReadFull(rand, iv); err2 != nil {
		return nil, errors.New(moxierun.Concat(moxierun.Lit("x509: cannot generate IV: "), []byte(err2.Error())))
	}

	key := ciph.deriveKey(password, moxierun.Reslice(iv, int32(0), int32(8)))
	_ = key
	block, err1 := ciph.cipherFunc(key)
	_ = block
	_ = err1
	if err1 != nil {
		return nil, err1
	}
	enc := cipher.NewCBCEncrypter(block, iv)
	_ = enc
	pad := ciph.blockSize - int32(len(data))%ciph.blockSize
	_ = pad
	encrypted := make([]byte, int32(len(data)), int32(len(data))+pad)
	_ = encrypted

	copy(encrypted, data)

	for i := int32(0); i < pad; i++ {
		encrypted = moxierun.Push(encrypted, byte(pad))
	}
	enc.CryptBlocks(encrypted, encrypted)
	return &pem.Block{Type: []byte(blockType), Headers: map[string][]byte{"Proc-Type": moxierun.Lit("4,ENCRYPTED"), "DEK-Info": moxierun.ConcatN([][]byte{[]byte(ciph.name), moxierun.Lit(","), []byte(hex.EncodeToString(iv))})}, Bytes: encrypted}, nil
}

func cipherByName(name []byte) (rrfc1423Algo *rfc1423Algo) {
	algos := _rfc1423Algos()
	_ = algos
	for __moxie_i := range algos {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		alg := &algos[i]
		_ = alg
		if moxierun.BytesEqual([]byte(alg.name), []byte(name)) {
			return alg
		}
	}
	return nil
}

func cipherByKey(key PEMCipher) (rrfc1423Algo *rfc1423Algo) {
	algos := _rfc1423Algos()
	_ = algos
	for __moxie_i := range algos {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		alg := &algos[i]
		_ = alg
		if alg.cipher == key {
			return alg
		}
	}
	return nil
}

var errInvalidOID error

func init() {
	publicKeyAlgoNameTbl = [][]byte{RSA: moxierun.Lit("RSA"), DSA: moxierun.Lit("DSA"), ECDSA: moxierun.Lit("ECDSA"), Ed25519: moxierun.Lit("Ed25519")}
	IncorrectPasswordError = errors.New(moxierun.Lit("x509: decryption password incorrect"))
	ErrUnsupportedAlgorithm = errors.New(moxierun.Lit("x509: cannot verify signature: algorithm unimplemented"))
	errInvalidOID = errors.New(moxierun.Lit("invalid oid"))
	errNotParsed = errors.New(moxierun.Lit("x509: missing ASN.1 contents; use ParseCertificate"))
}

//mxtogo:generated stringer
func (v rfc1423Algo) String() string {
	return string(moxierun.Render(v))
}

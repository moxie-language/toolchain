package gcm

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/aes"
	"moxieout/crypto/internal/fips140/alias"
	"moxieout/crypto/internal/fips140/drbg"
	"moxieout/crypto/internal/fips140deps/byteorder"
	"moxieout/math"
	"moxieout/moxierun"
)

func SealWithRandomNonce(g *GCM, nonce []byte, out []byte, plaintext []byte, additionalData []byte) {
	if uint64(int32(len(plaintext))) > uint64((1<<32)-2)*uint64(gcmBlockSize) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: message too large for GCM"))
	}
	if int32(len(nonce)) != gcmStandardNonceSize {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: incorrect nonce length given to GCMWithRandomNonce"))
	}
	if int32(len(out)) != int32(len(plaintext))+gcmTagSize {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: incorrect output length given to GCMWithRandomNonce"))
	}
	if alias.InexactOverlap(out, plaintext) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: invalid buffer overlap of output and input"))
	}
	if alias.AnyOverlap(out, additionalData) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: invalid buffer overlap of output and additional data"))
	}
	fips140.RecordApproved()
	drbg.Read(nonce)
	copy(out, seal(g, nonce, plaintext, additionalData))
}

func NewGCMWithCounterNonce(cipher *aes.Block) (ret0 *GCMWithCounterNonce, ret1 error) {
	g, err := newGCM(&GCM{}, cipher, gcmStandardNonceSize, gcmTagSize)
	_ = g
	_ = err
	if err != nil {
		return nil, err
	}
	return &GCMWithCounterNonce{g: *g}, nil
}

type GCMWithCounterNonce struct {
	g         GCM
	ready     bool
	fixedName uint32
	start     uint64
	next      uint64
}

func (g *GCMWithCounterNonce) NonceSize() (ret0 int32) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCMWithCounterNonce).NonceSize called on nil"))
	}
	return gcmStandardNonceSize
}

func (g *GCMWithCounterNonce) Overhead() (ret0 int32) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCMWithCounterNonce).Overhead called on nil"))
	}
	return gcmTagSize
}

func (g *GCMWithCounterNonce) Seal(dst []byte, nonce []byte, plaintext []byte, data []byte) (ret0 []byte) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCMWithCounterNonce).Seal called on nil"))
	}
	if int32(len(nonce)) != gcmStandardNonceSize {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: incorrect nonce length given to GCM"))
	}
	counter := byteorder.BEUint64At(nonce, int32(len(nonce))-8)
	_ = counter
	if !g.ready {

		g.ready = true
		g.start = counter
		g.fixedName = byteorder.BEUint32At(nonce, 0)
	}
	if g.fixedName != byteorder.BEUint32At(nonce, 0) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: incorrect module name given to GCMWithCounterNonce"))
	}
	counter -= g.start

	if counter == math.MaxUint64 {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: counter wrapped"))
	}
	if counter < g.next {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: counter decreased"))
	}
	g.next = counter + 1
	fips140.RecordApproved()
	return []byte(g.g.sealAfterIndicator(dst, nonce, plaintext, data))
}

func (g *GCMWithCounterNonce) Open(dst []byte, nonce []byte, ciphertext []byte, data []byte) (ret0 []byte, ret1 error) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCMWithCounterNonce).Open called on nil"))
	}
	fips140.RecordApproved()
	return g.g.Open(dst, nonce, ciphertext, data)
}

func NewGCMForTLS12(cipher *aes.Block) (ret0 *GCMForTLS12, ret1 error) {
	g, err := newGCM(&GCM{}, cipher, gcmStandardNonceSize, gcmTagSize)
	_ = g
	_ = err
	if err != nil {
		return nil, err
	}
	return &GCMForTLS12{g: *g}, nil
}

type GCMForTLS12 struct {
	g    GCM
	next uint64
}

func (g *GCMForTLS12) NonceSize() (ret0 int32) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCMForTLS12).NonceSize called on nil"))
	}
	return gcmStandardNonceSize
}

func (g *GCMForTLS12) Overhead() (ret0 int32) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCMForTLS12).Overhead called on nil"))
	}
	return gcmTagSize
}

func (g *GCMForTLS12) Seal(dst []byte, nonce []byte, plaintext []byte, data []byte) (ret0 []byte) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCMForTLS12).Seal called on nil"))
	}
	if int32(len(nonce)) != gcmStandardNonceSize {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: incorrect nonce length given to GCM"))
	}
	counter := byteorder.BEUint64At(nonce, int32(len(nonce))-8)
	_ = counter

	if counter == math.MaxUint64 {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: counter wrapped"))
	}
	if counter < g.next {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: counter decreased"))
	}
	g.next = counter + 1
	fips140.RecordApproved()
	return []byte(g.g.sealAfterIndicator(dst, nonce, plaintext, data))
}

func (g *GCMForTLS12) Open(dst []byte, nonce []byte, ciphertext []byte, data []byte) (ret0 []byte, ret1 error) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCMForTLS12).Open called on nil"))
	}
	fips140.RecordApproved()
	return g.g.Open(dst, nonce, ciphertext, data)
}

func NewGCMForTLS13(cipher *aes.Block) (ret0 *GCMForTLS13, ret1 error) {
	g, err := newGCM(&GCM{}, cipher, gcmStandardNonceSize, gcmTagSize)
	_ = g
	_ = err
	if err != nil {
		return nil, err
	}
	return &GCMForTLS13{g: *g}, nil
}

type GCMForTLS13 struct {
	g     GCM
	ready bool
	mask  uint64
	next  uint64
}

func (g *GCMForTLS13) NonceSize() (ret0 int32) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCMForTLS13).NonceSize called on nil"))
	}
	return gcmStandardNonceSize
}

func (g *GCMForTLS13) Overhead() (ret0 int32) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCMForTLS13).Overhead called on nil"))
	}
	return gcmTagSize
}

func (g *GCMForTLS13) Seal(dst []byte, nonce []byte, plaintext []byte, data []byte) (ret0 []byte) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCMForTLS13).Seal called on nil"))
	}
	if int32(len(nonce)) != gcmStandardNonceSize {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: incorrect nonce length given to GCM"))
	}
	counter := byteorder.BEUint64At(nonce, int32(len(nonce))-8)
	_ = counter
	if !g.ready {

		g.ready = true
		g.mask = counter
	}
	counter ^= g.mask

	if counter == math.MaxUint64 {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: counter wrapped"))
	}
	if counter < g.next {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: counter decreased"))
	}
	g.next = counter + 1
	fips140.RecordApproved()
	return []byte(g.g.sealAfterIndicator(dst, nonce, plaintext, data))
}

func (g *GCMForTLS13) Open(dst []byte, nonce []byte, ciphertext []byte, data []byte) (ret0 []byte, ret1 error) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCMForTLS13).Open called on nil"))
	}
	fips140.RecordApproved()
	return g.g.Open(dst, nonce, ciphertext, data)
}

func NewGCMForSSH(cipher *aes.Block) (ret0 *GCMForSSH, ret1 error) {
	g, err := newGCM(&GCM{}, cipher, gcmStandardNonceSize, gcmTagSize)
	_ = g
	_ = err
	if err != nil {
		return nil, err
	}
	return &GCMForSSH{g: *g}, nil
}

type GCMForSSH struct {
	g     GCM
	ready bool
	start uint64
	next  uint64
}

func (g *GCMForSSH) NonceSize() (ret0 int32) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCMForSSH).NonceSize called on nil"))
	}
	return gcmStandardNonceSize
}

func (g *GCMForSSH) Overhead() (ret0 int32) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCMForSSH).Overhead called on nil"))
	}
	return gcmTagSize
}

func (g *GCMForSSH) Seal(dst []byte, nonce []byte, plaintext []byte, data []byte) (ret0 []byte) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCMForSSH).Seal called on nil"))
	}
	if int32(len(nonce)) != gcmStandardNonceSize {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: incorrect nonce length given to GCM"))
	}
	counter := byteorder.BEUint64At(nonce, int32(len(nonce))-8)
	_ = counter
	if !g.ready {

		g.ready = true
		g.start = counter
	}
	counter -= g.start

	if counter == math.MaxUint64 {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: counter wrapped"))
	}
	if counter < g.next {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: counter decreased"))
	}
	g.next = counter + 1
	fips140.RecordApproved()
	return []byte(g.g.sealAfterIndicator(dst, nonce, plaintext, data))
}

func (g *GCMForSSH) Open(dst []byte, nonce []byte, ciphertext []byte, data []byte) (ret0 []byte, ret1 error) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*GCMForSSH).Open called on nil"))
	}
	fips140.RecordApproved()
	return g.g.Open(dst, nonce, ciphertext, data)
}

//mxtogo:generated stringer
func (v GCMWithCounterNonce) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v GCMForTLS12) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v GCMForTLS13) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v GCMForSSH) String() string {
	return string(moxierun.Render(v))
}

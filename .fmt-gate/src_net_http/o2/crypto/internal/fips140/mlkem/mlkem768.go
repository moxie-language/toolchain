package mlkem

import (
	"moxieout/bytes"
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/drbg"
	"moxieout/crypto/internal/fips140/sha3"
	"moxieout/crypto/internal/fips140/subtle"
	"moxieout/errors"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

//go:generate go run generate1024.go -input mlkem768.go -output mlkem1024.go
var n int32 = 256

var q uint16 = 3329

var encodingSize12 int32 = n * 12 / 8

var encodingSize11 int32 = n * 11 / 8

var encodingSize10 int32 = n * 10 / 8

var encodingSize5 int32 = n * 5 / 8

var encodingSize4 int32 = n * 4 / 8

var encodingSize1 int32 = n * 1 / 8

var messageSize int32 = encodingSize1

var SharedKeySize int32 = 32

var SeedSize int32 = 32 + 32

var k int32 = 3

var CiphertextSize768 int32 = k*encodingSize10 + encodingSize4

var EncapsulationKeySize768 int32 = k*encodingSize12 + 32

var decapsulationKeySize768 int32 = k*encodingSize12 + EncapsulationKeySize768 + 32 + 32

var k1024 int32 = 4

var CiphertextSize1024 int32 = k1024*encodingSize11 + encodingSize5

var EncapsulationKeySize1024 int32 = k1024*encodingSize12 + 32

var decapsulationKeySize1024 int32 = k1024*encodingSize12 + EncapsulationKeySize1024 + 32 + 32

type DecapsulationKey768 struct {
	d   []byte
	z   []byte
	rho []byte
	h   []byte
	encryptionKey
	decryptionKey
}

func (dk *DecapsulationKey768) initStorage() {
	if dk == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*DecapsulationKey768).initStorage called on nil"))
	}
	dk.t = newNTTList(k)
	dk.a = newNTTList(k * k)
	dk.s = newNTTList(k)
	dk.d = make([]byte, 32)
	dk.z = make([]byte, 32)
	dk.rho = make([]byte, 32)
	dk.h = make([]byte, 32)
}

func (dk *DecapsulationKey768) Bytes() (ret0 []byte) {
	if dk == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*DecapsulationKey768).Bytes called on nil"))
	}
	b := make([]byte, SeedSize)
	_ = b
	copy(b, dk.d)
	mxutil.CopyAt(b, 32, dk.z)
	return []byte(b)
}

func TestingOnlyExpandedBytes768(dk *DecapsulationKey768) (ret0 []byte) {
	b := make([]byte, 0, decapsulationKeySize768)
	_ = b

	for __moxie_i := range dk.s {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		b = polyByteEncode(b, dk.s[i])
	}

	for __moxie_i := range dk.t {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		b = polyByteEncode(b, dk.t[i])
	}
	b = moxierun.Push(b, dk.rho...)

	b = moxierun.Push(b, dk.h...)
	b = moxierun.Push(b, dk.z...)
	return []byte(b)
}

func (dk *DecapsulationKey768) EncapsulationKey() (ret0 *EncapsulationKey768) {
	if dk == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*DecapsulationKey768).EncapsulationKey called on nil"))
	}

	ek := &EncapsulationKey768{}
	_ = ek
	ek.initStorage()
	copy(ek.rho, dk.rho)
	copy(ek.h, dk.h)
	copyNTTList(ek.t, dk.t)
	copyNTTList(ek.a, dk.a)
	return ek
}

type EncapsulationKey768 struct {
	rho []byte
	h   []byte
	encryptionKey
}

func (ek *EncapsulationKey768) initStorage() {
	if ek == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*EncapsulationKey768).initStorage called on nil"))
	}
	ek.t = newNTTList(k)
	ek.a = newNTTList(k * k)
	ek.rho = make([]byte, 32)
	ek.h = make([]byte, 32)
}

func (ek *EncapsulationKey768) Bytes() (ret0 []byte) {
	if ek == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*EncapsulationKey768).Bytes called on nil"))
	}

	b := make([]byte, 0, EncapsulationKeySize768)
	_ = b
	return []byte(ek.bytes(b))
}

func (ek *EncapsulationKey768) bytes(b []byte) (ret0 []byte) {
	if ek == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*EncapsulationKey768).bytes called on nil"))
	}
	for __moxie_i := range ek.t {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		b = polyByteEncode(b, ek.t[i])
	}
	b = moxierun.Push(b, ek.rho...)
	return []byte(b)
}

type encryptionKey struct {
	t []nttElement
	a []nttElement
}

type decryptionKey struct {
	s []nttElement
}

func GenerateKey768() (ret0 *DecapsulationKey768, ret1 error) {

	dk := &DecapsulationKey768{}
	_ = dk
	dk.initStorage()
	return generateKey(dk)
}

func GenerateKey768FromSeed(d []byte, z []byte) (ret0 *DecapsulationKey768, ret1 error) {
	dk := &DecapsulationKey768{}
	_ = dk
	dk.initStorage()
	kemKeyGen(dk, d, z)
	return dk, nil
}

func generateKey(dk *DecapsulationKey768) (ret0 *DecapsulationKey768, ret1 error) {
	d := make([]byte, 32)
	_ = d
	drbg.Read(d)
	z := make([]byte, 32)
	_ = z
	drbg.Read(z)
	kemKeyGen(dk, d, z)
	var pctErr error
	_ = pctErr
	if fips140.Enabled {
		pctErr = kemPCT(dk)
	}
	fips140.PCT(moxierun.Lit("ML-KEM PCT"), pctErr)
	fips140.RecordApproved()
	return dk, nil
}

func GenerateKeyInternal768(d []byte, z []byte) (ret0 *DecapsulationKey768) {
	dk := &DecapsulationKey768{}
	_ = dk
	dk.initStorage()
	kemKeyGen(dk, d, z)
	return dk
}

func NewDecapsulationKey768(seed []byte) (ret0 *DecapsulationKey768, ret1 error) {

	dk := &DecapsulationKey768{}
	_ = dk
	dk.initStorage()
	return newKeyFromSeed(dk, seed)
}

func newKeyFromSeed(dk *DecapsulationKey768, seed []byte) (ret0 *DecapsulationKey768, ret1 error) {
	if int32(len(seed)) != SeedSize {
		return nil, errors.New(moxierun.Lit("mlkem: invalid seed length"))
	}
	kemKeyGen(dk, moxierun.Reslice(seed, int32(0), int32(32)), moxierun.Reslice(seed, int32(32), int32(len(seed))))
	fips140.RecordApproved()
	return dk, nil
}

func TestingOnlyNewDecapsulationKey768(b []byte) (ret0 *DecapsulationKey768, ret1 error) {
	if int32(len(b)) != decapsulationKeySize768 {
		return nil, errors.New(moxierun.Lit("mlkem: invalid NIST decapsulation key length"))
	}
	dk := &DecapsulationKey768{}
	_ = dk
	dk.initStorage()
	off := int32(0)
	_ = off
	for __moxie_i := range dk.s {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		var decErr error
		_ = decErr
		decErr = polyByteDecode(dk.s[i], b, off)
		if decErr != nil {
			return nil, errors.New(moxierun.Lit("mlkem: invalid secret key encoding"))
		}
		off += encodingSize12
	}
	ek, err := NewEncapsulationKey768(moxierun.Reslice(b, int32(off), int32(len(b))))
	_ = ek
	_ = err
	if err != nil {
		return nil, err
	}
	copy(dk.rho, ek.rho)
	copy(dk.h, ek.h)
	copyNTTList(dk.t, ek.t)
	copyNTTList(dk.a, ek.a)
	b = moxierun.Reslice(b, int32(EncapsulationKeySize768), int32(len(b)))
	if !bytes.Equal(dk.h, moxierun.Reslice(b, int32(0), int32(32))) {
		return nil, errors.New(moxierun.Lit("mlkem: inconsistent H(ek) in encoded bytes"))
	}
	b = moxierun.Reslice(b, int32(32), int32(len(b)))
	copy(dk.z, b)

	drbg.Read(dk.d)
	return dk, nil
}

func kemKeyGen(dk *DecapsulationKey768, d []byte, z []byte) {
	tmpRing := newRing()
	_ = tmpRing
	prodNTT := newNTT()
	_ = prodNTT
	copy(dk.d, d)
	copy(dk.z, z)
	g := sha3.New512()
	_ = g
	g.Write(d)
	g.Write([]byte{byte(k)})
	G := g.Sum(make([]byte, 0, 64))
	_ = G
	rho, sigma := moxierun.Reslice(G, int32(0), int32(32)), moxierun.Reslice(G, int32(32), int32(len(G)))
	_ = rho
	_ = sigma

	copy(dk.rho, rho)
	A := dk.a
	_ = A
	for i := byte(0); i < byte(k); i++ {
		for j := byte(0); j < byte(k); j++ {
			sampleNTT(A[i*byte(k)+j], rho, j, i)
		}
	}
	var N byte
	_ = N
	s := dk.s
	_ = s
	for __moxie_i := range s {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		samplePolyCBD(tmpRing, sigma, N)
		ntt(s[i], tmpRing)
		N++
	}
	e := newNTTList(k)
	_ = e
	for __moxie_i := range e {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		samplePolyCBD(tmpRing, sigma, N)
		ntt(e[i], tmpRing)
		N++
	}
	t := dk.t
	_ = t
	for __moxie_i := range t {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i

		t[i] = e[i]
		for __moxie_i := range s {
			_ = __moxie_i
			var j int32 = int32(__moxie_i)
			_ = j
			nttMul(prodNTT, A[i*k+j], s[j])
			polyAdd(t[i], t[i], prodNTT)
		}
	}
	H := sha3.New256()
	_ = H
	ek := func() []byte {
		__moxie_recv := dk.EncapsulationKey()
		_ = __moxie_recv
		return __moxie_recv.Bytes()
	}()
	_ = ek
	H.Write(ek)

	hSum := H.Sum(moxierun.Resize(dk.h, 0))
	_ = hSum
	copy(dk.h, hSum)
}

func kemPCT(dk *DecapsulationKey768) (ret0 error) {
	ek := dk.EncapsulationKey()
	_ = ek
	K, c := ek.Encapsulate()
	_ = K
	_ = c
	K1, err := dk.Decapsulate(c)
	_ = K1
	_ = err
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare(K, K1) != 1 {
		return errors.New(moxierun.Lit("mlkem: PCT failed"))
	}
	return nil
}

func (ek *EncapsulationKey768) Encapsulate() (sharedKey []byte, ciphertext []byte) {
	if ek == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*EncapsulationKey768).Encapsulate called on nil"))
	}

	cc := make([]byte, CiphertextSize768)
	_ = cc
	return ek.encapsulate(cc)
}

func (ek *EncapsulationKey768) encapsulate(cc []byte) (sharedKey []byte, ciphertext []byte) {
	if ek == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*EncapsulationKey768).encapsulate called on nil"))
	}
	m := make([]byte, messageSize)
	_ = m
	drbg.Read(m)

	fips140.RecordApproved()
	return kemEncaps(cc, ek, m)
}

func (ek *EncapsulationKey768) EncapsulateInternal(m []byte) (sharedKey []byte, ciphertext []byte) {
	if ek == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*EncapsulationKey768).EncapsulateInternal called on nil"))
	}
	cc := make([]byte, CiphertextSize768)
	_ = cc
	return kemEncaps(cc, ek, m)
}

func kemEncaps(cc []byte, ek *EncapsulationKey768, m []byte) (K []byte, c []byte) {
	g := sha3.New512()
	_ = g
	g.Write(m)
	g.Write(ek.h)
	G := g.Sum(nil)
	_ = G
	K, r := moxierun.Reslice(G, int32(0), int32(SharedKeySize)), moxierun.Reslice(G, int32(SharedKeySize), int32(len(G)))
	_ = K
	_ = r
	c = pkeEncrypt(cc, &ek.encryptionKey, m, r)
	return []byte(K), []byte(c)
}

func NewEncapsulationKey768(encapsulationKey []byte) (ret0 *EncapsulationKey768, ret1 error) {

	ek := &EncapsulationKey768{}
	_ = ek
	ek.initStorage()
	return parseEK(ek, encapsulationKey)
}

func parseEK(ek *EncapsulationKey768, ekPKE []byte) (ret0 *EncapsulationKey768, ret1 error) {
	if int32(len(ekPKE)) != EncapsulationKeySize768 {
		return nil, errors.New(moxierun.Lit("mlkem: invalid encapsulation key length"))
	}
	h := sha3.New256()
	_ = h
	h.Write(ekPKE)
	hSum := h.Sum(moxierun.Resize(ek.h, 0))
	_ = hSum
	copy(ek.h, hSum)
	off := int32(0)
	_ = off
	for __moxie_i := range ek.t {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		var err error
		_ = err
		err = polyByteDecode(ek.t[i], ekPKE, off)
		if err != nil {
			return nil, err
		}
		off += encodingSize12
	}
	for __moxie_i := range ek.rho {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		ek.rho[i] = ekPKE[off+int32(i)]
	}
	for i := byte(0); i < byte(k); i++ {
		for j := byte(0); j < byte(k); j++ {
			sampleNTT(ek.a[i*byte(k)+j], ek.rho, j, i)
		}
	}
	return ek, nil
}

func pkeEncrypt(cc []byte, ex *encryptionKey, m []byte, rnd []byte) (ret0 []byte) {
	tmpRing := newRing()
	_ = tmpRing
	prodNTT := newNTT()
	_ = prodNTT
	prodRing := newRing()
	_ = prodRing
	var N byte
	_ = N
	r, e1 := newNTTList(k), newRingList(k)
	_ = r
	_ = e1
	for __moxie_i := range r {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		samplePolyCBD(tmpRing, rnd, N)
		ntt(r[i], tmpRing)
		N++
	}
	for __moxie_i := range e1 {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		samplePolyCBD(e1[i], rnd, N)
		N++
	}
	e2 := newRing()
	_ = e2
	samplePolyCBD(e2, rnd, N)
	u := newRingList(k)
	_ = u
	for __moxie_i := range u {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		u[i] = e1[i]
		for __moxie_i := range r {
			_ = __moxie_i
			var j int32 = int32(__moxie_i)
			_ = j

			nttMul(prodNTT, ex.a[j*k+i], r[j])
			inverseNTT(prodRing, prodNTT)
			polyAdd(u[i], u[i], prodRing)
		}
	}
	μ := newRing()
	_ = μ
	ringDecodeAndDecompress1(μ, m)
	vNTT := newNTT()
	_ = vNTT
	for __moxie_i := range ex.t {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		nttMul(prodNTT, ex.t[i], r[i])
		polyAdd(vNTT, vNTT, prodNTT)
	}
	invNTT := newRing()
	_ = invNTT
	inverseNTT(invNTT, vNTT)
	sum1 := newRing()
	_ = sum1
	polyAdd(sum1, invNTT, e2)
	v := newRing()
	_ = v
	polyAdd(v, sum1, μ)
	c := moxierun.Resize(cc, 0)
	_ = c
	for _, f := range u {
		_ = f
		c = ringCompressAndEncode10(c, f)
	}
	c = ringCompressAndEncode4(c, v)
	return []byte(c)
}

func (dk *DecapsulationKey768) Decapsulate(ciphertext []byte) (sharedKey []byte, err error) {
	if dk == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*DecapsulationKey768).Decapsulate called on nil"))
	}
	if int32(len(ciphertext)) != CiphertextSize768 {
		return nil, errors.New(moxierun.Lit("mlkem: invalid ciphertext length"))
	}
	c := ciphertext
	_ = c

	return []byte(kemDecaps(dk, c)), nil
}

func kemDecaps(dk *DecapsulationKey768, c []byte) (K []byte) {
	fips140.RecordApproved()
	m := pkeDecrypt(&dk.decryptionKey, c)
	_ = m
	g := sha3.New512()
	_ = g
	g.Write(m)
	g.Write(dk.h)
	G := g.Sum(make([]byte, 0, 64))
	_ = G
	Kprime, r := moxierun.Reslice(G, int32(0), int32(SharedKeySize)), moxierun.Reslice(G, int32(SharedKeySize), int32(len(G)))
	_ = Kprime
	_ = r
	J := sha3.NewShake256()
	_ = J
	J.Write(dk.z)
	J.Write(c)
	Kout := make([]byte, SharedKeySize)
	_ = Kout
	J.Read(Kout)
	cc := make([]byte, CiphertextSize768)
	_ = cc
	c1 := pkeEncrypt(cc, &dk.encryptionKey, m, r)
	_ = c1
	subtle.ConstantTimeCopy(subtle.ConstantTimeCompare(c, c1), Kout, Kprime)
	return []byte(Kout)
}

func pkeDecrypt(dx *decryptionKey, c []byte) (ret0 []byte) {
	prodNTT := newNTT()
	_ = prodNTT
	prodNTT2 := newNTT()
	_ = prodNTT2
	u := newRingList(k)
	_ = u
	for __moxie_i := range u {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		bv := moxierun.Reslice(c, int32(encodingSize10*i), int32(encodingSize10*(i+1)))
		_ = bv
		ringDecodeAndDecompress10(u[i], bv)
	}
	b := moxierun.Reslice(c, int32(encodingSize10*k), int32(len(c)))
	_ = b
	v := newRing()
	_ = v
	ringDecodeAndDecompress4(v, b)
	mask := newNTT()
	_ = mask
	for __moxie_i := range dx.s {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		ntt(prodNTT2, u[i])
		nttMul(prodNTT, dx.s[i], prodNTT2)
		polyAdd(mask, mask, prodNTT)
	}
	invMask := newRing()
	_ = invMask
	inverseNTT(invMask, mask)
	w := newRing()
	_ = w
	polySub(w, v, invMask)
	return []byte(ringCompressAndEncode1(nil, w))
}

func (v DecapsulationKey768) String() string {
	return string(moxierun.Render(v))
}

func (v EncapsulationKey768) String() string {
	return string(moxierun.Render(v))
}

func (v encryptionKey) String() string {
	return string(moxierun.Render(v))
}

func (v decryptionKey) String() string {
	return string(moxierun.Render(v))
}

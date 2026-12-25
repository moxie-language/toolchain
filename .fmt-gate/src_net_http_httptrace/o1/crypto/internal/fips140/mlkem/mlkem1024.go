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

type DecapsulationKey1024 struct {
	d   []byte
	z   []byte
	rho []byte
	h   []byte
	encryptionKey1024
	decryptionKey1024
}

func (dk *DecapsulationKey1024) initStorage() {
	if dk == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*DecapsulationKey1024).initStorage called on nil"))
	}
	dk.t = newNTTList(k1024)
	dk.a = newNTTList(k1024 * k1024)
	dk.s = newNTTList(k1024)
	dk.d = make([]byte, 32)
	dk.z = make([]byte, 32)
	dk.rho = make([]byte, 32)
	dk.h = make([]byte, 32)
}

func (dk *DecapsulationKey1024) Bytes() (ret0 []byte) {
	if dk == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*DecapsulationKey1024).Bytes called on nil"))
	}
	b := make([]byte, SeedSize)
	_ = b
	copy(b, dk.d)
	mxutil.CopyAt(b, 32, dk.z)
	return []byte(b)
}

func TestingOnlyExpandedBytes1024(dk *DecapsulationKey1024) (ret0 []byte) {
	b := make([]byte, 0, decapsulationKeySize1024)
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

func (dk *DecapsulationKey1024) EncapsulationKey() (ret0 *EncapsulationKey1024) {
	if dk == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*DecapsulationKey1024).EncapsulationKey called on nil"))
	}

	ek := &EncapsulationKey1024{}
	_ = ek
	ek.initStorage()
	copy(ek.rho, dk.rho)
	copy(ek.h, dk.h)
	copyNTTList(ek.t, dk.t)
	copyNTTList(ek.a, dk.a)
	return ek
}

type EncapsulationKey1024 struct {
	rho []byte
	h   []byte
	encryptionKey1024
}

func (ek *EncapsulationKey1024) initStorage() {
	if ek == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*EncapsulationKey1024).initStorage called on nil"))
	}
	ek.t = newNTTList(k1024)
	ek.a = newNTTList(k1024 * k1024)
	ek.rho = make([]byte, 32)
	ek.h = make([]byte, 32)
}

func (ek *EncapsulationKey1024) Bytes() (ret0 []byte) {
	if ek == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*EncapsulationKey1024).Bytes called on nil"))
	}

	b := make([]byte, 0, EncapsulationKeySize1024)
	_ = b
	return []byte(ek.bytes(b))
}

func (ek *EncapsulationKey1024) bytes(b []byte) (ret0 []byte) {
	if ek == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*EncapsulationKey1024).bytes called on nil"))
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

type encryptionKey1024 struct {
	t []nttElement
	a []nttElement
}

type decryptionKey1024 struct {
	s []nttElement
}

func GenerateKey1024() (ret0 *DecapsulationKey1024, ret1 error) {

	dk := &DecapsulationKey1024{}
	_ = dk
	dk.initStorage()
	return generateKey1024(dk)
}

func GenerateKey1024FromSeed(d []byte, z []byte) (ret0 *DecapsulationKey1024, ret1 error) {
	dk := &DecapsulationKey1024{}
	_ = dk
	dk.initStorage()
	kemKeyGen1024(dk, d, z)
	return dk, nil
}

func generateKey1024(dk *DecapsulationKey1024) (ret0 *DecapsulationKey1024, ret1 error) {
	d := make([]byte, 32)
	_ = d
	drbg.Read(d)
	z := make([]byte, 32)
	_ = z
	drbg.Read(z)
	kemKeyGen1024(dk, d, z)
	var pctErr error
	_ = pctErr
	if fips140.Enabled {
		pctErr = kemPCT1024(dk)
	}
	fips140.PCT(moxierun.Lit("ML-KEM PCT"), pctErr)
	fips140.RecordApproved()
	return dk, nil
}

func GenerateKeyInternal1024(d []byte, z []byte) (ret0 *DecapsulationKey1024) {
	dk := &DecapsulationKey1024{}
	_ = dk
	dk.initStorage()
	kemKeyGen1024(dk, d, z)
	return dk
}

func NewDecapsulationKey1024(seed []byte) (ret0 *DecapsulationKey1024, ret1 error) {

	dk := &DecapsulationKey1024{}
	_ = dk
	dk.initStorage()
	return newKeyFromSeed1024(dk, seed)
}

func newKeyFromSeed1024(dk *DecapsulationKey1024, seed []byte) (ret0 *DecapsulationKey1024, ret1 error) {
	if int32(len(seed)) != SeedSize {
		return nil, errors.New(moxierun.Lit("mlkem: invalid seed length"))
	}
	kemKeyGen1024(dk, moxierun.Reslice(seed, int32(0), int32(32)), moxierun.Reslice(seed, int32(32), int32(len(seed))))
	fips140.RecordApproved()
	return dk, nil
}

func TestingOnlyNewDecapsulationKey1024(b []byte) (ret0 *DecapsulationKey1024, ret1 error) {
	if int32(len(b)) != decapsulationKeySize1024 {
		return nil, errors.New(moxierun.Lit("mlkem: invalid NIST decapsulation key length"))
	}
	dk := &DecapsulationKey1024{}
	_ = dk
	dk.initStorage()
	off := int32(0)
	_ = off
	for __moxie_i := range dk.s {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		var perr error
		_ = perr
		perr = polyByteDecode(dk.s[i], b, off)
		if perr != nil {
			return nil, errors.New(moxierun.Lit("mlkem: invalid secret key encoding"))
		}
		off += encodingSize12
	}
	ek, err := NewEncapsulationKey1024(moxierun.Reslice(b, int32(off), int32(len(b))))
	_ = ek
	_ = err
	if err != nil {
		return nil, err
	}
	copy(dk.rho, ek.rho)
	copy(dk.h, ek.h)
	copyNTTList(dk.t, ek.t)
	copyNTTList(dk.a, ek.a)
	b = moxierun.Reslice(b, int32(EncapsulationKeySize1024), int32(len(b)))
	if !bytes.Equal(dk.h, moxierun.Reslice(b, int32(0), int32(32))) {
		return nil, errors.New(moxierun.Lit("mlkem: inconsistent H(ek) in encoded bytes"))
	}
	b = moxierun.Reslice(b, int32(32), int32(len(b)))
	copy(dk.z, b)

	drbg.Read(dk.d)
	return dk, nil
}

func kemKeyGen1024(dk *DecapsulationKey1024, d []byte, z []byte) {
	tmpRing := newRing()
	_ = tmpRing
	prodNTT := newNTT()
	_ = prodNTT
	copy(dk.d, d)
	copy(dk.z, z)
	g := sha3.New512()
	_ = g
	g.Write(d)
	g.Write([]byte{byte(k1024)})
	G := g.Sum(make([]byte, 0, 64))
	_ = G
	rho, sigma := moxierun.Reslice(G, int32(0), int32(32)), moxierun.Reslice(G, int32(32), int32(len(G)))
	_ = rho
	_ = sigma

	copy(dk.rho, rho)
	A := dk.a
	_ = A
	for i := byte(0); i < byte(k1024); i++ {
		for j := byte(0); j < byte(k1024); j++ {
			sampleNTT(A[int32(i)*int32(k1024)+int32(j)], rho, j, i)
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
	e := newNTTList(k1024)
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
			nttMul(prodNTT, A[int32(i)*int32(k1024)+int32(j)], s[j])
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

func kemPCT1024(dk *DecapsulationKey1024) (ret0 error) {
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

func (ek *EncapsulationKey1024) Encapsulate() (sharedKey []byte, ciphertext []byte) {
	if ek == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*EncapsulationKey1024).Encapsulate called on nil"))
	}

	cc := make([]byte, CiphertextSize1024)
	_ = cc
	return ek.encapsulate(cc)
}

func (ek *EncapsulationKey1024) encapsulate(cc []byte) (sharedKey []byte, ciphertext []byte) {
	if ek == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*EncapsulationKey1024).encapsulate called on nil"))
	}
	m := make([]byte, messageSize)
	_ = m
	drbg.Read(m)

	fips140.RecordApproved()
	return kemEncaps1024(cc, ek, m)
}

func (ek *EncapsulationKey1024) EncapsulateInternal(m []byte) (sharedKey []byte, ciphertext []byte) {
	if ek == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*EncapsulationKey1024).EncapsulateInternal called on nil"))
	}
	cc := make([]byte, CiphertextSize1024)
	_ = cc
	return kemEncaps1024(cc, ek, m)
}

func kemEncaps1024(cc []byte, ek *EncapsulationKey1024, m []byte) (K []byte, c []byte) {
	g := sha3.New512()
	_ = g
	g.Write(m)
	g.Write(ek.h)
	G := g.Sum(nil)
	_ = G
	K, r := moxierun.Reslice(G, int32(0), int32(SharedKeySize)), moxierun.Reslice(G, int32(SharedKeySize), int32(len(G)))
	_ = K
	_ = r
	c = pkeEncrypt1024(cc, &ek.encryptionKey1024, m, r)
	return []byte(K), []byte(c)
}

func NewEncapsulationKey1024(encapsulationKey []byte) (ret0 *EncapsulationKey1024, ret1 error) {

	ek := &EncapsulationKey1024{}
	_ = ek
	ek.initStorage()
	return parseEK1024(ek, encapsulationKey)
}

func parseEK1024(ek *EncapsulationKey1024, ekPKE []byte) (ret0 *EncapsulationKey1024, ret1 error) {
	if int32(len(ekPKE)) != EncapsulationKeySize1024 {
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
	for i := byte(0); i < byte(k1024); i++ {
		for j := byte(0); j < byte(k1024); j++ {
			sampleNTT(ek.a[int32(i)*int32(k1024)+int32(j)], ek.rho, j, i)
		}
	}
	return ek, nil
}

func pkeEncrypt1024(cc []byte, ex *encryptionKey1024, m []byte, rnd []byte) (ret0 []byte) {
	tmpRing := newRing()
	_ = tmpRing
	prodNTT := newNTT()
	_ = prodNTT
	prodRing := newRing()
	_ = prodRing
	var N byte
	_ = N
	r, e1 := newNTTList(k1024), newRingList(k1024)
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
	u := newRingList(k1024)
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

			nttMul(prodNTT, ex.a[j*k1024+i], r[j])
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
		c = ringCompressAndEncode11(c, f)
	}
	c = ringCompressAndEncode5(c, v)
	return []byte(c)
}

func (dk *DecapsulationKey1024) Decapsulate(ciphertext []byte) (sharedKey []byte, err error) {
	if dk == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*DecapsulationKey1024).Decapsulate called on nil"))
	}
	if int32(len(ciphertext)) != CiphertextSize1024 {
		return nil, errors.New(moxierun.Lit("mlkem: invalid ciphertext length"))
	}
	c := ciphertext
	_ = c

	return []byte(kemDecaps1024(dk, c)), nil
}

func kemDecaps1024(dk *DecapsulationKey1024, c []byte) (K []byte) {
	fips140.RecordApproved()
	m := pkeDecrypt1024(&dk.decryptionKey1024, c)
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
	cc := make([]byte, CiphertextSize1024)
	_ = cc
	c1 := pkeEncrypt1024(cc, &dk.encryptionKey1024, m, r)
	_ = c1
	subtle.ConstantTimeCopy(subtle.ConstantTimeCompare(c, c1), Kout, Kprime)
	return []byte(Kout)
}

func pkeDecrypt1024(dx *decryptionKey1024, c []byte) (ret0 []byte) {
	prodNTT := newNTT()
	_ = prodNTT
	prodNTT2 := newNTT()
	_ = prodNTT2
	u := newRingList(k1024)
	_ = u
	for __moxie_i := range u {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		enc11 := moxierun.Reslice(c, int32(encodingSize11*i), int32(encodingSize11*(i+1)))
		_ = enc11
		ringDecodeAndDecompress11(u[i], enc11)
	}
	b := moxierun.Reslice(c, int32(encodingSize11*k1024), int32(len(c)))
	_ = b
	v := newRing()
	_ = v
	ringDecodeAndDecompress5(v, b)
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

//mxtogo:generated stringer
func (v DecapsulationKey1024) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v EncapsulationKey1024) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v encryptionKey1024) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v decryptionKey1024) String() string {
	return string(moxierun.Render(v))
}

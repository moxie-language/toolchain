package rsa

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/bigmod"
	"moxieout/crypto/internal/fips140/drbg"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxierun"
)

func GenerateKey(rand io.Reader, bits int32) (ret0 *PrivateKey, ret1 error) {
	if bits < 32 {
		return nil, errors.New(moxierun.Lit("rsa: key too small"))
	}
	fips140.RecordApproved()
	if bits < 2048 || bits%2 == 1 {
		fips140.RecordNonApproved()
	}
	for {
		p, err := randomPrime(rand, (bits+1)/2)
		_ = p
		_ = err
		if err != nil {
			return nil, err
		}
		q, err := randomPrime(rand, bits/2)
		_ = q
		_ = err
		if err != nil {
			return nil, err
		}
		P, err := bigmod.NewModulus(p)
		_ = P
		_ = err
		if err != nil {
			return nil, err
		}
		Q, err := bigmod.NewModulus(q)
		_ = Q
		_ = err
		if err != nil {
			return nil, err
		}
		if func() uint32 {
			__moxie_recv := func() *bigmod.Nat {
				__moxie_recv := Q.Nat()
				return __moxie_recv.ExpandFor(P)
			}()
			_ = __moxie_recv
			return uint32(__moxie_recv.
				Equal(P.Nat()))
		}() == 1 {
			return nil, errors.New(moxierun.Lit("rsa: generated p == q, random source is broken"))
		}
		N, err := bigmod.NewModulusProduct(p, q)
		_ = N
		_ = err
		if err != nil {
			return nil, err
		}
		if N.BitLen() != bits {
			return nil, errors.New(moxierun.Lit("rsa: internal error: modulus size incorrect"))
		}

		λ, err := totient(P, Q)
		_ = λ
		_ = err
		if err == errDivisorTooLarge {

			continue
		}
		if err != nil {
			return nil, err
		}
		e := func() *bigmod.Nat {
			__moxie_recv := bigmod.NewNat()
			_ = __moxie_recv
			return __moxie_recv.SetUint(65537)
		}()
		_ = e
		d, ok := func() (*bigmod.Nat, bool) {
			__moxie_recv := bigmod.NewNat()
			_ = __moxie_recv
			return __moxie_recv.InverseVarTime(e, λ)
		}()
		_ = d
		_ = ok
		if !ok {

			continue
		}
		if func() uint32 {
			__moxie_recv := func() *bigmod.Nat {
				__moxie_recv := e.ExpandFor(λ)
				return __moxie_recv.Mul(d, λ)
			}()
			_ = __moxie_recv
			return uint32(__moxie_recv.
				IsOne())
		}() == 0 {
			return nil, errors.New(moxierun.Lit("rsa: internal error: e*d != 1 mod λ(N)"))
		}

		k, err := newPrivateKey(N, 65537, d, P, Q)
		_ = k
		_ = err
		if err != nil {
			return nil, err
		}
		if k.fipsApproved {
			var pctErr error
			_ = pctErr
			if fips140.Enabled {
				digest := []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f, 0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17, 0x18, 0x19, 0x1a, 0x1b, 0x1c, 0x1d, 0x1e, 0x1f, 0x20}
				_ = digest
				sig, serr := signPKCS1v15(k, moxierun.Lit("SHA-256"), digest)
				_ = sig
				_ = serr
				if serr != nil {
					pctErr = serr
				} else {
					pctErr = verifyPKCS1v15(k.PublicKey(), moxierun.Lit("SHA-256"), digest, sig)
				}
			}
			fips140.PCT(moxierun.Lit("RSA sign and verify PCT"), pctErr)
		}
		return k, nil
	}
	panic("moxie: unreachable")
}

var errDivisorTooLarge error

func totient(p *bigmod.Modulus, q *bigmod.Modulus) (ret0 *bigmod.Modulus, ret1 error) {
	a, b := func() *bigmod.Nat {
		__moxie_recv := p.Nat()
		_ = __moxie_recv
		return __moxie_recv.SubOne(p)
	}(), func() *bigmod.Nat {
		__moxie_recv := q.Nat()
		_ = __moxie_recv
		return __moxie_recv.SubOne(q)
	}()
	_ = a
	_ = b

	az, bz := a.TrailingZeroBitsVarTime(), b.TrailingZeroBitsVarTime()
	_ = az
	_ = bz
	if az < bz {
		a = a.ShiftRightVarTime(az)
	} else {
		b = b.ShiftRightVarTime(bz)
	}
	gcd, err := func() (*bigmod.Nat, error) {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.GCDVarTime(a, b)
	}()
	_ = gcd
	_ = err
	if err != nil {
		return nil, err
	}
	if gcd.IsOdd() == 0 {
		return nil, errors.New(moxierun.Lit("rsa: internal error: gcd(a, b) is even"))
	}

	if gcd.BitLenVarTime() > 32 {
		return nil, errDivisorTooLarge
	}
	if gcd.IsZero() == 1 || gcd.Bits()[0] == 0 {
		return nil, errors.New(moxierun.Lit("rsa: internal error: gcd(a, b) is zero"))
	}
	if rem := b.DivShortVarTime(gcd.Bits()[0]); rem != 0 {
		return nil, errors.New(moxierun.Lit("rsa: internal error: b is not divisible by gcd(a, b)"))
	}
	return bigmod.NewModulusProduct(a.Bytes(p), b.Bytes(q))
}

func randomPrime(rand io.Reader, bits int32) (ret0 []byte, ret1 error) {
	if bits < 16 {
		return nil, errors.New(moxierun.Lit("rsa: prime size must be at least 16 bits"))
	}
	b := make([]byte, (bits+7)/8)
	_ = b
	for {
		if err := drbg.ReadWithReader(rand, b); err != nil {
			return nil, err
		}
		var excess int32 = int32(len(b))*8 - bits
		_ = excess
		b[0] &= 0b1111_1111 >> excess

		if excess < 7 {
			b[0] |= 0b1100_0000 >> excess
		} else {
			b[0] |= 0b0000_0001
			b[1] |= 0b1000_0000
		}

		b[int32(len(b))-1] |= 1

		if isPrime(b) {
			return []byte(b), nil
		}
	}
	panic("moxie: unreachable")
}

func isPrime(w []byte) (ret0 bool) {
	mr, err := millerRabinSetup(w)
	_ = mr
	_ = err
	if err != nil {

		return false
	}

	pp := _primes()
	_ = pp
	for i := int32(0); i < int32(len(pp)); i += 3 {
		p1, p2, p3 := pp[i], pp[i+1], pp[i+2]
		_ = p1
		_ = p2
		_ = p3
		r := func() uint32 {
			__moxie_recv := mr.w.Nat()
			_ = __moxie_recv
			return __moxie_recv.DivShortVarTime(p1 * p2 * p3)
		}()
		_ = r
		if r%p1 == 0 || r%p2 == 0 || r%p3 == 0 {
			return false
		}
	}

	bits := mr.w.BitLen()
	_ = bits
	var iterations int32
	_ = iterations
	switch {
	case bits >= 3747:
		iterations = 3
	case bits >= 1345:
		iterations = 4
	case bits >= 476:
		iterations = 5
	case bits >= 400:
		iterations = 6
	case bits >= 347:
		iterations = 7
	case bits >= 308:
		iterations = 8
	case bits >= 55:
		iterations = 27
	default:
		iterations = 34
	}
	b := make([]byte, (bits+7)/8)
	_ = b
	for {
		drbg.Read(b)
		var excess int32 = int32(len(b))*8 - bits
		_ = excess
		b[0] &= 0b1111_1111 >> excess
		result, ierr := millerRabinIteration(mr, b)
		_ = result
		_ = ierr
		if ierr != nil {

			continue
		}
		if result == millerRabinCOMPOSITE {
			return false
		}
		iterations--
		if iterations == 0 {
			return true
		}
	}
	panic("moxie: unreachable")
}

var _primesTable = []uint32{3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97, 101, 103, 107, 109, 113, 127, 131, 137, 139, 149, 151, 157, 163, 167, 173, 179, 181, 191, 193, 197, 199, 211, 223, 227, 229, 233, 239, 241, 251, 257, 263, 269, 271, 277, 281, 283, 293, 307, 311, 313, 317, 331, 337, 347, 349, 353, 359, 367, 373, 379, 383, 389, 397, 401, 409, 419, 421, 431, 433, 439, 443, 449, 457, 461, 463, 467, 479, 487, 491, 499, 503, 509, 521, 523, 541, 547, 557, 563, 569, 571, 577, 587, 593, 599, 601, 607, 613, 617, 619, 631, 641, 643, 647, 653, 659, 661, 673, 677, 683, 691, 701, 709, 719, 727, 733, 739, 743, 751, 757, 761, 769, 773, 787, 797, 809, 811, 821, 823, 827, 829, 839, 853, 857, 859, 863, 877, 881, 883, 887, 907, 911, 919, 929, 937, 941, 947, 953, 967, 971, 977, 983, 991, 997, 1009, 1013, 1019, 1021, 1031, 1033, 1039, 1049, 1051, 1061, 1063, 1069, 1087, 1091, 1093, 1097, 1103, 1109, 1117, 1123, 1129, 1151, 1153, 1163, 1171, 1181, 1187, 1193, 1201, 1213, 1217, 1223, 1229, 1231, 1237, 1249, 1259, 1277, 1279, 1283, 1289, 1291, 1297, 1301, 1303, 1307, 1319, 1321, 1327, 1361, 1367, 1373, 1381, 1399, 1409, 1423, 1427, 1429, 1433, 1439, 1447, 1451, 1453, 1459, 1471, 1481, 1483, 1487, 1489, 1493, 1499, 1511, 1523, 1531, 1543, 1549, 1553, 1559, 1567, 1571, 1579, 1583, 1597, 1601, 1607, 1609, 1613, 1619}

func _primes() (ret0 []uint32) { return _primesTable }

type millerRabin struct {
	w *bigmod.Modulus
	a uint32
	m []byte
}

func millerRabinSetup(w []byte) (ret0 *millerRabin, ret1 error) {
	mr := &millerRabin{}
	_ = mr

	wm, err := bigmod.NewModulus(w)
	_ = wm
	_ = err
	if err != nil {
		return nil, err
	}
	if func() uint32 {
		__moxie_recv := wm.Nat()
		_ = __moxie_recv
		return uint32(__moxie_recv.
			IsOdd())
	}() == 0 {
		return nil, errors.New(moxierun.Lit("candidate is even"))
	}
	mr.w = wm

	wMinus1 := func() *bigmod.Nat {
		__moxie_recv := mr.w.Nat()
		_ = __moxie_recv
		return __moxie_recv.SubOne(mr.w)
	}()
	_ = wMinus1
	if wMinus1.IsZero() == 1 {
		return nil, errors.New(moxierun.Lit("candidate is one"))
	}
	mr.a = wMinus1.TrailingZeroBitsVarTime()

	m := wMinus1.ShiftRightVarTime(mr.a)
	_ = m
	mr.m = m.Bytes(mr.w)
	for mr.m[0] == 0 {
		mr.m = moxierun.Reslice(mr.m, int32(1), int32(len(mr.m)))
	}
	return mr, nil
}

var millerRabinCOMPOSITE = false

var millerRabinPOSSIBLYPRIME = true

func millerRabinIteration(mr *millerRabin, bb []byte) (ret0 bool, ret1 error) {

	if int32(len(bb)) != (mr.w.BitLen()+7)/8 {
		return false, errors.New(moxierun.Lit("incorrect length"))
	}
	b := bigmod.NewNat()
	_ = b
	if _, err := b.SetBytes(bb, mr.w); err != nil {
		return false, err
	}
	if b.IsZero() == 1 || b.IsOne() == 1 || b.IsMinusOne(mr.w) == 1 {
		return false, errors.New(moxierun.Lit("out-of-range candidate"))
	}

	z := func() *bigmod.Nat {
		__moxie_recv := bigmod.NewNat()
		_ = __moxie_recv
		return __moxie_recv.Exp(b, mr.m, mr.w)
	}()
	_ = z
	if z.IsOne() == 1 || z.IsMinusOne(mr.w) == 1 {
		return millerRabinPOSSIBLYPRIME, nil
	}
	for __moxie_i := int32(0); __moxie_i < int32(mr.a-1); __moxie_i++ {
		z.Mul(z, mr.w)
		if z.IsMinusOne(mr.w) == 1 {
			return millerRabinPOSSIBLYPRIME, nil
		}
		if z.IsOne() == 1 {

			break
		}
	}
	return millerRabinCOMPOSITE, nil
}

//mxtogo:generated stringer
func (v millerRabin) String() string {
	return string(moxierun.Render(v))
}

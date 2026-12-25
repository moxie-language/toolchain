package rand

import (
	"moxieout/errors"
	"moxieout/io"
	"moxieout/math/big"
	"moxieout/moxierun"
)

var _smallPrimesTable = []uint8{3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53}

func _smallPrimes() (sp []uint8) { return _smallPrimesTable }

func _smallPrimesProduct() (p *big.Int) {
	return func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetUint64(16294579238595022365)
	}()
}

func Prime(rand io.Reader, bits int32) (p *big.Int, err error) {
	if bits < 2 {
		err = errors.New(moxierun.Lit("crypto/rand: prime size must be at least 2-bit"))
		return p, err
	}
	b := uint32(bits % 8)
	_ = b
	if b == 0 {
		b = 8
	}
	bytes := make([]byte, (bits+7)/8)
	_ = bytes
	p = &big.Int{}
	bigMod := &big.Int{}
	_ = bigMod
	for {
		_, err = io.ReadFull(rand, bytes)
		if err != nil {
			return nil, err
		}

		bytes[0] &= uint8(int32(1<<b) - 1)

		if b >= 2 {
			bytes[0] |= 3 << (b - 2)
		} else {

			bytes[0] |= 1
			if int32(len(bytes)) > 1 {
				bytes[1] |= 0x80
			}
		}

		bytes[int32(len(bytes))-1] |= 1
		p.SetBytes(bytes)

		bigMod.Mod(p, _smallPrimesProduct())
		mod := bigMod.Uint64()
		_ = mod
	NextDelta:
		for delta := uint64(0); delta < 1<<20; delta += 2 {
			m := mod + delta
			_ = m
			for _, prime := range _smallPrimes() {
				_ = prime
				if m%uint64(prime) == 0 && (bits > 6 || m != uint64(prime)) {
					continue NextDelta
				}
			}
			if delta > 0 {
				bigMod.SetUint64(delta)
				p.Add(p, bigMod)
			}
			break
		}

		if p.ProbablyPrime(20) && p.BitLen() == bits {
			return p, err
		}
	}
	panic("moxie: unreachable")
}

func Int(rand io.Reader, limit *big.Int) (n *big.Int, err error) {
	if limit.Sign() <= 0 {
		moxierun.Fatal(moxierun.Lit("crypto/rand: argument to Int is <= 0"))
	}
	n = &big.Int{}
	n.Sub(limit, n.SetUint64(1))

	bitLen := n.BitLen()
	_ = bitLen
	if bitLen == 0 {

		return n, err
	}

	k := (bitLen + 7) / 8
	_ = k

	b := uint32(bitLen % 8)
	_ = b
	if b == 0 {
		b = 8
	}
	bytes := make([]byte, k)
	_ = bytes
	for {
		_, err = io.ReadFull(rand, bytes)
		if err != nil {
			return nil, err
		}

		bytes[0] &= uint8(int32(1<<b) - 1)
		n.SetBytes(bytes)
		if n.Cmp(limit) < 0 {
			return n, err
		}
	}
	panic("moxie: unreachable")
}

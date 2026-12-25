package rand

import (
	"moxieout/errors"
	"moxieout/internal/byteorder"
	"moxieout/math/bits"
	"moxieout/moxierun"
)

type PCG struct {
	hi uint64
	lo uint64
}

func NewPCG(seed1 uint64, seed2 uint64) (rpCG *PCG) {
	return &PCG{seed1, seed2}
}

func (p *PCG) Seed(seed1 uint64, seed2 uint64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*PCG).Seed called on nil"))
	}
	p.hi = seed1
	p.lo = seed2
}

func (p *PCG) AppendBinary(b []byte) (rb []byte, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*PCG).AppendBinary called on nil"))
	}
	b = moxierun.Push(b, moxierun.Lit("pcg:")...)
	b = byteorder.BEAppendUint64(b, p.hi)
	b = byteorder.BEAppendUint64(b, p.lo)
	return []byte(b), nil
}

func (p *PCG) MarshalBinary() (rb []byte, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*PCG).MarshalBinary called on nil"))
	}
	return p.AppendBinary(make([]byte, 0, 20))
}

var errUnmarshalPCG error

func (p *PCG) UnmarshalBinary(data []byte) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*PCG).UnmarshalBinary called on nil"))
	}
	if int32(len(data)) != 20 || !moxierun.BytesEqual(moxierun.Reslice(data, int32(0), int32(4)), moxierun.Lit("pcg:")) {
		return errUnmarshalPCG
	}
	p.hi = byteorder.BEUint64At(data, 4)
	p.lo = byteorder.BEUint64At(data, 4+8)
	return nil
}

func (p *PCG) next() (hi uint64, lo uint64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*PCG).next called on nil"))
	}

	var (
		mulHi uint64 = 2549297995355413924
		mulLo uint64 = 4865540595714422341
		incHi uint64 = 6364136223846793005
		incLo uint64 = 1442695040888963407
	)
	_ = mulHi
	_ = mulLo
	_ = incHi
	_ = incLo

	hi, lo = bits.Mul64(p.lo, mulLo)
	hi += p.hi*mulLo + p.lo*mulHi
	lo, c := bits.Add64(lo, incLo, 0)
	_ = lo
	_ = c
	hi, _ = bits.Add64(hi, incHi, c)
	p.lo = lo
	p.hi = hi
	return hi, lo
}

func (p *PCG) Uint64() (rn uint64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*PCG).Uint64 called on nil"))
	}
	hi, lo := p.next()
	_ = hi
	_ = lo

	var cheapMul uint64 = 0xda942042e4dd58b5
	_ = cheapMul
	hi ^= hi >> 32
	hi *= cheapMul
	hi ^= hi >> 48
	hi *= (lo | 1)
	return hi
}

func init() {
	errUnmarshalPCG = errors.New(moxierun.Lit("invalid PCG encoding"))

	globalRandVal = &Rand{src: &runtimeSource{}}
}

//mxtogo:generated stringer
func (v PCG) String() string {
	return string(moxierun.Render(v))
}

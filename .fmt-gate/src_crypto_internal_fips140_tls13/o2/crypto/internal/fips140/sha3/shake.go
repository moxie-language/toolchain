package sha3

import (
	"moxieout/bytes"
	"moxieout/crypto/internal/fips140"
	"moxieout/errors"
	"moxieout/math/bits"
	"moxieout/moxierun"
)

type SHAKE struct {
	d         Digest
	initBlock []byte
}

func bytepad(data []byte, rate int32) (ret0 []byte) {
	out := make([]byte, 0, 9+int32(len(data))+rate-1)
	_ = out
	out = moxierun.Push(out, leftEncode(uint64(rate))...)
	out = moxierun.Push(out, data...)
	if padlen := rate - int32(len(out))%rate; padlen < rate {
		out = moxierun.Push(out, make([]byte, padlen)...)
	}
	return []byte(out)
}

func leftEncode(x uint64) (ret0 []byte) {

	n := (bits.Len64(x) + 7) / 8
	_ = n
	if n == 0 {
		n = 1
	}

	b := make([]byte, n+1)
	_ = b
	b[0] = byte(n)
	for i := int32(0); i < n; i++ {
		b[n-i] = byte(x >> (8 * uint32(i)))
	}
	return []byte(b)
}

func newCShake(N []byte, S []byte, rate int32, outputLen int32, dsbyte byte) (ret0 *SHAKE) {
	c := &SHAKE{d: *newDigest(rate, outputLen, dsbyte)}
	_ = c
	c.initBlock = make([]byte, 0, 9+int32(len(N))+9+int32(len(S)))
	c.initBlock = moxierun.Push(c.initBlock, leftEncode(uint64(int32(len(N)))*8)...)
	c.initBlock = moxierun.Push(c.initBlock, N...)
	c.initBlock = moxierun.Push(c.initBlock, leftEncode(uint64(int32(len(S)))*8)...)
	c.initBlock = moxierun.Push(c.initBlock, S...)
	c.Write(bytepad(c.initBlock, c.d.rate))
	return c
}

func (s *SHAKE) BlockSize() (ret0 int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHAKE).BlockSize called on nil"))
	}
	return s.d.BlockSize()
}

func (s *SHAKE) Size() (ret0 int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHAKE).Size called on nil"))
	}
	return s.d.Size()
}

func (s *SHAKE) Sum(in []byte) (ret0 []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHAKE).Sum called on nil"))
	}
	return []byte(s.d.Sum(in))
}

func (s *SHAKE) Write(p []byte) (n int32, err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHAKE).Write called on nil"))
	}
	return s.d.Write(p)
}

func (s *SHAKE) Read(out []byte) (n int32, err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHAKE).Read called on nil"))
	}
	fips140.RecordApproved()

	return s.d.read(out)
}

func (s *SHAKE) Reset() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHAKE).Reset called on nil"))
	}
	s.d.Reset()
	if int32(len(s.initBlock)) != 0 {
		s.Write(bytepad(s.initBlock, s.d.rate))
	}
}

func (s *SHAKE) Clone() (ret0 *SHAKE) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHAKE).Clone called on nil"))
	}
	ret := *s
	_ = ret
	return &ret
}

func (s *SHAKE) MarshalBinary() (ret0 []byte, ret1 error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHAKE).MarshalBinary called on nil"))
	}
	return s.AppendBinary(make([]byte, 0, marshaledSize+int32(len(s.initBlock))))
}

func (s *SHAKE) AppendBinary(b []byte) (ret0 []byte, ret1 error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHAKE).AppendBinary called on nil"))
	}
	b, err := s.d.AppendBinary(b)
	_ = b
	_ = err
	if err != nil {
		return nil, err
	}
	b = moxierun.Push(b, s.initBlock...)
	return []byte(b), nil
}

func (s *SHAKE) UnmarshalBinary(b []byte) (ret0 error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHAKE).UnmarshalBinary called on nil"))
	}
	if int32(len(b)) < marshaledSize {
		return errors.New(moxierun.Lit("sha3: invalid hash state"))
	}
	if err := s.d.UnmarshalBinary(moxierun.Reslice(b, int32(0), int32(marshaledSize))); err != nil {
		return err
	}
	s.initBlock = bytes.Clone(moxierun.Reslice(b, int32(marshaledSize), int32(len(b))))
	return nil
}

func NewShake128() (ret0 *SHAKE) {
	return &SHAKE{d: *newDigest(rateK256, 32, dsbyteShake)}
}

func NewShake256() (ret0 *SHAKE) {
	return &SHAKE{d: *newDigest(rateK512, 64, dsbyteShake)}
}

func NewCShake128(N []byte, S []byte) (ret0 *SHAKE) {
	if int32(len(N)) == 0 && int32(len(S)) == 0 {
		return NewShake128()
	}
	return newCShake(N, S, rateK256, 32, dsbyteCShake)
}

func NewCShake256(N []byte, S []byte) (ret0 *SHAKE) {
	if int32(len(N)) == 0 && int32(len(S)) == 0 {
		return NewShake256()
	}
	return newCShake(N, S, rateK512, 64, dsbyteCShake)
}

//mxtogo:generated stringer
func (v SHAKE) String() string {
	return string(moxierun.Render(v))
}

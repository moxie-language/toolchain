package sha3

import (
	"moxieout/crypto/internal/fips140/sha3"
	"moxieout/hash"
	"moxieout/moxierun"
)

func Sum224(data []byte) (digest []byte) {
	h := sha3.New224()
	_ = h
	h.Write(data)

	return []byte(h.Sum(nil))
}

func Sum256(data []byte) (digest []byte) {
	h := sha3.New256()
	_ = h
	h.Write(data)

	return []byte(h.Sum(nil))
}

func Sum384(data []byte) (digest []byte) {
	h := sha3.New384()
	_ = h
	h.Write(data)

	return []byte(h.Sum(nil))
}

func Sum512(data []byte) (digest []byte) {
	h := sha3.New512()
	_ = h
	h.Write(data)

	return []byte(h.Sum(nil))
}

func SumSHAKE128(data []byte, length int32) (sum []byte) {

	out := make([]byte, 32)
	_ = out
	return []byte(sumSHAKE128(out, data, length))
}

func sumSHAKE128(out []byte, data []byte, length int32) (sum []byte) {
	if int32(len(out)) < length {
		out = make([]byte, length)
	} else {
		out = moxierun.Resize(out, length)
	}
	h := sha3.NewShake128()
	_ = h
	h.Write(data)
	h.Read(out)
	return []byte(out)
}

func SumSHAKE256(data []byte, length int32) (sum []byte) {

	out := make([]byte, 64)
	_ = out
	return []byte(sumSHAKE256(out, data, length))
}

func sumSHAKE256(out []byte, data []byte, length int32) (sum []byte) {
	if int32(len(out)) < length {
		out = make([]byte, length)
	} else {
		out = moxierun.Resize(out, length)
	}
	h := sha3.NewShake256()
	_ = h
	h.Write(data)
	h.Read(out)
	return []byte(out)
}

type SHA3 struct {
	s sha3.Digest
}

func New224() (s *SHA3) { return &SHA3{*sha3.New224()} }

func New256() (s *SHA3) { return &SHA3{*sha3.New256()} }

func New384() (s *SHA3) { return &SHA3{*sha3.New384()} }

func New512() (s *SHA3) { return &SHA3{*sha3.New512()} }

func (s *SHA3) Write(p []byte) (n int32, err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHA3).Write called on nil"))
	}
	return s.s.Write(p)
}

func (s *SHA3) Sum(b []byte) (digest []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHA3).Sum called on nil"))
	}
	return []byte(s.s.Sum(b))
}

func (s *SHA3) Reset() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHA3).Reset called on nil"))
	}
	s.s.Reset()
}

func (s *SHA3) Size() (n int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHA3).Size called on nil"))
	}
	return s.s.Size()
}

func (s *SHA3) BlockSize() (n int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHA3).BlockSize called on nil"))
	}
	return s.s.BlockSize()
}

func (s *SHA3) MarshalBinary() (out []byte, err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHA3).MarshalBinary called on nil"))
	}
	return s.s.MarshalBinary()
}

func (s *SHA3) AppendBinary(p []byte) (out []byte, err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHA3).AppendBinary called on nil"))
	}
	return s.s.AppendBinary(p)
}

func (s *SHA3) UnmarshalBinary(data []byte) (err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHA3).UnmarshalBinary called on nil"))
	}
	return s.s.UnmarshalBinary(data)
}

func (d *SHA3) Clone() (c hash.Cloner, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHA3).Clone called on nil"))
	}
	r := *d
	_ = r
	return &r, nil
}

type SHAKE struct {
	s sha3.SHAKE
}

func NewSHAKE128() (s *SHAKE) { return &SHAKE{*sha3.NewShake128()} }

func NewSHAKE256() (s *SHAKE) { return &SHAKE{*sha3.NewShake256()} }

func NewCSHAKE128(N []byte, S []byte) (x *SHAKE) {
	return &SHAKE{*sha3.NewCShake128(N, S)}
}

func NewCSHAKE256(N []byte, S []byte) (x *SHAKE) {
	return &SHAKE{*sha3.NewCShake256(N, S)}
}

func (s *SHAKE) Write(p []byte) (n int32, err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHAKE).Write called on nil"))
	}
	return s.s.Write(p)
}

func (s *SHAKE) Read(p []byte) (n int32, err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHAKE).Read called on nil"))
	}
	return s.s.Read(p)
}

func (s *SHAKE) Reset() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHAKE).Reset called on nil"))
	}
	s.s.Reset()
}

func (s *SHAKE) BlockSize() (n int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHAKE).BlockSize called on nil"))
	}
	return s.s.BlockSize()
}

func (s *SHAKE) MarshalBinary() (out []byte, err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHAKE).MarshalBinary called on nil"))
	}
	return s.s.MarshalBinary()
}

func (s *SHAKE) AppendBinary(p []byte) (out []byte, err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHAKE).AppendBinary called on nil"))
	}
	return s.s.AppendBinary(p)
}

func (s *SHAKE) UnmarshalBinary(data []byte) (err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*SHAKE).UnmarshalBinary called on nil"))
	}
	return s.s.UnmarshalBinary(data)
}

//mxtogo:generated stringer
func (v SHA3) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SHAKE) String() string {
	return string(moxierun.Render(v))
}

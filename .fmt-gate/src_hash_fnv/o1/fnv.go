package fnv

import (
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/internal/byteorder"
	"moxieout/math/bits"
	"moxieout/moxierun"
)

type (
	sum32  uint32
	sum32a uint32
	sum64  uint64
	sum64a uint64
	sum128 struct {
		hi uint64
		lo uint64
	}

	sum128a struct {
		hi uint64
		lo uint64
	}
)

var offset32 uint32 = 2166136261

var offset64 uint64 = 14695981039346656037

var offset128Lower uint64 = 0x62b821756295c58d

var offset128Higher uint64 = 0x6c62272e07bb0142

var prime32 sum32 = 16777619

var prime32a sum32a = 16777619

var prime64 sum64 = 1099511628211

var prime64a sum64a = 1099511628211

var prime128Lower uint64 = 0x13b

var prime128Shift uint32 = 24

func New32() (h hash.Hash32) {
	var s sum32 = sum32(offset32)
	_ = s
	return &s
}

func New32a() (h hash.Hash32) {
	var s sum32a = sum32a(offset32)
	_ = s
	return &s
}

func New64() (h hash.Hash64) {
	var s sum64 = sum64(offset64)
	_ = s
	return &s
}

func New64a() (h hash.Hash64) {
	var s sum64a = sum64a(offset64)
	_ = s
	return &s
}

func New128() (h hash.Hash) {
	var s sum128
	_ = s
	s.hi = offset128Higher
	s.lo = offset128Lower
	return &s
}

func New128a() (h hash.Hash) {
	var s sum128a
	_ = s
	s.hi = offset128Higher
	s.lo = offset128Lower
	return &s
}

func (s sum32) Reset() { s = sum32(offset32) }

func (s sum32a) Reset() { s = sum32a(offset32) }

func (s sum64) Reset() { s = sum64(offset64) }

func (s sum64a) Reset() { s = sum64a(offset64) }

func (s *sum128) Reset() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128).Reset called on nil"))
	}
	s.hi = offset128Higher
	s.lo = offset128Lower
}

func (s *sum128a) Reset() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128a).Reset called on nil"))
	}
	s.hi = offset128Higher
	s.lo = offset128Lower
}

func (s sum32) Sum32() (v uint32) { return uint32(s) }

func (s sum32a) Sum32() (v uint32) { return uint32(s) }

func (s sum64) Sum64() (v uint64) { return uint64(s) }

func (s sum64a) Sum64() (v uint64) { return uint64(s) }

func (s sum32) Write(data []byte) (n int32, err error) {
	h := s
	_ = h
	for _, c := range data {
		_ = c
		h *= prime32
		h ^= sum32(c)
	}
	s = h
	return int32(len(data)), nil
}

func (s sum32a) Write(data []byte) (n int32, err error) {
	h := s
	_ = h
	for _, c := range data {
		_ = c
		h ^= sum32a(c)
		h *= prime32a
	}
	s = h
	return int32(len(data)), nil
}

func (s sum64) Write(data []byte) (n int32, err error) {
	h := s
	_ = h
	for _, c := range data {
		_ = c
		h *= prime64
		h ^= sum64(c)
	}
	s = h
	return int32(len(data)), nil
}

func (s sum64a) Write(data []byte) (n int32, err error) {
	h := s
	_ = h
	for _, c := range data {
		_ = c
		h ^= sum64a(c)
		h *= prime64a
	}
	s = h
	return int32(len(data)), nil
}

func (s *sum128) Write(data []byte) (n int32, err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128).Write called on nil"))
	}
	for _, c := range data {
		_ = c

		s0, s1 := bits.Mul64(prime128Lower, s.lo)
		_ = s0
		_ = s1
		s0 += s.lo<<prime128Shift + prime128Lower*s.hi

		s.lo = s1
		s.hi = s0
		s.lo ^= uint64(c)
	}
	return int32(len(data)), nil
}

func (s *sum128a) Write(data []byte) (n int32, err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128a).Write called on nil"))
	}
	for _, c := range data {
		_ = c
		s.lo ^= uint64(c)

		s0, s1 := bits.Mul64(prime128Lower, s.lo)
		_ = s0
		_ = s1
		s0 += s.lo<<prime128Shift + prime128Lower*s.hi

		s.lo = s1
		s.hi = s0
	}
	return int32(len(data)), nil
}

func (s sum32) Size() (size int32) { return 4 }

func (s sum32a) Size() (size int32) { return 4 }

func (s sum64) Size() (size int32) { return 8 }

func (s sum64a) Size() (size int32) { return 8 }

func (s *sum128) Size() (size int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128).Size called on nil"))
	}
	return 16
}

func (s *sum128a) Size() (size int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128a).Size called on nil"))
	}
	return 16
}

func (s sum32) BlockSize() (size int32) { return 1 }

func (s sum32a) BlockSize() (size int32) { return 1 }

func (s sum64) BlockSize() (size int32) { return 1 }

func (s sum64a) BlockSize() (size int32) { return 1 }

func (s *sum128) BlockSize() (size int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128).BlockSize called on nil"))
	}
	return 1
}

func (s *sum128a) BlockSize() (size int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128a).BlockSize called on nil"))
	}
	return 1
}

func (s sum32) Sum(in []byte) (out []byte) {
	v := uint32(s)
	_ = v
	return []byte(byteorder.BEAppendUint32(in, v))
}

func (s sum32a) Sum(in []byte) (out []byte) {
	v := uint32(s)
	_ = v
	return []byte(byteorder.BEAppendUint32(in, v))
}

func (s sum64) Sum(in []byte) (out []byte) {
	v := uint64(s)
	_ = v
	return []byte(byteorder.BEAppendUint64(in, v))
}

func (s sum64a) Sum(in []byte) (out []byte) {
	v := uint64(s)
	_ = v
	return []byte(byteorder.BEAppendUint64(in, v))
}

func (s *sum128) Sum(in []byte) (out []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128).Sum called on nil"))
	}
	ret := byteorder.BEAppendUint64(in, s.hi)
	_ = ret
	return []byte(byteorder.BEAppendUint64(ret, s.lo))
}

func (s *sum128a) Sum(in []byte) (out []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128a).Sum called on nil"))
	}
	ret := byteorder.BEAppendUint64(in, s.hi)
	_ = ret
	return []byte(byteorder.BEAppendUint64(ret, s.lo))
}

var magic32 = moxierun.Lit("fnv\x01")

var magic32a = moxierun.Lit("fnv\x02")

var magic64 = moxierun.Lit("fnv\x03")

var magic64a = moxierun.Lit("fnv\x04")

var magic128 = moxierun.Lit("fnv\x05")

var magic128a = moxierun.Lit("fnv\x06")

var marshaledSize32 int32 = int32(len(magic32)) + 4

var marshaledSize64 int32 = int32(len(magic64)) + 8

var marshaledSize128 int32 = int32(len(magic128)) + 8*2

func (s sum32) AppendBinary(b []byte) (out []byte, aerr error) {
	out = b
	out = moxierun.Push(out, magic32...)
	out = byteorder.BEAppendUint32(out, uint32(s))
	return []byte(out), nil
}

func (s sum32) MarshalBinary() (out []byte, merr error) {
	return s.AppendBinary(make([]byte, 0, marshaledSize32))
}

func (s sum32a) AppendBinary(b []byte) (out []byte, aerr error) {
	out = b
	out = moxierun.Push(out, magic32a...)
	out = byteorder.BEAppendUint32(out, uint32(s))
	return []byte(out), nil
}

func (s sum32a) MarshalBinary() (out []byte, merr error) {
	return s.AppendBinary(make([]byte, 0, marshaledSize32))
}

func (s sum64) AppendBinary(b []byte) (out []byte, aerr error) {
	out = b
	out = moxierun.Push(out, magic64...)
	out = byteorder.BEAppendUint64(out, uint64(s))
	return []byte(out), nil
}

func (s sum64) MarshalBinary() (out []byte, merr error) {
	return s.AppendBinary(make([]byte, 0, marshaledSize64))
}

func (s sum64a) AppendBinary(b []byte) (out []byte, aerr error) {
	out = b
	out = moxierun.Push(out, magic64a...)
	out = byteorder.BEAppendUint64(out, uint64(s))
	return []byte(out), nil
}

func (s sum64a) MarshalBinary() (out []byte, merr error) {
	return s.AppendBinary(make([]byte, 0, marshaledSize64))
}

func (s *sum128) AppendBinary(b []byte) (out []byte, aerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128).AppendBinary called on nil"))
	}
	out = b
	out = moxierun.Push(out, magic128...)
	out = byteorder.BEAppendUint64(out, s.hi)
	out = byteorder.BEAppendUint64(out, s.lo)
	return []byte(out), nil
}

func (s *sum128) MarshalBinary() (out []byte, merr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128).MarshalBinary called on nil"))
	}
	return s.AppendBinary(make([]byte, 0, marshaledSize128))
}

func (s *sum128a) AppendBinary(b []byte) (out []byte, aerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128a).AppendBinary called on nil"))
	}
	out = b
	out = moxierun.Push(out, magic128a...)
	out = byteorder.BEAppendUint64(out, s.hi)
	out = byteorder.BEAppendUint64(out, s.lo)
	return []byte(out), nil
}

func (s *sum128a) MarshalBinary() (out []byte, merr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128a).MarshalBinary called on nil"))
	}
	return s.AppendBinary(make([]byte, 0, marshaledSize128))
}

func (s sum32) UnmarshalBinary(b []byte) (uerr error) {
	if int32(len(b)) < int32(len(magic32)) || !moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(int32(len(magic32)))), magic32) {
		return errors.New(moxierun.Lit("hash/fnv: invalid hash state identifier"))
	}
	if int32(len(b)) != marshaledSize32 {
		return errors.New(moxierun.Lit("hash/fnv: invalid hash state size"))
	}
	s = sum32(byteorder.BEUint32At(b, 4))
	return nil
}

func (s sum32a) UnmarshalBinary(b []byte) (uerr error) {
	if int32(len(b)) < int32(len(magic32a)) || !moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(int32(len(magic32a)))), magic32a) {
		return errors.New(moxierun.Lit("hash/fnv: invalid hash state identifier"))
	}
	if int32(len(b)) != marshaledSize32 {
		return errors.New(moxierun.Lit("hash/fnv: invalid hash state size"))
	}
	s = sum32a(byteorder.BEUint32At(b, 4))
	return nil
}

func (s sum64) UnmarshalBinary(b []byte) (uerr error) {
	if int32(len(b)) < int32(len(magic64)) || !moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(int32(len(magic64)))), magic64) {
		return errors.New(moxierun.Lit("hash/fnv: invalid hash state identifier"))
	}
	if int32(len(b)) != marshaledSize64 {
		return errors.New(moxierun.Lit("hash/fnv: invalid hash state size"))
	}
	s = sum64(byteorder.BEUint64At(b, 4))
	return nil
}

func (s sum64a) UnmarshalBinary(b []byte) (uerr error) {
	if int32(len(b)) < int32(len(magic64a)) || !moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(int32(len(magic64a)))), magic64a) {
		return errors.New(moxierun.Lit("hash/fnv: invalid hash state identifier"))
	}
	if int32(len(b)) != marshaledSize64 {
		return errors.New(moxierun.Lit("hash/fnv: invalid hash state size"))
	}
	s = sum64a(byteorder.BEUint64At(b, 4))
	return nil
}

func (s *sum128) UnmarshalBinary(b []byte) (uerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128).UnmarshalBinary called on nil"))
	}
	if int32(len(b)) < int32(len(magic128)) || !moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(int32(len(magic128)))), magic128) {
		return errors.New(moxierun.Lit("hash/fnv: invalid hash state identifier"))
	}
	if int32(len(b)) != marshaledSize128 {
		return errors.New(moxierun.Lit("hash/fnv: invalid hash state size"))
	}
	s.hi = byteorder.BEUint64At(b, 4)
	s.lo = byteorder.BEUint64At(b, 12)
	return nil
}

func (s *sum128a) UnmarshalBinary(b []byte) (uerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128a).UnmarshalBinary called on nil"))
	}
	if int32(len(b)) < int32(len(magic128a)) || !moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(int32(len(magic128a)))), magic128a) {
		return errors.New(moxierun.Lit("hash/fnv: invalid hash state identifier"))
	}
	if int32(len(b)) != marshaledSize128 {
		return errors.New(moxierun.Lit("hash/fnv: invalid hash state size"))
	}
	s.hi = byteorder.BEUint64At(b, 4)
	s.lo = byteorder.BEUint64At(b, 12)
	return nil
}

func (d sum32) Clone() (cl hash.Cloner, cerr error) {
	r := d
	_ = r
	return &r, nil
}

func (d sum32a) Clone() (cl hash.Cloner, cerr error) {
	r := d
	_ = r
	return &r, nil
}

func (d sum64) Clone() (cl hash.Cloner, cerr error) {
	r := d
	_ = r
	return &r, nil
}

func (d sum64a) Clone() (cl hash.Cloner, cerr error) {
	r := d
	_ = r
	return &r, nil
}

func (d *sum128) Clone() (cl hash.Cloner, cerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128).Clone called on nil"))
	}
	r := *d
	_ = r
	return &r, nil
}

func (d *sum128a) Clone() (cl hash.Cloner, cerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fnv.(*sum128a).Clone called on nil"))
	}
	r := *d
	_ = r
	return &r, nil
}

//mxtogo:generated stringer
func (v sum128) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v sum128a) String() string {
	return string(moxierun.Render(v))
}

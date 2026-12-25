package cryptobyte

import (
	"moxieout/moxierun"
	"unsafe"
)

type String []byte

func viewOf(b []byte, n int32) (v []byte) {
	if n <= 0 {
		return nil
	}
	return []byte(unsafe.Slice((*byte)(unsafe.Pointer(&b[0])), n))
}

func viewFrom(b []byte, n int32) (v []byte) {
	rest := int32(int32(len(b))) - n
	_ = rest
	if rest <= 0 {
		return nil
	}
	return []byte(unsafe.Slice((*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[0]))+uintptr(n))), rest))
}

func (s *String) read(n int32) (out []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).read called on nil"))
	}
	if int32(len(*s)) < n || n < 0 {
		return nil
	}
	v := viewOf(*s, n)
	_ = v
	*s = viewFrom(*s, n)
	return []byte(v)
}

func (s *String) readOK(n int32) (out []byte, res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).readOK called on nil"))
	}
	if int32(len(*s)) < n || n < 0 {
		return nil, false
	}
	v := viewOf(*s, n)
	_ = v
	*s = viewFrom(*s, n)
	return []byte(v), true
}

func (s *String) Skip(n int32) (out bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).Skip called on nil"))
	}
	_, ok := s.readOK(n)
	_ = ok
	return ok
}

func (s *String) ReadUint8(out *uint8) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadUint8 called on nil"))
	}
	v := s.read(1)
	_ = v
	if moxierun.BytesEqual(v, nil) {
		return false
	}
	*out = uint8(v[0])
	return true
}

func (s *String) ReadUint16(out *uint16) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadUint16 called on nil"))
	}
	v := s.read(2)
	_ = v
	if moxierun.BytesEqual(v, nil) {
		return false
	}
	*out = uint16(v[0])<<8 | uint16(v[1])
	return true
}

func (s *String) ReadUint24(out *uint32) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadUint24 called on nil"))
	}
	v := s.read(3)
	_ = v
	if moxierun.BytesEqual(v, nil) {
		return false
	}
	*out = uint32(v[0])<<16 | uint32(v[1])<<8 | uint32(v[2])
	return true
}

func (s *String) ReadUint32(out *uint32) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadUint32 called on nil"))
	}
	v := s.read(4)
	_ = v
	if moxierun.BytesEqual(v, nil) {
		return false
	}
	*out = uint32(v[0])<<24 | uint32(v[1])<<16 | uint32(v[2])<<8 | uint32(v[3])
	return true
}

func (s *String) ReadUint48(out *uint64) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadUint48 called on nil"))
	}
	v := s.read(6)
	_ = v
	if moxierun.BytesEqual(v, nil) {
		return false
	}
	*out = uint64(v[0])<<40 | uint64(v[1])<<32 | uint64(v[2])<<24 | uint64(v[3])<<16 | uint64(v[4])<<8 | uint64(v[5])
	return true
}

func (s *String) ReadUint64(out *uint64) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadUint64 called on nil"))
	}
	v := s.read(8)
	_ = v
	if moxierun.BytesEqual(v, nil) {
		return false
	}
	*out = uint64(v[0])<<56 | uint64(v[1])<<48 | uint64(v[2])<<40 | uint64(v[3])<<32 | uint64(v[4])<<24 | uint64(v[5])<<16 | uint64(v[6])<<8 | uint64(v[7])
	return true
}

func (s *String) readUnsigned(out *uint32, length int32) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).readUnsigned called on nil"))
	}
	v := s.read(length)
	_ = v
	if moxierun.BytesEqual(v, nil) {
		return false
	}
	var result uint32
	_ = result
	for i := int32(0); i < length; i++ {
		result <<= 8
		result |= uint32(v[i])
	}
	*out = result
	return true
}

func (s *String) readLengthPrefixed(lenLen int32, outChild *String) (out bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).readLengthPrefixed called on nil"))
	}
	lenBytes, ok := s.readOK(lenLen)
	_ = lenBytes
	_ = ok
	if !ok {
		return false
	}
	var length uint32
	_ = length
	for _, b := range lenBytes {
		_ = b
		length = length << 8
		length = length | uint32(b)
	}
	v, ok := s.readOK(int32(length))
	_ = v
	_ = ok
	if !ok {
		return false
	}
	*outChild = v
	return true
}

func (s *String) ReadUint8LengthPrefixed(out *String) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadUint8LengthPrefixed called on nil"))
	}
	return s.readLengthPrefixed(1, out)
}

func (s *String) ReadUint16LengthPrefixed(out *String) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadUint16LengthPrefixed called on nil"))
	}
	return s.readLengthPrefixed(2, out)
}

func (s *String) ReadUint24LengthPrefixed(out *String) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadUint24LengthPrefixed called on nil"))
	}
	return s.readLengthPrefixed(3, out)
}

func (s *String) ReadBytes(out *[]byte, n int32) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).ReadBytes called on nil"))
	}
	v, ok := s.readOK(n)
	_ = v
	_ = ok
	if !ok {
		return false
	}
	*out = v
	return true
}

func (s *String) CopyBytes(out []byte) (res bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).CopyBytes called on nil"))
	}
	var n int32 = int32(len(out))
	_ = n
	v, ok := s.readOK(n)
	_ = v
	_ = ok
	if !ok {
		return false
	}
	return int32(copy(out, v)) == n
}

func (s *String) Empty() (out bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cryptobyte.(*String).Empty called on nil"))
	}
	return int32(len(*s)) == 0
}

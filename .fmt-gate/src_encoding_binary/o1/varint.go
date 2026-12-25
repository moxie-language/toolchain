package binary

import (
	"moxieout/io"
	"moxieout/moxierun"
)

var MaxVarintLen16 int32 = 3

var MaxVarintLen32 int32 = 5

var MaxVarintLen64 int32 = 10

func AppendUvarint(buf []byte, x uint64) (out []byte) {
	for x >= 0x80 {
		buf = moxierun.Push(buf, byte(x)|0x80)
		x >>= 7
	}
	return []byte(moxierun.Push(buf, byte(x)))
}

func PutUvarint(buf []byte, x uint64) (n int32) {
	var i int32 = 0
	_ = i
	for x >= 0x80 {
		buf[i] = byte(x) | 0x80
		x >>= 7
		i++
	}
	buf[i] = byte(x)
	return i + 1
}

func Uvarint(buf []byte) (out uint64, n int32) {
	var x uint64
	_ = x
	var s uint32
	_ = s
	for __moxie_i, b := range buf {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		if i == MaxVarintLen64 {

			return 0, -(i + 1)
		}
		if b < 0x80 {
			if i == MaxVarintLen64-1 && b > 1 {
				return 0, -(i + 1)
			}
			return x | uint64(b)<<s, i + 1
		}
		x |= uint64(b&0x7f) << s
		s += 7
	}
	return 0, 0
}

func UvarintFrom(buf []byte, pos int32) (out uint64, n int32) {
	if pos < 0 {
		pos = 0
	}
	var x uint64
	_ = x
	var s uint32
	_ = s
	for i := int32(0); pos+i < int32(len(buf)); i++ {
		if i == MaxVarintLen64 {
			return 0, -(i + 1)
		}
		b := buf[pos+i]
		_ = b
		if b < 0x80 {
			if i == MaxVarintLen64-1 && b > 1 {
				return 0, -(i + 1)
			}
			return x | uint64(b)<<s, i + 1
		}
		x |= uint64(b&0x7f) << s
		s += 7
	}
	return 0, 0
}

func AppendVarint(buf []byte, x int64) (out []byte) {
	ux := uint64(x) << 1
	_ = ux
	if x < 0 {
		ux = ^ux
	}
	return []byte(AppendUvarint(buf, ux))
}

func PutVarint(buf []byte, x int64) (n int32) {
	ux := uint64(x) << 1
	_ = ux
	if x < 0 {
		ux = ^ux
	}
	return PutUvarint(buf, ux)
}

func Varint(buf []byte) (out int64, nread int32) {
	ux, n := Uvarint(buf)
	_ = ux
	_ = n
	x := int64(ux >> 1)
	_ = x
	if ux&1 != 0 {
		x = ^x
	}
	return x, n
}

var errOverflow error

func ReadUvarint(r io.ByteReader) (out uint64, rerr error) {
	var x uint64
	_ = x
	var s uint32
	_ = s
	for i := int32(0); i < MaxVarintLen64; i++ {
		b, err := r.ReadByte()
		_ = b
		_ = err
		if err != nil {
			if i > 0 && err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			return x, err
		}
		if b < 0x80 {
			if i == MaxVarintLen64-1 && b > 1 {
				return x, errOverflow
			}
			return x | uint64(b)<<s, nil
		}
		x |= uint64(b&0x7f) << s
		s += 7
	}
	return x, errOverflow
}

func ReadVarint(r io.ByteReader) (out int64, rerr error) {
	ux, err := ReadUvarint(r)
	_ = ux
	_ = err
	x := int64(ux >> 1)
	_ = x
	if ux&1 != 0 {
		x = ^x
	}
	return x, err
}

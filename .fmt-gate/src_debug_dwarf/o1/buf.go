package dwarf

import (
	"moxieout/bytes"
	"moxieout/encoding/binary"
	"moxieout/moxierun"
	"moxieout/strconv"
)

type buf struct {
	dwarf  *Data
	order  binary.ByteOrder
	format dataFormat
	name   []byte
	off    Offset
	data   []byte
	err    error
}

type dataFormat interface {
	version() int32
	dwarf64() (dwarf64 bool, isKnown bool)
	addrsize() int32
}

type unknownFormat struct {
}

func (u unknownFormat) version() (_r0 int32) { return 0 }

func (u unknownFormat) dwarf64() (_r0 bool, _r1 bool) { return false, false }

func (u unknownFormat) addrsize() (_r0 int32) { return 0 }

func makeBuf(d *Data, df dataFormat, name []byte, off Offset, data []byte) (_r0 buf) {
	return buf{d, d.order, df, name, off, data, nil}
}

func (b *buf) uint8() (_r0 uint8) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*buf).uint8 called on nil"))
	}
	if int32(len(b.data)) < 1 {
		b.error(moxierun.Lit("underflow"))
		return 0
	}
	val := b.data[0]
	_ = val
	b.data = moxierun.Reslice(b.data, int32(1), int32(len(b.data)))
	b.off++
	return val
}

func (b *buf) bytes(n int32) (_r0 []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*buf).bytes called on nil"))
	}
	if n < 0 || int32(len(b.data)) < n {
		b.error(moxierun.Lit("underflow"))
		return nil
	}
	data := moxierun.Reslice(b.data, int32(0), int32(n))
	_ = data
	b.data = moxierun.Reslice(b.data, int32(n), int32(len(b.data)))
	b.off += Offset(n)
	return []byte(data)
}

func (b *buf) skip(n int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*buf).skip called on nil"))
	}
	b.bytes(n)
}

func (b *buf) string() (_r0 []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*buf).string called on nil"))
	}
	i := bytes.IndexByte(b.data, 0)
	_ = i
	if i < 0 {
		b.error(moxierun.Lit("underflow"))
		return moxierun.Lit("")
	}
	s := []byte(moxierun.Reslice(b.data, int32(0), int32(i)))
	_ = s
	b.data = moxierun.Reslice(b.data, int32(i+1), int32(len(b.data)))
	b.off += Offset(i + 1)
	return []byte(s)
}

func (b *buf) uint16() (_r0 uint16) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*buf).uint16 called on nil"))
	}
	a := b.bytes(2)
	_ = a
	if moxierun.BytesEqual(a, nil) {
		return 0
	}
	return b.order.Uint16(a)
}

func (b *buf) uint24() (_r0 uint32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*buf).uint24 called on nil"))
	}
	a := b.bytes(3)
	_ = a
	if moxierun.BytesEqual(a, nil) {
		return 0
	}
	if b.dwarf.bigEndian {
		return uint32(a[2]) | uint32(a[1])<<8 | uint32(a[0])<<16
	} else {
		return uint32(a[0]) | uint32(a[1])<<8 | uint32(a[2])<<16
	}
	panic("moxie: unreachable")
}

func (b *buf) uint32() (_r0 uint32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*buf).uint32 called on nil"))
	}
	a := b.bytes(4)
	_ = a
	if moxierun.BytesEqual(a, nil) {
		return 0
	}
	return b.order.Uint32(a)
}

func (b *buf) uint64() (_r0 uint64) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*buf).uint64 called on nil"))
	}
	a := b.bytes(8)
	_ = a
	if moxierun.BytesEqual(a, nil) {
		return 0
	}
	return b.order.Uint64(a)
}

func (b *buf) varint() (c uint64, bits uint32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*buf).varint called on nil"))
	}

	var bt byte
	_ = bt
	for i := int32(0); i < int32(len(b.data)); i++ {
		bt = b.data[i]
		c |= uint64(bt&0x7F) << bits
		bits += 7
		if bt&0x80 == 0 {
			b.off += Offset(i + 1)
			b.data = moxierun.Reslice(b.data, int32(i+1), int32(len(b.data)))
			return c, bits
		}
	}
	return 0, 0
}

func (b *buf) uintVar() (_r0 uint64) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*buf).uintVar called on nil"))
	}
	x, _ := b.varint()
	_ = x
	return x
}

func (b *buf) int32() (_r0 int64) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*buf).int32 called on nil"))
	}
	ux, bits := b.varint()
	_ = ux
	_ = bits
	x := int64(ux)
	_ = x
	if x&(1<<(bits-1)) != 0 {
		x |= -1 << bits
	}
	return x
}

func (b *buf) addr() (_r0 uint64) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*buf).addr called on nil"))
	}
	switch b.format.addrsize() {
	case 1:
		return uint64(b.uint8())
	case 2:
		return uint64(b.uint16())
	case 4:
		return uint64(b.uint32())
	case 8:
		return b.uint64()
	}
	b.error(moxierun.Lit("unknown address size"))
	return 0
}

func (b *buf) unitLength() (length Offset, dwarf64 bool) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*buf).unitLength called on nil"))
	}
	length = Offset(b.uint32())
	if length == 0xffffffff {
		dwarf64 = true
		length = Offset(b.uint64())
	} else if length >= 0xfffffff0 {
		b.error(moxierun.Lit("unit length has reserved value"))
	}
	return length, dwarf64
}

func (b *buf) error(s []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*buf).error called on nil"))
	}
	if b.err == nil {
		b.data = nil
		b.err = &DecodeError{b.name, b.off, s}
	}
}

type DecodeError struct {
	Name   []byte
	Offset Offset
	Err    []byte
}

func (e DecodeError) Error() (_r0 string) {
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("decoding dwarf section "), []byte(e.Name), moxierun.Lit(" at offset 0x"), []byte(strconv.FormatInt(int64(e.Offset), 16)), moxierun.Lit(": "), []byte(e.Err)}))
}

func (e DecodeError) String() (_r0 string) { return string(e.Error()) }

//mxtogo:generated stringer
func (v buf) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v unknownFormat) String() string {
	return string(moxierun.Render(v))
}

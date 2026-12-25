// Package binary is the Moxie encoding/binary surface. Moxie's byte order is a
// function returning a singleton, and its At forms read at an offset.
package binary

import gobin "encoding/binary"

type ByteOrder interface {
	Uint16([]byte) uint16
	Uint32([]byte) uint32
	Uint64([]byte) uint64
	Uint16At([]byte, int32) uint16
	Uint32At([]byte, int32) uint32
	Uint64At([]byte, int32) uint64
	PutUint16([]byte, uint16)
	PutUint32([]byte, uint32)
	PutUint64([]byte, uint64)
	PutUint16At([]byte, int32, uint16)
	PutUint32At([]byte, int32, uint32)
	PutUint64At([]byte, int32, uint64)
	String() string
}

type littleEndian struct{}

func LittleEndian() *littleEndian { return le }

var le = &littleEndian{}

func (*littleEndian) Uint16(b []byte) uint16 { return gobin.LittleEndian.Uint16(b) }
func (*littleEndian) Uint32(b []byte) uint32 { return gobin.LittleEndian.Uint32(b) }
func (*littleEndian) Uint64(b []byte) uint64 { return gobin.LittleEndian.Uint64(b) }
func (*littleEndian) Uint16At(b []byte, off int32) uint16 {
	return gobin.LittleEndian.Uint16(b[off:])
}
func (*littleEndian) Uint32At(b []byte, off int32) uint32 {
	return gobin.LittleEndian.Uint32(b[off:])
}
func (*littleEndian) Uint64At(b []byte, off int32) uint64 {
	return gobin.LittleEndian.Uint64(b[off:])
}
func (*littleEndian) PutUint16(b []byte, v uint16) { gobin.LittleEndian.PutUint16(b, v) }
func (*littleEndian) PutUint32(b []byte, v uint32) { gobin.LittleEndian.PutUint32(b, v) }
func (*littleEndian) PutUint64(b []byte, v uint64) { gobin.LittleEndian.PutUint64(b, v) }
func (*littleEndian) PutUint16At(b []byte, off int32, v uint16) {
	gobin.LittleEndian.PutUint16(b[off:], v)
}
func (*littleEndian) PutUint32At(b []byte, off int32, v uint32) {
	gobin.LittleEndian.PutUint32(b[off:], v)
}
func (*littleEndian) PutUint64At(b []byte, off int32, v uint64) {
	gobin.LittleEndian.PutUint64(b[off:], v)
}
func (*littleEndian) String() string { return "LittleEndian" }

type bigEndian struct{}

func BigEndian() *bigEndian { return be }

var be = &bigEndian{}

func (*bigEndian) Uint16(b []byte) uint16 { return gobin.BigEndian.Uint16(b) }
func (*bigEndian) Uint32(b []byte) uint32 { return gobin.BigEndian.Uint32(b) }
func (*bigEndian) Uint64(b []byte) uint64 { return gobin.BigEndian.Uint64(b) }
func (*bigEndian) Uint16At(b []byte, off int32) uint16 {
	return gobin.BigEndian.Uint16(b[off:])
}
func (*bigEndian) Uint32At(b []byte, off int32) uint32 {
	return gobin.BigEndian.Uint32(b[off:])
}
func (*bigEndian) Uint64At(b []byte, off int32) uint64 {
	return gobin.BigEndian.Uint64(b[off:])
}
func (*bigEndian) PutUint16(b []byte, v uint16) { gobin.BigEndian.PutUint16(b, v) }
func (*bigEndian) PutUint32(b []byte, v uint32) { gobin.BigEndian.PutUint32(b, v) }
func (*bigEndian) PutUint64(b []byte, v uint64) { gobin.BigEndian.PutUint64(b, v) }
func (*bigEndian) PutUint16At(b []byte, off int32, v uint16) {
	gobin.BigEndian.PutUint16(b[off:], v)
}
func (*bigEndian) PutUint32At(b []byte, off int32, v uint32) {
	gobin.BigEndian.PutUint32(b[off:], v)
}
func (*bigEndian) PutUint64At(b []byte, off int32, v uint64) {
	gobin.BigEndian.PutUint64(b[off:], v)
}
func (*bigEndian) String() string { return "BigEndian" }

func NativeEndian() ByteOrder { return LittleEndian() }

func Uint16(b []byte) uint16       { return gobin.LittleEndian.Uint16(b) }
func Uint32(b []byte) uint32       { return gobin.LittleEndian.Uint32(b) }
func Uint64(b []byte) uint64       { return gobin.LittleEndian.Uint64(b) }
func PutUint16(b []byte, v uint16) { gobin.LittleEndian.PutUint16(b, v) }
func PutUint32(b []byte, v uint32) { gobin.LittleEndian.PutUint32(b, v) }
func PutUint64(b []byte, v uint64) { gobin.LittleEndian.PutUint64(b, v) }

func PutVarint(buf []byte, x int64) int32 { return int32(gobin.PutVarint(buf, x)) }

func Varint(buf []byte) (int64, int32) {
	v, n := gobin.Varint(buf)
	return v, int32(n)
}

func PutUvarint(buf []byte, x uint64) int32 { return int32(gobin.PutUvarint(buf, x)) }

func Uvarint(buf []byte) (uint64, int32) {
	v, n := gobin.Uvarint(buf)
	return v, int32(n)
}

const MaxVarintLen16 = 3
const MaxVarintLen32 = 5
const MaxVarintLen64 = 10

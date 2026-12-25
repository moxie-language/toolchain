package binary

import "moxieout/moxierun"

func LittleEndian() (out *littleEndian) { return &littleEndian{} }

type littleEndian struct {
}

func (*littleEndian) Uint16(b []byte) (out uint16) {
	return uint16(b[0]) | uint16(b[1])<<8
}

func (*littleEndian) PutUint16(b []byte, v uint16) {
	b[0] = byte(v)
	b[1] = byte(v >> 8)
}

func (*littleEndian) AppendUint16(b []byte, v uint16) (out []byte) {
	return []byte(moxierun.Push(b, byte(v), byte(v>>8)))
}

func (*littleEndian) Uint32(b []byte) (out uint32) {
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

func (*littleEndian) Uint64(b []byte) (out uint64) {
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 | uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
}
//mxtogo:generated stringer
func (v littleEndian) String() string {
	return string(moxierun.Render(v))
}

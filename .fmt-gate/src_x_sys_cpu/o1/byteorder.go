package cpu

import (
	"moxieout/moxierun"
	"moxieout/runtime"
)

type byteOrder interface {
	Uint32([]byte) uint32
	Uint64([]byte) uint64
}

type littleEndian struct {
}

type bigEndian struct {
}

func (x littleEndian) Uint32(b []byte) (out uint32) {
	_ = b[3]
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

func (x littleEndian) Uint64(b []byte) (out uint64) {
	_ = b[7]
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 | uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
}

func (x bigEndian) Uint32(b []byte) (out uint32) {
	_ = b[3]
	return uint32(b[3]) | uint32(b[2])<<8 | uint32(b[1])<<16 | uint32(b[0])<<24
}

func (x bigEndian) Uint64(b []byte) (out uint64) {
	_ = b[7]
	return uint64(b[7]) | uint64(b[6])<<8 | uint64(b[5])<<16 | uint64(b[4])<<24 | uint64(b[3])<<32 | uint64(b[2])<<40 | uint64(b[1])<<48 | uint64(b[0])<<56
}

func hostByteOrder() (out byteOrder) {
	switch {
	case moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("386")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("amd64")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("amd64p32")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("alpha")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("arm")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("arm64")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("loong64")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("mipsle")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("mips64le")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("mips64p32le")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("nios2")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("ppc64le")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("riscv")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("riscv64")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("sh")):
		return func() byteOrder {
			__moxie_iface_tmp := littleEndian{}
			return &__moxie_iface_tmp
		}()
	case moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("armbe")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("arm64be")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("m68k")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("mips")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("mips64")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("mips64p32")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("ppc")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("ppc64")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("s390")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("s390x")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("shbe")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("sparc")), moxierun.BytesEqual(runtime.GOARCH, moxierun.Lit("sparc64")):
		return func() byteOrder {
			__moxie_iface_tmp := bigEndian{}
			return &__moxie_iface_tmp
		}()
	}
	moxierun.Fatal(moxierun.Lit("unknown architecture"))
	panic("moxie: unreachable")
}

//mxtogo:generated stringer
func (v littleEndian) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v bigEndian) String() string {
	return string(moxierun.Render(v))
}

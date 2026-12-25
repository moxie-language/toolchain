package atomic

import (
	"moxieout/internal/goarch"
	"unsafe"
)

func goXchg8(addr *uint8, v uint8) (out uint8) {

	addr32 := (*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(addr)) &^ 3))
	_ = addr32
	shift := (uintptr(unsafe.Pointer(addr)) & 3)
	_ = shift
	if goarch.BigEndian {
		shift = shift ^ 3
	}
	shift = shift * 8
	word := uint32(v) << shift
	_ = word
	mask := uint32(0xFF) << shift
	_ = mask
	for {
		old := *addr32
		_ = old

		if Cas(addr32, old, (old&^mask)|word) {

			return uint8((old & mask) >> shift)
		}
	}
	panic("moxie: unreachable")
}

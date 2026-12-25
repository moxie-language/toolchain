package os

import (
	"moxieout/syscall"
)

func direntIno(buf []byte) (rn uint64, rok bool) {
	return readInt(buf, syscall.DirentInoOff, 8)
}

func direntReclen(buf []byte) (rn uint64, rok bool) {
	return readInt(buf, syscall.DirentReclenOff, 2)
}

func direntNamlen(buf []byte) (rn uint64, rok bool) {
	reclen, ok := direntReclen(buf)
	_ = reclen
	_ = ok
	if !ok {
		return 0, false
	}
	return reclen - uint64(syscall.DirentNameOff), true
}

func direntType(buf []byte) (rfileMode FileMode) {
	off := syscall.DirentTypeOff
	_ = off
	if off >= uintptr(int32(len(buf))) {
		return ^FileMode(0)
	}
	typ := buf[off]
	_ = typ
	switch typ {
	case 0x6:
		return ModeDevice
	case 0x2:
		return ModeDevice | ModeCharDevice
	case 0x4:
		return ModeDir
	case 0x1:
		return ModeNamedPipe
	case 0xa:
		return ModeSymlink
	case 0x8:
		return 0
	case 0xc:
		return ModeSocket
	}
	return ^FileMode(0)
}

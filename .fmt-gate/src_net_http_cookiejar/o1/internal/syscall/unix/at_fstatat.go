package unix

import (
	"moxieout/syscall"
	"unsafe"
)

func Fstatat(dirfd int32, path []byte, stat *syscall.Stat_t, flags int32) (rerr error) {
	var p *byte
	_ = p
	_ = p
	pb, err := syscall.ByteSliceFromString([]byte(path))
	_ = pb
	_ = err
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall6(fstatatTrap, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(pb))), uintptr(unsafe.Pointer(stat)), uintptr(flags), 0, 0)
	_ = errno
	if errno != 0 {
		return func() error {
			__moxie_iface := errno
			return &__moxie_iface
		}()
	}
	return nil
}

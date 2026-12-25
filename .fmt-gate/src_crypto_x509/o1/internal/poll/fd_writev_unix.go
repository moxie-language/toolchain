package poll

import (
	"moxieout/syscall"
	"unsafe"
)

func writev(fd int32, iovecs []syscall.Iovec) (rn uintptr, rerr error) {
	var (
		r uintptr
		e syscall.Errno
	)
	_ = r
	_ = e

	for {
		r, _, e = syscall.Syscall(syscall.SYS_WRITEV, uintptr(fd), uintptr(unsafe.Pointer(&iovecs[0])), uintptr(int32(len(iovecs))))
		if e != syscall.EINTR {
			break
		}
	}
	if e != 0 {
		return r, func() error {
			__moxie_iface := e
			return &__moxie_iface
		}()
	}
	return r, nil
}

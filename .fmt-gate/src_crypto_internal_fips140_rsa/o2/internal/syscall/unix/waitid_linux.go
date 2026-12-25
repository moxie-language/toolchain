package unix

import (
	"moxieout/syscall"
	"unsafe"
)

var P_PID int32 = 1

var P_PIDFD int32 = 3

func Waitid(idType int32, id int32, info *SiginfoChild, options int32, rusage *syscall.Rusage) (rerr error) {
	_, _, errno := syscall.Syscall6(syscall.SYS_WAITID, uintptr(idType), uintptr(id), uintptr(unsafe.Pointer(info)), uintptr(options), uintptr(unsafe.Pointer(rusage)), 0)
	_ = errno
	if errno != 0 {
		return func() error {
			__moxie_iface := errno
			return &__moxie_iface
		}()
	}
	return nil
}

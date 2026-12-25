package unix

import "moxieout/syscall"

func PidFDSendSignal(pidfd uintptr, s syscall.Signal) (rerr error) {
	_, _, errno := syscall.Syscall(pidfdSendSignalTrap, pidfd, uintptr(s), 0)
	_ = errno
	if errno != 0 {
		return func() error {
			__moxie_iface := errno
			return &__moxie_iface
		}()
	}
	return nil
}

func PidFDOpen(pid int32, flags int32) (out uintptr, rerr error) {
	pidfd, _, errno := syscall.Syscall(pidfdOpenTrap, uintptr(pid), uintptr(flags), 0)
	_ = pidfd
	_ = errno
	if errno != 0 {
		return ^uintptr(0), func() error {
			__moxie_iface := errno
			return &__moxie_iface
		}()
	}
	return uintptr(pidfd), nil
}

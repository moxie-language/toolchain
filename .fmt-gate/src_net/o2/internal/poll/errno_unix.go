package poll

import "moxieout/syscall"

func errnoErr(e syscall.Errno) (rerr error) {
	switch e {
	case 0:
		return nil
	case syscall.EAGAIN:
		return func() error {
			__moxie_iface := syscall.EAGAIN
			return &__moxie_iface
		}()
	case syscall.EINVAL:
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	case syscall.ENOENT:
		return func() error {
			__moxie_iface := syscall.ENOENT
			return &__moxie_iface
		}()
	}
	return func() error {
		__moxie_iface := e
		return &__moxie_iface
	}()
}

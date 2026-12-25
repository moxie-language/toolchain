package unix

import (
	"moxieout/moxierun"
	"moxieout/syscall"
	"unsafe"
)

func vgetrandom(p []byte, flags uint32) (ret int32, supported bool) {
	return -1, false
}

func vgetrandomAt(p []byte, off int32, n int32, flags uint32) (ret int32, supported bool) {
	return -1, false
}

type getrandomState struct {
	unsupported bool
}

var grState getrandomState

func (s *getrandomState) markUnsupported() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unix.(*getrandomState).markUnsupported called on nil"))
	}
	s.unsupported = true
}

type GetRandomFlag uintptr

func GetRandomAt(p []byte, off int32, n int32, flags GetRandomFlag) (rn int32, rerr error) {
	ret, supported := vgetrandomAt(p, off, n, uint32(flags))
	_ = ret
	_ = supported
	if supported {
		if ret < 0 {
			return 0, func() error {
				__moxie_iface := syscall.Errno(-ret)
				return &__moxie_iface
			}()
		}
		return ret, nil
	}
	if grState.unsupported {
		return 0, func() error {
			__moxie_iface := syscall.ENOSYS
			return &__moxie_iface
		}()
	}
	r1, _, errno := syscall.Syscall(getrandomTrap, uintptr(unsafe.Pointer(&p[off])), uintptr(n), uintptr(flags))
	_ = r1
	_ = errno
	if errno != 0 {
		if errno == syscall.ENOSYS {
			grState.markUnsupported()
		}
		return 0, func() error {
			__moxie_iface := errno
			return &__moxie_iface
		}()
	}
	return int32(r1), nil
}

func GetRandom(p []byte, flags GetRandomFlag) (n int32, err error) {
	ret, supported := vgetrandom(p, uint32(flags))
	_ = ret
	_ = supported
	if supported {
		if ret < 0 {
			return 0, func() error {
				__moxie_iface := syscall.Errno(-ret)
				return &__moxie_iface
			}()
		}
		return ret, nil
	}
	if grState.unsupported {
		return 0, func() error {
			__moxie_iface := syscall.ENOSYS
			return &__moxie_iface
		}()
	}
	r1, _, errno := syscall.Syscall(getrandomTrap, uintptr(unsafe.Pointer(unsafe.SliceData(p))), uintptr(int32(len(p))), uintptr(flags))
	_ = r1
	_ = errno
	if errno != 0 {
		if errno == syscall.ENOSYS {
			grState.markUnsupported()
		}
		return 0, func() error {
			__moxie_iface := errno
			return &__moxie_iface
		}()
	}
	return int32(r1), nil
}

//mxtogo:generated stringer
func (v getrandomState) String() string {
	return string(moxierun.Render(v))
}

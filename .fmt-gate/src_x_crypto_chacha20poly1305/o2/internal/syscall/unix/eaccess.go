package unix

import (
	"moxieout/moxierun"
	"moxieout/runtime"
	"moxieout/syscall"
)

func Eaccess(path []byte, mode uint32) (rerr error) {
	if moxierun.BytesEqual(runtime.GOOS, moxierun.Lit("android")) {

		return func() error {
			__moxie_iface := syscall.ENOSYS
			return &__moxie_iface
		}()
	}
	return faccessat(AT_FDCWD, []byte(path), mode, AT_EACCESS)
}

package unix

import "moxieout/syscall"

func faccessat(dirfd int32, path []byte, mode uint32, flags int32) (rerr error) {
	return syscall.Faccessat(dirfd, []byte(path), mode, flags)
}

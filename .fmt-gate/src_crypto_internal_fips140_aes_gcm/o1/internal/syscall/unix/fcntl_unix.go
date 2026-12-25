package unix

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

func fcntl(fd int32, cmd int32, arg int32) (val int32, errno int32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname fcntl is not implemented"))
	panic("moxie: unreachable")
}

func Fcntl(fd int32, cmd int32, arg int32) (out int32, rerr error) {
	val, errno := fcntl(int32(fd), int32(cmd), int32(arg))
	_ = val
	_ = errno
	if val == -1 {
		return int32(val), func() error {
			__moxie_iface := syscall.Errno(errno)
			return &__moxie_iface
		}()
	}
	return int32(val), nil
}

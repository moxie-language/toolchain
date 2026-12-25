package unix

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

func Utimensat(dirfd int32, path []byte, times *syscall.Timespec, flag int32) (rerr error) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Utimensat is not implemented"))
	panic("moxie: unreachable")
}

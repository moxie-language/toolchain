package syscall

import "moxieout/moxierun"

var faketime = false

func faketimeWrite(fd int32, p []byte) (rn int32) {
	moxierun.Fatal(moxierun.Lit("not implemented"))
	panic("moxie: unreachable")
}

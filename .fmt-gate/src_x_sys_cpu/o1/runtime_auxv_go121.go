package cpu

import "moxieout/moxierun"

func runtime_getAuxv() (out []uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtime_getAuxv is not implemented"))
	panic("moxie: unreachable")
}

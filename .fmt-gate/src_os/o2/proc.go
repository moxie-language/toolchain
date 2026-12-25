package os

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

var Args [][]byte

func runtime_args() (rss [][]byte) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtime_args is not implemented"))
	panic("moxie: unreachable")
}

func init() {
	Args = runtime_args()
	initStdio()

	initFS()
}

func Exit(code int32) { syscall.Exit(code) }

func Getuid() (rn int32) { return syscall.Getuid() }

func Geteuid() (rn int32) { return syscall.Geteuid() }

func Getgid() (rn int32) { return syscall.Getgid() }

func Getegid() (rn int32) { return syscall.Getegid() }

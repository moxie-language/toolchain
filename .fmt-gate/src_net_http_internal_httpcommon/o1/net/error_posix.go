package net

import (
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/syscall"
)

func wrapSyscallError(name []byte, err error) (rerr error) {
	if _, ok := moxierun.AssertOK[syscall.Errno](err); ok {
		err = os.NewSyscallError(name, err)
	}
	return err
}

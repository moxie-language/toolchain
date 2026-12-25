package net

import (
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/syscall"
)

func sysSocket(family int32, sotype int32, proto int32) (rn int32, rerr error) {
	s, err := syscall.Socket(family, sotype|syscall.SOCK_NONBLOCK|syscall.SOCK_CLOEXEC, proto)
	_ = s
	_ = err
	if err != nil {
		return -1, os.NewSyscallError(moxierun.Lit("socket"), err)
	}
	return s, nil
}

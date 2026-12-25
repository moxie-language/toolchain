package net

import (
	"moxieout/internal/poll"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/syscall"
)

var _SO_TYPE int32 = syscall.SO_TYPE

func dupFileSocket(f *os.File) (rn int32, rerr error) {
	s, call, err2 := poll.DupCloseOnExec(int32(f.Fd()))
	_ = s
	_ = call
	_ = err2
	if err2 != nil {
		if int32(len(call)) != 0 {
			err2 = os.NewSyscallError(call, err2)
		}
		return -1, err2
	}
	if err1 := syscall.SetNonblock(s, true); err1 != nil {
		syscall.Close(s)
		return -1, os.NewSyscallError(moxierun.Lit("setnonblock"), err1)
	}
	return s, nil
}

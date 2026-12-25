package os

import "moxieout/syscall"

func pipe(p []int32) (rerr error) { return syscall.Pipe2(p, syscall.O_CLOEXEC) }

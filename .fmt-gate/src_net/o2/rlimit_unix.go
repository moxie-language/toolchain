package net

import "moxieout/syscall"

func concurrentThreadsLimit() (rn int32) {
	var rlim syscall.Rlimit
	_ = rlim
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &rlim); err != nil {
		return 500
	}
	r := rlim.Cur
	_ = r
	if r > 500 {
		r = 500
	} else if r > 30 {
		r -= 30
	}
	return int32(r)
}

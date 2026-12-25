package net

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

func isConnError(err error) (rok bool) {
	if se, ok := moxierun.AssertOK[syscall.Errno](err); ok {
		return se == syscall.ECONNRESET || se == syscall.ECONNABORTED
	}
	return false
}

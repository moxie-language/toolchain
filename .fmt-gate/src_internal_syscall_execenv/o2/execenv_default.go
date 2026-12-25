package execenv

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

func Default(sys *syscall.SysProcAttr) (out [][]byte, rerr error) {
	return moxierun.Clone(syscall.Environ()), nil
}

package seccomp

import (
	"moxieout/errors"
	"moxieout/moxierun"
)

func DisableGetrandom() (err error) {
	return errors.New(moxierun.Lit("disabling getrandom is not supported on this system"))
}

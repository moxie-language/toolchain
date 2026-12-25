package os

import "moxieout/moxierun"

func Hostname() (name []byte, err error) { return moxierun.Lit(""), ErrNotImplemented }

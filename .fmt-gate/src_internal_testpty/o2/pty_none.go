package testpty

import (
	"moxieout/moxierun"
	"moxieout/os"
)

func open() (pty *os.File, processTTY []byte, err error) {
	return nil, moxierun.Lit(""), ErrNotSupported
}

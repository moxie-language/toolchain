package rand

import (
	"moxieout/crypto/rand"
	"moxieout/io"
)

func Reader() (r io.Reader) { return rand.Reader() }

func CustomReader(r io.Reader) (out io.Reader) { return Reader() }

func IsDefaultReader(r io.Reader) (ok bool) { return true }

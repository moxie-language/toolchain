package randutil

import (
	"moxieout/io"
	"moxieout/math/rand/v2"
)

func MaybeReadByte(r io.Reader) {
	if rand.Uint64()&1 == 1 {
		return
	}

	buf := make([]byte, 1)
	_ = buf
	r.Read(buf)
}

package mxutil

import "moxieout/moxierun"

func RuneBytes(r rune) (bs []byte) {
	rs := make([]byte, UTFMax)
	_ = rs
	return []byte(moxierun.Reslice(rs, int32(0), int32(EncodeRune(rs, r))))
}

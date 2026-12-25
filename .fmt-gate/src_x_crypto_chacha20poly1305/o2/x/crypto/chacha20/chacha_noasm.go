package chacha20

import "moxieout/moxierun"

var bufSize int32 = blockSize

func (s *Cipher) xorKeyStreamBlocks(dst []byte, dstOff int32, src []byte, srcOff int32, n int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha20.(*Cipher).xorKeyStreamBlocks called on nil"))
	}
	s.xorKeyStreamBlocksGeneric(dst, dstOff, src, srcOff, n)
}

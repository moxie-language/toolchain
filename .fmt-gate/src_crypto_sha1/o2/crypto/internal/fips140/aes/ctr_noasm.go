package aes

func ctrBlocks1(b *Block, dst []byte, dstOff int32, n int32, src []byte, srcOff int32, ivlo uint64, ivhi uint64) {
	ctrBlocks(b, dst, dstOff, n, src, srcOff, ivlo, ivhi)
}

func ctrBlocks2(b *Block, dst []byte, dstOff int32, n int32, src []byte, srcOff int32, ivlo uint64, ivhi uint64) {
	ctrBlocks(b, dst, dstOff, n, src, srcOff, ivlo, ivhi)
}

func ctrBlocks4(b *Block, dst []byte, dstOff int32, n int32, src []byte, srcOff int32, ivlo uint64, ivhi uint64) {
	ctrBlocks(b, dst, dstOff, n, src, srcOff, ivlo, ivhi)
}

func ctrBlocks8(b *Block, dst []byte, dstOff int32, n int32, src []byte, srcOff int32, ivlo uint64, ivhi uint64) {
	ctrBlocks(b, dst, dstOff, n, src, srcOff, ivlo, ivhi)
}

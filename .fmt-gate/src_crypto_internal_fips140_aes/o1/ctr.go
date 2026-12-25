package aes

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/alias"
	"moxieout/crypto/internal/fips140/subtle"
	"moxieout/crypto/internal/fips140deps/byteorder"
	"moxieout/math/bits"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type CTR struct {
	b      Block
	ivlo   uint64
	ivhi   uint64
	offset uint64
}

func NewCTR(b *Block, iv []byte) (ret0 *CTR) {

	c := newCTR(b, iv)
	_ = c
	return &c
}

func newCTR(b *Block, iv []byte) (ret0 CTR) {
	if int32(len(iv)) != BlockSize {
		moxierun.Fatal(moxierun.Lit("bad IV length"))
	}
	return CTR{b: *b, ivlo: byteorder.BEUint64(moxierun.Reslice(iv, int32(8), int32(16))), ivhi: byteorder.BEUint64(moxierun.Reslice(iv, int32(0), int32(8))), offset: 0}
}

func (c *CTR) XORKeyStream(dst []byte, src []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: aes.(*CTR).XORKeyStream called on nil"))
	}
	c.XORKeyStreamAt(dst, src, c.offset)
	var carry uint64
	_ = carry
	c.offset, carry = bits.Add64(c.offset, uint64(int32(len(src))), 0)
	if carry != 0 {
		moxierun.Fatal(moxierun.Lit("crypto/aes: counter overflow"))
	}
}

func RoundToBlock(c *CTR) {
	if remainder := c.offset % uint64(BlockSize); remainder != 0 {
		var carry uint64
		_ = carry
		c.offset, carry = bits.Add64(c.offset, uint64(BlockSize)-remainder, 0)
		if carry != 0 {
			moxierun.Fatal(moxierun.Lit("crypto/aes: counter overflow"))
		}
	}
}

func (c *CTR) XORKeyStreamAt(dst []byte, src []byte, offset uint64) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: aes.(*CTR).XORKeyStreamAt called on nil"))
	}
	if int32(len(dst)) < int32(len(src)) {
		moxierun.Fatal(moxierun.Lit("crypto/aes: len(dst) < len(src)"))
	}
	if alias.InexactOverlapLen(dst, int32(len(src)), src, int32(len(src))) {
		moxierun.Fatal(moxierun.Lit("crypto/aes: invalid buffer overlap"))
	}
	fips140.RecordApproved()
	ivlo, ivhi := add128(c.ivlo, c.ivhi, offset/uint64(BlockSize))
	_ = ivlo
	_ = ivhi
	pos := int32(0)
	_ = pos
	if blockOffset := offset % uint64(BlockSize); blockOffset != 0 {

		in := make([]byte, BlockSize)
		_ = in
		out := make([]byte, BlockSize)
		_ = out
		mxutil.CopyAt(in, int32(blockOffset), src)
		ctrBlocks1(&c.b, out, 0, BlockSize, in, 0, ivlo, ivhi)
		n := int32(BlockSize) - int32(blockOffset)
		_ = n
		if n > int32(int32(len(src))) {
			n = int32(int32(len(src)))
		}
		bo := int32(blockOffset)
		_ = bo
		for i := int32(0); i < n; i++ {
			dst[i] = out[bo+i]
		}
		pos = n
		ivlo, ivhi = add128(ivlo, ivhi, 1)
	}

	for int32(len(src))-pos >= 8*BlockSize {
		ctrBlocks8(&c.b, dst, pos, 8*BlockSize, src, pos, ivlo, ivhi)
		pos += 8 * BlockSize
		ivlo, ivhi = add128(ivlo, ivhi, 8)
	}

	if int32(len(src))-pos >= 4*BlockSize {
		ctrBlocks4(&c.b, dst, pos, 4*BlockSize, src, pos, ivlo, ivhi)
		pos += 4 * BlockSize
		ivlo, ivhi = add128(ivlo, ivhi, 4)
	}
	if int32(len(src))-pos >= 2*BlockSize {
		ctrBlocks2(&c.b, dst, pos, 2*BlockSize, src, pos, ivlo, ivhi)
		pos += 2 * BlockSize
		ivlo, ivhi = add128(ivlo, ivhi, 2)
	}
	if int32(len(src))-pos >= 1*BlockSize {
		ctrBlocks1(&c.b, dst, pos, 1*BlockSize, src, pos, ivlo, ivhi)
		pos += 1 * BlockSize
		ivlo, ivhi = add128(ivlo, ivhi, 1)
	}
	if int32(len(src))-pos != 0 {

		in := make([]byte, BlockSize)
		_ = in
		out := make([]byte, BlockSize)
		_ = out
		n := int32(int32(len(src))) - pos
		_ = n
		for i := int32(0); i < n; i++ {
			in[i] = src[pos+i]
		}
		ctrBlocks1(&c.b, out, 0, BlockSize, in, 0, ivlo, ivhi)
		for i := int32(0); i < n; i++ {
			dst[pos+i] = out[i]
		}
	}
}

func ctrBlocks(b *Block, dst []byte, dstOff int32, n int32, src []byte, srcOff int32, ivlo uint64, ivhi uint64) {
	buf := make([]byte, n, 8*BlockSize)
	_ = buf
	ct := make([]byte, BlockSize)
	_ = ct
	for i := int32(0); i < int32(len(buf)); i += BlockSize {
		byteorder.BEPutUint64At(ct, 0, ivhi)
		byteorder.BEPutUint64At(ct, 8, ivlo)
		ivlo, ivhi = add128(ivlo, ivhi, 1)
		encryptBlock(b, ct, ct)
		for j := int32(0); j < BlockSize; j++ {
			buf[i+j] = ct[j]
		}
	}

	subtle.XORBytesAt(buf, 0, src, srcOff, buf, 0, n)
	ctrCopyOffset(dst, dstOff, buf)
}

func ctrCopyOffset(dst []byte, off int32, src []byte) {
	for i := int32(0); i < int32(len(src)); i++ {
		dst[off+i] = src[i]
	}
}

func add128(lo uint64, hi uint64, x uint64) (ret0 uint64, ret1 uint64) {
	lo, c := bits.Add64(lo, x, 0)
	_ = lo
	_ = c
	hi, _ = bits.Add64(hi, 0, c)
	return lo, hi
}

//mxtogo:generated stringer
func (v CTR) String() string {
	return string(moxierun.Render(v))
}

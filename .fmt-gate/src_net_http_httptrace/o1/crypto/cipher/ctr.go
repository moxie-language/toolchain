package cipher

import (
	"moxieout/bytes"
	"moxieout/crypto/internal/fips140/aes"
	"moxieout/crypto/internal/fips140/alias"
	"moxieout/crypto/internal/fips140only"
	"moxieout/crypto/subtle"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type ctr struct {
	b       Block
	ctr     []byte
	out     []byte
	outUsed int32
}

var streamBufferSize int32 = 512

type ctrAble interface {
	NewCTR(iv []byte) Stream
}

func NewCTR(block Block, iv []byte) (s Stream) {
	if ab, ok := block.(*aes.Block); ok {
		return &aesCtrWrapper{aes.NewCTR(ab, iv)}
	}
	if fips140only.Enabled {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: use of CTR with non-AES ciphers is not allowed in FIPS 140-only mode"))
	}
	if ca, ok := block.(ctrAble); ok {
		return ca.NewCTR(iv)
	}
	if int32(len(iv)) != block.BlockSize() {
		moxierun.Fatal(moxierun.Lit("cipher.NewCTR: IV length must equal block size"))
	}
	var bufSize int32 = streamBufferSize
	_ = bufSize
	if bufSize < block.BlockSize() {
		bufSize = block.BlockSize()
	}
	return &ctr{b: block, ctr: bytes.Clone(iv), out: make([]byte, 0, bufSize), outUsed: 0}
}

type aesCtrWrapper struct {
	c *aes.CTR
}

func (x *aesCtrWrapper) XORKeyStream(dst []byte, src []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*aesCtrWrapper).XORKeyStream called on nil"))
	}
	x.c.XORKeyStream(dst, src)
}

func (x *ctr) refill() {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*ctr).refill called on nil"))
	}
	var remain int32 = int32(len(x.out)) - x.outUsed
	_ = remain
	mxutil.CopyFrom(x.out, x.out, x.outUsed)

	x.out = moxierun.Resize(x.out, int32(cap(x.out)))
	bs := x.b.BlockSize()
	_ = bs
	blk := make([]byte, 16)
	_ = blk
	for remain <= int32(len(x.out))-bs {
		x.b.Encrypt(blk, x.ctr)
		for i := int32(0); i < bs; i++ {
			x.out[remain+i] = blk[i]
		}
		remain += bs

		for i := int32(int32(len(x.ctr)) - 1); i >= 0; i-- {
			x.ctr[i]++
			if x.ctr[i] != 0 {
				break
			}
		}
	}
	x.out = moxierun.Resize(x.out, remain)
	x.outUsed = 0
}

func (x *ctr) XORKeyStream(dst []byte, src []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*ctr).XORKeyStream called on nil"))
	}
	if int32(len(dst)) < int32(len(src)) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: output smaller than input"))
	}
	if alias.InexactOverlapLen(dst, int32(len(src)), src, int32(len(src))) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: invalid buffer overlap"))
	}
	if _, ok := x.b.(*aes.Block); ok {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: internal error: generic CTR used with AES"))
	}

	pos := int32(0)
	_ = pos
	var n int32
	_ = n
	for pos < int32(len(src)) {
		if x.outUsed >= int32(len(x.out))-x.b.BlockSize() {
			x.refill()
		}
		n = int32(int32(len(src))) - pos
		if avail := int32(int32(len(x.out))) - x.outUsed; n > avail {
			n = avail
		}
		subtle.XORBytesAt(dst, pos, src, pos, x.out, x.outUsed, n)
		pos += n
		x.outUsed += n
	}
}

//mxtogo:generated stringer
func (v ctr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v aesCtrWrapper) String() string {
	return string(moxierun.Render(v))
}

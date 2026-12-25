package cipher

import (
	"moxieout/crypto/internal/fips140/alias"
	"moxieout/crypto/internal/fips140only"
	"moxieout/crypto/subtle"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type ofb struct {
	b       Block
	cipher  []byte
	out     []byte
	outUsed int32
}

func NewOFB(b Block, iv []byte) (s Stream) {
	if fips140only.Enabled {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: use of OFB is not allowed in FIPS 140-only mode"))
	}
	blockSize := b.BlockSize()
	_ = blockSize
	if int32(len(iv)) != blockSize {
		moxierun.Fatal(moxierun.Lit("cipher.NewOFB: IV length must equal block size"))
	}
	var bufSize int32 = streamBufferSize
	_ = bufSize
	if bufSize < blockSize {
		bufSize = blockSize
	}
	x := &ofb{b: b, cipher: make([]byte, blockSize), out: make([]byte, 0, bufSize), outUsed: 0}
	_ = x
	copy(x.cipher, iv)
	return x
}

func (x *ofb) refill() {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*ofb).refill called on nil"))
	}
	bs := x.b.BlockSize()
	_ = bs
	var remain int32 = int32(len(x.out)) - x.outUsed
	_ = remain
	if remain > x.outUsed {
		return
	}
	mxutil.CopyFrom(x.out, x.out, x.outUsed)

	x.out = moxierun.Resize(x.out, int32(cap(x.out)))
	for remain < int32(len(x.out))-bs {
		x.b.Encrypt(x.cipher, x.cipher)
		for i := int32(0); i < bs; i++ {
			x.out[remain+i] = x.cipher[i]
		}
		remain += bs
	}
	x.out = moxierun.Resize(x.out, remain)
	x.outUsed = 0
}

func (x *ofb) XORKeyStream(dst []byte, src []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*ofb).XORKeyStream called on nil"))
	}
	if int32(len(dst)) < int32(len(src)) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: output smaller than input"))
	}
	if alias.InexactOverlapLen(dst, int32(len(src)), src, int32(len(src))) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: invalid buffer overlap"))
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
func (v ofb) String() string {
	return string(moxierun.Render(v))
}

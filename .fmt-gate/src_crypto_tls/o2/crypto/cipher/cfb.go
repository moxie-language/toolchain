package cipher

import (
	"moxieout/crypto/internal/fips140/alias"
	"moxieout/crypto/internal/fips140only"
	"moxieout/crypto/subtle"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type cfb struct {
	b       Block
	next    []byte
	out     []byte
	outUsed int32
	decrypt bool
}

func (x *cfb) XORKeyStream(dst []byte, src []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*cfb).XORKeyStream called on nil"))
	}
	if int32(len(dst)) < int32(len(src)) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: output smaller than input"))
	}
	if alias.InexactOverlap(moxierun.Reslice(dst, int32(0), int32(int32(len(src)))), src) {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: invalid buffer overlap"))
	}
	var n int32
	_ = n
	for int32(len(src)) > 0 {
		if x.outUsed == int32(len(x.out)) {
			x.b.Encrypt(x.out, x.next)
			x.outUsed = 0
		}
		if x.decrypt {

			mxutil.CopyAt(x.next, x.outUsed, src)
		}
		n = subtle.XORBytes(dst, src, moxierun.Reslice(x.out, int32(x.outUsed), int32(len(x.out))))
		if !x.decrypt {
			mxutil.CopyAt(x.next, x.outUsed, dst)
		}
		dst = moxierun.Reslice(dst, int32(n), int32(len(dst)))
		src = moxierun.Reslice(src, int32(n), int32(len(src)))
		x.outUsed += n
	}
}

func NewCFBEncrypter(block Block, iv []byte) (s Stream) {
	if fips140only.Enabled {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: use of CFB is not allowed in FIPS 140-only mode"))
	}
	return newCFB(block, iv, false)
}

func NewCFBDecrypter(block Block, iv []byte) (s Stream) {
	if fips140only.Enabled {
		moxierun.Fatal(moxierun.Lit("crypto/cipher: use of CFB is not allowed in FIPS 140-only mode"))
	}
	return newCFB(block, iv, true)
}

func newCFB(block Block, iv []byte, decrypt bool) (s Stream) {
	blockSize := block.BlockSize()
	_ = blockSize
	if int32(len(iv)) != blockSize {
		moxierun.Fatal(moxierun.Lit("cipher.newCFB: IV length must equal block size"))
	}
	x := &cfb{b: block, out: make([]byte, blockSize), next: make([]byte, blockSize), outUsed: blockSize, decrypt: decrypt}
	_ = x
	copy(x.next, iv)
	return x
}

//mxtogo:generated stringer
func (v cfb) String() string {
	return string(moxierun.Render(v))
}

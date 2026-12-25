package sha256

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140deps/byteorder"
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/moxierun"
)

var size int32 = 32

var size224 int32 = 28

var blockSize int32 = 64

var maxAsmIters int32 = 1024

var maxAsmSize int32 = blockSize * maxAsmIters

var chunk int32 = 64

var init0 uint32 = 0x6A09E667

var init1 uint32 = 0xBB67AE85

var init2 uint32 = 0x3C6EF372

var init3 uint32 = 0xA54FF53A

var init4 uint32 = 0x510E527F

var init5 uint32 = 0x9B05688C

var init6 uint32 = 0x1F83D9AB

var init7 uint32 = 0x5BE0CD19

var init0_224 uint32 = 0xC1059ED8

var init1_224 uint32 = 0x367CD507

var init2_224 uint32 = 0x3070DD17

var init3_224 uint32 = 0xF70E5939

var init4_224 uint32 = 0xFFC00B31

var init5_224 uint32 = 0x68581511

var init6_224 uint32 = 0x64F98FA7

var init7_224 uint32 = 0xBEFA4FA4

type Digest struct {
	h     []uint32
	x     []byte
	w     []uint32
	nx    int32
	len   uint64
	is224 bool
}

func newDigest(is224 bool) (d *Digest) {
	d = &Digest{h: make([]uint32, 8), x: make([]byte, chunk), w: make([]uint32, 64), is224: is224}
	d.Reset()
	return d
}

func (d *Digest) copyState() (c *Digest) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha256.(*Digest).copyState called on nil"))
	}
	c = &Digest{h: make([]uint32, 8), x: make([]byte, chunk), w: make([]uint32, 64), nx: d.nx, len: d.len, is224: d.is224}
	for i := int32(0); i < int32(len(d.h)); i++ {
		c.h[i] = d.h[i]
	}
	for i := int32(0); i < int32(len(d.x)); i++ {
		c.x[i] = d.x[i]
	}
	return c
}

var magic224 = moxierun.Lit("sha\x02")

var magic256 = moxierun.Lit("sha\x03")

var marshaledSize = 4 + 8*4 + chunk + 8

func (d *Digest) MarshalBinary() (ret0 []byte, ret1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha256.(*Digest).MarshalBinary called on nil"))
	}
	return d.AppendBinary(make([]byte, 0, marshaledSize))
}

func (d *Digest) AppendBinary(b []byte) (ret0 []byte, ret1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha256.(*Digest).AppendBinary called on nil"))
	}
	if d.is224 {
		b = moxierun.Push(b, magic224...)
	} else {
		b = moxierun.Push(b, magic256...)
	}
	b = byteorder.BEAppendUint32(b, d.h[0])
	b = byteorder.BEAppendUint32(b, d.h[1])
	b = byteorder.BEAppendUint32(b, d.h[2])
	b = byteorder.BEAppendUint32(b, d.h[3])
	b = byteorder.BEAppendUint32(b, d.h[4])
	b = byteorder.BEAppendUint32(b, d.h[5])
	b = byteorder.BEAppendUint32(b, d.h[6])
	b = byteorder.BEAppendUint32(b, d.h[7])
	b = moxierun.Push(b, moxierun.Reslice(d.x, int32(0), int32(d.nx))...)
	b = moxierun.Push(b, make([]byte, int32(len(d.x))-d.nx)...)
	b = byteorder.BEAppendUint64(b, d.len)
	return []byte(b), nil
}

func (d *Digest) UnmarshalBinary(b []byte) (ret0 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha256.(*Digest).UnmarshalBinary called on nil"))
	}
	if int32(len(b)) < int32(len(magic224)) || (d.is224 && !moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(int32(len(magic224)))), magic224)) || (!d.is224 && !moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(int32(len(magic256)))), magic256)) {
		return errors.New(moxierun.Lit("crypto/sha256: invalid hash state identifier"))
	}
	if int32(len(b)) != marshaledSize {
		return errors.New(moxierun.Lit("crypto/sha256: invalid hash state size"))
	}
	b = moxierun.Reslice(b, int32(int32(len(magic224))), int32(len(b)))
	b, d.h[0] = consumeUint32(b)
	b, d.h[1] = consumeUint32(b)
	b, d.h[2] = consumeUint32(b)
	b, d.h[3] = consumeUint32(b)
	b, d.h[4] = consumeUint32(b)
	b, d.h[5] = consumeUint32(b)
	b, d.h[6] = consumeUint32(b)
	b, d.h[7] = consumeUint32(b)
	var n int32 = int32(len(d.x))
	_ = n
	if n > int32(len(b)) {
		n = int32(len(b))
	}
	for i := int32(0); i < n; i++ {
		d.x[i] = b[i]
	}
	b = moxierun.Reslice(b, int32(n), int32(len(b)))
	b, d.len = consumeUint64(b)
	d.nx = int32(d.len % uint64(chunk))
	return nil
}

func consumeUint64(b []byte) (ret0 []byte, ret1 uint64) {
	return []byte(moxierun.Reslice(b, int32(8), int32(len(b)))), byteorder.BEUint64(b)
}

func consumeUint32(b []byte) (ret0 []byte, ret1 uint32) {
	return []byte(moxierun.Reslice(b, int32(4), int32(len(b)))), byteorder.BEUint32(b)
}

func (d *Digest) Clone() (ret0 hash.Cloner, ret1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha256.(*Digest).Clone called on nil"))
	}
	return d.copyState(), nil
}

func (d *Digest) Reset() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha256.(*Digest).Reset called on nil"))
	}
	if !d.is224 {
		d.h[0] = init0
		d.h[1] = init1
		d.h[2] = init2
		d.h[3] = init3
		d.h[4] = init4
		d.h[5] = init5
		d.h[6] = init6
		d.h[7] = init7
	} else {
		d.h[0] = init0_224
		d.h[1] = init1_224
		d.h[2] = init2_224
		d.h[3] = init3_224
		d.h[4] = init4_224
		d.h[5] = init5_224
		d.h[6] = init6_224
		d.h[7] = init7_224
	}
	d.nx = 0
	d.len = 0
}

func New() (ret0 *Digest) { return newDigest(false) }

func New224() (ret0 *Digest) { return newDigest(true) }

func (d *Digest) Size() (ret0 int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha256.(*Digest).Size called on nil"))
	}
	if !d.is224 {
		return size
	}
	return size224
}

func (d *Digest) BlockSize() (ret0 int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha256.(*Digest).BlockSize called on nil"))
	}
	return blockSize
}

func (d *Digest) Write(p []byte) (nn int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha256.(*Digest).Write called on nil"))
	}
	nn = int32(len(p))
	d.len += uint64(nn)

	pos := int32(0)
	_ = pos
	if d.nx > 0 {
		var n int32 = int32(len(d.x)) - d.nx
		_ = n
		if n > int32(len(p)) {
			n = int32(len(p))
		}
		for i := int32(0); i < n; i++ {
			d.x[d.nx+i] = p[i]
		}
		d.nx += n
		if d.nx == chunk {
			block(d, d.x)
			d.nx = 0
		}
		pos = n
	}
	if int32(len(p))-pos >= chunk {
		var n int32 = (int32(len(p)) - pos) &^ (chunk - 1)
		_ = n
		for n > maxAsmSize {
			block(d, moxierun.Reslice(p, int32(pos), int32(pos+maxAsmSize)))
			pos += maxAsmSize
			n -= maxAsmSize
		}
		block(d, moxierun.Reslice(p, int32(pos), int32(pos+n)))
		pos += n
	}
	if int32(len(p))-pos > 0 {
		d.nx = int32(int32(len(p))) - pos
		for i := int32(0); i < d.nx; i++ {
			d.x[i] = p[pos+i]
		}
	}
	return nn, err
}

func (d *Digest) Sum(in []byte) (ret0 []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha256.(*Digest).Sum called on nil"))
	}
	fips140.RecordApproved()

	d0 := d.copyState()
	_ = d0
	sum := d0.checkSum()
	_ = sum
	if d0.is224 {
		return []byte(moxierun.Push(in, moxierun.Reslice(sum, int32(0), int32(size224))...))
	}
	return []byte(moxierun.Push(in, sum...))
}

func (d *Digest) checkSum() (ret0 []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha256.(*Digest).checkSum called on nil"))
	}
	dlen := d.len
	_ = dlen

	tmp := make([]byte, 64+8)
	_ = tmp
	tmp[0] = 0x80
	var t uint64
	_ = t
	if dlen%64 < 56 {
		t = 56 - dlen%64
	} else {
		t = 64 + 56 - dlen%64
	}

	dlen <<= 3
	padlen := moxierun.Reslice(tmp, int32(0), int32(t+8))
	_ = padlen
	byteorder.BEPutUint64At(padlen, int32(t), dlen)
	d.Write(padlen)
	if d.nx != 0 {
		moxierun.Fatal(moxierun.Lit("d.nx != 0"))
	}
	digest := make([]byte, size)
	_ = digest
	byteorder.BEPutUint32At(digest, 0, d.h[0])
	byteorder.BEPutUint32At(digest, 4, d.h[1])
	byteorder.BEPutUint32At(digest, 8, d.h[2])
	byteorder.BEPutUint32At(digest, 12, d.h[3])
	byteorder.BEPutUint32At(digest, 16, d.h[4])
	byteorder.BEPutUint32At(digest, 20, d.h[5])
	byteorder.BEPutUint32At(digest, 24, d.h[6])
	if !d.is224 {
		byteorder.BEPutUint32At(digest, 28, d.h[7])
	}
	return []byte(digest)
}

//mxtogo:generated stringer
func (v Digest) String() string {
	return string(moxierun.Render(v))
}

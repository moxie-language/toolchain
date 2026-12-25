package sha512

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140deps/byteorder"
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/moxierun"
)

var size512 int32 = 64

var size224 int32 = 28

var size256 int32 = 32

var size384 int32 = 48

var blockSize int32 = 128

var chunk int32 = 128

var init0 uint64 = 0x6a09e667f3bcc908

var init1 uint64 = 0xbb67ae8584caa73b

var init2 uint64 = 0x3c6ef372fe94f82b

var init3 uint64 = 0xa54ff53a5f1d36f1

var init4 uint64 = 0x510e527fade682d1

var init5 uint64 = 0x9b05688c2b3e6c1f

var init6 uint64 = 0x1f83d9abfb41bd6b

var init7 uint64 = 0x5be0cd19137e2179

var init0_224 uint64 = 0x8c3d37c819544da2

var init1_224 uint64 = 0x73e1996689dcd4d6

var init2_224 uint64 = 0x1dfab7ae32ff9c82

var init3_224 uint64 = 0x679dd514582f9fcf

var init4_224 uint64 = 0x0f6d2b697bd44da8

var init5_224 uint64 = 0x77e36f7304c48942

var init6_224 uint64 = 0x3f9d85a86a1d36c8

var init7_224 uint64 = 0x1112e6ad91d692a1

var init0_256 uint64 = 0x22312194fc2bf72c

var init1_256 uint64 = 0x9f555fa3c84c64c2

var init2_256 uint64 = 0x2393b86b6f53b151

var init3_256 uint64 = 0x963877195940eabd

var init4_256 uint64 = 0x96283ee2a88effe3

var init5_256 uint64 = 0xbe5e1e2553863992

var init6_256 uint64 = 0x2b0199fc2c85b8aa

var init7_256 uint64 = 0x0eb72ddc81c52ca2

var init0_384 uint64 = 0xcbbb9d5dc1059ed8

var init1_384 uint64 = 0x629a292a367cd507

var init2_384 uint64 = 0x9159015a3070dd17

var init3_384 uint64 = 0x152fecd8f70e5939

var init4_384 uint64 = 0x67332667ffc00b31

var init5_384 uint64 = 0x8eb44a8768581511

var init6_384 uint64 = 0xdb0c2e0d64f98fa7

var init7_384 uint64 = 0x47b5481dbefa4fa4

type Digest struct {
	h    []uint64
	x    []byte
	w    []uint64
	nx   int32
	len  uint64
	size int32
}

func newDigest(size int32) (d *Digest) {
	d = &Digest{h: make([]uint64, 8), x: make([]byte, chunk), w: make([]uint64, 80), size: size}
	d.Reset()
	return d
}

func (d *Digest) copyState() (c *Digest) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha512.(*Digest).copyState called on nil"))
	}
	c = &Digest{h: make([]uint64, 8), x: make([]byte, chunk), w: make([]uint64, 80), nx: d.nx, len: d.len, size: d.size}
	for i := int32(0); i < int32(len(d.h)); i++ {
		c.h[i] = d.h[i]
	}
	for i := int32(0); i < int32(len(d.x)); i++ {
		c.x[i] = d.x[i]
	}
	return c
}

func (d *Digest) Reset() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha512.(*Digest).Reset called on nil"))
	}
	switch d.size {
	case size384:
		d.h[0] = init0_384
		d.h[1] = init1_384
		d.h[2] = init2_384
		d.h[3] = init3_384
		d.h[4] = init4_384
		d.h[5] = init5_384
		d.h[6] = init6_384
		d.h[7] = init7_384
	case size224:
		d.h[0] = init0_224
		d.h[1] = init1_224
		d.h[2] = init2_224
		d.h[3] = init3_224
		d.h[4] = init4_224
		d.h[5] = init5_224
		d.h[6] = init6_224
		d.h[7] = init7_224
	case size256:
		d.h[0] = init0_256
		d.h[1] = init1_256
		d.h[2] = init2_256
		d.h[3] = init3_256
		d.h[4] = init4_256
		d.h[5] = init5_256
		d.h[6] = init6_256
		d.h[7] = init7_256
	case size512:
		d.h[0] = init0
		d.h[1] = init1
		d.h[2] = init2
		d.h[3] = init3
		d.h[4] = init4
		d.h[5] = init5
		d.h[6] = init6
		d.h[7] = init7
	default:
		moxierun.Fatal(moxierun.Lit("unknown size"))
	}
	d.nx = 0
	d.len = 0
}

var magic384 = moxierun.Lit("sha\x04")

var magic512_224 = moxierun.Lit("sha\x05")

var magic512_256 = moxierun.Lit("sha\x06")

var magic512 = moxierun.Lit("sha\x07")

var marshaledSize int32 = 4 + 8*8 + chunk + 8

func (d *Digest) MarshalBinary() (ret0 []byte, ret1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha512.(*Digest).MarshalBinary called on nil"))
	}
	return d.AppendBinary(make([]byte, 0, marshaledSize))
}

func (d *Digest) AppendBinary(b []byte) (ret0 []byte, ret1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha512.(*Digest).AppendBinary called on nil"))
	}
	switch d.size {
	case size384:
		b = moxierun.Push(b, magic384...)
	case size224:
		b = moxierun.Push(b, magic512_224...)
	case size256:
		b = moxierun.Push(b, magic512_256...)
	case size512:
		b = moxierun.Push(b, magic512...)
	default:
		moxierun.Fatal(moxierun.Lit("unknown size"))
	}
	b = byteorder.BEAppendUint64(b, d.h[0])
	b = byteorder.BEAppendUint64(b, d.h[1])
	b = byteorder.BEAppendUint64(b, d.h[2])
	b = byteorder.BEAppendUint64(b, d.h[3])
	b = byteorder.BEAppendUint64(b, d.h[4])
	b = byteorder.BEAppendUint64(b, d.h[5])
	b = byteorder.BEAppendUint64(b, d.h[6])
	b = byteorder.BEAppendUint64(b, d.h[7])
	b = moxierun.Push(b, moxierun.Reslice(d.x, int32(0), int32(d.nx))...)
	b = moxierun.Push(b, make([]byte, int32(len(d.x))-d.nx)...)
	b = byteorder.BEAppendUint64(b, d.len)
	return []byte(b), nil
}

func (d *Digest) UnmarshalBinary(b []byte) (ret0 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha512.(*Digest).UnmarshalBinary called on nil"))
	}
	if int32(len(b)) < int32(len(magic512)) {
		return errors.New(moxierun.Lit("crypto/sha512: invalid hash state identifier"))
	}
	switch {
	case d.size == size384 && moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(int32(len(magic384)))), magic384):
	case d.size == size224 && moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(int32(len(magic512_224)))), magic512_224):
	case d.size == size256 && moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(int32(len(magic512_256)))), magic512_256):
	case d.size == size512 && moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(int32(len(magic512)))), magic512):
	default:
		return errors.New(moxierun.Lit("crypto/sha512: invalid hash state identifier"))
	}
	if int32(len(b)) != marshaledSize {
		return errors.New(moxierun.Lit("crypto/sha512: invalid hash state size"))
	}
	b = moxierun.Reslice(b, int32(int32(len(magic512))), int32(len(b)))
	b, d.h[0] = consumeUint64(b)
	b, d.h[1] = consumeUint64(b)
	b, d.h[2] = consumeUint64(b)
	b, d.h[3] = consumeUint64(b)
	b, d.h[4] = consumeUint64(b)
	b, d.h[5] = consumeUint64(b)
	b, d.h[6] = consumeUint64(b)
	b, d.h[7] = consumeUint64(b)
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

func (d *Digest) Clone() (ret0 hash.Cloner, ret1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha512.(*Digest).Clone called on nil"))
	}
	return d.copyState(), nil
}

func New() (ret0 *Digest) { return newDigest(size512) }

func New512_224() (ret0 *Digest) { return newDigest(size224) }

func New512_256() (ret0 *Digest) { return newDigest(size256) }

func New384() (ret0 *Digest) { return newDigest(size384) }

func (d *Digest) Size() (ret0 int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha512.(*Digest).Size called on nil"))
	}
	return d.size
}

func (d *Digest) BlockSize() (ret0 int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha512.(*Digest).BlockSize called on nil"))
	}
	return blockSize
}

func (d *Digest) Write(p []byte) (nn int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha512.(*Digest).Write called on nil"))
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
		moxierun.Fatal(moxierun.Lit("nil receiver: sha512.(*Digest).Sum called on nil"))
	}
	fips140.RecordApproved()

	d0 := d.copyState()
	_ = d0
	sum := d0.checkSum()
	_ = sum
	return []byte(moxierun.Push(in, moxierun.Reslice(sum, int32(0), int32(d.size))...))
}

func (d *Digest) checkSum() (ret0 []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha512.(*Digest).checkSum called on nil"))
	}

	dlen := d.len
	_ = dlen
	tmp := make([]byte, 128+16)
	_ = tmp
	tmp[0] = 0x80
	var t uint64
	_ = t
	if dlen%128 < 112 {
		t = 112 - dlen%128
	} else {
		t = 128 + 112 - dlen%128
	}

	dlen <<= 3
	padlen := moxierun.Reslice(tmp, int32(0), int32(t+16))
	_ = padlen

	byteorder.BEPutUint64At(padlen, int32(t+8), dlen)
	d.Write(padlen)
	if d.nx != 0 {
		moxierun.Fatal(moxierun.Lit("d.nx != 0"))
	}
	digest := make([]byte, size512)
	_ = digest
	byteorder.BEPutUint64At(digest, 0, d.h[0])
	byteorder.BEPutUint64At(digest, 8, d.h[1])
	byteorder.BEPutUint64At(digest, 16, d.h[2])
	byteorder.BEPutUint64At(digest, 24, d.h[3])
	byteorder.BEPutUint64At(digest, 32, d.h[4])
	byteorder.BEPutUint64At(digest, 40, d.h[5])
	if d.size != size384 {
		byteorder.BEPutUint64At(digest, 48, d.h[6])
		byteorder.BEPutUint64At(digest, 56, d.h[7])
	}
	return []byte(digest)
}

//mxtogo:generated stringer
func (v Digest) String() string {
	return string(moxierun.Render(v))
}

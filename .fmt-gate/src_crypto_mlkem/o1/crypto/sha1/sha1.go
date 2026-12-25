package sha1

import (
	"moxieout/crypto/internal/fips140only"
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/internal/byteorder"
	"moxieout/moxierun"
)

var Size int32 = 20

var BlockSize int32 = 64

var chunk int32 = 64

var init0 uint32 = 0x67452301

var init1 uint32 = 0xEFCDAB89

var init2 uint32 = 0x98BADCFE

var init3 uint32 = 0x10325476

var init4 uint32 = 0xC3D2E1F0

type digest struct {
	h   []uint32
	x   []byte
	nx  int32
	len uint64
}

func newDigest() (d *digest) {
	d = &digest{h: make([]uint32, 5), x: make([]byte, chunk)}
	d.Reset()
	return d
}

func (d *digest) copyState() (c *digest) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha1.(*digest).copyState called on nil"))
	}
	c = &digest{h: make([]uint32, 5), x: make([]byte, chunk), nx: d.nx, len: d.len}
	for i := int32(0); i < int32(len(d.h)); i++ {
		c.h[i] = d.h[i]
	}
	for i := int32(0); i < int32(len(d.x)); i++ {
		c.x[i] = d.x[i]
	}
	return c
}

var magic = moxierun.Lit("sha\x01")

var marshaledSize int32 = int32(len(magic)) + 5*4 + chunk + 8

func (d *digest) MarshalBinary() (out []byte, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha1.(*digest).MarshalBinary called on nil"))
	}
	return d.AppendBinary(make([]byte, 0, marshaledSize))
}

func (d *digest) AppendBinary(b []byte) (out []byte, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha1.(*digest).AppendBinary called on nil"))
	}
	b = moxierun.Push(b, magic...)
	b = byteorder.BEAppendUint32(b, d.h[0])
	b = byteorder.BEAppendUint32(b, d.h[1])
	b = byteorder.BEAppendUint32(b, d.h[2])
	b = byteorder.BEAppendUint32(b, d.h[3])
	b = byteorder.BEAppendUint32(b, d.h[4])
	b = moxierun.Push(b, moxierun.Reslice(d.x, int32(0), int32(d.nx))...)
	b = moxierun.Push(b, make([]byte, int32(len(d.x))-d.nx)...)
	b = byteorder.BEAppendUint64(b, d.len)
	return []byte(b), nil
}

func (d *digest) UnmarshalBinary(b []byte) (err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha1.(*digest).UnmarshalBinary called on nil"))
	}
	if int32(len(b)) < int32(len(magic)) || !moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(int32(len(magic)))), magic) {
		return errors.New(moxierun.Lit("crypto/sha1: invalid hash state identifier"))
	}
	if int32(len(b)) != marshaledSize {
		return errors.New(moxierun.Lit("crypto/sha1: invalid hash state size"))
	}
	b = moxierun.Reslice(b, int32(int32(len(magic))), int32(len(b)))
	b, d.h[0] = consumeUint32(b)
	b, d.h[1] = consumeUint32(b)
	b, d.h[2] = consumeUint32(b)
	b, d.h[3] = consumeUint32(b)
	b, d.h[4] = consumeUint32(b)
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

func consumeUint64(b []byte) (rest []byte, v uint64) {
	return []byte(moxierun.Reslice(b, int32(8), int32(len(b)))), byteorder.BEUint64(b)
}

func consumeUint32(b []byte) (rest []byte, v uint32) {
	return []byte(moxierun.Reslice(b, int32(4), int32(len(b)))), byteorder.BEUint32(b)
}

func (d *digest) Clone() (c hash.Cloner, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha1.(*digest).Clone called on nil"))
	}
	return d.copyState(), nil
}

func (d *digest) Reset() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha1.(*digest).Reset called on nil"))
	}
	d.h[0] = init0
	d.h[1] = init1
	d.h[2] = init2
	d.h[3] = init3
	d.h[4] = init4
	d.nx = 0
	d.len = 0
}

func New() (h hash.Hash) { return newDigest() }

func (d *digest) Size() (n int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha1.(*digest).Size called on nil"))
	}
	return Size
}

func (d *digest) BlockSize() (n int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha1.(*digest).BlockSize called on nil"))
	}
	return BlockSize
}

func (d *digest) Write(p []byte) (nn int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha1.(*digest).Write called on nil"))
	}
	if fips140only.Enabled {
		return 0, errors.New(moxierun.Lit("crypto/sha1: use of SHA-1 is not allowed in FIPS 140-only mode"))
	}
	nn = int32(len(p))
	d.len += uint64(nn)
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
		p = moxierun.Reslice(p, int32(n), int32(len(p)))
	}
	if int32(len(p)) >= chunk {
		var n int32 = int32(len(p)) &^ (chunk - 1)
		_ = n
		block(d, moxierun.Reslice(p, int32(0), int32(n)))
		p = moxierun.Reslice(p, int32(n), int32(len(p)))
	}
	if int32(len(p)) > 0 {
		d.nx = int32(len(p))
		for i := int32(0); i < d.nx; i++ {
			d.x[i] = p[i]
		}
	}
	return nn, err
}

func (d *digest) Sum(in []byte) (out []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha1.(*digest).Sum called on nil"))
	}

	d0 := d.copyState()
	_ = d0
	return []byte(moxierun.Push(in, d0.checkSum()...))
}

func (d *digest) checkSum() (sum []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha1.(*digest).checkSum called on nil"))
	}
	if fips140only.Enabled {
		moxierun.Fatal(moxierun.Lit("crypto/sha1: use of SHA-1 is not allowed in FIPS 140-only mode"))
	}
	n := d.len
	_ = n

	tmp := make([]byte, 64+8)
	_ = tmp
	tmp[0] = 0x80
	var t uint64
	_ = t
	if n%64 < 56 {
		t = 56 - n%64
	} else {
		t = 64 + 56 - n%64
	}

	n <<= 3
	padlen := moxierun.Reslice(tmp, int32(0), int32(t+8))
	_ = padlen
	byteorder.BEPutUint64At(padlen, int32(t), n)
	d.Write(padlen)
	if d.nx != 0 {
		moxierun.Fatal(moxierun.Lit("d.nx != 0"))
	}
	sum = make([]byte, Size)
	byteorder.BEPutUint32At(sum, 0, d.h[0])
	byteorder.BEPutUint32At(sum, 4, d.h[1])
	byteorder.BEPutUint32At(sum, 8, d.h[2])
	byteorder.BEPutUint32At(sum, 12, d.h[3])
	byteorder.BEPutUint32At(sum, 16, d.h[4])
	return []byte(sum)
}

func (d *digest) ConstantTimeSum(in []byte) (out []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha1.(*digest).ConstantTimeSum called on nil"))
	}
	d0 := d.copyState()
	_ = d0
	return []byte(moxierun.Push(in, d0.constSum()...))
}

func (d *digest) constSum() (sum []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha1.(*digest).constSum called on nil"))
	}
	if fips140only.Enabled {
		moxierun.Fatal(moxierun.Lit("crypto/sha1: use of SHA-1 is not allowed in FIPS 140-only mode"))
	}
	length := make([]byte, 8)
	_ = length
	l := d.len << 3
	_ = l
	for i := uint32(0); i < 8; i++ {
		length[i] = byte(l >> (56 - 8*i))
	}
	nx := byte(d.nx)
	_ = nx
	t := nx - 56
	_ = t
	mask1b := byte(int8(t) >> 7)
	_ = mask1b
	separator := byte(0x80)
	_ = separator
	var mask byte
	_ = mask
	for i := byte(0); i < byte(chunk); i++ {
		mask = byte(int8(i-nx) >> 7)

		d.x[i] = (^mask & separator) | (mask & d.x[i])

		separator &= mask
		if i >= 56 {

			d.x[i] |= mask1b & length[i-56]
		}
	}

	block(d, d.x)
	sum = make([]byte, Size)
	for __moxie_i, s := range d.h {
		_ = __moxie_i
		_ = s
		var i int32 = int32(__moxie_i)
		_ = i
		sum[i*4] = mask1b & byte(s>>24)
		sum[i*4+1] = mask1b & byte(s>>16)
		sum[i*4+2] = mask1b & byte(s>>8)
		sum[i*4+3] = mask1b & byte(s)
	}
	for i := byte(0); i < byte(chunk); i++ {

		if i < 56 {
			d.x[i] = separator
			separator = 0
		} else {
			d.x[i] = length[i-56]
		}
	}

	block(d, d.x)
	for __moxie_i, s := range d.h {
		_ = __moxie_i
		_ = s
		var i int32 = int32(__moxie_i)
		_ = i
		sum[i*4] |= ^mask1b & byte(s>>24)
		sum[i*4+1] |= ^mask1b & byte(s>>16)
		sum[i*4+2] |= ^mask1b & byte(s>>8)
		sum[i*4+3] |= ^mask1b & byte(s)
	}
	return []byte(sum)
}

func Sum(data []byte) (sum []byte) {
	if fips140only.Enabled {
		moxierun.Fatal(moxierun.Lit("crypto/sha1: use of SHA-1 is not allowed in FIPS 140-only mode"))
	}
	d := newDigest()
	_ = d
	d.Write(data)
	return []byte(d.checkSum())
}

//mxtogo:generated stringer
func (v digest) String() string {
	return string(moxierun.Render(v))
}

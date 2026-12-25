package md5

import (
	"moxieout/crypto/internal/fips140only"
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/internal/byteorder"
	"moxieout/moxierun"
)

var Size int32 = 16

var BlockSize int32 = 64

var maxAsmIters int32 = 1024

var maxAsmSize int32 = BlockSize * maxAsmIters

var init0 uint32 = 0x67452301

var init1 uint32 = 0xEFCDAB89

var init2 uint32 = 0x98BADCFE

var init3 uint32 = 0x10325476

type digest struct {
	s   []uint32
	x   []byte
	nx  int32
	len uint64
}

func newDigest() (d *digest) {
	d = &digest{s: make([]uint32, 4), x: make([]byte, BlockSize)}
	d.Reset()
	return d
}

func (d *digest) copyState() (c *digest) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: md5.(*digest).copyState called on nil"))
	}
	c = &digest{s: make([]uint32, 4), x: make([]byte, BlockSize), nx: d.nx, len: d.len}
	for i := int32(0); i < int32(len(d.s)); i++ {
		c.s[i] = d.s[i]
	}
	for i := int32(0); i < int32(len(d.x)); i++ {
		c.x[i] = d.x[i]
	}
	return c
}

func (d *digest) Reset() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: md5.(*digest).Reset called on nil"))
	}
	d.s[0] = init0
	d.s[1] = init1
	d.s[2] = init2
	d.s[3] = init3
	d.nx = 0
	d.len = 0
}

var magic = moxierun.Lit("md5\x01")

var marshaledSize int32 = int32(len(magic)) + 4*4 + BlockSize + 8

func (d *digest) MarshalBinary() (out []byte, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: md5.(*digest).MarshalBinary called on nil"))
	}
	return d.AppendBinary(make([]byte, 0, marshaledSize))
}

func (d *digest) AppendBinary(b []byte) (out []byte, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: md5.(*digest).AppendBinary called on nil"))
	}
	b = moxierun.Push(b, magic...)
	b = byteorder.BEAppendUint32(b, d.s[0])
	b = byteorder.BEAppendUint32(b, d.s[1])
	b = byteorder.BEAppendUint32(b, d.s[2])
	b = byteorder.BEAppendUint32(b, d.s[3])
	b = moxierun.Push(b, moxierun.Reslice(d.x, int32(0), int32(d.nx))...)
	b = moxierun.Push(b, make([]byte, int32(len(d.x))-d.nx)...)
	b = byteorder.BEAppendUint64(b, d.len)
	return []byte(b), nil
}

func (d *digest) UnmarshalBinary(b []byte) (err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: md5.(*digest).UnmarshalBinary called on nil"))
	}
	if int32(len(b)) < int32(len(magic)) || !moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(int32(len(magic)))), magic) {
		return errors.New(moxierun.Lit("crypto/md5: invalid hash state identifier"))
	}
	if int32(len(b)) != marshaledSize {
		return errors.New(moxierun.Lit("crypto/md5: invalid hash state size"))
	}
	b = moxierun.Reslice(b, int32(int32(len(magic))), int32(len(b)))
	b, d.s[0] = consumeUint32(b)
	b, d.s[1] = consumeUint32(b)
	b, d.s[2] = consumeUint32(b)
	b, d.s[3] = consumeUint32(b)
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
	d.nx = int32(d.len % uint64(BlockSize))
	return nil
}

func consumeUint64(b []byte) (rest []byte, v uint64) {
	return []byte(moxierun.Reslice(b, int32(8), int32(len(b)))), byteorder.BEUint64(moxierun.Reslice(b, int32(0), int32(8)))
}

func consumeUint32(b []byte) (rest []byte, v uint32) {
	return []byte(moxierun.Reslice(b, int32(4), int32(len(b)))), byteorder.BEUint32(moxierun.Reslice(b, int32(0), int32(4)))
}

func (d *digest) Clone() (c hash.Cloner, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: md5.(*digest).Clone called on nil"))
	}
	return d.copyState(), nil
}

func New() (h hash.Hash) { return newDigest() }

func (d *digest) Size() (n int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: md5.(*digest).Size called on nil"))
	}
	return Size
}

func (d *digest) BlockSize() (n int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: md5.(*digest).BlockSize called on nil"))
	}
	return BlockSize
}

func (d *digest) Write(p []byte) (nn int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: md5.(*digest).Write called on nil"))
	}
	if fips140only.Enabled {
		return 0, errors.New(moxierun.Lit("crypto/md5: use of MD5 is not allowed in FIPS 140-only mode"))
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
		if d.nx == BlockSize {
			if haveAsm {
				block(d, d.x)
			} else {
				blockGeneric(d, d.x)
			}
			d.nx = 0
		}
		pos = n
	}
	if int32(len(p))-pos >= BlockSize {
		var n int32 = (int32(len(p)) - pos) &^ (BlockSize - 1)
		_ = n
		if haveAsm {
			for n > maxAsmSize {
				block(d, moxierun.Reslice(p, int32(pos), int32(pos+maxAsmSize)))
				pos += maxAsmSize
				n -= maxAsmSize
			}
			block(d, moxierun.Reslice(p, int32(pos), int32(pos+n)))
		} else {
			blockGeneric(d, moxierun.Reslice(p, int32(pos), int32(pos+n)))
		}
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

func (d *digest) Sum(in []byte) (out []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: md5.(*digest).Sum called on nil"))
	}

	d0 := d.copyState()
	_ = d0
	return []byte(moxierun.Push(in, d0.checkSum()...))
}

func (d *digest) checkSum() (sum []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: md5.(*digest).checkSum called on nil"))
	}
	if fips140only.Enabled {
		moxierun.Fatal(moxierun.Lit("crypto/md5: use of MD5 is not allowed in FIPS 140-only mode"))
	}

	tmp := make([]byte, 1+63+8)
	_ = tmp
	tmp[0] = 0x80
	pad := (55 - d.len) % 64
	_ = pad
	byteorder.LEPutUint64At(tmp, int32(1+pad), d.len<<3)
	d.Write(moxierun.Reslice(tmp, int32(0), int32(1+pad+8)))

	if d.nx != 0 {
		moxierun.Fatal(moxierun.Lit("d.nx != 0"))
	}
	sum = make([]byte, Size)
	byteorder.LEPutUint32At(sum, 0, d.s[0])
	byteorder.LEPutUint32At(sum, 4, d.s[1])
	byteorder.LEPutUint32At(sum, 8, d.s[2])
	byteorder.LEPutUint32At(sum, 12, d.s[3])
	return []byte(sum)
}

func Sum(data []byte) (sum []byte) {
	d := newDigest()
	_ = d
	d.Write(data)
	return []byte(d.checkSum())
}

//mxtogo:generated stringer
func (v digest) String() string {
	return string(moxierun.Render(v))
}

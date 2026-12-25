package adler32

import (
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/internal/byteorder"
	"moxieout/moxierun"
)

var mod uint32 = 65521

var nmax int32 = 5552

var Size int32 = 4

type digest struct {
	s uint32
}

func (d *digest) Reset() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: adler32.(*digest).Reset called on nil"))
	}
	d.s = 1
}

func New() (h hash.Hash32) {
	var d digest
	_ = d
	d.Reset()
	return &d
}

func (d *digest) Size() (size int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: adler32.(*digest).Size called on nil"))
	}
	return Size
}

func (d *digest) BlockSize() (size int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: adler32.(*digest).BlockSize called on nil"))
	}
	return 4
}

var magic = moxierun.Lit("adl\x01")

var marshaledSize int32 = int32(len(magic)) + 4

func (d *digest) AppendBinary(b []byte) (out []byte, aerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: adler32.(*digest).AppendBinary called on nil"))
	}
	out = b
	out = moxierun.Push(out, magic...)
	out = byteorder.BEAppendUint32(out, d.s)
	return []byte(out), nil
}

func (d *digest) MarshalBinary() (out []byte, merr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: adler32.(*digest).MarshalBinary called on nil"))
	}
	return d.AppendBinary(make([]byte, 0, marshaledSize))
}

func (d *digest) UnmarshalBinary(b []byte) (uerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: adler32.(*digest).UnmarshalBinary called on nil"))
	}
	if int32(len(b)) < int32(len(magic)) || !moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(int32(len(magic)))), magic) {
		return errors.New(moxierun.Lit("hash/adler32: invalid hash state identifier"))
	}
	if int32(len(b)) != marshaledSize {
		return errors.New(moxierun.Lit("hash/adler32: invalid hash state size"))
	}
	d.s = byteorder.BEUint32At(b, int32(len(magic)))
	return nil
}

func (d *digest) Clone() (c hash.Cloner, cerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: adler32.(*digest).Clone called on nil"))
	}
	r := *d
	_ = r
	return &r, nil
}

func update(d digest, p []byte) (out digest) {
	s1, s2 := d.s&0xffff, d.s>>16
	_ = s1
	_ = s2

	pos := int32(0)
	_ = pos
	for int32(len(p))-pos > 0 {
		end := int32(int32(len(p)))
		_ = end
		if end-pos > nmax {
			end = pos + nmax
		}
		for end-pos >= 4 {
			s1 += uint32(p[pos+0])
			s2 += s1
			s1 += uint32(p[pos+1])
			s2 += s1
			s1 += uint32(p[pos+2])
			s2 += s1
			s1 += uint32(p[pos+3])
			s2 += s1
			pos += 4
		}
		for pos < end {
			s1 += uint32(p[pos])
			s2 += s1
			pos++
		}
		s1 %= mod
		s2 %= mod
	}
	out.s = s2<<16 | s1
	return out
}

func (d *digest) Write(p []byte) (nn int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: adler32.(*digest).Write called on nil"))
	}
	*d = update(*d, p)
	return int32(len(p)), nil
}

func (d *digest) Sum32() (s uint32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: adler32.(*digest).Sum32 called on nil"))
	}
	return d.s
}

func (d *digest) Sum(in []byte) (out []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: adler32.(*digest).Sum called on nil"))
	}
	s := d.s
	_ = s
	return []byte(moxierun.Push(in, byte(s>>24), byte(s>>16), byte(s>>8), byte(s)))
}

func Checksum(data []byte) (sum uint32) { return update(digest{s: 1}, data).s }

//mxtogo:generated stringer
func (v digest) String() string {
	return string(moxierun.Render(v))
}

package image

import (
	"moxieout/bufio"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxierun"
)

var ErrFormat error

type format struct {
	name         []byte
	magic        []byte
	decode       func(io.Reader) (Image, error)
	decodeConfig func(io.Reader) (Config, error)
}

type Decoder struct {
	formats []*format
}

func NewDecoder() (out *Decoder) { return &Decoder{} }

func (d *Decoder) Register(name []byte, magic []byte, decode func(io.Reader) (Image, error), decodeConfig func(io.Reader) (Config, error)) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Decoder).Register called on nil"))
	}
	d.formats = moxierun.Push(d.formats, &format{name, magic, decode, decodeConfig})
}

type reader interface {
	io.Reader
	Peek(int32) ([]byte, error)
}

func asReader(r io.Reader) (out reader) {
	if rr, ok := r.(reader); ok {
		return rr
	}
	return bufio.NewReader(r)
}

func match(magic []byte, b []byte) (ok bool) {
	if int32(len(magic)) != int32(len(b)) {
		return false
	}
	for __moxie_i, c := range b {
		_ = __moxie_i
		_ = c
		var i int32 = int32(__moxie_i)
		_ = i
		if magic[i] != c && magic[i] != '?' {
			return false
		}
	}
	return true
}

func (d *Decoder) sniff(r reader) (out *format) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Decoder).sniff called on nil"))
	}
	for _, f := range d.formats {
		_ = f
		b, err := r.Peek(int32(len(f.magic)))
		_ = b
		_ = err
		if err == nil && match(f.magic, b) {
			return f
		}
	}
	return nil
}

func (d *Decoder) Decode(r io.Reader) (img Image, name []byte, derr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Decoder).Decode called on nil"))
	}
	rr := asReader(r)
	_ = rr
	f := d.sniff(rr)
	_ = f
	if f == nil || f.decode == nil {
		return nil, moxierun.Lit(""), ErrFormat
	}
	m, err := f.decode(rr)
	_ = m
	_ = err
	return moxierun.Clone(m), []byte(f.name), err
}

func (d *Decoder) DecodeConfig(r io.Reader) (cfg Config, name []byte, derr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: image.(*Decoder).DecodeConfig called on nil"))
	}
	rr := asReader(r)
	_ = rr
	f := d.sniff(rr)
	_ = f
	if f == nil || f.decodeConfig == nil {
		return moxierun.Clone(Config{}), moxierun.Lit(""), ErrFormat
	}
	c, err := f.decodeConfig(rr)
	_ = c
	_ = err
	return moxierun.Clone(c), []byte(f.name), err
}

func init() { ErrFormat = errors.New(moxierun.Lit("image: unknown format")) }

//mxtogo:generated stringer
func (v format) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Decoder) String() string {
	return string(moxierun.Render(v))
}

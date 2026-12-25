package sha3

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/subtle"
	"moxieout/errors"
	"moxieout/moxierun"
)

type spongeDirection int32

const (
	spongeAbsorbing spongeDirection = 0

	spongeSqueezing = spongeDirection(1)
)

type Digest struct {
	a         []byte
	n         int32
	rate      int32
	dsbyte    byte
	outputLen int32
	state     spongeDirection
}

func (d *Digest) BlockSize() (ret0 int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*Digest).BlockSize called on nil"))
	}
	return d.rate
}

func (d *Digest) Size() (ret0 int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*Digest).Size called on nil"))
	}
	return d.outputLen
}

func (d *Digest) Reset() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*Digest).Reset called on nil"))
	}

	for __moxie_i := range d.a {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		d.a[i] = 0
	}
	d.state = spongeAbsorbing
	d.n = 0
}

func (d *Digest) Clone() (ret0 *Digest) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*Digest).Clone called on nil"))
	}
	return cloneDigest(d)
}

func cloneDigest(d *Digest) (ret0 *Digest) {
	ret := *d
	_ = ret
	ret.a = make([]byte, int32(len(d.a)))
	copy(ret.a, d.a)
	return &ret
}

func (d *Digest) permute() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*Digest).permute called on nil"))
	}
	keccakF1600(d.a)
	d.n = 0
}

func (d *Digest) padAndPermute() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*Digest).padAndPermute called on nil"))
	}

	d.a[d.n] ^= d.dsbyte

	d.a[d.rate-1] ^= 0x80

	d.permute()
	d.state = spongeSqueezing
}

func (d *Digest) Write(p []byte) (n int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*Digest).Write called on nil"))
	}
	return d.write(p)
}

func (d *Digest) writeGeneric(p []byte) (n int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*Digest).writeGeneric called on nil"))
	}
	if d.state != spongeAbsorbing {
		moxierun.Fatal(moxierun.Lit("sha3: Write after Read"))
	}
	n = int32(len(p))

	var x int32
	_ = x
	pos := int32(0)
	_ = pos
	for int32(len(p))-pos > 0 {
		x = int32(int32(len(p))) - pos
		if avail := d.rate - d.n; x > avail {
			x = avail
		}
		subtle.XORBytesAt(d.a, d.n, p, pos, d.a, d.n, x)
		d.n += x
		pos += x

		if d.n == d.rate {
			d.permute()
		}
	}
	return n, err
}

func (d *Digest) readGeneric(out []byte) (n int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*Digest).readGeneric called on nil"))
	}

	if d.state == spongeAbsorbing {
		d.padAndPermute()
	}
	n = int32(len(out))

	pos := int32(0)
	_ = pos
	var take int32
	_ = take
	for pos < n {

		if d.n == d.rate {
			d.permute()
		}
		take = d.rate - d.n
		if take > n-pos {
			take = n - pos
		}
		for i := int32(0); i < take; i++ {
			out[pos+i] = d.a[d.n+i]
		}
		d.n += take
		pos += take
	}
	return n, err
}

func (d *Digest) Sum(b []byte) (ret0 []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*Digest).Sum called on nil"))
	}
	fips140.RecordApproved()
	return []byte(d.sum(b))
}

func (d *Digest) sumGeneric(b []byte) (ret0 []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*Digest).sumGeneric called on nil"))
	}
	if d.state != spongeAbsorbing {
		moxierun.Fatal(moxierun.Lit("sha3: Sum after Read"))
	}

	dup := d.Clone()
	_ = dup
	hash := make([]byte, dup.outputLen, 64)
	_ = hash
	dup.read(hash)
	return []byte(moxierun.Push(b, hash...))
}

var magicSHA3 = moxierun.Lit("sha\x08")

var magicShake = moxierun.Lit("sha\x09")

var magicCShake = moxierun.Lit("sha\x0a")

var magicKeccak = moxierun.Lit("sha\x0b")

var marshaledSize int32 = 4 + 1 + 200 + 1 + 1

func (d *Digest) MarshalBinary() (ret0 []byte, ret1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*Digest).MarshalBinary called on nil"))
	}
	return d.AppendBinary(make([]byte, 0, marshaledSize))
}

func (d *Digest) AppendBinary(b []byte) (ret0 []byte, ret1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*Digest).AppendBinary called on nil"))
	}
	switch d.dsbyte {
	case dsbyteSHA3:
		b = moxierun.Push(b, magicSHA3...)
	case dsbyteShake:
		b = moxierun.Push(b, magicShake...)
	case dsbyteCShake:
		b = moxierun.Push(b, magicCShake...)
	case dsbyteKeccak:
		b = moxierun.Push(b, magicKeccak...)
	default:
		moxierun.Fatal(moxierun.Lit("unknown dsbyte"))
	}

	b = moxierun.Push(b, byte(d.rate))
	b = moxierun.Push(b, d.a...)
	b = moxierun.Push(b, byte(d.n), byte(d.state))
	return []byte(b), nil
}

func (d *Digest) UnmarshalBinary(b []byte) (ret0 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sha3.(*Digest).UnmarshalBinary called on nil"))
	}
	if int32(len(b)) != marshaledSize {
		return errors.New(moxierun.Lit("sha3: invalid hash state"))
	}
	magic := moxierun.Reslice(b, int32(0), int32(int32(len(magicSHA3))))
	_ = magic
	b = moxierun.Reslice(b, int32(int32(len(magicSHA3))), int32(len(b)))
	switch {
	case moxierun.BytesEqual(magic, magicSHA3) && d.dsbyte == dsbyteSHA3:
	case moxierun.BytesEqual(magic, magicShake) && d.dsbyte == dsbyteShake:
	case moxierun.BytesEqual(magic, magicCShake) && d.dsbyte == dsbyteCShake:
	case moxierun.BytesEqual(magic, magicKeccak) && d.dsbyte == dsbyteKeccak:
	default:
		return errors.New(moxierun.Lit("sha3: invalid hash state identifier"))
	}
	rate := int32(b[0])
	_ = rate
	b = moxierun.Reslice(b, int32(1), int32(len(b)))
	if rate != d.rate {
		return errors.New(moxierun.Lit("sha3: invalid hash state function"))
	}
	copy(d.a, b)
	b = moxierun.Reslice(b, int32(int32(len(d.a))), int32(len(b)))
	n, state := int32(b[0]), spongeDirection(b[1])
	_ = n
	_ = state
	if n > d.rate {
		return errors.New(moxierun.Lit("sha3: invalid hash state"))
	}
	d.n = n
	if state != spongeAbsorbing && state != spongeSqueezing {
		return errors.New(moxierun.Lit("sha3: invalid hash state"))
	}
	d.state = state
	return nil
}

//mxtogo:generated stringer
func (v Digest) String() string {
	return string(moxierun.Render(v))
}

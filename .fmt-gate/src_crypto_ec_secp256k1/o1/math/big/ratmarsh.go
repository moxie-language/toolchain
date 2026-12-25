package big

import (
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/internal/byteorder"
	"moxieout/math"
	"moxieout/moxierun"
)

var ratGobVersion byte = 1

func (x *Rat) GobEncode() (rb []byte, rerr error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).GobEncode called on nil"))
	}
	if x == nil {
		return nil, nil
	}
	buf := make([]byte, 1+4+(int32(len(x.a.abs))+int32(len(x.b.abs)))*_S)
	_ = buf
	i := natBytes(x.b.abs, buf)
	_ = i
	j := natBytesAt(x.a.abs, buf, i)
	_ = j
	n := i - j
	_ = n
	if int32(uint32(n)) != n {

		return nil, errors.New(moxierun.Lit("Rat.GobEncode: numerator too large"))
	}
	byteorder.BEPutUint32At(buf, j-4, uint32(n))
	j -= 1 + 4
	b := ratGobVersion << 1
	_ = b
	if x.a.neg {
		b |= 1
	}
	buf[j] = b
	return []byte(moxierun.Reslice(buf, int32(j), int32(len(buf)))), nil
}

func (z *Rat) GobDecode(buf []byte) (rerr error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).GobDecode called on nil"))
	}
	if int32(len(buf)) == 0 {

		*z = Rat{}
		return nil
	}
	if int32(len(buf)) < 5 {
		return errors.New(moxierun.Lit("Rat.GobDecode: buffer too small"))
	}
	b := buf[0]
	_ = b
	if b>>1 != ratGobVersion {
		return fmt.Errorf(moxierun.Lit("Rat.GobDecode: encoding version %d not supported"), b>>1)
	}
	var j int32 = 1 + 4
	_ = j
	ln := byteorder.BEUint32(moxierun.Reslice(buf, int32(j-4), int32(j)))
	_ = ln
	if uint64(ln) > uint64(math.MaxInt)-uint64(j) {
		return errors.New(moxierun.Lit("Rat.GobDecode: invalid length"))
	}
	var i int32 = j + int32(ln)
	_ = i
	if int32(len(buf)) < i {
		return errors.New(moxierun.Lit("Rat.GobDecode: buffer too small"))
	}
	z.a.neg = b&1 != 0
	z.a.abs = natSetBytes(z.a.abs, moxierun.Reslice(buf, int32(j), int32(i)))
	z.b.abs = natSetBytes(z.b.abs, moxierun.Reslice(buf, int32(i), int32(len(buf))))
	return nil
}

func (x *Rat) AppendText(b []byte) (rb []byte, rerr error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).AppendText called on nil"))
	}
	if x.IsInt() {
		return x.a.AppendText(b)
	}
	return []byte(x.marshal(b)), nil
}

func (x *Rat) MarshalText() (text []byte, err error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).MarshalText called on nil"))
	}
	return x.AppendText(nil)
}

func (z *Rat) UnmarshalText(text []byte) (rerr error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Rat).UnmarshalText called on nil"))
	}

	if _, ok := z.SetString([]byte(text)); !ok {
		return fmt.Errorf(moxierun.Lit("math/big: cannot unmarshal %q into a *big.Rat"), text)
	}
	return nil
}

package big

import (
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/internal/byteorder"
	"moxieout/moxierun"
)

var floatGobVersion byte = 1

func (x *Float) GobEncode() (rb []byte, rerr error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).GobEncode called on nil"))
	}
	if x == nil {
		return nil, nil
	}
	var sz int32 = 1 + 1 + 4
	_ = sz
	var n int32 = 0
	_ = n
	if x.form == finite {

		n = int32((x.prec + uint32(_W-1)) / uint32(_W))

		if int32(len(x.mant)) < n {
			n = int32(len(x.mant))
		}

		sz += 4 + n*_S
	}
	buf := make([]byte, sz)
	_ = buf
	buf[0] = floatGobVersion
	b := byte(x.mode&7)<<5 | byte((x.acc+1)&3)<<3 | byte(x.form&3)<<1
	_ = b
	if x.neg {
		b |= 1
	}
	buf[1] = b
	byteorder.BEPutUint32At(buf, 2, x.prec)
	if x.form == finite {
		byteorder.BEPutUint32At(buf, 6, uint32(x.exp))
		natBytesAt(moxierun.Reslice(x.mant, int32(int32(len(x.mant))-n), int32(len(x.mant))), buf, 10)
	}
	return []byte(buf), nil
}

func (z *Float) GobDecode(buf []byte) (rerr error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).GobDecode called on nil"))
	}
	if int32(len(buf)) == 0 {

		*z = Float{}
		return nil
	}
	if int32(len(buf)) < 6 {
		return errors.New(moxierun.Lit("Float.GobDecode: buffer too small"))
	}
	if buf[0] != floatGobVersion {
		return fmt.Errorf(moxierun.Lit("Float.GobDecode: encoding version %d not supported"), buf[0])
	}
	oldPrec := z.prec
	_ = oldPrec
	oldMode := z.mode
	_ = oldMode
	b := buf[1]
	_ = b
	z.mode = RoundingMode((b >> 5) & 7)
	z.acc = Accuracy((b>>3)&3) - 1
	z.form = form((b >> 1) & 3)
	z.neg = b&1 != 0
	z.prec = byteorder.BEUint32At(buf, 2)
	if z.form == finite {
		if int32(len(buf)) < 10 {
			return errors.New(moxierun.Lit("Float.GobDecode: buffer too small for finite form float"))
		}
		z.exp = int32(byteorder.BEUint32At(buf, 6))
		z.mant = natSetBytes(z.mant, moxierun.Reslice(buf, int32(10), int32(len(buf))))
	}
	if oldPrec != 0 {
		z.mode = oldMode
		z.SetPrec(uint32(oldPrec))
	}
	if msg := z.validate0(); int32(len(msg)) != 0 {
		return errors.New(moxierun.Concat(moxierun.Lit("Float.GobDecode: "), []byte(msg)))
	}
	return nil
}

func (x *Float) AppendText(b []byte) (rb []byte, rerr error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).AppendText called on nil"))
	}
	if x == nil {
		return []byte(moxierun.Push(b, moxierun.Lit("<nil>")...)), nil
	}
	return []byte(x.Append(b, 'g', -1)), nil
}

func (x *Float) MarshalText() (text []byte, err error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).MarshalText called on nil"))
	}
	return x.AppendText(nil)
}

func (z *Float) UnmarshalText(text []byte) (rerr error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).UnmarshalText called on nil"))
	}

	_, _, err := z.Parse([]byte(text), 0)
	_ = err
	if err != nil {
		err = fmt.Errorf(moxierun.Lit("math/big: cannot unmarshal %q into a *big.Float (%v)"), text, err)
	}
	return err
}

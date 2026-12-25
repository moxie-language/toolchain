package big

import (
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/moxierun"
)

var intGobVersion byte = 1

func (x *Int) GobEncode() (rb []byte, rerr error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).GobEncode called on nil"))
	}
	if x == nil {
		return nil, nil
	}
	buf := make([]byte, 1+int32(len(x.abs))*_S)
	_ = buf
	i := natBytes(x.abs, buf) - 1
	_ = i
	b := intGobVersion << 1
	_ = b
	if x.neg {
		b |= 1
	}
	buf[i] = b
	return []byte(moxierun.Reslice(buf, int32(i), int32(len(buf)))), nil
}

func (z *Int) GobDecode(buf []byte) (rerr error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).GobDecode called on nil"))
	}
	if int32(len(buf)) == 0 {

		*z = Int{}
		return nil
	}
	b := buf[0]
	_ = b
	if b>>1 != intGobVersion {
		return fmt.Errorf(moxierun.Lit("Int.GobDecode: encoding version %d not supported"), b>>1)
	}
	z.neg = b&1 != 0
	z.abs = natSetBytes(z.abs, moxierun.Reslice(buf, int32(1), int32(len(buf))))
	return nil
}

func (x *Int) AppendText(b []byte) (text []byte, err error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).AppendText called on nil"))
	}
	return []byte(x.Append(b, 10)), nil
}

func (x *Int) MarshalText() (text []byte, err error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).MarshalText called on nil"))
	}
	return x.AppendText(nil)
}

func (z *Int) UnmarshalText(text []byte) (rerr error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).UnmarshalText called on nil"))
	}
	if _, ok := z.setFromScanner(bytes.NewReader(text), 0); !ok {
		return fmt.Errorf(moxierun.Lit("math/big: cannot unmarshal %q into a *big.Int"), text)
	}
	return nil
}

func (x *Int) MarshalJSON() (rb []byte, rerr error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).MarshalJSON called on nil"))
	}
	if x == nil {
		return moxierun.Lit("null"), nil
	}
	return []byte(natItoa(x.abs, x.neg, 10)), nil
}

func (z *Int) UnmarshalJSON(text []byte) (rerr error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).UnmarshalJSON called on nil"))
	}

	if moxierun.BytesEqual([]byte(text), moxierun.Lit("null")) {
		return nil
	}
	return z.UnmarshalText(text)
}

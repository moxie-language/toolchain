package norm

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"
)

type input struct {
	str   []byte
	bytes []byte
}

func inputBytes(str []byte) (out input) { return input{bytes: str} }

func inputString(str []byte) (out input) { return input{str: str} }

func (in *input) setBytes(str []byte) {
	if in == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*input).setBytes called on nil"))
	}
	in.str = moxierun.Lit("")
	in.bytes = str
}

func (in *input) setString(str []byte) {
	if in == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*input).setString called on nil"))
	}
	in.str = str
	in.bytes = nil
}

func (in *input) _byte(p int32) (out byte) {
	if in == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*input)._byte called on nil"))
	}
	if moxierun.BytesEqual(in.bytes, nil) {
		return in.str[p]
	}
	return in.bytes[p]
}

func (in *input) skipASCII(p int32, hi int32) (out int32) {
	if in == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*input).skipASCII called on nil"))
	}
	if moxierun.BytesEqual(in.bytes, nil) {
		for ; p < hi && in.str[p] < utf8.RuneSelf; p++ {
		}
	} else {
		for ; p < hi && in.bytes[p] < utf8.RuneSelf; p++ {
		}
	}
	return p
}

func (in *input) skipContinuationBytes(p int32) (out int32) {
	if in == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*input).skipContinuationBytes called on nil"))
	}
	if moxierun.BytesEqual(in.bytes, nil) {
		for ; p < int32(len(in.str)) && !utf8.RuneStart(in.str[p]); p++ {
		}
	} else {
		for ; p < int32(len(in.bytes)) && !utf8.RuneStart(in.bytes[p]); p++ {
		}
	}
	return p
}

func (in *input) appendSlice(buf []byte, b int32, e int32) (out []byte) {
	if in == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*input).appendSlice called on nil"))
	}
	if !moxierun.BytesEqual(in.bytes, nil) {
		return []byte(moxierun.Push(buf, moxierun.Reslice(in.bytes, int32(b), int32(e))...))
	}
	for i := b; i < e; i++ {
		buf = moxierun.Push(buf, in.str[i])
	}
	return []byte(buf)
}

func (in *input) copySlice(buf []byte, b int32, e int32) (out int32) {
	if in == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*input).copySlice called on nil"))
	}
	if moxierun.BytesEqual(in.bytes, nil) {
		return int32(copy(buf, moxierun.Reslice(in.str, int32(b), int32(e))))
	}
	return int32(copy(buf, moxierun.Reslice(in.bytes, int32(b), int32(e))))
}

func (in *input) copySliceAt(buf []byte, at int32, b int32, e int32) (out int32) {
	if in == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*input).copySliceAt called on nil"))
	}
	if moxierun.BytesEqual(in.bytes, nil) {
		return mxutil.CopyAt(buf, at, moxierun.Reslice(in.str, int32(b), int32(e)))
	}
	return mxutil.CopyAt(buf, at, moxierun.Reslice(in.bytes, int32(b), int32(e)))
}

func (in *input) charinfoNFC(p int32) (out uint16, res int32) {
	if in == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*input).charinfoNFC called on nil"))
	}
	if moxierun.BytesEqual(in.bytes, nil) {
		return func() (uint16, int32) {
			__moxie_recv := _nfcData()
			_ = __moxie_recv
			return __moxie_recv.lookupString(moxierun.Reslice(in.str, int32(p), int32(len(in.str))))
		}()
	}
	return func() (uint16, int32) {
		__moxie_recv := _nfcData()
		_ = __moxie_recv
		return __moxie_recv.lookup(moxierun.Reslice(in.bytes, int32(p), int32(len(in.bytes))))
	}()
}

func (in *input) charinfoNFKC(p int32) (out uint16, res int32) {
	if in == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*input).charinfoNFKC called on nil"))
	}
	if moxierun.BytesEqual(in.bytes, nil) {
		return func() (uint16, int32) {
			__moxie_recv := _nfkcData()
			_ = __moxie_recv
			return __moxie_recv.lookupString(moxierun.Reslice(in.str, int32(p), int32(len(in.str))))
		}()
	}
	return func() (uint16, int32) {
		__moxie_recv := _nfkcData()
		_ = __moxie_recv
		return __moxie_recv.lookup(moxierun.Reslice(in.bytes, int32(p), int32(len(in.bytes))))
	}()
}

func (in *input) hangul(p int32) (r rune) {
	if in == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*input).hangul called on nil"))
	}
	var size int32
	_ = size
	if moxierun.BytesEqual(in.bytes, nil) {
		if !isHangulString(moxierun.Reslice(in.str, int32(p), int32(len(in.str)))) {
			return 0
		}
		r, size = utf8.DecodeRuneInString(moxierun.Reslice(in.str, int32(p), int32(len(in.str))))
	} else {
		if !isHangul(moxierun.Reslice(in.bytes, int32(p), int32(len(in.bytes)))) {
			return 0
		}
		r, size = utf8.DecodeRune(moxierun.Reslice(in.bytes, int32(p), int32(len(in.bytes))))
	}
	if size != hangulUTF8Size {
		return 0
	}
	return r
}

//mxtogo:generated stringer
func (v input) String() string {
	return string(moxierun.Render(v))
}

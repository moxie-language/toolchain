package mxutil

import "moxieout/moxierun"

type ByteBuf []byte

func (s *ByteBuf) Add(v byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*ByteBuf).Add called on nil"))
	}
	b := *s
	_ = b
	if int32(len(b)) == int32(cap(b)) {
		var n int32 = int32(len(b)) * 2
		_ = n
		if n < 4 {
			n = 4
		}

		ns := make([]byte, 0, n)
		_ = ns
		ns = moxierun.Resize(ns, int32(len(b)))
		for i := int32(0); i < int32(len(b)); i++ {
			ns[i] = b[i]
		}
		b = ns
	}
	b = moxierun.Resize(b, int32(len(b))+1)
	b[int32(len(b))-1] = v
	*s = b
}

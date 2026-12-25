package mxsrc

import "moxieout/moxierun"

func growChunkList(out *chunkList, v []byte) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make(chunkList, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growBytesN(out *[]byte, src []byte) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	m := int32(int32(len(src)))
	_ = m
	if n+m <= int32(cap(s)) {
		s = moxierun.Resize(s, n+m)
		for i := int32(0); i < m; i++ {
			s[n+i] = src[i]
		}
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < n+m {
		nc = n + m
	}
	if nc < 4 {
		nc = 4
	}
	ns := make([]byte, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+m)
	for i := int32(0); i < m; i++ {
		ns[n+i] = src[i]
	}
	*out = ns
}

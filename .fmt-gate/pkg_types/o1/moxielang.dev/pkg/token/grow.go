package token

import "moxieout/moxierun"

func growU8s(out *[]uint8, v uint8) {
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
	ns := make([]uint8, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

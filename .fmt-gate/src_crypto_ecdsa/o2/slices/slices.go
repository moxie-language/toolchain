package slices

import (
	"moxieout/cmp"
	"moxieout/math/bits"
	"moxieout/moxierun"
	"unsafe"
)

func Growable[S ~[]E, E any](s S) (ok bool) {
	hdr := unsafe.Pointer(&s)
	_ = hdr
	if hdr == nil {
		return false
	}
	capWord := (*uintptr)(unsafe.Pointer(uintptr(hdr) + 2*unsafe.Sizeof(uintptr(0))))
	_ = capWord
	return *capWord != ^uintptr(0)
}

func Equal[S ~[]E, E any](s1 S, s2 S) (eq bool) {
	if int32(len(s1)) != int32(len(s2)) {
		return false
	}
	for __moxie_i := range s1 {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if !moxierun.Equal(s1[i], s2[i]) {
			return false
		}
	}
	return true
}

func EqualFunc[S1 ~[]E1, S2 ~[]E2, E1 any, E2 any](s1 S1, s2 S2, eq func(E1, E2) bool) (same bool) {
	if int32(len(s1)) != int32(len(s2)) {
		return false
	}
	for __moxie_i, v1 := range s1 {
		_ = __moxie_i
		_ = v1
		var i int32 = int32(__moxie_i)
		_ = i
		v2 := s2[i]
		_ = v2
		if !eq(v1, v2) {
			return false
		}
	}
	return true
}

func Compare[S ~[]E, E cmp.Ordered](s1 S, s2 S) (res int32) {
	for __moxie_i, v1 := range s1 {
		_ = __moxie_i
		_ = v1
		var i int32 = int32(__moxie_i)
		_ = i
		if i >= int32(len(s2)) {
			return +1
		}
		v2 := s2[i]
		_ = v2
		if c := cmp.Compare(v1, v2); c != 0 {
			return c
		}
	}
	if int32(len(s1)) < int32(len(s2)) {
		return -1
	}
	return 0
}

func CompareFunc[S1 ~[]E1, S2 ~[]E2, E1 any, E2 any](s1 S1, s2 S2, less func(E1, E2) int32) (res int32) {
	for __moxie_i, v1 := range s1 {
		_ = __moxie_i
		_ = v1
		var i int32 = int32(__moxie_i)
		_ = i
		if i >= int32(len(s2)) {
			return +1
		}
		v2 := s2[i]
		_ = v2
		if c := less(v1, v2); c != 0 {
			return c
		}
	}
	if int32(len(s1)) < int32(len(s2)) {
		return -1
	}
	return 0
}

func Index[S ~[]E, E any](s S, v E) (idx int32) {
	for __moxie_i := range s {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if moxierun.Equal(v, s[i]) {
			return i
		}
	}
	return -1
}

func IndexFunc[S ~[]E, E any](s S, f func(E) bool) (idx int32) {
	for __moxie_i := range s {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if f(s[i]) {
			return i
		}
	}
	return -1
}

func Contains[S ~[]E, E any](s S, v E) (found bool) {
	return Index(s, v) >= 0
}

func ContainsFunc[S ~[]E, E any](s S, f func(E) bool) (found bool) {
	return IndexFunc(s, f) >= 0
}

func Insert[S ~[]E, E any](s S, i int32, v ...E) (out S) {
	_ = s[i:]
	var m int32 = int32(len(v))
	_ = m
	if m == 0 {
		return s
	}
	var n int32 = int32(len(s))
	_ = n
	if i == n {
		return moxierun.Push(s, v...)
	}
	if n+m > int32(cap(s)) {

		s2 := moxierun.Push(s[:i], make(S, n+m-i)...)
		_ = s2

		for ci := int32(0); ci < int32(int32(len(v))); ci++ {
			s2[i+ci] = v[ci]
		}
		for ci := int32(0); ci < int32(int32(len(s)))-i; ci++ {
			s2[i+m+ci] = s[i+ci]
		}
		return s2
	}
	s = moxierun.Resize(s, n+m)

	if !overlaps(v, s[i+m:]) {

		for ci := int32(0); ci < int32(int32(len(s)))-i; ci++ {
			s[i+m+ci] = s[i+ci]
		}

		for ci := int32(0); ci < int32(int32(len(v))); ci++ {
			s[i+ci] = v[ci]
		}

		return s
	}

	for ci := int32(0); ci < int32(int32(len(v))); ci++ {
		s[n+ci] = v[ci]
	}

	rotateRight(s[i:], m)

	return s
}

func Delete[S ~[]E, E any](s S, i int32, j int32) (out S) {
	_ = s[i:j:int32(len(s))]
	if i == j {
		return s
	}
	s = moxierun.Push(s[:i], s[j:]...)
	return s
}

func DeleteFunc[S ~[]E, E any](s S, del func(E) bool) (out S) {
	i := IndexFunc(s, del)
	_ = i
	if i == -1 {
		return s
	}

	for j := i + 1; j < int32(len(s)); j++ {
		if v := s[j]; !del(v) {
			s[i] = v
			i++
		}
	}
	return s[:i]
}

func Replace[S ~[]E, E any](s S, i int32, j int32, v ...E) (out S) {
	_ = s[i:j]
	if i == j {
		return Insert(s, i, v...)
	}
	if j == int32(len(s)) {
		return moxierun.Push(s[:i], v...)
	}
	var tot int32 = int32(len(s[:i])) + int32(len(v)) + int32(len(s[j:]))
	_ = tot
	if tot > int32(cap(s)) {

		s2 := moxierun.Push(s[:i], make(S, tot-i)...)
		_ = s2
		for ci := int32(0); ci < int32(int32(len(v))); ci++ {
			s2[i+ci] = v[ci]
		}
		for ci := int32(0); ci < int32(int32(len(s)))-j; ci++ {
			s2[i+int32(len(v))+ci] = s[j+ci]
		}
		return s2
	}
	r := s[:tot]
	_ = r
	if i+int32(len(v)) <= j {

		for ci := int32(0); ci < int32(int32(len(v))); ci++ {
			r[i+ci] = v[ci]
		}
		for ci := int32(0); ci < int32(int32(len(s)))-j; ci++ {
			r[i+int32(len(v))+ci] = s[j+ci]
		}
		return r
	}

	if !overlaps(r[i+int32(len(v)):], v) {

		for ci := int32(0); ci < int32(int32(len(s)))-j; ci++ {
			r[i+int32(len(v))+ci] = s[j+ci]
		}
		for ci := int32(0); ci < int32(int32(len(v))); ci++ {
			r[i+ci] = v[ci]
		}
		return r
	}
	var y int32 = int32(len(v)) - (j - i)
	_ = y
	if !overlaps(r[i:j], v) {
		for ci := int32(0); ci < j-i; ci++ {
			r[i+ci] = v[y+ci]
		}
		for ci := int32(0); ci < y; ci++ {
			r[int32(len(s))+ci] = v[ci]
		}
		rotateRight(r[i:], y)
		return r
	}
	if !overlaps(r[int32(len(s)):], v) {
		for ci := int32(0); ci < y; ci++ {
			r[int32(len(s))+ci] = v[ci]
		}
		for ci := int32(0); ci < j-i; ci++ {
			r[i+ci] = v[y+ci]
		}
		rotateRight(r[i:], y)
		return r
	}

	k := startIdx(v, s[j:])
	_ = k
	for ci := int32(0); ci < int32(int32(len(v))); ci++ {
		r[i+ci] = v[ci]
	}
	for ci := int32(0); ci < int32(len(r))-i-int32(len(v)); ci++ {
		r[i+int32(len(v))+ci] = r[i+k+ci]
	}
	return r
}

func Clone[S ~[]E, E any](s S) (out S) {
	if moxierun.Equal(s, nil) {
		return nil
	}
	return moxierun.Push(S(nil), s...)
}

func Compact[S ~[]E, E any](s S) (out S) {
	if int32(len(s)) < 2 {
		return s
	}
	for k := int32(1); k < int32(len(s)); k++ {
		if moxierun.Equal(s[k], s[k-1]) {
			s2 := s[k:]
			_ = s2
			for k2 := int32(1); k2 < int32(len(s2)); k2++ {
				if !moxierun.Equal(s2[k2], s2[k2-1]) {
					s[k] = s2[k2]
					k++
				}
			}
			return s[:k]
		}
	}
	return s
}

func CompactFunc[S ~[]E, E any](s S, eq func(E, E) bool) (out S) {
	if int32(len(s)) < 2 {
		return s
	}
	for k := int32(1); k < int32(len(s)); k++ {
		if eq(s[k], s[k-1]) {
			s2 := s[k:]
			_ = s2
			for k2 := int32(1); k2 < int32(len(s2)); k2++ {
				if !eq(s2[k2], s2[k2-1]) {
					s[k] = s2[k2]
					k++
				}
			}
			return s[:k]
		}
	}
	return s
}

func Grow[S ~[]E, E any](s S, n int32) (out S) {
	if n < 0 {
		moxierun.Fatal(moxierun.Lit("cannot be negative"))
	}
	if n -= int32(cap(s)) - int32(len(s)); n > 0 {
		var oldLen int32 = int32(len(s))
		_ = oldLen
		s = moxierun.Resize(moxierun.Push(moxierun.Resize(s, int32(cap(s))), make([]E, n)...), oldLen)
	}
	return s
}

func Clip[S ~[]E, E any](s S) (out S) { return moxierun.Resize(s, int32(len(s))) }

func rotateLeft[E any](s []E, r int32) {
	Reverse(moxierun.Reslice(s, int32(0), int32(r)))
	Reverse(moxierun.Reslice(s, int32(r), int32(len(s))))
	Reverse(s)
}

func rotateRight[E any](s []E, r int32) { rotateLeft(s, int32(len(s))-r) }

func overlaps[E any](a []E, b []E) (ov bool) {
	if int32(len(a)) == 0 || int32(len(b)) == 0 {
		return false
	}
	elemSize := unsafe.Sizeof(a[0])
	_ = elemSize
	if elemSize == 0 {
		return false
	}

	return uintptr(unsafe.Pointer(&a[0])) <= uintptr(unsafe.Pointer(&b[int32(len(b))-1]))+(elemSize-1) && uintptr(unsafe.Pointer(&b[0])) <= uintptr(unsafe.Pointer(&a[int32(len(a))-1]))+(elemSize-1)
}

func startIdx[E any](haystack []E, needle []E) (idx int32) {
	p := &needle[0]
	_ = p
	for __moxie_i := range haystack {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if p == &haystack[i] {
			return i
		}
	}
	moxierun.Fatal(moxierun.Lit("needle not found"))
	panic("moxie: unreachable")
}

func Reverse[S ~[]E, E any](s S) {
	for i, j := int32(0), int32(int32(len(s))-1); i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func Concat[S ~[]E, E any](slices ...S) (out S) {
	var size int32 = 0
	_ = size
	for _, s := range slices {
		_ = s
		size += int32(len(s))
		if size < 0 {
			moxierun.Fatal(moxierun.Lit("len out of range"))
		}
	}

	newslice := Grow[S](nil, size)
	_ = newslice
	for _, s := range slices {
		_ = s
		newslice = moxierun.Push(newslice, s...)
	}
	return newslice
}

func Repeat[S ~[]E, E any](x S, count int32) (out S) {
	if count < 0 {
		moxierun.Fatal(moxierun.Lit("cannot be negative"))
	}
	var maxInt = ^uint32(0) >> 1
	_ = maxInt
	hi, lo := bits.Mul(uint32(int32(len(x))), uint32(count))
	_ = hi
	_ = lo
	if hi > 0 || lo > maxInt {
		moxierun.Fatal(moxierun.Lit("the result of (len(x) * count) overflows"))
	}
	newslice := make(S, int32(lo))
	_ = newslice
	var n int32 = int32(copy(newslice, x))
	_ = n
	for n < int32(len(newslice)) {
		c := int32(int32(len(newslice))) - n
		_ = c
		if c > n {
			c = n
		}
		for ci := int32(0); ci < c; ci++ {
			newslice[n+ci] = newslice[ci]
		}
		n += c
	}
	return newslice
}

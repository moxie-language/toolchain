package maps

import "moxieout/moxierun"

func Equal[M1 ~map[K]V, M2 ~map[K]V, K comparable, V any](m1 M1, m2 M2) (same bool) {
	if int32(len(m1)) != int32(len(m2)) {
		return false
	}
	for k, v1 := range m1 {
		_ = k
		_ = v1
		if v2, ok := m2[k]; !ok || !moxierun.Equal(v1, v2) {
			return false
		}
	}
	return true
}

func EqualFunc[M1 ~map[K]V1, M2 ~map[K]V2, K comparable, V1 any, V2 any](m1 M1, m2 M2, eq func(V1, V2) bool) (same bool) {
	if int32(len(m1)) != int32(len(m2)) {
		return false
	}
	for k, v1 := range m1 {
		_ = k
		_ = v1
		if v2, ok := m2[k]; !ok || !eq(v1, v2) {
			return false
		}
	}
	return true
}

func Clone[M ~map[K]V, K comparable, V any](m M) (out M) {

	if moxierun.Equal(m, nil) {
		return nil
	}
	r := M{}
	_ = r
	for k, v := range m {
		_ = k
		_ = v
		r[k] = v
	}
	return r
}

func Copy[M1 ~map[K]V, M2 ~map[K]V, K comparable, V any](dst M1, src M2) {
	for k, v := range src {
		_ = k
		_ = v
		dst[k] = v
	}
}

func DeleteFunc[M ~map[K]V, K comparable, V any](m M, del func(K, V) bool) {
	for k, v := range m {
		_ = k
		_ = v
		if del(k, v) {
			delete(m, k)
		}
	}
}

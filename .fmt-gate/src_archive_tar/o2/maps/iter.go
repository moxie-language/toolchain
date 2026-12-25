package maps

import "moxieout/iter"

func All[Map ~map[K]V, K comparable, V any](m Map) (seq iter.Seq2[K, V]) {
	return func(yield func(K, V) bool) {
		for k, v := range m {
			_ = k
			_ = v
			if !yield(k, v) {
				return
			}
		}
	}
}

func Keys[Map ~map[K]V, K comparable, V any](m Map) (seq iter.Seq[K]) {
	return func(yield func(K) bool) {
		for k := range m {
			_ = k
			if !yield(k) {
				return
			}
		}
	}
}

func Values[Map ~map[K]V, K comparable, V any](m Map) (seq iter.Seq[V]) {
	return func(yield func(V) bool) {
		for _, v := range m {
			_ = v
			if !yield(v) {
				return
			}
		}
	}
}

func Insert[Map ~map[K]V, K comparable, V any](m Map, seq iter.Seq2[K, V]) {
	for k, v := range seq {
		_ = k
		_ = v
		m[k] = v
	}
}

func Collect[K comparable, V any](seq iter.Seq2[K, V]) (out map[K]V) {
	m := map[K]V{}
	_ = m
	Insert(m, seq)
	return m
}

package heap

type Interface[T any] interface {
	Len() int32
	Less(i int32, j int32) bool
	Swap(i int32, j int32)
	Push(x T)
	Pop() T
}

func Init[T any](h Interface[T]) {
	n := h.Len()
	_ = n
	for i := n/2 - 1; i >= 0; i-- {
		down(h, i, n)
	}
}

func Push[T any](h Interface[T], x T) {
	h.Push(x)
	up(h, h.Len()-1)
}

func Pop[T any](h Interface[T]) (x T) {
	n := h.Len() - 1
	_ = n
	h.Swap(0, n)
	down(h, 0, n)
	return h.Pop()
}

func Remove[T any](h Interface[T], i int32) (x T) {
	n := h.Len() - 1
	_ = n
	if n != i {
		h.Swap(i, n)
		if !down(h, i, n) {
			up(h, i)
		}
	}
	return h.Pop()
}

func up[T any](h Interface[T], j int32) {
	for {
		i := (j - 1) / 2
		_ = i
		if i == j || !h.Less(j, i) {
			break
		}
		h.Swap(i, j)
		j = i
	}
}

func down[T any](h Interface[T], i0 int32, n int32) (b bool) {
	i := i0
	_ = i
	for {
		j1 := 2*i + 1
		_ = j1
		if j1 >= n || j1 < 0 {
			break
		}
		j := j1
		_ = j
		if j2 := j1 + 1; j2 < n && h.Less(j2, j1) {
			j = j2
		}
		if !h.Less(j, i) {
			break
		}
		h.Swap(i, j)
		i = j
	}
	return i > i0
}

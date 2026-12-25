package sort

func insertionSort_func(data lessSwap, a int32, b int32) {
	for i := a + 1; i < b; i++ {
		for j := i; j > a && data.Less(j, j-1); j-- {
			data.Swap(j, j-1)
		}
	}
}

func siftDown_func(data lessSwap, lo int32, hi int32, first int32) {
	root := lo
	_ = root
	for {
		child := 2*root + 1
		_ = child
		if child >= hi {
			break
		}
		if child+1 < hi && data.Less(first+child, first+child+1) {
			child++
		}
		if !data.Less(first+root, first+child) {
			return
		}
		data.Swap(first+root, first+child)
		root = child
	}
}

func heapSort_func(data lessSwap, a int32, b int32) {
	first := a
	_ = first
	var lo int32 = 0
	_ = lo
	hi := b - a
	_ = hi

	for i := (hi - 1) / 2; i >= 0; i-- {
		siftDown_func(data, i, hi, first)
	}

	for i := hi - 1; i >= 0; i-- {
		data.Swap(first, first+i)
		siftDown_func(data, lo, i, first)
	}
}

func pdqsort_func(data lessSwap, a int32, b int32, limit int32) {
	var maxInsertion int32 = 12
	_ = maxInsertion
	var (
		wasBalanced    = true
		wasPartitioned = true
	)
	_ = wasBalanced
	_ = wasPartitioned

	for {
		length := b - a
		_ = length
		if length <= maxInsertion {
			insertionSort_func(data, a, b)
			return
		}

		if limit == 0 {
			heapSort_func(data, a, b)
			return
		}

		if !wasBalanced {
			breakPatterns_func(data, a, b)
			limit--
		}
		pivot, hint := choosePivot_func(data, a, b)
		_ = pivot
		_ = hint
		if hint == decreasingHint {
			reverseRange_func(data, a, b)

			pivot = (b - 1) - (pivot - a)
			hint = increasingHint
		}

		if wasBalanced && wasPartitioned && hint == increasingHint {
			if partialInsertionSort_func(data, a, b) {
				return
			}
		}

		if a > 0 && !data.Less(a-1, pivot) {
			eqMid := partitionEqual_func(data, a, b, pivot)
			_ = eqMid
			a = eqMid
			continue
		}
		mid, alreadyPartitioned := partition_func(data, a, b, pivot)
		_ = mid
		_ = alreadyPartitioned
		wasPartitioned = alreadyPartitioned
		leftLen, rightLen := mid-a, b-mid
		_ = leftLen
		_ = rightLen
		balanceThreshold := length / 8
		_ = balanceThreshold
		if leftLen < rightLen {
			wasBalanced = leftLen >= balanceThreshold
			pdqsort_func(data, a, mid, limit)
			a = mid + 1
		} else {
			wasBalanced = rightLen >= balanceThreshold
			pdqsort_func(data, mid+1, b, limit)
			b = mid
		}
	}
}

func partition_func(data lessSwap, a int32, b int32, pivot int32) (newpivot int32, alreadyPartitioned bool) {
	data.Swap(a, pivot)
	i, j := a+1, b-1
	_ = i
	_ = j
	for i <= j && data.Less(i, a) {
		i++
	}
	for i <= j && !data.Less(j, a) {
		j--
	}
	if i > j {
		data.Swap(j, a)
		return j, true
	}
	data.Swap(i, j)
	i++
	j--
	for {
		for i <= j && data.Less(i, a) {
			i++
		}
		for i <= j && !data.Less(j, a) {
			j--
		}
		if i > j {
			break
		}
		data.Swap(i, j)
		i++
		j--
	}
	data.Swap(j, a)
	return j, false
}

func partitionEqual_func(data lessSwap, a int32, b int32, pivot int32) (newpivot int32) {
	data.Swap(a, pivot)
	i, j := a+1, b-1
	_ = i
	_ = j
	for {
		for i <= j && !data.Less(a, i) {
			i++
		}
		for i <= j && data.Less(a, j) {
			j--
		}
		if i > j {
			break
		}
		data.Swap(i, j)
		i++
		j--
	}
	return i
}

func partialInsertionSort_func(data lessSwap, a int32, b int32) (sorted bool) {
	var (
		maxSteps         int32 = 5
		shortestShifting int32 = 50
	)
	_ = maxSteps
	_ = shortestShifting

	i := a + 1
	_ = i
	for j := int32(0); j < maxSteps; j++ {
		for i < b && !data.Less(i, i-1) {
			i++
		}
		if i == b {
			return true
		}
		if b-a < shortestShifting {
			return false
		}
		data.Swap(i, i-1)

		if i-a >= 2 {
			for k := i - 1; k >= 1; k-- {
				if !data.Less(k, k-1) {
					break
				}
				data.Swap(k, k-1)
			}
		}

		if b-i >= 2 {
			for k := i + 1; k < b; k++ {
				if !data.Less(k, k-1) {
					break
				}
				data.Swap(k, k-1)
			}
		}
	}
	return false
}

func breakPatterns_func(data lessSwap, a int32, b int32) {
	length := b - a
	_ = length
	if length >= 8 {
		random := xorshift(length)
		_ = random
		modulus := nextPowerOfTwo(length)
		_ = modulus
		for idx := a + (length/4)*2 - 1; idx <= a+(length/4)*2+1; idx++ {
			other := int32(uint32(random.Next()) & (modulus - 1))
			_ = other
			if other >= length {
				other -= length
			}
			data.Swap(idx, a+other)
		}
	}
}

func choosePivot_func(data lessSwap, a int32, b int32) (pivot int32, hint sortedHint) {
	var (
		shortestNinther int32 = 50
		maxSwaps        int32 = 4 * 3
	)
	_ = shortestNinther
	_ = maxSwaps

	l := b - a
	_ = l
	var (
		swaps int32
		i     = a + l/4*1
		j     = a + l/4*2
		k     = a + l/4*3
	)
	_ = swaps
	_ = i
	_ = j
	_ = k

	if l >= 8 {
		if l >= shortestNinther {

			i = medianAdjacent_func(data, i, &swaps)
			j = medianAdjacent_func(data, j, &swaps)
			k = medianAdjacent_func(data, k, &swaps)
		}

		j = median_func(data, i, j, k, &swaps)
	}
	switch swaps {
	case 0:
		return j, increasingHint
	case maxSwaps:
		return j, decreasingHint
	default:
		return j, unknownHint
	}
	panic("moxie: unreachable")
}

func order2_func(data lessSwap, a int32, b int32, swaps *int32) (x int32, y int32) {
	if data.Less(b, a) {
		*swaps++
		return b, a
	}
	return a, b
}

func median_func(data lessSwap, a int32, b int32, c int32, swaps *int32) (m int32) {
	a, b = order2_func(data, a, b, swaps)
	b, c = order2_func(data, b, c, swaps)
	a, b = order2_func(data, a, b, swaps)
	return b
}

func medianAdjacent_func(data lessSwap, a int32, swaps *int32) (m int32) {
	return median_func(data, a-1, a, a+1, swaps)
}

func reverseRange_func(data lessSwap, a int32, b int32) {
	i := a
	_ = i
	j := b - 1
	_ = j
	for i < j {
		data.Swap(i, j)
		i++
		j--
	}
}

func swapRange_func(data lessSwap, a int32, b int32, n int32) {
	for i := int32(0); i < n; i++ {
		data.Swap(a+i, b+i)
	}
}

func stable_func(data lessSwap, n int32) {
	var blockSize int32 = 20
	_ = blockSize
	var (
		a int32 = int32(0)
		b int32 = int32(blockSize)
	)
	_ = a
	_ = b
	for b <= n {
		insertionSort_func(data, a, b)
		a = b
		b += blockSize
	}
	insertionSort_func(data, a, n)
	for blockSize < n {
		a, b = 0, 2*blockSize
		for b <= n {
			symMerge_func(data, a, a+blockSize, b)
			a = b
			b += 2 * blockSize
		}
		if m := int32(a + blockSize); m < n {
			symMerge_func(data, a, m, n)
		}
		blockSize *= 2
	}
}

func symMerge_func(data lessSwap, a int32, m int32, b int32) {

	if m-a == 1 {

		i := m
		_ = i
		j := b
		_ = j
		for i < j {
			h := int32(uint32(i+j) >> 1)
			_ = h
			if data.Less(h, a) {
				i = h + 1
			} else {
				j = h
			}
		}

		for k := a; k < i-1; k++ {
			data.Swap(k, k+1)
		}
		return
	}

	if b-m == 1 {

		i := a
		_ = i
		j := m
		_ = j
		for i < j {
			h := int32(uint32(i+j) >> 1)
			_ = h
			if !data.Less(m, h) {
				i = h + 1
			} else {
				j = h
			}
		}

		for k := m; k > i; k-- {
			data.Swap(k, k-1)
		}
		return
	}
	mid := int32(uint32(a+b) >> 1)
	_ = mid
	n := mid + m
	_ = n
	var start, r int32
	_ = start
	_ = r
	if m > mid {
		start = n - b
		r = mid
	} else {
		start = a
		r = m
	}
	p := n - 1
	_ = p
	for start < r {
		c := int32(uint32(start+r) >> 1)
		_ = c
		if !data.Less(p-c, c) {
			start = c + 1
		} else {
			r = c
		}
	}
	end := n - start
	_ = end
	if start < m && m < end {
		rotate_func(data, start, m, end)
	}
	if a < start && start < mid {
		symMerge_func(data, a, start, mid)
	}
	if mid < end && end < b {
		symMerge_func(data, mid, end, b)
	}
}

func rotate_func(data lessSwap, a int32, m int32, b int32) {
	i := m - a
	_ = i
	j := b - m
	_ = j
	for i != j {
		if i > j {
			swapRange_func(data, m-i, m, j)
			i -= j
		} else {
			swapRange_func(data, m-i, m+j-i, i)
			j -= i
		}
	}

	swapRange_func(data, m-i, m, i)
}

package slices

func insertionSortCmpFunc[E any](data []E, a int32, b int32, less func(ea E, eb E) int32) {
	for i := a + 1; i < b; i++ {
		for j := i; j > a && (less(data[j], data[j-1]) < 0); j-- {
			data[j], data[j-1] = data[j-1], data[j]
		}
	}
}

func siftDownCmpFunc[E any](data []E, lo int32, hi int32, first int32, less func(ea E, eb E) int32) {
	root := lo
	_ = root
	for {
		child := 2*root + 1
		_ = child
		if child >= hi {
			break
		}
		if child+1 < hi && (less(data[first+child], data[first+child+1]) < 0) {
			child++
		}
		if !(less(data[first+root], data[first+child]) < 0) {
			return
		}
		data[first+root], data[first+child] = data[first+child], data[first+root]
		root = child
	}
}

func heapSortCmpFunc[E any](data []E, a int32, b int32, less func(ea E, eb E) int32) {
	first := a
	_ = first
	var lo int32 = 0
	_ = lo
	hi := b - a
	_ = hi

	for i := (hi - 1) / 2; i >= 0; i-- {
		siftDownCmpFunc(data, i, hi, first, less)
	}

	for i := hi - 1; i >= 0; i-- {
		data[first], data[first+i] = data[first+i], data[first]
		siftDownCmpFunc(data, lo, i, first, less)
	}
}

func pdqsortCmpFunc[E any](data []E, a int32, b int32, limit int32, less func(ea E, eb E) int32) {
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
			insertionSortCmpFunc(data, a, b, less)
			return
		}

		if limit == 0 {
			heapSortCmpFunc(data, a, b, less)
			return
		}

		if !wasBalanced {
			breakPatternsCmpFunc(data, a, b, less)
			limit--
		}
		pivot, hint := choosePivotCmpFunc(data, a, b, less)
		_ = pivot
		_ = hint
		if hint == decreasingHint {
			reverseRangeCmpFunc(data, a, b, less)

			pivot = (b - 1) - (pivot - a)
			hint = increasingHint
		}

		if wasBalanced && wasPartitioned && hint == increasingHint {
			if partialInsertionSortCmpFunc(data, a, b, less) {
				return
			}
		}

		if a > 0 && !(less(data[a-1], data[pivot]) < 0) {
			midEq := partitionEqualCmpFunc(data, a, b, pivot, less)
			_ = midEq
			a = midEq
			continue
		}
		mid, alreadyPartitioned := partitionCmpFunc(data, a, b, pivot, less)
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
			pdqsortCmpFunc(data, a, mid, limit, less)
			a = mid + 1
		} else {
			wasBalanced = rightLen >= balanceThreshold
			pdqsortCmpFunc(data, mid+1, b, limit, less)
			b = mid
		}
	}
}

func partitionCmpFunc[E any](data []E, a int32, b int32, pivot int32, less func(ea E, eb E) int32) (newpivot int32, alreadyPartitioned bool) {
	data[a], data[pivot] = data[pivot], data[a]
	i, j := a+1, b-1
	_ = i
	_ = j
	for i <= j && (less(data[i], data[a]) < 0) {
		i++
	}
	for i <= j && !(less(data[j], data[a]) < 0) {
		j--
	}
	if i > j {
		data[j], data[a] = data[a], data[j]
		return j, true
	}
	data[i], data[j] = data[j], data[i]
	i++
	j--
	for {
		for i <= j && (less(data[i], data[a]) < 0) {
			i++
		}
		for i <= j && !(less(data[j], data[a]) < 0) {
			j--
		}
		if i > j {
			break
		}
		data[i], data[j] = data[j], data[i]
		i++
		j--
	}
	data[j], data[a] = data[a], data[j]
	return j, false
}

func partitionEqualCmpFunc[E any](data []E, a int32, b int32, pivot int32, less func(ea E, eb E) int32) (newpivot int32) {
	data[a], data[pivot] = data[pivot], data[a]
	i, j := a+1, b-1
	_ = i
	_ = j
	for {
		for i <= j && !(less(data[a], data[i]) < 0) {
			i++
		}
		for i <= j && (less(data[a], data[j]) < 0) {
			j--
		}
		if i > j {
			break
		}
		data[i], data[j] = data[j], data[i]
		i++
		j--
	}
	return i
}

func partialInsertionSortCmpFunc[E any](data []E, a int32, b int32, less func(ea E, eb E) int32) (sorted bool) {
	var (
		maxSteps         int32 = 5
		shortestShifting int32 = 50
	)
	_ = maxSteps
	_ = shortestShifting

	i := a + 1
	_ = i
	for j := int32(0); j < maxSteps; j++ {
		for i < b && !(less(data[i], data[i-1]) < 0) {
			i++
		}
		if i == b {
			return true
		}
		if b-a < shortestShifting {
			return false
		}
		data[i], data[i-1] = data[i-1], data[i]

		if i-a >= 2 {
			for k := i - 1; k >= 1; k-- {
				if !(less(data[k], data[k-1]) < 0) {
					break
				}
				data[k], data[k-1] = data[k-1], data[k]
			}
		}

		if b-i >= 2 {
			for k := i + 1; k < b; k++ {
				if !(less(data[k], data[k-1]) < 0) {
					break
				}
				data[k], data[k-1] = data[k-1], data[k]
			}
		}
	}
	return false
}

func breakPatternsCmpFunc[E any](data []E, a int32, b int32, less func(ea E, eb E) int32) {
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
			data[idx], data[a+other] = data[a+other], data[idx]
		}
	}
}

func choosePivotCmpFunc[E any](data []E, a int32, b int32, less func(ea E, eb E) int32) (pivot int32, hint sortedHint) {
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

			i = medianAdjacentCmpFunc(data, i, &swaps, less)
			j = medianAdjacentCmpFunc(data, j, &swaps, less)
			k = medianAdjacentCmpFunc(data, k, &swaps, less)
		}

		j = medianCmpFunc(data, i, j, k, &swaps, less)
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

func order2CmpFunc[E any](data []E, a int32, b int32, swaps *int32, less func(ea E, eb E) int32) (x int32, y int32) {
	if less(data[b], data[a]) < 0 {
		*swaps++
		return b, a
	}
	return a, b
}

func medianCmpFunc[E any](data []E, a int32, b int32, c int32, swaps *int32, less func(ea E, eb E) int32) (m int32) {
	a, b = order2CmpFunc(data, a, b, swaps, less)
	b, c = order2CmpFunc(data, b, c, swaps, less)
	a, b = order2CmpFunc(data, a, b, swaps, less)
	return b
}

func medianAdjacentCmpFunc[E any](data []E, a int32, swaps *int32, less func(ea E, eb E) int32) (m int32) {
	return medianCmpFunc(data, a-1, a, a+1, swaps, less)
}

func reverseRangeCmpFunc[E any](data []E, a int32, b int32, less func(ea E, eb E) int32) {
	i := a
	_ = i
	j := b - 1
	_ = j
	for i < j {
		data[i], data[j] = data[j], data[i]
		i++
		j--
	}
}

func swapRangeCmpFunc[E any](data []E, a int32, b int32, n int32, less func(ea E, eb E) int32) {
	for i := int32(0); i < n; i++ {
		data[a+i], data[b+i] = data[b+i], data[a+i]
	}
}

func stableCmpFunc[E any](data []E, n int32, less func(ea E, eb E) int32) {
	var blockSize int32 = 20
	_ = blockSize
	var (
		a int32 = int32(0)
		b int32 = int32(blockSize)
	)
	_ = a
	_ = b
	for b <= n {
		insertionSortCmpFunc(data, a, b, less)
		a = b
		b += blockSize
	}
	insertionSortCmpFunc(data, a, n, less)
	for blockSize < n {
		a, b = 0, 2*blockSize
		for b <= n {
			symMergeCmpFunc(data, a, a+blockSize, b, less)
			a = b
			b += 2 * blockSize
		}
		if m := int32(a + blockSize); m < n {
			symMergeCmpFunc(data, a, m, n, less)
		}
		blockSize *= 2
	}
}

func symMergeCmpFunc[E any](data []E, a int32, m int32, b int32, less func(ea E, eb E) int32) {

	if m-a == 1 {

		i := m
		_ = i
		j := b
		_ = j
		for i < j {
			h := int32(uint32(i+j) >> 1)
			_ = h
			if less(data[h], data[a]) < 0 {
				i = h + 1
			} else {
				j = h
			}
		}

		for k := a; k < i-1; k++ {
			data[k], data[k+1] = data[k+1], data[k]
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
			if !(less(data[m], data[h]) < 0) {
				i = h + 1
			} else {
				j = h
			}
		}

		for k := m; k > i; k-- {
			data[k], data[k-1] = data[k-1], data[k]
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
		if !(less(data[p-c], data[c]) < 0) {
			start = c + 1
		} else {
			r = c
		}
	}
	end := n - start
	_ = end
	if start < m && m < end {
		rotateCmpFunc(data, start, m, end, less)
	}
	if a < start && start < mid {
		symMergeCmpFunc(data, a, start, mid, less)
	}
	if mid < end && end < b {
		symMergeCmpFunc(data, mid, end, b, less)
	}
}

func rotateCmpFunc[E any](data []E, a int32, m int32, b int32, less func(ea E, eb E) int32) {
	i := m - a
	_ = i
	j := b - m
	_ = j
	for i != j {
		if i > j {
			swapRangeCmpFunc(data, m-i, m, j, less)
			i -= j
		} else {
			swapRangeCmpFunc(data, m-i, m+j-i, i, less)
			j -= i
		}
	}

	swapRangeCmpFunc(data, m-i, m, i, less)
}

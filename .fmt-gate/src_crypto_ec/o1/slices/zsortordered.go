package slices

import "moxieout/cmp"

func insertionSortOrdered[E cmp.Ordered](data []E, a int32, b int32) {
	for i := a + 1; i < b; i++ {
		for j := i; j > a && cmp.Less(data[j], data[j-1]); j-- {
			data[j], data[j-1] = data[j-1], data[j]
		}
	}
}

func siftDownOrdered[E cmp.Ordered](data []E, lo int32, hi int32, first int32) {
	root := lo
	_ = root
	for {
		child := 2*root + 1
		_ = child
		if child >= hi {
			break
		}
		if child+1 < hi && cmp.Less(data[first+child], data[first+child+1]) {
			child++
		}
		if !cmp.Less(data[first+root], data[first+child]) {
			return
		}
		data[first+root], data[first+child] = data[first+child], data[first+root]
		root = child
	}
}

func heapSortOrdered[E cmp.Ordered](data []E, a int32, b int32) {
	first := a
	_ = first
	var lo int32 = 0
	_ = lo
	hi := b - a
	_ = hi

	for i := (hi - 1) / 2; i >= 0; i-- {
		siftDownOrdered(data, i, hi, first)
	}

	for i := hi - 1; i >= 0; i-- {
		data[first], data[first+i] = data[first+i], data[first]
		siftDownOrdered(data, lo, i, first)
	}
}

func pdqsortOrdered[E cmp.Ordered](data []E, a int32, b int32, limit int32) {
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
			insertionSortOrdered(data, a, b)
			return
		}

		if limit == 0 {
			heapSortOrdered(data, a, b)
			return
		}

		if !wasBalanced {
			breakPatternsOrdered(data, a, b)
			limit--
		}
		pivot, hint := choosePivotOrdered(data, a, b)
		_ = pivot
		_ = hint
		if hint == decreasingHint {
			reverseRangeOrdered(data, a, b)

			pivot = (b - 1) - (pivot - a)
			hint = increasingHint
		}

		if wasBalanced && wasPartitioned && hint == increasingHint {
			if partialInsertionSortOrdered(data, a, b) {
				return
			}
		}

		if a > 0 && !cmp.Less(data[a-1], data[pivot]) {
			midEq := partitionEqualOrdered(data, a, b, pivot)
			_ = midEq
			a = midEq
			continue
		}
		mid, alreadyPartitioned := partitionOrdered(data, a, b, pivot)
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
			pdqsortOrdered(data, a, mid, limit)
			a = mid + 1
		} else {
			wasBalanced = rightLen >= balanceThreshold
			pdqsortOrdered(data, mid+1, b, limit)
			b = mid
		}
	}
}

func partitionOrdered[E cmp.Ordered](data []E, a int32, b int32, pivot int32) (newpivot int32, alreadyPartitioned bool) {
	data[a], data[pivot] = data[pivot], data[a]
	i, j := a+1, b-1
	_ = i
	_ = j
	for i <= j && cmp.Less(data[i], data[a]) {
		i++
	}
	for i <= j && !cmp.Less(data[j], data[a]) {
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
		for i <= j && cmp.Less(data[i], data[a]) {
			i++
		}
		for i <= j && !cmp.Less(data[j], data[a]) {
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

func partitionEqualOrdered[E cmp.Ordered](data []E, a int32, b int32, pivot int32) (newpivot int32) {
	data[a], data[pivot] = data[pivot], data[a]
	i, j := a+1, b-1
	_ = i
	_ = j
	for {
		for i <= j && !cmp.Less(data[a], data[i]) {
			i++
		}
		for i <= j && cmp.Less(data[a], data[j]) {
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

func partialInsertionSortOrdered[E cmp.Ordered](data []E, a int32, b int32) (sorted bool) {
	var (
		maxSteps         int32 = 5
		shortestShifting int32 = 50
	)
	_ = maxSteps
	_ = shortestShifting

	i := a + 1
	_ = i
	for j := int32(0); j < maxSteps; j++ {
		for i < b && !cmp.Less(data[i], data[i-1]) {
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
				if !cmp.Less(data[k], data[k-1]) {
					break
				}
				data[k], data[k-1] = data[k-1], data[k]
			}
		}

		if b-i >= 2 {
			for k := i + 1; k < b; k++ {
				if !cmp.Less(data[k], data[k-1]) {
					break
				}
				data[k], data[k-1] = data[k-1], data[k]
			}
		}
	}
	return false
}

func breakPatternsOrdered[E cmp.Ordered](data []E, a int32, b int32) {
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

func choosePivotOrdered[E cmp.Ordered](data []E, a int32, b int32) (pivot int32, hint sortedHint) {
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

			i = medianAdjacentOrdered(data, i, &swaps)
			j = medianAdjacentOrdered(data, j, &swaps)
			k = medianAdjacentOrdered(data, k, &swaps)
		}

		j = medianOrdered(data, i, j, k, &swaps)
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

func order2Ordered[E cmp.Ordered](data []E, a int32, b int32, swaps *int32) (x int32, y int32) {
	if cmp.Less(data[b], data[a]) {
		*swaps++
		return b, a
	}
	return a, b
}

func medianOrdered[E cmp.Ordered](data []E, a int32, b int32, c int32, swaps *int32) (m int32) {
	a, b = order2Ordered(data, a, b, swaps)
	b, c = order2Ordered(data, b, c, swaps)
	a, b = order2Ordered(data, a, b, swaps)
	return b
}

func medianAdjacentOrdered[E cmp.Ordered](data []E, a int32, swaps *int32) (m int32) {
	return medianOrdered(data, a-1, a, a+1, swaps)
}

func reverseRangeOrdered[E cmp.Ordered](data []E, a int32, b int32) {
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

func swapRangeOrdered[E cmp.Ordered](data []E, a int32, b int32, n int32) {
	for i := int32(0); i < n; i++ {
		data[a+i], data[b+i] = data[b+i], data[a+i]
	}
}

func stableOrdered[E cmp.Ordered](data []E, n int32) {
	var blockSize int32 = 20
	_ = blockSize
	var (
		a int32 = int32(0)
		b int32 = int32(blockSize)
	)
	_ = a
	_ = b
	for b <= n {
		insertionSortOrdered(data, a, b)
		a = b
		b += blockSize
	}
	insertionSortOrdered(data, a, n)
	for blockSize < n {
		a, b = 0, 2*blockSize
		for b <= n {
			symMergeOrdered(data, a, a+blockSize, b)
			a = b
			b += 2 * blockSize
		}
		if m := int32(a + blockSize); m < n {
			symMergeOrdered(data, a, m, n)
		}
		blockSize *= 2
	}
}

func symMergeOrdered[E cmp.Ordered](data []E, a int32, m int32, b int32) {

	if m-a == 1 {

		i := m
		_ = i
		j := b
		_ = j
		for i < j {
			h := int32(uint32(i+j) >> 1)
			_ = h
			if cmp.Less(data[h], data[a]) {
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
			if !cmp.Less(data[m], data[h]) {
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
		if !cmp.Less(data[p-c], data[c]) {
			start = c + 1
		} else {
			r = c
		}
	}
	end := n - start
	_ = end
	if start < m && m < end {
		rotateOrdered(data, start, m, end)
	}
	if a < start && start < mid {
		symMergeOrdered(data, a, start, mid)
	}
	if mid < end && end < b {
		symMergeOrdered(data, mid, end, b)
	}
}

func rotateOrdered[E cmp.Ordered](data []E, a int32, m int32, b int32) {
	i := m - a
	_ = i
	j := b - m
	_ = j
	for i != j {
		if i > j {
			swapRangeOrdered(data, m-i, m, j)
			i -= j
		} else {
			swapRangeOrdered(data, m-i, m+j-i, i)
			j -= i
		}
	}

	swapRangeOrdered(data, m-i, m, i)
}

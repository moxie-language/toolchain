package suffixarray

import "moxieout/moxierun"

func text_64(text []byte, sa []int64) {
	if int32(int64(int32(len(text)))) != int32(len(text)) || int32(len(text)) != int32(len(sa)) {
		moxierun.Fatal(moxierun.Lit("suffixarray: misuse of text_64"))
	}
	sais_8_64(text, 256, sa, make([]int64, 2*256))
}

func sais_8_64(text []byte, textMax int32, sa []int64, tmp []int64) {
	if int32(len(sa)) != int32(len(text)) || int32(len(tmp)) < textMax {
		moxierun.Fatal(moxierun.Lit("suffixarray: misuse of sais_8_64"))
	}

	if int32(len(text)) == 0 {
		return
	}
	if int32(len(text)) == 1 {
		sa[0] = 0
		return
	}

	var freq, bucket []int64
	_ = freq
	_ = bucket
	if int32(len(tmp)) >= 2*textMax {
		freq = make([]int64, textMax)
		bucket = make([]int64, textMax)
		freq[0] = -1
	} else {
		freq = nil
		bucket = make([]int64, textMax)
	}

	numLMS := placeLMS_8_64(text, sa, freq, bucket)
	_ = numLMS
	if numLMS <= 1 {

	} else {
		induceSubL_8_64(text, sa, freq, bucket)
		induceSubS_8_64(text, sa, freq, bucket)
		length_8_64(text, sa, numLMS)
		maxID := assignID_8_64(text, sa, numLMS)
		_ = maxID
		if maxID < numLMS {
			map_64(sa, numLMS)
			recurse_64(sa, tmp, numLMS, maxID)
			unmap_8_64(text, sa, numLMS)
		} else {

			for i := int32(0); i < numLMS; i++ {
				sa[i] = sa[int32(len(sa))-numLMS+i]
			}
		}
		expand_8_64(text, freq, bucket, sa, numLMS)
	}
	induceL_8_64(text, sa, freq, bucket)
	induceS_8_64(text, sa, freq, bucket)

	tmp[0] = -1
}

func sais_32(text []int32, textMax int32, sa []int32, tmp []int32) {
	if int32(len(sa)) != int32(len(text)) || int32(len(tmp)) < textMax {
		moxierun.Fatal(moxierun.Lit("suffixarray: misuse of sais_32"))
	}

	if int32(len(text)) == 0 {
		return
	}
	if int32(len(text)) == 1 {
		sa[0] = 0
		return
	}

	var freq, bucket []int32
	_ = freq
	_ = bucket
	if int32(len(tmp)) >= 2*textMax {
		freq = make([]int32, textMax)
		bucket = make([]int32, textMax)
		freq[0] = -1
	} else {
		freq = nil
		bucket = make([]int32, textMax)
	}

	numLMS := placeLMS_32(text, sa, freq, bucket)
	_ = numLMS
	if numLMS <= 1 {

	} else {
		induceSubL_32(text, sa, freq, bucket)
		induceSubS_32(text, sa, freq, bucket)
		length_32(text, sa, numLMS)
		maxID := assignID_32(text, sa, numLMS)
		_ = maxID
		if maxID < numLMS {
			map_32(sa, numLMS)
			recurse_32(sa, tmp, numLMS, maxID)
			unmap_32(text, sa, numLMS)
		} else {

			for i := int32(0); i < numLMS; i++ {
				sa[i] = sa[int32(len(sa))-numLMS+i]
			}
		}
		expand_32(text, freq, bucket, sa, numLMS)
	}
	induceL_32(text, sa, freq, bucket)
	induceS_32(text, sa, freq, bucket)

	tmp[0] = -1
}

func sais_64(text []int64, textMax int32, sa []int64, tmp []int64) {
	if int32(len(sa)) != int32(len(text)) || int32(len(tmp)) < textMax {
		moxierun.Fatal(moxierun.Lit("suffixarray: misuse of sais_64"))
	}

	if int32(len(text)) == 0 {
		return
	}
	if int32(len(text)) == 1 {
		sa[0] = 0
		return
	}

	var freq, bucket []int64
	_ = freq
	_ = bucket
	if int32(len(tmp)) >= 2*textMax {
		freq = make([]int64, textMax)
		bucket = make([]int64, textMax)
		freq[0] = -1
	} else {
		freq = nil
		bucket = make([]int64, textMax)
	}

	numLMS := placeLMS_64(text, sa, freq, bucket)
	_ = numLMS
	if numLMS <= 1 {

	} else {
		induceSubL_64(text, sa, freq, bucket)
		induceSubS_64(text, sa, freq, bucket)
		length_64(text, sa, numLMS)
		maxID := assignID_64(text, sa, numLMS)
		_ = maxID
		if maxID < numLMS {
			map_64(sa, numLMS)
			recurse_64(sa, tmp, numLMS, maxID)
			unmap_64(text, sa, numLMS)
		} else {

			for i := int32(0); i < numLMS; i++ {
				sa[i] = sa[int32(len(sa))-numLMS+i]
			}
		}
		expand_64(text, freq, bucket, sa, numLMS)
	}
	induceL_64(text, sa, freq, bucket)
	induceS_64(text, sa, freq, bucket)

	tmp[0] = -1
}

func freq_8_64(text []byte, freq []int64, bucket []int64) (out []int64) {
	if freq != nil && freq[0] >= 0 {
		return freq
	}
	if freq == nil {
		freq = bucket
	}
	freq = moxierun.Resize(freq, 256)
	clear(freq)
	for _, c := range text {
		_ = c
		freq[c]++
	}
	return freq
}

func freq_32(text []int32, freq []int32, bucket []int32) (out []int32) {
	if freq != nil && freq[0] >= 0 {
		return freq
	}
	if freq == nil {
		freq = bucket
	}
	clear(freq)
	for _, c := range text {
		_ = c
		freq[c]++
	}
	return freq
}

func freq_64(text []int64, freq []int64, bucket []int64) (out []int64) {
	if freq != nil && freq[0] >= 0 {
		return freq
	}
	if freq == nil {
		freq = bucket
	}
	clear(freq)
	for _, c := range text {
		_ = c
		freq[c]++
	}
	return freq
}

func bucketMin_8_64(text []byte, freq []int64, bucket []int64) {
	freq = freq_8_64(text, freq, bucket)
	freq = moxierun.Resize(freq, 256)
	bucket = moxierun.Resize(bucket, 256)
	total := int64(0)
	_ = total
	for __moxie_i, n := range freq {
		_ = __moxie_i
		_ = n
		var i int32 = int32(__moxie_i)
		_ = i
		bucket[i] = total
		total += n
	}
}

func bucketMin_32(text []int32, freq []int32, bucket []int32) {
	freq = freq_32(text, freq, bucket)
	total := int32(0)
	_ = total
	for __moxie_i, n := range freq {
		_ = __moxie_i
		_ = n
		var i int32 = int32(__moxie_i)
		_ = i
		bucket[i] = total
		total += n
	}
}

func bucketMin_64(text []int64, freq []int64, bucket []int64) {
	freq = freq_64(text, freq, bucket)
	total := int64(0)
	_ = total
	for __moxie_i, n := range freq {
		_ = __moxie_i
		_ = n
		var i int32 = int32(__moxie_i)
		_ = i
		bucket[i] = total
		total += n
	}
}

func bucketMax_8_64(text []byte, freq []int64, bucket []int64) {
	freq = freq_8_64(text, freq, bucket)
	freq = moxierun.Resize(freq, 256)
	bucket = moxierun.Resize(bucket, 256)
	total := int64(0)
	_ = total
	for __moxie_i, n := range freq {
		_ = __moxie_i
		_ = n
		var i int32 = int32(__moxie_i)
		_ = i
		total += n
		bucket[i] = total
	}
}

func bucketMax_32(text []int32, freq []int32, bucket []int32) {
	freq = freq_32(text, freq, bucket)
	total := int32(0)
	_ = total
	for __moxie_i, n := range freq {
		_ = __moxie_i
		_ = n
		var i int32 = int32(__moxie_i)
		_ = i
		total += n
		bucket[i] = total
	}
}

func bucketMax_64(text []int64, freq []int64, bucket []int64) {
	freq = freq_64(text, freq, bucket)
	total := int64(0)
	_ = total
	for __moxie_i, n := range freq {
		_ = __moxie_i
		_ = n
		var i int32 = int32(__moxie_i)
		_ = i
		total += n
		bucket[i] = total
	}
}

func placeLMS_8_64(text []byte, sa []int64, freq []int64, bucket []int64) (out int32) {
	bucketMax_8_64(text, freq, bucket)
	var numLMS int32 = 0
	_ = numLMS
	lastB := int64(-1)
	_ = lastB
	bucket = moxierun.Resize(bucket, 256)

	c0, c1, isTypeS := byte(0), byte(0), false
	_ = c0
	_ = c1
	_ = isTypeS
	for i := int32(int32(len(text)) - 1); i >= 0; i-- {
		c0, c1 = text[i], c0
		if c0 < c1 {
			isTypeS = true
		} else if c0 > c1 && isTypeS {
			isTypeS = false

			b := bucket[c1] - 1
			_ = b
			bucket[c1] = b
			sa[b] = int64(i + 1)
			lastB = b
			numLMS++
		}
	}

	if numLMS > 1 {
		sa[lastB] = 0
	}
	return numLMS
}

func placeLMS_32(text []int32, sa []int32, freq []int32, bucket []int32) (out int32) {
	bucketMax_32(text, freq, bucket)
	var numLMS int32 = 0
	_ = numLMS
	lastB := int32(-1)
	_ = lastB

	c0, c1, isTypeS := int32(0), int32(0), false
	_ = c0
	_ = c1
	_ = isTypeS
	for i := int32(int32(len(text)) - 1); i >= 0; i-- {
		c0, c1 = text[i], c0
		if c0 < c1 {
			isTypeS = true
		} else if c0 > c1 && isTypeS {
			isTypeS = false

			b := bucket[c1] - 1
			_ = b
			bucket[c1] = b
			sa[b] = int32(i + 1)
			lastB = b
			numLMS++
		}
	}

	if numLMS > 1 {
		sa[lastB] = 0
	}
	return numLMS
}

func placeLMS_64(text []int64, sa []int64, freq []int64, bucket []int64) (out int32) {
	bucketMax_64(text, freq, bucket)
	var numLMS int32 = 0
	_ = numLMS
	lastB := int64(-1)
	_ = lastB

	c0, c1, isTypeS := int64(0), int64(0), false
	_ = c0
	_ = c1
	_ = isTypeS
	for i := int32(int32(len(text)) - 1); i >= 0; i-- {
		c0, c1 = text[i], c0
		if c0 < c1 {
			isTypeS = true
		} else if c0 > c1 && isTypeS {
			isTypeS = false

			b := bucket[c1] - 1
			_ = b
			bucket[c1] = b
			sa[b] = int64(i + 1)
			lastB = b
			numLMS++
		}
	}

	if numLMS > 1 {
		sa[lastB] = 0
	}
	return numLMS
}

func induceSubL_8_64(text []byte, sa []int64, freq []int64, bucket []int64) {

	bucketMin_8_64(text, freq, bucket)
	bucket = moxierun.Resize(bucket, 256)
	var k int32 = int32(len(text)) - 1
	_ = k
	c0, c1 := text[k-1], text[k]
	_ = c0
	_ = c1
	if c0 < c1 {
		k = -k
	}

	cB := c1
	_ = cB
	b := bucket[cB]
	_ = b
	sa[b] = int64(k)
	b++
	for i := int32(0); i < int32(len(sa)); i++ {
		j := int32(sa[i])
		_ = j
		if j == 0 {

			continue
		}
		if j < 0 {

			sa[i] = int64(-j)
			continue
		}
		sa[i] = 0

		kk := j - 1
		_ = kk
		cc0, cc1 := text[kk-1], text[kk]
		_ = cc0
		_ = cc1
		if cc0 < cc1 {
			kk = -kk
		}
		if cB != cc1 {
			bucket[cB] = b
			cB = cc1
			b = bucket[cB]
		}
		sa[b] = int64(kk)
		b++
	}
}

func induceSubL_32(text []int32, sa []int32, freq []int32, bucket []int32) {

	bucketMin_32(text, freq, bucket)
	var k int32 = int32(len(text)) - 1
	_ = k
	c0, c1 := text[k-1], text[k]
	_ = c0
	_ = c1
	if c0 < c1 {
		k = -k
	}

	cB := c1
	_ = cB
	b := bucket[cB]
	_ = b
	sa[b] = int32(k)
	b++
	for i := int32(0); i < int32(len(sa)); i++ {
		j := int32(sa[i])
		_ = j
		if j == 0 {

			continue
		}
		if j < 0 {

			sa[i] = int32(-j)
			continue
		}
		sa[i] = 0

		kk := j - 1
		_ = kk
		cc0, cc1 := text[kk-1], text[kk]
		_ = cc0
		_ = cc1
		if cc0 < cc1 {
			kk = -kk
		}
		if cB != cc1 {
			bucket[cB] = b
			cB = cc1
			b = bucket[cB]
		}
		sa[b] = int32(kk)
		b++
	}
}

func induceSubL_64(text []int64, sa []int64, freq []int64, bucket []int64) {

	bucketMin_64(text, freq, bucket)
	var k int32 = int32(len(text)) - 1
	_ = k
	c0, c1 := text[k-1], text[k]
	_ = c0
	_ = c1
	if c0 < c1 {
		k = -k
	}

	cB := c1
	_ = cB
	b := bucket[cB]
	_ = b
	sa[b] = int64(k)
	b++
	for i := int32(0); i < int32(len(sa)); i++ {
		j := int32(sa[i])
		_ = j
		if j == 0 {

			continue
		}
		if j < 0 {

			sa[i] = int64(-j)
			continue
		}
		sa[i] = 0

		kk := j - 1
		_ = kk
		cc0, cc1 := text[kk-1], text[kk]
		_ = cc0
		_ = cc1
		if cc0 < cc1 {
			kk = -kk
		}
		if cB != cc1 {
			bucket[cB] = b
			cB = cc1
			b = bucket[cB]
		}
		sa[b] = int64(kk)
		b++
	}
}

func induceSubS_8_64(text []byte, sa []int64, freq []int64, bucket []int64) {

	bucketMax_8_64(text, freq, bucket)
	bucket = moxierun.Resize(bucket, 256)

	cB := byte(0)
	_ = cB
	b := bucket[cB]
	_ = b
	var top int32 = int32(len(sa))
	_ = top
	for i := int32(int32(len(sa)) - 1); i >= 0; i-- {
		j := int32(sa[i])
		_ = j
		if j == 0 {

			continue
		}
		sa[i] = 0
		if j < 0 {

			top--
			sa[top] = int64(-j)
			continue
		}

		k := j - 1
		_ = k
		c1 := text[k]
		_ = c1
		c0 := text[k-1]
		_ = c0
		if c0 > c1 {
			k = -k
		}
		if cB != c1 {
			bucket[cB] = b
			cB = c1
			b = bucket[cB]
		}
		b--
		sa[b] = int64(k)
	}
}

func induceSubS_32(text []int32, sa []int32, freq []int32, bucket []int32) {

	bucketMax_32(text, freq, bucket)

	cB := int32(0)
	_ = cB
	b := bucket[cB]
	_ = b
	var top int32 = int32(len(sa))
	_ = top
	for i := int32(int32(len(sa)) - 1); i >= 0; i-- {
		j := int32(sa[i])
		_ = j
		if j == 0 {

			continue
		}
		sa[i] = 0
		if j < 0 {

			top--
			sa[top] = int32(-j)
			continue
		}

		k := j - 1
		_ = k
		c1 := text[k]
		_ = c1
		c0 := text[k-1]
		_ = c0
		if c0 > c1 {
			k = -k
		}
		if cB != c1 {
			bucket[cB] = b
			cB = c1
			b = bucket[cB]
		}
		b--
		sa[b] = int32(k)
	}
}

func induceSubS_64(text []int64, sa []int64, freq []int64, bucket []int64) {

	bucketMax_64(text, freq, bucket)

	cB := int64(0)
	_ = cB
	b := bucket[cB]
	_ = b
	var top int32 = int32(len(sa))
	_ = top
	for i := int32(int32(len(sa)) - 1); i >= 0; i-- {
		j := int32(sa[i])
		_ = j
		if j == 0 {

			continue
		}
		sa[i] = 0
		if j < 0 {

			top--
			sa[top] = int64(-j)
			continue
		}

		k := j - 1
		_ = k
		c1 := text[k]
		_ = c1
		c0 := text[k-1]
		_ = c0
		if c0 > c1 {
			k = -k
		}
		if cB != c1 {
			bucket[cB] = b
			cB = c1
			b = bucket[cB]
		}
		b--
		sa[b] = int64(k)
	}
}

func length_8_64(text []byte, sa []int64, numLMS int32) {
	var end int32 = 0
	_ = end

	cx := uint64(0)
	_ = cx

	c0, c1, isTypeS := byte(0), byte(0), false
	_ = c0
	_ = c1
	_ = isTypeS
	for i := int32(int32(len(text)) - 1); i >= 0; i-- {
		c0, c1 = text[i], c0
		cx = cx<<8 | uint64(c1+1)
		if c0 < c1 {
			isTypeS = true
		} else if c0 > c1 && isTypeS {
			isTypeS = false
			var j int32 = i + 1
			_ = j
			var code int64
			_ = code
			if end == 0 {
				code = 0
			} else {
				code = int64(end - j)
				if code <= 64/8 && ^cx >= uint64(int32(len(text))) {

					code = int64(^cx)
				}

			}
			sa[j>>1] = code
			end = j + 1
			cx = uint64(c1 + 1)
		}
	}
}

func length_32(text []int32, sa []int32, numLMS int32) {
	var end int32 = 0
	_ = end

	c0, c1, isTypeS := int32(0), int32(0), false
	_ = c0
	_ = c1
	_ = isTypeS
	for i := int32(int32(len(text)) - 1); i >= 0; i-- {
		c0, c1 = text[i], c0
		if c0 < c1 {
			isTypeS = true
		} else if c0 > c1 && isTypeS {
			isTypeS = false
			var j int32 = i + 1
			_ = j
			var code int32
			_ = code
			if end == 0 {
				code = 0
			} else {
				code = int32(end - j)
			}
			sa[j>>1] = code
			end = j + 1
		}
	}
}

func length_64(text []int64, sa []int64, numLMS int32) {
	var end int32 = 0
	_ = end

	c0, c1, isTypeS := int64(0), int64(0), false
	_ = c0
	_ = c1
	_ = isTypeS
	for i := int32(int32(len(text)) - 1); i >= 0; i-- {
		c0, c1 = text[i], c0
		if c0 < c1 {
			isTypeS = true
		} else if c0 > c1 && isTypeS {
			isTypeS = false
			var j int32 = i + 1
			_ = j
			var code int64
			_ = code
			if end == 0 {
				code = 0
			} else {
				code = int64(end - j)
			}
			sa[j>>1] = code
			end = j + 1
		}
	}
}

func assignID_8_64(text []byte, sa []int64, numLMS int32) (out int32) {
	var id int32 = 0
	_ = id
	lastLen := int64(-1)
	_ = lastLen
	lastPos := int64(0)
	_ = lastPos
	for _, j := range moxierun.Reslice(sa, int32(int32(len(sa))-numLMS), int32(len(sa))) {
		_ = j

		n := sa[j/2]
		_ = n
		if n != lastLen {
			goto New
		}
		if uint64(n) >= uint64(int32(len(text))) {

			goto Same
		}
		{

			n32 := int32(n)
			_ = n32
			this := moxierun.Reslice(moxierun.Reslice(text, int32(j), int32(len(text))), int32(0), int32(n32))
			_ = this
			last := moxierun.Reslice(moxierun.Reslice(text, int32(lastPos), int32(len(text))), int32(0), int32(n32))
			_ = last
			for i := int32(0); i < n32; i++ {
				if this[i] != last[i] {
					goto New
				}
			}
			goto Same
		}
	New:
		id++
		lastPos = j
		lastLen = n
	Same:
		sa[j/2] = int64(id)
	}
	return id
}

func assignID_32(text []int32, sa []int32, numLMS int32) (out int32) {
	var id int32 = 0
	_ = id
	lastLen := int32(-1)
	_ = lastLen
	lastPos := int32(0)
	_ = lastPos
	for _, j := range moxierun.Reslice(sa, int32(int32(len(sa))-numLMS), int32(len(sa))) {
		_ = j

		n := sa[j/2]
		_ = n
		if n != lastLen {
			goto New
		}
		if uint32(n) >= uint32(int32(len(text))) {

			goto Same
		}
		{

			n32 := int32(n)
			_ = n32
			this := moxierun.Reslice(moxierun.Reslice(text, int32(j), int32(len(text))), int32(0), int32(n32))
			_ = this
			last := moxierun.Reslice(moxierun.Reslice(text, int32(lastPos), int32(len(text))), int32(0), int32(n32))
			_ = last
			for i := int32(0); i < n32; i++ {
				if this[i] != last[i] {
					goto New
				}
			}
			goto Same
		}
	New:
		id++
		lastPos = j
		lastLen = n
	Same:
		sa[j/2] = int32(id)
	}
	return id
}

func assignID_64(text []int64, sa []int64, numLMS int32) (out int32) {
	var id int32 = 0
	_ = id
	lastLen := int64(-1)
	_ = lastLen
	lastPos := int64(0)
	_ = lastPos
	for _, j := range moxierun.Reslice(sa, int32(int32(len(sa))-numLMS), int32(len(sa))) {
		_ = j

		n := sa[j/2]
		_ = n
		if n != lastLen {
			goto New
		}
		if uint64(n) >= uint64(int32(len(text))) {

			goto Same
		}
		{

			n32 := int32(n)
			_ = n32
			this := moxierun.Reslice(moxierun.Reslice(text, int32(j), int32(len(text))), int32(0), int32(n32))
			_ = this
			last := moxierun.Reslice(moxierun.Reslice(text, int32(lastPos), int32(len(text))), int32(0), int32(n32))
			_ = last
			for i := int32(0); i < n32; i++ {
				if this[i] != last[i] {
					goto New
				}
			}
			goto Same
		}
	New:
		id++
		lastPos = j
		lastLen = n
	Same:
		sa[j/2] = int64(id)
	}
	return id
}

func map_64(sa []int64, numLMS int32) {
	var w int32 = int32(len(sa))
	_ = w
	for i := int32(int32(len(sa)) / 2); i >= 0; i-- {
		j := sa[i]
		_ = j
		if j > 0 {
			w--
			sa[w] = j - 1
		}
	}
}

func recurse_64(sa []int64, oldTmp []int64, numLMS int32, maxID int32) {

	dst := make([]int64, numLMS)
	_ = dst
	text := make([]int64, numLMS)
	_ = text
	for i := int32(0); i < numLMS; i++ {
		text[i] = sa[int32(len(sa))-numLMS+i]
	}
	saTmp := moxierun.Reslice(sa, int32(numLMS), int32(int32(len(sa))-numLMS))
	_ = saTmp

	tmp := oldTmp
	_ = tmp
	if int32(len(tmp)) < int32(len(saTmp)) {
		tmp = saTmp
	}
	if int32(len(tmp)) < numLMS {

		n := maxID
		_ = n
		if n < numLMS/2 {
			n = numLMS / 2
		}
		tmp = make([]int64, n)
	}

	sais_64(text, maxID, dst, tmp)
	for i := int32(0); i < numLMS; i++ {
		sa[i] = dst[i]
	}
}

func unmap_8_64(text []byte, sa []int64, numLMS int32) {
	var unmapOff int32 = int32(len(sa)) - numLMS
	_ = unmapOff
	j := numLMS
	_ = j

	c0, c1, isTypeS := byte(0), byte(0), false
	_ = c0
	_ = c1
	_ = isTypeS
	for i := int32(int32(len(text)) - 1); i >= 0; i-- {
		c0, c1 = text[i], c0
		if c0 < c1 {
			isTypeS = true
		} else if c0 > c1 && isTypeS {
			isTypeS = false

			j--
			sa[unmapOff+j] = int64(i + 1)
		}
	}

	full := sa
	_ = full
	sa = moxierun.Resize(sa, numLMS)
	for i := int32(0); i < int32(len(sa)); i++ {
		sa[i] = full[unmapOff+int32(full[i])]
	}
}

func unmap_32(text []int32, sa []int32, numLMS int32) {
	var unmapOff int32 = int32(len(sa)) - numLMS
	_ = unmapOff
	j := numLMS
	_ = j

	c0, c1, isTypeS := int32(0), int32(0), false
	_ = c0
	_ = c1
	_ = isTypeS
	for i := int32(int32(len(text)) - 1); i >= 0; i-- {
		c0, c1 = text[i], c0
		if c0 < c1 {
			isTypeS = true
		} else if c0 > c1 && isTypeS {
			isTypeS = false

			j--
			sa[unmapOff+j] = int32(i + 1)
		}
	}

	full := sa
	_ = full
	sa = moxierun.Resize(sa, numLMS)
	for i := int32(0); i < int32(len(sa)); i++ {
		sa[i] = full[unmapOff+int32(full[i])]
	}
}

func unmap_64(text []int64, sa []int64, numLMS int32) {
	var unmapOff int32 = int32(len(sa)) - numLMS
	_ = unmapOff
	j := numLMS
	_ = j

	c0, c1, isTypeS := int64(0), int64(0), false
	_ = c0
	_ = c1
	_ = isTypeS
	for i := int32(int32(len(text)) - 1); i >= 0; i-- {
		c0, c1 = text[i], c0
		if c0 < c1 {
			isTypeS = true
		} else if c0 > c1 && isTypeS {
			isTypeS = false

			j--
			sa[unmapOff+j] = int64(i + 1)
		}
	}

	full := sa
	_ = full
	sa = moxierun.Resize(sa, numLMS)
	for i := int32(0); i < int32(len(sa)); i++ {
		sa[i] = full[unmapOff+int32(full[i])]
	}
}

func expand_8_64(text []byte, freq []int64, bucket []int64, sa []int64, numLMS int32) {
	bucketMax_8_64(text, freq, bucket)
	bucket = moxierun.Resize(bucket, 256)

	x := numLMS - 1
	_ = x
	saX := sa[x]
	_ = saX
	c := text[saX]
	_ = c
	b := bucket[c] - 1
	_ = b
	bucket[c] = b
	for i := int32(int32(len(sa)) - 1); i >= 0; i-- {
		if i != int32(b) {
			sa[i] = 0
			continue
		}
		sa[i] = saX

		if x > 0 {
			x--
			saX = sa[x]
			c = text[saX]
			b = bucket[c] - 1
			bucket[c] = b
		}
	}
}

func expand_32(text []int32, freq []int32, bucket []int32, sa []int32, numLMS int32) {
	bucketMax_32(text, freq, bucket)

	x := numLMS - 1
	_ = x
	saX := sa[x]
	_ = saX
	c := text[saX]
	_ = c
	b := bucket[c] - 1
	_ = b
	bucket[c] = b
	for i := int32(int32(len(sa)) - 1); i >= 0; i-- {
		if i != int32(b) {
			sa[i] = 0
			continue
		}
		sa[i] = saX

		if x > 0 {
			x--
			saX = sa[x]
			c = text[saX]
			b = bucket[c] - 1
			bucket[c] = b
		}
	}
}

func expand_64(text []int64, freq []int64, bucket []int64, sa []int64, numLMS int32) {
	bucketMax_64(text, freq, bucket)

	x := numLMS - 1
	_ = x
	saX := sa[x]
	_ = saX
	c := text[saX]
	_ = c
	b := bucket[c] - 1
	_ = b
	bucket[c] = b
	for i := int32(int32(len(sa)) - 1); i >= 0; i-- {
		if i != int32(b) {
			sa[i] = 0
			continue
		}
		sa[i] = saX

		if x > 0 {
			x--
			saX = sa[x]
			c = text[saX]
			b = bucket[c] - 1
			bucket[c] = b
		}
	}
}

func induceL_8_64(text []byte, sa []int64, freq []int64, bucket []int64) {

	bucketMin_8_64(text, freq, bucket)
	bucket = moxierun.Resize(bucket, 256)
	var k int32 = int32(len(text)) - 1
	_ = k
	c0, c1 := text[k-1], text[k]
	_ = c0
	_ = c1
	if c0 < c1 {
		k = -k
	}

	cB := c1
	_ = cB
	b := bucket[cB]
	_ = b
	sa[b] = int64(k)
	b++
	for i := int32(0); i < int32(len(sa)); i++ {
		j := int32(sa[i])
		_ = j
		if j <= 0 {

			continue
		}

		kk := j - 1
		_ = kk
		cc1 := text[kk]
		_ = cc1
		if kk > 0 {
			if cc0 := text[kk-1]; cc0 < cc1 {
				kk = -kk
			}
		}
		if cB != cc1 {
			bucket[cB] = b
			cB = cc1
			b = bucket[cB]
		}
		sa[b] = int64(kk)
		b++
	}
}

func induceL_32(text []int32, sa []int32, freq []int32, bucket []int32) {

	bucketMin_32(text, freq, bucket)
	var k int32 = int32(len(text)) - 1
	_ = k
	c0, c1 := text[k-1], text[k]
	_ = c0
	_ = c1
	if c0 < c1 {
		k = -k
	}

	cB := c1
	_ = cB
	b := bucket[cB]
	_ = b
	sa[b] = int32(k)
	b++
	for i := int32(0); i < int32(len(sa)); i++ {
		j := int32(sa[i])
		_ = j
		if j <= 0 {

			continue
		}

		kk := j - 1
		_ = kk
		cc1 := text[kk]
		_ = cc1
		if kk > 0 {
			if cc0 := text[kk-1]; cc0 < cc1 {
				kk = -kk
			}
		}
		if cB != cc1 {
			bucket[cB] = b
			cB = cc1
			b = bucket[cB]
		}
		sa[b] = int32(kk)
		b++
	}
}

func induceL_64(text []int64, sa []int64, freq []int64, bucket []int64) {

	bucketMin_64(text, freq, bucket)
	var k int32 = int32(len(text)) - 1
	_ = k
	c0, c1 := text[k-1], text[k]
	_ = c0
	_ = c1
	if c0 < c1 {
		k = -k
	}

	cB := c1
	_ = cB
	b := bucket[cB]
	_ = b
	sa[b] = int64(k)
	b++
	for i := int32(0); i < int32(len(sa)); i++ {
		j := int32(sa[i])
		_ = j
		if j <= 0 {

			continue
		}

		kk := j - 1
		_ = kk
		cc1 := text[kk]
		_ = cc1
		if kk > 0 {
			if cc0 := text[kk-1]; cc0 < cc1 {
				kk = -kk
			}
		}
		if cB != cc1 {
			bucket[cB] = b
			cB = cc1
			b = bucket[cB]
		}
		sa[b] = int64(kk)
		b++
	}
}

func induceS_8_64(text []byte, sa []int64, freq []int64, bucket []int64) {

	bucketMax_8_64(text, freq, bucket)
	bucket = moxierun.Resize(bucket, 256)
	cB := byte(0)
	_ = cB
	b := bucket[cB]
	_ = b
	for i := int32(int32(len(sa)) - 1); i >= 0; i-- {
		j := int32(sa[i])
		_ = j
		if j >= 0 {

			continue
		}

		j = -j
		sa[i] = int64(j)

		k := j - 1
		_ = k
		c1 := text[k]
		_ = c1
		if k > 0 {
			if c0 := text[k-1]; c0 <= c1 {
				k = -k
			}
		}
		if cB != c1 {
			bucket[cB] = b
			cB = c1
			b = bucket[cB]
		}
		b--
		sa[b] = int64(k)
	}
}

func induceS_32(text []int32, sa []int32, freq []int32, bucket []int32) {

	bucketMax_32(text, freq, bucket)
	cB := int32(0)
	_ = cB
	b := bucket[cB]
	_ = b
	for i := int32(int32(len(sa)) - 1); i >= 0; i-- {
		j := int32(sa[i])
		_ = j
		if j >= 0 {

			continue
		}

		j = -j
		sa[i] = int32(j)

		k := j - 1
		_ = k
		c1 := text[k]
		_ = c1
		if k > 0 {
			if c0 := text[k-1]; c0 <= c1 {
				k = -k
			}
		}
		if cB != c1 {
			bucket[cB] = b
			cB = c1
			b = bucket[cB]
		}
		b--
		sa[b] = int32(k)
	}
}

func induceS_64(text []int64, sa []int64, freq []int64, bucket []int64) {

	bucketMax_64(text, freq, bucket)
	cB := int64(0)
	_ = cB
	b := bucket[cB]
	_ = b
	for i := int32(int32(len(sa)) - 1); i >= 0; i-- {
		j := int32(sa[i])
		_ = j
		if j >= 0 {

			continue
		}

		j = -j
		sa[i] = int64(j)

		k := j - 1
		_ = k
		c1 := text[k]
		_ = c1
		if k > 0 {
			if c0 := text[k-1]; c0 <= c1 {
				k = -k
			}
		}
		if cB != c1 {
			bucket[cB] = b
			cB = c1
			b = bucket[cB]
		}
		b--
		sa[b] = int64(k)
	}
}

package flate

import (
	"moxieout/math"
	"moxieout/math/bits"
	"moxieout/moxierun"
	"moxieout/slices"
)

type hcode struct {
	code uint16
	len  uint16
}

type huffmanEncoder struct {
	codes     []hcode
	freqcache []literalNode
	bitCount  []int32
}

type literalNode struct {
	literal uint16
	freq    int32
}

type levelInfo struct {
	level        int32
	lastFreq     int32
	nextCharFreq int32
	nextPairFreq int32
	needed       int32
}

func (h *hcode) set(code uint16, length uint16) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*hcode).set called on nil"))
	}
	h.len = length
	h.code = code
}

func maxNode() (n literalNode) {
	return literalNode{uint16(math.MaxUint16), math.MaxInt32}
}

func newHuffmanEncoder(size int32) (h *huffmanEncoder) {
	return &huffmanEncoder{codes: make([]hcode, size), bitCount: make([]int32, 17)}
}

func generateFixedLiteralEncoding() (enc *huffmanEncoder) {
	h := newHuffmanEncoder(maxNumLit)
	_ = h
	codes := h.codes
	_ = codes
	var ch uint16
	_ = ch
	for ch = 0; ch < uint16(maxNumLit); ch++ {
		var code uint16
		_ = code
		var size uint16
		_ = size
		switch {
		case ch < 144:

			code = ch + 48
			size = 8
		case ch < 256:

			code = ch + 400 - 144
			size = 9
		case ch < 280:

			code = ch - 256
			size = 7
		default:

			code = ch + 192 - 280
			size = 8
		}
		codes[ch] = hcode{code: reverseBits(code, byte(size)), len: size}
	}
	return h
}

func generateFixedOffsetEncoding() (enc *huffmanEncoder) {
	h := newHuffmanEncoder(30)
	_ = h
	codes := h.codes
	_ = codes
	for __moxie_i := range codes {
		_ = __moxie_i
		var ch int32 = int32(__moxie_i)
		_ = ch
		codes[ch] = hcode{code: reverseBits(uint16(ch), 5), len: 5}
	}
	return h
}

func (h *huffmanEncoder) bitLength(freq []int32) (totalBits int32) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanEncoder).bitLength called on nil"))
	}
	var total int32
	_ = total
	for __moxie_i, f := range freq {
		_ = __moxie_i
		_ = f
		var i int32 = int32(__moxie_i)
		_ = i
		if f != 0 {
			total += int32(f) * int32(h.codes[i].len)
		}
	}
	return total
}

var maxBitsLimit int32 = 16

func (h *huffmanEncoder) bitCounts(list []literalNode, maxBits int32) (out []int32) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanEncoder).bitCounts called on nil"))
	}
	if maxBits >= maxBitsLimit {
		moxierun.Fatal(moxierun.Lit("flate: maxBits too large"))
	}
	n := int32(int32(len(list)))
	_ = n

	list = moxierun.Resize(list, n+1)
	list[n] = maxNode()

	if maxBits > n-1 {
		maxBits = n - 1
	}

	levels := make([]levelInfo, maxBitsLimit)
	_ = levels

	leafCounts := make([][]int32, maxBitsLimit)
	_ = leafCounts
	for i := int32(0); i < maxBitsLimit; i++ {
		leafCounts[i] = make([]int32, maxBitsLimit)
	}
	for lv := int32(1); lv <= maxBits; lv++ {

		levels[lv] = levelInfo{level: lv, lastFreq: list[1].freq, nextCharFreq: list[2].freq, nextPairFreq: list[0].freq + list[1].freq}
		leafCounts[lv][lv] = 2
		if lv == 1 {
			levels[lv].nextPairFreq = math.MaxInt32
		}
	}

	levels[maxBits].needed = 2*n - 4
	level := maxBits
	_ = level

	var l *levelInfo
	_ = l
	var prevFreq int32
	_ = prevFreq
	var cnt int32
	_ = cnt
	for {
		l = &levels[level]
		if l.nextPairFreq == math.MaxInt32 && l.nextCharFreq == math.MaxInt32 {

			l.needed = 0
			levels[level+1].nextPairFreq = math.MaxInt32
			level++
			continue
		}
		prevFreq = l.lastFreq
		if l.nextCharFreq < l.nextPairFreq {

			cnt = leafCounts[level][level] + 1
			l.lastFreq = l.nextCharFreq

			leafCounts[level][level] = cnt
			l.nextCharFreq = list[cnt].freq
		} else {

			l.lastFreq = l.nextPairFreq

			for lc := int32(0); lc < level; lc++ {
				leafCounts[level][lc] = leafCounts[level-1][lc]
			}
			levels[l.level-1].needed = 2
		}
		if l.needed--; l.needed == 0 {

			if l.level == maxBits {

				break
			}
			levels[l.level+1].nextPairFreq = prevFreq + l.lastFreq
			level++
		} else {

			for levels[level-1].needed > 0 {
				level--
			}
		}
	}

	if leafCounts[maxBits][maxBits] != n {
		moxierun.Fatal(moxierun.Lit("leafCounts[maxBits][maxBits] != n"))
	}

	bitCount := moxierun.Resize(h.bitCount, maxBits+1)
	_ = bitCount
	var nb int32 = 1
	_ = nb
	counts := leafCounts[maxBits]
	_ = counts
	for lv := maxBits; lv > 0; lv-- {

		bitCount[nb] = counts[lv] - counts[lv-1]
		nb++
	}
	return bitCount
}

func (h *huffmanEncoder) assignEncodingAndSize(bitCount []int32, list []literalNode) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanEncoder).assignEncodingAndSize called on nil"))
	}
	code := uint16(0)
	_ = code

	var chunk []literalNode
	_ = chunk
	for __moxie_i, nb := range bitCount {
		_ = __moxie_i
		_ = nb
		var n int32 = int32(__moxie_i)
		_ = n
		code <<= 1
		if n == 0 || nb == 0 {
			continue
		}

		chunk = moxierun.Reslice(list, int32(int32(len(list))-int32(nb)), int32(len(list)))
		h.sortByLiteral(chunk)
		for _, node := range chunk {
			_ = node
			h.codes[node.literal] = hcode{code: reverseBits(code, uint8(n)), len: uint16(n)}
			code++
		}
		list = moxierun.Reslice(list, int32(0), int32(int32(len(list))-int32(nb)))
	}
}

func (h *huffmanEncoder) generate(freq []int32, maxBits int32) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanEncoder).generate called on nil"))
	}
	if h.freqcache == nil {

		h.freqcache = make([]literalNode, maxNumLit+1)
	}

	list := moxierun.Resize(h.freqcache, int32(int32(len(freq)))+1)
	_ = list
	var count int32 = 0
	_ = count

	for __moxie_i, f := range freq {
		_ = __moxie_i
		_ = f
		var i int32 = int32(__moxie_i)
		_ = i
		if f != 0 {
			list[count] = literalNode{uint16(i), f}
			count++
		} else {
			h.codes[i].len = 0
		}
	}
	list = moxierun.Resize(list, count)
	if count <= 2 {

		for __moxie_i, node := range list {
			_ = __moxie_i
			_ = node
			var i int32 = int32(__moxie_i)
			_ = i

			h.codes[node.literal].set(uint16(i), 1)
		}
		return
	}
	h.sortByFreq(list)

	bitCount := h.bitCounts(list, maxBits)
	_ = bitCount

	h.assignEncodingAndSize(bitCount, list)
}

func (h *huffmanEncoder) sortByLiteral(a []literalNode) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanEncoder).sortByLiteral called on nil"))
	}
	slices.SortFunc(a, cmpLiteralNode)
}

func (h *huffmanEncoder) sortByFreq(a []literalNode) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanEncoder).sortByFreq called on nil"))
	}
	slices.SortFunc(a, cmpLiteralNodeFreq)
}

func cmpLiteralNode(a literalNode, b literalNode) (r int32) {
	if a.literal < b.literal {
		return -1
	}
	if a.literal > b.literal {
		return 1
	}
	return 0
}

func cmpLiteralNodeFreq(a literalNode, b literalNode) (r int32) {
	if a.freq == b.freq {
		return cmpLiteralNode(a, b)
	}
	if a.freq < b.freq {
		return -1
	}
	return 1
}

func reverseBits(number uint16, bitLength byte) (n uint16) {
	return bits.Reverse16(number << (16 - bitLength))
}

//mxtogo:generated stringer
func (v hcode) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v huffmanEncoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v literalNode) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v levelInfo) String() string {
	return string(moxierun.Render(v))
}

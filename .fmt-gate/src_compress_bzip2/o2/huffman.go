package bzip2

import (
	"moxieout/cmp"
	"moxieout/moxierun"
	"moxieout/slices"
)

type huffmanTree struct {
	nodes    []huffmanNode
	nextNode int32
}

type huffmanNode struct {
	left       uint16
	right      uint16
	leftValue  uint16
	rightValue uint16
}

var invalidNodeValue uint16 = 0xffff

func (t *huffmanTree) Decode(br *bitReader) (v uint16) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bzip2.(*huffmanTree).Decode called on nil"))
	}
	nodeIndex := uint16(0)
	_ = nodeIndex
	for {
		node := &t.nodes[nodeIndex]
		_ = node
		var bit uint16
		_ = bit
		if br.bits > 0 {

			br.bits--
			bit = uint16(br.n>>(br.bits&63)) & 1
		} else {

			bit = uint16(br.ReadBits(1))
		}

		l, r := node.left, node.right
		_ = l
		_ = r
		if bit == 1 {
			nodeIndex = l
		} else {
			nodeIndex = r
		}
		if nodeIndex == invalidNodeValue {

			lv, rv := node.leftValue, node.rightValue
			_ = lv
			_ = rv
			if bit == 1 {
				v = lv
			} else {
				v = rv
			}
			return
		}
	}
	panic("moxie: unreachable")
}

func newHuffmanTree(lengths []uint8) (t huffmanTree, err error) {

	if int32(len(lengths)) < 2 {
		moxierun.Fatal(moxierun.Lit("newHuffmanTree: too few symbols"))
	}

	pairs := make([]huffmanSymbolLengthPair, int32(len(lengths)))
	_ = pairs
	for __moxie_i, clen := range lengths {
		_ = __moxie_i
		_ = clen
		var i int32 = int32(__moxie_i)
		_ = i
		pairs[i].value = uint16(i)
		pairs[i].length = clen
	}
	slices.SortFunc(pairs, func(a huffmanSymbolLengthPair, b huffmanSymbolLengthPair) int32 {
		if c := cmp.Compare(a.length, b.length); c != 0 {
			return c
		}
		return cmp.Compare(a.value, b.value)
	})

	code := uint32(0)
	_ = code
	length := uint8(32)
	_ = length
	codes := make([]huffmanCode, int32(len(lengths)))
	_ = codes
	for i := int32(int32(len(pairs)) - 1); i >= 0; i-- {
		if length > pairs[i].length {
			length = pairs[i].length
		}
		codes[i].code = code
		codes[i].codeLen = length
		codes[i].value = pairs[i].value

		code += 1 << (32 - length)
	}

	slices.SortFunc(codes, func(a huffmanCode, b huffmanCode) int32 {
		return cmp.Compare(a.code, b.code)
	})
	t.nodes = make([]huffmanNode, int32(len(codes)))
	_, err = buildHuffmanNode(&t, codes, 0)
	return moxierun.Clone(t), err
}

type huffmanSymbolLengthPair struct {
	value  uint16
	length uint8
}

type huffmanCode struct {
	code    uint32
	codeLen uint8
	value   uint16
}

func buildHuffmanNode(t *huffmanTree, codes []huffmanCode, level uint32) (nodeIndex uint16, err error) {
	test := uint32(1) << (31 - level)
	_ = test
	var firstRightIndex int32 = int32(len(codes))
	_ = firstRightIndex
	for __moxie_i, code := range codes {
		_ = __moxie_i
		_ = code
		var i int32 = int32(__moxie_i)
		_ = i
		if code.code&test != 0 {
			firstRightIndex = i
			break
		}
	}
	left := moxierun.Reslice(codes, int32(0), int32(firstRightIndex))
	_ = left
	right := moxierun.Reslice(codes, int32(firstRightIndex), int32(len(codes)))
	_ = right
	if int32(len(left)) == 0 || int32(len(right)) == 0 {

		if int32(len(codes)) < 2 {
			return 0, structuralError(moxierun.Lit("empty Huffman tree"))
		}

		if level == 31 {

			return 0, structuralError(moxierun.Lit("equal symbols in Huffman tree"))
		}
		if int32(len(left)) == 0 {
			return buildHuffmanNode(t, right, level+1)
		}
		return buildHuffmanNode(t, left, level+1)
	}
	nodeIndex = uint16(t.nextNode)
	node := &t.nodes[t.nextNode]
	_ = node
	t.nextNode++
	if int32(len(left)) == 1 {

		node.left = invalidNodeValue
		node.leftValue = left[0].value
	} else {
		node.left, err = buildHuffmanNode(t, left, level+1)
	}
	if err != nil {
		return nodeIndex, err
	}
	if int32(len(right)) == 1 {

		node.right = invalidNodeValue
		node.rightValue = right[0].value
	} else {
		node.right, err = buildHuffmanNode(t, right, level+1)
	}
	return nodeIndex, err
}

//mxtogo:generated stringer
func (v huffmanTree) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v huffmanNode) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v huffmanSymbolLengthPair) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v huffmanCode) String() string {
	return string(moxierun.Render(v))
}

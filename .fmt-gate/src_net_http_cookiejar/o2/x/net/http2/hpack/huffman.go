package hpack

import (
	"moxieout/bytes"
	"moxieout/io"
	"moxieout/moxierun"
)

func HuffmanDecode(w io.Writer, v []byte) (out int32, res error) {
	buf := &bytes.Buffer{}
	_ = buf
	if err := huffmanDecode(buf, 0, v); err != nil {
		return 0, err
	}
	return w.Write(buf.Bytes())
}

func HuffmanDecodeToString(v []byte) (out []byte, res error) {
	buf := &bytes.Buffer{}
	_ = buf
	if err := huffmanDecode(buf, 0, v); err != nil {
		return moxierun.Lit(""), err
	}
	return []byte(buf.String()), nil
}

var ErrInvalidHuffman error

func huffmanDecode(buf *bytes.Buffer, maxLen int32, v []byte) (out error) {
	rootHuffmanNode := getRootHuffmanNode()
	_ = rootHuffmanNode
	n := rootHuffmanNode
	_ = n

	cur, cbits, sbits := uint32(0), uint8(0), uint8(0)
	_ = cur
	_ = cbits
	_ = sbits
	for _, b := range v {
		_ = b
		cur = cur<<8 | uint32(b)
		cbits += 8
		sbits += 8
		for cbits >= 8 {
			idx := byte(cur >> (cbits - 8))
			_ = idx
			n = n.children[idx]
			if n == nil {
				return ErrInvalidHuffman
			}
			if n.children == nil {
				if maxLen != 0 && buf.Len() == maxLen {
					return ErrStringLength
				}
				buf.WriteByte(n.sym)
				cbits -= n.codeLen
				n = rootHuffmanNode
				sbits = cbits
			} else {
				cbits -= 8
			}
		}
	}
	for cbits > 0 {
		n = n.children[byte(cur<<(8-cbits))]
		if n == nil {
			return ErrInvalidHuffman
		}
		if n.children != nil || n.codeLen > cbits {
			break
		}
		if maxLen != 0 && buf.Len() == maxLen {
			return ErrStringLength
		}
		buf.WriteByte(n.sym)
		cbits -= n.codeLen
		n = rootHuffmanNode
		sbits = cbits
	}
	if sbits > 7 {

		return ErrInvalidHuffman
	}
	if mask := uint32(1<<cbits - 1); cur&mask != mask {

		return ErrInvalidHuffman
	}
	return nil
}

type node struct {
	children []*node
	codeLen  uint8
	sym      byte
}

func newInternalNode() (out *node) { return &node{children: make([]*node, 256)} }

var lazyRootHuffmanNode *node

func getRootHuffmanNode() (out *node) {
	if lazyRootHuffmanNode == nil {
		initRootHuffmanNode()
	}
	return lazyRootHuffmanNode
}

func initRootHuffmanNode() {
	if int32(len(_huffmanCodes())) != 256 {
		moxierun.Fatal(moxierun.Lit("unexpected size"))
	}
	lazyRootHuffmanNode = newInternalNode()

	leaves := make([]node, 256)
	_ = leaves
	for __moxie_i, code := range _huffmanCodes() {
		_ = __moxie_i
		_ = code
		var sym int32 = int32(__moxie_i)
		_ = sym
		codeLen := _huffmanCodeLen()[sym]
		_ = codeLen
		cur := lazyRootHuffmanNode
		_ = cur
		for codeLen > 8 {
			codeLen -= 8
			i := uint8(code >> codeLen)
			_ = i
			if cur.children[i] == nil {
				cur.children[i] = newInternalNode()
			}
			cur = cur.children[i]
		}
		shift := 8 - codeLen
		_ = shift
		start, end := int32(uint8(code<<shift)), int32(1<<shift)
		_ = start
		_ = end
		leaves[sym].sym = byte(sym)
		leaves[sym].codeLen = codeLen
		for i := start; i < start+end; i++ {
			cur.children[i] = &leaves[sym]
		}
	}
}

func AppendHuffmanString(dst []byte, s []byte) (out []byte) {

	var (
		x uint64
		n uint32
	)
	_ = x
	_ = n

	for i := int32(0); i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		n += uint32(_huffmanCodeLen()[c])
		x <<= _huffmanCodeLen()[c] % 64
		x |= uint64(_huffmanCodes()[c])
		if n >= 32 {
			n %= 32
			yBits := uint32(x >> n)
			_ = yBits
			dst = moxierun.Push(dst, byte(yBits>>24), byte(yBits>>16), byte(yBits>>8), byte(yBits))
		}
	}

	if over := n % 8; over > 0 {
		var (
			eosCode    int32 = 0x3fffffff
			eosNBits   int32 = 30
			eosPadByte int32 = eosCode >> (eosNBits - 8)
		)
		_ = eosCode
		_ = eosNBits
		_ = eosPadByte

		pad := 8 - over
		_ = pad
		x = (x << uint64(pad)) | (uint64(eosPadByte) >> uint64(over))
		n += pad
	}

	switch n / 8 {
	case 0:
		return []byte(dst)
	case 1:
		return []byte(moxierun.Push(dst, byte(x)))
	case 2:
		y16 := uint16(x)
		return []byte(moxierun.Push(dst, byte(y16>>8), byte(y16)))
	case 3:
		y16b := uint16(x >> 8)
		return []byte(moxierun.Push(dst, byte(y16b>>8), byte(y16b), byte(x)))
	}

	y32 := uint32(x)
	_ = y32
	return []byte(moxierun.Push(dst, byte(y32>>24), byte(y32>>16), byte(y32>>8), byte(y32)))
}

func HuffmanEncodeLength(s []byte) (out uint64) {
	n := uint64(0)
	_ = n
	for i := int32(0); i < int32(len(s)); i++ {
		n += uint64(_huffmanCodeLen()[s[i]])
	}
	return (n + 7) / 8
}

//mxtogo:generated stringer
func (v node) String() string {
	return string(moxierun.Render(v))
}

package bzip2

import (
	"moxieout/io"
	"moxieout/moxierun"
)

type StructuralError []byte

func (s StructuralError) Error() (msg string) {
	return string(moxierun.Concat(moxierun.Lit("bzip2 data invalid: "), []byte(s)))
}

func (s StructuralError) String() (msg string) { return string(s.Error()) }

func structuralError(msg []byte) (err error) {
	e := StructuralError(msg)
	_ = e
	return &e
}

type reader struct {
	br           bitReader
	fileCRC      uint32
	blockCRC     uint32
	wantBlockCRC uint32
	setupDone    bool
	eof          bool
	blockSize    int32
	c            []uint32
	tt           []uint32
	tPos         uint32
	preRLE       []uint32
	preRLEUsed   int32
	lastByte     int32
	byteRepeats  uint32
	repeats      uint32
	crctab       []uint32
}

func NewReader(r io.Reader) (out io.Reader) {
	bz2 := &reader{}
	_ = bz2
	bz2.c = make([]uint32, 256)
	bz2.crctab = make([]uint32, 256)
	bz2.initCRC()
	bz2.br = newBitReader(r)
	return bz2
}

var bzip2FileMagic int32 = 0x425a

var bzip2BlockMagic uint64 = 0x314159265359

var bzip2FinalMagic uint64 = 0x177245385090

func (bz2 *reader) setup(needMagic bool) (err error) {
	if bz2 == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bzip2.(*reader).setup called on nil"))
	}
	br := &bz2.br
	_ = br
	if needMagic {
		magic := br.ReadBits(16)
		_ = magic
		if magic != bzip2FileMagic {
			return structuralError(moxierun.Lit("bad magic value"))
		}
	}
	t := br.ReadBits(8)
	_ = t
	if t != 'h' {
		return structuralError(moxierun.Lit("non-Huffman entropy encoding"))
	}
	level := br.ReadBits(8)
	_ = level
	if level < '1' || level > '9' {
		return structuralError(moxierun.Lit("invalid compression level"))
	}
	bz2.fileCRC = 0
	bz2.blockSize = 100 * 1000 * (level - '0')
	if bz2.blockSize > int32(len(bz2.tt)) {
		bz2.tt = make([]uint32, bz2.blockSize)
	}
	return nil
}

func (bz2 *reader) Read(buf []byte) (n int32, err error) {
	if bz2 == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bzip2.(*reader).Read called on nil"))
	}
	if bz2.eof {
		return 0, io.EOF
	}
	if !bz2.setupDone {
		err = bz2.setup(true)
		setupErr := bz2.br.Err()
		_ = setupErr
		if setupErr != nil {
			err = setupErr
		}
		if err != nil {
			return 0, err
		}
		bz2.setupDone = true
	}
	n, err = bz2.read(buf)
	brErr := bz2.br.Err()
	_ = brErr
	if brErr != nil {
		err = brErr
	}
	return n, err
}

func (bz2 *reader) readFromBlock(buf []byte) (n int32) {
	if bz2 == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bzip2.(*reader).readFromBlock called on nil"))
	}

	var b byte
	_ = b
	for (bz2.repeats > 0 || bz2.preRLEUsed < int32(len(bz2.preRLE))) && n < int32(len(buf)) {

		if bz2.repeats > 0 {
			buf[n] = byte(bz2.lastByte)
			n++
			bz2.repeats--
			if bz2.repeats == 0 {
				bz2.lastByte = -1
			}
			continue
		}
		bz2.tPos = bz2.preRLE[bz2.tPos]
		b = byte(bz2.tPos)
		bz2.tPos >>= 8
		bz2.preRLEUsed++
		if bz2.byteRepeats == 3 {
			bz2.repeats = uint32(b)
			bz2.byteRepeats = 0
			continue
		}
		if bz2.lastByte == int32(b) {
			bz2.byteRepeats++
		} else {
			bz2.byteRepeats = 0
		}
		bz2.lastByte = int32(b)
		buf[n] = b
		n++
	}
	return n
}

func (bz2 *reader) read(buf []byte) (n int32, err error) {
	if bz2 == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bzip2.(*reader).read called on nil"))
	}

	var br *bitReader
	_ = br
	var wantFileCRC uint32
	_ = wantFileCRC
	var b byte
	_ = b
	var z byte
	_ = z
	for {
		n = bz2.readFromBlock(buf)
		if n > 0 || int32(len(buf)) == 0 {
			bz2.blockCRC = bz2.updateCRC(bz2.blockCRC, moxierun.Reslice(buf, int32(0), int32(n)))
			return n, nil
		}

		if bz2.blockCRC != bz2.wantBlockCRC {
			bz2.br.err = structuralError(moxierun.Lit("block checksum mismatch"))
			return 0, bz2.br.err
		}

		br = &bz2.br
		switch br.ReadBits64(48) {
		default:
			return 0, structuralError(moxierun.Lit("bad magic value found"))
		case bzip2BlockMagic:

			err = bz2.readBlock()
			if err != nil {
				return 0, err
			}
		case bzip2FinalMagic:

			wantFileCRC = uint32(br.ReadBits64(32))
			if br.err != nil {
				return 0, br.err
			}
			if bz2.fileCRC != wantFileCRC {
				br.err = structuralError(moxierun.Lit("file checksum mismatch"))
				return 0, br.err
			}

			if br.bits%8 != 0 {
				br.ReadBits(br.bits % 8)
			}
			b, err = br.r.ReadByte()
			if err == io.EOF {
				br.err = io.EOF
				bz2.eof = true
				return 0, io.EOF
			}
			if err != nil {
				br.err = err
				return 0, err
			}
			z, err = br.r.ReadByte()
			if err != nil {
				if err == io.EOF {
					err = io.ErrUnexpectedEOF
				}
				br.err = err
				return 0, err
			}
			if b != 'B' || z != 'Z' {
				return 0, structuralError(moxierun.Lit("bad magic value in continuation file"))
			}
			if setupErr := bz2.setup(false); setupErr != nil {
				return 0, setupErr
			}
		}
	}
	panic("moxie: unreachable")
}

func (bz2 *reader) readBlock() (err error) {
	if bz2 == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bzip2.(*reader).readBlock called on nil"))
	}
	br := &bz2.br
	_ = br
	bz2.wantBlockCRC = uint32(br.ReadBits64(32))
	bz2.blockCRC = 0
	bz2.fileCRC = (bz2.fileCRC<<1 | bz2.fileCRC>>31) ^ bz2.wantBlockCRC
	randomized := br.ReadBits(1)
	_ = randomized
	if randomized != 0 {
		return structuralError(moxierun.Lit("deprecated randomized files"))
	}
	origPtr := uint32(br.ReadBits(24))
	_ = origPtr

	symbolRangeUsedBitmap := br.ReadBits(16)
	_ = symbolRangeUsedBitmap
	symbolPresent := make([]bool, 256)
	_ = symbolPresent
	var numSymbols int32 = 0
	_ = numSymbols

	var bits int32
	_ = bits
	var c int32
	_ = c
	var inc int32
	_ = inc
	var length int32
	_ = length
	var v uint16
	_ = v
	var sym byte
	_ = sym
	var b byte
	_ = b
	for symRange := uint32(0); symRange < 16; symRange++ {
		if symbolRangeUsedBitmap&(1<<(15-symRange)) != 0 {
			bits = br.ReadBits(16)
			for symbol := uint32(0); symbol < 16; symbol++ {
				if bits&(1<<(15-symbol)) != 0 {
					symbolPresent[16*symRange+symbol] = true
					numSymbols++
				}
			}
		}
	}
	if numSymbols == 0 {

		return structuralError(moxierun.Lit("no symbols in input"))
	}

	numHuffmanTrees := br.ReadBits(3)
	_ = numHuffmanTrees
	if numHuffmanTrees < 2 || numHuffmanTrees > 6 {
		return structuralError(moxierun.Lit("invalid number of Huffman trees"))
	}

	numSelectors := br.ReadBits(15)
	_ = numSelectors
	treeIndexes := make([]uint8, numSelectors)
	_ = treeIndexes

	mtfTreeDecoder := newMTFDecoderWithRange(numHuffmanTrees)
	_ = mtfTreeDecoder
	for __moxie_i := range treeIndexes {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		c = 0
		for {
			inc = br.ReadBits(1)
			if inc == 0 {
				break
			}
			c++
		}
		if c >= numHuffmanTrees {
			return structuralError(moxierun.Lit("tree index too large"))
		}
		treeIndexes[i] = mtfDecode(mtfTreeDecoder, c)
	}

	symbols := make([]byte, numSymbols)
	_ = symbols
	var nextSymbol int32 = 0
	_ = nextSymbol
	for i := int32(0); i < 256; i++ {
		if symbolPresent[i] {
			symbols[nextSymbol] = byte(i)
			nextSymbol++
		}
	}
	mtf := newMTFDecoder(symbols)
	_ = mtf
	numSymbols += 2
	huffmanTrees := make([]huffmanTree, numHuffmanTrees)
	_ = huffmanTrees

	lengths := make([]uint8, numSymbols)
	_ = lengths
	for __moxie_i := range huffmanTrees {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i

		length = br.ReadBits(5)
		for __moxie_i := range lengths {
			_ = __moxie_i
			var j int32 = int32(__moxie_i)
			_ = j
			for {
				if length < 1 || length > 20 {
					return structuralError(moxierun.Lit("Huffman length out of range"))
				}
				if !br.ReadBit() {
					break
				}
				if br.ReadBit() {
					length--
				} else {
					length++
				}
			}
			lengths[j] = uint8(length)
		}
		huffmanTrees[i], err = newHuffmanTree(lengths)
		if err != nil {
			return err
		}
	}
	var selectorIndex int32 = 1
	_ = selectorIndex
	if int32(len(treeIndexes)) == 0 {
		return structuralError(moxierun.Lit("no tree selectors given"))
	}
	if int32(treeIndexes[0]) >= int32(len(huffmanTrees)) {
		return structuralError(moxierun.Lit("tree selector out of range"))
	}
	currentHuffmanTree := huffmanTrees[treeIndexes[0]]
	_ = currentHuffmanTree
	var bufIndex int32 = 0
	_ = bufIndex
	var repeat int32 = 0
	_ = repeat
	var repeatPower int32 = 0
	_ = repeatPower

	clear(bz2.c)
	var decoded int32 = 0
	_ = decoded
	for {
		if decoded == 50 {
			if selectorIndex >= numSelectors {
				return structuralError(moxierun.Lit("insufficient selector indices for number of symbols"))
			}
			if int32(treeIndexes[selectorIndex]) >= int32(len(huffmanTrees)) {
				return structuralError(moxierun.Lit("tree selector out of range"))
			}
			currentHuffmanTree = huffmanTrees[treeIndexes[selectorIndex]]
			selectorIndex++
			decoded = 0
		}
		v = currentHuffmanTree.Decode(br)
		decoded++
		if v < 2 {

			if repeat == 0 {
				repeatPower = 1
			}
			repeat += repeatPower << v
			repeatPower <<= 1

			if repeat > 2*1024*1024 {
				return structuralError(moxierun.Lit("repeat count too large"))
			}
			continue
		}
		if repeat > 0 {

			if repeat > bz2.blockSize-bufIndex {
				return structuralError(moxierun.Lit("repeats past end of block"))
			}
			for i := int32(0); i < repeat; i++ {
				sym = mtfFirst(mtf)
				bz2.tt[bufIndex] = uint32(sym)
				bz2.c[sym]++
				bufIndex++
			}
			repeat = 0
		}
		if int32(v) == numSymbols-1 {

			break
		}

		b = mtfDecode(mtf, int32(v-1))
		if bufIndex >= bz2.blockSize {
			return structuralError(moxierun.Lit("data exceeds block size"))
		}
		bz2.tt[bufIndex] = uint32(b)
		bz2.c[b]++
		bufIndex++
	}
	if origPtr >= uint32(bufIndex) {
		return structuralError(moxierun.Lit("origPtr out of bounds"))
	}

	bz2.preRLE = moxierun.Reslice(bz2.tt, int32(0), int32(bufIndex))
	bz2.preRLEUsed = 0
	bz2.tPos = inverseBWT(bz2.preRLE, origPtr, bz2.c)
	bz2.lastByte = -1
	bz2.byteRepeats = 0
	bz2.repeats = 0
	return nil
}

func inverseBWT(tt []uint32, origPtr uint32, c []uint32) (first uint32) {
	sum := uint32(0)
	_ = sum
	for i := int32(0); i < 256; i++ {
		sum += c[i]
		c[i] = sum - c[i]
	}
	for __moxie_i := range tt {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		b := tt[i] & 0xff
		_ = b
		tt[c[b]] |= uint32(i) << 8
		c[b]++
	}
	return tt[origPtr] >> 8
}

func (bz2 *reader) initCRC() {
	if bz2 == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bzip2.(*reader).initCRC called on nil"))
	}
	var poly uint32 = 0x04C11DB7
	_ = poly

	var crc uint32
	_ = crc
	for __moxie_i := range bz2.crctab {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		crc = uint32(i) << 24
		for j := int32(0); j < 8; j++ {
			if crc&0x80000000 != 0 {
				crc = (crc << 1) ^ poly
			} else {
				crc <<= 1
			}
		}
		bz2.crctab[i] = crc
	}
}

func (bz2 *reader) updateCRC(val uint32, b []byte) (out uint32) {
	if bz2 == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bzip2.(*reader).updateCRC called on nil"))
	}
	crc := ^val
	_ = crc
	for _, v := range b {
		_ = v
		crc = bz2.crctab[byte(crc>>24)^v] ^ (crc << 8)
	}
	return ^crc
}

//mxtogo:generated stringer
func (v reader) String() string {
	return string(moxierun.Render(v))
}
